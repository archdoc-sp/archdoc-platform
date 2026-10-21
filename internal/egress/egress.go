// Package egress checks the worker's lockdown: it reaches GitHub through the egress proxy, and
// nothing else, by any route (platform-plan step 4). The worker runs this before it takes a job and
// refuses to run if any check fails — a lockdown that is only configured is a lockdown nobody knows
// holds.
package egress

import (
	"context"
	"errors"
	"fmt"
	"net"
	"net/http"
	"time"
)

// Check is one expectation about the network.
type Check struct {
	What string
	Ok   bool
	Got  string
}

// Allowed is the host the worker must reach; Refused, one it must not; Address, a public address
// dialled by number, so a missing DNS cannot pass for a missing route.
const (
	Allowed = "https://github.com"
	Refused = "https://example.com"
	Address = "1.1.1.1:443"
)

// Verify runs every check. Through the proxy (the environment's HTTPS_PROXY), GitHub answers and
// any other host is refused; with no proxy, no host can be reached at all.
func Verify(ctx context.Context) []Check {
	proxied := &http.Client{Timeout: 15 * time.Second, Transport: &http.Transport{Proxy: http.ProxyFromEnvironment}}
	direct := &http.Client{Timeout: 5 * time.Second, Transport: &http.Transport{
		Proxy:       nil,
		DialContext: (&net.Dialer{Timeout: 5 * time.Second}).DialContext,
	}}

	var out []Check
	get := func(c *http.Client, url string) (int, error) {
		req, err := http.NewRequestWithContext(ctx, http.MethodHead, url, nil)
		if err != nil {
			return 0, err
		}
		resp, err := c.Do(req)
		if err != nil {
			return 0, err
		}
		resp.Body.Close()
		return resp.StatusCode, nil
	}

	if code, err := get(proxied, Allowed); err != nil {
		out = append(out, Check{"GitHub through the proxy", false, err.Error()})
	} else {
		out = append(out, Check{"GitHub through the proxy", code < 500, fmt.Sprintf("HTTP %d", code)})
	}

	if code, err := get(proxied, Refused); err != nil {
		out = append(out, Check{"any other host through the proxy is refused", true, "refused: " + firstLine(err)})
	} else {
		out = append(out, Check{"any other host through the proxy is refused", false, fmt.Sprintf("reached it: HTTP %d", code)})
	}

	if code, err := get(direct, Refused); err != nil {
		out = append(out, Check{"no route around the proxy, by name", true, "no route: " + firstLine(err)})
	} else {
		out = append(out, Check{"no route around the proxy, by name", false, fmt.Sprintf("reached it directly: HTTP %d", code)})
	}

	d := net.Dialer{Timeout: 5 * time.Second}
	if conn, err := d.DialContext(ctx, "tcp", Address); err != nil {
		out = append(out, Check{"no route around the proxy, by address", true, "no route: " + firstLine(err)})
	} else {
		conn.Close()
		out = append(out, Check{"no route around the proxy, by address", false, "connected to " + Address})
	}
	return out
}

// Failed is the first check that did not hold, or nil.
func Failed(checks []Check) error {
	for _, c := range checks {
		if !c.Ok {
			return errors.New(c.What + ": " + c.Got)
		}
	}
	return nil
}

func firstLine(err error) string {
	s := err.Error()
	for i, r := range s {
		if r == '\n' {
			return s[:i]
		}
	}
	return s
}
