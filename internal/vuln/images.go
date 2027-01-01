package vuln

import (
	"cmp"
	"context"
	"encoding/json"
	"fmt"
	"slices"
	"strings"
	"time"

	"github.com/jackc/pgx/v5"
)

// Images that run in containers (D-187). The infra agent lists the packages in them like those of the host, and the same advisories apply. The result is
// kept per image and not per container: an image is fixed once, by building or pulling it again.

const (
	maxImages = 5000
	// maxVulnerable bounds the packages that are kept of one image.
	maxVulnerable = 300
)

// ImageHost is a host that runs an image.
type ImageHost struct {
	HostID     string   `json:"host_id"`
	HostName   string   `json:"host_name"`
	Containers []string `json:"containers"`
}

// VulnerablePackage is a source package of an image with known vulnerabilities.
type VulnerablePackage struct {
	Package string `json:"package"`
	Version string `json:"version"`
	// FixedIn is the version that fixes all of CVEs, "" when that of at least one is not published.
	FixedIn  string   `json:"fixed_in"`
	Severity string   `json:"severity"` // the worst one that has a fix, else the worst
	CVEs     []string `json:"cves"`
	// Exploited are those of CVEs that attackers use.
	Exploited []string `json:"exploited,omitempty"`
}

// Image is an image with what is known about it.
type Image struct {
	TenantID   string
	ID         string
	References []string
	Hosts      []ImageHost
	OSID       string
	OSVersion  string
	OSName     string
	Versions   map[string]string
	Go         string
	Packages   int
	Coverage   string
	Reason     string
	Vulnerable []VulnerablePackage

	host Host // what the matcher needs
}

// ImageStore keeps the images of the last match.
type ImageStore interface {
	// SaveImages replaces all images.
	SaveImages(ctx context.Context, list []Image, at time.Time) error
}

// ImagesMatched is the row that says when images were matched.
const ImagesMatched = "matched"

// Reasons of images without packages (agents/infra/internal/inventory/images.go). They replace those of hosts.
const (
	ReasonImageNotRead   = "not_read"
	ReasonImageRPMFormat = "rpm_format"
)

// imageItem is the inventory's item.
type imageItem struct {
	ID         string            `json:"image_id"`
	References []string          `json:"references"`
	Containers []string          `json:"containers"`
	OSID       string            `json:"os_id"`
	OSVersion  string            `json:"os_version_id"`
	OSName     string            `json:"os_name"`
	Manager    string            `json:"manager"`
	Packages   [][]string        `json:"packages"`
	Versions   map[string]string `json:"versions"`
	Go         string            `json:"go"`
	Skipped    string            `json:"skipped"`
}

func (x *imageItem) packages() []InstalledPackage {
	out := make([]InstalledPackage, 0, len(x.Packages))
	for _, row := range x.Packages {
		var v [5]string
		copy(v[:], row)
		if v[0] != "" {
			out = append(out, InstalledPackage{Manager: x.Manager, Name: v[0], Version: v[1], Source: v[2], SourceVersion: v[3], Module: v[4]})
		}
	}
	return out
}

// images reads the images in the latest inventory of every host.
func (m *Matcher) images(ctx context.Context) ([]Image, error) {
	rows, err := m.conn.Query(ctx, fmt.Sprintf(`SELECT i.tenant_id, i.host_id, i.item_key, any(i.data)
		FROM %[1]s.inventory_items i
		GLOBAL INNER JOIN (
			SELECT tenant_id, host_id, argMax(snapshot_id, snapshot_time) AS snapshot_id FROM %[1]s.inventory_snapshots GROUP BY tenant_id, host_id
		) s ON s.tenant_id = i.tenant_id AND s.host_id = i.host_id AND s.snapshot_id = i.snapshot_id
		WHERE i.category = 'container_image'
		GROUP BY i.tenant_id, i.host_id, i.item_key ORDER BY i.tenant_id, i.item_key, i.host_id LIMIT %[2]d`, m.o.Database, 20*maxImages))
	if err != nil {
		return nil, fmt.Errorf("read the images: %w", err)
	}
	defer rows.Close()
	names, err := m.hostNames(ctx)
	if err != nil {
		names = map[string]string{}
	}
	var out []Image
	for rows.Next() {
		var (
			tenant, host, key, data string
			x                       imageItem
		)
		if err := rows.Scan(&tenant, &host, &key, &data); err != nil {
			return nil, err
		}
		if json.Unmarshal([]byte(data), &x) != nil || key == "" || len(key) > 200 {
			continue
		}
		h := ImageHost{HostID: host, HostName: names[tenant+"\x00"+host], Containers: x.Containers}
		if n := len(out); n > 0 && out[n-1].TenantID == tenant && out[n-1].ID == key {
			img := &out[n-1]
			img.Hosts = append(img.Hosts, h)
			for _, r := range x.References {
				if !slices.Contains(img.References, r) {
					img.References = append(img.References, r)
				}
			}
			if img.Packages > 0 || x.Skipped != "" {
				continue
			}
			// Another host could read what the first could not.
			hosts, refs := img.Hosts, img.References
			*img = newImage(tenant, key, &x)
			img.Hosts, img.References = hosts, refs
			continue
		}
		if len(out) == maxImages {
			break
		}
		img := newImage(tenant, key, &x)
		img.Hosts = []ImageHost{h}
		out = append(out, img)
	}
	return out, rows.Err()
}

func newImage(tenant, id string, x *imageItem) Image {
	img := Image{TenantID: tenant, ID: id, References: slices.Clone(x.References), OSID: x.OSID, OSVersion: x.OSVersion, OSName: x.OSName, Versions: x.Versions, Go: x.Go}
	img.host = Host{TenantID: tenant, HostID: id, OSID: x.OSID, OSVersion: x.OSVersion, OSName: x.OSName, Packages: x.packages()}
	img.Packages = len(img.host.Packages)
	img.host.Release, img.host.Reason = ReleaseFor(x.OSID, x.OSVersion)
	if x.Skipped != "" {
		img.host.Release, img.host.Reason = "", x.Skipped
	}
	return img
}

// matchImages compares the packages of the images with the advisories and stores the result.
func (m *Matcher) matchImages(ctx context.Context, images []Image, stored map[string]bool, index *loadedIndex, now time.Time) error {
	for i := range images {
		img := &images[i]
		c := img.host.Coverage(stored[img.host.Release])
		img.Coverage, img.Reason = c.Status, c.Reason
		if c.Status == NotCovered {
			continue
		}
		if err := index.load(ctx, m.catalog, []Host{img.host}); err != nil {
			return err
		}
		matches := slices.DeleteFunc(index.Match(img.host, now), func(x Match) bool { return isKernelSource(x.Package) }) // a container runs the host's kernel
		var ids []string
		for _, x := range matches {
			ids = append(ids, x.VulnID)
		}
		var known map[string]Exploitation
		if m.o.Exploits != nil && len(ids) > 0 {
			var err error
			if known, err = m.o.Exploits.Exploitation(ctx, ids); err != nil {
				return fmt.Errorf("read the exploited vulnerabilities: %w", err)
			}
		}
		img.Vulnerable = vulnerablePackages(matches, known)
		img.host.Packages = nil
	}
	return m.o.Images.SaveImages(ctx, images, now)
}

// vulnerablePackages puts the vulnerabilities of each package together. Those that will not be fixed, or not without a subscription, are left out, as nobody
// can do anything about them, except when attackers use them.
func vulnerablePackages(matches []Match, known map[string]Exploitation) []VulnerablePackage {
	at := map[string]int{}
	var out []VulnerablePackage
	open := map[int]bool{} // packages with a flaw that has no fix
	for _, x := range matches {
		exploited := known[x.VulnID].Exploited == Yes
		if x.FixState != FixAvailable && !exploited {
			continue
		}
		i, ok := at[x.Package]
		if !ok {
			i = len(out)
			at[x.Package] = i
			out = append(out, VulnerablePackage{Package: x.Package, Version: x.Version, Severity: x.Severity, CVEs: []string{}})
		}
		p, id := &out[i], cmp.Or(x.CVE, x.VulnID)
		if SeverityRank(x.Severity) < SeverityRank(p.Severity) {
			p.Severity = x.Severity
		}
		if !slices.Contains(p.CVEs, id) {
			p.CVEs = append(p.CVEs, id)
		}
		if exploited && !slices.Contains(p.Exploited, id) {
			p.Exploited = append(p.Exploited, id)
		}
		switch {
		case x.FixState != FixAvailable:
			open[i] = true
		case p.FixedIn == "" || Compare(SchemeForEcosystem(x.Ecosystem), x.FixedIn, p.FixedIn) > 0:
			p.FixedIn = x.FixedIn
		}
	}
	for i := range out {
		if open[i] {
			out[i].FixedIn = ""
		}
	}
	slices.SortStableFunc(out, func(a, b VulnerablePackage) int {
		return cmp.Or(cmp.Compare(min(len(b.Exploited), 1), min(len(a.Exploited), 1)), cmp.Compare(SeverityRank(a.Severity), SeverityRank(b.Severity)), strings.Compare(a.Package, b.Package))
	})
	return out[:min(len(out), maxVulnerable)]
}

// SaveImages implements ImageStore.
func (s *PGStore) SaveImages(ctx context.Context, list []Image, at time.Time) error {
	return pgx.BeginFunc(ctx, s.pool, func(tx pgx.Tx) error {
		b := &pgx.Batch{}
		for i := range list {
			x := &list[i]
			b.Queue(`INSERT INTO container_images (tenant_id, image_id, refs, hosts, os_id, os_version, os_name, versions, go_version, packages, coverage, reason, vulnerable, matched_at)
				VALUES ($1, $2, $3, $4, $5, $6, $7, $8, $9, $10, $11, $12, $13, $14)
				ON CONFLICT (tenant_id, image_id) DO UPDATE SET refs = EXCLUDED.refs, hosts = EXCLUDED.hosts, os_id = EXCLUDED.os_id, os_version = EXCLUDED.os_version, os_name = EXCLUDED.os_name,
					versions = EXCLUDED.versions, go_version = EXCLUDED.go_version, packages = EXCLUDED.packages, coverage = EXCLUDED.coverage, reason = EXCLUDED.reason,
					vulnerable = CASE WHEN EXCLUDED.coverage = 'not_covered' AND EXCLUDED.reason IN ('no_advisories', 'not_read') THEN container_images.vulnerable ELSE EXCLUDED.vulnerable END,
					matched_at = EXCLUDED.matched_at`,
				x.TenantID, x.ID, some(x.References), some(x.Hosts), x.OSID, x.OSVersion, x.OSName, nonNilMap(x.Versions), x.Go, x.Packages, x.Coverage, x.Reason, some(x.Vulnerable), at)
		}
		b.Queue(`DELETE FROM container_images WHERE matched_at < $1`, at)
		// Of no organization: it says when the images were looked at last, also when there are none.
		b.Queue(`INSERT INTO container_images (tenant_id, image_id, matched_at) VALUES ('', $2, $1) ON CONFLICT (tenant_id, image_id) DO UPDATE SET matched_at = EXCLUDED.matched_at`, at, ImagesMatched)
		return tx.SendBatch(ctx, b).Close()
	})
}

// some is an empty list for the database instead of NULL.
func some[T any](in []T) []T {
	if in == nil {
		return []T{}
	}
	return in
}
