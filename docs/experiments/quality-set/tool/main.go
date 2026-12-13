// qualityset: the quality round's runner and judge (docs/local-version.md §16.2).
//
//	run    a fresh copy of a subject, enhanced as Enhance with AI does — descriptions, what each part
//	       does, the whole system — and what the AI wrote saved beside what it cost
//	judge  a model reads the user's answer key (../<subject>.md) beside a run's output and scores it
//	report every judged subject of a run, as one table
//
// Where AI runs is said, never inherited: -where online runs with an empty configuration folder, so
// the person's settings (a local model) cannot answer in Claude's place; -where local names the model
// through ARCHDOC_MODEL_URL and ARCHDOC_MODEL. A run whose recorded model is not the one asked for is
// refused, not saved.
package main

import (
	"fmt"
	"os"
)

func main() {
	if len(os.Args) < 2 {
		usage()
	}
	var err error
	switch os.Args[1] {
	case "run":
		err = run(os.Args[2:])
	case "judge":
		err = judge(os.Args[2:])
	case "report":
		err = report(os.Args[2:])
	default:
		usage()
	}
	if err != nil {
		fmt.Fprintln(os.Stderr, "qualityset:", err)
		os.Exit(1)
	}
}

func usage() {
	fmt.Fprintln(os.Stderr, `usage:
  qualityset run    -subject <name> -repo <path> -where online|local [-model <id>] -out <dir> [-dry]
  qualityset judge  -subject <name> -run <dir> -model <id> [-dry]
  qualityset report -run <dir>`)
	os.Exit(2)
}
