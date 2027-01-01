package containers

import (
	"context"
	"encoding/json"
	"strings"
	"time"
)

// The digests of an image change only when it is pulled again under another name.
const (
	imageRefresh    = time.Hour
	maxImageDigests = 20
)

type imageEntry struct {
	digests []string
	at      time.Time
}

// parseImage reads the registry digests of a GET /images/{id}/json response; the result is never nil.
func parseImage(body []byte) ([]string, error) {
	var raw struct {
		RepoDigests []string `json:"RepoDigests"`
	}
	if err := json.Unmarshal(body, &raw); err != nil {
		return nil, err
	}
	out := []string{}
	for _, d := range raw.RepoDigests {
		if strings.Contains(d, "@sha256:") && len(d) <= 512 && len(out) < maxImageDigests {
			out = append(out, d)
		}
	}
	return out, nil
}

// inspectImages fills ImageDigests of the running containers, one request per image and hour. One that fails leaves them unknown. Called with s.mu
// held.
func (s *Source) inspectImages(ctx context.Context, sock string, cs []Container) {
	now := time.Now()
	live := map[string]imageEntry{}
	n := 0
	for i := range cs {
		c := &cs[i]
		if c.State != "running" || !strings.HasPrefix(c.ImageID, "sha256:") {
			continue
		}
		e, ok := live[c.ImageID]
		if !ok {
			if e, ok = s.images[c.ImageID]; (!ok || now.Sub(e.at) >= imageRefresh) && n < maxInspectPerList {
				n++
				if body, err := s.get(ctx, sock, "/images/"+c.ImageID+"/json"); err == nil {
					if digests, err := parseImage(body); err == nil {
						e, ok = imageEntry{digests: digests, at: now}, true
					}
				}
			}
			if !ok {
				continue
			}
			live[c.ImageID] = e
		}
		c.ImageDigests = e.digests
	}
	s.images = live
}
