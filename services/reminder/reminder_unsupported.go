//go:build !linux && !freebsd && !netbsd && !openbsd && !windows && !darwin && !js
// +build !linux,!freebsd,!netbsd,!openbsd,!windows,!darwin,!js

package reminder

import (
	"context"
	"errors"
)

func Start(ctx context.Context) error {
	return errors.New("reminder is not supported on this OS yet")
}

func Stop(ctx context.Context) error {
	return errors.New("reminder is not supported on this OS yet")
}
