package agent

import (
	"context"
	"errors"
	"testing"
	"time"

	"github.com/onuragtas/openlog/agents/infra/internal/hostfs/hostfstest"
	"github.com/onuragtas/openlog/agents/infra/internal/testfixtures"
)

// The test of a new version shares the limits of the agent that runs it. Running out of time in the inventory is no fault of the version.
func TestSelfTest(t *testing.T) {
	a, err := New(testConfig(t, hostfstest.Build(t, testfixtures.ServiceHost()).Root(), "http://127.0.0.1:1"), "test", quiet(), false)
	if err != nil {
		t.Fatal(err)
	}
	if slow, err := a.SelfTest(context.Background()); err != nil || slow {
		t.Fatalf("slow %t, %v", slow, err)
	}
	// The metrics are there and the time ends during the inventory.
	ctx, cancel := context.WithCancel(context.Background())
	hold := make(chan struct{})
	a.selfTestStep = func() { cancel(); <-hold }
	if slow, err := a.SelfTest(ctx); err != nil || !slow {
		t.Fatalf("slow %t, %v", slow, err)
	}
	close(hold)
	// Without metrics it is a failure.
	a.selfTestStep = nil
	hold = make(chan struct{})
	defer close(hold)
	now := a.Now
	a.Now = func() time.Time { <-hold; return now() }
	if _, err := a.SelfTest(ctx); !errors.Is(err, context.Canceled) {
		t.Fatalf("%v", err)
	}
}
