package private

import (
	"fmt"
	"strings"
)

// Setup is what a project's setup page shows: the workflow for its provider, and the others.
type Setup struct {
	ProjectID string // prj_…
	Branch    string // the branch that publishes: the bound default, else main
	URL       string // where the platform is
	Audience  string // what the token must be made for
	ActionRef string // the engine's commit the workflow pins
	// EngineRepo is where the engine lives on GitHub, as owner/name: the Action a workflow uses, the
	// GitLab template it includes, the Bitbucket pipe's image. Empty means DefaultEngineRepo.
	EngineRepo string
}

// Workflow is one provider's file.
type Workflow struct {
	Provider string `json:"provider"`
	File     string `json:"file"`
	Text     string `json:"text"`
}

// DefaultEngineRepo is where the engine lives when ENGINE_REPO doesn't say. It moves with the
// repository — an organization, a release — so it is a setting, not something a workflow assumes.
const DefaultEngineRepo = "archdoc-sp/archdoc"

// engineModule is the engine's Go module path, as its go.mod declares it. go install needs exactly
// this, wherever the repository lives, so it changes only if the module is renamed.
const engineModule = "github.com/cruzambrociogl/archdoc"

// repo is where this setup's engine lives.
func (s Setup) repo() string {
	if r := strings.TrimSpace(s.EngineRepo); r != "" {
		return r
	}
	return DefaultEngineRepo
}

// Workflows are the three files, the same jobs in each (platform-plan §8.6): generate reads the
// checkout, offline, and keeps the record as an artifact of the run; publish checks out nothing, asks
// the provider for a token made for archdoc, and sends the record — or, when generate failed, says the
// run sent none; and started, beside generate, checks out nothing and tells archdoc the run started,
// so the setup page shows it at once (decisions, 10 Dec).
func (s Setup) Workflows() []Workflow {
	return []Workflow{s.github(), s.gitlab(), s.bitbucket()}
}

func (s Setup) github() Workflow {
	extra := ""
	if s.URL != "https://app.archdoc.dev" {
		extra += "\n          url: " + s.URL
	}
	if s.Audience != "https://app.archdoc.dev" {
		extra += "\n          audience: " + s.Audience
	}
	return Workflow{Provider: "github", File: ".github/workflows/archdoc.yml", Text: fmt.Sprintf(`name: archdoc
on:
  push:
    branches: [%s]
  workflow_dispatch:

permissions: {}

jobs:
  # Checks out nothing: tells archdoc the run started, so its page shows it at once. Sends no file.
  started:
    runs-on: ubuntu-latest
    permissions:
      id-token: write
    steps:
      - uses: %s@%s
        with:
          mode: started
          project: %s%s

  # Reads the code where it is, offline, and keeps .archdoc/record.json as an artifact of the run.
  generate:
    runs-on: ubuntu-latest
    permissions:
      contents: read
    steps:
      - uses: actions/checkout@v4
      - uses: %s@%s
        with:
          mode: generate

  # Checks out nothing: takes the record, asks GitHub for a token made for archdoc, and sends it —
  # or, when generate failed, tells archdoc the run sent none.
  publish:
    needs: generate
    if: ${{ !cancelled() }}
    runs-on: ubuntu-latest
    permissions:
      id-token: write
    steps:
      - uses: %s@%s
        with:
          mode: publish
          project: %s%s
`, s.Branch, s.repo(), s.ActionRef, s.ProjectID, extra, s.repo(), s.ActionRef, s.repo(), s.ActionRef, s.ProjectID, extra)}
}

func (s Setup) gitlab() Workflow {
	return Workflow{Provider: "gitlab", File: ".gitlab-ci.yml", Text: fmt.Sprintf(`include:
  - remote: https://raw.githubusercontent.com/%s/%s/ci/gitlab/archdoc.yml
    inputs:
      project: %s
      branch: %s
      url: %s
      audience: %s
      version: %s

# It adds three jobs:
#   archdoc-started   at once: tells archdoc the pipeline started, so its page shows it; sends no file
#   archdoc-generate  reads the code, offline, and keeps .archdoc/record.json as an artifact
#   archdoc-publish   asks GitLab for an id_token made for archdoc, and sends the artifact
`, s.repo(), s.ActionRef, s.ProjectID, s.Branch, s.URL, s.Audience, s.ActionRef)}
}

func (s Setup) bitbucket() Workflow {
	return Workflow{Provider: "bitbucket", File: "bitbucket-pipelines.yml", Text: fmt.Sprintf(`pipelines:
  branches:
    %s:
      - parallel:
          # Tells archdoc the pipeline started, so its page shows it at once. Sends no file.
          - step:
              name: archdoc started
              oidc:
                audiences:
                  - %s
              script:
                - pipe: docker://ghcr.io/%s-pipe:%s
                  variables:
                    ARCHDOC_PROJECT: %s
                    ARCHDOC_URL: %s
                    ARCHDOC_SEND: started
          # Reads the code, offline, and keeps .archdoc/record.json as an artifact of the run.
          - step:
              name: archdoc generate
              image: golang:1.27
              script:
                - go install %s/cmd/archdoc@%s
                - archdoc generate .
                - archdoc export . --record
              artifacts:
                - .archdoc/record.json
      # Asks Bitbucket for a token made for archdoc, and sends the record.
      - step:
          name: archdoc publish
          oidc:
            audiences:
              - %s
          script:
            - pipe: docker://ghcr.io/%s-pipe:%s
              variables:
                ARCHDOC_PROJECT: %s
                ARCHDOC_URL: %s
`, s.Branch, s.Audience, s.repo(), s.ActionRef, s.ProjectID, s.URL, engineModule, s.ActionRef, s.Audience, s.repo(), s.ActionRef, s.ProjectID, s.URL)}
}

// pinned is a ref as a workflow pins it: a commit's whole hash where one is known.
func pinned(ref string) string {
	ref = strings.TrimSpace(ref)
	if ref == "" {
		return "develop"
	}
	return ref
}
