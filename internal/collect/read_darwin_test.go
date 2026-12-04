//go:build darwin && cgo

package collect

import (
	"testing"
	"time"
)

// Exercise the real native APIs: parser-only tests cannot detect a bad Mach
// count, IOKit property name, or routing-message layout.
func TestDarwinNativeSources(t *testing.T) {
	BeginTick()
	st, err := ReadStat()
	if err != nil {
		t.Fatal(err)
	}
	if st.CPU[0]+st.CPU[1]+st.CPU[2]+st.CPU[3] == 0 {
		t.Fatal("empty CPU counters")
	}
	if st.CPU[4] != 0 || st.CPU[7] != 0 {
		t.Fatal("unsupported CPU counters should be zero")
	}
	if _, err := ReadSystemStat(); err == nil {
		t.Fatal("unsupported system counters must report an error")
	}
	mem, err := ReadMeminfo()
	if err != nil {
		t.Fatal(err)
	}
	if mem["MemTotal"] == 0 || mem["MemFree"]+mem["Cached"] > mem["MemTotal"] {
		t.Fatalf("invalid memory statistics: %v", mem)
	}
	if mem["SwapFree"] > mem["SwapTotal"] {
		t.Fatalf("invalid swap statistics: %v", mem)
	}
	if _, err := ReadVmstat(); err != nil {
		t.Fatal(err)
	}
	disk, err := ReadDiskstats()
	if err != nil {
		t.Fatal(err)
	}
	if disk.ReadsDone == 0 || disk.SectorsRead == 0 {
		t.Fatalf("empty disk counters: %+v", disk)
	}
	if _, err := ReadNetDev(); err != nil {
		t.Fatal(err)
	}
	load, err := ReadLoadavg()
	if err != nil {
		t.Fatal(err)
	}
	for _, v := range load {
		if v < 0 {
			t.Fatalf("negative load: %v", load)
		}
	}
	up, err := ReadUptime()
	if err != nil || up <= 0 {
		t.Fatalf("uptime %v: %v", up, err)
	}
}

func TestDarwinTickCache(t *testing.T) {
	BeginTick()
	first, err := ReadStat()
	if err != nil {
		t.Fatal(err)
	}
	second, err := ReadStat()
	if err != nil || first != second {
		t.Fatalf("CPU sample changed within one tick: %+v, %+v: %v", first, second, err)
	}
	time.Sleep(30 * time.Millisecond)
	BeginTick()
	next, err := ReadStat()
	if err != nil {
		t.Fatal(err)
	}
	if next == first {
		t.Fatal("CPU sample did not refresh on the next tick")
	}
	for i := 0; i < 4; i++ {
		if next.CPU[i] < first.CPU[i] {
			t.Fatalf("CPU counter %d decreased", i)
		}
	}
}
