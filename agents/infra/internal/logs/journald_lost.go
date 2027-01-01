package logs

import (
	"context"
	"fmt"
	"os"
	"os/exec"
	"path/filepath"
	"strconv"
	"strings"
	"time"
)

// Whether the entry that was read last is still in the journal (docs/contracts/security-operations.md §3). journald deletes its oldest entries when it needs room, and never
// those of the last minutes, so one that is gone was deleted by somebody: with "journalctl --rotate --vacuum-time=1s", or by removing the files. Journald itself writes about
// the first and not about the second.

const (
	journalCheckEvery = 5 * time.Minute
	// An entry older than this can have made room for others. After a start the limit is shorter, because nobody watched in between.
	journalLostWithin      = 24 * time.Hour
	journalLostWithinStart = time.Hour
	// JournalLostText begins the record that is sent; a built-in rule of openlog looks for it.
	JournalLostText = "the last journal entry that was read is gone"
)

// cursorParts takes a journal cursor apart: "s=…;i=…;b=<boot>;m=…;t=<µs since 1970, hex>;x=<hash>".
func cursorParts(cursor string) map[string]string {
	out := map[string]string{}
	for _, p := range strings.Split(cursor, ";") {
		if k, v, ok := strings.Cut(p, "="); ok {
			out[k] = v
		}
	}
	return out
}

// sameEntry compares what an entry keeps when journald copies it from the memory to the disk; its place in the file is not part of that.
func sameEntry(a, b string) bool {
	x, y := cursorParts(a), cursorParts(b)
	return x["t"] != "" && x["b"] == y["b"] && x["t"] == y["t"] && x["x"] == y["x"]
}

func cursorTime(cursor string) (time.Time, bool) {
	us, err := strconv.ParseInt(cursorParts(cursor)["t"], 16, 64)
	return time.UnixMicro(us).UTC(), err == nil && us > 0
}

// journalHas reports whether the entry of the cursor exists. An error says that it is not known.
func (m *Manager) journalHas(ctx context.Context, cursor string) (bool, error) {
	ctx, cancel := context.WithTimeout(ctx, time.Minute)
	defer cancel()
	cfg := m.cfg.Journald
	args := []string{"--output=export", "--no-pager", "--quiet"}
	if root := m.fs.Root(); root != "" && root != "/" {
		args = append(args, "--root="+root)
	}
	args = append(args, "--cursor="+cursor)
	for _, u := range cfg.Units {
		args = append(args, "--unit="+u)
	}
	if cfg.Priority != "" {
		args = append(args, "--priority="+cfg.Priority)
	}
	cmd := exec.CommandContext(ctx, cfg.JournalctlPath, args...)
	stderr := &tailBuffer{}
	cmd.Stderr = stderr
	stdout, err := cmd.StdoutPipe()
	if err != nil {
		return false, err
	}
	if err := cmd.Start(); err != nil {
		return false, err
	}
	// The first entry is the one of the cursor, or the nearest after it; the rest is not read.
	f, readErr := NewExportReader(stdout).Next()
	if readErr == nil {
		cancel()
		_ = cmd.Wait()
		return sameEntry(f["__CURSOR"], cursor), nil
	}
	if err := cmd.Wait(); err != nil {
		return false, fmt.Errorf("%w: %s", err, stderr.String())
	}
	if msg := stderr.String(); msg != "" {
		return false, fmt.Errorf("%s", msg)
	}
	return false, nil // no entry at or after it
}

// journalVolatile reports that the journal is kept in memory only, so that a reboot empties it.
func (m *Manager) journalVolatile() bool {
	files, _ := filepath.Glob(filepath.Join(m.fs.Root(), "/var/log/journal/*/*.journal"))
	return len(files) == 0
}

func (m *Manager) bootID() string {
	b, err := os.ReadFile(filepath.Join(m.fs.Root(), "/proc/sys/kernel/random/boot_id"))
	if err != nil {
		return ""
	}
	return strings.ReplaceAll(strings.TrimSpace(string(b)), "-", "")
}

// watchJournal looks every few minutes whether the newest entry of the time before is still there. latest is the cursor of the entry that was read last.
func (m *Manager) watchJournal(ctx context.Context, out chan<- journalEntry, before string, latest func() string) {
	limit := journalLostWithinStart
	for {
		if at, ok := cursorTime(before); ok && m.now().Sub(at) < limit {
			rebooted := cursorParts(before)["b"] != m.bootID()
			if found, err := m.journalHas(ctx, before); err != nil {
				m.log.Debug("cannot look for the last journal entry", "error", err)
			} else if !found && !(rebooted && m.journalVolatile()) {
				m.log.Warn("journal entries disappeared", "last_read", at)
				rec := JournalRecord(map[string]string{"MESSAGE": JournalLostText + ": " + at.Format(time.RFC3339), "PRIORITY": "4", "SYSLOG_IDENTIFIER": "openlog-infra-agent",
					"_COMM": "openlog-infra-agent", "_PID": strconv.Itoa(os.Getpid()), "__REALTIME_TIMESTAMP": strconv.FormatInt(m.now().UnixMicro(), 10)}, m.cfg.MaxLineBytes, m.now(), false)
				select {
				case out <- journalEntry{rec: rec}:
				case <-ctx.Done():
					return
				}
			}
		}
		limit, before = journalLostWithin, latest()
		select {
		case <-ctx.Done():
			return
		case <-time.After(m.journalCheck):
		}
	}
}
