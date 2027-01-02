package anomaly

import (
	"math"
	"slices"
	"testing"
	"time"

	"github.com/onuragtas/openlog/internal/alert"
)

// flat is a busy service whose requests are the same all day, with a little noise.
func flat(perMinute float64, days int) *synthetic {
	x := &synthetic{start: monday}
	for i := range days * day {
		v := perMinute * (1 + 0.03*math.Sin(float64(i*i)))
		x.pts = append(x.pts, Point{v, v * 5})
	}
	return x
}

func (s *synthetic) set(from, n int64, v float64) {
	for b := from; b < from+n; b++ {
		if i := b - s.start; i < int64(len(s.pts)) {
			s.pts[i] = Point{v, v * 5}
		}
	}
}

func events(s *Signal, x *synthetic, from, to int64, c Conditions, tr *Track) (out []Step) {
	c.First = x.start
	for b := from; b < to; b++ {
		if st := Advance(s, x, b, c, tr, false); st.Kind == opened || st.Kind == closed {
			out = append(out, st)
		}
	}
	return out
}

func TestLearnsFirst(t *testing.T) {
	x := flat(300, 2)
	x.set(x.start+20*hour, 6, 3000)
	x.set(x.start+40*hour, 6, 3000)
	s := SignalNamed("requests")
	if got := run(s, x, x.start, x.start+24*hour, SensitivityHigh, &Track{}); len(got) != 0 {
		t.Errorf("reported after %d hours", (got[0]-x.start)/hour)
	}
	if got := run(s, x, x.start+24*hour, x.start+2*day, SensitivityNormal, &Track{}); len(got) != 1 {
		t.Errorf("%d reports on the second day", len(got))
	}
}

// Nothing is said about what is small in itself.
func TestFloors(t *testing.T) {
	for _, c := range []struct {
		signal         string
		normal, now, n float64
		reported       bool
	}{
		{"requests", 0.2, 0.6, 3, false},       // 3 requests instead of 1
		{"response_time", 1, 2, 1000, false},   // 2 ms instead of 1 ms
		{"response_time", 20, 60, 1000, false}, // 60 ms is still fast
		{"response_time", 200, 900, 1000, true},
		{"error_rate", 0, 50, 4, false}, // 2 of 4 requests
		{"error_rate", 0.5, 12, 500, true},
		{"cpu", 5, 20, 1, false},
		{"cpu", 20, 90, 1, true},
		{"log_errors", 0, 2, 10, false},
		{"log_errors", 0, 40, 200, true},
	} {
		x, s := &synthetic{start: monday}, SignalNamed(c.signal)
		at := int64(20 * day)
		for i := range int64(21 * day) {
			v := c.normal
			if i >= at {
				v = c.now
			}
			x.pts = append(x.pts, Point{v, c.n})
		}
		if got := len(run(s, x, x.start+at-3, x.start+at+2*hour, SensitivityNormal, &Track{})) > 0; got != c.reported {
			t.Errorf("%s from %v to %v of %v: reported %v", c.signal, c.normal, c.now, c.n, got)
		}
	}
}

func TestShortAndMissing(t *testing.T) {
	s, at := SignalNamed("requests"), monday+20*day+10*hour
	x := flat(300, 21)
	x.set(at, 1, 0) // a restart
	if got := run(s, x, at-hour, at+hour, SensitivityHigh, &Track{}); len(got) != 0 {
		t.Error("five minutes were reported")
	}
	// No data is not zero, and what comes right after it is not trusted.
	x = flat(300, 21)
	for b := at; b < at+6; b++ {
		x.pts[b-x.start] = none
	}
	x.set(at+6, 1, 40)
	if got := run(s, x, at-hour, at+2*hour, SensitivityHigh, &Track{}); len(got) != 0 {
		t.Error("a gap was reported")
	}
}

func TestEndsWithHysteresis(t *testing.T) {
	s, at := SignalNamed("requests"), monday+20*day+10*hour
	x := flat(300, 21)
	x.set(at, 6, 1500)
	// Goes in and out four times: one story.
	for i := range int64(4) {
		x.set(at+6+4*i, 2, 300)
		x.set(at+8+4*i, 2, 1500)
	}
	got := events(s, x, at-hour, at+8*hour, Conditions{}, &Track{})
	if len(got) != 2 || got[0].Kind != opened || got[1].Reason != EndRecovered {
		t.Fatalf("%+v", got)
	}
}

// A level that stays is reported when it begins, and becomes the normal one.
func TestNewLevel(t *testing.T) {
	s, at := SignalNamed("requests"), monday+20*day+10*hour
	x := flat(300, 41)
	x.set(at, 21*day, 900)
	tr := &Track{}
	got := events(s, x, at-hour, at+14*day, Conditions{}, tr)
	if len(got) != 2 || got[1].Reason != EndNewLevel {
		t.Fatalf("%+v", got)
	}
	if d := tr.Past[0].Ended - at; d < day || d > 4*day {
		t.Errorf("normal after %d hours", d/hour)
	}
}

func TestExpected(t *testing.T) {
	s, at := SignalNamed("requests"), monday+20*day+10*hour
	x := flat(300, 21)
	x.set(at, 2*hour, 1500)
	tr := &Track{Past: []Past{{Direction: Up, Peak: 1400, Ended: at - day, Expected: true}}}
	if got := events(s, x, at-hour, at+2*hour, Conditions{}, tr); len(got) != 0 {
		t.Error("reported although somebody called it normal")
	}
	x.set(at, 2*hour, 6000)
	tr.streak = 0
	if got := events(s, x, at-hour, at+2*hour, Conditions{}, tr); len(got) != 1 {
		t.Error("four times as much is another story")
	}
}

func TestHoliday(t *testing.T) {
	s, at := SignalNamed("requests"), monday+20*day+10*hour
	x := flat(300, 21)
	x.set(at, 6*hour, 30)
	date := time.Unix(at*StepSeconds, 0).UTC()
	c := Conditions{Holiday: holidayFunc([]string{date.Format("01-02")}, []*time.Location{time.UTC})}
	if got := events(s, x, at-hour, at+3*hour, c, &Track{}); len(got) != 0 {
		t.Error("fewer requests on a holiday were reported")
	}
	if got := events(s, x, at-hour, at+3*hour, Conditions{}, &Track{}); len(got) != 1 {
		t.Error("the same on another day was not")
	}
	// Without a zone half a day on either side is the holiday too.
	f := holidayFunc([]string{"2026-12-25"}, nil)
	for h, want := range map[string]bool{"2026-12-24T11:00:00Z": false, "2026-12-24T13:00:00Z": true, "2026-12-25T12:00:00Z": true, "2026-12-26T11:00:00Z": true, "2026-12-26T13:00:00Z": false} {
		at, _ := time.Parse(time.RFC3339, h)
		if f(at.Unix()/StepSeconds) != want {
			t.Errorf("%s: %v", h, !want)
		}
	}
}

// What was told twice is told again only when it is worse, and always when it is critical.
func TestKnown(t *testing.T) {
	tr := &Track{Past: []Past{{Direction: Up, Peak: 900, Ended: 100}, {Direction: Up, Peak: 1200, Ended: 200}}}
	b := int64(300)
	if !tr.known(Up, 1300, b) || tr.known(Up, 2000, b) || tr.known(Down, 0, b) {
		t.Error("known")
	}
	if !tr.known(Up, 9000, 200+coolDown) {
		t.Error("the cool-down does not hold")
	}
}

func TestPostpone(t *testing.T) {
	s, at := SignalNamed("requests"), monday+20*day+10*hour
	x := flat(300, 21)
	x.set(at, 3*hour, 0)
	tr := &Track{}
	c := Conditions{First: x.start}
	for b := at; b < at+hour; b++ { // a maintenance window of an hour
		if st := Advance(s, x, b, c, tr, false); st.Kind == opened {
			tr.postpone()
		}
	}
	if st := Advance(s, x, at+hour, c, tr, false); st.Kind != opened || tr.Started != at || st.Severity != SeverityCritical {
		t.Errorf("%+v, started %d buckets off", st, tr.Started-at)
	}
}

func TestGroups(t *testing.T) {
	now := time.Date(2027, 1, 2, 12, 0, 0, 0, time.UTC)
	change := func(area, name, signal string, ago time.Duration, hosts ...string) *Anomaly {
		return &Anomaly{ID: newID(), Area: area, Subject: Subject{Type: SubjectType(area), ID: name, Name: name}, Signal: signal, Direction: Up, StartedAt: now.Add(-ago), DetectedAt: now, hosts: hosts}
	}
	rel := &relations{hosts: map[Key][]string{{AreaService, "checkout", "", ""}: {"h1", "h2"}}, calls: map[[2]string]bool{{"shop", "checkout"}: true}}
	rt, er := change(AreaService, "checkout", "response_time", 10*time.Minute), change(AreaService, "checkout", "error_rate", 10*time.Minute)
	cpu, web, prog := change(AreaHost, "h1", "cpu", 15*time.Minute), change(AreaWeb, "shop", "page_load", 10*time.Minute), change(AreaLog, "nginx", "log_errors", 10*time.Minute, "h1")
	mail := change(AreaService, "mail", "requests", 10*time.Minute)
	rel.assign([]*Anomaly{rt, er, cpu, web, prog, mail}, nil, now)
	for _, a := range []*Anomaly{er, cpu, web, prog} {
		if a.GroupID != rt.GroupID {
			t.Errorf("%s of %s is on its own", a.Signal, a.Subject.Name)
		}
	}
	if mail.GroupID == rt.GroupID {
		t.Error("mail has nothing to do with it")
	}
	members := []Anomaly{*rt, *er, *web, *cpu}
	if lead(members); members[0].Area != AreaHost {
		t.Error("the host began first")
	}
	// What follows within half an hour joins; later it is another story.
	late := change(AreaService, "checkout", "requests", 0)
	rel.assign([]*Anomaly{late}, []Anomaly{*rt}, now)
	if late.GroupID != rt.GroupID {
		t.Error("the late one is on its own")
	}
	rt.StartedAt = now.Add(-3 * time.Hour)
	rel.assign([]*Anomaly{late}, []Anomaly{*rt}, now)
	if late.GroupID == rt.GroupID {
		t.Error("three hours later it is the same story")
	}
	// Many at once have one cause.
	var many []*Anomaly
	for _, n := range []string{"a", "b", "c", "d", "e", "f"} {
		many = append(many, change(AreaService, n, "response_time", 5*time.Minute))
	}
	rel.assign(many, nil, now)
	for _, a := range many {
		if a.GroupID != many[0].GroupID {
			t.Error("a storm of messages")
		}
	}
}

func TestSettingsValidate(t *testing.T) {
	s := DefaultSettings()
	s.Areas = []string{AreaLog, AreaService, AreaLog}
	if err := s.Validate(); err != nil || !slices.Equal(s.Areas, []string{AreaService, AreaLog}) {
		t.Errorf("%v %v", err, s.Areas)
	}
	for _, change := range []func(*Settings){func(s *Settings) { s.Areas = []string{"x"} }, func(s *Settings) { s.Sensitivity = "" }, func(s *Settings) { s.Notify = "some" },
		func(s *Settings) { s.Muted = []Muted{{Subject: Subject{Type: "host"}}} }, func(s *Settings) { s.Muted = []Muted{{Subject: Subject{Type: "host", ID: "h"}, Signal: "x"}} }} {
		s := DefaultSettings()
		change(&s)
		if err := s.Validate(); err == nil {
			t.Errorf("%+v is taken", s)
		}
	}
}

// Without routing rules every channel hears it, and only a critical one pages somebody.
func TestChannels(t *testing.T) {
	rt := &alert.Routing{Channels: []alert.ChannelRef{{ID: "1", Type: "slack", Enabled: true}, {ID: "2", Type: "pagerduty", Enabled: true}, {ID: "3", Type: "email"}}}
	if got := alert.ChangeChannels(rt, SeverityWarning, nil, time.Now()); len(got) != 1 || got[0].ID != "1" {
		t.Errorf("warning: %v", got)
	}
	if got := alert.ChangeChannels(rt, SeverityCritical, nil, time.Now()); len(got) != 2 {
		t.Errorf("critical: %v", got)
	}
}
