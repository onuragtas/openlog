package security

import (
	"strings"
	"time"

	"github.com/onuragtas/openlog/libs/release/sensorevent"
)

// Rules over the events of openlog-security-agent (docs/contracts/security-sensor.md §6). They are Sigma rules like the ones over
// the log, with a logsource category instead of a service and the field names Sigma uses for it.
const (
	CategoryProcess    = "process_creation"
	CategoryConnection = "network_connection"
	CategoryFile       = "file_event"
	// CategoryHostState are conditions of the host itself: its identity, and whether it and its sensor still report. Built-in rules only.
	CategoryHostState = "host_state"
	// CategoryPosture is how a host is set up, as the sensor's checks found it (posture.go). Built-in rules only.
	CategoryPosture = "posture"
	// CategorySignIn is what happens at the sign-in of openlog itself (signin.go). Built-in rules only.
	CategorySignIn = "sign_in"
	// CategoryDatabase is what the log of a watched database says (database_watch.go).
	CategoryDatabase = "database_activity"
	// CategoryCheckState are conditions of custom checks and database watches (check_states.go). Built-in rules only.
	CategoryCheckState = "check_state"
)

// builtinCategories are evaluated by the built-in rules only.
var builtinCategories = []string{CategoryHostState, CategorySignIn, CategoryDMARC, CategoryOrigin, CategoryCheckState, CategoryPosture, CategoryInstallation, CategoryScanChange, CategoryExposure, CategoryImage, CategoryInbound, CategoryAttach}

// Changes of a file (field Change).
const (
	ChangeAdded      = "added"
	ChangeModified   = "modified"
	ChangeRemoved    = "removed"
	ChangeKeyAdded   = "key_added"
	ChangeKeyChanged = "key_changed"
	ChangeKeyRemoved = "key_removed"
	// ChangeMany stands for the changes past maxChangesPerReport.
	ChangeMany = "many"
	// Changes of accounts (accounts.go): a system account got a shell, a privileged group got a member (Account, and the group in Detail).
	ChangeAccountShell = "account_shell"
	ChangeAccountGroup = "account_group"
	// ChangeBaseline stands for the programs without a package that were there at the first look.
	ChangeBaseline = "baseline"
)

// Host states (field State).
const (
	StateKeyPending       = "key_pending"
	StateIdentityMismatch = "identity_mismatch"
	StateHostSilent       = "host_silent"
	StateSensorSilent     = "sensor_silent"
	StateSensorDegraded   = "sensor_degraded"
	StateEventsLost       = "events_lost"
	StatePackageExploited = "package_exploited"
	StateOSUnsupported    = "os_unsupported"
	StateOSExtended       = "os_extended"
	StateOSEnding         = "os_ending"
	StateMachineNew       = "machine_new"
	StateNoSystemLog      = "no_system_log"
	StateNewPort          = "new_port"
	StateNoChannel        = "no_channel"
)

// What happens at the sign-in (field State).
const (
	SignInFailures      = "failures"
	SignInAfterFailures = "after_failures"
	SignInCodeFailures  = "code_failures"
	SignInManyAccounts  = "many_accounts"
)

// sensorFields are the fields of each category. false: it differs from one event to the next, so it cannot be part of an item.
var sensorFields = map[string]map[string]bool{
	CategoryProcess: {"Image": true, "CommandLine": false, "ParentImage": true, "User": true, "LogonUser": true, "Tool": true, "Root": true,
		"Setuid": true, "SetuidKnown": true, "Deleted": true, "Socket": true, "Gained": true, "Container": true, "ProcessId": false,
		"CurrentDirectory": false, "StartedBy": true, "NewProgram": true, "BuildAccount": true, "OutsideWorkspace": true},
	CategoryAttach: {"SourceImage": true, "TargetImage": true, "SourceUser": true, "TargetUser": true, "LogonUser": true, "CommandLine": false, "SameImage": true, "SameUser": true,
		"SameSession": true, "Container": true, "TargetContainer": true},
	CategoryConnection: {"Image": true, "User": true, "DestinationIp": true, "DestinationPort": true, "DestinationService": true, "Protocol": true, "DestinationScope": true, "Destination": true,
		"Tool": true, "Container": true, "Allowed": true, "Listed": true, "ProcessId": false},
	CategoryFile: {"TargetFilename": true, "FileCategory": true, "Change": true, "Detail": true, "Package": true, "Owner": true, "Mode": true, "User": true,
		"Account": true, "Tool": true},
	CategoryHostState: {"State": true, "Reason": true, "Detail": true},
	CategoryPosture:   {"Check": true, "State": true, "Object": true, "Reason": true},
	CategoryInbound:   {"Image": true, "Port": true, "Container": true},
	CategorySignIn:    {"State": true, "Source": true},
	CategoryDatabase: {"Operation": true, "Command": true, "Role": true, "Client": true, "Database": true, "Table": true, "Object": true, "Engine": true,
		"Watch": true, "Sensitive": true, "Decoy": true, "Allowed": true},
	CategoryCheckState:   {"State": true, "Check": true, "Name": true, "Database": true, "Reason": true, "Detail": true},
	CategoryDMARC:        {"State": true, "Source": true, "Policy": true},
	CategoryInstallation: {"State": true},
	CategoryScanChange:   {"State": true, "Object": true, "Where": true, "Value": true, "Before": true, "Stranger": true},
	CategoryExposure:     {"State": true, "Port": true, "Service": true, "Address": true},
	CategoryImage:        {"State": true, "Product": true, "Image": true},
	CategoryOrigin:       {"State": true, "Kind": true, "Program": true},
}

func (r *Rule) checkCategory(y *ruleYAML) error {
	if _, ok := sensorFields[r.Category]; !ok {
		return invalid("logsource.category", "must be %s, %s, %s or %s", CategoryProcess, CategoryConnection, CategoryFile, CategoryDatabase)
	}
	switch {
	case y.LogSource.Service != "":
		return invalid("logsource", "takes a service or a category, not both")
	case len(y.Openlog.Extract) > 0 || y.Openlog.Learn != nil || y.Openlog.Correlate != nil:
		return invalid("openlog", "extract, learn and correlate are for log lines; an event of the sensor has its fields already")
	}
	return nil
}

func checkSensorField(name, category, field string) error {
	stable, ok := sensorFields[category][field]
	switch {
	case !ok:
		return coded("placeholder_unknown", name, "{%s} is not a field of %s", field, category)
	case !stable:
		return coded("placeholder_changes", name, "{%s} differs from one event to the next; every event would be a new finding", field)
	}
	return nil
}

func sensorSample(category string, fields map[string]string, at time.Time) Event {
	return Event{At: at, HostID: "sample", HostName: "sample", Category: category, Fields: fields}
}

func yes(v bool) string {
	if v {
		return "true"
	}
	return "false"
}

func processFields(p *sensorevent.Process, setuidKnown string) map[string]string {
	// Of a CI only what its own agent started: somebody else who works as its account logged in as themselves.
	ci := sensorevent.CI(p.User)
	if p.LoginUser != "" && p.LoginUser != p.User {
		ci = ""
	}
	return map[string]string{"Image": p.Program, "CommandLine": p.CommandLine, "ParentImage": p.Parent, "User": p.User, "LogonUser": p.LoginUser,
		"Tool": sensorevent.Tool(p.Program), "Root": yes(p.EUID == 0), "Setuid": yes(p.SetUID), "SetuidKnown": setuidKnown, "Deleted": yes(p.Deleted),
		"Socket": yes(p.Socket), "Gained": yes(p.Gained), "Container": yes(p.Container), "CurrentDirectory": p.Directory, "StartedBy": p.StartedBy,
		"BuildAccount": ci, "OutsideWorkspace": yes(p.OutsideWorkspace())}
}

// sensorObservation makes the finding of a sensor event that a rule matched. text is what the evidence says.
func sensorObservation(r *Rule, e *Event, fields map[string]string, text string) Observation {
	attrs := map[string]string{}
	for k, v := range fields {
		if v != "" && v != "false" && k != "CommandLine" {
			attrs[strings.ToLower(k[:1])+k[1:]] = v
		}
	}
	links := eventLinks(r.Category, e.HostID, e.context)
	if r.ID == RuleNewProgram {
		links = nil // somebody who logs in and does something new is no attack, and would be one with every other finding about them
	}
	return Observation{Source: SourceRules, RuleID: r.ID, Kind: KindEvent, Severity: r.Severity, Title: fill(r.FindingTitle, fields),
		Description: r.Description, Remediation: r.Remediation, References: r.References,
		Subject: Subject{Type: SubjectHost, ID: e.HostID, Name: e.HostName}, Item: Clean(fill(r.Item, fields), 1000), ObservedAt: e.At, EventKey: e.key,
		HostVerified: e.Verified, Evidence: []Evidence{{At: e.At, Text: text, Attributes: attrs}}, Context: e.context,
		Links: links, Phase: r.phase(fields)}
}
