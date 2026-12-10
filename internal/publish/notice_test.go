package publish

import (
	"context"
	"encoding/json"
	"net/http"
	"strings"
	"testing"

	"github.com/cruzambrociogl/archdoc-platform/internal/oidctest"
	"github.com/cruzambrociogl/archdoc-platform/internal/queries"
	"github.com/cruzambrociogl/archdoc-platform/internal/recordtest"
)

func (w *world) notice(kind, project, token string) answer {
	w.t.Helper()
	req, _ := http.NewRequest(http.MethodPost, w.api.URL+"/publish/"+kind+"?project="+project, nil)
	if token != "" {
		req.Header.Set("Authorization", "Bearer "+token)
	}
	res, err := http.DefaultClient.Do(req)
	if err != nil {
		w.t.Fatal(err)
	}
	defer res.Body.Close()
	var a answer
	a.code = res.StatusCode
	json.NewDecoder(res.Body).Decode(&a.Answer)
	return a
}

func (w *world) runs(project int64) []queries.CiRun {
	w.t.Helper()
	rows, err := w.db.Query(context.Background(), `SELECT id, project_id, run_key, at, failed_at, branch, commit_sha, sent_by, link FROM ci_runs WHERE project_id = $1 ORDER BY id`, project)
	if err != nil {
		w.t.Fatal(err)
	}
	defer rows.Close()
	var out []queries.CiRun
	for rows.Next() {
		var r queries.CiRun
		if err := rows.Scan(&r.ID, &r.ProjectID, &r.RunKey, &r.At, &r.FailedAt, &r.Branch, &r.CommitSha, &r.SentBy, &r.Link); err != nil {
			w.t.Fatal(err)
		}
		out = append(out, r)
	}
	return out
}

// A run's started job says so before its record exists: noted as the run GitHub's token names, with a
// link to it, and nothing bound, published or built — the publish still binds. Its publish job, when
// generate failed, says the run sent none: the same run, now failed.
func TestARunSaysItStartedAndThatItSentNothing(t *testing.T) {
	w := newWorld(t)
	pr := w.project("shop", "github", "acme-labs", "shop")
	token := func() string { return w.gh.Mint(oidctest.GitHub(aud, "acme-labs/shop", "701458223", "main", commitA)) }

	a := w.notice("started", "prj_shop", token()).want(t, http.StatusOK, "noted", "", "the started notice")
	if !strings.Contains(a.Message, "main at 0123456") || !strings.Contains(a.Message, "/o/acme-labs/shop/setup") {
		t.Errorf("the CI is told: %q", a.Message)
	}
	bound, _ := w.q.ProjectByPublicID(context.Background(), "prj_shop")
	if bound.RepoID != nil || len(w.publishes(pr.ID)) != 0 {
		t.Fatalf("a notice binds or publishes nothing: %+v, %d publishes", bound.RepoID, len(w.publishes(pr.ID)))
	}
	runs := w.runs(pr.ID)
	if len(runs) != 1 || runs[0].RunKey != "9123456789/1" || runs[0].Branch != "main" || runs[0].CommitSha != commitA || runs[0].FailedAt != nil ||
		runs[0].Link != "https://github.com/acme-labs/shop/actions/runs/9123456789/attempts/1" || !strings.HasPrefix(runs[0].SentBy, "GitHub Actions") {
		t.Fatalf("the run: %+v", runs)
	}

	w.notice("failed", "prj_shop", token()).want(t, http.StatusOK, "noted", "", "the failed notice")
	if runs = w.runs(pr.ID); len(runs) != 1 || runs[0].FailedAt == nil || !runs[0].At.Equal(w.runs(pr.ID)[0].At) {
		t.Fatalf("the same run, failed: %+v", runs)
	}

	// The publish binds as before.
	w.send("prj_shop", token(), recordtest.Gzip(recordtest.Record(t, commitA, "api"))).want(t, http.StatusAccepted, "accepted", "", "the publish after")
}

// A notice passes a publish's checks, its token spent the same way — but a refusal is only the CI's:
// the publish that follows is refused too, and that one is kept on the project's page.
func TestANoticeIsRefusedOnlyToTheCI(t *testing.T) {
	w := newWorld(t)
	pr := w.project("shop", "github", "acme-labs", "shop")
	w.notice("started", "prj_shop", "").want(t, http.StatusUnauthorized, "refused", "token", "no token")
	w.notice("started", "prj_nothing", w.gh.Mint(oidctest.GitHub(aud, "acme-labs/shop", "701458223", "main", commitA))).
		want(t, http.StatusNotFound, "refused", "project", "no such project")
	w.notice("started", "prj_shop", w.gh.Mint(oidctest.GitHub(aud, "someone/else", "9", "main", commitA))).
		want(t, http.StatusForbidden, "refused", "repository", "another repository")
	used := w.gh.Mint(oidctest.GitHub(aud, "acme-labs/shop", "701458223", "main", commitA))
	w.notice("started", "prj_shop", used).want(t, http.StatusOK, "noted", "", "the first use")
	w.notice("started", "prj_shop", used).want(t, http.StatusUnauthorized, "refused", "replayed", "the token again")
	tag := oidctest.GitHub(aud, "acme-labs/shop", "701458223", "main", commitA)
	tag["ref"], tag["ref_type"] = "refs/tags/v1", "tag"
	w.notice("failed", "prj_shop", w.gh.Mint(tag)).
		want(t, http.StatusConflict, "refused", "branch", "not a branch")
	if n := len(w.publishes(pr.ID)); n != 0 {
		t.Errorf("refused notices reached the project's page: %d", n)
	}
	if len(w.out.Sent()) != 0 {
		t.Errorf("a refused notice emailed someone: %+v", w.out.Sent())
	}
	if runs := w.runs(pr.ID); len(runs) != 1 {
		t.Errorf("only the noted one is kept: %+v", runs)
	}
}

// GitLab's token names its pipeline, and the link is to it; Bitbucket's names it by UUID, with no page.
func TestNoticesFromGitLabAndBitbucket(t *testing.T) {
	w := newWorld(t)
	gl := w.project("api", "gitlab", "acme/platform", "api")
	bb := w.project("web", "bitbucket", "acme", "web")
	w.notice("started", "prj_api", w.gl.Mint(oidctest.GitLab(aud, "acme/platform/api", "48213", "main", commitA))).
		want(t, http.StatusOK, "noted", "", "GitLab")
	if r := w.runs(gl.ID); len(r) != 1 || r[0].RunKey != "574" || r[0].Link != "https://gitlab.com/acme/platform/api/-/pipelines/574" {
		t.Errorf("GitLab's run: %+v", r)
	}
	w.notice("started", "prj_web", w.bb.Mint(oidctest.Bitbucket(aud, "acme", "{3f1c}", "main"))).
		want(t, http.StatusOK, "noted", "", "Bitbucket")
	if r := w.runs(bb.ID); len(r) != 1 || r[0].RunKey != "{p}" || r[0].Link != "" || r[0].CommitSha != "" {
		t.Errorf("Bitbucket's run: %+v", r)
	}
}
