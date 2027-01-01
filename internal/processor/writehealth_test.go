package processor

import (
	"errors"
	"strings"
	"testing"
	"time"
)

func TestWriteHealth(t *testing.T) {
	now := time.Date(2027, 1, 1, 10, 0, 0, 0, time.UTC)
	var w writeHealth
	// No data at all is not a problem, however long it lasts.
	if err := w.check(now.Add(48 * time.Hour)); err != nil {
		t.Fatal(err)
	}
	w.succeeded(now)
	w.failed(errors.New("code: 243, message: Cannot reserve 1.00 MiB, not enough space"), now.Add(time.Minute))
	if err := w.check(now.Add(2 * time.Minute)); err != nil {
		t.Fatalf("a short failure is not reported: %v", err)
	}
	w.failed(errors.New("code: 243, message: not enough space"), now.Add(3*time.Minute))
	err := w.check(now.Add(3 * time.Minute))
	if err == nil || !strings.Contains(err.Error(), "not enough space") || !strings.Contains(err.Error(), "last successful write 2027-01-01T10:00:00Z") {
		t.Fatalf("err = %v", err)
	}
	w.succeeded(now.Add(4 * time.Minute))
	if err := w.check(now.Add(4 * time.Minute)); err != nil {
		t.Fatalf("recovered: %v", err)
	}

	// Records wait, and no insert even fails.
	w.observeLag(500, now.Add(5*time.Minute))
	w.observeLag(900, now.Add(11*time.Minute))
	if err := w.check(now.Add(11 * time.Minute)); err == nil || !strings.Contains(err.Error(), "900 records wait") {
		t.Fatalf("err = %v", err)
	}
	// A backlog that is being worked off is fine.
	w.succeeded(now.Add(12 * time.Minute))
	w.observeLag(400, now.Add(12*time.Minute))
	if err := w.check(now.Add(13 * time.Minute)); err != nil {
		t.Fatal(err)
	}
	w.observeLag(0, now.Add(14*time.Minute))
	if err := w.check(now.Add(time.Hour)); err != nil {
		t.Fatal(err)
	}
}
