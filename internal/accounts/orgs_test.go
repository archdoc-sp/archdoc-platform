package accounts

import (
	"bytes"
	"net/http"
	"strconv"
	"strings"
	"testing"
	"time"
)

func itoa(n int) string { return strconv.Itoa(n) }

// acme is Acme Labs: Ana its Owner, two projects, and whoever the test invites.
type acme struct {
	w   *world
	ana *browser
}

func newAcme(t *testing.T) acme {
	w := newWorld(t)
	b := w.browser()
	b.signInWithGitHub(ana, "/auth/github/start")
	b.post("/orgs", map[string]string{"name": "Acme Labs"}).want(t, http.StatusCreated, "Acme Labs")
	b.post("/orgs/acme-labs/projects", map[string]string{"name": "immich", "provider": "github", "repository": "acme-labs/immich"}).want(t, http.StatusCreated, "immich")
	b.post("/orgs/acme-labs/projects", map[string]string{"name": "billing-api", "provider": "gitlab", "repository": "https://gitlab.com/acme/platform/billing-api.git"}).want(t, http.StatusCreated, "billing-api")
	return acme{w: w, ana: b}
}

// join invites an address as a role and has a new browser accept it, signed in by an email link to
// accountEmail — which may differ from the address invited.
func (a acme) join(t *testing.T, invited, accountEmail, role, project string) *browser {
	t.Helper()
	a.ana.post("/orgs/acme-labs/invites", map[string]string{"email": invited, "role": role, "project": project}).want(t, http.StatusCreated, "invite "+invited)
	token := a.w.tokenIn(invited)
	b := a.w.browser()
	a.w.pass(2 * time.Minute)
	b.signInByEmail(accountEmail)
	b.post("/invites/accept", map[string]string{"token": token}).want(t, http.StatusOK, "accept "+invited)
	return b
}

// The one door: to someone outside — signed in elsewhere, or not at all — every endpoint of an
// organisation and its projects answers exactly what an organisation that does not exist answers.
func TestOutsidersSeeNothing(t *testing.T) {
	a := newAcme(t)
	member := a.join(t, "chen@acme.dev", "chen@acme.dev", "member", "")
	outsider := a.w.browser()
	outsider.signInByEmail("eve@evil.example")
	anonymous := a.w.browser()
	_ = member

	ids := map[string]string{"{user}": itoa(int(member.userID())), "{id}": "1"}
	endpoints := []struct{ method, path string }{
		{"GET", "/orgs/{org}"},
		{"POST", "/orgs/{org}/rename"},
		{"POST", "/orgs/{org}/delete"},
		{"POST", "/orgs/{org}/handover"},
		{"POST", "/orgs/{org}/leave"},
		{"GET", "/orgs/{org}/people"},
		{"POST", "/orgs/{org}/people/{user}/role"},
		{"POST", "/orgs/{org}/people/{user}/remove"},
		{"POST", "/orgs/{org}/guests/{user}/remove"},
		{"POST", "/orgs/{org}/invites"},
		{"POST", "/orgs/{org}/invites/{id}/resend"},
		{"POST", "/orgs/{org}/invites/{id}/revoke"},
		{"GET", "/orgs/{org}/audit"},
		{"POST", "/orgs/{org}/projects"},
		{"GET", "/orgs/{org}/projects/immich"},
		{"POST", "/orgs/{org}/projects/immich/rename"},
		{"POST", "/orgs/{org}/projects/immich/delete"},
	}
	bodies := map[string]any{"/rename": map[string]string{"name": "Mine"}, "/delete": map[string]string{"confirm": "Acme Labs"},
		"/role": map[string]string{"role": "admin"}, "/invites": map[string]string{"email": "x@evil.example", "role": "admin"},
		"/projects": map[string]string{"name": "x", "provider": "github", "repository": "a/b"}, "/handover": map[string]int{"user": 1}}
	for _, e := range endpoints {
		var in any = map[string]string{}
		for suffix, b := range bodies {
			if strings.HasSuffix(e.path, suffix) {
				in = b
			}
		}
		path := e.path
		for k, v := range ids {
			path = strings.ReplaceAll(path, k, v)
		}
		none := outsider.do(e.method, strings.ReplaceAll(path, "{org}", "no-such-org"), in)
		for who, b := range map[string]*browser{"an outsider": outsider, "no one": anonymous} {
			got := b.do(e.method, strings.ReplaceAll(path, "{org}", "acme-labs"), in)
			if got.code != http.StatusNotFound || !bytes.Equal(got.raw, none.raw) {
				t.Errorf("%s %s, asked by %s: %d %s — want what no organisation answers, %d %s", e.method, e.path, who, got.code, got.raw, none.code, none.raw)
			}
		}
	}
	// Nothing changed behind the 404s.
	org := a.ana.get("/orgs/acme-labs").want(t, http.StatusOK, "the owner")
	if org.str("name") != "Acme Labs" || len(org.list("projects")) != 2 {
		t.Errorf("after the outsiders: %s", org.raw)
	}
}

// A Guest reads the one project, and nothing else: the other project looks like no project.
func TestGuestReadsOneProject(t *testing.T) {
	a := newAcme(t)
	// Invited at a work address, accepted with another.
	dana := a.join(t, "d.park@northwind.example", "dana.park@gmail.com", "guest", "immich")
	org := dana.get("/orgs/acme-labs").want(t, http.StatusOK, "a guest's organisation")
	if org.str("role") != "guest" || len(org.list("projects")) != 1 || org.list("projects")[0].(map[string]any)["slug"] != "immich" {
		t.Errorf("a guest's view: %s", org.raw)
	}
	if _, ok := org.body["counts"]; ok {
		t.Error("a guest sees the organisation's counts")
	}
	dana.get("/orgs/acme-labs/projects/immich").want(t, http.StatusOK, "their project")
	other := dana.get("/orgs/acme-labs/projects/billing-api")
	none := dana.get("/orgs/acme-labs/projects/no-such-project")
	if other.code != http.StatusNotFound || !bytes.Equal(other.raw, none.raw) {
		t.Errorf("another project: %d %s", other.code, other.raw)
	}
	dana.get("/orgs/acme-labs/people").want(t, http.StatusForbidden, "people, for a guest")
	dana.get("/orgs/acme-labs/audit").want(t, http.StatusForbidden, "the audit log, for a guest")

	people := a.ana.get("/orgs/acme-labs/people").want(t, http.StatusOK, "people")
	g := people.list("guests")
	if len(g) != 1 || g[0].(map[string]any)["invited_as"] != "d.park@northwind.example" || g[0].(map[string]any)["email"] != "dana.park@gmail.com" {
		t.Errorf("guests: %v", g)
	}
	log := a.ana.get("/orgs/acme-labs/audit?kind=people").list("entries")
	if e := log[0].(map[string]any); e["action"] != "accepted an invite" ||
		e["detail"] != "Guest on immich · invited as d.park@northwind.example · signed in as dana.park@gmail.com, with an email link" {
		t.Errorf("who accepted, and with which address: %v", e)
	}

	// Removed, the next request finds nothing.
	a.ana.post("/orgs/acme-labs/guests/"+itoa(int(dana.userID()))+"/remove", nil).want(t, http.StatusOK, "remove the guest")
	dana.get("/orgs/acme-labs/projects/immich").want(t, http.StatusNotFound, "after removal")
}

// Membership is read on every request: a member removed loses access on the next one.
func TestRemovedMemberLosesAccess(t *testing.T) {
	a := newAcme(t)
	chen := a.join(t, "chen@acme.dev", "chen@acme.dev", "member", "")
	chen.get("/orgs/acme-labs").want(t, http.StatusOK, "a member")
	chen.get("/orgs/acme-labs/projects/billing-api").want(t, http.StatusOK, "every project")
	a.ana.post("/orgs/acme-labs/people/"+itoa(int(chen.userID()))+"/remove", nil).want(t, http.StatusOK, "remove")
	chen.get("/orgs/acme-labs").want(t, http.StatusNotFound, "the next request")
	chen.get("/orgs/acme-labs/projects/immich").want(t, http.StatusNotFound, "the next request")
	if !chen.signedIn() {
		t.Error("removing a member signed them out — the session is who they are, not what they may do")
	}
}

// What each role may do (platform-plan §8.4).
func TestRoles(t *testing.T) {
	a := newAcme(t)
	chen := a.join(t, "chen@acme.dev", "chen@acme.dev", "member", "")
	ben := a.join(t, "ben@acme.dev", "ben@acme.dev", "admin", "")
	chenID, benID, anaID := itoa(int(chen.userID())), itoa(int(ben.userID())), itoa(int(a.ana.userID()))

	// A Member reads; manages nothing.
	people := chen.get("/orgs/acme-labs/people").want(t, http.StatusOK, "a member reads people")
	if _, ok := people.body["invites"]; ok {
		t.Error("a member sees the invites waiting")
	}
	chen.post("/orgs/acme-labs/invites", map[string]string{"email": "x@acme.dev", "role": "member"}).want(t, http.StatusForbidden, "a member invites")
	chen.post("/orgs/acme-labs/projects", map[string]string{"name": "x", "provider": "github", "repository": "a/b"}).want(t, http.StatusForbidden, "a member creates a project")
	chen.get("/orgs/acme-labs/audit").want(t, http.StatusForbidden, "a member reads the audit log")
	chen.post("/orgs/acme-labs/projects/immich/delete", map[string]string{"confirm": "immich"}).want(t, http.StatusForbidden, "a member deletes a project")

	// An Admin manages below Owner, and never the Owner.
	ben.post("/orgs/acme-labs/people/"+chenID+"/role", map[string]string{"role": "admin"}).want(t, http.StatusOK, "an admin promotes")
	ben.post("/orgs/acme-labs/people/"+chenID+"/role", map[string]string{"role": "member"}).want(t, http.StatusOK, "an admin demotes")
	ben.post("/orgs/acme-labs/people/"+anaID+"/role", map[string]string{"role": "member"}).want(t, http.StatusConflict, "an admin demotes the owner")
	ben.post("/orgs/acme-labs/people/"+anaID+"/remove", nil).want(t, http.StatusConflict, "an admin removes the owner")
	ben.post("/orgs/acme-labs/people/"+benID+"/role", map[string]string{"role": "member"}).want(t, http.StatusConflict, "one's own role")
	ben.post("/orgs/acme-labs/people/"+chenID+"/role", map[string]string{"role": "owner"}).want(t, http.StatusBadRequest, "made an owner")
	ben.post("/orgs/acme-labs/invites", map[string]string{"email": "o@acme.dev", "role": "owner"}).want(t, http.StatusBadRequest, "invited as owner")
	ben.post("/orgs/acme-labs/handover", map[string]any{"user": chen.userID()}).want(t, http.StatusForbidden, "an admin hands over")
	ben.post("/orgs/acme-labs/delete", map[string]string{"confirm": "Acme Labs"}).want(t, http.StatusForbidden, "an admin deletes the organisation")

	// The last Owner can't leave; handing over makes them an Admin, who can.
	a.ana.post("/orgs/acme-labs/leave", nil).want(t, http.StatusConflict, "the last owner leaves")
	a.ana.post("/orgs/acme-labs/handover", map[string]any{"user": ben.userID()}).want(t, http.StatusOK, "hand over")
	if r := a.ana.get("/orgs/acme-labs").str("role"); r != "admin" {
		t.Errorf("after handing over, Ana is %q", r)
	}
	if r := ben.get("/orgs/acme-labs").str("role"); r != "owner" {
		t.Errorf("after handing over, Ben is %q", r)
	}
	a.ana.post("/orgs/acme-labs/leave", nil).want(t, http.StatusOK, "the old owner leaves")
	a.ana.get("/orgs/acme-labs").want(t, http.StatusNotFound, "after leaving")

	// Personal spaces stay their person's.
	personal := chen.personal()
	chen.post("/orgs/"+personal+"/invites", map[string]string{"email": "x@acme.dev", "role": "member"}).want(t, http.StatusConflict, "invite into a personal space")
	chen.post("/orgs/"+personal+"/leave", nil).want(t, http.StatusConflict, "leave one's personal space")
	chen.post("/orgs/"+personal+"/projects", map[string]string{"name": "notes", "provider": "github", "repository": "chen/notes"}).want(t, http.StatusCreated, "a project in one's personal space")
}

// Invites: single-use, seven days, revocable, sent again with a new link.
func TestInvites(t *testing.T) {
	a := newAcme(t)
	a.ana.post("/orgs/acme-labs/invites", map[string]string{"email": "farah@acme.dev", "role": "member"}).want(t, http.StatusCreated, "invite")
	m, _ := a.w.out.Last("farah@acme.dev")
	if m.Subject != "Ana Ruiz invited you to Acme Labs on archdoc" || !strings.Contains(m.Text, "as a Member") || !strings.Contains(m.Text, app+"/invite#t=") {
		t.Errorf("the invite email: %s\n%s", m.Subject, m.Text)
	}
	a.ana.post("/orgs/acme-labs/invites", map[string]string{"email": "FARAH@acme.dev", "role": "admin"}).want(t, http.StatusConflict, "invited twice")
	first := a.w.tokenIn("farah@acme.dev")

	peek := a.w.browser().post("/invites/peek", map[string]string{"token": first}).want(t, http.StatusOK, "peek, signed out")
	if peek.str("state") != "ok" || peek.str("invited_by") != "Ana Ruiz" || peek.obj("organisation")["name"] != "Acme Labs" {
		t.Errorf("peek: %s", peek.raw)
	}
	a.w.browser().post("/invites/accept", map[string]string{"token": first}).want(t, http.StatusUnauthorized, "accept, signed out")

	pending := a.ana.get("/orgs/acme-labs/people").list("invites")
	id := itoa(int(pending[0].(map[string]any)["id"].(float64)))
	a.w.pass(2 * time.Minute)
	a.ana.post("/orgs/acme-labs/invites/"+id+"/resend", nil).want(t, http.StatusOK, "resend")
	second := a.w.tokenIn("farah@acme.dev")
	if second == first {
		t.Fatal("resent with the same link")
	}
	if p := a.w.browser().post("/invites/peek", map[string]string{"token": first}); p.code != http.StatusNotFound {
		t.Errorf("the old link after resending: %d", p.code)
	}
	farah := a.w.browser()
	farah.signInByEmail("farah@acme.dev")
	farah.post("/invites/accept", map[string]string{"token": second}).want(t, http.StatusOK, "accept")
	if r := farah.get("/orgs/acme-labs").str("role"); r != "member" {
		t.Errorf("after accepting: %q", r)
	}
	if a := farah.post("/invites/accept", map[string]string{"token": second}); a.code != http.StatusGone || a.str("state") != "used" {
		t.Errorf("accepted twice: %d %s", a.code, a.raw)
	}

	// Revoked, and expired.
	a.ana.post("/orgs/acme-labs/invites", map[string]string{"email": "eli@northwind.example", "role": "guest", "project": "billing-api"}).want(t, http.StatusCreated, "a guest invite")
	eli := a.w.tokenIn("eli@northwind.example")
	for _, p := range a.ana.get("/orgs/acme-labs/people").list("invites") {
		if p.(map[string]any)["email"] == "eli@northwind.example" {
			a.ana.post("/orgs/acme-labs/invites/"+itoa(int(p.(map[string]any)["id"].(float64)))+"/revoke", nil).want(t, http.StatusOK, "revoke")
		}
	}
	if p := farah.post("/invites/accept", map[string]string{"token": eli}); p.code != http.StatusGone || p.str("state") != "revoked" {
		t.Errorf("a revoked invite: %d %s", p.code, p.raw)
	}
	a.ana.post("/orgs/acme-labs/invites", map[string]string{"email": "gus@acme.dev", "role": "member"}).want(t, http.StatusCreated, "invite gus")
	gus := a.w.tokenIn("gus@acme.dev")
	a.w.pass(InviteLasts + time.Minute)
	if p := a.w.browser().post("/invites/peek", map[string]string{"token": gus}); p.str("state") != "expired" {
		t.Errorf("after seven days: %s", p.raw)
	}
	if n := len(a.ana.get("/orgs/acme-labs/people").list("invites")); n != 0 {
		t.Errorf("%d invites still listed as waiting", n)
	}
	a.ana.post("/orgs/acme-labs/invites", map[string]string{"email": "guest@x.example", "role": "guest", "project": "nothing"}).want(t, http.StatusBadRequest, "a guest without a project")

	// A Guest later invited as a Member reads everything, and is no longer a Guest.
	a.ana.post("/orgs/acme-labs/invites", map[string]string{"email": "dana@x.example", "role": "guest", "project": "immich"}).want(t, http.StatusCreated, "dana as guest")
	asGuest := a.w.tokenIn("dana@x.example")
	dana := a.w.browser()
	dana.signInByEmail("dana@x.example")
	dana.post("/invites/accept", map[string]string{"token": asGuest}).want(t, http.StatusOK, "accept as guest")
	a.ana.post("/orgs/acme-labs/invites", map[string]string{"email": "dana@x.example", "role": "member"}).want(t, http.StatusCreated, "dana as member")
	dana.post("/invites/accept", map[string]string{"token": a.w.tokenIn("dana@x.example")}).want(t, http.StatusOK, "accept as member")
	if org := dana.get("/orgs/acme-labs"); org.str("role") != "member" || len(org.list("projects")) != 2 {
		t.Errorf("a guest made a member: %s", org.raw)
	}
	if g := a.ana.get("/orgs/acme-labs/people").list("guests"); len(g) != 0 {
		t.Errorf("still a guest: %v", g)
	}
}

// A rename keeps the old address working; the audit log has it, newest first, by kind.
func TestRenameAndAudit(t *testing.T) {
	a := newAcme(t)
	r := a.ana.post("/orgs/acme-labs/rename", map[string]string{"name": "Acme Corp"}).want(t, http.StatusOK, "rename")
	if r.str("slug") != "acme-corp" {
		t.Errorf("new address: %s", r.raw)
	}
	if old := a.ana.get("/orgs/acme-labs"); old.code != http.StatusOK || old.str("slug") != "acme-corp" {
		t.Errorf("the old address after a rename: %d %s", old.code, old.raw)
	}
	// Back to the first name: its own address again, not acme-labs-2.
	if r := a.ana.post("/orgs/acme-corp/rename", map[string]string{"name": "Acme Labs"}); r.str("slug") != "acme-labs" {
		t.Errorf("renamed back: %s", r.raw)
	}
	// Another organisation can't take an address this one had.
	w := a.w.browser()
	w.signInByEmail("zed@acme.dev")
	if o := w.post("/orgs", map[string]string{"name": "Acme Corp"}); o.str("slug") != "acme-corp-2" {
		t.Errorf("an address another had: %s", o.raw)
	}

	all := a.ana.get("/orgs/acme-labs/audit").list("entries")
	var actions []string
	for _, e := range all {
		actions = append(actions, e.(map[string]any)["action"].(string))
	}
	want := []string{"renamed the organisation", "renamed the organisation", "created billing-api", "created immich", "created Acme Labs"}
	if strings.Join(actions, "|") != strings.Join(want, "|") {
		t.Errorf("the log:\n got %v\nwant %v", actions, want)
	}
	projects := a.ana.get("/orgs/acme-labs/audit?kind=projects").list("entries")
	if len(projects) != 2 || projects[1].(map[string]any)["detail"] != "GitHub · acme-labs/immich" {
		t.Errorf("by kind: %v", projects)
	}
}

// Projects: a repository named as owner/name or by its link; renamed, its address with it; deleted,
// read-only for thirty days and changing nothing.
func TestProjects(t *testing.T) {
	a := newAcme(t)
	p := a.ana.get("/orgs/acme-labs/projects/billing-api").want(t, http.StatusOK, "a project")
	if p.str("repository") != "acme/platform/billing-api" || !strings.HasPrefix(p.str("id"), "prj_") || p.body["repository_id"] != nil {
		t.Errorf("a GitLab project, unbound: %s", p.raw)
	}
	for _, bad := range []map[string]string{
		{"name": "x", "provider": "github", "repository": "just-a-name"},
		{"name": "x", "provider": "github", "repository": "a/b/c"},
		{"name": "x", "provider": "github", "repository": "../etc/passwd"},
		{"name": "x", "provider": "svn", "repository": "a/b"},
		{"name": " ", "provider": "github", "repository": "a/b"},
	} {
		if r := a.ana.post("/orgs/acme-labs/projects", bad); r.code != http.StatusBadRequest {
			t.Errorf("%v: %d", bad, r.code)
		}
	}
	a.ana.post("/orgs/acme-labs/projects", map[string]string{"name": "immich", "provider": "github", "repository": "acme-labs/immich-2"})
	if a.ana.get("/orgs/acme-labs/projects/immich-2").code != http.StatusOK {
		t.Error("a second immich has no address of its own")
	}
	r := a.ana.post("/orgs/acme-labs/projects/billing-api/rename", map[string]string{"name": "Billing API"}).want(t, http.StatusOK, "rename")
	if r.str("slug") != "billing-api" {
		t.Errorf("a rename to the same address: %s", r.raw)
	}
	a.ana.post("/orgs/acme-labs/projects/immich/delete", map[string]string{"confirm": "wrong"}).want(t, http.StatusBadRequest, "delete, unconfirmed")
	d := a.ana.post("/orgs/acme-labs/projects/immich/delete", map[string]string{"confirm": "immich"}).want(t, http.StatusOK, "delete")
	until, _ := time.Parse(time.RFC3339, d.str("read_only_until"))
	if !until.Equal(a.w.clock().Add(DeletedLasts)) {
		t.Errorf("read-only until %v", until)
	}
	a.ana.post("/orgs/acme-labs/projects/immich/rename", map[string]string{"name": "x"}).want(t, http.StatusConflict, "rename a deleted project")
	gone := a.ana.get("/orgs/acme-labs/projects/immich").want(t, http.StatusOK, "a deleted project still reads")
	if gone.body["read_only_until"] == nil {
		t.Error("a deleted project doesn't say until when")
	}
	a.ana.post("/orgs/acme-labs/invites", map[string]string{"email": "g@x.example", "role": "guest", "project": "immich"}).want(t, http.StatusBadRequest, "a guest on a deleted project")
}

// Deleting an organisation: typed name; Owners only; everything in it, at once.
func TestDeleteOrganisation(t *testing.T) {
	a := newAcme(t)
	chen := a.join(t, "chen@acme.dev", "chen@acme.dev", "member", "")
	a.ana.post("/orgs/acme-labs/delete", map[string]string{"confirm": "acme labs"}).want(t, http.StatusBadRequest, "the name, mistyped")
	a.ana.post("/orgs/acme-labs/delete", map[string]string{"confirm": "Acme Labs"}).want(t, http.StatusOK, "delete")
	chen.get("/orgs/acme-labs").want(t, http.StatusNotFound, "a member, after")
	a.ana.get("/orgs/acme-labs").want(t, http.StatusNotFound, "the owner, after")
	if orgs := chen.me().list("organisations"); len(orgs) != 1 {
		t.Errorf("chen still belongs to %v", orgs)
	}
	a.ana.post("/orgs/"+a.ana.personal()+"/delete", map[string]string{"confirm": "Ana Ruiz"}).want(t, http.StatusConflict, "a personal space")
}

// Where someone belongs says how many projects each place shows them — for Start's list of spaces:
// all of an organisation's to a member, a deleted one not at all, and to a Guest the one they read.
func TestMeCountsProjects(t *testing.T) {
	a := newAcme(t)
	counts := func(b *browser) map[string]float64 {
		out := map[string]float64{}
		for _, o := range b.me().list("organisations") {
			m := o.(map[string]any)
			out[m["name"].(string)] = m["projects"].(float64)
		}
		return out
	}
	if got := counts(a.ana); got["Acme Labs"] != 2 || len(got) != 2 {
		t.Errorf("Ana's: %v — Acme Labs' two, and her personal space's none", got)
	}
	a.ana.post("/orgs/acme-labs/projects/immich/delete", map[string]string{"confirm": "immich"}).want(t, http.StatusOK, "delete immich")
	if got := counts(a.ana); got["Acme Labs"] != 1 {
		t.Errorf("after a delete: %v", got)
	}
	eli := a.join(t, "eli@northwind.example", "eli@northwind.example", "guest", "billing-api")
	if got := counts(eli); got["Acme Labs"] != 1 {
		t.Errorf("a Guest's: %v — the one project they read", got)
	}
}
