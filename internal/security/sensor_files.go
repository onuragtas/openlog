package security

import (
	"fmt"
	"slices"
	"strings"

	"github.com/onuragtas/openlog/libs/release/sensorevent"
)

// maxChangesPerReport bounds the changes of one report that are looked at one by one. More than that at once is a reinstallation or a
// restore, and is one finding.
const maxChangesPerReport = 50

// fileChange is a difference between what openlog knew of a host's files and what the host reports.
type fileChange struct {
	Path     string
	Change   string
	Detail   string // the fingerprint of a key; the group of a member; what differs otherwise
	Account  string // of a change of the accounts
	Old, New *sensorevent.File
}

// fileDiff is what a report changes.
type fileDiff struct {
	Changes []fileChange
	Upsert  []sensorevent.File
	Delete  []string
}

// diffFiles compares a report with what is known of its category. known nil means that nothing is known yet: the report is the baseline and
// no change, however suspicious the files are.
//
// A file that is what its package shipped is stored and is no change. Which files those are is the host's word, like everything in the
// report; what the host cannot do is make openlog forget what it had seen before.
func diffFiles(known map[string]sensorevent.File, rep *sensorevent.Files) fileDiff {
	var d fileDiff
	add := func(c fileChange) {
		if known != nil {
			d.Changes = append(d.Changes, c)
		}
	}
	seen := make(map[string]bool, len(rep.Entries))
	for i := range rep.Entries {
		f := &rep.Entries[i]
		if f.Path == "" || len(f.Path) > sensorevent.MaxPath || seen[f.Path] {
			continue
		}
		seen[f.Path] = true
		old, had := known[f.Path]
		if had && sameFile(&old, f) {
			if old.Package != f.Package || old.Pristine != f.Pristine {
				d.Upsert = append(d.Upsert, *f)
			}
			continue
		}
		d.Upsert = append(d.Upsert, *f)
		switch {
		case f.Pristine:
		case rep.Category == sensorevent.CategoryAuthorizedKeys:
			for _, c := range diffKeys(&old, f, had) {
				add(c)
			}
		case rep.Category == sensorevent.CategoryAccounts:
			for _, c := range diffAccounts(&old, f, had) {
				add(c)
			}
		case !had:
			add(fileChange{Path: f.Path, Change: ChangeAdded, New: f})
		default:
			add(fileChange{Path: f.Path, Change: ChangeModified, Detail: whatDiffers(&old, f), Old: &old, New: f})
		}
	}
	gone := func(p string, explained bool) {
		old, had := known[p]
		if !had || seen[p] {
			return
		}
		d.Delete = append(d.Delete, p)
		if !explained {
			add(fileChange{Path: p, Change: ChangeRemoved, Old: &old})
		}
	}
	if rep.Complete {
		for _, p := range sortedKeys(known) {
			gone(p, false)
		}
	} else {
		for _, r := range rep.Removed {
			gone(r.Path, r.Explained)
		}
	}
	return d
}

func sameFile(a, b *sensorevent.File) bool {
	return a.Type == b.Type && a.SHA256 == b.SHA256 && a.Mode == b.Mode && a.UID == b.UID && a.GID == b.GID && a.Target == b.Target && a.Stamp == b.Stamp &&
		slices.Equal(a.Keys, b.Keys) && sensorevent.SameGroups(a.Groups, b.Groups)
}

// diffKeys names every key that came, went or got other options, and then a change of the file itself.
func diffKeys(old, cur *sensorevent.File, had bool) []fileChange {
	var out []fileChange
	before := map[string]sensorevent.AuthorizedKey{}
	for _, k := range old.Keys {
		before[k.Fingerprint] = k
	}
	after := map[string]bool{}
	for _, k := range cur.Keys {
		if after[k.Fingerprint] {
			continue
		}
		after[k.Fingerprint] = true
		switch prev, ok := before[k.Fingerprint]; {
		case !ok:
			out = append(out, fileChange{Path: cur.Path, Change: ChangeKeyAdded, Detail: k.Fingerprint, Old: old, New: cur})
		case prev.Options != k.Options:
			out = append(out, fileChange{Path: cur.Path, Change: ChangeKeyChanged, Detail: k.Fingerprint, Old: old, New: cur})
		}
	}
	for _, k := range old.Keys {
		if !after[k.Fingerprint] {
			out = append(out, fileChange{Path: cur.Path, Change: ChangeKeyRemoved, Detail: k.Fingerprint, Old: old, New: cur})
		}
	}
	// Who may write the file decides who may add the next key. A comment that changed is nothing.
	if had && (old.Mode != cur.Mode || old.UID != cur.UID || old.GID != cur.GID || old.Type != cur.Type || old.Target != cur.Target) {
		out = append(out, fileChange{Path: cur.Path, Change: ChangeModified, Detail: whatDiffers(old, cur), Old: old, New: cur})
	}
	return out
}

func whatDiffers(a, b *sensorevent.File) string {
	var out []string
	if a.Type != b.Type {
		out = append(out, "type")
	}
	if a.SHA256 != b.SHA256 || a.Stamp != b.Stamp {
		out = append(out, "content")
	}
	if a.Target != b.Target {
		out = append(out, "target")
	}
	if a.UID != b.UID || a.GID != b.GID {
		out = append(out, "owner")
	}
	if a.Mode != b.Mode {
		out = append(out, "mode")
	}
	return strings.Join(out, ", ")
}

func (c *fileChange) fields(category string) map[string]string {
	f := c.New
	if f == nil {
		f = c.Old
	}
	out := map[string]string{"TargetFilename": c.Path, "FileCategory": category, "Change": c.Change, "Detail": c.Detail, "Account": c.Account}
	if category == sensorevent.CategoryAccounts {
		if out["Tool"] = "unknown"; c.New != nil && c.New.Writer != "" {
			out["Tool"] = c.New.Writer
		}
	}
	if f != nil {
		out["Package"], out["Owner"], out["Mode"], out["User"] = f.Package, f.Owner, f.Mode, f.User
	}
	return out
}

// text describes the change for the evidence. There is no content in it because none is sent.
func (c *fileChange) text() string {
	switch c.Change {
	case ChangeMany, ChangeBaseline:
		return c.Detail
	case ChangeAccountShell:
		return fmt.Sprintf("%s: the system account %s has a shell now%s", c.Path, c.Account, c.writer())
	case ChangeAccountGroup:
		return fmt.Sprintf("%s: %s is a member of %s now%s", c.Path, c.Account, c.Detail, c.writer())
	case ChangeKeyAdded, ChangeKeyChanged, ChangeKeyRemoved:
		what := map[string]string{ChangeKeyAdded: "key added", ChangeKeyChanged: "options of a key changed", ChangeKeyRemoved: "key removed"}[c.Change]
		return fmt.Sprintf("%s: %s: %s%s", c.Path, what, c.Detail, keyInfo(c.New, c.Detail))
	case ChangeRemoved:
		return fmt.Sprintf("%s was removed; it was %s", c.Path, describeFile(c.Old))
	case ChangeAdded:
		return fmt.Sprintf("%s was added: %s%s", c.Path, describeFile(c.New), c.writer())
	}
	return fmt.Sprintf("%s changed (%s): %s, was %s%s", c.Path, c.Detail, describeFile(c.New), describeFile(c.Old), c.writer())
}

func keyInfo(f *sensorevent.File, fingerprint string) string {
	if f == nil {
		return ""
	}
	for _, k := range f.Keys {
		if k.Fingerprint == fingerprint {
			s := " (" + k.Type
			if k.Options != "" {
				s += ", options: " + k.Options
			}
			return s + ")"
		}
	}
	return ""
}

func describeFile(f *sensorevent.File) string {
	if f == nil {
		return "unknown"
	}
	s := fmt.Sprintf("%s, owner %s:%s, mode %s", f.Type, orDefault(f.Owner, fmt.Sprint(f.UID)), orDefault(f.Group, fmt.Sprint(f.GID)), f.Mode)
	if f.Target != "" {
		s += ", target " + f.Target
	}
	if len(f.SHA256) >= 16 {
		s += ", sha256 " + f.SHA256[:16]
	}
	switch {
	case f.Package != "" && f.Pristine:
		s += ", as shipped by " + f.Package
	case f.Package != "":
		s += ", not as shipped by " + f.Package
	}
	return s
}
