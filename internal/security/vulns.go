package security

import (
	"context"
	"fmt"
	"strings"
	"time"

	"github.com/onuragtas/openlog/internal/api/query"
	"github.com/onuragtas/openlog/internal/vuln"
)

// vulnEvery is how often the exploited packages are read: the matcher concludes something new about once an hour.
const vulnEvery = 5 * time.Minute

// maxNamedCVEs is how many a finding names; the vulnerabilities of the host list all.
const maxNamedCVEs = 5

// ExploitedPackage is a source package of a host with vulnerabilities that are known to be used in attacks.
type ExploitedPackage struct {
	HostID, HostName string
	Package, Version string
	CVEs             []string
	// FixedIn is a version this host can install that fixes at least one of them, "" without one.
	FixedIn string
	// Dropped are the installed packages when the distribution builds none of them any more, and so no update will come.
	Dropped []string
	// Kernel: the running kernel, which an update alone does not replace.
	Kernel bool
}

// VulnReader reads what the vulnerability matcher concluded.
type VulnReader interface {
	// ExploitedPackages returns all of them, by host and package. Packages that are known not to run are left out.
	ExploitedPackages(ctx context.Context, tenantID string, limit int) ([]ExploitedPackage, error)
}

// ClickHouseVulns reads host_vulnerabilities through the tenant-scoped query layer.
type ClickHouseVulns struct{ DB *query.DB }

// ExploitedPackages implements VulnReader.
func (c ClickHouseVulns) ExploitedPackages(ctx context.Context, tenantID string, limit int) ([]ExploitedPackage, error) {
	sc, err := c.DB.Scope(tenantID)
	if err != nil {
		return nil, err
	}
	rows, err := sc.Query(ctx, sc.From(query.HostVulnerabilities).Final().Columns("host_id AS hid", "max(host_name) AS hname", "package AS pkg", "max(version) AS ver",
		"arraySort(groupUniqArray(if(cve != '', cve, vuln_id))) AS ids", "maxIf(fixed_in, fix_state IN ('available', '')) AS fix",
		"arraySort(groupUniqArrayArrayIf(packages, fix_state = 'available')) AS pkgs",
		"toUInt8(minIf(arrayAll(p -> fix_blocked[p] = '"+vuln.BlockedDropped+"', packages), fix_state = 'available')) AS gone").
		Where("resolved_at = toDateTime(0) AND exploited = 'yes' AND running != 'no'").GroupBy("hid", "pkg").OrderBy("hid", "pkg").Limit(limit))
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	var out []ExploitedPackage
	for rows.Next() {
		var p ExploitedPackage
		var packages []string
		var gone uint8
		if err := rows.Scan(&p.HostID, &p.HostName, &p.Package, &p.Version, &p.CVEs, &p.FixedIn, &packages, &gone); err != nil {
			return nil, err
		}
		if gone == 1 && len(packages) > 0 {
			p.Dropped = packages
		}
		p.Kernel = p.Package == "linux" || strings.HasPrefix(p.Package, "linux-") || p.Package == "kernel"
		out = append(out, p)
	}
	return out, rows.Err()
}

func (p *ExploitedPackage) text() string {
	ids := p.CVEs
	more := ""
	if len(ids) > maxNamedCVEs {
		more = fmt.Sprintf(" and %d more", len(ids)-maxNamedCVEs)
		ids = ids[:maxNamedCVEs]
	}
	text := fmt.Sprintf("%s %s is affected by %s%s. ", p.Package, p.Version, strings.Join(ids, ", "), more)
	switch {
	case p.FixedIn == "":
		return text + "The host's repositories have no update for it."
	case len(p.Dropped) > 0:
		return text + "No update will come: the distribution builds " + p.Package + " without " + strings.Join(p.Dropped, ", ") + " now. Remove it if nothing needs it."
	case p.Kernel:
		return text + "Update to " + p.FixedIn + " and reboot: the old kernel runs until then."
	}
	return text + "Update to " + p.FixedIn + "."
}

// exploitedPackages keeps one finding per host and package. A failed read changes nothing: it does not show that anything was fixed.
func (s *sensorRun) exploitedPackages(ctx context.Context) error {
	e := s.e
	if e.o.Vulns == nil {
		return nil
	}
	e.mu.Lock()
	due := s.now.Sub(e.vulnsAt[s.st.OrgID]) >= vulnEvery
	e.mu.Unlock()
	if !due {
		return nil
	}
	found, err := e.o.Vulns.ExploitedPackages(ctx, s.st.TenantID, maxHostStates)
	if err != nil {
		return err
	}
	states := make([]hostState, len(found))
	for i := range found {
		p := &found[i]
		states[i] = hostState{host: p.HostID, name: p.HostName, detail: p.Package, text: p.text(), at: s.now}
	}
	if err := s.syncState(ctx, StatePackageExploited, states); err != nil {
		return err
	}
	e.mu.Lock()
	e.vulnsAt[s.st.OrgID] = s.now
	e.mu.Unlock()
	return nil
}
