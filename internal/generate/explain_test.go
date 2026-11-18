package generate

import (
	"context"
	"encoding/json"
	"io"
	"log/slog"
	"net/http"
	"net/http/httptest"
	"os"
	"path/filepath"
	"strings"
	"sync"
	"testing"

	"github.com/cruzambrociogl/archdoc"

	"github.com/cruzambrociogl/archdoc-platform/internal/store"
	"github.com/cruzambrociogl/archdoc-platform/internal/testdb"
)

// The engine's child runs without the worker's credentials.
func TestTheChildHasNoKey(t *testing.T) {
	t.Setenv("ANTHROPIC_API_KEY", "sk-ant-test")
	t.Setenv("ANTHROPIC_WORKSPACE_ID", "wrkspc_test")
	t.Setenv("CLONES_DIR", "/clones")
	env := strings.Join(childEnv(), "\n")
	if strings.Contains(env, "sk-ant-test") || strings.Contains(env, "wrkspc_test") {
		t.Error("the child's environment carries the key")
	}
	if !strings.Contains(env, "CLONES_DIR=/clones") {
		t.Error("the child's environment lost what it needs")
	}
}

// fakeClaude answers both requests of an explanation, and counts them.
func fakeClaude(t *testing.T) *int {
	t.Helper()
	var mu sync.Mutex
	n := 0
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		b, _ := io.ReadAll(r.Body)
		mu.Lock()
		n++
		mu.Unlock()
		answer := `{"concepts":[],"areas":[],"systems":[]}`
		if strings.Contains(string(b), "You are writing") {
			answer = `{"thesis":{"text":"A shop: an API in front of a database.","cites":["svc:api"]},"scenarios":[],` +
				`"review":[{"text":"The API is the only way in.","kind":"observation","cites":["svc:api"]}],"notes":[]}`
		}
		w.Header().Set("Content-Type", "application/json")
		json.NewEncoder(w).Encode(map[string]any{"id": "msg", "type": "message", "role": "assistant", "model": archdoc.Haiku,
			"stop_reason": "end_turn", "content": []map[string]any{{"type": "text", "text": answer}},
			"usage": map[string]any{"input_tokens": 2000, "output_tokens": 500}})
	}))
	t.Cleanup(srv.Close)
	t.Setenv("ANTHROPIC_BASE_URL", srv.URL)
	t.Setenv("ANTHROPIC_API_KEY", "test-key")
	t.Setenv("ANTHROPIC_WORKSPACE_ID", "")
	t.Setenv("HTTPS_PROXY", "")
	t.Setenv("HTTP_PROXY", "")
	return &n
}

// shopDir is a folder as the engine's child leaves it: its model written.
func shopDir(t *testing.T) string {
	t.Helper()
	m := archdoc.Model{Name: "shop", Source: "docker-compose.yml",
		Nodes: []archdoc.Node{{ID: "svc:api", Name: "api", Kind: "application", Prov: archdoc.Provenance{File: "docker-compose.yml", Line: 2}}}}
	b, err := m.JSON()
	if err != nil {
		t.Fatal(err)
	}
	dir := t.TempDir()
	os.MkdirAll(filepath.Join(dir, ".archdoc"), 0o755)
	if err := os.WriteFile(filepath.Join(dir, modelFile), b, 0o644); err != nil {
		t.Fatal(err)
	}
	return dir
}

// The Explaining phase explains a run's architecture once: a later run of the same architecture
// takes the explanation already paid for. With no Explainer, nothing is asked.
func TestARunIsExplainedOnce(t *testing.T) {
	sent := fakeClaude(t)
	st, err := store.New(testdb.New(t))
	if err != nil {
		t.Fatal(err)
	}
	ctx := context.Background()
	w := &Worker{Store: st, Log: slog.New(slog.NewTextHandler(io.Discard, nil)), Explain: &Explainer{Cap: 0.05}}
	dir := shopDir(t)
	model, _ := os.ReadFile(filepath.Join(dir, modelFile))

	runOnce := func() int64 {
		id, err := st.Request(ctx, "acme", "shop")
		if err != nil {
			t.Fatal(err)
		}
		if err := st.Start(ctx, id); err != nil {
			t.Fatal(err)
		}
		j, err := st.ForJob(ctx, id)
		if err != nil {
			t.Fatal(err)
		}
		w.explain(ctx, j, dir, w.Log)
		if _, err := st.Complete(ctx, id, store.Result{Commit: "0123abc", Engine: "test", Model: model, SiteKey: "sites/x/"}); err != nil {
			t.Fatal(err)
		}
		return id
	}
	first := runOnce()
	if *sent != 2 {
		t.Fatalf("the first run sent %d requests, want 2", *sent)
	}
	got, err := st.Interpretation(ctx, first)
	if err != nil || !strings.Contains(string(got.Interpretation), "A shop") {
		t.Fatalf("the first run's explanation: %s, %v", got.Interpretation, err)
	}
	runOnce()
	if *sent != 2 {
		t.Errorf("the same architecture was paid for again: %d requests in all", *sent)
	}
	w.Explain = nil
	runOnce()
	if *sent != 2 {
		t.Errorf("with no key, %d requests in all", *sent)
	}
}
