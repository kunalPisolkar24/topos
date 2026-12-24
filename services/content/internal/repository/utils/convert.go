package utils

import "time"

// Stamp truncates a timestamp to the precision bson stores datetimes at, so
// a timestamp the repository hands back matches the one it wrote.
func Stamp(value time.Time) time.Time {
	return value.UTC().Truncate(time.Millisecond)
}
