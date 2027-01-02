package security

import (
	"encoding/json"

	"github.com/onuragtas/openlog/libs/release/sensorevent"
)

// CategoryAttach are processes that attached to another one or got at its memory (docs/contracts/security-sensor.md §5). Built-in rules only.
const CategoryAttach = "process_access"

func attachFields(a *sensorevent.Attach) map[string]string {
	return map[string]string{"SourceImage": a.Program, "TargetImage": a.TargetProgram, "SourceUser": a.User, "TargetUser": a.TargetUser, "LogonUser": a.LoginUser,
		"CommandLine": a.CommandLine, "SameImage": yes(a.Program == a.TargetProgram), "SameUser": yes(a.User == a.TargetUser), "SameSession": yes(a.SameSession),
		"Container": yes(a.Container), "TargetContainer": yes(a.TargetContainer)}
}

func (s *sensorRun) attachObservations(r *SensorRow) []Observation {
	var a sensorevent.Attach
	if json.Unmarshal([]byte(r.Detail), &a) != nil || a.Program == "" {
		return nil
	}
	a.TargetProgram = orDefault(a.TargetProgram, "a process that has ended")
	e := newEvent(CategoryAttach, r, attachFields(&a))
	e.context = map[string]string{CtxProcess: a.Program, CtxCommandLine: a.CommandLine, CtxUser: a.User, CtxLoginUser: a.LoginUser, CtxPID: number(a.PID)}
	if a.Container {
		e.context[CtxContainer] = "yes"
	}
	return s.match(&e, orDefault(a.CommandLine, a.Program)+" attached to "+a.TargetProgram+" (process "+number(a.TargetPID)+")")
}
