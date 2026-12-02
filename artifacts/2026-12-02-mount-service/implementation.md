# Mount Service: implementation and coordination

Owner: Cassini. Date: 02.12.2026. Runtime target: Ubuntu24.04 amd64 on `jumper`; development/build/test remain local. **The operator disconnected the hardware for the night: Mount Service hardware validation, remote installation and deployment have NOT been performed.** All current functional validation uses synthetic controllers, in-memory wire transport, local PTY and local Unix gRPC.

## Source and build boundary

- Application module: `apps/mount-service`, Go1.24.0, local compiler Go1.24.4.
- Pinned runtime libraries: gRPC-Go1.76.0 (`go1.24.0` in its actual module), protobuf1.36.10 (`go1.23` in its actual module). No Go1.25 toolchain upgrade. These are build dependencies; the two runtime executables are pure Go/CGO0.
- Real generated API: `api/mount/v1/mount.proto` → `gen/mount/v1`; generation uses protoc3.21.12, protoc-gen-go1.36.10 and protoc-gen-go-grpc1.5.1. `sh api/generate.sh` verifies the exact versions and regenerates checked-in code. No hand-written protobuf substitute.
- Cassini: typed `internal/device` contract, config, operation registry, control/lifecycle, gRPC server, daemon command and generated API.
- Kepler: `internal/serial`, protocol codec/transport/actor and synthetic controller.
- Hubble: `cmd/mountctl` and `internal/client`, including stable private client identity/counter.
- Halley: independent `internal/acceptance` tests and final validation.
- Henrietta Leavitt: application/API/runbook/decision documentation and example user unit.
- Tycho Brahe: local generator setup and local static executable audit only.

Camera-split and Arduino C++ firmware are not modified by this implementation. The repository has no configured remote; no commits, push, pull, MR, network setting changes or remote device actions were performed by Cassini.

## Implemented API and lifecycle

The compact typed API uses `mount.v1.Mount.Execute(Mutation)` for every mutation, plus typed info/capability/status/configuration, operation lookup/wait and bounded event/telemetry subscriptions. No raw Serial passthrough. All requested RA/DEC commands, tracking, timed guide pulses, conditional position setting, explicit configuration and manual leases are represented by typed actions. `SET_TRACKING_RATE` supports the future INDI track-rate mapping without bypassing the separate manual-rate lease.

`internal/serial` owns the physical port, protocol handshake, request window, heartbeat and unsolicited events. The controller does not treat an ACK as completion, wait for an entire MOVE before sending PING, or drive timed guide pulses using host sleep. Immediate ARM and ENABLE have explicit readback before their API operation completes. Tracking waits the documented enable settling interval, and reports accepted target separately from the subsequently observed ramped rate.

The daemon is independent of clients and uses a private Unix socket; no TCP listener, browser/GUI or remote authentication system exists. A user systemd unit is supplied as a **template only**, not installed or enabled. Production startup requires an explicit port and confirmed firmware setting before any real port can open. `--simulate` selects a separate synthetic backend; API/CLI explicitly mark it SIMULATED. Merely printing help/version never opens Serial.

## Five agreed policies

1. **Two-stage idempotence.** A new UUID identifies each service instance. Each mutation includes expected service instance, stable client instance and monotonically increasing client request ID. Deterministic protobuf body hashing detects conflicting reuses. A duplicate accepted key returns the same operation's current state and never allocates a new Serial request. Client RPC cancellation is not a request to stop an already-written/admitted operation. The bounded registry pins active records, retains per-client high-watermarks for the whole instance and never silently evicts clients. Retired IDs return STALE, old instance IDs are rejected. No cross-restart exactly-once or database is claimed.
2. **Manual leases.** Manual SetRate requires a valid owner/token/generation and an unexpired private monotonic deadline. The public Unix timestamp is display only. RA manual control preserves tracking intent while pausing actual tracking; normal release/expiry stops manual motion and restores the current saved tracking rate only while the same healthy session/intent/generation is still valid. DEC returns idle. Queued old rates are revoked before wire dispatch; cleanup lives under daemon context rather than the revoked lease/RPC context.
3. **Stop policy.** StopMount/All, DISARM, ESTOP, link/reset/restart/UNCERTAIN clear intent and rights. The additional explicit operator decision also makes StopAxis(RA) clear RA tracking intent; StopAxis(DEC) preserves independent RA tracking. StopTracking stops RA/correction and does not stop DEC. No automatic ARM, fault clear or motion restart occurs.
4. **Uncertain Serial outcome.** Partial writes do not get an appended LF or a blind next command. The adapter stops TX/PING, permits firmware watchdog expiry and requires a clean parser reset/new session before recovery. Already-known operations are not declared stopped just because a client deadline elapsed. Old-session events and late callbacks cannot resurrect a retired generation or rewrite UNKNOWN to RUNNING.
5. **Configuration provenance.** File values are DESIRED, never automatically applied to the controller. Readable values come from actual readback; low/high soft bounds become known only through a fully confirmed setter in the current session, and return UNKNOWN on reconnect/reset. Successful CONFIG SET is not just a bare ACK when a terminal DONE is required. Explicit `operator_authorized` is part of the idempotent request body for configuration changes. Configuration groups are not falsely advertised as atomic: an earlier confirmed field can remain if a later setter fails.

## Bounded concurrency and failure handling

Normal work and urgent cleanup use bounded independent workers/queues. State mutexes never cover Serial I/O or enable-settle waits. Lease renewal/expiry and metadata revocation remain responsive while another RPC waits for a device response. A queued cleanup obligation blocks a new lease on that axis until its STOP is confirmed; callbacks recheck generations before transmission and state commits.

Reserved urgent queue or registry capacity exhaustion cannot silently lose a safety stop: a bounded/coalesced global ESTOP latch bypasses those queues. If a valid current-instance safety request could not be admitted to the ledger, the client still receives its admission error; the latch is a **systemic fail-closed reaction**, not an accepted idempotent operation receipt. No latch is triggered by stale/conflicting/wrong-instance requests. If the emergency attempt is unconfirmed, transport closure ends PING and the state remains explicitly uncertain rather than claiming physical stop. This failed-safety fallback intentionally poisons/closes the adapter: explicit service restart is required, with a new service UUID and fresh operator recovery/ARM; it does not silently restart motion or reconnect a closed safety adapter.

Subscriptions are bounded/latest delivery with sequence gaps and resynchronization through GetStatus/GetOperation. An old sequence from a previous service instance does not suppress new live events after the initial snapshot. Structured command/operation/lease/error audit uses a bounded nonblocking channel with an explicit dropped counter; slow logging cannot stall Serial heartbeat. Successful heartbeats are not individually logged at normal level.

## Current binary build

```sh
cd /home/codex/telescope/apps/mount-service
CGO_ENABLED=0 GOTOOLCHAIN=local GOPROXY=off go build -mod=readonly -trimpath \
  -ldflags '-X main.version=0.1.0-dev' -o bin/mount-service ./cmd/mount-service
CGO_ENABLED=0 GOTOOLCHAIN=local GOPROXY=off go build -mod=readonly -trimpath \
  -o bin/mountctl ./cmd/mountctl
```

Both builds PASS; these exact frozen executables also passed independent final local synthetic validation and the static portable audit:

| Binary | Bytes | SHA256 |
|---|---:|---|
| `bin/mount-service` |15905303|`6710993064a0430c623a9e3ecd0f84eb539465b7b3fa9aa8147196e39b25ee68`|
| `bin/mountctl` |15499016|`f12a5c4653113fb892de95ec9a50465f2b7f6cdbbddef0852d8b5d3f00330662`|

Daemon `--version`: `mount-service 0.1.0-dev`. CLI has `--help`; its exact dependency/build metadata is available with `go version -m`. No compiler, protoc, C library, GUI library or new runtime package is needed on jumper for these CGO0 executables.

## Final validation — local synthetic only

- Cassini unit checks: bounded client high-watermark retention/no active eviction; duplicate current result/conflicting body; restart epoch and out-of-order rejection; authoritative private monotonic lease deadline independent of public wall timestamps. Scoped race PASS (control1.016s, registry1.016s; subsequent cached checks PASS).
- First standalone local synthetic daemon + real `mountctl`: nine RPC calls (SIM info, explicit ARM, tracking start, DEC enable, pulse, state, StopAxisRA, state, DISARM), daemon exit0, socket removed and structured audit lines emitted. This smoke was performed before the final targeted concurrency hardening; the independent final workflow supersedes it.
- Kepler reported serial codec/actor/PTY tests and source freeze; Hubble reported thirteen CLI/client race tests and vet PASS. Their detailed evidence belongs to their own artifacts.
- **Independent final all-module validation PASS**, in order: `go test -mod=readonly -count=1 -timeout=90s ./...` exit0 / wall4.329s; `go test -race -mod=readonly -count=1 -timeout=120s ./...` exit0 / wall6.473s; `go vet -mod=readonly ./...` exit0 / wall0.339s. Acceptance package1.488s native /2.924s race; serial3.418s /4.460s. Evidence: [tests](raw/validation-final-tests.log), [race](raw/validation-final-race.log), [vet](raw/validation-final-vet.log).
- **Independent actual executable workflow PASS**, exit0 / wall2.412s: real daemon and real CLI over local Unix gRPC through the production Serial adapter and its byte-level synthetic backend. SIMULATED was identified before mutation; manual RA override/restore, PULSE same-key dedup/body conflict, RA-only stop while DEC completes, finite move, watch-client detach, service restart/new epoch/no auto-ARM and persistent client IDs/counters1..14 passed. Both daemon instances exited0 and removed their sockets. Evidence: [workflow](raw/validation-native-workflow.log), [full events](raw/validation-native-events.jsonl).
- **Local portable audit PASS** for the exact hashes above: static ELF amd64, CGO0, no interpreter/dynamic dependencies/GLIBC symbol requirements, safe help/version branches without state/device access. See [binaries.md](binaries.md).
- Initial full-run issues were corrected test-fixture assumptions about admission cancellation/recovery, not additional production source changes. The final source and binary identities remained frozen during the authoritative rerun.
- The synthetic backend verifies protocol, admission, state/lifecycle and client-service coordination. It does **not** reproduce electrical STEP/DIR waveforms, prove the MCU planner's real trajectory/jitter, or validate mechanics, USB stability, optics or physical guiding. Prior firmware ELF simulation/stationary checks are separate evidence and do not replace Mount Service hardware acceptance.
- **Hardware/remote Mount Service tests: NOT PERFORMED.** The already-uploaded firmware's previous stationary result is a different stage and does not validate this new service. Morning physical validation requires fresh operator instruction.
