# rbstat — agent guide

rbstat is a Go clone of the classic Linux `dstat` resource monitor. It reads
Linux `/proc` or native macOS APIs, diffs counters, and prints colorized aligned
columns matched against pcp-dstat. See `README.md` for usage and `SPEC.md` for the full design.

## Building and testing

The program supports Linux and macOS. On macOS, native collectors use cgo
with Mach, sysctl, IOKit and CoreFoundation; Xcode Command Line Tools are
required. No third-party Go modules are needed.

- Native macOS build: `CGO_ENABLED=1 go build -o rbstat .`
- Native tests (including real macOS API checks): `go test ./...`
- Linux cross-compile: `CGO_ENABLED=0 GOOS=linux GOARCH=amd64 go build -o /tmp/x .`
- Linux runtime checks: `scripts/mia.sh [args]` (syncs, builds, runs on tea).
  `BUILD_ONLY=1 scripts/mia.sh` to just compile.

Keep Linux parsers in `internal/collect/procfs.go`, `/proc` readers in
`read_other.go`, and macOS readers in `read_darwin.go`. macOS does not expose
CPU wait/steal states (shown as zero) or public system interrupt/context-switch
counters (the unsupported system group is omitted). See README for memory semantics.

## The reference: pcp-dstat on tea

`tea` (`ssh tea`) runs CentOS Stream 10 with Go at `/usr/local/go/bin` and the
reference `dstat` (pcp-dstat 7.1.5) at `/usr/bin/dstat`. The Python source is
readable there — the formatting/coloring logic is in `dchg`/`fchg`/`cprint`
(`sed -n '1140,1240p;1560,1700p' /usr/bin/dstat`). When changing rendering,
diff rbstat against dstat side by side, ideally concurrently:

```sh
ssh tea 'cd ~/rbstat; dstat -cdny --nocolor 1 6 >/tmp/d & ./rbstat -cdny 1 6 >/tmp/r & wait; paste /tmp/d /tmp/r'
```

Note rbstat's first row is the since-boot average (classic dstat), so align
rbstat line N+1 with dstat line N when comparing steady-state values.

## Deliberate differences from pcp-dstat

Do not "fix" these: since-boot first line (vs blank), `-cdngy` default with no
leading time column, and scrolling-only output (no in-place redraw).

## Demo screenshots

Capture README/demo screenshots with **rbterm** — full guide for agents:
<https://github.com/binRick/rbterm/blob/main/docs/cli-screenshots.md>
(`tools/rbterm-shot.py`, runs headless so it never shows on screen or eats
keystrokes). The README image (`docs/rbstat-demo.png`) was made this way.

For Linux screenshots, use the **cross-host recipe**: run the real binary
on a Linux host under `script` (so it colorizes), pull the bytes, then render
them through rbterm:

```sh
ssh tea 'script -qe -c "/path/to/rbstat 1 8" /tmp/rbstat.raw'
scp tea:/tmp/rbstat.raw /tmp/rbstat.raw
grep -av -e 'Script started' -e 'Script done' -e 'did not select' \
    /tmp/rbstat.raw > /tmp/rbstat-clean.raw
# from a checkout of binRick/rbterm (built):
tools/rbterm-shot.py --out docs/rbstat-demo.png --tui --cols 64 --rows 11 \
    --bg '#0a0c10' --cmd 'cat /tmp/rbstat-clean.raw'
```

## Maintain scc statistics

On any commit you make, regenerate the `## Code Statistics` section in
`README.md` (the block delimited by `<!-- scc-start -->` and
`<!-- scc-end -->`) using `scc --no-cocomo -f csv`. Stage the README
together with your other changes so the stats stay in sync with the code.
