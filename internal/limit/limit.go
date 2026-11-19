// Package limit keeps "paste a link" from being used to flood the platform (platform-plan §7, "Rate
// limiting and abuse protection"): so many requests a minute from one address, and so many runs
// waiting at once from everyone.
package limit

import (
	"net"
	"net/http"
	"sync"
	"time"
)

// PerAddress allows at most N requests in a window from one address.
type PerAddress struct {
	N      int
	Window time.Duration

	mu   sync.Mutex
	seen map[string][]time.Time
	now  func() time.Time
}

// Allow says whether the request may go ahead, and counts it if so.
func (l *PerAddress) Allow(r *http.Request) bool {
	addr := r.RemoteAddr
	if host, _, err := net.SplitHostPort(addr); err == nil {
		addr = host
	}
	return l.AllowKey(addr)
}

// AllowKey is Allow for anything else a limit is kept by: a project, a person.
func (l *PerAddress) AllowKey(addr string) bool {
	now := time.Now
	if l.now != nil {
		now = l.now
	}
	t := now()
	l.mu.Lock()
	defer l.mu.Unlock()
	if l.seen == nil {
		l.seen = map[string][]time.Time{}
	}
	recent := l.seen[addr][:0]
	for _, at := range l.seen[addr] {
		if t.Sub(at) < l.Window {
			recent = append(recent, at)
		}
	}
	if len(recent) >= l.N {
		l.seen[addr] = recent
		return false
	}
	l.seen[addr] = append(recent, t)
	// Addresses that have gone quiet are forgotten, so the map does not grow without end.
	if len(l.seen) > 10000 {
		for a, ts := range l.seen {
			if len(ts) == 0 || t.Sub(ts[len(ts)-1]) >= l.Window {
				delete(l.seen, a)
			}
		}
	}
	return true
}
