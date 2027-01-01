package firewall

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"net/http"
	"net/url"
	"time"
)

const cloudflareAPI = "https://api.cloudflare.com/client/v4"

// Cloudflare changes one custom list of IP addresses of an account (https://developers.cloudflare.com/waf/tools/lists/). Changes to a list run in
// the background there, one per account at a time. The token needs "Account Filter Lists: Edit" and nothing else.
type Cloudflare struct {
	base, account, list, token string
	http                       *http.Client
	poll                       time.Duration
}

// NewCloudflare creates the client for the list with this name.
func NewCloudflare(account, list, token string, guard Guard) *Cloudflare {
	return &Cloudflare{base: cloudflareAPI, account: account, list: list, token: token, http: newHTTPClient(nil, guard), poll: time.Second}
}

func (c *Cloudflare) call(ctx context.Context, method, path string, body, out any) (after string, err error) {
	status, b, err := roundTrip(ctx, c.http, method, c.base+"/accounts/"+url.PathEscape(c.account)+"/rules/lists"+path,
		http.Header{"Authorization": {"Bearer " + c.token}}, body, c.token)
	if err != nil {
		return "", err
	}
	var env struct {
		Success bool `json:"success"`
		Errors  []struct {
			Code    int    `json:"code"`
			Message string `json:"message"`
		} `json:"errors"`
		Result json.RawMessage `json:"result"`
		Info   struct {
			Cursors struct {
				After string `json:"after"`
			} `json:"cursors"`
		} `json:"result_info"`
	}
	jerr := json.Unmarshal(b, &env)
	if status < 200 || status > 299 || (jerr == nil && !env.Success) {
		msg := ""
		if len(env.Errors) > 0 {
			msg = fmt.Sprintf("%s (%d)", env.Errors[0].Message, env.Errors[0].Code)
		}
		return "", statusError("Cloudflare", status, msg, c.token)
	}
	if jerr == nil && out != nil {
		jerr = json.Unmarshal(env.Result, out)
	}
	if jerr != nil {
		return "", errors.New("Cloudflare gave an answer that openlog does not understand")
	}
	return env.Info.Cursors.After, nil
}

func (c *Cloudflare) listID(ctx context.Context) (string, error) {
	var lists []struct {
		ID   string `json:"id"`
		Name string `json:"name"`
		Kind string `json:"kind"`
	}
	if _, err := c.call(ctx, http.MethodGet, "", nil, &lists); err != nil {
		return "", err
	}
	for _, l := range lists {
		if l.Name != c.list {
			continue
		}
		if l.Kind != "ip" {
			return "", fmt.Errorf("the Cloudflare list %s holds %s and not IP addresses", c.list, l.Kind)
		}
		return l.ID, nil
	}
	return "", fmt.Errorf("the Cloudflare account has no list %s: create it (type IP) together with the rule that uses it", c.list)
}

func (c *Cloudflare) items(ctx context.Context, list string) ([]item, error) {
	var out []item
	cursor := ""
	for range 1100 { // 500 000 entries, the most an account can have, and some
		q := url.Values{"per_page": {"500"}}
		if cursor != "" {
			q.Set("cursor", cursor)
		}
		var page []struct {
			ID      string `json:"id"`
			IP      string `json:"ip"`
			Comment string `json:"comment"`
		}
		after, err := c.call(ctx, http.MethodGet, "/"+list+"/items?"+q.Encode(), nil, &page)
		if err != nil {
			return nil, err
		}
		for _, x := range page {
			out = append(out, item{addr: x.IP, note: x.Comment, id: x.ID})
		}
		if after == "" || after == cursor {
			return out, nil
		}
		cursor = after
	}
	return nil, errors.New("the Cloudflare list is too long to read")
}

// Check implements Firewall.
func (c *Cloudflare) Check(ctx context.Context) error {
	id, err := c.listID(ctx)
	if err == nil {
		_, err = c.call(ctx, http.MethodGet, "/"+id+"/items?per_page=1", nil, nil)
	}
	return err
}

// change starts a change and waits for its end.
func (c *Cloudflare) change(ctx context.Context, method, list string, body any) error {
	var op struct {
		ID string `json:"operation_id"`
	}
	if _, err := c.call(ctx, method, "/"+list+"/items", body, &op); err != nil {
		return err
	}
	if op.ID == "" {
		return errors.New("Cloudflare did not say which operation it started")
	}
	for range 60 {
		var st struct {
			Status string `json:"status"`
			Error  string `json:"error"`
		}
		if _, err := c.call(ctx, http.MethodGet, "/bulk_operations/"+url.PathEscape(op.ID), nil, &st); err != nil {
			return err
		}
		switch st.Status {
		case "completed":
			return nil
		case "failed":
			return scrub(fmt.Errorf("Cloudflare could not change the list: %.200s", st.Error), c.token)
		}
		if err := wait(ctx, c.poll); err != nil {
			return err
		}
	}
	return errors.New("Cloudflare has not finished changing the list yet")
}

// Apply implements Firewall. Plan.Unsettled needs nothing here: a change that did not end shows as a difference.
func (c *Cloudflare) Apply(ctx context.Context, p Plan) (Result, error) {
	list, err := c.listID(ctx)
	if err != nil {
		return Result{}, err
	}
	have, err := c.items(ctx, list)
	if err != nil {
		return Result{}, err
	}
	add, remove, res := p.compare(have)
	rewritten := map[string]bool{}
	if len(add) > 0 {
		type entry struct {
			IP      string `json:"ip"`
			Comment string `json:"comment"`
		}
		body := make([]entry, len(add))
		for i, e := range add {
			body[i] = entry{e.Addr.String(), e.Note}
			rewritten[e.Addr.String()] = true
		}
		// Adding an address that is there replaces its comment, so the entry does not have to go first.
		if err := c.change(ctx, http.MethodPost, list, body); err != nil {
			return Result{}, err
		}
	}
	type ref struct {
		ID string `json:"id"`
	}
	refs := []ref{}
	for _, x := range remove {
		if a, ok := Canonical(x.addr); ok && rewritten[a.String()] {
			continue
		}
		refs = append(refs, ref{x.id})
	}
	if len(refs) > 0 {
		// Never without ids: what an empty list means is the provider's decision.
		if err := c.change(ctx, http.MethodDelete, list, map[string]any{"items": refs}); err != nil {
			return Result{}, err
		}
	}
	return res, nil
}
