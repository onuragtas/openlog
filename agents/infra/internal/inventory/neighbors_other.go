//go:build !linux

package inventory

import "github.com/onuragtas/openlog/agents/infra/internal/hostfs"

func kernelNeighbors(fs *hostfs.FS) []kernelNeighbor { return readARP(fs) }
