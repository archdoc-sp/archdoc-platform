package generate

import (
	"context"
	"encoding/json"
	"fmt"
	"io"
	"log/slog"
	"net/http"
	"net/http/httptest"
	"os"
	"path/filepath"
	"strings"
	"sync"
	"testing"

	"github.com/riverqueue/river"
	"github.com/riverqueue/river/rivertype"

	"github.com/cruzambrociogl/archdoc"

	"github.com/cruzambrociogl/archdoc-platform/internal/jobs"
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
		if strings.Contains(string(b), "You label software architecture") {
			answer = `{"operations":[{"kind":"set_description","target":"svc:api","to":"","value":"Serves the shop's API."},` +
				`{"kind":"set_description","target":"system","to":"","value":"A shop."}]}`
		} else if strings.Contains(string(b), "You are writing") {
			answer = `{"thesis":{"text":"A shop: an API in front of a database.","cites":["svc:api"]},"scenarios":[],` +
				`"review":[{"text":"The API is the only way in.","kind":"observation","cites":["svc:api"]}],"notes":[]}`
		}
		if strings.Contains(string(b), "You are checking what was written") { // the check: nothing to correct
			answer = `{"verdicts":[]}`
		}
		if strings.Contains(string(b), `"stream":true`) { // the engine streams what may answer at length
			streamed(w, answer)
			return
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
		Nodes: []archdoc.Node{{ID: "svc:api", Name: "api", Kind: "application", Evidence: "declared", Prov: archdoc.Provenance{File: "docker-compose.yml", Line: 2}}}}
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
		id, err := st.Request(ctx, "github.com", "acme", "shop")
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
		w.explain(ctx, j, dir, true, func(e store.Explanation) {
			if err := st.Explained(ctx, j.Run, e); err != nil {
				t.Fatal(err)
			}
		}, w.Log)
		if _, err := st.Complete(ctx, id, store.Result{Commit: "0123abc", Engine: "test", Model: model, SiteKey: "sites/x/"}); err != nil {
			t.Fatal(err)
		}
		return id
	}
	first := runOnce()
	if *sent != 3 { // grouped, written, checked
		t.Fatalf("the first run sent %d requests, want 3", *sent)
	}
	got, err := st.Interpretation(ctx, first)
	if err != nil || !strings.Contains(string(got.Interpretation), "A shop") {
		t.Fatalf("the first run's explanation: %s, %v", got.Interpretation, err)
	}
	runOnce()
	if *sent != 3 {
		t.Errorf("the same architecture was paid for again: %d requests in all", *sent)
	}
	w.Explain = nil
	runOnce()
	if *sent != 3 {
		t.Errorf("with no key, %d requests in all", *sent)
	}
}

// All three on a public repository: the descriptions are written on the model the engine wrote, the
// site is built again from it, and what was answered is remembered — so the repository's next run,
// the same architecture, reads the same descriptions for nothing. With no AI set up, nothing changes.
func TestARunIsEnhancedAndRemembered(t *testing.T) {
	paid := true
	sent := fakeClaude(t)
	st, err := store.New(testdb.New(t))
	if err != nil {
		t.Fatal(err)
	}
	ctx := context.Background()
	built := 0
	was := buildSite
	buildSite = func(context.Context, string) error { built++; return nil }
	t.Cleanup(func() { buildSite = was })
	w := &Worker{Store: st, Log: slog.New(slog.NewTextHandler(io.Discard, nil)), Explain: &Explainer{Cap: 0.05}}

	run := func() (string, store.Job) {
		t.Helper()
		id, err := st.Request(ctx, "github.com", "acme", "shop")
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
		dir := shopDir(t)
		w.enhance(ctx, j, dir, paid, w.Log)
		return dir, j
	}
	description := func(dir string) string {
		t.Helper()
		b, _ := os.ReadFile(filepath.Join(dir, modelFile))
		var m archdoc.Model
		json.Unmarshal(b, &m)
		return m.Nodes[0].Description
	}

	dir, j := run()
	if d := description(dir); d != "Serves the shop's API." || *sent != 1 || built != 1 {
		t.Fatalf("first run: %q, %d requests, site built %d times", d, *sent, built)
	}
	if mem, err := st.AIMemory(ctx, j.Repository); err != nil || !strings.Contains(string(mem), "labels") {
		t.Fatalf("the memory: %s, %v", mem, err)
	}

	// Read again without asking, as every run is now: what was answered before is applied, free.
	paid = false
	dir, _ = run()
	if d := description(dir); d != "Serves the shop's API." || *sent != 1 {
		t.Errorf("the next run, remembered: %q, %d requests in all", d, *sent)
	}

	w.Explain = nil
	dir, _ = run()
	if d := description(dir); d != "" || *sent != 1 {
		t.Errorf("with no AI: %q, %d requests in all", d, *sent)
	}
}

// streamed answers a request the engine streams — one that may answer at length — as the API does:
// its events, the answer in one delta.
func streamed(w http.ResponseWriter, answer string) {
	w.Header().Set("Content-Type", "text/event-stream")
	event := func(name string, data map[string]any) {
		b, _ := json.Marshal(data)
		fmt.Fprintf(w, "event: %s\ndata: %s\n\n", name, b)
	}
	event("message_start", map[string]any{"type": "message_start", "message": map[string]any{"id": "msg", "type": "message", "role": "assistant",
		"model": archdoc.Haiku, "content": []any{}, "usage": map[string]any{"input_tokens": 2000, "output_tokens": 1}}})
	event("content_block_start", map[string]any{"type": "content_block_start", "index": 0, "content_block": map[string]any{"type": "text", "text": ""}})
	event("content_block_delta", map[string]any{"type": "content_block_delta", "index": 0, "delta": map[string]any{"type": "text_delta", "text": answer}})
	event("content_block_stop", map[string]any{"type": "content_block_stop", "index": 0})
	event("message_delta", map[string]any{"type": "message_delta", "delta": map[string]any{"stop_reason": "end_turn"}, "usage": map[string]any{"output_tokens": 500}})
	event("message_stop", map[string]any{"type": "message_stop"})
}

// archdoc reads a repository free: a run asks no model and its version reads as not asked yet. A reader
// pressing Enhance with AI queues the version; the job writes its descriptions on its stored model and
// explains its whole system, and the version is explained, no longer queued or not asked.
func TestAReaderAsksForTheAI(t *testing.T) {
	sent := fakeClaude(t)
	st, err := store.New(testdb.New(t))
	if err != nil {
		t.Fatal(err)
	}
	ctx := context.Background()
	was := buildSite
	buildSite = func(context.Context, string) error { return nil }
	t.Cleanup(func() { buildSite = was })
	w := &Worker{Store: st, Clones: t.TempDir(), Log: slog.New(slog.NewTextHandler(io.Discard, nil)), Explain: &Explainer{Cap: 0.05}}

	id, err := st.Request(ctx, "github.com", "acme", "shop")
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
	dir := shopDir(t)
	w.enhance(ctx, j, dir, false, w.Log)
	w.explain(ctx, j, dir, false, func(e store.Explanation) {
		if err := st.Explained(ctx, j.Run, e); err != nil {
			t.Fatal(err)
		}
	}, w.Log)
	model, _ := os.ReadFile(filepath.Join(dir, modelFile))
	if _, err := st.Complete(ctx, id, store.Result{Commit: "0123abc", Engine: "test", Model: model, SiteKey: ""}); err != nil {
		t.Fatal(err)
	}
	got, err := st.Interpretation(ctx, id)
	if err != nil || got.Interpretation != nil || got.AiSkipped == nil || *got.AiSkipped != store.NotAsked || *sent != 0 {
		t.Fatalf("read, not asked: %+v, %v, %d requests", got, err, *sent)
	}

	if err := st.QueueExplainRun(ctx, id); err != nil {
		t.Fatal(err)
	}
	if got, _ := st.Interpretation(ctx, id); got.AiQueuedAt == nil {
		t.Fatal("asked for, it does not read as being enhanced")
	}
	ew := &ExplainRunWorker{Worker: w}
	if err := ew.Work(ctx, &river.Job[jobs.ExplainRun]{JobRow: &rivertype.JobRow{Attempt: 1}, Args: jobs.ExplainRun{RunID: id}}); err != nil {
		t.Fatal(err)
	}
	got, err = st.Interpretation(ctx, id)
	if err != nil || !strings.Contains(string(got.Interpretation), "A shop") || got.AiQueuedAt != nil || got.AiSkipped != nil {
		t.Fatalf("after Enhance with AI: %+v, %v", got, err)
	}
	if *sent != 4 { // the descriptions, then grouped, written, checked
		t.Errorf("%d requests, want 4", *sent)
	}
	run, _ := st.Run(ctx, id)
	if !strings.Contains(string(run.Model), "Serves the shop") {
		t.Errorf("the version's model has no description: %.200s", run.Model)
	}
}
