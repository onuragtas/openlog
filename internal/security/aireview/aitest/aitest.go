// Package aitest is a stand-in for the Messages API in tests. It answers from a script, in the documented format, and refuses what the real
// API refuses: a missing key, parameters that current models reject, tool calls without results, and a conversation whose past was changed.
package aitest

import (
	"bytes"
	"encoding/json"
	"fmt"
	"io"
	"net/http"
	"net/http/httptest"
	"strings"
	"sync"
	"testing"
)

// Key is the key the stand-in accepts.
const Key = "sk-ant-api03-test-key-of-the-stand-in"

// Call is a tool that the script asks for.
type Call struct {
	Tool  string          `json:"tool"`
	Input json.RawMessage `json:"input"`
}

// Turn is one response: tool calls, or a text that ends the conversation.
type Turn struct {
	Calls []Call          `json:"calls"`
	Text  json.RawMessage `json:"answer"`
	// Stop overrides the stop reason.
	Stop string `json:"stop"`
	// Status and Error answer with an error instead.
	Status int    `json:"status"`
	Error  string `json:"error"`
	// Wait holds the response until it is closed or the client gives up.
	Wait <-chan struct{} `json:"-"`
}

// Server is a running stand-in.
type Server struct {
	URL string

	mu       sync.Mutex
	turns    []Turn
	requests []string
	said     []json.RawMessage // the content of each response, to compare with what comes back
}

// New starts a stand-in that answers with the turns in order; the last one repeats.
func New(t testing.TB, turns ...Turn) *Server {
	s := &Server{turns: turns}
	srv := httptest.NewServer(http.HandlerFunc(s.serve))
	t.Cleanup(srv.Close)
	s.URL = srv.URL
	return s
}

// Requests are the bodies received.
func (s *Server) Requests() []string {
	s.mu.Lock()
	defer s.mu.Unlock()
	return append([]string(nil), s.requests...)
}

type message struct {
	Role    string            `json:"role"`
	Content []json.RawMessage `json:"content"`
}

func refuse(w http.ResponseWriter, status int, kind, msg string) {
	w.Header().Set("Content-Type", "application/json")
	w.Header().Set("x-should-retry", "false")
	w.WriteHeader(status)
	_ = json.NewEncoder(w).Encode(map[string]any{"type": "error", "error": map[string]any{"type": kind, "message": msg}, "request_id": "req_test"})
}

func (s *Server) serve(w http.ResponseWriter, r *http.Request) {
	body, _ := io.ReadAll(r.Body)
	s.mu.Lock()
	n := len(s.requests)
	s.requests = append(s.requests, string(body))
	turn := s.turns[min(n, len(s.turns)-1)]
	said := append([]json.RawMessage(nil), s.said...)
	s.mu.Unlock()
	if r.Header.Get("x-api-key") != Key && r.Header.Get("Authorization") != "Bearer "+Key { // the library sends the second form
		refuse(w, http.StatusUnauthorized, "authentication_error", "invalid API key")
		return
	}
	if msg := invalid(r, body, said); msg != "" {
		refuse(w, http.StatusBadRequest, "invalid_request_error", msg)
		return
	}
	if turn.Wait != nil {
		select {
		case <-turn.Wait:
		case <-r.Context().Done():
			return
		}
	}
	if turn.Status != 0 {
		refuse(w, turn.Status, map[int]string{429: "rate_limit_error", 529: "overloaded_error", 403: "permission_error", 404: "not_found_error"}[turn.Status], turn.Error)
		return
	}
	// A thinking block comes first, without its text, as current models send it.
	content := []map[string]any{{"type": "thinking", "thinking": "", "signature": fmt.Sprintf("signature-%d", n)}}
	stop := "end_turn"
	for i, c := range turn.Calls {
		stop = "tool_use"
		in := c.Input
		if len(in) == 0 {
			in = json.RawMessage(`{}`)
		}
		content = append(content, map[string]any{"type": "tool_use", "id": fmt.Sprintf("toolu_%d_%d", n, i), "name": c.Tool, "input": in})
	}
	if len(turn.Calls) == 0 && len(turn.Text) > 0 {
		text := string(turn.Text)
		var plain string
		if json.Unmarshal(turn.Text, &plain) == nil {
			text = plain
		}
		content = append(content, map[string]any{"type": "text", "text": text, "citations": nil})
	}
	resp := map[string]any{"id": fmt.Sprintf("msg_%d", n), "type": "message", "role": "assistant", "content": content, "stop_reason": stop, "stop_sequence": nil,
		"usage": map[string]any{"input_tokens": 100, "cache_creation_input_tokens": 50, "cache_read_input_tokens": 1000, "output_tokens": 200}}
	if turn.Stop != "" {
		resp["stop_reason"] = turn.Stop
		if turn.Stop == "refusal" {
			resp["content"] = []any{}
			resp["stop_details"] = map[string]any{"type": "refusal", "category": "cyber", "explanation": "This request was declined."}
		}
	}
	var in struct {
		Model string `json:"model"`
	}
	_ = json.Unmarshal(body, &in)
	resp["model"] = in.Model
	raw, _ := json.Marshal(resp["content"])
	s.mu.Lock()
	s.said = append(s.said, raw)
	s.mu.Unlock()
	w.Header().Set("Content-Type", "application/json")
	_ = json.NewEncoder(w).Encode(resp)
}

// invalid says why the real API would answer 400.
func invalid(r *http.Request, body []byte, said []json.RawMessage) string {
	if r.Method != http.MethodPost || r.URL.Path != "/v1/messages" {
		return "unexpected " + r.Method + " " + r.URL.Path
	}
	if r.Header.Get("anthropic-version") == "" {
		return "anthropic-version: header is required"
	}
	var in map[string]json.RawMessage
	if err := json.Unmarshal(body, &in); err != nil {
		return err.Error()
	}
	for _, k := range []string{"model", "max_tokens", "messages"} {
		if len(in[k]) == 0 {
			return k + ": field required"
		}
	}
	for _, k := range []string{"temperature", "top_p", "top_k"} {
		if len(in[k]) > 0 {
			return k + ": not supported for this model"
		}
	}
	if bytes.Contains(in["thinking"], []byte("budget_tokens")) || bytes.Contains(in["thinking"], []byte("disabled")) {
		return "thinking: not supported for this model"
	}
	if bytes.Contains(in["tool_choice"], []byte(`"any"`)) || bytes.Contains(in["tool_choice"], []byte(`"tool"`)) {
		return `tool_choice: type "tool" and "any" are not supported for this model.`
	}
	beta := r.Header.Get("anthropic-beta")
	if len(in["fallbacks"]) > 0 && (!strings.Contains(beta, "server-side-fallback-2026-07-01") || bytes.Contains(in["model"], []byte("haiku"))) {
		return "fallbacks: not supported"
	}
	var messages []message
	if err := json.Unmarshal(in["messages"], &messages); err != nil {
		return "messages: " + err.Error()
	}
	answered := 0
	for i, m := range messages {
		if want := []string{"user", "assistant"}[i%2]; m.Role != want {
			return fmt.Sprintf("messages.%d: role must be %s", i, want)
		}
		if m.Role != "assistant" {
			continue
		}
		// What Claude said has to come back as it was; otherwise its thinking is refused.
		for answered < len(said) && !same(m.Content, said[answered]) {
			answered++
		}
		if answered == len(said) {
			return fmt.Sprintf("messages.%d: thinking blocks cannot be modified", i)
		}
		answered++
		if i+1 == len(messages) {
			return "prefill is not supported for this model"
		}
		results := map[string]bool{}
		for _, raw := range messages[i+1].Content {
			var b struct {
				Type string `json:"type"`
				ID   string `json:"tool_use_id"`
			}
			_ = json.Unmarshal(raw, &b)
			results[b.ID] = b.Type == "tool_result"
		}
		for _, raw := range m.Content {
			var b struct{ Type, ID string }
			_ = json.Unmarshal(raw, &b)
			if b.Type == "tool_use" && !results[b.ID] {
				return "tool_use ids were found without tool_result blocks immediately after: " + b.ID
			}
		}
	}
	return ""
}

func same(a []json.RawMessage, b json.RawMessage) bool {
	var want []map[string]any
	if json.Unmarshal(b, &want) != nil || len(want) != len(a) {
		return false
	}
	for i, raw := range a {
		var got map[string]any
		if json.Unmarshal(raw, &got) != nil {
			return false
		}
		for _, k := range []string{"type", "text", "thinking", "signature", "id", "name"} {
			if fmt.Sprint(got[k]) != fmt.Sprint(want[i][k]) {
				return false
			}
		}
		x, _ := json.Marshal(got["input"])
		y, _ := json.Marshal(want[i]["input"])
		if !bytes.Equal(x, y) {
			return false
		}
	}
	return true
}
