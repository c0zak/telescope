# Mega 1.3.0 environment and local host builds

**Canonical host builds and local ELF/safe-CLI audit PASS. Canonical firmware compile/static inspection also passed for the latest source-frozen draft; the default resource comparison passed on the corrected v3 model.** Kepler owns firmware/AVR milestone and emulator measurements; Cassini owns host/backend/manifests; Halley owns acceptance. Host builds were performed after Cassini explicit production/manifests freeze and root GO. No packages/dependencies were installed/downloaded, and no SSH/device/Git action occurred. NTC/heater PWM remain reserved by the task, not implemented here.

[Exact installed tool versions/paths and board mapping](environment.json). Arduino compile help captured locally in [arduino-compile-help.txt](arduino-compile-help.txt). Mega is ATmega2560, 16 MHz, 8192 B SRAM,253952 B application Flash. Existing core 1.8.8/CLI 1.6.0/compiler 7.3.0 are retained; make is absent, use the existing host wrapper.

Commands prepared for the owner-approved milestone, from `/home/codex/telescope`:

```sh
# Actual firmware version1.3.0 must already be set/frozen by Kepler.
.local-tools/arduino/bin/arduino-cli   --config-file .local-tools/arduino/arduino-cli.yaml compile   --fqbn arduino:avr:mega:cpu=atmega2560   --build-path /home/codex/telescope/firmware/.build/mega-step-1.3.0   --jobs 2 --warnings all firmware/EQ3Controller

MEGA_AVR_BIN=/home/codex/telescope/.local-tools/arduino/data/packages/arduino/tools/avr-gcc/7.3.0-atmel3.6.1-arduino7/bin
MEGA_STEP_ELF=/home/codex/telescope/firmware/.build/mega-step-1.3.0/EQ3Controller.ino.elf
"$MEGA_AVR_BIN/avr-size" -A "$MEGA_STEP_ELF"
"$MEGA_AVR_BIN/avr-size" -C --mcu=atmega2560 "$MEGA_STEP_ELF"
"$MEGA_AVR_BIN/avr-objdump" -h -t -d -S "$MEGA_STEP_ELF"
"$MEGA_AVR_BIN/avr-nm" --size-sort --print-size --radix=d "$MEGA_STEP_ELF"
sha256sum "$MEGA_STEP_ELF" firmware/.build/mega-step-1.3.0/EQ3Controller.ino.hex

# Host C++ suites, only at Kepler/Halley gate; do not duplicate owner runs.
./firmware/test.sh
./firmware/test.sh --sanitize
# Actual AVR execution only after Kepler updates/freezes the current harness:
# firmware/tests/avr/run-mega.sh "$MEGA_STEP_ELF" <owner-selected-output-prefix> <owner-case>
```

Stack diagnostics: preserve the optimized/LTO final ELF above for simulation and identity. If static `.su` reports are requested, use a **separate diagnostic build path**, append `-fno-lto -fstack-usage` through `compiler.cpp.extra_flags` and `compiler.c.extra_flags`, and `-fno-lto` through `compiler.c.elf.extra_flags`. These are GCC diagnostic flags, not a validated final-image build configuration; core/compiler flags and resulting sections must be checked by the owner. Static reports do not replace measured final-ELF ISR latency, nested stack watermark or cycle-budget evidence and do not establish physical WCET. The separate diagnostic commands/results are now recorded in firmware-stack-diagnostic-commands.json; they remain distinct from the final image.

Host Go build templates after Cassini confirms versions/source freeze (run in each module; do not generate/update manifests here):

```sh
# apps/mount-service
CGO_ENABLED=0 GOOS=linux GOARCH=amd64 GOAMD64=v1 go build -mod=readonly -trimpath -ldflags '-X main.version=<agreed-version>' -o bin/mount-service ./cmd/mount-service
CGO_ENABLED=0 GOOS=linux GOARCH=amd64 GOAMD64=v1 go build -mod=readonly -trimpath -ldflags '-X main.version=<agreed-version>' -o bin/mountctl ./cmd/mountctl
# apps/wasd (existing native X11 dependencies; dynamic CGO executable)
CGO_ENABLED=1 GOOS=linux GOARCH=amd64 GOAMD64=v1 go build -mod=readonly -tags x11 -trimpath -ldflags '-X main.version=<agreed-version>' -o bin/wasd ./cmd/wasd
```

Offline `go list -m all` returned1 in each module because some complete-graph module metadata was missing with GOPROXY=off. These results are preserved in offline-*-modules.txt and are **not actual compile failures**. Root explicitly stopped further graph auditing: focused builds/tests should reveal concrete missing requirements. No dependency download followed that probe; the later owner-approved canonical host builds succeeded offline. Process-scoped offline flags did not change machine networking or persistent Go configuration.

## Actual canonical host outputs

[Build manifest with exact commands/env/identities](binaries.json); [ELF/ABI/CLI audit](abi.json).45 production inputs were hashed before/after, unchanged. All builds used Go 1.24.4, `-mod=readonly -buildvcs=false -trimpath`, linux/amd64/v1, and process-local GOPROXY=off/GOSUMDB=off/GOTOOLCHAIN=local. No Git invocation or persistent Go/network setting change.

| Binary | Version | Bytes | SHA256 |
|---|---|---:|---|
| mount-service | 1.3.0 | 15978598 | 625bb8afa5fb34a7849684abf7df3ddef66edd952544d811523f94ca89a410b3 |
| mountctl | 1.3.0 | 15514188 | 45aea41942492ce780ac5ef1859905421a2cce3d6bc852f3929951d971d473ea |
| wasd | 0.2.3 | 38201576 | 10020ca97e0264f93a9c7d9b27c3d0aa9eb709866d30874ebe925aa2d8764fe0 |

Mount/mountctl: CGO0, no PT_INTERP or DT_NEEDED, no GLIBC symbol requirement. WASD: CGO1/X11, direct DT_NEEDED `libGL.so.1`, `libm.so.6`, `libc.so.6`; maximum required GLIBC 2.38, no direct GLIBCXX/CXXABI requirement. All 114 UND symbol rows and direct SONAMEs match the preserved 1b3bd293 baseline. Local ldd resolves dependencies. Historical jumper glibc 2.39 exceeds this symbol floor, but no current target execution/library/GUI compatibility was tested.

Each canonical binary returned 0 for --help and --version with DISPLAY/WAYLAND_DISPLAY removed and private XDG config/cache/runtime directories; version outputs are exactly mount-service 1.3.0, mountctl 1.3.0, eq3-wasd 0.2.3. Entrypoint flag-return branches were statically inspected before execution. No normal daemon/client launch, GUI window, RPC, serial open or firmware build.

This is a local WIP build result, not a global project release or hardware acceptance. The previously unclassified cachedtelemetry failure and firmware resource/timing gates are not resolved by these builds. Cassini's separate ignored `*-build-test` outputs remain untouched.

## Current firmware static inspection

[Canonical firmware identities/command/source binding](firmware-binaries.json); [size and stack diagnostics](firmware-resources.json). Current ELF SHA256 `0843ef2dc3a31c17cf8766f4722a54d8235c7ee96da1e78814ecac52b625b980`, HEX SHA256 `f3a0ac42a8f9fadb5b43fb6973ebe0f178b3abc2bbaf89762c17f2eae0dffdc6`. Both match Kepler's latest draft byte-for-byte; canonical build uses a separate output directory. All 11 production firmware inputs remained unchanged during compile. Earlier 239382c2, 7e720dfe and 3e1fa8ee drafts are superseded; their inspection records and ignored build directories remain preserved.

| Firmware | Flash text+data | Static SRAM data+BSS |
|---|---:|---:|
| Preserved 1.2.1 baseline b7001c36 | 30792 B | 1260 B |
| Current 1.3.0 image 0843ef2d | 33014 B | 1286 B |
| Difference | +2222 B | +26 B |

The compile emitted four unused-parameter warnings in Arduino core new.cpp, no product-source warnings. Static SRAM leaves 6906 B for runtime use; that is linker arithmetic, not an observed minimum stack gap. Side non-LTO stack diagnostics cover 5 translation units/94 reported frames; the largest reported single-function frame is 124 B (dynamic,bounded). This is not a final-LTO call-chain peak or runtime stack result.

Halley owns functional/ceiling acceptance. This build task executed only the accepted default CPU comparison on the same v3 model for both ELFs; see cpu-summary.md. IRQ occupancy increased by 4.9212 percentage points, not a CPU improvement. No hardware/global-release acceptance is claimed.

Final corrected-model resource comparison: [cpu-summary.md](cpu-summary.md). Old two-patch data remains historical under cpu-historical-two-patch/. Host binaries remain unchanged.
