package telegrambot

import (
	"cmp"
	"context"
	"errors"
	"fmt"
	"slices"
	"strconv"
	"strings"
	"time"

	"github.com/onuragtas/openlog/internal/alert/notify"
	"github.com/onuragtas/openlog/internal/security"
)

// The commands that only read (docs/contracts/security-operations.md §11, D-185). They answer at once, cost nothing, and change nothing.

// Commands by what people write. Telegram itself offers names of Latin letters only; what is typed may have Turkish ones (plainName).
const (
	cmdStatus   = "status"
	cmdFindings = "findings"
	cmdAttacks  = "attacks"
	cmdAttack   = "attack"
	cmdTimeline = "timeline"
	cmdChanges  = "changes"
	cmdBackups  = "backups"
	cmdHelp     = "help"
	cmdAsk      = "ask"
	cmdLink     = "link"
)

var commandNames = map[string]string{
	"status": cmdStatus, "durum": cmdStatus,
	"findings": cmdFindings, "bulgular": cmdFindings, "bulgu": cmdFindings,
	"attacks": cmdAttacks, "saldirilar": cmdAttacks,
	"attack": cmdAttack, "saldiri": cmdAttack,
	"timeline": cmdTimeline, "zaman": cmdTimeline,
	"changes": cmdChanges, "degisiklikler": cmdChanges, "degisiklik": cmdChanges,
	"backups": cmdBackups, "yedekler": cmdBackups, "yedek": cmdBackups,
	"help": cmdHelp, "yardim": cmdHelp,
	"ask": cmdAsk, "sor": cmdAsk,
	"link": cmdLink, "bagla": cmdLink,
}

var plainLetters = strings.NewReplacer("ı", "i", "İ", "i", "ş", "s", "Ş", "s", "ğ", "g", "Ğ", "g", "ü", "u", "Ü", "u", "ö", "o", "Ö", "o", "ç", "c", "Ç", "c", "I", "i")

// commandOf finds the command of "/name"; "" = none of them.
func commandOf(name string) string {
	return commandNames[strings.ToLower(plainLetters.Replace(strings.TrimPrefix(name, "/")))]
}

const (
	maxLines      = 20
	maxHostsNamed = 8
	timelineHours = 24
	maxTimeline   = 7 * 24
	changesBack   = 7 * 24 * time.Hour
)

// Changes reads what changed on a host.
type Changes interface {
	HostChanges(ctx context.Context, tenantID, hostID string, since time.Time, limit int) ([]security.HostChange, error)
}

// question is a command of a person who may ask it.
type question struct {
	orgID string
	l     notify.Lang
	arg   string
	loc   *time.Location
	now   time.Time
}

func (q *question) at(t time.Time) string { return t.In(q.loc).Format("2006-01-02 15:04") }

// answer is the text for a command that reads.
func (b *Bots) answer(ctx context.Context, cmd, orgID string, l notify.Lang, arg string) (string, error) {
	set, err := b.o.Findings.Settings(ctx, orgID)
	if err != nil {
		return "", err
	}
	q := &question{orgID: orgID, l: l, arg: arg, loc: time.UTC, now: time.Now()}
	if loc, err := time.LoadLocation(set.DigestTimezone); err == nil {
		q.loc = loc
	}
	switch cmd {
	case cmdHelp:
		return b.helpText(ctx, orgID, l)
	case cmdStatus:
		return b.statusText(ctx, orgID, l)
	case cmdFindings:
		return b.findingsText(ctx, q)
	case cmdAttacks:
		return b.attacksText(ctx, q)
	case cmdAttack:
		return b.attackText(ctx, q)
	case cmdTimeline:
		return b.timelineText(ctx, q)
	case cmdChanges:
		return b.changesText(ctx, q)
	}
	return b.backupsText(ctx, q)
}

func (b *Bots) url(path string) string {
	if b.o.PublicURL == "" {
		return ""
	}
	return strings.TrimRight(b.o.PublicURL, "/") + path
}

// host finds the host a command names. Without exactly one, text is the answer.
func (b *Bots) host(ctx context.Context, q *question, name, usage string) (h security.HostRef, text string, err error) {
	if name == "" {
		return h, "[openlog] " + q.l.F("Write the name of a host after the command, for example: %s", usage), nil
	}
	list, err := b.o.Findings.FindHosts(ctx, q.orgID, name, maxHostsNamed+1)
	switch {
	case err != nil:
		return h, "", err
	case len(list) == 0:
		return h, "[openlog] " + q.l.F("There is no host with this name: %s", clip(name, 80)), nil
	case len(list) == 1:
		return list[0], "", nil
	}
	names := make([]string, 0, len(list))
	for _, x := range list[:min(len(list), maxHostsNamed)] {
		names = append(names, clip(x.Name, 80))
	}
	if len(list) > maxHostsNamed {
		names = append(names, "…")
	}
	return h, "[openlog] " + q.l.F("Several hosts have this in their name: %s", strings.Join(names, ", ")), nil
}

func (b *Bots) findingsText(ctx context.Context, q *question) (string, error) {
	f := security.Filter{Statuses: []string{security.StatusOpen}, Sort: "severity", Limit: maxListed}
	where := ""
	if q.arg != "" {
		h, text, err := b.host(ctx, q, q.arg, "/findings web-1")
		if err != nil || text != "" {
			return text, err
		}
		f.SubjectType, f.SubjectID, where = security.SubjectHost, h.ID, h.Name
	}
	open, total, err := b.o.Findings.List(ctx, q.orgID, f)
	if err != nil {
		return "", err
	}
	l := q.l
	head := l.T("No open findings.")
	if total > 0 {
		head = l.F("%d open findings", total)
	}
	if where != "" {
		head = clip(where, 80) + ": " + head
	}
	lines := []string{"[openlog] " + head}
	for i := range open {
		f := &open[i]
		line := "- " + l.Severity(f.Severity) + ": " + clip(security.RuleTitle(l, f), 160)
		if where == "" {
			line += " [" + clip(cmp.Or(f.Subject.Name, f.Subject.ID), 80) + "]"
		}
		if u := b.url("/security/findings/" + f.ID); u != "" {
			line += "\n  " + u
		}
		lines = append(lines, line)
	}
	if more := total - len(open); more > 0 {
		lines = append(lines, l.F("and %d more", more))
	}
	return strings.Join(lines, "\n"), nil
}

const shownID = 8

func (b *Bots) attacksText(ctx context.Context, q *question) (string, error) {
	list, total, err := b.o.Findings.Attacks(ctx, q.orgID, security.AttackFilter{Statuses: []string{security.StatusOpen, security.StatusAcknowledged}, Limit: maxListed})
	if err != nil {
		return "", err
	}
	l := q.l
	if total == 0 {
		return "[openlog] " + l.T("No open attacks."), nil
	}
	lines := []string{"[openlog] " + l.F("%d open attacks", total)}
	for i := range list {
		a := &list[i]
		title := a.Title
		if a.RuleID != "" {
			title = security.RuleTitle(l, &security.Finding{RuleID: a.RuleID, Title: a.Title})
		}
		lines = append(lines, fmt.Sprintf("- %s: %s [%s], %s, %s\n  /attack %s", l.Severity(a.Severity), clip(title, 160), clip(strings.Join(a.HostNames, ", "), 120), l.F("%d findings", a.Findings),
			q.at(a.LastSeenAt), a.ID[:shownID]))
	}
	if more := total - len(list); more > 0 {
		lines = append(lines, l.F("and %d more", more))
	}
	return strings.Join(lines, "\n"), nil
}

func (b *Bots) attackText(ctx context.Context, q *question) (string, error) {
	l := q.l
	if q.arg == "" {
		return b.attacksText(ctx, q)
	}
	a, err := b.o.Findings.AttackByPrefix(ctx, q.orgID, q.arg)
	if errors.Is(err, security.ErrNotFound) {
		return "[openlog] " + l.T("There is no such attack. /attacks lists them."), nil
	}
	if err != nil {
		return "", err
	}
	lines := []string{"[openlog] " + l.F("Attack: %s, %d findings", l.Severity(a.Severity), a.Findings) + " [" + clip(strings.Join(a.HostNames, ", "), 200) + "]"}
	events := a.Timeline()
	if len(events) > maxLines {
		lines = append(lines, l.F("The last %d of %d events:", maxLines, len(events)))
		events = events[len(events)-maxLines:]
	}
	for _, e := range events {
		lines = append(lines, q.event(e, len(a.HostNames) > 1))
	}
	if u := b.url("/security/attacks/" + a.ID); u != "" {
		lines = append(lines, u)
	}
	return strings.Join(lines, "\n"), nil
}

func (q *question) event(e security.AttackEvent, host bool) string {
	line := "- " + q.at(e.At) + " "
	if host {
		line += clip(cmp.Or(e.Subject.Name, e.Subject.ID), 60) + ": "
	}
	return line + clip(security.RuleTitle(q.l, &security.Finding{RuleID: e.RuleID, Title: e.Title}), 160)
}

// timelineText answers "/timeline web-1 48": what findings saw on the host, and what changed there.
func (b *Bots) timelineText(ctx context.Context, q *question) (string, error) {
	l, hours := q.l, timelineHours
	name := q.arg
	if i := strings.LastIndexByte(name, ' '); i > 0 {
		if n, err := strconv.Atoi(strings.TrimRight(name[i+1:], "hHsS")); err == nil && n > 0 {
			name, hours = strings.TrimSpace(name[:i]), min(n, maxTimeline)
		}
	}
	h, text, err := b.host(ctx, q, name, "/timeline web-1 48")
	if err != nil || text != "" {
		return text, err
	}
	since := q.now.Add(-time.Duration(hours) * time.Hour)
	events, err := b.o.Findings.HostEvents(ctx, q.orgID, h.ID, since)
	if err != nil {
		return "", err
	}
	changes, err := b.changes(ctx, q.orgID, h.ID, since)
	if err != nil {
		return "", err
	}
	type line struct {
		at   time.Time
		text string
	}
	var all []line
	for _, e := range events {
		all = append(all, line{e.At, q.event(e, false)})
	}
	for _, c := range changes {
		all = append(all, line{c.At, "- " + q.at(c.At) + " " + changeText(l, c)})
	}
	slices.SortStableFunc(all, func(a, b line) int { return a.at.Compare(b.at) })
	lines := []string{"[openlog] " + l.F("%s, the last %d hours", clip(h.Name, 80), hours)}
	if len(all) == 0 {
		lines = append(lines, l.T("Nothing was found and nothing changed."))
	}
	if len(all) > maxLines {
		lines = append(lines, l.F("The last %d of %d events:", maxLines, len(all)))
		all = all[len(all)-maxLines:]
	}
	for _, x := range all {
		lines = append(lines, x.text)
	}
	if u := b.url("/hosts/" + h.ID); u != "" {
		lines = append(lines, u)
	}
	return strings.Join(lines, "\n"), nil
}

func (b *Bots) changes(ctx context.Context, orgID, host string, since time.Time) ([]security.HostChange, error) {
	if b.o.Changes == nil {
		return nil, nil
	}
	tenant, err := b.o.Findings.Tenant(ctx, orgID)
	if err != nil {
		return nil, err
	}
	return b.o.Changes.HostChanges(ctx, tenant, host, since, 200)
}

func changeText(l notify.Lang, c security.HostChange) string {
	kind := c.Kind
	switch c.Kind {
	case "added":
		kind = l.T("added")
	case "removed":
		kind = l.T("removed")
	case "changed":
		kind = l.T("changed")
	}
	text := strings.ReplaceAll(c.Category, "_", " ") + " " + clip(c.Key, 120) + ": " + kind
	if c.By != "" && c.By != c.Key {
		text += " (" + clip(c.By, 80) + ")"
	}
	return text
}

func (b *Bots) changesText(ctx context.Context, q *question) (string, error) {
	l := q.l
	h, text, err := b.host(ctx, q, q.arg, "/changes web-1")
	if err != nil || text != "" {
		return text, err
	}
	list, err := b.changes(ctx, q.orgID, h.ID, q.now.Add(-changesBack))
	if err != nil {
		return "", err
	}
	lines := []string{"[openlog] " + l.F("Changes of %s in the last 7 days", clip(h.Name, 80))}
	if len(list) == 0 {
		lines = append(lines, l.T("None."))
	}
	for _, c := range list[:min(len(list), maxLines)] {
		lines = append(lines, "- "+q.at(c.At)+" "+changeText(l, c))
	}
	if more := len(list) - maxLines; more > 0 {
		lines = append(lines, l.F("and %d more", more))
	}
	if u := b.url("/hosts/" + h.ID); u != "" {
		lines = append(lines, u)
	}
	return strings.Join(lines, "\n"), nil
}

func (b *Bots) backupsText(ctx context.Context, q *question) (string, error) {
	l, id := q.l, ""
	if q.arg != "" {
		h, text, err := b.host(ctx, q, q.arg, "/backups db-1")
		if err != nil || text != "" {
			return text, err
		}
		id = h.ID
	}
	list, err := b.o.Findings.Backups(ctx, q.orgID, id)
	if err != nil {
		return "", err
	}
	if len(list) == 0 {
		return "[openlog] " + l.T("No host reports its backups. The security sensor looks at them."), nil
	}
	lines := []string{"[openlog] " + l.T("Backups")}
	for i, h := range list {
		if i == maxLines {
			lines = append(lines, l.F("and %d more", len(list)-i))
			break
		}
		state := l.T("no problem found")
		switch {
		case len(h.Problems) > 0:
			var titles []string
			for j := range h.Problems[:min(len(h.Problems), 5)] {
				titles = append(titles, clip(security.RuleTitle(l, &h.Problems[j]), 160))
			}
			state = strings.Join(titles, "; ")
		case h.Error != "":
			state = l.F("could not be checked: %s", clip(h.Error, 160))
		}
		lines = append(lines, "- "+clip(h.Host.Name, 80)+": "+state+" ("+q.at(h.LookedAt)+")")
		if id != "" {
			for _, n := range h.Notes[:min(len(h.Notes), 5)] {
				lines = append(lines, "  "+clip(n, 200))
			}
		}
	}
	return strings.Join(lines, "\n"), nil
}
