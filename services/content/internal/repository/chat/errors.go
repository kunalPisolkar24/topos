package chat

import "errors"

var errConcurrentWrite = errors.New("repository: save analysis message: concurrent write did not settle")
