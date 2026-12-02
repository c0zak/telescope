# FOCUS independent Go/WASD validation

Owner: Halley. Final local synthetic acceptance: **PASS**, 2026-12-02. Physical movement, SSH/device access, upload/reset/flash and target launch: **NOT PERFORMED** by this validation.

## Authoritative final checks

Both modules were checked after explicit owner freeze. Environment: `GOTOOLCHAIN=local GOPROXY=off GOWORK=off GOSUMDB=off`; read-only module resolution. Tests used `-tags x11 -mod=readonly -count=1 -v`, ordinary timeout 120 s and race timeout 180 s; vet used `-tags x11 -mod=readonly ./...`.

| Module | Command | Result / wall time | Evidence |
|---|---|---|---|
| Mount Service | `go test … ./...` | PASS, exit 0 / 7.296 s | [tests](raw/validation-final-mount-service-tests.log) |
| Mount Service | `go test -race … ./...` | PASS, exit 0 / 8.700 s | [race](raw/validation-final-mount-service-race.log) |
| Mount Service | `go vet … ./...` | PASS, exit 0 / 0.384 s | [vet](raw/validation-final-mount-service-vet.log) |
| WASD | `go test … ./...` | PASS, exit 0 / 22.667 s | [tests](raw/validation-final-wasd-tests.log) |
| WASD | `go test -race … ./...` | PASS, exit 0 / 26.824 s | [race](raw/validation-final-wasd-race.log) |
| WASD | `go vet … ./...` | PASS, exit 0 / 0.418 s | [vet](raw/validation-final-wasd-vet.log) |

Mount acceptance contains 39 top-level tests, including 10 new FOCUS tests. WASD acceptance contains 25 top-level tests, including two new FOCUS tests; its current-source service test has nine cross-layer subcases. Existing operator-focus, ESTOP rendering, keyboard/Shift, stale/stream and client-identity regressions remain included. Only the optional UI screenshot-export test skipped (no destination); no acceptance/simulator case skipped. The UI owner produced separate images/native-local evidence.

[Final manifest](raw/validation-source-manifest.json) records 84 source/generated API/test/config/protocol/ELF/HEX inputs. Aggregate path/hash digest: `092697fdd9b55aeddedfe3c03a1605036069dc201cb4fed0f9dfe4b4ffa1e61b`. [Consistency](raw/validation-source-consistency.json) confirms unchanged inputs and unchanged Mount inputs from its completed checks.

## Contract tested

Canon: [decisions](decisions.md), including coordinator implementation decisions v2. Default finite displacement is **20 halfsteps**, not the earlier provisional 100; preset 100 requires an explicit authorized change to a confirmed bound ≥100. QE preempts its own finite through confirmed Focus stop; a new finite during QE/pending work is BUSY, with no stale queue. No physical calibration, homing, millimetres or encoder feedback is inferred.

| Requirement | Independent Go/WASD observations |
|---|---|
| F01 | Golden pre-FOCUS protobuf field/enum identifiers unchanged; additive FOCUS=3/reference-clear=24. Production serial `NewLegacySimulator()` reports firmware 1.0.0/focus0; Focus unavailable before actuator send, RA tracking still works. Legacy WASD input rejects Q/E/finite Focus without disturbing active DEC input |
| F03 | New production simulator distinguishes enabled/energized. After exact finite completion, AUTO_OFF preserves logical enable/counter. Subsequent queries and completed same-key duplicates do not energize, change phase/counter or send another Move |
| F04/F08 | Explicit position-set establishes conditional reference; normal auto-off preserves it. Explicit invalidation makes MOVE_TO NOT_READY. Confirmed defaults include max rate 200000 mHz, readiness 20 ms, auto-off 500 ms, finite bound20. Default100 rejected; unauthorized configuration rejected; explicit authorized bound100 permits finite100. MOVE_TO displacement101 then rejected. This is model/API evidence, not measured physical timing |
| F05 | STOP FOCUS cancels only Focus finite and preserves RA tracking. STOP MOUNT cancels mount intent/DEC control and leaves active or pending Focus intact, with its lease/generation and one admission. STOP ALL cancels Focus. In WASD, held Q/E continues through Space while RA/DEC stop; held W and tracking continue through STOP FOCUS |
| F06 | Finite and RATE use the same independent Focus owner lease; another client is BUSY and cannot use its token. A pending finite rejects a second finite and RATE immediately; neither executes after first DONE. WASD finite DONE releases the idle lease; QE preempts only its own finite, and KeyUp before the delayed stop reply prevents RATE |
| F07 | Own Focus lease expiry cancels its finite without cancelling mount tracking/guide. Focus loss and Close cancel WASD's own finite. A different client's finite continues through WASD focus loss/Close; late obsolete cleanup cannot stop a newly acquired foreign operation |
| Identity/safety | Lost Focus RPC reply retries the same operation/current state and serial identity, once on wire; changed body CONFLICT. Injected uncertain Focus admission retains UNKNOWN/dedup identity, clears global tracking intent and blocks fresh motion across the unknown boundary. No Focus PULSE is sent |
| Config examples | Both Mount JSON examples and the WASD preferences example pass actual config parsers. Conservative Focus policy and unknown calibration are retained; hardware example stays empty/unconfirmed and is not launched |

Firmware reset/reference-loss behavior, electrical phase adjacency/restoration, exact ramp edge counts, timing/ISR/stack and forced LOW on global faults are checked by the firmware owner, not inferred from these Go model observations.

## Actual cross-layer execution

`TestFocusWASDAgainstCurrentSyntheticMount` builds a **test-only current-source CGO0 Mount binary once**, in private temporary storage, with `-mod=readonly` and offline environment. Every child invocation includes explicit `--simulate`; SIMULATED identity is checked before any mutation. The production WASD controller/client communicates over a private Unix socket with the production service/controller/serial actor backed by its in-memory wire simulator. Child processes receive bounded SIGTERM cleanup; no cleanup error occurred.

Both final ordinary/race logs identify this current-source test executable as SHA256 `e4e567dae7a69bf48cddd0a9f467c5b427887d0506701dc2afeea34fe26c2553`. It is not a shipped/target binary and does not model real motor physics.

Nine subcases cover mount-only stop with Focus held; Focus-only stop with DEC held/tracking; exact finite1/DONE release/QE preemption; KeyUp before stop reply; own finite cancellation on focus loss and Close; foreign-owner preservation; and two priority regressions. For those priority cases, the server has admitted Focus MOVE but its ordinary client reply is held: explicit STOP FOCUS and owned lease release must cancel it **before that reply is unblocked**. After owned release, another client acquires/moves; the late old reply and WASD Close cannot cancel the new owner or RA tracking.

A separate pending-admission fixture holds typed Focus Send before admission. Public STOP MOUNT revokes RA/DEC intent/lease while that Focus context remains live, then Focus receives exactly one wire identity and retains its lease. This distinguishes unrelated pending-work cancellation from already accepted command cancellation.

## Private executable snapshot correction

Parallel product builds can replace `apps/mount-service/bin/mount-service`, used by an older standalone regression. The coordinator authorized one narrow existing-test change: read the executable bytes, hash them, write an executable private temporary copy and run that exact copy. No product binary was changed by this tester.

The first full WASD results remain in `validation-pre-snapshot-wasd-{tests,race,vet}.log`; they passed but are historical fixture evidence. The old manifest/consistency files are preserved as `validation-pre-snapshot-source-*`. The final manifest delta is exactly `apps/wasd/internal/acceptance/simulator_test.go`; Mount source/config inputs did not change, so its successful three checks were retained rather than repeated. WASD's three checks were rerun after the approved fixture correction. Both final logs pin the private dependency copy to current released Mount SHA256 `b99b1a3f617e1b0fab072ddb197469a63e389a8460b94eed193e65b7732a640b`. Mutable Go product outputs are deliberately excluded from the source-input manifest; their separate build manifest is owned by Tycho.

## Separate firmware, UI and binary evidence

- [Kepler firmware/Serial report](implementation-kepler.md): exact actual-ELF SIM matrix 18/18 PASS; ELF `71eb9df9c958c6437d67a237bd71f2870416734c85aa302b11b06cd82d52f79d`, application HEX `0943692afb5dbb366627d00320991ca292b7d735231684174d1acebe7da09db8`. Reported Flash30484/32256, static SRAM1260/2048; observed ISR maximum1208/2048 cycles, observed stack-to-static gap374 bytes. These are owner's compiled/SIM observations, not physical measurements or formal all-path WCET. No native/AVR checks were rerun by this tester.
- [UI/toolkit scope](ui-toolkit.md): Hubble's local isolated-window synthetic event proof and scoped UI tests are separate from backend callbacks. New Q/E has no fresh Ubuntu/target keyboard proof. Continuous mouse Q/E is intentionally unavailable because safe release outside widget/window was not proven; keyboard and finite buttons are supported. No global input hook was introduced.
- [Binary identities](binaries.md), [deployment limits](deployment.md), [build manifest](raw/build-final-binaries.json): Mount Service1.1.0, mountctl1.1.0 and WASD0.2.0 were built/audited locally by Tycho. Their immutable production-source audit is separate from this test manifest; test-only snapshot correction does not change product source/binaries. This validation does not claim target runtime verification for FOCUS.

## Preserved initial attempts

These failed logs are not relabelled PASS:

- `validation-mount-first.log`: fixture compile error referenced a nonexistent generated descriptor variable; corrected to the message descriptor's public ParentFile. No production failure.
- `validation-mount-run-2.log`: reference fixture supplied `operator_authorized` to SET_POSITION, which the frozen typed API does not accept. The explicit typed position-set action is operator intent; the extra field was removed. Other branches passed.
- `validation-mount-reference-pending.log`: both pending-Focus/STOP-MOUNT RATE and MOVE branches passed, but the **whole command exited1** because the fixture attempted configuration after DISARM ACK before confirmed disarmed status arrived. The correct prerequisite is actual disarmed readback. `validation-mount-reference-readback.log` passes after waiting for it; the final module run includes both corrected reference and pending tests.

No weakening of production checks or legacy assertions was made. Owner fixes already existed before the first executions of the new pending/priority tests, so no independent pre-fix failure is claimed for those source findings. Focused no-queue/priority logs and final aggregates preserve the positive proof.

No SSH, real Serial/camera/device open, hardware reset/flash, physical movement or finished-app target launch occurred in this validation. New test subprocesses are explicitly simulated. Earlier WASD releases/focus-fix artifacts remain immutable. No additional successful test sweeps followed final green.
