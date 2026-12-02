# WASD backend implementation

Implementation owner: Cassini. Scope: `apps/wasd/{go.mod,go.sum,internal/client,internal/config,internal/control}`. Hubble owns native GUI and event gate; Halley owns independent acceptance tests. Mount Service and firmware are unchanged.

## Current implementation

Toolkit independent controller exposes asynchronous operator actions and a cloned latest snapshot. No startup mutations, automatic ARM, automatic reconnection replay, or implicit fallback to real hardware. Explicit manual preparation enables requested axes and verifies service readback before lease acquisition. Each axis owns its own lease. Normal release retains EN and leaves RA tracking restoration to Mount Service. STOP/ESTOP use an independent priority-coalesced dispatcher.

Input state preserves held-key blocking across STOP, focus loss, minimize, text entry and dialogs. Both Shift keys are tracked independently. Late lease acquisition is reconciled and released without RATE. Motion and ENABLE are checked again after persisted identity preparation, immediately before their first Execute; key-up changes the per-axis version independently of the global input generation.

Telemetry trust is checked against confirmed session-scoped maxima and actual service/axis timestamps. A 25 ms independent watchdog enforces local monotonic snapshot age even while Read is blocked. Staleness disables manual control, stops renewals and schedules release. Recovery requires new explicit permission.

## Identity and concurrency

A private persisted root identity and monotonically increasing request counter derive exactly four stable client domains: `/ra`, `/dec`, `/control`, `/safety`. Axis acquire/rate/renew/release use the same domain and lease owner. Each lane serializes preparation and same-key result reconciliation; independent safety cannot wait behind blocked acquisition. Request counter gaps are permitted by Mount Service. There is no fresh-ID replay of an uncertain command. A lifetime private flock permits only one dispatcher to use an identity file, preserving ordering across processes as well as goroutines.

Fixed workers and coalesced latest state bound queues and work. No TCP listener, global input capture, Serial access, camera access, remote deployment or service installation is added.

## Required subscriptions

The production client consumes both existing `SubscribeTelemetry` and `SubscribeEvents` streams. Each independently tracks sequence and service epoch. One bounded latest notice slot coalesces updates while preserving invalidation flags. Unsafe state transitions are classified before latest-slot replacement, so a transient fault/disconnect/disarm/driver-disable cannot be overwritten by the next healthy sample; initial healthy disarmed snapshots remain valid. Gaps, reconnects, stream errors and unsafe session/link state immediately revoke local manual permission; read-only authoritative resynchronization follows, with no automatic manual reallow. Ordinary notifications trigger bounded snapshot/configuration refresh (at most 20 per second); periodic reads remain a fallback. Old ordinary event samples cannot overwrite a newer authoritative status sequence. Controller/UI API and Mount Service API are unchanged.

## Evidence and remaining validation

- Initial independent acceptance: 11 top-level cases plus subcases passed; `raw/validation-first-acceptance.log`.
- Two subsequent independently reproduced freshness/admission defects were corrected. Focused post-Prepare revocation, blocked-Read staleness and cross-axis HWM interleaving regressions PASS: `raw/validation-freshness-admission-fixed.log`. Historical failing log retained: `raw/validation-freshness-admission-first.log`. Renewal continues with the same lease across Shift, speed changes and plus key: `raw/validation-renewal-speed.log` PASS.
- Superseded late RA lease cleanup after RA-only StopTracking may receive a known rejected-token result; this is scoped to the obsolete cleanup and does not globally release independent DEC. Focused case PASS on first execution after the fix (`raw/validation-late-ra-cleanup-first.log`); no failing-run claim. Unknown transport/outcome cleanup still fails closed.
- Required dual-stream targeted validation PASS: `raw/validation-streams-fixed.log` (the first run found a dropped throttled wake; a single deferred coalesced timer corrected it). Actual Mount simulator also verifies both axis renewals continue amid real stream/operation events. Transient unsafe→healthy coalescing proof and actual simulator reconfirmation PASS: `raw/validation-stream-transient.log` (the first run was already fixed, so no failing-run claim).
- Own identity persistence, live-owner exclusion and lease-domain/safety separation tests: `go test -race -mod=readonly ./internal/client` PASS.
- Production client/controller compile checks PASS.
- Native toolkit event validation is owned and recorded by Hubble in `toolkit-gate.md`; backend tests do not establish GUI event correctness.
- Backend and manifests are explicitly frozen after subscription-specific and transient-unsafe focused PASS. The coordinated final full/race/vet and immutable native build/ABI audit are now authorized and pending their owners’ reports. No further source changes are planned unless an actual failure is found.

All mount validation in this task is local synthetic Unix gRPC or the explicit Mount simulator. Real mount/Arduino/camera validation and deployment have not been performed.


## Operator button focus correction

A real-usage report exposed that explicit ARM and StartTracking buttons shared the manual keyboard-pad focus guard. Clicking a focusable button could therefore suppress its command as obsolete. The bounded backend correction gives only these explicit actions a current-generation/current-epoch/healthy-fresh-state guard without requiring keyboard-pad focus. Manual ENABLE, acquisition and RATE retain their stronger input guards. STOP, DISARM and ESTOP already dispatch through the independent safety path.

Separately, authorized read-only diagnostics found the actual connected controller in ESTOP (READY/fresh transport, armed false, disabled stationary axes, confirmed maxima). That existing hardware safety fault is not cleared by the correction. No automatic ClearFault, ARM, ENABLE or motion command was added or executed; no real-state reset was performed. TTY-backed stdout/stderr were identified but not read. Focused local regression verification PASS: `focus-fix/raw/validation-operator-buttons.log` (healthy pad-unfocused ARM and StartTracking exactly once; no startup execution; ESTOP blocks ARM/ClearFault with explicit reason; STOP revokes prepared ARM). This first focused run already contained the fix; no failing-run claim. Backend explicitly refrozen; follow-up aggregate/build verification is coordinated separately from immutable initial-release evidence.
