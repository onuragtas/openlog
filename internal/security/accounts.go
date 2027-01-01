package security

import (
	"fmt"
	"slices"
	"strings"

	"github.com/onuragtas/openlog/libs/release/sensorevent"
)

// What changed about the accounts of a host (docs/contracts/security-sensor.md §4, D-186). The sensor says who exists and which tool ran; here that is compared with what
// was known. An account that is root under another name, or has no password, is a state and comes from the sensor's check "accounts" (posture.go).

// systemAccounts are those below this id.
const systemAccounts = 1000

func diffAccounts(old, cur *sensorevent.File, had bool) []fileChange {
	if !had {
		return []fileChange{{Path: cur.Path, Change: ChangeAdded, New: cur}}
	}
	var out []fileChange
	if what := whatDiffers(old, cur); what != "" { // the members of a group can change without its file
		out = append(out, fileChange{Path: cur.Path, Change: ChangeModified, Detail: strings.Join(append([]string{what}, accountWords(old, cur)...), "; "), Old: old, New: cur})
	}
	before := map[string]sensorevent.Account{}
	for _, a := range old.Accounts {
		before[a.Name] = a
	}
	for _, a := range cur.Accounts {
		// New accounts of packages may come with a shell. One that lived without is a service, and nobody works as one.
		if b, ok := before[a.Name]; ok && a.Login && !b.Login && a.UID != 0 && a.UID < systemAccounts {
			out = append(out, fileChange{Path: cur.Path, Change: ChangeAccountShell, Account: a.Name, Old: old, New: cur})
		}
	}
	members := map[string][]string{}
	for _, g := range old.Groups {
		members[g.Name] = g.Members
	}
	for _, g := range cur.Groups {
		for _, m := range g.Members {
			if !slices.Contains(members[g.Name], m) {
				out = append(out, fileChange{Path: cur.Path, Change: ChangeAccountGroup, Account: m, Detail: g.Name, Old: old, New: cur})
			}
		}
	}
	return out
}

// accountWords says for people which accounts came, went or got another id.
func accountWords(old, cur *sensorevent.File) []string {
	var out []string
	before, after := map[string]sensorevent.Account{}, map[string]bool{}
	for _, a := range old.Accounts {
		before[a.Name] = a
	}
	for _, a := range cur.Accounts {
		after[a.Name] = true
		if b, ok := before[a.Name]; !ok {
			out = append(out, fmt.Sprintf("account %s with the id %d is new", a.Name, a.UID))
		} else if b.UID != a.UID {
			out = append(out, fmt.Sprintf("account %s has the id %d and had %d", a.Name, a.UID, b.UID))
		}
	}
	for _, a := range old.Accounts {
		if !after[a.Name] {
			out = append(out, fmt.Sprintf("account %s is gone", a.Name))
		}
	}
	if len(out) > 10 {
		out = append(out[:10], fmt.Sprintf("and %d more", len(out)-10))
	}
	return out
}

// writer describes what changed the file, for the evidence.
func (c *fileChange) writer() string {
	if c.New == nil {
		return ""
	}
	switch w := c.New.Writer; w {
	case "":
		return ""
	case sensorevent.WriterNone:
		return ". None of the tools for accounts was running"
	default:
		return ". " + w + " ran at that time"
	}
}

// programBaseline lists the programs without a package that were there when a host was looked at for the first time. Nothing says whether they are right.
func programBaseline(rep *sensorevent.Files) []fileChange {
	if rep.Category != sensorevent.CategoryPrograms || len(rep.Entries) == 0 {
		return nil
	}
	const most = 60
	var names []string
	for _, f := range rep.Entries[:min(len(rep.Entries), most)] {
		names = append(names, f.Path)
	}
	text := fmt.Sprintf("%d programs belong to no package: %s", len(rep.Entries), strings.Join(names, ", "))
	if len(rep.Entries) > most {
		text += fmt.Sprintf(" and %d more", len(rep.Entries)-most)
	}
	return []fileChange{{Path: "(programs)", Change: ChangeBaseline, Detail: text}}
}
