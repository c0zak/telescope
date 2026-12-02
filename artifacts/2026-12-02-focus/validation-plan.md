# FOCUS independent Go/WASD acceptance plan

Owner: Halley. Historical planning note; final results, identities and limitations are in [validation.md](validation.md).

## Ownership and prerequisites

Independent cross-layer Go/service/WASD acceptance only; production code belongs to its owners. Firmware/native/AVR timing/resource acceptance belongs to Kepler under the coordinator's current assignment. Prior release and focus-fix evidence remains immutable.

Before test implementation, pin the frozen generated protobuf/device/controller/WASD APIs and the approved numeric finite bound/conflict policy. Do not invent finite/QE arbitration, max displacement, reference validity semantics or capability fallback. Proposed test write scope is separate `*_focus_test.go` files in existing Mount Service and WASD `internal/acceptance` packages, pending coordinator confirmation.

## Planned observable acceptance

| Contract | Independent synthetic observation |
|---|---|
| F01 | Existing protobuf IDs/enum numbers remain unchanged; explicit old FW1.0.0 profile has focus0 and rejects/unavailable Focus without affecting RA/DEC |
| F03/F04 | Reported enabled versus energized differ; read/query and same-key duplicate do not energize; normal auto-off preserves conditional counter/reference; fresh motion has new readiness; MOVE_TO denied until explicit operator reference, invalid again after reboot/lost reference |
| F05 | STOP MOUNT affects RA/DEC only; STOP FOCUS only Focus; STOP ALL/ESTOP/DISARM all; channel-specific held-key quarantine does not cancel unrelated tracking/guide/manual work |
| F06/F07 | One independent Focus lease covers Q/E and finite work; second client BUSY; exact finite result and stable operation/wire identity on duplicate/lost reply; owner loss/close/expiry cancels its own finite and continuous work without stopping another owner |
| F06 | Finite/QE conflict policy is explicit and latest state cannot queue a stale action; finite DONE releases lease if no active user action |
| F08 | Configurable conservative finite bound enforced; no automatic dangerous configuration/ARM. Firmware-level phase edge counts, timing, acceleration and ISR/resource measurements are cross-referenced to Kepler rather than inferred from the Go simulator |
| Cross-layer safety | Existing identity/epoch/UNCERTAIN rules retained; queries and duplicate commands have no physical-state side effects; no automatic replay on reconnect; active mount tracking/RA+DEC guide remain independent |

Use real Unix gRPC with production service/controller and the production serial actor backed by an explicitly synthetic byte simulator where supported. Controlled barriers may use a typed fake for admission/concurrency observations, without treating fabricated simulator outcomes as firmware timing proof. Actual new and old firmware profile constructors/capability semantics must be provided by the serial owner.

Focused tests follow readiness/real findings. One sequential offline/read-only full test, race and vet pass per changed module follows true final freeze. Record exact source/protocol/simulator/binary identities, any skips/unsupported simulator behavior, and resource/native evidence separately. Local GUI wrapper evidence does not imply a native target GUI test; physical results remain NOT PERFORMED.
