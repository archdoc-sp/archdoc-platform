// runner: the whole-system explanation (archdoc.Interpret) on a copy of a subject, with whatever
// model the environment names, written to a JSON file with its wall-clock time.
package main

import (
	"context"
	"encoding/json"
	"fmt"
	"io"
	"os"
	"time"

	"github.com/cruzambrociogl/archdoc"
)

func main() {
	root, out := os.Args[1], os.Args[2]
	ctx := context.Background()
	if _, err := archdoc.Generate(ctx, root, archdoc.GenerateOptions{Log: io.Discard}); err != nil {
		fail(err)
	}
	m, ok, err := archdoc.CommittedModel(root)
	if err != nil || !ok {
		fail(fmt.Errorf("no model: %v", err))
	}
	started := time.Now()
	it, err := archdoc.Interpret(ctx, m, archdoc.InterpretOptions{Consent: func(archdoc.Request) error { return nil }})
	took := time.Since(started).Seconds()
	res := map[string]any{"seconds": took, "interpretation": it}
	if err != nil {
		res["error"] = err.Error()
	}
	b, _ := json.MarshalIndent(res, "", "  ")
	if werr := os.WriteFile(out, b, 0o644); werr != nil {
		fail(werr)
	}
	fmt.Printf("%s: %.0fs err=%v\n", out, took, err)
}

func fail(err error) { fmt.Fprintln(os.Stderr, err); os.Exit(1) }
