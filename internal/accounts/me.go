package accounts

import (
	"net/http"
	"strconv"

	"github.com/jackc/pgx/v5"

	"github.com/cruzambrociogl/archdoc-platform/internal/mail"
	"github.com/cruzambrociogl/archdoc-platform/internal/queries"
)

// GET /me → who is signed in, their ways in, and where they belong; or {"signed_in": false}.
func (s *Service) me(w http.ResponseWriter, r *http.Request) {
	p, ok := s.Who(r)
	if !ok {
		reply(w, http.StatusOK, map[string]bool{"signed_in": false})
		return
	}
	ctx := r.Context()
	ids, err := s.q.UserIdentities(ctx, p.ID)
	if err != nil {
		s.fail(w, "me", err)
		return
	}
	orgs, err := s.q.UserOrganisations(ctx, p.ID)
	if err != nil {
		s.fail(w, "me", err)
		return
	}
	now := s.cfg.Now()
	sessions, err := s.q.CountUserSessions(ctx, queries.CountUserSessionsParams{UserID: p.ID, Now: now, IdleSince: now.Add(-SessionIdle)})
	if err != nil {
		s.fail(w, "me", err)
		return
	}
	sole, err := s.q.SoleOwnerOf(ctx, p.ID)
	if err != nil {
		s.fail(w, "me", err)
		return
	}
	ways := make([]map[string]any, 0, len(ids))
	for _, i := range ids {
		ways = append(ways, map[string]any{"id": i.ID, "provider": i.Provider, "login": i.Login, "email": i.Email, "since": i.CreatedAt})
	}
	counts, err := s.q.ProjectCounts(ctx, p.ID)
	if err != nil {
		s.fail(w, "me", err)
		return
	}
	projects := map[int64]int64{}
	for _, c := range counts {
		projects[c.OrganisationID] = c.Projects
	}
	belongs := make([]map[string]any, 0, len(orgs))
	for _, o := range orgs {
		belongs = append(belongs, map[string]any{"slug": o.Slug, "name": o.Name, "personal": o.Personal, "role": o.Role, "projects": projects[o.ID]})
	}
	soleOf := make([]map[string]string, 0, len(sole))
	for _, o := range sole {
		soleOf = append(soleOf, map[string]string{"slug": o.Slug, "name": o.Name})
	}
	reply(w, http.StatusOK, map[string]any{
		"signed_in": true,
		"user":      map[string]any{"id": p.ID, "name": p.Name, "email": p.Email, "avatar": p.Avatar, "initials": initials(p.Name)},
		"ways":      ways, "organisations": belongs, "sessions": sessions, "sole_owner_of": soleOf,
	})
}

// POST /me/ways/{id}/remove → that way in removed; never the last.
func (s *Service) removeWay(w http.ResponseWriter, r *http.Request) {
	p, ok := s.Who(r)
	if !ok {
		reply(w, http.StatusUnauthorized, errorBody("You’re not signed in."))
		return
	}
	id, err := strconv.ParseInt(r.PathValue("id"), 10, 64)
	if err != nil {
		notFound(w)
		return
	}
	ids, err := s.q.UserIdentities(r.Context(), p.ID)
	if err != nil {
		s.fail(w, "ways", err)
		return
	}
	mine := false
	for _, i := range ids {
		mine = mine || i.ID == id
	}
	if !mine {
		notFound(w)
		return
	}
	n, err := s.q.DeleteIdentity(r.Context(), queries.DeleteIdentityParams{ID: id, UserID: p.ID})
	if err != nil {
		s.fail(w, "ways", err)
		return
	}
	if n == 0 {
		reply(w, http.StatusConflict, errorBody("This is your only way in. Add another before you remove it."))
		return
	}
	for _, i := range ids {
		if i.ID == id {
			s.tell(r.Context(), p.ID, "A way into your archdoc account was removed",
				"You can no longer sign in to archdoc with "+wayWords(i)+". Your other ways in still work.")
		}
	}
	reply(w, http.StatusOK, map[string]bool{"removed": true})
}

// POST /me/delete → the account gone at once: its sessions, ways in, memberships and personal space.
// Refused while it is the only Owner of an organisation, which must always have one.
func (s *Service) deleteAccount(w http.ResponseWriter, r *http.Request) {
	p, ok := s.Who(r)
	if !ok {
		reply(w, http.StatusUnauthorized, errorBody("You’re not signed in."))
		return
	}
	ctx := r.Context()
	now := s.cfg.Now()
	var sole []queries.SoleOwnerOfRow
	var gone []int64
	err := pgx.BeginFunc(ctx, s.db, func(tx pgx.Tx) error {
		q := s.q.WithTx(tx)
		orgs, err := q.UserOrganisations(ctx, p.ID)
		if err != nil {
			return err
		}
		for _, o := range orgs {
			if err := q.LockOrganisation(ctx, o.ID); err != nil {
				return err
			}
		}
		if sole, err = q.SoleOwnerOf(ctx, p.ID); err != nil || len(sole) > 0 {
			return err
		}
		for _, o := range orgs {
			if o.Personal {
				continue
			}
			if err := q.AddAudit(ctx, queries.AddAuditParams{OrganisationID: o.ID, ActorID: &p.ID, ActorName: p.Name, Kind: "people",
				Action: "deleted their account", Detail: "was " + roleWords(o.Role), Now: now}); err != nil {
				return err
			}
		}
		personal, err := q.PersonalOrganisations(ctx, p.ID)
		if err != nil {
			return err
		}
		for _, id := range personal {
			if rows, err := q.OrganisationProjects(ctx, id); err == nil {
				for _, p := range rows {
					gone = append(gone, p.ID)
				}
			}
			if err := q.DeleteOrganisation(ctx, id); err != nil {
				return err
			}
		}
		return q.DeleteUser(ctx, p.ID)
	})
	if err != nil {
		s.fail(w, "delete account", err)
		return
	}
	if len(sole) > 0 {
		names := make([]map[string]string, 0, len(sole))
		for _, o := range sole {
			names = append(names, map[string]string{"slug": o.Slug, "name": o.Name})
		}
		reply(w, http.StatusConflict, map[string]any{"error": "You’re the only Owner of " + sole[0].Name + ". Hand ownership over, or delete it, first.", "organisations": names})
		return
	}
	s.purge(ctx, gone)
	if p.Email != "" {
		s.cfg.Mail.Send(ctx, mail.Message{To: p.Email, Subject: "Your archdoc account was deleted",
			Text: "Your archdoc account, its sessions, its ways in, its memberships and its personal space were deleted, as you asked. Nothing of it can be brought back.\n"})
	}
	clearCookie(w, SessionCookie)
	reply(w, http.StatusOK, map[string]bool{"deleted": true})
}

// roleWords is a role as a sentence says it: "an Owner", "a Guest".
func roleWords(role string) string {
	switch role {
	case "owner":
		return "an Owner"
	case "admin":
		return "an Admin"
	case "member":
		return "a Member"
	}
	return "a Guest"
}

// RoleName is a role as the screens write it.
func RoleName(role string) string {
	switch role {
	case "owner":
		return "Owner"
	case "admin":
		return "Admin"
	case "member":
		return "Member"
	}
	return "Guest"
}

// wayWords is a way in as an email names it: "GitHub (ana-ruiz)", "an email link to ana@acme.dev".
func wayWords(i queries.Identity) string {
	if i.Provider == queries.WayInEmail {
		return "an email link to " + i.Email
	}
	if i.Login != "" {
		return wayName[string(i.Provider)] + " (" + i.Login + ")"
	}
	return wayName[string(i.Provider)]
}
