package private

import (
	"strings"
	"testing"

	"github.com/cruzambrociogl/archdoc-platform/internal/allowance"
)

// The setup page's files name the project, the branch, the engine's commit, and archdoc's audience —
// GitHub's only where they aren't the defaults the Action already has.
func TestTheWorkflowsNameTheProject(t *testing.T) {
	sha := "3f2a9c1e8b7d4a6f0c5e2b9a1d7f3c6e8a4b2d0f"
	w := Setup{ProjectID: "prj_7kq2mx9vb4c", Branch: "trunk", URL: "https://app.archdoc.dev", Audience: "https://app.archdoc.dev", ActionRef: sha}.Workflows()
	if len(w) != 3 || w[0].File != ".github/workflows/archdoc.yml" || w[1].File != ".gitlab-ci.yml" || w[2].File != "bitbucket-pipelines.yml" {
		t.Fatalf("the files: %+v", w)
	}
	gh := w[0].Text
	for _, want := range []string{"branches: [trunk]", "cruzambrociogl/archdoc@" + sha, "mode: generate", "mode: publish", "project: prj_7kq2mx9vb4c",
		"id-token: write", "contents: read", "permissions: {}"} {
		if !strings.Contains(gh, want) {
			t.Errorf("GitHub's file lacks %q:\n%s", want, gh)
		}
	}
	if strings.Contains(gh, "audience:") || strings.Contains(gh, "url:") {
		t.Errorf("GitHub's file repeats the defaults:\n%s", gh)
	}
	for _, want := range []string{"/" + sha + "/ci/gitlab/archdoc.yml", "project: prj_7kq2mx9vb4c", "branch: trunk", "version: " + sha} {
		if !strings.Contains(w[1].Text, want) {
			t.Errorf("GitLab's file lacks %q:\n%s", want, w[1].Text)
		}
	}
	for _, want := range []string{"    trunk:", "archdoc@" + sha, "audiences:\n              - https://app.archdoc.dev", "ARCHDOC_PROJECT: prj_7kq2mx9vb4c"} {
		if !strings.Contains(w[2].Text, want) {
			t.Errorf("Bitbucket's file lacks %q:\n%s", want, w[2].Text)
		}
	}
	dev := Setup{ProjectID: "prj_x", Branch: "main", URL: "https://tunnel.example", Audience: "archdoc-development", ActionRef: pinned("")}.Workflows()[0].Text
	if !strings.Contains(dev, "url: https://tunnel.example") || !strings.Contains(dev, "audience: archdoc-development") || !strings.Contains(dev, "archdoc@develop") {
		t.Errorf("a development setup:\n%s", dev)
	}
}

func TestPossessive(t *testing.T) {
	if got := allowance.Possessive("Acme Labs"); got != "Acme Labs’" {
		t.Errorf("%q", got)
	}
	if got := allowance.Possessive("Northwind"); got != "Northwind’s" {
		t.Errorf("%q", got)
	}
}
