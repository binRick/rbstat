//go:build !darwin

package collect

import (
	"os"
	"strconv"
	"strings"
)

// ReadStat returns the cached /proc/stat for this tick.
func ReadStat() (Stat, error) {
	d, err := readProc("/proc/stat")
	if err != nil {
		return Stat{}, err
	}
	return ParseStat(d), nil
}

// ReadDiskstats returns the cached /proc/diskstats for this tick.
func ReadDiskstats() (DiskTotals, error) {
	d, err := readProc("/proc/diskstats")
	if err != nil {
		return DiskTotals{}, err
	}
	return ParseDiskstats(d), nil
}

// ReadNetDev returns the cached /proc/net/dev for this tick.
func ReadNetDev() (NetTotals, error) {
	d, err := readProc("/proc/net/dev")
	if err != nil {
		return NetTotals{}, err
	}
	return ParseNetDev(d), nil
}

// ReadMeminfo returns the cached /proc/meminfo (values in kB) for this tick.
func ReadMeminfo() (map[string]uint64, error) {
	d, err := readProc("/proc/meminfo")
	if err != nil {
		return nil, err
	}
	return ParseKV(d), nil
}

// ReadVmstat returns the cached /proc/vmstat for this tick.
func ReadVmstat() (map[string]uint64, error) {
	d, err := readProc("/proc/vmstat")
	if err != nil {
		return nil, err
	}
	return ParseKV(d), nil
}

// ReadLoadavg returns the current load averages.
func ReadLoadavg() ([3]float64, error) {
	d, err := readProc("/proc/loadavg")
	if err != nil {
		return [3]float64{}, err
	}
	return ParseLoadavg(d), nil
}

// ReadUptime returns the system uptime in seconds.
func ReadUptime() (float64, error) {
	d, err := os.ReadFile("/proc/uptime")
	if err != nil {
		return 0, err
	}
	f := strings.Fields(string(d))
	if len(f) == 0 {
		return 0, nil
	}
	v, _ := strconv.ParseFloat(f[0], 64)
	return v, nil
}

func ReadSystemStat() (Stat, error) { return ReadStat() }
