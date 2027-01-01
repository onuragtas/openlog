package reviewer

import (
	"bytes"
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"net/http"
	"time"

	"github.com/onuragtas/openlog/internal/version"
)

// Work is a review as openlog hands it out.
type Work struct {
	ID           string          `json:"id"`
	Kind         string          `json:"kind"`
	Language     string          `json:"language"`
	System       string          `json:"system"`
	Prompt       string          `json:"prompt"`
	AnswerSchema json.RawMessage `json:"answer_schema"`
	Questions    []Question      `json:"questions"`
	DeadlineAt   time.Time       `json:"deadline_at"`
}

// Question is a question the tool may ask.
type Question struct {
	Name        string          `json:"name"`
	Description string          `json:"description"`
	InputSchema json.RawMessage `json:"input_schema"`
}

// Reply is openlog's answer to a question.
type Reply struct {
	Text   string `json:"text"`
	Failed bool   `json:"failed"`
}

// Usage is what the tool says it used.
type Usage struct {
	Requests     int   `json:"requests"`
	InputTokens  int64 `json:"input_tokens"`
	CachedTokens int64 `json:"cached_tokens"`
	OutputTokens int64 `json:"output_tokens"`
}

type polled struct {
	Wanted bool  `json:"wanted"`
	Test   bool  `json:"test"`
	Job    *Work `json:"job"`
}

type client struct {
	base, token, instance string
	http                  *http.Client
}

func newClient(c Config) *client {
	return &client{base: c.APIURL, token: c.Token, instance: c.Instance, http: &http.Client{Timeout: time.Minute,
		// The token goes to the configured address and nowhere else.
		CheckRedirect: func(*http.Request, []*http.Request) error { return http.ErrUseLastResponse }}}
}

// statusError is an answer other than 2xx.
type statusError struct {
	status  int
	message string
}

func (e *statusError) Error() string {
	return fmt.Sprintf("openlog answered %d: %s", e.status, e.message)
}

// errOver: openlog ended the review.
var errOver = errors.New("openlog ended the review")

// post sends in, with the name of this reviewer, and reads the answer into out (nil = there is none).
func (c *client) post(ctx context.Context, path string, in map[string]any, out any) error {
	in["instance"] = c.instance
	body, err := json.Marshal(in)
	if err != nil {
		return err
	}
	req, err := http.NewRequestWithContext(ctx, http.MethodPost, c.base+"/api/v1/security/reviewer"+path, bytes.NewReader(body))
	if err != nil {
		return err
	}
	req.Header.Set("Authorization", "Bearer "+c.token)
	req.Header.Set("Content-Type", "application/json")
	req.Header.Set("User-Agent", "openlog-reviewer/"+version.String())
	res, err := c.http.Do(req)
	if err != nil {
		return err
	}
	defer res.Body.Close()
	data, err := io.ReadAll(io.LimitReader(res.Body, 1<<20))
	if err != nil {
		return err
	}
	switch {
	case res.StatusCode == http.StatusConflict:
		return errOver
	case res.StatusCode/100 != 2:
		var e struct {
			Error struct {
				Message string `json:"message"`
			} `json:"error"`
		}
		_ = json.Unmarshal(data, &e)
		return &statusError{res.StatusCode, clip(e.Error.Message, 300)}
	case out == nil:
		return nil
	}
	return json.Unmarshal(data, out)
}

func clip(s string, n int) string {
	if r := []rune(s); len(r) > n {
		return string(r[:n]) + "…"
	}
	return s
}
