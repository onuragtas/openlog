package processor

import (
	"encoding/json"
	"strings"
	"time"

	commonpb "go.opentelemetry.io/proto/otlp/common/v1"

	"github.com/onuragtas/openlog/internal/otlputil"
	"github.com/onuragtas/openlog/libs/release/sensorevent"
)

// SecurityEventPrefix starts the event names of openlog-security-agent (docs/contracts/security-sensor.md).
const SecurityEventPrefix = sensorevent.Prefix

// Values of logs.host_verified. 0 is what rows of older versions have: not recorded.
const (
	HostProven    = 1
	HostNotProven = 2
)

// proof says whether the current Kafka record proved to come from hostID. Ingest compared every host id of the request with the
// signed one; it is compared once more here, so that the answer belongs to this row and not to the request.
func (r *Rows) proof(hostID string) uint8 {
	if hostID != "" && hostID == r.verifiedHost {
		return HostProven
	}
	return HostNotProven
}

// SecurityEventRow is one event of the security sensor.
type SecurityEventRow struct {
	TenantID    string
	HostID      string
	HostName    string
	Timestamp   time.Time
	EventID     string
	Kind        string
	Program     string
	CommandLine string
	UserName    string
	RemoteIP    string
	RemotePort  uint16
	Count       uint32
	Detail      string
}

// Values implements row.
func (r *SecurityEventRow) Values() []any {
	return []any{r.TenantID, r.HostID, r.HostName, r.Timestamp, r.EventID, r.Kind, r.Program, r.CommandLine, r.UserName,
		r.RemoteIP, r.RemotePort, r.Count, r.Detail}
}

// addSecurityEvent stores an event of the security sensor. It never becomes a log line: without a proven host it is dropped, whatever
// the organization's identity mode is, because everything built on it treats it as evidence about that machine.
func (r *Rows) addSecurityEvent(tenant string, ri resourceInfo, ts time.Time, event string, attrs []*commonpb.KeyValue, body string) {
	id := otlputil.AttrString(attrs, sensorevent.AttrEventID)
	if r.proof(ri.hostID) != HostProven {
		r.Dropped["unproven_security_event"]++
		return
	}
	row := SecurityEventRow{TenantID: tenant, HostID: ri.hostID, HostName: ri.hostName, Timestamp: ts, EventID: id,
		Kind: strings.TrimPrefix(event, SecurityEventPrefix), Count: 1, Detail: body}
	var err error
	switch row.Kind {
	case sensorevent.KindProcess:
		var p sensorevent.Process
		err = json.Unmarshal([]byte(body), &p)
		row.Program, row.CommandLine, row.UserName, row.Count = p.Program, p.CommandLine, p.User, max(1, p.Count)
	case sensorevent.KindAttach:
		var a sensorevent.Attach
		err = json.Unmarshal([]byte(body), &a)
		row.Program, row.CommandLine, row.UserName, row.Count = a.Program, a.CommandLine, a.User, max(1, a.Count)
	case sensorevent.KindConnection, sensorevent.KindDatagram:
		var c sensorevent.Connection
		err = json.Unmarshal([]byte(body), &c)
		row.Program, row.UserName, row.RemoteIP, row.RemotePort, row.Count = c.Program, c.User, c.RemoteIP, c.RemotePort, max(1, c.Count)
	default: // a kind this version does not know is kept: a newer reader may
		if !json.Valid([]byte(body)) {
			r.Dropped["invalid_security_event"]++
			return
		}
	}
	if err != nil || id == "" || len(id) > 64 {
		r.Dropped["invalid_security_event"]++
		return
	}
	r.SecurityEvents = append(r.SecurityEvents, row)
}
