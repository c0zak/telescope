# Mega2560 independent Go validation

Owner: Halley. Final Go/profile/cross-layer acceptance: **PASS**, 2026-12-02. Kepler has published final firmware/HAL/actual-Mega-ELF evidence reporting20/20 SIM cases and current resource/timing observations in [implementation-kepler.md](implementation-kepler.md). Those are his owner results, not tests run by this Go validator or inferences from Go simulation. All execution here was LOCAL/SYNTHETIC.

## Final checks

Performed once after explicit Go source/manifests freeze, sequentially in both modules. Environment: `GOTOOLCHAIN=local GOPROXY=off GOWORK=off GOSUMDB=off`. Ordinary tests used `go test -tags x11 -mod=readonly -count=1 -v -timeout=120s ./...`; race added `-race` and timeout180s; vet used `go vet -tags x11 -mod=readonly ./...`.

| Module | Check | Result / wall time | Evidence |
|---|---|---|---|
| Mount Service | tests | PASS, exit0 / 7.869s | [tests](raw/validation-final-mount-service-tests.log) |
| Mount Service | race | PASS, exit0 / 10.040s | [race](raw/validation-final-mount-service-race.log) |
| Mount Service | vet | PASS, exit0 / 0.294s | [vet](raw/validation-final-mount-service-vet.log) |
| WASD | tests | PASS, exit0 / 24.780s | [tests](raw/validation-final-wasd-tests.log) |
| WASD | race | PASS, exit0 / 27.690s | [race](raw/validation-final-wasd-race.log) |
| WASD | vet | PASS, exit0 / 0.322s | [vet](raw/validation-final-wasd-vet.log) |

Mount acceptance contains43 top-level tests, including4 new Mega tests; WASD acceptance contains25. All nine current-source private-service cross-layer subcases ran with exact Mega identity checked before mutations. Only optional screenshot export skipped because no destination was supplied; no acceptance/simulator case skipped.

[Manifest](raw/validation-source-manifest.json) records85 Go/protobuf/test/config inputs; aggregate path/hash digest `e848eec4e9026eae4c0e072e7a4c899dbeeb1a4f4e45ff8b98609b1fd0a8000e`. [Consistency](raw/validation-source-consistency.json) confirms all remained unchanged. Independently evolving firmware/harness files and mutable product binaries are deliberately excluded; their owners maintain separate manifests.

## Independent profile and wire evidence

[First targeted Mount run](raw/validation-mount-first.log), exit0,2.010s, uses public production adapters and a real private Unix gRPC service/controller. It verifies:

| Constructor/profile | Expected verified identity | Focus |
|---|---|---|
| `NewSimulator()` and `NewMegaSimulator()` | fw1.2.0 / boardMEGA2560 / proto1 | available |
| `NewUnoFocusSimulator()` | fw1.1.0 / boardUNO / proto1 | available |
| `NewLegacySimulator()` | fw1.0.0 / boardUNO / proto1 | unavailable |

Every profile starts unarmed, with axes disabled/coils unenergized and logical RA/DEC disabled bitfield36. Startup does not issue executive, limit or Focus-policy writes across the controller/adapter boundary. Explicit ARM and mount tracking then work; profiles supporting Focus complete an exact one-halfstep finite operation. The logical36 assertion is wire/status evidence, not a check of physical Mega PORT registers.

A separate startup-only wire decorator around the existing synthetic byte MCU changes response identity text without implementing another motor model. Seven cases reject Mega firmware on UNO, MEGA1280, NANO and case-mismatched `mega2560`, Uno firmware on MEGA2560, mixed BOOT/HELLO versions, and mixed HELLO/INFO versions. They never become Ready and produce no traffic beyond HELLO/INFO—no heartbeat, configuration or actuator command.

With a valid legacy INFO terminal response withheld for70ms (multiple heartbeat intervals), no PING occurs and the adapter is not Ready. Releasing the complete verified response permits normal heartbeat and Ready. An unknown BOOT version9.9.9 produces zero wire commands. BOOT/HELLO carry exact protocol/firmware fields; board is verified in INFO, not invented as a new BOOT/HELLO field.

## Actual current-Mega cross-layer execution

[First targeted WASD run](raw/validation-wasd-first.log), exit0,12.356s, and both final module runs execute the existing nine-case private-service integration fixture. A coordinator-approved narrow helper addition now requires actual Info `board=MEGA2560`, `firmware=1.2.0`, `protocol=1`, `simulated=true` **before any mutation**.

The fixture builds a test-only current-source CGO0 Mount binary once in private temporary storage using offline/read-only resolution. Every child invocation is explicitly `--simulate`; there is no real-port fallback. Production WASD controller/client communicates through private Unix gRPC with production Mount controller/serial actor and its Mega wire simulator. Child processes have bounded graceful SIGTERM cleanup; none reported cleanup failure.

The nine subcases preserve mount-only Space with Focus held; Focus-only stop with DEC held/tracking; finite DONE lease release/QE preemption; KeyUp before delayed stop reply; own finite cancellation on focus loss and Close; foreign-owner preservation; priority Focus stop before an ordinary MOVE reply; and priority owned release with late reply/new foreign owner untouched. Existing operator ARM/StartTracking without pad focus, ESTOP/no-clear, stale telemetry/streams, identity/dedup/UNCERTAIN, legacy/no-Focus and scoped-stop regressions remain included in the final suite.

Both final runs identify the test-only current-source Mega service as SHA256 `4a2d70c83924ef340b154b677545637a25c2ea55743040546367803b9bba3891`. The separate standalone baseline regression executes an immutable private snapshot of the built Mount executable, SHA256 `6675b2df346cc78b0d76bbee6b834375b0895051398e920660d2496dccf8f858`, in both runs. Hash logging refers to the same bytes actually executed; parallel product outputs cannot replace that private copy.

## Build and evidence boundaries

[Binary report](binaries.md), [build manifest](raw/build-final-binaries.json) and [deployment limits](deployment.md) are owned by Tycho. Reported local products are Mount Service1.2.0, mountctl1.2.0 and WASD0.2.1; product hashes/ABI audits are separate from this source-input manifest. No rebuild or target audit was performed by this tester.

This report addresses Go portions of G01/G03/G05/G06/G07/G09/G10 in [requirements](requirements.md). Actual Mega GPIO masking/pin mapping, UART vectors, 3-byte program-counter/stack behavior, Timer1 cycles, SRAM/Flash and loaded phase/STEP timing (G02/G04/G08) are covered separately by [Kepler's final exact-Mega-ELF report](implementation-kepler.md), reporting20/20 SIM cases. These remain owner-measured SIM observations, not independent executions by this validator. No Uno resource or timing number is reused as Mega proof. A larger memory capacity is not proof of a faster CPU or shorter ISR.

No new native UI event test was performed here; existing UI logic was not rewritten. Source-level wiring labels and simulator identity are not physical board discovery, wiring verification or measured motor behavior. Mega USB/by-id remains unknown until separately authorized inventory.

## History and limits

The Mega targeted and final Go attempts all passed; no new production defect or failed Mega attempt required classification. The only existing test-helper change was the explicitly approved stronger current-target Info assertion. New tests are in `profiles_mega_test.go` and `identity_mega_test.go`; prior FOCUS/focus-fix artifacts and raw logs were not rewritten.

There was no SSH, real Serial/camera/device open, physical reset/upload/flash, target GUI/process launch, wiring change or motor movement. Synthetic transport Reset hooks only emit in-memory BOOT frames. No network settings, services, autostart, udev or packages changed. No additional successful test sweeps followed final green.
