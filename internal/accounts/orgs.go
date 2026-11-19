package accounts

import (
	"context"
	"crypto/rand"
	"errors"
	"net/http"
	"regexp"
	"strconv"
	"strings"
	"time"

	"github.com/jackc/pgx/v5"

	"github.com/cruzambrociogl/archdoc-platform/internal/mail"
	"github.com/cruzambrociogl/archdoc-platform/internal/queries"
)

// Access is what someone may do in one organisation: as its Owner, an Admin, a Member, or a Guest of
// some of its projects. There is no Access without one of those.
type Access struct {
	Person Person
	Org    queries.Organisation
	// Role is "owner", "admin", "member" or "guest".
	Role    string
	guestOf map[int64]bool
}

// Manages: creates and deletes projects, invites and removes people, changes roles below Owner.
func (a Access) Manages() bool { return a.Role == "owner" || a.Role == "admin" }

// Owns: hands ownership over, deletes the organisation.
func (a Access) Owns() bool { return a.Role == "owner" }

// Reads says whether the person may read a project: every one of the organisation's, or, as a
// Guest, the ones they were invited to.
func (a Access) Reads(project int64) bool { return a.Role != "guest" || a.guestOf[project] }

// Authorize is the one door (platform-plan §8.4): the person's access to the organisation at an
// address — any address it has had — read now, never remembered. false is no access, which every
// caller answers as nothing there.
func (s *Service) Authorize(ctx context.Context, p Person, org string) (Access, bool, error) {
	o, err := s.q.OrganisationAt(ctx, strings.ToLower(org))
	if errors.Is(err, pgx.ErrNoRows) {
		return Access{}, false, nil
	}
	if err != nil {
		return Access{}, false, err
	}
	a := Access{Person: p, Org: o}
	role, err := s.q.MemberRole(ctx, queries.MemberRoleParams{OrganisationID: o.ID, UserID: p.ID})
	if err == nil {
		a.Role = string(role)
		return a, true, nil
	}
	if !errors.Is(err, pgx.ErrNoRows) {
		return Access{}, false, err
	}
	ids, err := s.q.GuestProjectIDs(ctx, queries.GuestProjectIDsParams{UserID: p.ID, OrganisationID: o.ID})
	if err != nil || len(ids) == 0 {
		return Access{}, false, err
	}
	a.Role, a.guestOf = "guest", map[int64]bool{}
	for _, id := range ids {
		a.guestOf[id] = true
	}
	return a, true, nil
}

// AuthorizeProject is Authorize for one project of the organisation: false, too, for a project the
// person may not read — a Guest's other projects look like no project at all.
func (s *Service) AuthorizeProject(ctx context.Context, p Person, org, project string) (Access, queries.Project, bool, error) {
	a, ok, err := s.Authorize(ctx, p, org)
	if !ok || err != nil {
		return a, queries.Project{}, false, err
	}
	pr, err := s.q.ProjectAt(ctx, queries.ProjectAtParams{OrganisationID: a.Org.ID, Slug: strings.ToLower(project)})
	if errors.Is(err, pgx.ErrNoRows) {
		return a, pr, false, nil
	}
	if err != nil {
		return a, pr, false, err
	}
	return a, pr, a.Reads(pr.ID), nil
}

// orgOf is the request's organisation as its person may see it, or the answer already sent: 404 for
// no session, no organisation, or no access, alike.
func (s *Service) orgOf(w http.ResponseWriter, r *http.Request) (Access, bool) {
	p, ok := s.Who(r)
	if !ok {
		notFound(w)
		return Access{}, false
	}
	a, ok, err := s.Authorize(r.Context(), p, r.PathValue("org"))
	if err != nil {
		s.fail(w, "authorize", err)
		return a, false
	}
	if !ok {
		notFound(w)
	}
	return a, ok
}

// managerOf is orgOf for what only Admins and Owners do. Others who belong are told so; their
// screens never offer it.
func (s *Service) managerOf(w http.ResponseWriter, r *http.Request) (Access, bool) {
	a, ok := s.orgOf(w, r)
	if ok && !a.Manages() {
		reply(w, http.StatusForbidden, errorBody("Only Admins and Owners of "+a.Org.Name+" can do this."))
		return a, false
	}
	return a, ok
}

func (s *Service) audit(ctx context.Context, q *queries.Queries, a Access, kind, action, detail string) error {
	return q.AddAudit(ctx, queries.AddAuditParams{OrganisationID: a.Org.ID, ActorID: &a.Person.ID, ActorName: a.Person.Name,
		Kind: kind, Action: action, Detail: detail, Now: s.cfg.Now()})
}

// day is a date as the screens write it: "18 Dec".
func day(t time.Time) string { return t.UTC().Format("2 Jan") }

func orgJSON(a Access) map[string]any {
	return map[string]any{"slug": a.Org.Slug, "name": a.Org.Name, "personal": a.Org.Personal, "role": a.Role, "created_at": a.Org.CreatedAt}
}

func projectJSON(p queries.OrganisationProjectsRow) map[string]any {
	out := map[string]any{
		"slug": p.Slug, "name": p.Name, "id": p.PublicID, "provider": p.Provider,
		"repository": p.RepoOwner + "/" + p.RepoName, "repository_id": p.RepoID, "bound_at": p.BoundAt,
		"created_at": p.CreatedAt, "versions": p.Versions, "updated_at": p.UpdatedAt, "last_commit": p.LastCommit, "last_ref": p.LastRef,
	}
	if p.DeletedAt != nil {
		out["deleted_at"] = p.DeletedAt
		out["read_only_until"] = p.DeletedAt.Add(DeletedLasts)
	}
	return out
}

// POST /orgs {"name": …} → a new organisation, its creator its Owner.
func (s *Service) createOrg(w http.ResponseWriter, r *http.Request) {
	p, ok := s.Who(r)
	if !ok {
		reply(w, http.StatusUnauthorized, errorBody("You’re not signed in."))
		return
	}
	var in struct {
		Name string `json:"name"`
	}
	if !body(w, r, &in) {
		return
	}
	name := strings.TrimSpace(in.Name)
	if name == "" || len(name) > 80 {
		reply(w, http.StatusBadRequest, errorBody("Give it a name, up to 80 characters."))
		return
	}
	var org queries.Organisation
	err := pgx.BeginFunc(r.Context(), s.db, func(tx pgx.Tx) error {
		q := s.q.WithTx(tx)
		var err error
		if org, err = s.makeOrganisation(r.Context(), q, name, name, false, p.ID, s.cfg.Now()); err != nil {
			return err
		}
		return s.audit(r.Context(), q, Access{Person: p, Org: org}, "organisation", "created "+name, "")
	})
	if err != nil {
		s.fail(w, "create organisation", err)
		return
	}
	reply(w, http.StatusCreated, map[string]string{"slug": org.Slug, "name": org.Name})
}

// GET /orgs/{org} → the organisation, and the projects its person may read.
func (s *Service) org(w http.ResponseWriter, r *http.Request) {
	a, ok := s.orgOf(w, r)
	if !ok {
		return
	}
	rows, err := s.q.OrganisationProjects(r.Context(), a.Org.ID)
	if err != nil {
		s.fail(w, "projects", err)
		return
	}
	projects := make([]map[string]any, 0, len(rows))
	for _, p := range rows {
		if a.Reads(p.ID) {
			projects = append(projects, projectJSON(p))
		}
	}
	out := orgJSON(a)
	out["projects"] = projects
	if a.Manages() {
		c, err := s.q.OrganisationCounts(r.Context(), a.Org.ID)
		if err != nil {
			s.fail(w, "counts", err)
			return
		}
		out["counts"] = map[string]int64{"people": c.People, "projects": c.Projects, "versions": c.Versions}
	}
	reply(w, http.StatusOK, out)
}

// POST /orgs/{org}/rename {"name": …} → renamed. Its address follows the name, and the old one keeps
// working: links already sent still open it.
func (s *Service) renameOrg(w http.ResponseWriter, r *http.Request) {
	a, ok := s.managerOf(w, r)
	if !ok {
		return
	}
	if a.Org.Personal {
		reply(w, http.StatusConflict, errorBody("Your personal space keeps its name."))
		return
	}
	var in struct {
		Name string `json:"name"`
	}
	if !body(w, r, &in) {
		return
	}
	name := strings.TrimSpace(in.Name)
	if name == "" || len(name) > 80 {
		reply(w, http.StatusBadRequest, errorBody("Give it a name, up to 80 characters."))
		return
	}
	addr := a.Org.Slug
	err := pgx.BeginFunc(r.Context(), s.db, func(tx pgx.Tx) error {
		q := s.q.WithTx(tx)
		if slug(name) != a.Org.Slug {
			// An address it had before is its own again.
			if o, err := q.OrganisationAt(r.Context(), slug(name)); err == nil && o.ID == a.Org.ID {
				addr = slug(name)
			} else {
				var err error
				if addr, err = freeAddress(r.Context(), q, name); err != nil {
					return err
				}
				if err := q.AddOrganisationAddress(r.Context(), queries.AddOrganisationAddressParams{Slug: addr, OrganisationID: a.Org.ID}); err != nil {
					return err
				}
			}
		}
		if err := q.RenameOrganisation(r.Context(), queries.RenameOrganisationParams{ID: a.Org.ID, Name: name, Slug: addr}); err != nil {
			return err
		}
		return s.audit(r.Context(), q, a, "organisation", "renamed the organisation", a.Org.Name+" → "+name)
	})
	if err != nil {
		s.fail(w, "rename organisation", err)
		return
	}
	reply(w, http.StatusOK, map[string]string{"slug": addr, "name": name})
}

// POST /orgs/{org}/delete {"confirm": its name} → gone at once, everything in it. Owners only; a
// personal space goes only with its account.
func (s *Service) deleteOrg(w http.ResponseWriter, r *http.Request) {
	a, ok := s.orgOf(w, r)
	if !ok {
		return
	}
	if !a.Owns() {
		reply(w, http.StatusForbidden, errorBody("Only an Owner of "+a.Org.Name+" can delete it."))
		return
	}
	if a.Org.Personal {
		reply(w, http.StatusConflict, errorBody("Your personal space goes only with your account."))
		return
	}
	var in struct {
		Confirm string `json:"confirm"`
	}
	if !body(w, r, &in) {
		return
	}
	if in.Confirm != a.Org.Name {
		reply(w, http.StatusBadRequest, errorBody("Type "+a.Org.Name+" to confirm."))
		return
	}
	projects := s.projectIDs(r.Context(), a.Org.ID)
	if err := s.q.DeleteOrganisation(r.Context(), a.Org.ID); err != nil {
		s.fail(w, "delete organisation", err)
		return
	}
	// Its key went with its row, so nothing of it can be opened; its files go too.
	s.purge(r.Context(), projects)
	reply(w, http.StatusOK, map[string]bool{"deleted": true})
}

// member is one of the organisation's members, by the id in the path, or false.
func (s *Service) member(ctx context.Context, q *queries.Queries, a Access, user int64) (queries.OrganisationMembersRow, bool, error) {
	rows, err := q.OrganisationMembers(ctx, a.Org.ID)
	if err != nil {
		return queries.OrganisationMembersRow{}, false, err
	}
	for _, m := range rows {
		if m.ID == user {
			return m, true, nil
		}
	}
	return queries.OrganisationMembersRow{}, false, nil
}

func pathUser(r *http.Request) int64 {
	id, _ := strconv.ParseInt(r.PathValue("user"), 10, 64)
	return id
}

// errRefused carries a refusal out of a transaction: its status and its sentence.
type errRefused struct {
	code int
	msg  string
}

func (e errRefused) Error() string { return e.msg }

func (s *Service) finish(w http.ResponseWriter, what string, err error, ok any) {
	var no errRefused
	switch {
	case errors.As(err, &no) && no.code == http.StatusNotFound:
		notFound(w)
	case errors.As(err, &no):
		reply(w, no.code, errorBody(no.msg))
	case err != nil:
		s.fail(w, what, err)
	default:
		reply(w, http.StatusOK, ok)
	}
}

// POST /orgs/{org}/handover {"user": id} → that member is an Owner, and the one handing over an Admin.
func (s *Service) handOver(w http.ResponseWriter, r *http.Request) {
	a, ok := s.orgOf(w, r)
	if !ok {
		return
	}
	if !a.Owns() {
		reply(w, http.StatusForbidden, errorBody("Only an Owner of "+a.Org.Name+" can hand ownership over."))
		return
	}
	var in struct {
		User int64 `json:"user"`
	}
	if !body(w, r, &in) {
		return
	}
	ctx := r.Context()
	err := pgx.BeginFunc(ctx, s.db, func(tx pgx.Tx) error {
		q := s.q.WithTx(tx)
		if err := q.LockOrganisation(ctx, a.Org.ID); err != nil {
			return err
		}
		m, ok, err := s.member(ctx, q, a, in.User)
		if err != nil {
			return err
		}
		if !ok || m.ID == a.Person.ID {
			return errRefused{http.StatusBadRequest, "Choose another member of " + a.Org.Name + "."}
		}
		if role, err := q.MemberRole(ctx, queries.MemberRoleParams{OrganisationID: a.Org.ID, UserID: a.Person.ID}); err != nil || role != queries.OrgRoleOwner {
			return errRefused{http.StatusForbidden, "Only an Owner of " + a.Org.Name + " can hand ownership over."}
		}
		if _, err := q.SetRole(ctx, queries.SetRoleParams{OrganisationID: a.Org.ID, UserID: m.ID, Role: queries.OrgRoleOwner}); err != nil {
			return err
		}
		if _, err := q.SetRole(ctx, queries.SetRoleParams{OrganisationID: a.Org.ID, UserID: a.Person.ID, Role: queries.OrgRoleAdmin}); err != nil {
			return err
		}
		return s.audit(ctx, q, a, "people", "handed ownership over to "+m.Name, m.Name+" is the Owner; "+a.Person.Name+" is an Admin")
	})
	s.finish(w, "hand over", err, map[string]bool{"handed_over": true})
}

// POST /orgs/{org}/leave → no longer in it. Never its last Owner, and never one's personal space.
func (s *Service) leave(w http.ResponseWriter, r *http.Request) {
	a, ok := s.orgOf(w, r)
	if !ok {
		return
	}
	if a.Org.Personal {
		reply(w, http.StatusConflict, errorBody("Your personal space goes only with your account."))
		return
	}
	ctx := r.Context()
	err := pgx.BeginFunc(ctx, s.db, func(tx pgx.Tx) error {
		q := s.q.WithTx(tx)
		if err := q.LockOrganisation(ctx, a.Org.ID); err != nil {
			return err
		}
		if a.Role == "guest" {
			if _, err := q.RemoveGuest(ctx, queries.RemoveGuestParams{OrganisationID: a.Org.ID, UserID: a.Person.ID}); err != nil {
				return err
			}
			return s.audit(ctx, q, a, "people", "left", "was a Guest")
		}
		role, err := q.MemberRole(ctx, queries.MemberRoleParams{OrganisationID: a.Org.ID, UserID: a.Person.ID})
		if err != nil {
			return err
		}
		if role == queries.OrgRoleOwner {
			n, err := q.CountOwners(ctx, a.Org.ID)
			if err != nil {
				return err
			}
			if n <= 1 {
				return errRefused{http.StatusConflict, "You’re the only Owner of " + a.Org.Name + ". Hand ownership over first."}
			}
		}
		if _, err := q.RemoveMember(ctx, queries.RemoveMemberParams{OrganisationID: a.Org.ID, UserID: a.Person.ID}); err != nil {
			return err
		}
		return s.audit(ctx, q, a, "people", "left", "was "+roleWords(string(role)))
	})
	s.finish(w, "leave", err, map[string]bool{"left": true})
}

// GET /orgs/{org}/people → its members and Guests; and, for Admins and Owners, the invites waiting.
func (s *Service) people(w http.ResponseWriter, r *http.Request) {
	a, ok := s.orgOf(w, r)
	if !ok {
		return
	}
	if a.Role == "guest" {
		reply(w, http.StatusForbidden, errorBody("A Guest reads one project, and nothing else of "+a.Org.Name+"."))
		return
	}
	ctx := r.Context()
	ms, err := s.q.OrganisationMembers(ctx, a.Org.ID)
	if err != nil {
		s.fail(w, "people", err)
		return
	}
	gs, err := s.q.OrganisationGuests(ctx, a.Org.ID)
	if err != nil {
		s.fail(w, "people", err)
		return
	}
	members := make([]map[string]any, 0, len(ms))
	for _, m := range ms {
		members = append(members, map[string]any{"id": m.ID, "name": m.Name, "email": m.Email, "avatar": m.AvatarUrl, "initials": initials(m.Name),
			"role": m.Role, "since": m.CreatedAt, "way": m.FirstWay, "you": m.ID == a.Person.ID})
	}
	guests := make([]map[string]any, 0, len(gs))
	for _, g := range gs {
		guests = append(guests, map[string]any{"id": g.ID, "name": g.Name, "email": g.Email, "avatar": g.AvatarUrl, "initials": initials(g.Name),
			"project": map[string]string{"name": g.ProjectName, "slug": g.ProjectSlug}, "invited_as": g.InvitedAs, "since": g.CreatedAt, "way": g.FirstWay})
	}
	out := map[string]any{"organisation": orgJSON(a), "members": members, "guests": guests}
	if a.Manages() {
		is, err := s.q.PendingInvites(ctx, queries.PendingInvitesParams{OrganisationID: a.Org.ID, Now: s.cfg.Now()})
		if err != nil {
			s.fail(w, "invites", err)
			return
		}
		invites := make([]map[string]any, 0, len(is))
		for _, i := range is {
			invites = append(invites, map[string]any{"id": i.ID, "email": i.Email, "role": i.Role, "project": i.ProjectName,
				"invited_by": i.InvitedByName, "sent_at": i.SentAt, "expires_at": i.ExpiresAt})
		}
		out["invites"] = invites
	}
	reply(w, http.StatusOK, out)
}

// POST /orgs/{org}/people/{user}/role {"role": "admin" | "member"} → their role changed. Never
// one's own, and never an Owner's: ownership changes only by handing it over.
func (s *Service) changeRole(w http.ResponseWriter, r *http.Request) {
	a, ok := s.managerOf(w, r)
	if !ok {
		return
	}
	var in struct {
		Role string `json:"role"`
	}
	if !body(w, r, &in) {
		return
	}
	if in.Role != "admin" && in.Role != "member" {
		reply(w, http.StatusBadRequest, errorBody("A role is Admin or Member."))
		return
	}
	ctx := r.Context()
	err := pgx.BeginFunc(ctx, s.db, func(tx pgx.Tx) error {
		q := s.q.WithTx(tx)
		if err := q.LockOrganisation(ctx, a.Org.ID); err != nil {
			return err
		}
		m, ok, err := s.member(ctx, q, a, pathUser(r))
		switch {
		case err != nil:
			return err
		case !ok:
			return errRefused{http.StatusNotFound, ""}
		case m.ID == a.Person.ID:
			return errRefused{http.StatusConflict, "You can’t change your own role."}
		case m.Role == queries.OrgRoleOwner:
			return errRefused{http.StatusConflict, "An Owner’s role changes only by handing ownership over."}
		case string(m.Role) == in.Role:
			return nil
		}
		if _, err := q.SetRole(ctx, queries.SetRoleParams{OrganisationID: a.Org.ID, UserID: m.ID, Role: queries.OrgRole(in.Role)}); err != nil {
			return err
		}
		return s.audit(ctx, q, a, "people", "changed "+m.Name+"’s role", RoleName(string(m.Role))+" → "+RoleName(in.Role))
	})
	s.finish(w, "change role", err, map[string]string{"role": in.Role})
}

// POST /orgs/{org}/people/{user}/remove → no longer a member, from their next request. Never an Owner.
func (s *Service) removeMember(w http.ResponseWriter, r *http.Request) {
	a, ok := s.managerOf(w, r)
	if !ok {
		return
	}
	ctx := r.Context()
	err := pgx.BeginFunc(ctx, s.db, func(tx pgx.Tx) error {
		q := s.q.WithTx(tx)
		if err := q.LockOrganisation(ctx, a.Org.ID); err != nil {
			return err
		}
		m, ok, err := s.member(ctx, q, a, pathUser(r))
		switch {
		case err != nil:
			return err
		case !ok:
			return errRefused{http.StatusNotFound, ""}
		case m.ID == a.Person.ID:
			return errRefused{http.StatusConflict, "To leave " + a.Org.Name + ", choose Leave."}
		case m.Role == queries.OrgRoleOwner:
			return errRefused{http.StatusConflict, "An Owner can’t be removed. They can hand ownership over, then leave."}
		}
		if _, err := q.RemoveMember(ctx, queries.RemoveMemberParams{OrganisationID: a.Org.ID, UserID: m.ID}); err != nil {
			return err
		}
		return s.audit(ctx, q, a, "people", "removed "+m.Name, "was "+roleWords(string(m.Role)))
	})
	s.finish(w, "remove", err, map[string]bool{"removed": true})
}

// POST /orgs/{org}/guests/{user}/remove → that Guest reads none of the organisation's projects.
func (s *Service) removeGuest(w http.ResponseWriter, r *http.Request) {
	a, ok := s.managerOf(w, r)
	if !ok {
		return
	}
	ctx := r.Context()
	err := pgx.BeginFunc(ctx, s.db, func(tx pgx.Tx) error {
		q := s.q.WithTx(tx)
		gs, err := q.OrganisationGuests(ctx, a.Org.ID)
		if err != nil {
			return err
		}
		var on []string
		name := ""
		for _, g := range gs {
			if g.ID == pathUser(r) {
				on, name = append(on, g.ProjectName), g.Name
			}
		}
		if len(on) == 0 {
			return errRefused{http.StatusNotFound, ""}
		}
		if _, err := q.RemoveGuest(ctx, queries.RemoveGuestParams{OrganisationID: a.Org.ID, UserID: pathUser(r)}); err != nil {
			return err
		}
		return s.audit(ctx, q, a, "people", "removed "+name, "was a Guest on "+strings.Join(on, ", "))
	})
	s.finish(w, "remove guest", err, map[string]bool{"removed": true})
}

// inviteWords is what an invite makes someone: "a Guest on immich", "a Member".
func inviteWords(role, project string) string {
	if role == "guest" {
		return "a Guest on " + project
	}
	return roleWords(role)
}

func (s *Service) sendInvite(ctx context.Context, a Access, to, role, project, token string, until time.Time) {
	link := s.cfg.AppURL + "/invite#t=" + token
	what := inviteWords(role, project)
	reads := "every project of " + a.Org.Name
	if role == "guest" {
		reads = project + "’s documentation, and nothing else of " + a.Org.Name
	}
	msg := mail.Message{To: to, Subject: a.Person.Name + " invited you to " + a.Org.Name + " on archdoc", Text: a.Person.Name + " invited you to " +
		a.Org.Name + " as " + what + ". You’ll read " + reads + ".\n\n" + link + "\n\n" +
		"Sign in any way to accept: GitHub, or an email link. The account can use another email than this one.\n" +
		"The invite works once, until " + day(until) + ".\n"}
	if err := s.cfg.Mail.Send(ctx, msg); err != nil {
		s.cfg.Log.Error("sending an invite", "error", err.Error())
	}
}

// POST /orgs/{org}/invites {"email": …, "role": "admin" | "member" | "guest", "project": slug} → an
// invite, emailed. Never as Owner; a Guest's names the project.
func (s *Service) invite(w http.ResponseWriter, r *http.Request) {
	a, ok := s.managerOf(w, r)
	if !ok {
		return
	}
	if a.Org.Personal {
		reply(w, http.StatusConflict, errorBody("Your personal space is yours alone. Create an organisation to invite people."))
		return
	}
	var in struct {
		Email   string `json:"email"`
		Role    string `json:"role"`
		Project string `json:"project"`
	}
	if !body(w, r, &in) {
		return
	}
	email := cleanEmail(in.Email)
	if email == "" {
		reply(w, http.StatusBadRequest, errorBody("That doesn’t look like an email address."))
		return
	}
	if in.Role != "admin" && in.Role != "member" && in.Role != "guest" {
		reply(w, http.StatusBadRequest, errorBody("Invite as an Admin, a Member or a Guest."))
		return
	}
	ctx := r.Context()
	var project *int64
	projectName := ""
	if in.Role == "guest" {
		p, err := s.q.ProjectAt(ctx, queries.ProjectAtParams{OrganisationID: a.Org.ID, Slug: strings.ToLower(in.Project)})
		if err != nil || p.DeletedAt != nil {
			reply(w, http.StatusBadRequest, errorBody("Choose the project the Guest reads."))
			return
		}
		project, projectName = &p.ID, p.Name
	}
	now := s.cfg.Now()
	pending, err := s.q.PendingInvites(ctx, queries.PendingInvitesParams{OrganisationID: a.Org.ID, Now: now})
	if err != nil {
		s.fail(w, "invites", err)
		return
	}
	for _, p := range pending {
		if strings.EqualFold(p.Email, email) {
			reply(w, http.StatusConflict, errorBody(email+" already has an invite waiting. Resend it, or revoke it first."))
			return
		}
	}
	token, h := newToken()
	until := now.Add(InviteLasts)
	var inv queries.Invite
	err = pgx.BeginFunc(ctx, s.db, func(tx pgx.Tx) error {
		q := s.q.WithTx(tx)
		var err error
		inv, err = q.CreateInvite(ctx, queries.CreateInviteParams{OrganisationID: a.Org.ID, Email: email, Role: queries.InviteRole(in.Role),
			ProjectID: project, TokenHash: h, InvitedBy: &a.Person.ID, Now: now, ExpiresAt: until})
		if err != nil {
			return err
		}
		return s.audit(ctx, q, a, "people", "invited "+email, strings.TrimPrefix(strings.TrimPrefix(inviteWords(in.Role, projectName), "a "), "an "))
	})
	if err != nil {
		s.fail(w, "invite", err)
		return
	}
	s.sendInvite(ctx, a, email, in.Role, projectName, token, until)
	reply(w, http.StatusCreated, map[string]any{"id": inv.ID, "email": email, "expires_at": until})
}

func pathInvite(r *http.Request) int64 {
	id, _ := strconv.ParseInt(r.PathValue("id"), 10, 64)
	return id
}

// POST /orgs/{org}/invites/{id}/resend → sent again, with a new link; the old one stops working.
func (s *Service) resendInvite(w http.ResponseWriter, r *http.Request) {
	a, ok := s.managerOf(w, r)
	if !ok {
		return
	}
	ctx := r.Context()
	token, h := newToken()
	now := s.cfg.Now()
	until := now.Add(InviteLasts)
	inv, err := s.q.ResendInvite(ctx, queries.ResendInviteParams{ID: pathInvite(r), OrganisationID: a.Org.ID, TokenHash: h, Now: now, ExpiresAt: until})
	if errors.Is(err, pgx.ErrNoRows) {
		notFound(w)
		return
	}
	if err != nil {
		s.fail(w, "resend", err)
		return
	}
	project := ""
	if inv.ProjectID != nil {
		if p, err := s.projectByID(ctx, a, *inv.ProjectID); err == nil {
			project = p.Name
		}
	}
	if err := s.audit(ctx, s.q, a, "people", "sent the invite to "+inv.Email+" again", ""); err != nil {
		s.fail(w, "audit", err)
		return
	}
	s.sendInvite(ctx, a, inv.Email, string(inv.Role), project, token, until)
	reply(w, http.StatusOK, map[string]any{"email": inv.Email, "expires_at": until})
}

func (s *Service) projectByID(ctx context.Context, a Access, id int64) (queries.OrganisationProjectsRow, error) {
	rows, err := s.q.OrganisationProjects(ctx, a.Org.ID)
	if err != nil {
		return queries.OrganisationProjectsRow{}, err
	}
	for _, p := range rows {
		if p.ID == id {
			return p, nil
		}
	}
	return queries.OrganisationProjectsRow{}, pgx.ErrNoRows
}

// POST /orgs/{org}/invites/{id}/revoke → the link no longer works.
func (s *Service) revokeInvite(w http.ResponseWriter, r *http.Request) {
	a, ok := s.managerOf(w, r)
	if !ok {
		return
	}
	ctx := r.Context()
	inv, err := s.q.RevokeInvite(ctx, queries.RevokeInviteParams{ID: pathInvite(r), OrganisationID: a.Org.ID, Now: s.cfg.Now()})
	if errors.Is(err, pgx.ErrNoRows) {
		notFound(w)
		return
	}
	if err != nil {
		s.fail(w, "revoke", err)
		return
	}
	if err := s.audit(ctx, s.q, a, "people", "withdrew the invite to "+inv.Email, ""); err != nil {
		s.fail(w, "audit", err)
		return
	}
	reply(w, http.StatusOK, map[string]bool{"revoked": true})
}

// inviteState is what an invite can still do: "ok" to accept, or why not.
func inviteState(i queries.InviteByTokenRow, now time.Time) string {
	switch {
	case i.AcceptedAt != nil:
		return "used"
	case i.RevokedAt != nil:
		return "revoked"
	case !i.ExpiresAt.After(now), i.ProjectDeletedAt != nil:
		return "expired"
	}
	return "ok"
}

func inviteJSON(i queries.InviteByTokenRow, state string) map[string]any {
	out := map[string]any{"state": state, "organisation": map[string]string{"name": i.OrganisationName, "slug": i.OrganisationSlug},
		"invited_by": i.InvitedByName, "role": i.Role, "email": i.Email, "expires_at": i.ExpiresAt, "revoked_at": i.RevokedAt}
	if i.ProjectName != "" {
		out["project"] = map[string]string{"name": i.ProjectName, "slug": i.ProjectSlug}
	}
	return out
}

// POST /invites/peek {"token": …} → what the invite is, and whether it can still be accepted.
func (s *Service) peekInvite(w http.ResponseWriter, r *http.Request) {
	var in struct {
		Token string `json:"token"`
	}
	if !body(w, r, &in) {
		return
	}
	i, err := s.q.InviteByToken(r.Context(), hash(in.Token))
	if errors.Is(err, pgx.ErrNoRows) {
		reply(w, http.StatusNotFound, map[string]string{"error": "There’s no such invite.", "state": "unknown"})
		return
	}
	if err != nil {
		s.fail(w, "invite", err)
		return
	}
	reply(w, http.StatusOK, inviteJSON(i, inviteState(i, s.cfg.Now())))
}

// POST /invites/accept {"token": …} → the signed-in person joins as invited: a member, or a Guest of
// the project. Someone already in keeps the higher of the two roles.
func (s *Service) acceptInvite(w http.ResponseWriter, r *http.Request) {
	p, ok := s.Who(r)
	if !ok {
		reply(w, http.StatusUnauthorized, errorBody("Sign in to accept the invite."))
		return
	}
	var in struct {
		Token string `json:"token"`
	}
	if !body(w, r, &in) {
		return
	}
	ctx := r.Context()
	now := s.cfg.Now()
	i, err := s.q.InviteByToken(ctx, hash(in.Token))
	if errors.Is(err, pgx.ErrNoRows) {
		reply(w, http.StatusNotFound, map[string]string{"error": "There’s no such invite.", "state": "unknown"})
		return
	}
	if err != nil {
		s.fail(w, "invite", err)
		return
	}
	if st := inviteState(i, now); st != "ok" {
		reply(w, http.StatusGone, inviteJSON(i, st))
		return
	}
	way := "an email link"
	if ids, err := s.q.UserIdentities(ctx, p.ID); err == nil && len(ids) > 0 {
		if prov := ids[0].Provider; prov != queries.WayInEmail {
			way = map[queries.WayIn]string{queries.WayInGithub: "GitHub", queries.WayInGitlab: "GitLab", queries.WayInBitbucket: "Bitbucket"}[prov]
		}
	}
	a := Access{Person: p, Org: queries.Organisation{ID: i.OrganisationID, Name: i.OrganisationName, Slug: i.OrganisationSlug}}
	err = pgx.BeginFunc(ctx, s.db, func(tx pgx.Tx) error {
		q := s.q.WithTx(tx)
		if err := q.LockOrganisation(ctx, i.OrganisationID); err != nil {
			return err
		}
		n, err := q.AcceptInvite(ctx, queries.AcceptInviteParams{ID: i.ID, UserID: p.ID, Now: now})
		if err != nil {
			return err
		}
		if n == 0 {
			return errRefused{http.StatusGone, "This invite can’t be used any more."}
		}
		role, err := q.MemberRole(ctx, queries.MemberRoleParams{OrganisationID: i.OrganisationID, UserID: p.ID})
		member := err == nil
		if err != nil && !errors.Is(err, pgx.ErrNoRows) {
			return err
		}
		switch {
		case i.Role == queries.InviteRoleGuest:
			// A member already reads every project.
			if !member {
				if err := q.AddGuest(ctx, queries.AddGuestParams{ProjectID: *i.ProjectID, UserID: p.ID, InvitedAs: i.Email, Now: now}); err != nil {
					return err
				}
			}
		case member:
			if role == queries.OrgRoleMember && i.Role == queries.InviteRoleAdmin {
				if _, err := q.SetRole(ctx, queries.SetRoleParams{OrganisationID: i.OrganisationID, UserID: p.ID, Role: queries.OrgRoleAdmin}); err != nil {
					return err
				}
			}
		default:
			if err := q.AddMember(ctx, queries.AddMemberParams{OrganisationID: i.OrganisationID, UserID: p.ID, Role: queries.OrgRole(i.Role), Now: now}); err != nil {
				return err
			}
			if _, err := q.RemoveGuest(ctx, queries.RemoveGuestParams{OrganisationID: i.OrganisationID, UserID: p.ID}); err != nil {
				return err
			}
		}
		what := strings.TrimPrefix(strings.TrimPrefix(inviteWords(string(i.Role), i.ProjectName), "a "), "an ")
		return s.audit(ctx, q, a, "people", "accepted an invite", what+" · invited as "+i.Email+" · signed in as "+p.Email+", with "+way)
	})
	s.finish(w, "accept", err, map[string]string{"organisation": i.OrganisationSlug, "project": i.ProjectSlug})
}

// GET /orgs/{org}/audit[?kind=people|projects|versions][&before=id] → newest first, fifty at a time.
func (s *Service) auditLog(w http.ResponseWriter, r *http.Request) {
	a, ok := s.managerOf(w, r)
	if !ok {
		return
	}
	kind := r.URL.Query().Get("kind")
	if kind != "" && kind != "people" && kind != "projects" && kind != "versions" && kind != "organisation" {
		kind = ""
	}
	before, _ := strconv.ParseInt(r.URL.Query().Get("before"), 10, 64)
	const page = 50
	rows, err := s.q.AuditLog(r.Context(), queries.AuditLogParams{OrganisationID: a.Org.ID, Kind: kind, Before: before, Most: page})
	if err != nil {
		s.fail(w, "audit", err)
		return
	}
	entries := make([]map[string]any, 0, len(rows))
	for _, e := range rows {
		entries = append(entries, map[string]any{"id": e.ID, "at": e.At, "actor": e.ActorName, "initials": initials(e.ActorName),
			"kind": e.Kind, "action": e.Action, "detail": e.Detail})
	}
	out := map[string]any{"organisation": orgJSON(a), "entries": entries}
	if len(rows) == page {
		out["before"] = rows[len(rows)-1].ID
	}
	reply(w, http.StatusOK, out)
}

// A repository as a project names it: owner/name — GitLab's groups may nest — or a link to it.
var repoShape = regexp.MustCompile(`^[A-Za-z0-9_.-]+(/[A-Za-z0-9_.-]+)+$`)

func parseRepository(provider, s string) (owner, name string, ok bool) {
	s = strings.TrimSpace(s)
	for _, host := range []string{"https://github.com/", "https://gitlab.com/", "https://bitbucket.org/", "github.com/", "gitlab.com/", "bitbucket.org/"} {
		s = strings.TrimPrefix(s, host)
	}
	s = strings.TrimSuffix(strings.TrimSuffix(s, "/"), ".git")
	if !repoShape.MatchString(s) || strings.Contains(s, "..") {
		return "", "", false
	}
	parts := strings.Split(s, "/")
	if provider != "gitlab" && len(parts) != 2 {
		return "", "", false
	}
	return strings.Join(parts[:len(parts)-1], "/"), parts[len(parts)-1], true
}

var providerName = map[string]string{"github": "GitHub", "gitlab": "GitLab", "bitbucket": "Bitbucket"}

// freeProjectSlug is a project's address in its organisation, made free with -2, -3…
func freeProjectSlug(ctx context.Context, q *queries.Queries, org int64, name string) (string, error) {
	b := slug(name)
	if b == "" {
		b = "project"
	}
	for i := 1; ; i++ {
		try := b
		if i > 1 {
			try = b + "-" + strconv.Itoa(i)
		}
		taken, err := q.ProjectSlugTaken(ctx, queries.ProjectSlugTakenParams{OrganisationID: org, Slug: try})
		if err != nil || !taken {
			return try, err
		}
	}
}

// POST /orgs/{org}/projects {"name": …, "provider": …, "repository": "owner/name"} → a project,
// waiting for its first publish.
func (s *Service) createProject(w http.ResponseWriter, r *http.Request) {
	a, ok := s.managerOf(w, r)
	if !ok {
		return
	}
	var in struct {
		Name       string `json:"name"`
		Provider   string `json:"provider"`
		Repository string `json:"repository"`
	}
	if !body(w, r, &in) {
		return
	}
	name := strings.TrimSpace(in.Name)
	if name == "" || len(name) > 80 {
		reply(w, http.StatusBadRequest, errorBody("Give the project a name, up to 80 characters."))
		return
	}
	if in.Provider != "github" && in.Provider != "gitlab" && in.Provider != "bitbucket" {
		reply(w, http.StatusBadRequest, errorBody("Choose GitHub, GitLab or Bitbucket."))
		return
	}
	owner, repo, ok := parseRepository(in.Provider, in.Repository)
	if !ok {
		reply(w, http.StatusBadRequest, errorBody("Name the repository as owner/name."))
		return
	}
	ctx := r.Context()
	var p queries.Project
	err := pgx.BeginFunc(ctx, s.db, func(tx pgx.Tx) error {
		q := s.q.WithTx(tx)
		addr, err := freeProjectSlug(ctx, q, a.Org.ID, name)
		if err != nil {
			return err
		}
		p, err = q.CreateProject(ctx, queries.CreateProjectParams{PublicID: "prj_" + strings.ToLower(rand.Text()[:14]), OrganisationID: a.Org.ID,
			Name: name, Slug: addr, Provider: queries.RepoProvider(in.Provider), RepoOwner: owner, RepoName: repo, CreatedBy: &a.Person.ID, Now: s.cfg.Now()})
		if err != nil {
			return err
		}
		return s.audit(ctx, q, a, "projects", "created "+name, providerName[in.Provider]+" · "+owner+"/"+repo)
	})
	if err != nil {
		s.fail(w, "create project", err)
		return
	}
	reply(w, http.StatusCreated, map[string]string{"slug": p.Slug, "id": p.PublicID})
}

// projectOf is the request's project as its person may read it, or the answer already sent: 404 for
// no access, as for no project.
func (s *Service) projectOf(w http.ResponseWriter, r *http.Request) (Access, queries.OrganisationProjectsRow, bool) {
	p, ok := s.Who(r)
	if !ok {
		notFound(w)
		return Access{}, queries.OrganisationProjectsRow{}, false
	}
	a, pr, ok, err := s.AuthorizeProject(r.Context(), p, r.PathValue("org"), r.PathValue("project"))
	if err != nil {
		s.fail(w, "authorize", err)
		return a, queries.OrganisationProjectsRow{}, false
	}
	if !ok {
		notFound(w)
		return a, queries.OrganisationProjectsRow{}, false
	}
	row, err := s.projectByID(r.Context(), a, pr.ID)
	if err != nil {
		s.fail(w, "project", err)
		return a, row, false
	}
	return a, row, true
}

// GET /orgs/{org}/projects/{project} → the project.
func (s *Service) project(w http.ResponseWriter, r *http.Request) {
	a, p, ok := s.projectOf(w, r)
	if !ok {
		return
	}
	out := projectJSON(p)
	out["organisation"] = orgJSON(a)
	reply(w, http.StatusOK, out)
}

// POST /orgs/{org}/projects/{project}/rename {"name": …} → renamed; its address changes with it.
func (s *Service) renameProject(w http.ResponseWriter, r *http.Request) {
	a, p, ok := s.projectOf(w, r)
	if !ok {
		return
	}
	if !a.Manages() {
		reply(w, http.StatusForbidden, errorBody("Only Admins and Owners of "+a.Org.Name+" can do this."))
		return
	}
	if p.DeletedAt != nil {
		reply(w, http.StatusConflict, errorBody("Nothing can change while "+p.Name+" is deleted."))
		return
	}
	var in struct {
		Name string `json:"name"`
	}
	if !body(w, r, &in) {
		return
	}
	name := strings.TrimSpace(in.Name)
	if name == "" || len(name) > 80 {
		reply(w, http.StatusBadRequest, errorBody("Give the project a name, up to 80 characters."))
		return
	}
	addr := p.Slug
	ctx := r.Context()
	err := pgx.BeginFunc(ctx, s.db, func(tx pgx.Tx) error {
		q := s.q.WithTx(tx)
		if slug(name) != p.Slug {
			var err error
			if addr, err = freeProjectSlug(ctx, q, a.Org.ID, name); err != nil {
				return err
			}
		}
		if err := q.RenameProject(ctx, queries.RenameProjectParams{ID: p.ID, Name: name, Slug: addr}); err != nil {
			return err
		}
		return s.audit(ctx, q, a, "projects", "renamed "+p.Name, p.Name+" → "+name)
	})
	s.finish(w, "rename project", err, map[string]string{"slug": addr, "name": name})
}

// POST /orgs/{org}/projects/{project}/delete {"confirm": its name} → read-only for 30 days, then gone.
func (s *Service) deleteProject(w http.ResponseWriter, r *http.Request) {
	a, p, ok := s.projectOf(w, r)
	if !ok {
		return
	}
	if !a.Manages() {
		reply(w, http.StatusForbidden, errorBody("Only Admins and Owners of "+a.Org.Name+" can do this."))
		return
	}
	var in struct {
		Confirm string `json:"confirm"`
	}
	if !body(w, r, &in) {
		return
	}
	if in.Confirm != p.Name {
		reply(w, http.StatusBadRequest, errorBody("Type "+p.Name+" to confirm."))
		return
	}
	ctx := r.Context()
	now := s.cfg.Now()
	err := pgx.BeginFunc(ctx, s.db, func(tx pgx.Tx) error {
		q := s.q.WithTx(tx)
		n, err := q.DeleteProject(ctx, queries.DeleteProjectParams{ID: p.ID, Now: now, DeletedBy: &a.Person.ID})
		if err != nil {
			return err
		}
		if n == 0 {
			return errRefused{http.StatusConflict, p.Name + " is already deleted."}
		}
		return s.audit(ctx, q, a, "projects", "deleted "+p.Name, "read-only until "+day(now.Add(DeletedLasts))+", then gone")
	})
	s.finish(w, "delete project", err, map[string]any{"deleted": true, "read_only_until": now.Add(DeletedLasts)})
}

// Audit adds to the organisation's audit log, as the person of a's access: for endpoints outside
// this package. A failure is logged; the change it records stands.
func (s *Service) Audit(ctx context.Context, a Access, kind, action, detail string) {
	if err := s.audit(ctx, s.q, a, kind, action, detail); err != nil {
		s.cfg.Log.Error("audit", "error", err.Error())
	}
}
