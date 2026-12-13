package accounts

import (
	"net/http"

	"github.com/cruzambrociogl/archdoc-platform/internal/queries"
)

// The emails a person chooses (accounts-design §3, B8): sign-in links, invites and changes to their
// account always come; an Admin or Owner chooses whether to hear that a publish was refused — the first
// in a row — and that a project stopped updating — once, at 40 days — and can stop either for one project.

// GET /me/emails → the two switches, and the projects they manage, each said whether stopped.
func (s *Service) emails(w http.ResponseWriter, r *http.Request) {
	p, ok := s.Who(r)
	if !ok {
		reply(w, http.StatusUnauthorized, errorBody("You’re not signed in."))
		return
	}
	set, err := s.q.EmailSettings(r.Context(), p.ID)
	if err != nil {
		s.fail(w, "emails", err)
		return
	}
	rows, err := s.q.ManagedProjects(r.Context(), p.ID)
	if err != nil {
		s.fail(w, "emails", err)
		return
	}
	projects := make([]map[string]any, 0, len(rows))
	for _, pr := range rows {
		projects = append(projects, map[string]any{"id": pr.PublicID, "name": pr.Name, "slug": pr.Slug, "provider": pr.Provider,
			"organisation": map[string]string{"name": pr.OrganisationName, "slug": pr.OrganisationSlug}, "muted": pr.Muted})
	}
	reply(w, http.StatusOK, map[string]any{"refused": set.Refused, "stale": set.Stale, "manages": len(rows) > 0, "projects": projects})
}

// POST /me/emails {"refused": bool, "stale": bool} → the switches.
func (s *Service) setEmails(w http.ResponseWriter, r *http.Request) {
	p, ok := s.Who(r)
	if !ok {
		reply(w, http.StatusUnauthorized, errorBody("You’re not signed in."))
		return
	}
	set, err := s.q.EmailSettings(r.Context(), p.ID)
	if err != nil {
		s.fail(w, "emails", err)
		return
	}
	in := struct {
		Refused *bool `json:"refused"`
		Stale   *bool `json:"stale"`
	}{}
	if !body(w, r, &in) {
		return
	}
	if in.Refused != nil {
		set.Refused = *in.Refused
	}
	if in.Stale != nil {
		set.Stale = *in.Stale
	}
	if err := s.q.SetEmailSettings(r.Context(), queries.SetEmailSettingsParams{UserID: p.ID, Refused: set.Refused, Stale: set.Stale}); err != nil {
		s.fail(w, "emails", err)
		return
	}
	reply(w, http.StatusOK, map[string]bool{"refused": set.Refused, "stale": set.Stale})
}

// POST /me/emails/projects/{prj_…} {"muted": bool} → stopped for that project, or sent again. Only a
// project the person manages: anyone else's is nothing there.
func (s *Service) muteProject(w http.ResponseWriter, r *http.Request) {
	p, ok := s.Who(r)
	if !ok {
		reply(w, http.StatusUnauthorized, errorBody("You’re not signed in."))
		return
	}
	in := struct {
		Muted bool `json:"muted"`
	}{}
	if !body(w, r, &in) {
		return
	}
	rows, err := s.q.ManagedProjects(r.Context(), p.ID)
	if err != nil {
		s.fail(w, "emails", err)
		return
	}
	for _, pr := range rows {
		if pr.PublicID != r.PathValue("project") {
			continue
		}
		if in.Muted {
			err = s.q.MuteProject(r.Context(), queries.MuteProjectParams{UserID: p.ID, ProjectID: pr.ID})
		} else {
			err = s.q.UnmuteProject(r.Context(), queries.UnmuteProjectParams{UserID: p.ID, ProjectID: pr.ID})
		}
		if err != nil {
			s.fail(w, "emails", err)
			return
		}
		reply(w, http.StatusOK, map[string]bool{"muted": in.Muted})
		return
	}
	notFound(w)
}
