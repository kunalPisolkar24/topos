package timeout

import "errors"

var errDeadlineExceeded = errors.New("request deadline exceeded")
