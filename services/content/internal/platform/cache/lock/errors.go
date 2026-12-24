package lock

import "errors"

var ErrLockHeld = errors.New("cache: lock held")
