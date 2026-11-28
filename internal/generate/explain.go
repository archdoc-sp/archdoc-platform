package generate

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"log/slog"
	"os"
	"path/filepath"
	"strings"

	"github.com/cruzambrociogl/archdoc"

	"github.com/cruzambrociogl/archdoc-platform/internal/allowance"
	"github.com/cruzambrociogl/archdoc-platform/internal/store"
)

// The Explaining phase (platform-plan §9.6): after the engine has read the code and before the result
// is stored, the worker asks a model to explain the architecture the engine wrote — from the model
// alone, in this process, so the key never enters the child that parses a stranger's code. An
// architecture this repository has had explained before is not paid for again. Whatever happens
// here, the run goes on: a failed explanation is kept apart, and the documentation is stored.

// Explainer is the worker's explaining: nil when no key is set, and then no run is explained.
type Explainer struct {
	// Cap is the most one run may spend, in US dollars: a run estimated above it is not sent.
	Cap float64
}

// keyVars are the environment's Anthropic credentials: the worker's, never the child's.
var keyVars = []string{"ANTHROPIC_API_KEY", "ANTHROPIC_AUTH_TOKEN", "ANTHROPIC_WORKSPACE_ID"}

// childEnv is the worker's environment without its credentials: what the engine's child runs with.
func childEnv() []string {
	var out []string
	for _, kv := range os.Environ() {
		name, _, _ := strings.Cut(kv, "=")
		secret := false
		for _, k := range keyVars {
			secret = secret || name == k
		}
		if !secret {
			out = append(out, kv)
		}
	}
	return out
}

// explain runs the Explaining phase on the model the engine wrote into dir, and hands what came of it
// to record. An explanation of the same architecture is reused, free, whether paid or not; unpaid, no
// model is asked, and the version reads as not asked yet until a reader presses Enhance with AI. Its
// own failures are logged, never returned: they do not fail the run.
func (w *Worker) explain(ctx context.Context, j store.Job, dir string, paid bool, record func(store.Explanation), log *slog.Logger) {
	if w.Explain == nil {
		return
	}
	b, err := os.ReadFile(filepath.Join(dir, modelFile))
	if err != nil {
		return // the run fails on the missing model just after, and says so
	}
	var m archdoc.Model
	if err := json.Unmarshal(b, &m); err != nil {
		return
	}
	fingerprint, err := archdoc.Fingerprint(m)
	if err != nil {
		return
	}
	if prev, ok, err := w.Store.ExplainedAt(ctx, j.Repository, fingerprint); err != nil {
		log.Error("could not look for an earlier explanation", "error", err.Error())
	} else if ok {
		record(store.Explanation{Interpretation: prev})
		log.Info("explanation reused: this architecture was explained before")
		return
	}
	if !paid {
		record(store.Explanation{Skipped: store.NotAsked})
		log.Info("not explained: no one has asked yet")
		return
	}

	// The platform's day: a public repository's explanation counts toward it, and stops at it.
	if w.Allowance != nil {
		if ans, err := w.Allowance.Public(ctx); err != nil {
			log.Error("could not read the allowance", "error", err.Error())
		} else if !ans.OK() {
			record(store.Explanation{Error: "not explained: archdoc’s AI is paused for the rest of the day"})
			log.Info("not explained: the platform's day is used up")
			return
		}
	}

	w.phase(ctx, j.Run, store.Explaining, log)
	it, err := archdoc.Interpret(ctx, m, archdoc.InterpretOptions{Cap: w.Explain.Cap,
		Consent: func(r archdoc.Request) error {
			log.Info("explaining", "models", r.Model, "bytes", r.Bytes, "estimate", fmt.Sprintf("$%.4f", r.Estimate))
			return nil
		}})
	e := store.Explanation{}
	if it != nil {
		e.Cost = it.Cost
		var models []string
		for _, c := range it.Calls {
			e.TokensIn += c.InputTokens
			e.TokensOut += c.OutputTokens
			if !contains(models, c.Model) {
				models = append(models, c.Model)
			}
		}
		e.Models = strings.Join(models, ", ")
	}
	if e.Cost > 0 && w.Allowance != nil {
		if err := w.Allowance.Record(context.WithoutCancel(ctx), allowance.Spend{Kind: "explanation", Run: j.Run, Cost: e.Cost}); err != nil {
			log.Error("could not count what it cost", "error", err.Error())
		}
	}
	switch {
	case err != nil:
		e.Error = explainFailure(err)
		log.Info("not explained", "error", err.Error(), "cost", fmt.Sprintf("$%.4f", e.Cost))
	default:
		if e.Interpretation, err = json.Marshal(it); err != nil {
			e.Interpretation, e.Error = nil, "the explanation could not be kept"
		}
		log.Info("explained", "features", len(it.Features), "scenarios", len(it.Scenarios), "review", len(it.Review),
			"cost", fmt.Sprintf("$%.4f", e.Cost))
	}
	record(e)
}

// explainFailure is a failed explanation as a reader of the run is told it: what happened, without
// what only the worker's operator needs.
func explainFailure(err error) string {
	switch {
	case errors.Is(err, archdoc.ErrOverCap):
		return "not explained: it would cost more than a run may spend"
	case errors.Is(err, context.DeadlineExceeded), errors.Is(err, context.Canceled):
		return "not explained: the run ran out of time"
	}
	return "not explained: the model's answer could not be used — " + err.Error()
}

func contains(xs []string, x string) bool {
	for _, y := range xs {
		if y == x {
			return true
		}
	}
	return false
}
