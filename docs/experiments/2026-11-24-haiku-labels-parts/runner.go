// measure: labels and what each part does, on one model, for one copy of a subject. With -dry it
// only asks the Consent what would be sent and what it should cost, and sends nothing.
package main

import (
	"context"
	"encoding/json"
	"errors"
	"flag"
	"fmt"
	"io"
	"os"

	"github.com/cruzambrociogl/archdoc"
)

func main() {
	root := flag.String("repo", "", "the copy to document")
	model := flag.String("model", "", "the model for both jobs")
	dry := flag.Bool("dry", false, "estimate only")
	out := flag.String("out", "", "where the result goes")
	flag.Parse()

	var asked []archdoc.Request
	consent := func(r archdoc.Request) error {
		asked = append(asked, r)
		if *dry {
			return nil
		}
		return nil
	}
	o := archdoc.GenerateOptions{Log: io.Discard, History: true, DryRun: *dry,
		Label:   &archdoc.LabelOptions{Model: *model, Consent: consent},
		Explain: &archdoc.ExplainOptions{Model: *model, Consent: consent}}
	_, err := archdoc.Generate(context.Background(), *root, o)
	res := map[string]any{}
	if *dry {
		est := 0.0
		for _, a := range asked {
			est += a.Estimate
			res[a.What] = map[string]any{"requests": len(a.Plans), "bytes": a.Bytes, "usd": a.Estimate, "known": a.EstimateKnown}
		}
		res["estimate"] = est
		if err != nil && !errors.Is(err, archdoc.ErrStopped) {
			res["error"] = err.Error()
		}
	} else {
		if err != nil {
			res["error"] = err.Error()
		}
		list, _ := archdoc.ReadEnhancements(*root)
		if len(list) > 0 {
			res["enhancement"] = list[0]
		}
		m, _, _ := archdoc.CommittedModel(*root)
		descs := map[string]string{}
		for _, n := range m.Nodes {
			if n.Description != "" && n.DescProv.Note != "" {
				descs[n.ID] = n.Description
			}
		}
		labels := map[string]string{}
		for _, e := range m.Edges {
			if e.LabelProv.Note != "" {
				labels[e.From+" > "+e.To] = e.Label
			}
		}
		parts := map[string][]string{}
		for _, x := range m.Explanations {
			for _, c := range x.Claims {
				parts[x.Element] = append(parts[x.Element], c.Text)
			}
		}
		res["descriptions"], res["labels"], res["parts"] = descs, labels, parts
	}
	b, _ := json.MarshalIndent(res, "", "  ")
	if *out != "" {
		os.WriteFile(*out, b, 0o644)
	}
	fmt.Println(string(b[:min(len(b), 400)]))
}
