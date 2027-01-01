package scanner

import (
	"bytes"
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"net/http"
	"net/url"
	"time"

	"github.com/onuragtas/openlog/internal/security"
	"github.com/onuragtas/openlog/internal/version"
)

// Client talks to openlog.
type Client struct {
	base, key string
	http      *http.Client
}

// NewClient creates a client.
func NewClient(base, key string) *Client {
	return &Client{base: base, key: key, http: &http.Client{Timeout: 2 * time.Minute,
		// The key goes to the configured address and nowhere else.
		CheckRedirect: func(*http.Request, []*http.Request) error { return http.ErrUseLastResponse }}}
}

// Job is a scan to run.
type Job struct {
	ID         string               `json:"id"`
	Scan       string               `json:"scan"`
	Scanner    string               `json:"scanner"`
	Kind       string               `json:"kind"`
	Ref        string               `json:"ref"`
	Name       string               `json:"name"`
	Scope      string               `json:"scope"`
	Addresses  []string             `json:"addresses"`
	Options    security.ScanOptions `json:"options"`
	MinQoD     int                  `json:"min_qod"`
	StartedAt  time.Time            `json:"started_at"`
	DeadlineAt time.Time            `json:"deadline_at"`
}

// Claim is what the scanner says when it asks for work.
type Claim struct {
	Instance string                   `json:"instance"`
	Version  string                   `json:"version"`
	State    string                   `json:"state"`
	Engines  []security.ScannerEngine `json:"engines"`
	Paused   bool                     `json:"paused"`
}

// statusError is an answer other than 2xx.
type statusError struct {
	status  int
	message string
}

func (e *statusError) Error() string {
	return fmt.Sprintf("openlog answered %d: %s", e.status, e.message)
}

// final reports whether asking again gives the same answer.
func final(err error) bool {
	var se *statusError
	return errors.As(err, &se) && se.status >= 400 && se.status < 500 && se.status != http.StatusTooManyRequests && se.status != http.StatusRequestTimeout
}

func (c *Client) post(ctx context.Context, path string, in, out any) error {
	body, err := json.Marshal(in)
	if err != nil {
		return err
	}
	req, err := http.NewRequestWithContext(ctx, http.MethodPost, c.base+"/api/v1/security"+path, bytes.NewReader(body))
	if err != nil {
		return err
	}
	req.Header.Set("Authorization", "Bearer "+c.key)
	req.Header.Set("Content-Type", "application/json")
	req.Header.Set("User-Agent", "openlog-scanner/"+version.String())
	res, err := c.http.Do(req)
	if err != nil {
		return err
	}
	defer res.Body.Close()
	data, err := io.ReadAll(io.LimitReader(res.Body, 1<<20))
	if err != nil {
		return err
	}
	if res.StatusCode/100 != 2 {
		var e struct {
			Error struct {
				Message string `json:"message"`
			} `json:"error"`
		}
		_ = json.Unmarshal(data, &e)
		return &statusError{res.StatusCode, security.Clean(e.Error.Message, 500)}
	}
	return json.Unmarshal(data, out)
}

// Claim asks for the scan that is due; nil with a reason when there is none.
func (c *Client) Claim(ctx context.Context, in Claim) (*Job, string, error) {
	var out struct {
		Job    *Job   `json:"job"`
		Reason string `json:"reason"`
	}
	err := c.post(ctx, "/scanner/claim", in, &out)
	return out.Job, out.Reason, err
}

// Heartbeat keeps the scan and returns why it has to stop ("" = go on).
func (c *Client) Heartbeat(ctx context.Context, id, phase string, progress int) (string, error) {
	var out struct {
		Reason string `json:"reason"`
	}
	err := c.post(ctx, "/scanner/jobs/"+url.PathEscape(id)+"/heartbeat", map[string]any{"phase": phase, "progress": progress}, &out)
	return out.Reason, err
}

// resultsPart is how many findings go into one request.
const resultsPart = 1000

// Send sends the outcome of a scan, in parts when it is large. Each part is tried until ctx ends; openlog recognizes one it has.
func (c *Client) Send(ctx context.Context, j *Job, status, problem string, findings []security.ResultsFinding) error {
	for first := true; first || len(findings) > 0; first = false {
		n := min(len(findings), resultsPart)
		body := security.Results{Run: security.ResultsRun{ID: j.ID, Scanner: j.Scanner, Scope: []string{j.Scope}, Status: status, More: n < len(findings),
			StartedAt: j.StartedAt, Error: problem}, Findings: findings[:n]}
		for wait := time.Second; ; wait = min(2*wait, 30*time.Second) {
			var out struct{}
			err := c.post(ctx, "/results", body, &out)
			if err == nil {
				break
			}
			if final(err) || ctx.Err() != nil {
				return err
			}
			select {
			case <-ctx.Done():
				return err
			case <-time.After(wait):
			}
		}
		findings = findings[n:]
	}
	return nil
}
