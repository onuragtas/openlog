//go:build !unix

package reviewer

import "context"

func (c Config) lock(context.Context) (func(), error) { return func() {}, nil }
