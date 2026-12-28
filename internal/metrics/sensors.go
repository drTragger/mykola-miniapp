package metrics

import (
	"os"
	"path/filepath"
	"strconv"
	"strings"
	"time"

	"github.com/shirou/gopsutil/v4/disk"
)

const (
	// Written by the root helper mykola-hoststats: USB disks report their
	// temperature only through SMART, which needs root.
	diskTemperatureDir    = "/run/mykola-hoststats"
	diskTemperatureMaxAge = 10 * time.Minute

	throttledPath = "/sys/devices/platform/soc/soc:firmware/get_throttled"
)

// watchedDisks are the mount points of the overview tab, in display order.
var watchedDisks = []struct{ mountpoint, name string }{
	{"/", "System SSD"},
	{"/data", "Media SSD"},
}

func collectDisks() []Disk {
	partitions, err := disk.Partitions(false)
	if err != nil {
		return []Disk{}
	}
	byMountpoint := make(map[string]disk.PartitionStat, len(partitions))
	for _, p := range partitions {
		if strings.HasPrefix(p.Device, "/dev/") {
			byMountpoint[p.Mountpoint] = p
		}
	}

	disks := []Disk{}
	for _, w := range watchedDisks {
		p, ok := byMountpoint[w.mountpoint]
		if !ok {
			continue
		}
		usage, err := disk.Usage(w.mountpoint)
		if err != nil {
			continue
		}
		name := parentDisk("/sys/class/block", filepath.Base(p.Device))
		disks = append(disks, Disk{
			Name:               w.name,
			Device:             "/dev/" + name,
			Mountpoint:         w.mountpoint,
			Fstype:             p.Fstype,
			UsedBytes:          usage.Used,
			TotalBytes:         usage.Total,
			FreeBytes:          usage.Free,
			UsagePercent:       usage.UsedPercent,
			TemperatureCelsius: diskTemperature(name),
		})
	}
	return disks
}

// parentDisk maps a partition to its disk: sda1 to sda, nvme0n1p2 to nvme0n1.
func parentDisk(sysBlock, name string) string {
	if _, err := os.Stat(filepath.Join(sysBlock, name, "partition")); err != nil {
		return name
	}
	path, err := filepath.EvalSymlinks(filepath.Join(sysBlock, name))
	if err != nil {
		return name
	}
	return filepath.Base(filepath.Dir(path))
}

func diskTemperature(name string) float64 {
	// The kernel publishes NVMe sensors itself.
	if sensors, _ := filepath.Glob("/sys/class/block/" + name + "/device/hwmon*/temp1_input"); len(sensors) > 0 {
		return readNumber(sensors[0]) / 1000
	}
	path := filepath.Join(diskTemperatureDir, name+".temp")
	if info, err := os.Stat(path); err != nil || time.Since(info.ModTime()) > diskTemperatureMaxAge {
		return 0
	}
	return readNumber(path)
}

func cpuTemperature() float64 {
	return readNumber("/sys/class/thermal/thermal_zone0/temp") / 1000
}

func cpuThrottled() bool {
	raw, err := os.ReadFile(throttledPath)
	if err != nil {
		return false
	}
	return throttledNow(string(raw))
}

// throttledNow checks the "right now" bits; the higher ones only say it happened since boot.
func throttledNow(raw string) bool {
	value, err := strconv.ParseUint(strings.TrimPrefix(strings.TrimSpace(raw), "0x"), 16, 64)
	return err == nil && value&0xF != 0
}

// readNumber returns 0 when the file cannot be read, which the page shows as "no data".
func readNumber(path string) float64 {
	raw, err := os.ReadFile(path)
	if err != nil {
		return 0
	}
	value, err := strconv.ParseFloat(strings.TrimSpace(string(raw)), 64)
	if err != nil {
		return 0
	}
	return value
}
