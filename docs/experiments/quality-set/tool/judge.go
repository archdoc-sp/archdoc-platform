package main

import (
	"context"
	"encoding/json"
	"errors"
	"flag"
	"fmt"
	"os"
	"path/filepath"
	"sort"
	"strings"

	"github.com/anthropics/anthropic-sdk-go/v2"
)

// The judge reads the user's answer key beside what archdoc's AI wrote, and says, item by item, what
// was found — so a score is a count of its verdicts, never a number it made up, and each verdict says
// why. Scored the same way every time, so two runs compare (§16.2).

const rubric = `You judge how well an automatic documentation tool explained a software repository, against an
answer key written by a person who knows the repository well.

The ANSWER KEY lists the repository's real features — each one process, from what starts it to what it
ends with — its example stories, and what is not a feature. It is the truth.

The OUTPUT is what the tool's AI wrote: a thesis, a list of features, the entry points it set apart as
supporting (no process of the system's users), scenarios (walks through one flow), concepts, review
points, what each part of the code does (a sample), and drafts of chapters the team owns.

Judge, item by item:

1. features: for EACH feature in the key, say whether the output found it — "yes" when an output feature
   covers the same process (the name may differ; what it does must match), "partly" when it is split
   across several output features, folded into a broader one, or only part of the process is there, "no"
   when nothing in the output's features covers it. Name the output features you matched.
2. extra: for EACH output feature you matched to nothing in step 1 or that also covers something else,
   say what it is: "real" (a real process the key does not list), "layout" (named after or shaped by
   the code — a service, a controller, a container, a URL prefix — rather than something a person does),
   "plumbing" (what the key lists as not a feature), "duplicate", or "wrong" (not in the system).
3. stories: for EACH story in the key, say whether an output scenario tells the same walk — "yes",
   "partly" (same feature, a different or thinner path), or "no" — and which.
4. scenarios: for EACH output scenario, which key feature it walks through ("" if none), and two scores
   from 1 to 5: concrete (1 = generic steps any system would have, 5 = steps only this system takes) and
   accurate (1 = mostly contradicts the key, 5 = nothing contradicts it).
5. specificity, from 1 to 5, each: thesis, features (the output features' descriptions), parts (the
   sample of what each part does) — 1 = could describe any system of this kind, 5 = only this one, with
   its own names and behaviour.
6. wrong: claims in the output that the key contradicts, or that you can tell are false for this system.
   Quote each claim briefly and say what the key says. Do not list what is merely missing.
7. drafts: for EACH draft of a chapter the team owns, two scores from 1 to 5: useful (1 = generic or
   empty, nothing a team member would keep; 5 = they could keep it with small edits) and accurate (1 =
   mostly contradicts the key, 5 = nothing contradicts it). None when the output has no drafts.
8. summary: two or three sentences: what the output gets right, and what it most lacks.

Be strict and literal. Judge only from the key and the output; when the key does not say, do not count
it against the output.`

// Verdict is the judge's answer, held to judgeSchema.
type Verdict struct {
	Features []struct {
		Key     string   `json:"key"`
		Found   string   `json:"found"`
		Matched []string `json:"matched"`
		Why     string   `json:"why"`
	} `json:"features"`
	Extra []struct {
		Output string `json:"output"`
		Kind   string `json:"kind"`
		Why    string `json:"why"`
	} `json:"extra"`
	Stories []struct {
		Key     string `json:"key"`
		Found   string `json:"found"`
		Matched string `json:"matched"`
	} `json:"stories"`
	Scenarios []struct {
		Output   string `json:"output"`
		Feature  string `json:"feature"`
		Concrete int    `json:"concrete"`
		Accurate int    `json:"accurate"`
	} `json:"scenarios"`
	Specificity struct {
		Thesis   int `json:"thesis"`
		Features int `json:"features"`
		Parts    int `json:"parts"`
	} `json:"specificity"`
	Wrong []struct {
		Claim string `json:"claim"`
		Why   string `json:"why"`
	} `json:"wrong"`
	Drafts []struct {
		Chapter  string `json:"chapter"`
		Useful   int    `json:"useful"`
		Accurate int    `json:"accurate"`
	} `json:"drafts"`
	Summary string `json:"summary"`
}

func obj(props map[string]any) map[string]any {
	var req []string
	for k := range props {
		req = append(req, k)
	}
	sort.Strings(req)
	return map[string]any{"type": "object", "properties": props, "required": req, "additionalProperties": false}
}

func arr(item map[string]any) map[string]any { return map[string]any{"type": "array", "items": item} }

var (
	str   = map[string]any{"type": "string"}
	num   = map[string]any{"type": "integer"}
	found = map[string]any{"type": "string", "enum": []string{"yes", "partly", "no"}}
)

var judgeSchema = obj(map[string]any{
	"features": arr(obj(map[string]any{"key": str, "found": found, "matched": arr(str), "why": str})),
	"extra": arr(obj(map[string]any{"output": str, "why": str,
		"kind": map[string]any{"type": "string", "enum": []string{"real", "layout", "plumbing", "duplicate", "wrong"}}})),
	"stories":     arr(obj(map[string]any{"key": str, "found": found, "matched": str})),
	"scenarios":   arr(obj(map[string]any{"output": str, "feature": str, "concrete": num, "accurate": num})),
	"specificity": obj(map[string]any{"thesis": num, "features": num, "parts": num}),
	"wrong":       arr(obj(map[string]any{"claim": str, "why": str})),
	"drafts":      arr(obj(map[string]any{"chapter": str, "useful": num, "accurate": num})),
	"summary":     str,
})

// partsShown is how many parts' explanations the judge reads: a sample, every k-th by name, so the
// judgement of what each part does stays affordable on a repository with hundreds.
const partsShown = 15

// shown is the output as the judge reads it: everything but the parts, which are sampled.
func shown(o Output) string {
	var b strings.Builder
	fmt.Fprintf(&b, "THESIS\n%s\n\nFEATURES (%d)\n", o.Thesis, len(o.Features))
	for _, f := range o.Features {
		entries := f.Entries
		if len(entries) > 8 {
			entries = append(entries[:8:8], fmt.Sprintf("and %d more", len(f.Entries)-8))
		}
		ends := ""
		if f.Starts != "" || f.Ends != "" {
			ends = fmt.Sprintf(" Starts: %s. Ends: %s.", strings.TrimSuffix(f.Starts, "."), strings.TrimSuffix(f.Ends, "."))
		}
		fmt.Fprintf(&b, "- %s — %s%s [entry points: %s]\n", f.Name, f.Says, ends, strings.Join(entries, "; "))
		if t := f.Told; t != nil {
			if t.Overview != "" {
				fmt.Fprintf(&b, "  told: %s\n", t.Overview)
			}
			for i, st := range t.Steps {
				fmt.Fprintf(&b, "    %d. %s\n", i+1, st)
			}
			if t.Fails != "" {
				fmt.Fprintf(&b, "  how it fails: %s\n", t.Fails)
			}
			if t.Background != "" {
				fmt.Fprintf(&b, "  later: %s\n", t.Background)
			}
		}
	}
	if len(o.Supporting) > 0 {
		fmt.Fprintf(&b, "\nSUPPORTING (%d)\n", len(o.Supporting))
		for _, x := range o.Supporting {
			fmt.Fprintf(&b, "- %s — %s\n", x.Name, x.Says)
		}
	}
	fmt.Fprintf(&b, "\nSCENARIOS (%d)\n", len(o.Scenarios))
	for _, s := range o.Scenarios {
		head := s.Title
		if s.Moment != "" {
			head += " — " + s.Moment
		}
		if s.Feature != "" {
			head += " (an example of " + s.Feature + ")"
		}
		fmt.Fprintf(&b, "- %s (flow %s)\n", head, s.Flow)
		for i, st := range s.Steps {
			fmt.Fprintf(&b, "  %d. %s\n", i+1, st)
		}
	}
	fmt.Fprintf(&b, "\nCONCEPTS (%d)\n", len(o.Concepts))
	for _, c := range o.Concepts {
		fmt.Fprintf(&b, "- %s — %s\n", c.Name, c.Says)
	}
	b.WriteString("\nREVIEW\n")
	for _, r := range o.Review {
		fmt.Fprintf(&b, "- %s\n", r)
	}
	names := make([]string, 0, len(o.Parts))
	for n := range o.Parts {
		names = append(names, n)
	}
	sort.Strings(names)
	step := max(1, len(names)/partsShown)
	fmt.Fprintf(&b, "\nWHAT EACH PART DOES (a sample of %d of %d)\n", min(partsShown, len(names)), len(names))
	for i := 0; i < len(names) && i/step < partsShown; i += step {
		fmt.Fprintf(&b, "- %s: %s\n", names[i], o.Parts[names[i]])
	}
	drafts := make([]string, 0, len(o.Drafts))
	for name := range o.Drafts {
		drafts = append(drafts, name)
	}
	sort.Strings(drafts)
	for _, name := range drafts {
		fmt.Fprintf(&b, "\nDRAFT OF A CHAPTER THE TEAM OWNS: %s\n%s\n", name, o.Drafts[name])
	}
	return b.String()
}

func judge(args []string) error {
	fs := flag.NewFlagSet("judge", flag.ExitOnError)
	subject := fs.String("subject", "", "the answer key's name")
	runDir := fs.String("run", "", "the run's folder")
	model := fs.String("model", "", "the judge's model")
	keys := fs.String("keys", "..", "the folder holding the answer keys")
	dry := fs.Bool("dry", false, "count the tokens and price them; send nothing")
	fs.Parse(args)
	if *subject == "" || *runDir == "" || *model == "" {
		usage()
	}
	key, err := os.ReadFile(filepath.Join(*keys, *subject+".md"))
	if err != nil {
		return err
	}
	if !strings.HasPrefix(string(key), "Checked") {
		return fmt.Errorf("%s.md is not marked Checked: the key must be the user's", *subject)
	}
	b, err := os.ReadFile(filepath.Join(*runDir, *subject+".json"))
	if err != nil {
		return err
	}
	var o Output
	if err := json.Unmarshal(b, &o); err != nil {
		return err
	}
	prompt := "ANSWER KEY\n\n" + string(key) + "\n\n---\n\nOUTPUT\n\n" + shown(o)

	client := anthropic.NewClient()
	ctx := context.Background()
	params := anthropic.MessageNewParams{
		Model:     anthropic.Model(*model),
		MaxTokens: 32000,
		System:    []anthropic.TextBlockParam{{Text: rubric}},
		Messages:  []anthropic.MessageParam{anthropic.NewUserMessage(anthropic.NewTextBlock(prompt))},
		OutputConfig: anthropic.OutputConfigParam{
			Effort: anthropic.OutputConfigEffortHigh,
			Format: anthropic.JSONOutputFormatParam{Schema: judgeSchema},
		},
	}
	if *dry {
		// Counted here, at about four characters a token, so a dry run sends nothing anywhere.
		fmt.Printf("%s: about %d input tokens to %s\n", *subject, (len(rubric)+len(prompt))/4, *model)
		return nil
	}

	stream := client.Messages.NewStreaming(ctx, params)
	msg := anthropic.Message{}
	for stream.Next() {
		if err := msg.Accumulate(stream.Current()); err != nil {
			return err
		}
	}
	if err := stream.Err(); err != nil {
		return err
	}
	if msg.StopReason == anthropic.StopReasonRefusal {
		return fmt.Errorf("the judge declined: %s", msg.StopDetails.Explanation)
	}
	if msg.StopReason == anthropic.StopReasonMaxTokens {
		return errors.New("the judge ran out of room before it finished")
	}
	var text string
	for _, c := range msg.Content {
		if t, ok := c.AsAny().(anthropic.TextBlock); ok {
			text += t.Text
		}
	}
	var v Verdict
	if err := json.Unmarshal([]byte(text), &v); err != nil {
		return fmt.Errorf("the judge's answer is not the agreed shape: %w", err)
	}
	judged := map[string]any{
		"judge": *model, "verdict": v, "scores": score(v, o),
		"usage": map[string]int64{"input": msg.Usage.InputTokens, "output": msg.Usage.OutputTokens},
	}
	out, _ := json.MarshalIndent(judged, "", "  ")
	if err := os.WriteFile(filepath.Join(*runDir, *subject+".judged.json"), out, 0o644); err != nil {
		return err
	}
	s := score(v, o)
	fmt.Printf("%s: features found %.0f%%, layout %.0f%%, stories %.0f%%, wrong %d — %d in, %d out\n",
		*subject, 100*s.Found, 100*s.Layout, 100*s.Stories, s.Wrong, msg.Usage.InputTokens, msg.Usage.OutputTokens)
	return nil
}

// Scores are counts of the judge's verdicts.
type Scores struct {
	Found       float64 `json:"features_found"`     // the key's features: yes 1, partly ½
	Layout      float64 `json:"features_layout"`    // output features shaped by the code, of all output features
	Stories     float64 `json:"stories_found"`      // the key's stories: yes 1, partly ½
	Concrete    float64 `json:"scenarios_concrete"` // mean, 1–5
	Accurate    float64 `json:"scenarios_accurate"` // mean, 1–5
	Thesis      int     `json:"specificity_thesis"` // 1–5
	FeatureText int     `json:"specificity_features"`
	Parts       int     `json:"specificity_parts"`
	Wrong       int     `json:"wrong_claims"`
	Output      int     `json:"output_features"`
	Scenarios   int     `json:"output_scenarios"`
	// The drafts of the team's chapters: mean, 1–5; zero when there were none.
	DraftsUseful   float64 `json:"drafts_useful,omitempty"`
	DraftsAccurate float64 `json:"drafts_accurate,omitempty"`
}

func half(found string) float64 {
	switch found {
	case "yes":
		return 1
	case "partly":
		return 0.5
	}
	return 0
}

func clamp(n int) int { return min(5, max(1, n)) }

func score(v Verdict, o Output) Scores {
	s := Scores{Output: len(o.Features), Scenarios: len(o.Scenarios), Wrong: len(v.Wrong),
		Thesis: clamp(v.Specificity.Thesis), FeatureText: clamp(v.Specificity.Features), Parts: clamp(v.Specificity.Parts)}
	for _, f := range v.Features {
		s.Found += half(f.Found)
	}
	if len(v.Features) > 0 {
		s.Found /= float64(len(v.Features))
	}
	layout := 0
	for _, e := range v.Extra {
		if e.Kind == "layout" {
			layout++
		}
	}
	if s.Output > 0 {
		s.Layout = float64(layout) / float64(s.Output)
	}
	for _, st := range v.Stories {
		s.Stories += half(st.Found)
	}
	if len(v.Stories) > 0 {
		s.Stories /= float64(len(v.Stories))
	}
	for _, sc := range v.Scenarios {
		s.Concrete += float64(clamp(sc.Concrete))
		s.Accurate += float64(clamp(sc.Accurate))
	}
	if n := len(v.Scenarios); n > 0 {
		s.Concrete /= float64(n)
		s.Accurate /= float64(n)
	}
	if len(o.Drafts) > 0 {
		for _, d := range v.Drafts {
			s.DraftsUseful += float64(clamp(d.Useful))
			s.DraftsAccurate += float64(clamp(d.Accurate))
		}
		if n := len(v.Drafts); n > 0 {
			s.DraftsUseful /= float64(n)
			s.DraftsAccurate /= float64(n)
		}
	}
	return s
}

func report(args []string) error {
	fs := flag.NewFlagSet("report", flag.ExitOnError)
	runDir := fs.String("run", "", "the run's folder")
	fs.Parse(args)
	if *runDir == "" {
		usage()
	}
	files, _ := filepath.Glob(filepath.Join(*runDir, "*.judged.json"))
	sort.Strings(files)
	fmt.Println("| Subject | Features found | Shaped by the code | Stories found | Scenarios (concrete / accurate) | Specific: thesis · features · parts | Wrong claims | Drafts (useful / accurate) | Output | Cost | Time |")
	fmt.Println("|---|---|---|---|---|---|---|---|---|---|---|")
	for _, f := range files {
		subject := strings.TrimSuffix(filepath.Base(f), ".judged.json")
		var j struct {
			Scores Scores `json:"scores"`
		}
		b, _ := os.ReadFile(f)
		if err := json.Unmarshal(b, &j); err != nil {
			return err
		}
		var o Output
		ob, _ := os.ReadFile(filepath.Join(*runDir, subject+".json"))
		json.Unmarshal(ob, &o)
		s := j.Scores
		drafts := "—"
		if s.DraftsUseful > 0 {
			drafts = fmt.Sprintf("%.1f / %.1f", s.DraftsUseful, s.DraftsAccurate)
		}
		fmt.Printf("| %s | %.0f%% | %.0f%% | %.0f%% | %.1f / %.1f | %d · %d · %d | %d | %s | %d features, %d scenarios | $%.3f | %.0f s |\n",
			subject, 100*s.Found, 100*s.Layout, 100*s.Stories, s.Concrete, s.Accurate, s.Thesis, s.FeatureText, s.Parts,
			s.Wrong, drafts, s.Output, s.Scenarios, o.Cost, o.Seconds)
	}
	return nil
}
