package security

import (
	"context"
	"encoding/json"
	"fmt"
	"strings"
	"time"

	"github.com/onuragtas/openlog/internal/api/query"
)

// Operating systems that get no security updates any more (docs/contracts/security-sensor.md §10, D-172). The inventory says what a host runs, so a host needs no sensor for
// this. The matcher of vulnerabilities (internal/vuln) cannot say it: nobody writes advisories for a release nobody maintains, and its list of them looks empty.

const (
	osEvery = time.Hour
	// osRecent: an inventory is complete every hour. A host that sent none for longer is not judged, and its finding stays.
	osRecent = 26 * time.Hour
	// osNotice is how long before the end of the free updates a host is named: a move to another release takes time.
	osNotice = 90
)

// osSupport is when the free security updates of a release end, and when those that are paid for do ("" = there are none).
type osSupport struct{ free, paid string }

// osReleases are keyed by ID and VERSION_ID of /etc/os-release. The dates are those of https://endoflife.date, read on 2027-01-01: its "eol", which for Debian is the end
// of LTS, and its "extendedSupport" (Ubuntu Pro, Debian ELTS, RHEL ELS, Oracle Extended, SUSE LTSS). Releases that are not listed are not judged.
var osReleases = map[string]osSupport{
	"ubuntu 14.04": {"2019-04-02", "2024-04-02"}, "ubuntu 16.04": {"2021-04-02", "2026-04-02"}, "ubuntu 18.04": {"2023-05-31", "2028-04-26"},
	"ubuntu 20.04": {"2025-05-31", "2030-04-23"}, "ubuntu 22.04": {"2027-06-01", "2032-04-21"}, "ubuntu 24.04": {"2029-05-31", "2034-04-25"},
	"ubuntu 26.04": {"2031-05-29", "2036-04-23"}, "ubuntu 22.10": {"2023-07-20", ""}, "ubuntu 23.04": {"2024-01-20", ""}, "ubuntu 23.10": {"2024-07-12", ""},
	"ubuntu 24.10": {"2025-07-10", ""}, "ubuntu 25.04": {"2026-01-15", ""}, "ubuntu 25.10": {"2026-07-09", ""}, "ubuntu 26.10": {"2027-07-15", ""},

	"debian 8": {"2020-06-30", "2025-06-30"}, "debian 9": {"2022-07-01", "2027-06-30"}, "debian 10": {"2024-06-30", "2029-06-30"},
	"debian 11": {"2026-08-31", "2031-06-30"}, "debian 12": {"2028-06-30", "2033-06-30"}, "debian 13": {"2030-06-30", "2035-06-30"},

	"rhel 6": {"2020-11-30", "2024-06-30"}, "rhel 7": {"2024-06-30", "2029-05-31"}, "rhel 8": {"2029-05-31", "2033-05-31"}, "rhel 9": {"2032-05-31", "2036-05-31"},
	"rhel 10": {"2035-05-31", "2039-05-31"}, "centos 6": {"2020-11-30", ""}, "centos 7": {"2024-06-30", ""},
	// CentOS Linux 8 ended in 2021; CentOS Stream has the same id and version and ended later.
	"centos 8": {"2024-05-31", ""}, "centos 9": {"2027-05-31", ""}, "centos 10": {"2030-05-31", ""},
	"rocky 8": {"2029-05-31", ""}, "rocky 9": {"2032-05-31", ""}, "rocky 10": {"2035-05-31", ""},
	"almalinux 8": {"2029-05-31", ""}, "almalinux 9": {"2032-05-31", ""}, "almalinux 10": {"2035-05-31", ""},
	"ol 6": {"2021-03-31", "2024-12-31"}, "ol 7": {"2024-12-31", "2029-07-31"}, "ol 8": {"2029-07-31", "2032-07-31"}, "ol 9": {"2032-06-30", "2035-06-30"},
	"ol 10": {"2035-06-30", "2038-06-30"},

	"amzn 2018.03": {"2023-12-31", ""}, "amzn 2": {"2026-06-30", ""}, "amzn 2023": {"2029-06-30", ""},

	"alpine 3.14": {"2023-05-01", ""}, "alpine 3.15": {"2023-11-01", ""}, "alpine 3.16": {"2024-05-23", ""}, "alpine 3.17": {"2024-11-22", ""},
	"alpine 3.18": {"2025-05-09", ""}, "alpine 3.19": {"2025-11-01", ""}, "alpine 3.20": {"2026-04-01", ""}, "alpine 3.21": {"2026-11-01", ""},
	"alpine 3.22": {"2027-05-01", ""}, "alpine 3.23": {"2027-11-01", ""}, "alpine 3.24": {"2028-06-01", ""}, "alpine 3.25": {"2028-11-01", ""},

	"fedora 38": {"2024-05-21", ""}, "fedora 39": {"2024-11-26", ""}, "fedora 40": {"2025-05-13", ""}, "fedora 41": {"2025-12-15", ""}, "fedora 42": {"2026-05-27", ""},
	"fedora 43": {"2026-12-02", ""}, "fedora 44": {"2027-06-02", ""}, "fedora 45": {"2027-12-08", ""},

	"sles 12.5": {"2024-10-31", "2027-10-31"}, "sles 15.3": {"2022-12-31", "2025-12-31"}, "sles 15.4": {"2023-12-31", "2026-12-31"},
	"sles 15.5": {"2024-12-31", "2027-12-31"}, "sles 15.6": {"2025-12-31", "2028-12-31"}, "sles 15.7": {"2031-07-31", "2034-07-31"}, "sles 16.0": {"2027-11-30", "2030-11-30"},
	"opensuse-leap 15.4": {"2023-12-07", ""}, "opensuse-leap 15.5": {"2024-12-31", ""}, "opensuse-leap 15.6": {"2026-04-30", ""}, "opensuse-leap 16.0": {"2027-10-31", ""},
}

// supportOf finds a release. The version is tried as it is, then without what the distribution counts within one: 3.20.3 of Alpine, 9.4 of Red Hat.
func supportOf(id, version string) (osSupport, string, bool) {
	id = strings.ToLower(id)
	for v := version; v != ""; {
		if s, ok := osReleases[id+" "+v]; ok {
			return s, v, true
		}
		i := strings.LastIndexByte(v, '.')
		if i < 0 {
			break
		}
		v = v[:i]
	}
	return osSupport{}, "", false
}

// osState judges a release on a day: "" while it gets free updates for longer than osNotice days.
func osState(id, version, name string, now time.Time) (state, release, text string) {
	s, v, ok := supportOf(id, version)
	today := now.UTC().Format(time.DateOnly)
	if !ok || now.UTC().AddDate(0, 0, osNotice).Format(time.DateOnly) < s.free {
		return "", "", ""
	}
	release = strings.ToLower(id) + " " + v
	name = orDefault(name, release)
	switch {
	case today <= s.free:
		text = fmt.Sprintf("the free security updates of %s end on %s", name, s.free)
		if s.paid != "" {
			text += fmt.Sprintf("; until %s there are some for a subscription", s.paid)
		}
		return StateOSEnding, release, text
	case s.paid == "":
		return StateOSUnsupported, release, fmt.Sprintf("%s gets no security updates since %s", name, s.free)
	case today > s.paid:
		return StateOSUnsupported, release, fmt.Sprintf("%s gets no security updates since %s, and those that are paid for ended on %s", name, s.free, s.paid)
	}
	return StateOSExtended, release, fmt.Sprintf("the free security updates of %s ended on %s; until %s there are some for a subscription", name, s.free, s.paid)
}

// HostOS is the operating system a host reported.
type HostOS struct{ HostID, ID, Version, Name string }

// OSReader reads the operating systems of the hosts that sent an inventory since the given time.
type OSReader interface {
	OperatingSystems(ctx context.Context, tenantID string, since time.Time, limit int) ([]HostOS, error)
}

// ClickHouseOS reads the inventory through the tenant-scoped query layer.
type ClickHouseOS struct{ DB *query.DB }

// OperatingSystems implements OSReader.
func (c ClickHouseOS) OperatingSystems(ctx context.Context, tenantID string, since time.Time, limit int) ([]HostOS, error) {
	sc, err := c.DB.Scope(tenantID)
	if err != nil {
		return nil, err
	}
	rows, err := sc.Query(ctx, sc.From(query.InventoryItems).Columns("host_id AS hid", "argMax(data, snapshot_time) AS d").
		Where("category = 'os' AND snapshot_time >= fromUnixTimestamp64Milli({since:Int64})").Param("since", since.UnixMilli()).
		GroupBy("hid").OrderBy("hid").Limit(limit))
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	var out []HostOS
	for rows.Next() {
		var (
			h    HostOS
			data string
			os   struct {
				ID         string `json:"id"`
				VersionID  string `json:"version_id"`
				PrettyName string `json:"pretty_name"`
			}
		)
		if err := rows.Scan(&h.HostID, &data); err != nil {
			return nil, err
		}
		if json.Unmarshal([]byte(data), &os) != nil {
			continue
		}
		h.ID, h.Version, h.Name = os.ID, os.VersionID, os.PrettyName
		out = append(out, h)
	}
	return out, rows.Err()
}

// maxOSHosts bounds the hosts of one organization that are looked at.
const maxOSHosts = 20_000

// operatingSystems keeps one finding per host whose release has ended. Only hosts that were heard of are judged.
func (s *sensorRun) operatingSystems(ctx context.Context) error {
	e := s.e
	if e.o.OS == nil {
		return nil
	}
	e.mu.Lock()
	due := s.now.Sub(e.osAt[s.st.OrgID]) >= osEvery
	e.mu.Unlock()
	if !due {
		return nil
	}
	list, err := e.o.OS.OperatingSystems(ctx, s.st.TenantID, s.now.Add(-osRecent), maxOSHosts)
	if err != nil {
		return err
	}
	names, err := e.store.hostNames(ctx, s.st.OrgID)
	if err != nil {
		return err
	}
	hosts := make([]string, 0, len(list))
	var obs []Observation
	for _, h := range list {
		hosts = append(hosts, h.HostID)
		state, release, text := osState(h.ID, h.Version, h.Name, s.now)
		if state == "" {
			continue
		}
		x := hostState{host: h.HostID, name: names[h.HostID], detail: release, text: text, at: s.now}
		ev := x.event(state)
		for _, o := range s.match(&ev, text) {
			o.Kind, o.Scope, o.HostVerified = KindState, "host-state:os", nil
			obs = append(obs, o)
		}
	}
	if len(hosts) > 0 {
		res, err := e.store.syncHostStates(ctx, s.st.OrgID, "host-state:os", hosts, false, obs)
		if err != nil {
			return err
		}
		e.cFindings.WithLabelValues("opened").Add(float64(res.Opened))
		e.cFindings.WithLabelValues("reopened").Add(float64(res.Reopened))
	}
	e.mu.Lock()
	e.osAt[s.st.OrgID] = s.now
	e.mu.Unlock()
	return nil
}

func (s *Store) hostNames(ctx context.Context, orgID string) (map[string]string, error) {
	rows, err := s.pool.Query(ctx, `SELECT host_id, host_name FROM agent_hosts WHERE org_id = $1`, orgID)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	out := map[string]string{}
	for rows.Next() {
		var id, name string
		if err := rows.Scan(&id, &name); err != nil {
			return nil, err
		}
		out[id] = name
	}
	return out, rows.Err()
}
