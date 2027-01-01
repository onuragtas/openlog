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
	"slices"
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
	// Exclude are addresses of a network that have an agent already, which a discovery leaves alone.
	Exclude []string `json:"exclude"`

	// Features are what this openlog knows; an older one sends none (docs/contracts/scanner.md §4.5).
	Features []string `json:"features"`
	// Requested: a person asked for this scan, so nothing is left for later.
	Requested bool `json:"requested"`

	// machines are what a discovery found.
	machines []security.ProbedMachine
	// facts are the lists that openlog compares with those of the scan before, and notJudged the rules this scan could not look at.
	facts     []security.ScanFacts
	notJudged []string
}

// knows reports whether openlog understands a feature.
func (j *Job) knows(feature string) bool { return slices.Contains(j.Features, feature) }

// Claim is what the scanner says when it asks for work.
type Claim struct {
	Instance    string                   `json:"instance"`
	Version     string                   `json:"version"`
	State       string                   `json:"state"`
	Engines     []security.ScannerEngine `json:"engines"`
	Paused      bool                     `json:"paused"`
	Environment map[string]string        `json:"environment"`
	Features    []string                 `json:"features"`
}

// Claimed is the answer.
type Claimed struct {
	Job    *Job   `json:"job"`
	Reason string `json:"reason"` // why there is none
	// ConfigRevision names the settings in the console as they are now; "" = an older openlog, which has none.
	ConfigRevision string `json:"config_revision"`
}

// RemoteConfig are the settings from the console (remote.go).
type RemoteConfig struct {
	Revision     string `json:"revision"`
	Organization string `json:"organization"`
	NucleiRate   int    `json:"nuclei_rate"`
	CTURL        string `json:"ct_url"` // "off" = none
	// NucleiUpdates is missing from an older openlog.
	NucleiUpdates *bool `json:"nuclei_updates"`
	GitHub        struct {
		APIURL string `json:"api_url"`
		Token  string `json:"token"`
		// Withheld says why there is no token although one is stored.
		Withheld string `json:"token_withheld"`
	} `json:"github"`
}

// statusError is an answer other than 2xx.
type statusError struct {
	status  int
	message string
	code    string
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
	return c.do(ctx, http.MethodPost, path, body, out)
}

func (c *Client) do(ctx context.Context, method, path string, body []byte, out any) error {
	req, err := http.NewRequestWithContext(ctx, method, c.base+"/api/v1/security"+path, bytes.NewReader(body))
	if err != nil {
		return err
	}
	if c.key != "" {
		req.Header.Set("Authorization", "Bearer "+c.key)
	}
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
				Code    string `json:"code"`
				Message string `json:"message"`
			} `json:"error"`
		}
		_ = json.Unmarshal(data, &e)
		return &statusError{res.StatusCode, security.Clean(e.Error.Message, 500), e.Error.Code}
	}
	if err := json.Unmarshal(data, out); err != nil {
		return errors.New("the answer is not openlog's: is the address right?")
	}
	return nil
}

// Config asks for the settings from the console.
func (c *Client) Config(ctx context.Context) (*RemoteConfig, error) {
	var out RemoteConfig
	return &out, c.do(ctx, http.MethodGet, "/scanner/config", nil, &out)
}

// Claim asks for the scan that is due.
func (c *Client) Claim(ctx context.Context, in Claim) (Claimed, error) {
	var out Claimed
	err := c.post(ctx, "/scanner/claim", in, &out)
	return out, err
}

// Heartbeat keeps the scan and returns why it has to stop ("" = go on).
func (c *Client) Heartbeat(ctx context.Context, id, phase string, progress int) (string, error) {
	var out struct {
		Reason string `json:"reason"`
	}
	err := c.post(ctx, "/scanner/jobs/"+url.PathEscape(id)+"/heartbeat", map[string]any{"phase": phase, "progress": progress}, &out)
	return out.Reason, err
}

// SendMachines sends the machines that a discovery found, before the scan is ended.
func (c *Client) SendMachines(ctx context.Context, j *Job) error {
	return c.insist(ctx, "/scanner/jobs/"+url.PathEscape(j.ID)+"/machines", map[string]any{"machines": j.machines})
}

// factsPart is how many lists, and how many entries, go into one request.
const (
	factListsPart = 200
	factsPart     = 2000
)

// SendFacts sends the lists that the scan read, before it is ended.
func (c *Client) SendFacts(ctx context.Context, j *Job) error {
	path := "/scanner/jobs/" + url.PathEscape(j.ID) + "/facts"
	for list := j.facts; len(list) > 0; {
		n, entries := 1, len(list[0].Facts)
		for n < len(list) && n < factListsPart && entries+len(list[n].Facts) <= factsPart {
			entries += len(list[n].Facts)
			n++
		}
		if err := c.insist(ctx, path, map[string]any{"lists": list[:n]}); err != nil {
			return err
		}
		list = list[n:]
	}
	return nil
}

// insist sends a request until openlog has it, refuses it, or ctx ends.
func (c *Client) insist(ctx context.Context, path string, in any) error {
	for wait := time.Second; ; wait = min(2*wait, 30*time.Second) {
		var out struct{}
		err := c.post(ctx, path, in, &out)
		if err == nil || final(err) || ctx.Err() != nil {
			return err
		}
		select {
		case <-ctx.Done():
			return err
		case <-time.After(wait):
		}
	}
}

// resultsPart is how many findings go into one request.
const resultsPart = 1000

// Send sends the outcome of a scan, in parts when it is large. Each part is tried until ctx ends; openlog recognizes one it has.
func (c *Client) Send(ctx context.Context, j *Job, status, problem string, findings []security.ResultsFinding) error {
	for first := true; first || len(findings) > 0; first = false {
		n := min(len(findings), resultsPart)
		body := security.Results{Run: security.ResultsRun{ID: j.ID, Scanner: j.Scanner, Scope: []string{j.Scope}, Status: status, More: n < len(findings),
			StartedAt: j.StartedAt, Error: problem, NotJudged: j.notJudged}, Findings: findings[:n]}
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
