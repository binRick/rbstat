# rbstat

A Go clone of the classic Linux [`dstat`](http://dag.wieers.com/home-made/dstat/)
resource-utilization CLI for **Linux and macOS**. It samples system counters
at a fixed interval, diffs the counters, and prints colorized, dash-padded,
fixed-width columns that line up
with — and are colored like — real `dstat`.

![rbstat — live resource monitor](docs/rbstat.gif)

```
----total-usage---- -dsk/total- -net/total- ---paging-- ---system--
usr sys idl wai stl| read  writ| recv  send|  in   out | int   csw
  2   2  97   0   0|  64k  122k|  56k  496k|  64k  122k|1766  2910
  1   1  98   0   0|   0     0 | 132B  674B|   0     0 |1331  2129
```

Single binary, no third-party Go dependencies. Linux builds are static; macOS
builds use the system Mach, IOKit, and CoreFoundation APIs through cgo.

## Install

Prebuilt artifacts are attached to each [GitHub release](https://github.com/binRick/rbstat/releases).

**Homebrew (macOS and Linux):**

```sh
brew install binrick/tap/rbstat
rbstat -cdnml 1 5
```

**macOS binary (macOS 12+, Apple Silicon or Intel):**

```sh
# Apple Silicon; use darwin-amd64 for an Intel Mac
curl -L -o rbstat https://github.com/binRick/rbstat/releases/download/v0.2.0/rbstat-0.2.0-darwin-arm64
chmod +x rbstat
./rbstat 1 5
```

**RPM (RHEL/CentOS/Rocky/Alma 9 & 10):**

```sh
# el10, x86_64 (use the el9 / aarch64 asset to match your system)
sudo rpm -Uvh https://github.com/binRick/rbstat/releases/latest/download/rbstat-0.2.0-1.el10.x86_64.rpm
```

**Static binary (no dependencies):** download the asset matching your arch
(`amd64`, `arm64`, `386`, `arm`, `ppc64le`, `s390x`, `riscv64`), e.g.

```sh
curl -L -o rbstat https://github.com/binRick/rbstat/releases/latest/download/rbstat-0.2.0-linux-amd64
chmod +x rbstat && ./rbstat
```

`SHA256SUMS` is attached for verification.

## Build

```sh
go build -o rbstat .
```

Requires Go 1.22+. On macOS, install the Xcode Command Line Tools
(`xcode-select --install`) and build with cgo enabled (the default on a Mac):

```sh
CGO_ENABLED=1 go build -o rbstat .
./rbstat -cdnml 1 5
```

Linux reads `/proc` and cross-compiles from any host with
`CGO_ENABLED=0 GOOS=linux`. Prebuilt macOS binaries support Apple Silicon
and Intel and require macOS 12 or later. Build binaries with
`scripts/build-binaries.sh [VERSION] [darwin|linux]`; macOS builds require a
Mac. Build Linux RPMs with `scripts/build-rpms.sh [VERSION]` (el9/el10 via
containers), after building the Linux binaries.

## Usage

```
rbstat [-cdngymslrt] [options] [delay [count]]
```

`delay` is the seconds between updates (default `1`) and `count` the number of
updates (default `0` = forever). With no stat flags it uses `-cdngy`, just like
dstat.

### Stat flags

| Flag | Long | Group | Columns |
|------|------|-------|---------|
| `-c` | `--cpu`  | total usage  | usr sys idl wai stl |
| `-d` | `--disk` | dsk/total    | read writ (bytes/s) |
| `-n` | `--net`  | net/total    | recv send (bytes/s) |
| `-g` | `--page` | paging       | in out |
| `-y` | `--sys`  | system       | int csw |
| `-m` | `--mem`  | memory usage | used free buf cach |
| `-s` | `--swap` | swap         | used free |
| `-l` | `--load` | load avg     | 1m 5m 15m |
| `-t` | `--time` | time         | current time |
| `-r` | `--io`   | io/total     | read writ (IOPS) |
| `-a` | `--all`  | — | shorthand for `-cdngy` |

Short flags cluster, so `rbstat -cdn 1 5` selects cpu, disk and net, updating
every second five times. Selecting a different set — `rbstat -cml` (cpu, memory,
load):

![rbstat -cml — cpu, memory and load columns](docs/rbstat-mem.png)

Network activity:

![rbstat network activity](docs/rbstat-net-demo.gif)

### Options

| Flag | Effect |
|------|--------|
| `--nocolor`   | disable ANSI colors (also auto-disabled when stdout is not a terminal) |
| `--noheaders` | print the header once, never repeat it |
| `--noupdate`  | accepted for compatibility (rbstat is always scrolling) |
| `--list`      | list available stats |
| `--version`   | print the version |
| `-h`, `--help`| show help |

## macOS metrics

Supported stat groups retain the same column layout. CPU counters come from Mach;
memory, swap, paging, load, and uptime use Mach/sysctl; disk throughput and IOPS
use IOKit; network bytes use 64-bit routing-interface counters (excluding
loopback). Collection needs no root privileges or external commands. Terminal
colors and repeated headers work on macOS too.

Some metrics differ from Linux:

- CPU `wai` and `stl` are zero because macOS does not report those CPU states.
- The unsupported system `int`/`csw` group is omitted, including when `-y`
  is part of a flag cluster. The macOS default and `-a` use `-cdng`. Selecting
  only `-y` reports that no supported stats were selected.
- Memory `free` is Mach free memory, `cach` is file-backed pages, and `used`
  is total minus free and cache (including wired and compressed memory).
  `buf` is zero; macOS does not provide a separate Linux-style buffer gauge.
- Paging reports swap pages in/out per second, using the native page size.
- Disk totals aggregate IOBlockStorageDriver devices rather than Linux whole
  disk names. Network totals can include virtual interfaces and tunnel traffic.

## Fidelity to dstat

rbstat is matched column-for-column against the `dstat` (pcp-dstat 7.1.5)
shipped on CentOS Stream 10: the dash-padded group bars, the `|` separators,
the `dchg`/`fchg` number formatting (base-1024 bytes with `B/k/M/G…` suffixes),
and the magnitude-based ANSI color buckets are reproduced exactly. `used`
memory uses the procps/`free` formula (`MemTotal − MemFree − Buffers − Cached −
SReclaimable + Shmem`) and matches dstat to the kilobyte.

A few intentional differences from the installed pcp-dstat:

- **First line** shows the average since boot (classic dstat / `vmstat`
  behavior) instead of a blank row.
- **Default set** is `-cdngy` with no leading time column.
- **Scrolling only** — no in-place line redraw.

## Architecture

```
main.go        wire CLI -> engine
cli.go         argument parser (clustered short flags, [delay [count]])
engine.go      sample loop, since-boot priming, tty detection, signals
internal/
  collect/     Collector interface, rate diffing, Linux /proc and macOS APIs
  collectors/  one file per stat group (cpu, disk, net, page, sys, ...)
  format/      str.center dash padding + dchg/fchg number fitting
  color/       ANSI theme and the value-coloring rule
  render/      two-row header, data rows, separators, header cadence
```

Each stat group implements `collect.Collector`. Rate groups embed
`collect.RateBase`, which centralizes counter diffing over the measured
wall-clock interval; gauge groups (memory, swap, load) return instantaneous
values. See [`SPEC.md`](SPEC.md) for the full design.

## Code statistics

<!-- scc-start -->
## Code Statistics

| Language | Files | Lines | Blanks | Comments | Code | Complexity |
|---|---|---|---|---|---|---|
| Go | 34 | 2,212 | 240 | 309 | 1,663 | 359 |
| Markdown | 3 | 737 | 165 | 0 | 572 | 0 |
| Shell | 3 | 101 | 9 | 22 | 70 | 14 |
| JSON | 1 | 7 | 0 | 0 | 7 | 0 |
| **Total** | **41** | **3,057** | **414** | **331** | **2,312** | **373** |

- **Estimated Cost to Develop (organic):** $65,130
- **Estimated Schedule Effort (organic):** 4.87 months
- **Estimated People Required (organic):** 1.19
- **Processed:** 105,762 bytes (0.106 megabytes)

*Generated with [scc](https://github.com/boyter/scc) on 2026-12-04*
<!-- scc-end -->

## License

MIT
