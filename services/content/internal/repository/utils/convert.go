package utils

import "time"

func Stamp(value time.Time) time.Time {
	return value.UTC().Truncate(time.Millisecond)
}
