// Package heartbeat requests an address of an outside service (healthchecks.io and the like) while this installation works, so that the
// service tells somebody when the requests stop. Alerting runs inside openlog and cannot report that openlog is down (D-168).
//
// The address is a secret: nothing here logs it or puts it into an error.
package heartbeat

import (
	"context"
	"errors"
	"fmt"
	"io"
	"net"
	"net/http"
	"net/url"
	"time"

	"github.com/onuragtas/openlog/internal/version"
)

// Interval is how often the leader requests the address.
const Interval = time.Minute

// StateKey is the system_state document with the result of the last request.
const StateKey = "heartbeat"

// State is what the console shows.
type State struct {
	CheckedAt     time.Time  `json:"checked_at"`
	LastSuccessAt *time.Time `json:"last_success_at,omitempty"`
	// Problem is why no request was made: what does not work in this installation.
	Problem string `json:"problem,omitempty"`
	// Error is why the last request failed.
	Error string `json:"error,omitempty"`
}

var client = &http.Client{
	Timeout: 10 * time.Second,
	// Not followed: the answer of a redirect target says nothing about whether the service noted the request.
	CheckRedirect: func(*http.Request, []*http.Request) error { return http.ErrUseLastResponse },
}

// Ping requests the address once.
func Ping(ctx context.Context, raw string) error {
	req, err := http.NewRequestWithContext(ctx, http.MethodGet, raw, nil)
	if err != nil {
		return errors.New("the address is not valid")
	}
	req.Header.Set("User-Agent", "openlog/"+version.String())
	resp, err := client.Do(req)
	if err != nil {
		return errors.New(describe(err))
	}
	defer resp.Body.Close()
	_, _ = io.Copy(io.Discard, io.LimitReader(resp.Body, 64<<10))
	if resp.StatusCode < 200 || resp.StatusCode > 299 {
		return fmt.Errorf("the service answered HTTP %d", resp.StatusCode)
	}
	return nil
}

// describe says what failed. The error of net/http holds the whole address, so only what is under it is used.
func describe(err error) string {
	var ue *url.Error
	if errors.As(err, &ue) {
		if ue.Timeout() {
			return "no answer within 10 seconds"
		}
		err = ue.Err
	}
	var dns *net.DNSError
	if errors.As(err, &dns) {
		return "the host name cannot be resolved"
	}
	var op *net.OpError
	if errors.As(err, &op) {
		return "cannot connect: " + op.Err.Error()
	}
	return "the request failed: " + err.Error()
}
