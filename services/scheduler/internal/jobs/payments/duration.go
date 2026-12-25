package payments

import (
	"fmt"
	"strconv"
	"strings"
	"time"
)

// protoDuration renders a duration in protojson's canonical form.
func protoDuration(d time.Duration) string {
	if d <= 0 {
		return "0s"
	}
	seconds := d / time.Second
	nanos := d % time.Second
	if nanos == 0 {
		return strconv.FormatInt(int64(seconds), 10) + "s"
	}
	fraction := strings.TrimRight(fmt.Sprintf("%09d", nanos), "0")
	return strconv.FormatInt(int64(seconds), 10) + "." + fraction + "s"
}
