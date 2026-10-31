// readmodel prints archdoc's model of a repository as JSON, built in memory: nothing is written.
package main

import (
	"encoding/json"
	"fmt"
	"os"

	"github.com/cruzambrociogl/archdoc"
)

func main() {
	m, err := archdoc.ReadModel(os.Args[1])
	if err != nil {
		fmt.Fprintln(os.Stderr, err)
		os.Exit(1)
	}
	enc := json.NewEncoder(os.Stdout)
	if err := enc.Encode(m); err != nil {
		fmt.Fprintln(os.Stderr, err)
		os.Exit(1)
	}
}
