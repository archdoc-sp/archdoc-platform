package private

import (
	"strings"
	"testing"

	"gopkg.in/yaml.v3"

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

// Each file has the job that says the run started, beside generate — it checks nothing out — and
// GitHub's publish runs when generate failed, to say the run sent no record. Each is still YAML.
func TestTheWorkflowsSayARunStarted(t *testing.T) {
	w := Setup{ProjectID: "prj_7kq2mx9vb4c", Branch: "main", URL: "https://app.archdoc.dev", Audience: "https://app.archdoc.dev", ActionRef: "develop"}.Workflows()
	for _, f := range w {
		var doc map[string]any
		if err := yaml.Unmarshal([]byte(f.Text), &doc); err != nil {
			t.Errorf("%s isn't YAML: %v\n%s", f.File, err, f.Text)
		}
	}
	var gh struct {
		Jobs map[string]struct {
			Needs       any               `yaml:"needs"`
			If          string            `yaml:"if"`
			Permissions map[string]string `yaml:"permissions"`
			Steps       []struct {
				Uses string            `yaml:"uses"`
				With map[string]string `yaml:"with"`
			} `yaml:"steps"`
		} `yaml:"jobs"`
	}
	yaml.Unmarshal([]byte(w[0].Text), &gh)
	started, ok := gh.Jobs["started"]
	if !ok || started.Needs != nil || len(started.Steps) != 1 || started.Steps[0].With["mode"] != "started" ||
		started.Steps[0].With["project"] != "prj_7kq2mx9vb4c" || started.Permissions["id-token"] != "write" || started.Permissions["contents"] != "" {
		t.Errorf("GitHub's started job: %+v", started)
	}
	if p := gh.Jobs["publish"]; p.If != "${{ !cancelled() }}" || p.Needs != "generate" {
		t.Errorf("GitHub's publish must run when generate failed: %+v", p)
	}
	if !strings.Contains(w[1].Text, "archdoc-started") {
		t.Errorf("GitLab's file doesn't say its template adds archdoc-started:\n%s", w[1].Text)
	}
	for _, want := range []string{"- parallel:", "name: archdoc started", "ARCHDOC_SEND: started", "name: archdoc generate"} {
		if !strings.Contains(w[2].Text, want) {
			t.Errorf("Bitbucket's file lacks %q:\n%s", want, w[2].Text)
		}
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
