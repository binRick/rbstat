//go:build darwin && cgo

package collect

/*
#cgo LDFLAGS: -framework IOKit -framework CoreFoundation
#include <mach/mach.h>
#include <sys/sysctl.h>
#include <sys/time.h>
#include <net/if.h>
#include <net/route.h>
#include <stdlib.h>
#include <string.h>
#include <IOKit/IOKitLib.h>
#include <CoreFoundation/CoreFoundation.h>

static int rb_cpu(uint64_t *out) {
    processor_info_array_t info;
    mach_msg_type_number_t count;
    natural_t cpus;
    mach_port_t host = mach_host_self();
    kern_return_t result = host_processor_info(host, PROCESSOR_CPU_LOAD_INFO, &cpus, &info, &count);
    mach_port_deallocate(mach_task_self(), host);
    if (result != KERN_SUCCESS) return -1;
    for (natural_t i = 0; i < cpus; i++) {
        out[0] += (uint32_t)info[i * CPU_STATE_MAX + CPU_STATE_USER];
        out[1] += (uint32_t)info[i * CPU_STATE_MAX + CPU_STATE_NICE];
        out[2] += (uint32_t)info[i * CPU_STATE_MAX + CPU_STATE_SYSTEM];
        out[3] += (uint32_t)info[i * CPU_STATE_MAX + CPU_STATE_IDLE];
    }
    vm_deallocate(mach_task_self(), (vm_address_t)info, count * sizeof(integer_t));
    return 0;
}

static int rb_vm(uint64_t *out) {
    vm_statistics64_data_t vm;
    mach_msg_type_number_t count = HOST_VM_INFO64_COUNT;
    mach_port_t host = mach_host_self();
    vm_size_t page;
    kern_return_t a = host_page_size(host, &page);
    kern_return_t b = host_statistics64(host, HOST_VM_INFO64, (host_info64_t)&vm, &count);
    mach_port_deallocate(mach_task_self(), host);
    if (a != KERN_SUCCESS || b != KERN_SUCCESS) return -1;
    uint64_t total;
    size_t size = sizeof(total);
    if (sysctlbyname("hw.memsize", &total, &size, NULL, 0)) return -1;
    struct xsw_usage swap;
    size = sizeof(swap);
    if (sysctlbyname("vm.swapusage", &swap, &size, NULL, 0)) return -1;
    out[0] = total / 1024;
    // Speculative pages are included in free_count by HOST_VM_INFO64.
    out[1] = (uint64_t)vm.free_count * page / 1024;
    out[2] = (uint64_t)vm.external_page_count * page / 1024;
    out[3] = swap.xsu_total / 1024;
    out[4] = swap.xsu_avail / 1024;
    out[5] = vm.swapins;
    out[6] = vm.swapouts;
    return 0;
}

static uint64_t rb_number(CFDictionaryRef dict, CFStringRef key) {
    CFTypeRef value = CFDictionaryGetValue(dict, key);
    int64_t number = 0;
    if (value && CFGetTypeID(value) == CFNumberGetTypeID())
        CFNumberGetValue((CFNumberRef)value, kCFNumberSInt64Type, &number);
    return number > 0 ? (uint64_t)number : 0;
}

static int rb_disk(uint64_t *out) {
    io_iterator_t iter;
    if (IOServiceGetMatchingServices(kIOMainPortDefault,
        IOServiceMatching("IOBlockStorageDriver"), &iter) != KERN_SUCCESS) return -1;
    io_object_t drive;
    int found = 0;
    while ((drive = IOIteratorNext(iter))) {
        CFTypeRef stats = IORegistryEntryCreateCFProperty(drive, CFSTR("Statistics"), kCFAllocatorDefault, 0);
        if (stats && CFGetTypeID(stats) == CFDictionaryGetTypeID()) {
            found = 1;
            out[0] += rb_number((CFDictionaryRef)stats, CFSTR("Bytes (Read)"));
            out[1] += rb_number((CFDictionaryRef)stats, CFSTR("Bytes (Write)"));
            out[2] += rb_number((CFDictionaryRef)stats, CFSTR("Operations (Read)"));
            out[3] += rb_number((CFDictionaryRef)stats, CFSTR("Operations (Write)"));
        }
        if (stats) CFRelease(stats);
        IOObjectRelease(drive);
    }
    IOObjectRelease(iter);
    return found ? 0 : -1;
}

static int rb_net(uint64_t *out) {
    int mib[] = { CTL_NET, PF_ROUTE, 0, 0, NET_RT_IFLIST2, 0 };
    size_t size = 0;
    if (sysctl(mib, 6, NULL, &size, NULL, 0)) return -1;
    char *buf = malloc(size);
    if (!buf) return -1;
    if (sysctl(mib, 6, buf, &size, NULL, 0)) { free(buf); return -1; }
    for (size_t pos = 0; pos + sizeof(struct if_msghdr) <= size;) {
        struct if_msghdr *msg = (struct if_msghdr *)(buf + pos);
        if (!msg->ifm_msglen || msg->ifm_msglen > size - pos) { free(buf); return -1; }
        if (msg->ifm_type == RTM_IFINFO2 && msg->ifm_msglen >= sizeof(struct if_msghdr2)) {
            struct if_msghdr2 *m = (struct if_msghdr2 *)msg;
            if (!(m->ifm_flags & IFF_LOOPBACK)) {
                out[0] += m->ifm_data.ifi_ibytes;
                out[1] += m->ifm_data.ifi_obytes;
            }
        }
        pos += msg->ifm_msglen;
    }
    free(buf);
    return 0;
}

static int rb_load(double *out) { return getloadavg(out, 3) == 3 ? 0 : -1; }
static double rb_uptime(void) {
    struct timeval boot, now;
    size_t size = sizeof(boot);
    if (sysctlbyname("kern.boottime", &boot, &size, NULL, 0) || gettimeofday(&now, NULL)) return -1;
    return (double)(now.tv_sec - boot.tv_sec) + (now.tv_usec - boot.tv_usec) / 1000000.0;
}
*/
import "C"

import "errors"

// Each native source is read at most once per tick, including sources shared by
// CPU/system, disk/IOPS, and memory/swap/paging collectors.
type nativeSample struct {
	gen    uint64
	valid  bool
	values [8]C.uint64_t
	err    error
}

func (s *nativeSample) read(fn func(*C.uint64_t) C.int) ([8]C.uint64_t, error) {
	if !s.valid || s.gen != tickGen {
		s.values = [8]C.uint64_t{}
		s.err = nil
		if fn(&s.values[0]) != 0 {
			s.err = errors.New("macOS system statistics unavailable")
		}
		s.gen, s.valid = tickGen, true
	}
	return s.values, s.err
}

var cpuSample, vmSample, diskSample, netSample nativeSample

func ReadStat() (Stat, error) {
	v, err := cpuSample.read(func(p *C.uint64_t) C.int { return C.rb_cpu(p) })
	var st Stat
	for i := 0; i < 4; i++ {
		st.CPU[i] = uint64(v[i])
	}
	return st, err
}

// macOS has no public system-wide interrupt/context-switch counters.
func ReadSystemStat() (Stat, error) {
	return Stat{}, errors.New("system interrupt/context-switch counters unavailable on macOS")
}

func readVM() ([8]C.uint64_t, error) {
	return vmSample.read(func(p *C.uint64_t) C.int { return C.rb_vm(p) })
}

func ReadMeminfo() (map[string]uint64, error) {
	v, err := readVM()
	return map[string]uint64{"MemTotal": uint64(v[0]), "MemFree": uint64(v[1]),
		"Cached": uint64(v[2]), "SwapTotal": uint64(v[3]), "SwapFree": uint64(v[4])}, err
}

func ReadVmstat() (map[string]uint64, error) {
	v, err := readVM()
	return map[string]uint64{"pswpin": uint64(v[5]), "pswpout": uint64(v[6])}, err
}

func ReadDiskstats() (DiskTotals, error) {
	v, err := diskSample.read(func(p *C.uint64_t) C.int { return C.rb_disk(p) })
	return DiskTotals{SectorsRead: uint64(v[0]) / sectorSize, SectorsWritten: uint64(v[1]) / sectorSize,
		ReadsDone: uint64(v[2]), WritesDone: uint64(v[3])}, err
}

func ReadNetDev() (NetTotals, error) {
	v, err := netSample.read(func(p *C.uint64_t) C.int { return C.rb_net(p) })
	return NetTotals{RecvBytes: uint64(v[0]), SendBytes: uint64(v[1])}, err
}

func ReadLoadavg() ([3]float64, error) {
	var v [3]C.double
	if C.rb_load(&v[0]) != 0 {
		return [3]float64{}, errors.New("macOS load averages unavailable")
	}
	return [3]float64{float64(v[0]), float64(v[1]), float64(v[2])}, nil
}

func ReadUptime() (float64, error) {
	up := float64(C.rb_uptime())
	if up < 0 {
		return 0, errors.New("macOS boot time unavailable")
	}
	return up, nil
}
