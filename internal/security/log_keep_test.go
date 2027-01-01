package security

import (
	"fmt"
	"slices"
	"testing"
	"time"
)

func TestWhatGoesFromTheSecurityLog(t *testing.T) {
	today := time.Date(2027, 6, 30, 15, 0, 0, 0, time.UTC)
	day := func(age int) string { return today.AddDate(0, 0, -age-1).Format("20060102") }
	parts := []string{day(5), day(30), day(90), day(200), "x"}
	show := func(keep map[string]int) (out []string) {
		for _, x := range planLogKeep(keep, parts, today) {
			out = append(out, fmt.Sprint(x.partition, x.tenants))
		}
		return out
	}
	for _, tc := range []struct {
		keep map[string]int
		want []string
	}{
		{map[string]int{"a": 90}, []string{day(200) + "[]", day(90) + "[]"}},
		{map[string]int{"a": 30, "b": 90}, []string{day(200) + "[]", day(90) + "[]", day(30) + "[a]"}},
		{map[string]int{"a": 365, "b": 90, "c'": 14}, []string{day(200) + "[b]", day(90) + "[b]"}},
		// A tenant that is not in the list keeps the default.
		{map[string]int{"a": 14}, []string{day(200) + "[]", day(90) + "[]", day(30) + "[a]"}},
	} {
		if got := show(tc.keep); !slices.Equal(got, tc.want) {
			t.Errorf("%v: %q, want %q", tc.keep, got, tc.want)
		}
	}
}
