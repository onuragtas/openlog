package overview

import (
	"reflect"
	"testing"
)

func TestNormalize(t *testing.T) {
	usual := Layout{}.Normalize()
	if !reflect.DeepEqual(usual.Order, Sections) || len(usual.Hidden) != 0 {
		t.Errorf("the usual layout is %+v", usual)
	}
	// Saved by a console that did not know "anomalies", with a section that is gone and one twice.
	got := Layout{Order: []string{"checks", "changes", "weather", "first", "changes", "machines", "applications", "security"}, Hidden: []string{"weather", "security"}}.Normalize()
	if want := []string{"checks", "changes", "anomalies", "first", "machines", "applications", "security"}; !reflect.DeepEqual(got.Order, want) {
		t.Errorf("order %v, want %v", got.Order, want)
	}
	if !reflect.DeepEqual(got.Hidden, []string{"security"}) {
		t.Errorf("hidden %v", got.Hidden)
	}
}
