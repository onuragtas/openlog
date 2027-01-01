// Package posture looks at how the host is set up and reports what is unsafe about it, as it is now (docs/contracts/security-sensor.md §10).
//
// It reads. The one exception are databases that do not show in their configuration whether they ask for a password: they are asked the smallest question there is
// (databases.go). Nothing it reports holds a secret.
package posture

import (
	"cmp"
	"context"
	"errors"
	"fmt"
	"os"
	"path/filepath"
	"slices"
	"strings"
	"time"

	"github.com/onuragtas/openlog/agents/security/internal/files"
	"github.com/onuragtas/openlog/agents/security/internal/pkgdb"
	"github.com/onuragtas/openlog/libs/release/mask"
	"github.com/onuragtas/openlog/libs/release/sensorevent"
)

// How often the checks run. Those that read a few small files are quick to notice that something was fixed; those that read much are not worth more.
const (
	often  = time.Hour
	seldom = 6 * time.Hour
)

// ErrLater: this is a bad moment, such as an upgrade that is running. Nothing is reported, and the check runs again soon.
var ErrLater = errors.New("not now")

// Host is the host that is looked at.
type Host struct {
	// Root is "" on a host; tests use a directory.
	Root string
	// Decoys are the files nobody has a reason to open. They are not opened here either.
	Decoys []string
	// SelfRead are those of them the sensor opens all the time, because it watches the directory they are in.
	SelfRead []string
	// Guarded names the files only some programs may open; nil = none.
	Guarded func() []string
	// BackupHours is the age from which the newest backup is too old, 0 = judged by how often backups came.
	BackupHours int
	// Pace is called between small pieces of work; it sleeps to stay within the budget. nil = no limit.
	Pace func()

	// For tests; nil = the real ones.
	Now       func() time.Time
	Systemctl func(ctx context.Context, args ...string) (string, error)
	Ask       func(ctx context.Context, engine, addr string) answer
	Packages  func() packages

	// Memory is what has to survive a restart of the sensor.
	Memory Memory

	offHost copies // of the run of the check of backups
}

// Memory is what the checks remember between runs.
type Memory struct {
	// Items are the last results, by check: what cannot be judged now stays what it was.
	Items map[string][]sensorevent.PostureItem `json:"items,omitempty"`
	// Restarts are the restart counts of services at RestartsAt.
	Restarts   map[string]int64 `json:"restarts,omitempty"`
	RestartsAt time.Time        `json:"restarts_at,omitzero"`
	// TaintBoot is the boot during which a module that taints the kernel was seen.
	TaintBoot string `json:"taint_boot,omitempty"`
	// BackupTimers are timers of backups that were seen running.
	BackupTimers []string `json:"backup_timers,omitempty"`
}

// packages is what the checks ask the package manager.
type packages interface {
	Kind() string
	Stamp() string
	Busy() bool
	Shipped(ctx context.Context, names []string) ([]pkgdb.ShippedFile, error)
	Owners(ctx context.Context, paths []string) (map[string]string, error)
}

// Check is one check of the host.
type Check struct {
	Name  string
	Every time.Duration
	run   func(h *Host, ctx context.Context, r *result) error
}

// Checks lists all of them.
func Checks() []Check {
	return []Check{
		{sensorevent.CheckSSH, often, (*Host).ssh},
		{sensorevent.CheckSudo, often, (*Host).sudo},
		{sensorevent.CheckDatabases, often, (*Host).databases},
		{sensorevent.CheckSecrets, often, (*Host).secrets},
		{sensorevent.CheckKernel, often, (*Host).kernel},
		{sensorevent.CheckServices, often, (*Host).services},
		{sensorevent.CheckReboot, often, (*Host).reboot},
		{sensorevent.CheckDecoys, often, (*Host).decoys},
		{sensorevent.CheckBackups, often, (*Host).backups},
		{sensorevent.CheckOpenServices, often, (*Host).openServices},
		{sensorevent.CheckContainers, often, (*Host).containerRights},
		{sensorevent.CheckAccounts, often, (*Host).accounts},
		{sensorevent.CheckPreload, often, (*Host).preload},
		{sensorevent.CheckHardening, often, (*Host).hardening},
		{sensorevent.CheckGuarded, often, (*Host).guarded},
		{sensorevent.CheckContainerCode, seldom, (*Host).containerCode},
		{sensorevent.CheckWebshells, seldom, (*Host).webshells},
		{sensorevent.CheckPackages, seldom, (*Host).packageFiles},
	}
}

// result collects what a check finds.
type result struct {
	items    []sensorevent.PostureItem
	notes    []string
	controls []sensorevent.HardeningControl
}

func (r *result) add(state, object, reason, format string, args ...any) {
	r.items = append(r.items, sensorevent.PostureItem{State: state, Object: clean(object, 400), Reason: clean(reason, 100), Detail: clean(mask.Text(fmt.Sprintf(format, args...)), 1000)})
}

func (r *result) note(format string, args ...any) {
	if n := clean(mask.Text(fmt.Sprintf(format, args...)), 400); !slices.Contains(r.notes, n) {
		r.notes = append(r.notes, n)
	}
}

// clean makes one line of text that comes from the host: names of files are chosen by whoever made them.
func clean(s string, n int) string {
	s = strings.Map(func(c rune) rune {
		if c < 0x20 || c == 0x7f {
			return ' '
		}
		return c
	}, strings.ToValidUTF8(s, "?"))
	return mask.Truncate(s, n)
}

// Run runs one check. ok is false when there is nothing to report now and the check should run again soon.
func (h *Host) Run(ctx context.Context, c Check) (p sensorevent.Posture, ok bool) {
	r := &result{}
	err := func() (err error) {
		defer func() { // one file nobody thought of must not take the sensor down with it
			if x := recover(); x != nil {
				err = fmt.Errorf("the check failed: %v", x)
			}
		}()
		return c.run(h, ctx, r)
	}()
	if ctx.Err() != nil || errors.Is(err, ErrLater) {
		return p, false
	}
	slices.SortFunc(r.items, func(a, b sensorevent.PostureItem) int {
		return cmp.Or(strings.Compare(a.State, b.State), strings.Compare(a.Object, b.Object), strings.Compare(a.Reason, b.Reason))
	})
	r.items = slices.CompactFunc(r.items, func(a, b sensorevent.PostureItem) bool {
		return a.State == b.State && a.Object == b.Object && a.Reason == b.Reason
	})
	if len(r.items) > sensorevent.MaxPostureItems {
		r.items = r.items[:sensorevent.MaxPostureItems]
		err = errors.Join(err, fmt.Errorf("more than %d results; the rest is left out", sensorevent.MaxPostureItems))
	}
	p = sensorevent.Posture{Check: c.Name, Complete: err == nil, Items: r.items, Controls: r.controls, Notes: r.notes[:min(len(r.notes), sensorevent.MaxPostureNotes)]}
	if err != nil {
		p.Error = clean(mask.Text(err.Error()), 500)
		return p, true // what was known stays known
	}
	if h.Memory.Items == nil {
		h.Memory.Items = map[string][]sensorevent.PostureItem{}
	}
	h.Memory.Items[c.Name] = r.items
	return p, true
}

// keep repeats what was reported of the object last time, because it cannot be judged now.
func (h *Host) keep(r *result, check, state, object string) {
	for _, it := range h.Memory.Items[check] {
		if it.State == state && it.Object == clean(object, 400) {
			r.items = append(r.items, it)
		}
	}
}

func (h *Host) now() time.Time {
	if h.Now != nil {
		return h.Now()
	}
	return time.Now()
}

func (h *Host) pace() {
	if h.Pace != nil {
		h.Pace()
	}
}

func (h *Host) pkgs() packages {
	if h.Packages != nil {
		return h.Packages()
	}
	return &pkgdb.DB{Root: h.Root} // a new one each time: what it keeps is large and needed for a moment
}

func (h *Host) abs(p string) string { return filepath.Join(h.Root+"/", p) }

func (h *Host) exists(p string) bool {
	_, err := os.Stat(h.abs(p))
	return err == nil
}

// Pacer returns a Pace that keeps the calling thread at the share of a CPU that share returns. The caller has locked itself to its thread.
func Pacer(ctx context.Context, share func() float64) func() {
	last := files.ThreadTime()
	return func() {
		used := files.ThreadTime() - last
		if used < 10*time.Millisecond {
			return
		}
		t := time.NewTimer(time.Duration(float64(used) * (1/share() - 1)))
		defer t.Stop()
		select {
		case <-ctx.Done():
		case <-t.C:
		}
		last = files.ThreadTime()
	}
}
