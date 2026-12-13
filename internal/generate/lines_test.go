package generate

import (
	"strings"
	"testing"
)

// What the engine writes arrives in pieces; each complete line is handed on once, whole.
func TestEachLineIsHandedOnWhole(t *testing.T) {
	var got []string
	l := &lines{each: func(b []byte) { got = append(got, string(b)) }}
	for _, piece := range []string{`{"doing":"rea`, "ding\"}\n{\"doing\":\"writing\"}\n{\"do", "ing\":\"half"} {
		l.Write([]byte(piece))
	}
	if strings.Join(got, "|") != `{"doing":"reading"}|{"doing":"writing"}` {
		t.Errorf("lines: %q", got)
	}
}
