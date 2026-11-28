package explained

import (
	"strings"
	"testing"
)

// A stored explanation is sent without the facts' labels in its words; one that isn't JSON is sent
// as it is.
func TestReadable(t *testing.T) {
	stored := `{"thesis":{"text":"A NestJS API (svc:api) keeps orders (code:19).","cites":["svc:api"]},"features":[],"concepts":[],"scenarios":null,"review":null,"calls":[],"cost":0,"cost_known":true}`
	got := string(Readable([]byte(stored)))
	if !strings.Contains(got, `"A NestJS API keeps orders."`) || strings.Contains(got, "(code:19)") {
		t.Errorf("readable: %s", got)
	}
	if !strings.Contains(got, `"cites":["svc:api"]`) {
		t.Errorf("the citations went with the labels: %s", got)
	}
	if string(Readable([]byte("not json"))) != "not json" {
		t.Error("something not an explanation was changed")
	}
}
