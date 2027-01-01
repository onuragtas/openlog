package notify

import (
	"fmt"
	"strings"
)

// Lang is the language of a message. Security messages and the answers of the bot are written in English in the code, and translated by their English text (catalog.go): a text
// without a translation comes out in English, and TestCatalog finds it before that.
type Lang string

// Languages of messages.
const (
	LangEN = "en"
	LangTR = "tr"
)

// T translates a fixed text.
func (l Lang) T(s string) string {
	if l == LangTR {
		if t, ok := turkish[s]; ok {
			return t
		}
	}
	return s
}

// F translates a format and fills it.
func (l Lang) F(format string, args ...any) string { return fmt.Sprintf(l.T(format), args...) }

// Severity is the name of a severity in the middle of a sentence.
func (l Lang) Severity(s string) string {
	switch s {
	case "critical":
		return l.T("critical")
	case "high":
		return l.T("high")
	case "medium":
		return l.T("medium")
	case "low":
		return l.T("low")
	case "info":
		return l.T("info")
	case "warning":
		return l.T("warning")
	}
	return s
}

func (ev Event) lang() Lang { return Lang(ev.Language) }

// Upper begins a text with a capital letter, which Turkish has two of for the i.
func (l Lang) Upper(s string) string {
	if s == "" {
		return ""
	}
	if r := []rune(s); l == LangTR && r[0] == 'i' {
		return "İ" + string(r[1:])
	}
	return strings.ToUpper(s[:1]) + s[1:]
}
