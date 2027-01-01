package security

import (
	"context"
	"errors"
	"fmt"
	"slices"
	"strings"
	"time"
)

// Taking over what another tool knew (docs/contracts/security-operations.md §14, D-185): accepted risks, what is expected, and notes. Open findings are not in it: openlog finds them
// again by itself. The file is plain JSON that a few lines of script make out of whatever the other tool had.

// ImportFormat and ImportVersion are in the file.
const (
	ImportFormat  = "openlog-security-import"
	ImportVersion = 1
	maxImport     = 2000 // entries of one file
)

// ImportFile is the file.
type ImportFile struct {
	Format  string `json:"format"`
	Version int    `json:"version"`
	// Exceptions become exceptions by pattern (§6). The person who imports owns them.
	Exceptions []ImportException `json:"exceptions"`
	// Expected are SSH logins and uses of sudo (security.md §4.1).
	Expected []ImportExpected `json:"expected"`
	// Outbound are allowed connections (§8), and Ports expected listening ports (§7).
	Outbound []ImportOutbound `json:"outbound"`
	Ports    []ImportPort     `json:"ports"`
	// DecoyUsers are added to those there are (§1).
	DecoyUsers []string `json:"decoy_users"`
	// Notes are for reviews with AI (security-review.md).
	Notes []ImportNote `json:"notes"`
}

// ImportException accepts findings. Host is the name or the id of a host, "" = all.
type ImportException struct {
	RuleID    string `json:"rule_id"`
	Host      string `json:"host"`
	Item      string `json:"item"`
	Reason    string `json:"reason"`
	ExpiresAt string `json:"expires_at"` // "" = in 90 days, which is also the latest
}

// ImportExpected is what an administrator expects.
type ImportExpected struct {
	Kind       string `json:"kind"`
	Host       string `json:"host"`
	User       string `json:"user"`
	Network    string `json:"network"`
	TargetUser string `json:"target_user"`
	Command    string `json:"command"`
	Reason     string `json:"reason"`
	ExpiresAt  string `json:"expires_at"`
}

// ImportOutbound is an allowed connection.
type ImportOutbound struct {
	Host        string `json:"host"`
	Program     string `json:"program"`
	Destination string `json:"destination"`
	Port        int    `json:"port"`
	Note        string `json:"note"`
}

// ImportPort is an expected listening port.
type ImportPort struct {
	Host     string `json:"host"`
	Protocol string `json:"protocol"`
	Port     int    `json:"port"`
	// Program is the executable, or "image:<repository>" for a container.
	Program string `json:"program"`
	Note    string `json:"note"`
}

// ImportNote is something a reviewer should know.
type ImportNote struct {
	Scope string `json:"scope"`
	Value string `json:"value"`
	Text  string `json:"text"`
}

// ImportProblem is an entry that was not taken. Index counts from 0 in its list.
type ImportProblem struct {
	List    string `json:"list"`
	Index   int    `json:"index"`
	Problem string `json:"problem"`
}

// ImportReport says what became of a file.
type ImportReport struct {
	// Added counts the entries that were taken, or would be, by list.
	Added    map[string]int  `json:"added"`
	Problems []ImportProblem `json:"problems"`
	// Accepted is how many open findings the exceptions accepted, or would.
	Accepted int `json:"accepted_findings"`
}

func importTime(s string, now time.Time, or *time.Time) (*time.Time, error) {
	if s = strings.TrimSpace(s); s == "" {
		return or, nil
	}
	at, err := time.Parse(time.RFC3339, s)
	if err != nil {
		if at, err = time.Parse(time.DateOnly, s); err != nil {
			return nil, invalid("expires_at", "must be a day such as 2027-03-01, or a time as in RFC 3339")
		}
	}
	return &at, nil
}

// Import takes a file, entry by entry: one that is wrong is named in the report and the others are taken. Importing it again replaces what it made and adds nothing. With dry
// nothing is written. notes says whether the person may write notes for reviews.
func (s *Store) Import(ctx context.Context, orgID string, f *ImportFile, dry, notes bool, a Actor) (*ImportReport, error) {
	if f.Format != ImportFormat || f.Version != ImportVersion {
		return nil, invalid("format", "must be %q with version %d", ImportFormat, ImportVersion)
	}
	if n := len(f.Exceptions) + len(f.Expected) + len(f.Outbound) + len(f.Ports) + len(f.Notes) + len(f.DecoyUsers); n == 0 || n > maxImport {
		return nil, invalid("file", "must have between 1 and %d entries", maxImport)
	}
	now := s.clock()
	rep := &ImportReport{Added: map[string]int{}, Problems: []ImportProblem{}}
	hosts := map[string]string{}
	host := func(name string) (string, error) {
		if name = strings.TrimSpace(name); name == "" || name == "*" {
			return "", nil
		}
		if id, ok := hosts[name]; ok {
			return id, nil
		}
		list, err := s.FindHosts(ctx, orgID, name, 2)
		if err != nil {
			return "", err
		}
		same := func(h HostRef) bool { return strings.EqualFold(h.ID, name) || strings.EqualFold(h.Name, name) }
		if len(list) == 2 && same(list[0]) && same(list[1]) && list[0].ID != name && list[1].ID != name {
			return "", invalid("host", "more than one host is called %s; use its id", oneLine(name, 100))
		}
		slices.SortStableFunc(list, func(a, b HostRef) int { // an id before a name
			if a.ID != name && b.ID == name {
				return 1
			}
			return 0
		})
		if len(list) > 0 && same(list[0]) {
			hosts[name] = list[0].ID
			return list[0].ID, nil
		}
		return "", invalid("host", "there is no host with the name or id %s", oneLine(name, 100))
	}
	// each judges one entry. What is wrong with it is for the report; any other error ends the import.
	each := func(list string, i int, err error) error {
		var ve *ValidationError
		switch {
		case err == nil:
			rep.Added[list]++
		case errors.As(err, &ve), errors.Is(err, ErrConflict), errors.Is(err, ErrNotFound), errors.Is(err, ErrUnknownOwner):
			rep.Problems = append(rep.Problems, ImportProblem{list, i, err.Error()})
		default:
			return fmt.Errorf("%s %d: %w", list, i, err)
		}
		return nil
	}
	latest := now.Add(MaxExceptionDuration)
	for i, x := range f.Exceptions {
		err := func() error {
			id, err := host(x.Host)
			if err != nil {
				return err
			}
			at, err := importTime(x.ExpiresAt, now, &latest)
			if err != nil {
				return err
			}
			if at.After(latest) {
				at = &latest // openlog has no longer ones; renewing it is a decision of then
			}
			p := ExceptionPattern{RuleID: x.RuleID, HostID: id, Item: x.Item, Reason: x.Reason, OwnerID: a.UserID, ExpiresAt: *at, Origin: OriginByImport}
			if err := p.normalize(now); err != nil {
				return err
			}
			if a.UserID == "" {
				return invalid("owner", "a person has to import exceptions: they answer for them")
			}
			var n int
			if dry {
				n, _, err = s.PreviewPattern(ctx, orgID, p)
			} else {
				_, n, err = s.CreatePattern(ctx, orgID, p, a)
			}
			rep.Accepted += n
			return err
		}()
		if err := each("exceptions", i, err); err != nil {
			return rep, err
		}
	}
	for i, x := range f.Expected {
		err := func() error {
			id, err := host(x.Host)
			if err != nil {
				return err
			}
			at, err := importTime(x.ExpiresAt, now, nil)
			if err != nil {
				return err
			}
			e := Expected{Kind: x.Kind, HostID: id, User: x.User, Network: x.Network, Target: x.TargetUser, Command: x.Command, Reason: x.Reason, Origin: OriginImport, ExpiresAt: at}
			if err := e.normalize(now); err != nil || dry {
				return err
			}
			_, err = s.AddExpected(ctx, orgID, []Expected{e}, "", a)
			return err
		}()
		if err := each("expected", i, err); err != nil {
			return rep, err
		}
	}
	for i, x := range f.Outbound {
		err := func() error {
			id, err := host(x.Host)
			if err != nil {
				return err
			}
			r := OutboundRule{HostID: id, Program: x.Program, Destination: x.Destination, Port: x.Port, Decision: OutboundAllow, Note: x.Note}
			if err := r.normalize(); err != nil || dry {
				return err
			}
			return s.DecideOutbound(ctx, orgID, []OutboundRule{r}, a)
		}()
		if err := each("outbound", i, err); err != nil {
			return rep, err
		}
	}
	for i, x := range f.Ports {
		err := func() error {
			id, err := host(x.Host)
			if err != nil {
				return err
			}
			if x.Protocol == "" {
				x.Protocol = "tcp"
			}
			if x.Protocol != "tcp" && x.Protocol != "udp" || x.Port < 1 || x.Port > 65535 || strings.TrimSpace(x.Program) == "" {
				return invalid("port", "needs protocol tcp or udp, a port between 1 and 65535 and a program")
			}
			if dry {
				return nil
			}
			p := OpenPort{Protocol: x.Protocol, Port: x.Port, Program: strings.TrimSpace(x.Program)}
			return s.expectPort(ctx, orgID, id, p.known(""), x.Note, a)
		}()
		if err := each("ports", i, err); err != nil {
			return rep, err
		}
	}
	if len(f.DecoyUsers) > 0 {
		set, err := s.Settings(ctx, orgID)
		if err != nil {
			return rep, err
		}
		for i, u := range f.DecoyUsers {
			try := *set
			try.DecoyUsers = append(append([]string{}, set.DecoyUsers...), u)
			err := try.normalizeOptions()
			if err == nil {
				set.DecoyUsers = try.DecoyUsers
			}
			if err := each("decoy_users", i, err); err != nil {
				return rep, err
			}
		}
		if !dry && rep.Added["decoy_users"] > 0 {
			if _, err := s.UpdateSettings(ctx, orgID, *set, a); err != nil {
				return rep, err
			}
		}
	}
	var have []ReviewNote
	if len(f.Notes) > 0 {
		var err error
		if have, err = s.ReviewNotes(ctx, orgID); err != nil {
			return rep, err
		}
	}
	for i, x := range f.Notes {
		err := func() error {
			if !notes {
				return invalid("notes", "notes for reviews need a person who may manage reviews")
			}
			n := ReviewNote{Scope: orDefault(x.Scope, NoteOrganization), ScopeValue: x.Value, Text: x.Text}
			if n.Scope == NoteHost {
				id, err := host(x.Value)
				if err != nil {
					return err
				}
				n.ScopeValue = id
			}
			// What is stored is the normalized text, so that is what has to be compared.
			if err := n.normalize(); err != nil {
				return err
			}
			for _, h := range have {
				if h.Scope == n.Scope && h.ScopeValue == n.ScopeValue && h.Text == n.Text {
					return nil // imported before
				}
			}
			have = append(have, n)
			if dry {
				return nil
			}
			_, err := s.SaveReviewNote(ctx, orgID, n, a)
			return err
		}()
		if err := each("notes", i, err); err != nil {
			return rep, err
		}
	}
	return rep, nil
}
