package firewall

import (
	"context"
	"crypto/x509"
	"encoding/json"
	"errors"
	"fmt"
	"net/http"
	"net/url"
	"slices"
	"strings"
	"time"
)

// PfSense changes the address list of one alias through the REST API package, v2 (https://pfrest.org). The calls it makes:
//
//	GET   /api/v2/firewall/aliases?name=<alias>   the alias: id, type, addresses and their descriptions
//	PATCH /api/v2/firewall/alias                  its addresses and descriptions, nothing else
//	GET   /api/v2/firewall/apply                  what waits to be applied
//	POST  /api/v2/firewall/apply                  apply it
//
// The key needs the privileges api-v2-firewall-aliases-get, api-v2-firewall-alias-patch, api-v2-firewall-apply-get and -post.
type PfSense struct {
	base, alias, key string
	http             *http.Client
	poll             time.Duration
}

// NewPfSense creates the client. base is https://host[:port].
func NewPfSense(base, alias, key string, roots *x509.CertPool, guard Guard) *PfSense {
	return &PfSense{base: strings.TrimRight(base, "/"), alias: alias, key: key, http: newHTTPClient(roots, guard), poll: time.Second}
}

const (
	pfAliases = "/api/v2/firewall/aliases"
	pfAlias   = "/api/v2/firewall/alias"
	pfApply   = "/api/v2/firewall/apply"
)

type pfSenseAlias struct {
	ID      int      `json:"id"`
	Name    string   `json:"name"`
	Type    string   `json:"type"`
	Address []string `json:"address"`
	Detail  []string `json:"detail"`
}

func (c *PfSense) call(ctx context.Context, method, path string, body, out any) error {
	status, b, err := roundTrip(ctx, c.http, method, c.base+path, http.Header{"X-Api-Key": {c.key}}, body, c.key)
	if err != nil {
		return err
	}
	var env struct {
		Message string          `json:"message"`
		Data    json.RawMessage `json:"data"`
	}
	jerr := json.Unmarshal(b, &env)
	if status != http.StatusOK {
		if status == http.StatusNotFound && jerr != nil {
			return errors.New("pfSense has no REST API at this address: install the package pfSense-pkg-RESTAPI, version 2")
		}
		return statusError("pfSense", status, env.Message, c.key)
	}
	if jerr == nil && out != nil {
		jerr = json.Unmarshal(env.Data, out)
	}
	if jerr != nil {
		return errors.New("pfSense gave an answer that is not one of its REST API")
	}
	return nil
}

func (c *PfSense) read(ctx context.Context) (*pfSenseAlias, error) {
	var list []pfSenseAlias
	if err := c.call(ctx, http.MethodGet, pfAliases+"?name="+url.QueryEscape(c.alias), nil, &list); err != nil {
		return nil, err
	}
	for i := range list {
		a := &list[i]
		if a.Name != c.alias {
			continue
		}
		if a.Type != "host" {
			return nil, fmt.Errorf("the pfSense alias %s has the type %s; it has to be Host(s)", c.alias, a.Type)
		}
		for len(a.Detail) < len(a.Address) {
			a.Detail = append(a.Detail, "")
		}
		return a, nil
	}
	return nil, fmt.Errorf("pfSense has no alias %s: create it (type Host(s)) together with the block rule that uses it", c.alias)
}

// pending lists the parts of the firewall with changes that are saved and not applied.
func (c *PfSense) pending(ctx context.Context) ([]string, error) {
	var x struct {
		Applied bool     `json:"applied"`
		Pending []string `json:"pending_subsystems"`
	}
	err := c.call(ctx, http.MethodGet, pfApply, nil, &x)
	if err == nil && !x.Applied && len(x.Pending) == 0 {
		x.Pending = []string{"aliases"} // a version that does not name them
	}
	return x.Pending, err
}

// Check implements Firewall.
func (c *PfSense) Check(ctx context.Context) error {
	if _, err := c.read(ctx); err != nil {
		return err
	}
	_, err := c.pending(ctx)
	return err
}

// Apply implements Firewall.
func (c *PfSense) Apply(ctx context.Context, p Plan) (Result, error) {
	a, err := c.read(ctx)
	if err != nil {
		return Result{}, err
	}
	have := make([]item, len(a.Address))
	for i, v := range a.Address {
		have[i] = item{addr: v, note: a.Detail[i]}
	}
	add, remove, res := p.compare(have)
	changed := len(add)+len(remove) > 0
	if !changed && !p.Unsettled {
		return res, nil
	}
	waiting, err := c.pending(ctx)
	if err != nil {
		return Result{}, err
	}
	if !changed && !slices.Contains(waiting, "aliases") {
		return res, nil
	}
	// pfSense can only apply everything that waits. A rule somebody is still working on must not become active because of a block.
	if other := slices.DeleteFunc(slices.Clone(waiting), func(s string) bool { return s == "aliases" }); len(other) > 0 {
		return Result{}, fmt.Errorf("pfSense has saved changes that are not applied (%s). openlog does not apply the work of others: apply or discard them on the firewall", strings.Join(other, ", "))
	}
	if changed {
		gone := map[item]int{}
		for _, x := range remove {
			gone[x]++
		}
		addrs, notes := []string{}, []string{}
		for _, x := range have {
			if gone[x] > 0 {
				gone[x]--
				continue
			}
			addrs, notes = append(addrs, x.addr), append(notes, x.note)
		}
		for _, e := range add {
			addrs, notes = append(addrs, e.Addr.String()), append(notes, e.Note)
		}
		// The id is a position in pfSense's list and moves when another alias is deleted. The name cannot be changed, so pfSense refuses the
		// call when the id has become another alias in the meantime.
		body := map[string]any{"id": a.ID, "name": a.Name, "address": addrs, "detail": notes}
		if err := c.call(ctx, http.MethodPatch, pfAlias, body, nil); err != nil {
			return Result{}, err
		}
	}
	if err := c.call(ctx, http.MethodPost, pfApply, map[string]any{}, nil); err != nil {
		return Result{}, fmt.Errorf("the alias was changed and could not be applied: %w", err)
	}
	for range 30 {
		if waiting, err = c.pending(ctx); err != nil {
			return Result{}, err
		}
		if !slices.Contains(waiting, "aliases") {
			return res, nil
		}
		if err := wait(ctx, c.poll); err != nil {
			return Result{}, err
		}
	}
	return Result{}, errors.New("the alias was changed, but pfSense has not applied it yet")
}
