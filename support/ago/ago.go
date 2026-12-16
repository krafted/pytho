package ago

import (
	"fmt"
	"time"
)

var units = []struct {
	size  time.Duration
	long  string
	short string
}{
	{365 * 24 * time.Hour, "year", "y"},
	{30 * 24 * time.Hour, "month", "mo"},
	{7 * 24 * time.Hour, "week", "w"},
	{24 * time.Hour, "day", "d"},
	{time.Hour, "hour", "h"},
	{time.Minute, "minute", "m"},
	{time.Second, "second", "s"},
}

// Human formats like Carbon's diffForHumans, such as "5 minutes ago"...
func Human(t time.Time) string {
	n, unit := split(time.Since(t))
	if n != 1 {
		unit.long += "s"
	}

	return fmt.Sprintf("%d %s ago", n, unit.long)
}

// Short formats like Carbon's shortRelativeToNowDiffForHumans without " ago", such as "5m"...
func Short(t time.Time) string {
	n, unit := split(time.Since(t))

	return fmt.Sprintf("%d%s", n, unit.short)
}

func split(d time.Duration) (int64, struct {
	size  time.Duration
	long  string
	short string
}) {
	for _, unit := range units {
		if d >= unit.size {
			return int64(d / unit.size), unit
		}
	}

	return 1, units[len(units)-1]
}
