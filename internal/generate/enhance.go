package generate

import (
	"context"
	"encoding/json"
	"fmt"
	"log/slog"
	"os"
	"os/exec"
	"path/filepath"
	"syscall"
	"time"

	"github.com/cruzambrociogl/archdoc"

	"github.com/cruzambrociogl/archdoc-platform/internal/allowance"
	"github.com/cruzambrociogl/archdoc-platform/internal/store"
)

// All three on a public repository (docs/local-version.md §15.4): after the engine has read the code, the
// worker writes the descriptions and what each part does on the model the engine wrote — from the model
// alone, in this process, which holds the key and never parses the code — then has a child, without
// credentials, build the site again from it. What was answered before for the repository is applied
// whatever the platform's day allows, for nothing: a version the AI was not allowed for reads as the last
// one did, and is the same model. The whole system is explained after (explain.go).

// enhance writes the run's descriptions and parts into dir. Unpaid, it applies only what was answered
// before for the repository — free — and asks nothing: archdoc reads a repository free, and asks a
// model only when a reader presses Enhance with AI (explainrun.go). Its own failures are logged, never
// returned: the documentation stands without them.
func (w *Worker) enhance(ctx context.Context, j store.Job, dir string, paid bool, log *slog.Logger) {
	if w.Explain == nil {
		return
	}
	path := filepath.Join(dir, modelFile)
	b, err := os.ReadFile(path)
	if err != nil {
		return // the run fails on the missing model just after, and says so
	}
	var m archdoc.Model
	if err := json.Unmarshal(b, &m); err != nil {
		return
	}
	var mem archdoc.Memory
	if raw, err := w.Store.AIMemory(ctx, j.Repository); err != nil {
		log.Error("could not read the AI memory", "error", err.Error())
	} else if raw != nil {
		if err := json.Unmarshal(raw, &mem); err != nil {
			log.Error("could not read the AI memory", "error", err.Error())
		}
	}

	allowed := paid
	if allowed && w.Allowance != nil {
		ans, err := w.Allowance.Public(ctx)
		if err != nil {
			log.Error("could not read the allowance", "error", err.Error())
		}
		allowed = err == nil && ans.OK()
	}
	consent := func(r archdoc.Request) error {
		if !allowed {
			return archdoc.ErrStopped
		}
		if w.Explain.Cap > 0 && r.EstimateKnown && r.Estimate > w.Explain.Cap {
			log.Info("not enhanced: above the cap", "what", r.What, "estimate", fmt.Sprintf("$%.4f", r.Estimate))
			return archdoc.ErrStopped
		}
		log.Info("enhancing", "what", r.What, "models", r.Model, "estimate", fmt.Sprintf("$%.4f", r.Estimate))
		return nil
	}
	enhanced, kept, e, err := archdoc.EnhanceModel(ctx, m, archdoc.EnhanceOptions{
		Label: &archdoc.LabelOptions{Consent: consent}, Explain: &archdoc.ExplainOptions{Consent: consent}, Memory: mem})
	if err != nil {
		log.Info("enhancing stopped", "error", err.Error())
	}
	if e.Cost > 0 && w.Allowance != nil {
		if err := w.Allowance.Record(context.WithoutCancel(ctx), allowance.Spend{Kind: "explanation", Run: j.Run, Cost: e.Cost}); err != nil {
			log.Error("could not count what it cost", "error", err.Error())
		}
	}
	if len(kept.Labels) > 0 || len(kept.Parts) > 0 {
		if raw, err := json.Marshal(kept); err == nil {
			if err := w.Store.KeepAIMemory(context.WithoutCancel(ctx), j.Repository, raw); err != nil {
				log.Error("could not keep the AI memory", "error", err.Error())
			}
		}
	}
	if len(enhanced.Explanations) == 0 && e.Descriptions == 0 && len(mem.Labels) == 0 {
		return // nothing written, nothing remembered: the engine's model and site stand
	}
	out, err := enhanced.JSON()
	if err != nil {
		log.Error("could not write the enhanced model", "error", err.Error())
		return
	}
	if err := os.WriteFile(path, out, 0o644); err != nil {
		log.Error("could not write the enhanced model", "error", err.Error())
		return
	}
	if err := buildSite(ctx, dir); err != nil {
		log.Error("could not build the site again", "error", err.Error())
		return
	}
	log.Info("enhanced", "descriptions", e.Descriptions, "parts", e.Parts, "cost", fmt.Sprintf("$%.4f", e.Cost))
}

// buildSite is runSite; a test, which cannot run the worker as a child, puts its own in its place.
var buildSite = runSite

// runSite has a child build dir's site again from its model: without the worker's credentials, like the
// child that read the code.
func runSite(ctx context.Context, dir string) error {
	self, err := os.Executable()
	if err != nil {
		return err
	}
	cmd := exec.CommandContext(ctx, self, "site", dir)
	cmd.Env = childEnv()
	cmd.SysProcAttr = &syscall.SysProcAttr{Setpgid: true}
	cmd.Cancel = func() error { return syscall.Kill(-cmd.Process.Pid, syscall.SIGKILL) }
	cmd.WaitDelay = 5 * time.Second
	var tail tailBuffer
	cmd.Stdout, cmd.Stderr = &tail, &tail
	if err := cmd.Run(); err != nil {
		return fmt.Errorf("the site: %s", tail.b)
	}
	return nil
}

// ChildSite is the site command: build dir's site again from its .archdoc, as the generate command
// does after reading the code.
func ChildSite(dir string) error {
	ctx := context.Background()
	site, err := archdoc.BuildSite(ctx, dir, 0)
	if err != nil {
		return err
	}
	_, _, err = site.Write(dir)
	return err
}
