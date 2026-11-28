// Package explained serves an explanation as it reads: an explanation the AI wrote before the
// engine took the facts' labels out of its words — "a draft (code:19)" — is sent without them, in
// both places one is read, the website's runs and a private project's versions.
package explained

import (
	"encoding/json"

	"github.com/cruzambrociogl/archdoc"
)

// Readable is the stored explanation b, its words without the facts' labels; b as it is when it
// isn't one archdoc can read, so a fault elsewhere is not hidden here.
func Readable(b []byte) []byte {
	var it archdoc.Interpretation
	if err := json.Unmarshal(b, &it); err != nil {
		return b
	}
	it.Unlabel()
	out, err := json.Marshal(it)
	if err != nil {
		return b
	}
	return out
}
