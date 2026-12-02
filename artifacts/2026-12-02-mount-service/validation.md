# Mount Service validation

Owner: Halley. Final local software result: **PASS**, 2026-12-02. Physical integration: **NOT PERFORMED**.

All execution used local synthetic adapters/transports or the explicitly labelled `--simulate` daemon. No SSH, real serial endpoint, hardware, target process, package installation or systemd installation was used.

## Final checks

From `apps/mount-service`, with `GOTOOLCHAIN=local GOPROXY=off GOSUMDB=off`, sequentially after source-owner freeze:

| Check | Result | Raw evidence |
|---|---|---|
| `go test -mod=readonly -count=1 -timeout=90s ./...` | PASS, exit 0, 4.329 s | [tests](raw/validation-final-tests.log) |
| `go test -race -mod=readonly -count=1 -timeout=120s ./...` | PASS, exit 0, 6.473 s | [race](raw/validation-final-race.log) |
| `go vet -mod=readonly ./...` | PASS, exit 0, 0.339 s | [vet](raw/validation-final-vet.log) |
| Actual standalone daemon + CLI workflow | PASS, exit 0, 2.412 s | [workflow](raw/validation-native-workflow.log), [complete JSON events](raw/validation-native-events.jsonl), [harness](raw/validation-native-workflow.py) |

The 29 top-level acceptance tests in `apps/mount-service/internal/acceptance` exercise the production controller and gRPC server through real private Unix sockets. Controlled typed adapters provide barriers, observations and deterministic failures. Separate acceptance cases connect that same production server/controller to the **production serial actor** over a synthetic byte MCU transport, including fragmented reads and held acknowledgements. Module-wide checks also include the serial owner's transport/PTY regressions and the client owner's persistence/subprocess regressions; no physical UART claim follows from those tests.

## Acceptance coverage

- Stable client identity, monotonic request IDs and expected service epoch; lost reply after admission returns the same operation/current state and Serial ID; changed body conflicts. Retired IDs become STALE without resend, active operations remain pinned, and client-ledger capacity cannot silently forget identities.
- Cancellation before first byte prevents dispatch. Cancellation after full PULSE write but before ACK preserves tracking and the original wire ID; retry completes once. Actual serial ERR_NOT_READY becomes a failed rejection without resend; CANCELLED remains cancellation rather than false completion or global uncertainty.
- Unknown parser boundary blocks further motion and all serial transmission. Guaranteed reset to a fresh session clears MCU parser state without auto ARM, tracking or dangerous configuration replay. A failed safety confirmation that closes/poisons the adapter requires service restart; the tests do not resurrect that adapter.
- Manual lease release/expiry stops manual motion before restoring healthy previous RA intent. Early release revokes queued work even while the urgent worker is blocked; stale generations and late callbacks cannot restore cancelled intent. Outstanding STOP obligations block a new lease until acknowledged.
- StopTracking affects RA without stopping DEC; StopAxis RA clears tracking intent while StopAxis DEC preserves it. Global stop/safety/disconnect/reset/UNKNOWN paths clear intent. StartTracking needs explicit ARM; DEC guide NOT_READY does not auto-enable DEC. Accepted target and reached readback are distinct.
- Configuration desired/readback and bounds provenance remain distinct, including CONFIRMED_SETTER and new-session UNKNOWN. Slow gRPC subscribers use bounded delivery and do not block heartbeat/I/O.
- Safety queue saturation invokes the bounded coalesced ESTOP fallback. A valid current-epoch ESTOP still reaches safety handling when all operation slots are pinned; wrong epoch does not trigger a side effect.

## Standalone workflow

The harness launches the frozen CGO0 binaries with a private temporary runtime/state/client directory (0700), Unix socket (0600) and persisted client identity file (0600). It verifies Info `simulated=true` before mutations. The simulated JSON configuration is actually parsed and used by the daemon. The hardware example is first checked to have simulation disabled, empty port and unconfirmed firmware, then is rejected with `hardware is disabled` before opening any endpoint/listener.

Actual CLI calls cover disarmed tracking rejection; explicit ARM; tracking acceptance followed by authoritative reached readback; RA manual lease/rate/release and restoration; finite move; PULSE completion and same-key retry preserving operation/wire ID; changed-body conflict; DEC pulse completing across RA StopTracking; watch cancellation with daemon tracking continuing; clean SIGTERM; and restart with a new epoch, disarmed/no tracking. The old epoch is rejected before mutation, while the same persisted client identity continues with automatic request IDs 1 through 14. The daemon audit contains one fresh mutation record for the retried pulse; byte-level no-resend evidence comes from production-serial acceptance cases.

Both daemon exits were 0, socket removal confirmed, shutdown measured about 3.2 and 3.4 ms in this local run. These are observations, not a worst-case shutdown bound. The byte simulator has no motor acceleration physics: the native workflow checks target acceptance versus subsequent rate readback, not physical ramp, timing, position accuracy or GPIO waveforms.

Validated binary SHA256:

- `mount-service`: `6710993064a0430c623a9e3ecd0f84eb539465b7b3fa9aa8147196e39b25ee68`
- `mountctl`: `f12a5c4653113fb892de95ec9a50465f2b7f6cdbbddef0852d8b5d3f00330662`

[Post-validation frozen source/binary manifest](raw/validation-source-manifest.json) records 44 files; aggregate path/hash digest `93ab6ddcfde2efc6db92e7da29d29804ce822621b55d5b186ec340545f69e37a`. It includes production/generated Go, acceptance tests, proto, manifests, config examples and binaries.

## Preserved failed history

Earlier failed attempts remain evidence and are not final PASS logs:

- `validation-critical-integration.log`: production adapter cancellation/rejection cases passed; pinned-capacity fixture incorrectly assumed one ARM wire command despite legitimate STATUS readback. Corrected to capture the actual baseline.
- `validation-safety-races.log`: queue-saturation fixture expected FAILED although safety uncertainty correctly remained UNKNOWN. It also exposed a real immediate-disconnect tracking-intent defect, fixed by the core owner. Follow-up `validation-fixed-findings.log` and `validation-disconnect-fixed.log` pass.
- `validation-initial-full-tests.log`: a short duplicate-RPC fixture could become the registered owner and cancel pending work itself; the fixture now retains long-lived duplicate calls. Another fixture incorrectly tried to reuse an adapter already poisoned by failed safety confirmation. Recovery and poisoned-adapter tests are now separate. Focused `validation-fixture-corrections.log` passes before the final aggregate run.
- `validation-full-cache-safety.log` preserves the focused full-ledger/live-manual-rate ESTOP regression and wrong-epoch negative control, PASS.

Production corrections were made by their owners; this tester wrote only acceptance tests and these validation artifacts. Final full/race/vet and standalone results above apply after those corrections. No further broad reruns were performed after successful final checks.

Physical serial, Arduino reset/boot timing, real motor movement, telescope guiding accuracy, PHD2 interoperability and target deployment remain untested here. Any hardware phase requires a future explicit operator-controlled authorization.
