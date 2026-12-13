// Command fakeci plays a CI's token issuer on this machine, for trying the private path end to end
// without a CI (platform-plan §8.9): it serves three issuers — in GitHub's, GitLab's and Bitbucket's
// shapes — and hands out their tokens. The API takes them only when told to (PUBLISH_TEST_ISSUERS) and
// only when the app is on localhost.
//
//	go run ./cmd/fakeci                       serves on :9900
//	curl 'localhost:9900/mint?provider=github&repo=acme-labs/shop&id=701458223&branch=main&sha=<commit>&aud=<audience>'
//
// and start the API with
//
//	PUBLISH_TEST_ISSUERS=github=http://localhost:9900/github,gitlab=http://localhost:9900/gitlab,bitbucket=http://localhost:9900/bitbucket
package main

import (
	"log"
	"net/http"
	"os"
	"strings"

	"github.com/cruzambrociogl/archdoc-platform/internal/oidctest"
)

func main() {
	addr := os.Getenv("FAKECI_ADDR")
	if addr == "" {
		addr = "localhost:9900"
	}
	base := "http://" + addr
	if strings.HasPrefix(addr, ":") {
		base = "http://localhost" + addr
	}
	mux := http.NewServeMux()
	issuers := map[string]*oidctest.Issuer{}
	for _, p := range []string{"github", "gitlab", "bitbucket"} {
		iss, err := oidctest.New(base + "/" + p)
		if err != nil {
			log.Fatal(err)
		}
		issuers[p] = iss
		mux.Handle("/"+p+"/", http.StripPrefix("/"+p, iss.Handler()))
	}
	mux.HandleFunc("GET /mint", func(w http.ResponseWriter, r *http.Request) {
		q := r.URL.Query()
		p := q.Get("provider")
		iss, ok := issuers[p]
		if !ok {
			http.Error(w, "provider: github, gitlab or bitbucket", http.StatusBadRequest)
			return
		}
		aud, repo, id, branch, sha := q.Get("aud"), q.Get("repo"), q.Get("id"), q.Get("branch"), q.Get("sha")
		var claims map[string]any
		switch p {
		case "github":
			claims = oidctest.GitHub(aud, repo, id, branch, sha)
		case "gitlab":
			claims = oidctest.GitLab(aud, repo, id, branch, sha)
		case "bitbucket":
			claims = oidctest.Bitbucket(aud, repo, id, branch)
		}
		w.Write([]byte(iss.Mint(claims)))
	})
	log.Printf("fake CI issuers on %s/{github,gitlab,bitbucket}; tokens at %s/mint", base, base)
	log.Fatal(http.ListenAndServe(addr, mux))
}
