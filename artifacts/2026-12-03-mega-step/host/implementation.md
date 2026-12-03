# Host profile for Mega hardware-STEP development

Started only after coordinator confirmed SECOND cleanup commit `0d1a86b`. This task changes the host identity profile, synthetic identity and release metadata; it does not implement OC pulse generation.

## Exact accepted profiles

|Firmware|Protocol|Board|Focus|
|---|---:|---|---|
|1.0.0|1|UNO|0|
|1.1.0|1|UNO|1|
|1.3.0|1|MEGA2560|1|

Never-deployed Mega1.2.0 and1.2.1 candidates are retired electrical profiles. Their literal BOOT frames are rejected before any outgoing command, including HELLO/PING. NewSimulator/NewMegaSimulator default to1.3.0; explicit Uno constructors remain available. INFO is still verified before heartbeat; unknown/mixed board/version/protocol/CAPS remain fail-closed. No USB path/serial/by-id guess is added.

Mount Service/mountctl constants and build metadata use1.3.0, WASD0.2.3. No protobuf/generated API, UI/input/controller behavior, lease/operation/stop semantics, hardware access or module dependency was changed. NTC/PWM remains reservation only; capabilities do not advertise implemented heaters or temperature features. Firmware owner confirmed existing CAPS, including hw_wdt0, remain unchanged.

## Local verification

- `tests.log`: focused serial and Mount acceptance (Mega/retired/identity/heartbeat/simulator/FOCUS) PASS.
- `race.log`: the same focused suites under `-race` PASS; Mount acceptance6.500s.
- `vet-mount.log`, `vet-wasd.log`: whole-module vet PASS (WASD with x11 build tag).
- `build-tests.json`: offline build and early `--version` checks PASS for all three binaries. Mount/mountctl use CGO0/linuxamd64v1; WASD uses CGO1/x11/linuxamd64v1. All builds used Go local, GOPROXY/GOSUMDB off, trimpath and readonly modules. No packages downloaded.

The canonical ignored `apps/mount-service/bin/mount-service` was explicitly rebuilt for existing standalone simulator test fixtures after cleanup removed generated binaries. CLI/GUI build-test outputs have distinct names to leave final release build ownership with the build agent. These are local build checks, not target ABI/deployment evidence.

- `standalone-sim-info.jsonl`, `standalone-sim-daemon.log`: built service1.3.0 in a private local runtime plus built CLI info returned SIMULATED=true, firmware1.3.0, boardMEGA2560, protocol1. Clean SIGTERM exit0 and temporary runtime cleanup verified. No actuator command was issued.

`wasd-sim-race.log`: after the tester restored both temporary diagnostic fixture files to their exact baseline bytes, the selected actual service1.3.0 → WASD simulator acceptance passed under race (9 subcases,13.732s). This includes scoped stops, finite completion/preemption, key-up before stop reply, late response cleanup and protection of a subsequent foreign FOCUS owner.

The separate pre-existing cached-telemetry issue remains unresolved: the tester's bounded three-run trace had2PASS/1FAIL, including a failed sample with age1331ms and no fresh read after the gate. It is not classified as fixture-only or fixed by this task. See [independent diagnostic trace](../testing/cachedtelemetry/trace-three-runs.log) and [fixture restoration proof](../testing/cachedtelemetry/restored.json). No full WASD/cache-telemetry green claim is made.

Production/profile/manifests are explicitly frozen after the above checks, with no planned further edits except actual findings. Canonical three-binary build ownership has been handed to Tycho; my prebuild/test output writes and simulator processes have completed. Go wire-model tests establish logical protocol/operation behavior, not real OC timing, exact physical pulse count, DIR/STEP electrical margins or firmware ISR safety. Those require firmware-owner AVR simulation and later separately authorized hardware tests.

No Git operation, SSH, physical Serial/device access, reset, flash, target copy or network settings change was performed.
