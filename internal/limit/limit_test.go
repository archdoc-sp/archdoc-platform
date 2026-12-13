package limit

import (
	"net/http/httptest"
	"testing"
	"time"
)

// Three a minute from one address: the fourth waits for the first to age out; another address is
// counted apart.
func TestOneAddressIsLimitedAndOthersAreNot(t *testing.T) {
	at := time.Date(2026, 10, 22, 9, 0, 0, 0, time.UTC)
	l := &PerAddress{N: 3, Window: time.Minute, now: func() time.Time { return at }}
	from := func(addr string) bool {
		r := httptest.NewRequest("POST", "/runs", nil)
		r.RemoteAddr = addr
		return l.Allow(r)
	}
	for i := range 3 {
		if !from("10.0.0.1:5000") {
			t.Fatalf("request %d refused", i+1)
		}
	}
	if from("10.0.0.1:5001") {
		t.Error("a fourth in the minute went ahead")
	}
	if !from("10.0.0.2:5000") {
		t.Error("another address was refused")
	}
	at = at.Add(61 * time.Second)
	if !from("10.0.0.1:5000") {
		t.Error("still refused after the minute")
	}
}
