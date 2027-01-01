//go:build !linux

package sensor

import (
	"context"
	"log/slog"
	"time"
)

// The sensor runs on Linux only; elsewhere the package is built for its tests.

func cpuTime() time.Duration { return 0 }
func residentBytes() int64   { return 0 }
func kernelRelease() string  { return "" }

func watch(ctx context.Context, _ func() []string, _ chan<- struct{}, _ *slog.Logger) { <-ctx.Done() }

func watchDecoys(ctx context.Context, _ []string, _ chan<- string, _ *slog.Logger) { <-ctx.Done() }
