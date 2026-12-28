package sysutil

import (
	"fmt"
	"time"
)

func HumanBytes(v uint64) string {
	if v < 1024 {
		return fmt.Sprintf("%d B", v)
	}
	units := []string{"KiB", "MiB", "GiB", "TiB", "PiB", "EiB"}
	value, unit := float64(v)/1024, 0
	for value >= 1024 {
		value /= 1024
		unit++
	}
	return fmt.Sprintf("%.2f %s", value, units[unit])
}

func HumanDuration(d time.Duration) string {
	switch {
	case d < 0:
		return "н/д"
	case d < time.Minute:
		return fmt.Sprintf("%dс", int(d.Seconds()))
	case d < time.Hour:
		return fmt.Sprintf("%dхв", int(d.Minutes()))
	case d < 24*time.Hour:
		return fmt.Sprintf("%dг %dхв", int(d.Hours()), int(d.Minutes())%60)
	default:
		return fmt.Sprintf("%dд %dг", int(d.Hours())/24, int(d.Hours())%24)
	}
}
