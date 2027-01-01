package sensor

import (
	"testing"

	"github.com/onuragtas/openlog/agents/security/internal/config"
)

func TestHashingTakesOnlyWhatIsLeft(t *testing.T) {
	s := &Sensor{cfg: config.Config{CPUPercent: 2}}
	for _, c := range []struct {
		cpu   float64
		level int
		want  bool
	}{{0.5, 0, true}, {1.3, 0, true}, {1.5, 0, false}, {0.5, 1, false}} {
		s.cpu, s.level = c.cpu, c.level
		if got := s.roomFor(programsRoom); got != c.want {
			t.Errorf("%+v: %v", c, got)
		}
	}
}
