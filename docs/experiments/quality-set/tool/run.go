package main

import (
	"context"
	"encoding/json"
	"errors"
	"flag"
	"fmt"
	"io"
	"os"
	"os/exec"
	"path/filepath"
	"regexp"
	"sort"
	"strings"
	"time"

	"github.com/cruzambrociogl/archdoc"
)

// Output is what one run saved for one subject: what the AI wrote, and what it cost.
type Output struct {
	Subject  string   `json:"subject"`
	Commit   string   `json:"commit"`
	Where    string   `json:"where"`
	Models   []string `json:"models"`
	Seconds  float64  `json:"seconds"`
	Cost     float64  `json:"cost_usd"`
	Known    bool     `json:"cost_known"`
	Estimate float64  `json:"estimate_usd,omitempty"`
	Error    string   `json:"error,omitempty"`

	Thesis   string    `json:"thesis"`
	Features []Feature `json:"features"`
	// Supporting are the entry points it says are no process of the system's users, with what each is.
	Supporting []Named    `json:"supporting,omitempty"`
	Scenarios  []Scenario `json:"scenarios"`
	Concepts   []Named    `json:"concepts"`
	Review     []string   `json:"review"`
	Notes      []string   `json:"notes"`
	// Drafts are AI's drafts of the chapters the team owns, by chapter, as written beside them: the
	// four the explanation can show, archdoc's stamp and note left out.
	Drafts map[string]string `json:"drafts,omitempty"`
	// Fixes counts what the engine corrected in the answers, by kind: what a model got wrong, kept.
	Fixes     map[string]int    `json:"fixes,omitempty"`
	Described map[string]string `json:"described"` // element → its description, those the AI wrote
	Parts     map[string]string `json:"parts"`     // element → what it does, as the AI wrote it
}

type Feature struct {
	Name    string   `json:"name"`
	Says    string   `json:"says"`
	Starts  string   `json:"starts,omitempty"`
	Ends    string   `json:"ends,omitempty"`
	Entries []string `json:"entries"`
	// Told is the process as its own request told it: what it does, its steps, how it fails, what it
	// sets off. Empty where none was.
	Told *Told `json:"told,omitempty"`
}

type Told struct {
	Overview   string   `json:"overview,omitempty"`
	Steps      []string `json:"steps,omitempty"`
	Fails      string   `json:"fails,omitempty"`
	Background string   `json:"background,omitempty"`
}

type Scenario struct {
	Title   string   `json:"title"`
	Moment  string   `json:"moment,omitempty"`
	Feature string   `json:"feature,omitempty"` // the feature it is an example of, by name
	Flow    string   `json:"flow"`
	Steps   []string `json:"steps"`
}

type Named struct {
	Name string `json:"name"`
	Says string `json:"says"`
}

// kept are the files in .archdoc a person writes: the rest is archdoc's memory, and a baseline
// remembers nothing.
var kept = map[string]bool{"rules.yaml": true, "layout.yaml": true, "views.yaml": true, "plans.json": true}

func run(args []string) error {
	fs := flag.NewFlagSet("run", flag.ExitOnError)
	subject := fs.String("subject", "", "the answer key's name: archdoc, archdoc-platform, immich")
	repo := fs.String("repo", "", "the repository; its committed state is cloned")
	at := fs.String("commit", "", "the commit to read, so a run compares with one read at the same; default HEAD")
	where := fs.String("where", "", "online or local")
	model := fs.String("model", "", "online: the model for every request (default: archdoc's own); local: the model's name")
	url := fs.String("url", "http://localhost:11434/v1", "local: the server")
	out := fs.String("out", "", "the run's folder")
	dry := fs.Bool("dry", false, "say what would be sent and what it should cost; send nothing")
	keep := fs.String("keep", "", "keep the documented copy at this folder, to read its documents or serve its app")
	fs.Parse(args)
	if *subject == "" || *repo == "" || *out == "" || (*where != "online" && *where != "local") {
		usage()
	}

	// The process runs once per subject, its environment set before the engine reads it.
	if os.Getenv("QUALITYSET_CHILD") == "" {
		return child(args, *where, *model, *url)
	}

	work, err := os.MkdirTemp("", "qualityset-"+*subject+"-")
	if err != nil {
		return err
	}
	defer func() {
		if *keep != "" {
			if err := os.Rename(filepath.Join(work, "repo"), *keep); err != nil {
				fmt.Fprintf(os.Stderr, "the copy was not kept at %s: %v\n", *keep, err)
			}
		}
		os.RemoveAll(work)
	}()
	copyTo := filepath.Join(work, "repo")
	if b, err := exec.Command("git", "clone", "-q", "--no-hardlinks", *repo, copyTo).CombinedOutput(); err != nil {
		return fmt.Errorf("cloning %s: %v: %s", *repo, err, b)
	}
	if *at != "" {
		if b, err := exec.Command("git", "-C", copyTo, "checkout", "-q", *at).CombinedOutput(); err != nil {
			return fmt.Errorf("checking out %s: %v: %s", *at, err, b)
		}
	}
	commit, _ := exec.Command("git", "-C", copyTo, "rev-parse", "--short=12", "HEAD").Output()
	if err := forget(copyTo); err != nil {
		return err
	}

	var asked []archdoc.Request
	consent := func(r archdoc.Request) error { asked = append(asked, r); return nil }
	// Every request names its model: one left empty is refused by the API before anything is answered.
	m := ""
	if *where == "online" {
		m = *model
		if m == "" {
			m = "claude-haiku-5-5" // archdoc's own default for all three (engine decisions, 24 Nov)
		}
	}
	o := archdoc.GenerateOptions{Log: io.Discard, History: true, DryRun: *dry,
		Label:     &archdoc.LabelOptions{Model: m, Consent: consent},
		Explain:   &archdoc.ExplainOptions{Model: m, Consent: consent},
		Interpret: &archdoc.InterpretOptions{WriteModel: m, Consent: consent},
	}
	start := time.Now()
	_, err = archdoc.Generate(context.Background(), copyTo, o)
	res := Output{Subject: *subject, Commit: strings.TrimSpace(string(commit)), Where: *where, Seconds: time.Since(start).Seconds()}
	for _, a := range asked {
		res.Estimate += a.Estimate
	}

	if *dry {
		fmt.Printf("%s: %d requests asked, estimated $%.4f\n", *subject, len(asked), res.Estimate)
		for _, a := range asked {
			fmt.Printf("  %-28s %-22s %4d requests  %7.0f KB  $%.4f\n", a.What, a.Model, len(a.Plans), float64(a.Bytes)/1024, a.Estimate)
		}
		if err != nil && !errors.Is(err, archdoc.ErrStopped) {
			return err
		}
		return nil
	}
	if err != nil {
		res.Error = err.Error()
	}
	if err := collect(copyTo, &res); err != nil {
		return err
	}
	if err := checkWhere(res, *where, *model); err != nil {
		if res.Error != "" {
			return fmt.Errorf("%w; the run ended with: %s", err, res.Error)
		}
		return err
	}
	if err := os.MkdirAll(*out, 0o755); err != nil {
		return err
	}
	b, _ := json.MarshalIndent(res, "", "  ")
	if err := os.WriteFile(filepath.Join(*out, *subject+".json"), b, 0o644); err != nil {
		return err
	}
	fmt.Printf("%s: %d features, %d scenarios, %d parts, %.0fs, $%.4f%s\n", *subject, len(res.Features), len(res.Scenarios),
		len(res.Parts), res.Seconds, res.Cost, map[bool]string{true: "", false: " (cost not known)"}[res.Known])
	if res.Error != "" {
		return fmt.Errorf("the run ended with: %s", res.Error)
	}
	return nil
}

// child runs this same command again with where AI runs set in its environment, and nothing else of
// the person's: an empty configuration folder for online; the local model named for local.
func child(args []string, where, model, url string) error {
	exe, err := os.Executable()
	if err != nil {
		return err
	}
	cmd := exec.Command(exe, append([]string{"run"}, args...)...)
	cmd.Stdout, cmd.Stderr = os.Stdout, os.Stderr
	env := []string{"QUALITYSET_CHILD=1"}
	for _, kv := range os.Environ() {
		k, _, _ := strings.Cut(kv, "=")
		switch k {
		case "HOME", "XDG_CONFIG_HOME", "ARCHDOC_MODEL_URL", "ARCHDOC_MODEL":
			continue
		}
		env = append(env, kv)
	}
	home, err := os.MkdirTemp("", "qualityset-home-")
	if err != nil {
		return err
	}
	defer os.RemoveAll(home)
	env = append(env, "HOME="+home)
	if where == "local" {
		if model == "" {
			return errors.New("-where local needs -model, the local model's name")
		}
		env = append(env, "ARCHDOC_MODEL_URL="+url, "ARCHDOC_MODEL="+model)
	} else if strings.TrimSpace(os.Getenv("ANTHROPIC_API_KEY")) == "" {
		return errors.New("-where online needs ANTHROPIC_API_KEY in the environment")
	}
	cmd.Env = env
	return cmd.Run()
}

// forget removes archdoc's memory from the copy, keeping what a person wrote, so the run is a first
// read: nothing remembered, nothing reused.
func forget(root string) error {
	dir := filepath.Join(root, ".archdoc")
	entries, err := os.ReadDir(dir)
	if errors.Is(err, os.ErrNotExist) {
		return nil
	}
	if err != nil {
		return err
	}
	for _, e := range entries {
		if !kept[e.Name()] {
			if err := os.RemoveAll(filepath.Join(dir, e.Name())); err != nil {
				return err
			}
		}
	}
	return nil
}

func collect(root string, res *Output) error {
	if list, _ := archdoc.ReadEnhancements(root); len(list) > 0 {
		for _, e := range list {
			res.Cost += e.Cost
			res.Known = e.CostKnown
			res.Models = append(res.Models, e.Models...)
			if res.Where == "" {
				res.Where = e.Where
			}
		}
	}
	sort.Strings(res.Models)
	res.Models = uniq(res.Models)

	m, _, err := archdoc.CommittedModel(root)
	if err != nil {
		return err
	}
	res.Described, res.Parts = map[string]string{}, map[string]string{}
	for _, n := range m.Nodes {
		if n.Description != "" && n.DescProv.Origin.Interpretation() {
			res.Described[n.Name] = n.Description
		}
	}
	names := map[string]string{}
	for _, n := range m.Nodes {
		names[n.ID] = n.Name
	}
	for _, x := range m.Explanations {
		var says []string
		for _, c := range x.Claims {
			says = append(says, c.Text)
		}
		name := names[x.Element]
		if name == "" {
			name = x.Element
		}
		if _, taken := res.Parts[name]; taken {
			name += " (" + x.Element + ")" // a part of the same name in another container
		}
		res.Parts[name] = strings.Join(says, " ")
	}

	drafts, _ := filepath.Glob(filepath.Join(root, "docs", "architecture", "*.draft.generated.md"))
	for _, f := range drafts {
		b, err := os.ReadFile(f)
		if err != nil {
			continue
		}
		text := regexp.MustCompile(`(?s)<!--.*?-->`).ReplaceAllString(string(b), "")
		text = regexp.MustCompile(`(?m)^>.*\n`).ReplaceAllString(text, "")
		if res.Drafts == nil {
			res.Drafts = map[string]string{}
		}
		res.Drafts[strings.TrimSuffix(filepath.Base(f), ".draft.generated.md")] = strings.TrimSpace(text)
	}

	it, err := archdoc.ReadInterpretation(root)
	if err != nil || it == nil {
		return nil // no whole-system explanation: judged as none
	}
	res.Thesis = it.Thesis.Text
	res.Fixes = it.Fixes
	for _, f := range it.Features {
		feat := Feature{Name: f.Name, Says: f.Says, Starts: f.Starts, Ends: f.Ends, Entries: f.Members}
		if p := f.Process; p != nil {
			t := &Told{Overview: p.Overview.Text}
			for _, st := range p.Steps {
				t.Steps = append(t.Steps, st.Text)
			}
			if p.Fails != nil {
				t.Fails = p.Fails.Text
			}
			if p.Background != nil {
				t.Background = p.Background.Text
			}
			feat.Told = t
		}
		res.Features = append(res.Features, feat)
	}
	for _, x := range it.Supporting {
		res.Supporting = append(res.Supporting, Named{Name: strings.Join(x.Members, "; "), Says: strings.TrimSpace(x.What + ". " + x.Who)})
	}
	for _, s := range it.Scenarios {
		sc := Scenario{Title: s.Title, Moment: s.Moment, Flow: s.Flow}
		var n int
		if _, err := fmt.Sscanf(s.Feature, "feature:%d", &n); err == nil && n >= 1 && n <= len(it.Features) {
			sc.Feature = it.Features[n-1].Name
		}
		for _, st := range s.Steps {
			sc.Steps = append(sc.Steps, st.Text)
		}
		res.Scenarios = append(res.Scenarios, sc)
	}
	for _, c := range it.Concepts {
		res.Concepts = append(res.Concepts, Named{c.Name, c.Says})
	}
	for _, r := range it.Review {
		res.Review = append(res.Review, r.Text)
	}
	for _, n := range it.Notes {
		res.Notes = append(res.Notes, n.Text)
	}
	return nil
}

// checkWhere refuses a run that was not answered where it was asked to be.
func checkWhere(res Output, where, model string) error {
	if len(res.Models) == 0 {
		return errors.New("nothing was enhanced: no model answered")
	}
	for _, m := range res.Models {
		claude := strings.HasPrefix(m, "claude-")
		switch {
		case where == "online" && !claude:
			return fmt.Errorf("asked to run online, but %s answered", m)
		case where == "local" && (claude || m != model):
			return fmt.Errorf("asked to run on %s, but %s answered", model, m)
		}
	}
	return nil
}

func uniq(xs []string) []string {
	var out []string
	for i, x := range xs {
		if i == 0 || x != xs[i-1] {
			out = append(out, x)
		}
	}
	return out
}
