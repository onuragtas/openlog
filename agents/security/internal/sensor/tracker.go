package sensor

import (
	"context"
	"slices"
	"time"

	"github.com/onuragtas/openlog/agents/security/internal/files"
	"github.com/onuragtas/openlog/libs/release/sensorevent"
)

// packages is what the tracker asks the package manager's database.
type packages interface {
	Annotate(ctx context.Context, category string, files []sensorevent.File)
	Owns(ctx context.Context, paths []string) map[string]bool
	Busy() bool
}

// holdFor is how long a change is held back while a package manager is running. Between writing a file and writing
// down that it did, the package manager's own database disagrees with the disk, and an upgrade would look like an attack. The limit is there
// because whoever has root can keep a package manager running.
const holdFor = 3 * time.Minute

// tracker turns passes over one category into reports of what changed.
type tracker struct {
	category string
	// known is what was reported last; nil before the first pass of a sensor without a memory.
	known map[string]sensorevent.File
	held  map[string]heldChange
	// fullAt is when the last complete report was queued, err what the last pass could not read.
	fullAt time.Time
	err    error
	// passAt is when the files were last looked at.
	passAt time.Time
}

type heldChange struct {
	since   time.Time
	file    sensorevent.File
	before  *sensorevent.File // what it was first, when it changed more than once
	removed bool
}

func same(a, b *sensorevent.File) bool {
	return a.Type == b.Type && a.SHA256 == b.SHA256 && a.Mode == b.Mode && a.UID == b.UID && a.GID == b.GID && a.Target == b.Target && a.Stamp == b.Stamp && slices.Equal(a.Keys, b.Keys) &&
		sensorevent.SameGroups(a.Groups, b.Groups)
}

// pass compares what is there with what was reported and returns what to report. The first pass without a memory has nothing to compare with; a
// complete report follows it.
func (t *tracker) pass(ctx context.Context, r files.Result, db packages, now time.Time) (changed []sensorevent.File, removed []sensorevent.RemovedFile) {
	t.err = r.Err
	if t.held == nil {
		t.held = map[string]heldChange{}
	}
	if t.known == nil {
		db.Annotate(ctx, t.category, r.Files)
		t.known = make(map[string]sensorevent.File, len(r.Files))
		for _, f := range r.Files {
			t.known[f.Path] = f
		}
		return nil, nil
	}
	there := make(map[string]bool, len(r.Files))
	var differ []sensorevent.File
	for _, f := range r.Files {
		there[f.Path] = true
		old, ok := t.known[f.Path]
		if !ok || !same(&old, &f) {
			differ = append(differ, f)
			continue
		}
		if h, ok := t.held[f.Path]; ok { // it was something else for a while, and nothing explained it
			delete(t.held, f.Path)
			if h.removed {
				removed = append(removed, sensorevent.RemovedFile{Path: f.Path})
			} else {
				changed = append(changed, h.file)
			}
			// Said first, and in a report of its own: the next pass sees the file as it is now and reports that.
			if h.removed {
				delete(t.known, f.Path)
			} else {
				t.known[f.Path] = h.file
			}
		}
	}
	var gone []string
	if r.Err == nil {
		for p := range t.known {
			if !there[p] {
				gone = append(gone, p)
			}
		}
		slices.Sort(gone)
	}
	var fleeting []string
	if r.Err == nil {
		for p, h := range t.held {
			if _, known := t.known[p]; !known && !there[p] && !h.removed {
				fleeting = append(fleeting, p)
			}
		}
		slices.Sort(fleeting)
	}
	if len(differ) == 0 && len(gone) == 0 && len(fleeting) == 0 {
		return changed, removed
	}
	busy := db.Busy()
	for _, p := range fleeting {
		// It came and went while it was held back. Once it is said that it was there, the next pass finds it gone.
		h := t.held[p]
		if busy && now.Sub(h.since) < holdFor {
			continue
		}
		delete(t.held, p)
		if !files.Unpacking(p) {
			t.known[p] = h.file
			changed = append(changed, h.file)
		}
	}
	wait := func(p string) (since time.Time, hold bool) {
		h, held := t.held[p]
		if !held {
			h.since = now
		}
		return h.since, busy && now.Sub(h.since) < holdFor
	}
	due := differ[:0:0]
	for _, f := range differ {
		// Nothing is asked about it yet: the answer would be from before the upgrade.
		if since, hold := wait(f.Path); hold {
			h, held := t.held[f.Path]
			if held && h.before == nil && !h.removed && !same(&h.file, &f) {
				old := h.file
				h.before = &old
			}
			t.held[f.Path] = heldChange{since: since, file: f, before: h.before}
			continue
		}
		due = append(due, f)
	}
	if len(due) > 0 {
		if t.category == sensorevent.CategorySystemd {
			// Links are as good as the units they lead to, so the units have to be looked at with them.
			db.Annotate(ctx, t.category, r.Files)
			at := map[string]sensorevent.File{}
			for _, f := range r.Files {
				at[f.Path] = f
			}
			for i := range due {
				due[i] = at[due[i].Path]
			}
		} else {
			db.Annotate(ctx, t.category, due)
		}
	}
	for _, f := range due {
		// What it was for a while in between is only worth a word when a package does not explain how it ended.
		if h, held := t.held[f.Path]; held && !f.Pristine && !h.removed {
			if h.before != nil {
				changed = append(changed, *h.before)
			}
			if !same(&h.file, &f) {
				changed = append(changed, h.file)
			}
		}
		delete(t.held, f.Path)
		t.known[f.Path] = f
		changed = append(changed, f)
	}
	if len(gone) > 0 {
		var owned []string
		for _, p := range gone {
			if t.known[p].Package != "" {
				owned = append(owned, p)
			}
		}
		still := db.Owns(ctx, owned)
		for _, p := range gone {
			explained := t.known[p].Package != "" && !still[p]
			if since, hold := wait(p); hold && !explained {
				t.held[p] = heldChange{since: since, removed: true}
				continue
			}
			delete(t.held, p)
			delete(t.known, p)
			removed = append(removed, sensorevent.RemovedFile{Path: p, Explained: explained})
		}
	}
	return changed, removed
}

// inOrder splits changes into reports that hold every path once: a report says what a file is, not what it was on the way.
func inOrder(changed []sensorevent.File) [][]sensorevent.File {
	var out [][]sensorevent.File
	at := map[string]int{}
	for _, f := range changed {
		n := at[f.Path]
		at[f.Path]++
		if n == len(out) {
			out = append(out, nil)
		}
		out[n] = append(out[n], f)
	}
	return out
}

// all is everything that was reported, for a complete report.
func (t *tracker) all() []sensorevent.File {
	out := make([]sensorevent.File, 0, len(t.known))
	for _, f := range t.known {
		out = append(out, f)
	}
	slices.SortFunc(out, func(a, b sensorevent.File) int {
		if a.Path < b.Path {
			return -1
		}
		return 1
	})
	return out
}
