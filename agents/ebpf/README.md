# openlog eBPF profiler

Whole-host CPU profiling: every process on the machine, instrumented or not, sampled and exported as OTLP
profiles. It implements [ebpf-profiler.md](../../docs/contracts/ebpf-profiler.md) — that document is the
contract, this is its implementation.

**A separate component, not part of the infra agent.** The infra agent's sandbox forbids this work on
purpose: its systemd unit filters `bpf(2)` and `perf_event_open(2)`, carries only `CAP_DAC_READ_SEARCH` and
`CAP_SYS_PTRACE`, and the Kubernetes DaemonSet posture is published as a guarantee that it is not
privileged. An operator who never installs this keeps that posture exactly (D-148).

**Linux only**, and Linux-only in function rather than in compilation: every package here still builds and
vets on darwin and windows, with the sampler behind a build tag. A component that fails to compile where it
will never run makes the whole repository harder to work in.

## Status

It has run on a real host, as "Installing it" below tells. What exists and is tested:

- `internal/otlpprofiles` — aggregated stacks to an OTLP profiles payload, with the shared dictionary.
- `internal/attribute` — which service a sample is stored under: the infra agent's published discovery map
  where there is one, the binary's name where there is not, `kernel` for kernel threads.
- `internal/export` — posting to `/v1/profiles` with the license key, gzip, and retries bounded so a dead
  ingest delays the next profile instead of replacing it.
- `internal/aggregate` — one interval's raw samples grouped per service, with every limit the contract
  sets: 127 frames (the cut is marked), 20 000 stacks and 256 services, dropping the quietest rather than
  the busiest.
- `internal/config` — settings from the environment, refusing what it cannot honour rather than guessing:
  no license key, a sampling frequency outside 1..1000, an interval under a second.
- `internal/profiler` — the interval loop that ties those together: sample, group, convert, send. Every
  kernel-facing call is behind the `Sampler` interface, which is what keeps the loop testable on a machine
  that cannot run eBPF at all.
- `internal/version` and the command itself — `-version`, `-self-test` to say whether this machine can be
  sampled, and `-once` to print what would be stored before pointing it at an ingest.

- `internal/sampler` (the program, not the plumbing) — the BPF program is assembled by hand with
  `cilium/ebpf/asm` and its maps are declared beside it. None of that needs a kernel to construct, so it
  lives in an untagged file and the tests assert its shape here: both stacks interned, only known maps
  referenced, the key encoding matching the map spec byte for byte.

- `internal/sampler` (the Linux plumbing) — one perf event per CPU at the configured frequency, the
  program attached with `PERF_EVENT_IOC_SET_BPF`, and the maps drained and cleared each interval. The
  arithmetic over what the kernel wrote is untagged and tested here: summing a per-CPU counter across
  CPUs, and trimming the zero padding a fixed-width stack array leaves after the last frame.

The binary builds for linux/amd64, linux/arm64, darwin and windows. Off Linux, `sampler.New` refuses
rather than returning a sampler that produces nothing.

**The kernel-facing code has no CI.** It compiles for both Linux architectures and its pure parts are tested, but this repository has no privileged Linux
job and a development Mac cannot load BPF, so a change to it is only proven on a real host. That is where `New` either works or says exactly which capability or
`perf_event_paranoid` setting is in the way.

That shapes how the whole component is written: everything that does not touch the kernel sits behind an
interface and is tested where tests can run, and the kernel-facing part is kept small enough to read.
Where a claim here has not been executed, it says so rather than implying a green test.

- `internal/symbol` — naming an address: which file `/proc/<pid>/maps` has at that address, where in the
  file it lands (via the PT_LOAD headers, since symbols carry virtual addresses and maps give offsets),
  and what the symbol table calls it. A stripped binary answers `app+0x1010`, a vanished process answers
  the bare address; nothing is invented. Tested against an ELF built byte by byte in the test, because
  this repository carries no binary fixtures.

A fresh symbolizer is built for every window. Its caches are keyed by pid, and pids are reused — a cache
that outlived its window would name a new program's addresses after the symbols of whatever used to hold
that pid, which is wrong in a way that looks entirely plausible.

## Installing it

`packaging/systemd/openlog-ebpf-profiler.service` is the unit, and it is the whole reason this is a
separate component. It asks for `CAP_BPF`, `CAP_PERFMON`, `CAP_DAC_READ_SEARCH` and `CAP_SYS_PTRACE` —
not root — and it allows `bpf(2)` and `perf_event_open(2)` where the infra agent's unit filters them.
Copying that filter across would have shipped a profiler that starts and can never sample, which is the
failure this component is written to rule out.

`packaging/openlog-ebpf-profiler.env.example` is the configuration; it is environment only.

The release builds a .deb and an .rpm for linux/amd64 and linux/arm64, and `install.sh` installs it
alongside the agent by default:

```sh
curl -fsSL .../install.sh | sudo sh -s -- --license-key KEY --endpoint URL
curl -fsSL .../install.sh | sudo sh -s -- --license-key KEY --endpoint URL --no-ebpf-profiler   # without
```

It stays a separate package and a separate service because it holds capabilities the infra agent does
not, and the installer says on the way out what was granted. It is verified against the same signed
release manifest as the agent — size and SHA-256.

Once installed it needs no care: the infra agent on the host brings it to its own version with every update, and
goes back when a version does not run ([ebpf-profiler.md](../../docs/contracts/ebpf-profiler.md) §8). To switch it
off, `sudo systemctl disable --now openlog-ebpf-profiler`; it then stays off and at its version. The console shows
the version, and why it is behind when it is, on the page of the host. The unit starts
`/opt/openlog/ebpf-profiler/current/openlog-ebpf-profiler`; if you copy the tarball there by hand, make the link:
`ln -s . /opt/openlog/ebpf-profiler/current`.

Where it cannot run — not Linux, or the tarball install method — it is skipped with a reason and the
agent installs as usual. Naming it explicitly with `--with-ebpf-profiler` turns those same conditions
into errors instead: someone who asked for it by name is owed a failure, not a silent no-op.

**No Helm chart.** There is no DaemonSet for Kubernetes yet.

It first ran on 2026-09-22, on a
Debian host: nfpm builds the packages in every release, the unit was loaded by systemd, and the BPF
program passed the kernel verifier. The evidence for the last one is where the failure landed — New()
creates the maps, binds them and calls ebpf.NewProgram *before* opening perf events, and the host failed
at `perf event on cpu 0 … permission denied`, which is the step after the program loaded. That host's
`kernel.perf_event_paranoid` was 4 (a Debian/Ubuntu level above the mainline maximum of 2); with it
lowered the profiler sampled and its profiles reached the profiling screen.

What that first host also found, and what is fixed since: the symbol cache was unbounded and the process
was OOM-killed under the unit's MemoryMax (internal/symbol now has a per-file and a total budget), and a
failure an operator has to fix was retried every ten seconds forever (exit 78 and
RestartPreventExitStatus).

## No clang, no cgo

The BPF program is assembled with `cilium/ebpf/asm` rather than generated from C by `bpf2go`. This
repository ships six os/arch targets with `CGO_ENABLED=0`, and putting clang into that build to produce a
few dozen instructions is the wrong trade. The cost is that the program has to stay small.

## Development

```sh
go test ./...
go vet ./...
```
