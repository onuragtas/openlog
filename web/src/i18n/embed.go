// Package i18n holds the Turkish texts of the built-in security rules for the server: the same file the web console imports and the mobile console is generated from, so that a
// message in Telegram says what the page behind its link says.
package i18n

import _ "embed"

// RulesTR is rules.tr.json: id of the rule -> its texts.
//
//go:embed rules.tr.json
var RulesTR []byte
