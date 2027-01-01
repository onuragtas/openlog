package scanner

import (
	"math"
	"strings"
)

// Score returns the CVSS base score of a v2, v3.0 or v3.1 vector, by the equations of FIRST's specifications; false when the vector is
// not one of those or lacks a metric. The scan engine reports neither a score nor a severity, and the feed has only the vectors.
func Score(vector string) (float64, bool) {
	vector = strings.TrimSpace(vector)
	if rest, ok := strings.CutPrefix(vector, "CVSS:3.1/"); ok {
		return score3(rest, false)
	}
	if rest, ok := strings.CutPrefix(vector, "CVSS:3.0/"); ok {
		return score3(rest, true)
	}
	if strings.HasPrefix(vector, "CVSS:") {
		return 0, false
	}
	return score2(strings.Trim(vector, "()"))
}

func metrics(s string) map[string]string {
	m := map[string]string{}
	for _, p := range strings.Split(s, "/") {
		if k, v, ok := strings.Cut(p, ":"); ok {
			if _, twice := m[k]; twice {
				return nil
			}
			m[k] = v
		}
	}
	return m
}

// weights looks every metric up; false when one is missing or unknown.
func weights(m map[string]string, tables map[string]map[string]float64) (map[string]float64, bool) {
	out := map[string]float64{}
	for name, t := range tables {
		w, ok := t[m[name]]
		if !ok {
			return nil, false
		}
		out[name] = w
	}
	return out, true
}

var (
	impact3 = map[string]float64{"H": 0.56, "L": 0.22, "N": 0}
	tables3 = map[string]map[string]float64{
		"AV": {"N": 0.85, "A": 0.62, "L": 0.55, "P": 0.2}, "AC": {"L": 0.77, "H": 0.44}, "PR": {"N": 0.85, "L": 0.62, "H": 0.27}, "UI": {"N": 0.85, "R": 0.62},
		"S": {"U": 0, "C": 1}, "C": impact3, "I": impact3, "A": impact3,
	}
	impact2 = map[string]float64{"N": 0, "P": 0.275, "C": 0.66}
	tables2 = map[string]map[string]float64{
		"AV": {"L": 0.395, "A": 0.646, "N": 1}, "AC": {"H": 0.35, "M": 0.61, "L": 0.71}, "Au": {"M": 0.45, "S": 0.56, "N": 0.704}, "C": impact2, "I": impact2, "A": impact2,
	}
)

func score3(vector string, v30 bool) (float64, bool) {
	m := metrics(vector)
	w, ok := weights(m, tables3)
	if !ok {
		return 0, false
	}
	changed := w["S"] == 1
	if changed { // less is needed to matter when the scope changes
		switch m["PR"] {
		case "L":
			w["PR"] = 0.68
		case "H":
			w["PR"] = 0.5
		}
	}
	iss := 1 - (1-w["C"])*(1-w["I"])*(1-w["A"])
	impact := 6.42 * iss
	if changed {
		impact = 7.52*(iss-0.029) - 3.25*math.Pow(iss-0.02, 15)
	}
	if impact <= 0 {
		return 0, true
	}
	total := impact + 8.22*w["AV"]*w["AC"]*w["PR"]*w["UI"]
	if changed {
		total *= 1.08
	}
	total = math.Min(total, 10)
	if v30 {
		return math.Ceil(total*10) / 10, true
	}
	// Roundup of 3.1, in integers so that 4.000000001 stays 4.0.
	n := int(math.Round(total * 100000))
	if n%10000 == 0 {
		return float64(n) / 100000, true
	}
	return float64(n/10000+1) / 10, true
}

func score2(vector string) (float64, bool) {
	w, ok := weights(metrics(vector), tables2)
	if !ok {
		return 0, false
	}
	impact := 10.41 * (1 - (1-w["C"])*(1-w["I"])*(1-w["A"]))
	f := 1.176
	if impact == 0 {
		f = 0
	}
	exploitability := 20 * w["AV"] * w["AC"] * w["Au"]
	return math.Round((0.6*impact+0.4*exploitability-1.5)*f*10) / 10, true
}

// Severity names a score the way the specification does.
func Severity(score float64) string {
	switch {
	case score >= 9:
		return "critical"
	case score >= 7:
		return "high"
	case score >= 4:
		return "medium"
	case score > 0:
		return "low"
	}
	return "info"
}
