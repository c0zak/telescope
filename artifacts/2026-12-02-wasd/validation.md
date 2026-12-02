# WASD validation

Owner: Halley. Final local software validation: **PASS**, 2026-12-02. Physical movement and target launch of the finished WASD application: **NOT PERFORMED**.

## Authoritative final checks

Performed sequentially after explicit backend/manifests and GUI freeze, including stream safety, fixed safety row and Shift release fixes. Environment: `GOTOOLCHAIN=local GOPROXY=off GOSUMDB=off`, working directory `apps/wasd`.

| Command | Result | Evidence |
|---|---|---|
| `go test -tags x11 -mod=readonly -count=1 -v -timeout=90s ./...` | PASS, exit 0, 12.278 s wall | [tests](raw/validation-final-tests.log) |
| `go test -race -tags x11 -mod=readonly -count=1 -v -timeout=120s ./...` | PASS, exit 0, 13.486 s wall | [race](raw/validation-final-race.log) |
| `go vet -tags x11 -mod=readonly ./...` | PASS, exit 0, 0.319 s wall | [vet](raw/validation-final-vet.log) |

All 20 top-level acceptance tests and their subcases ran, including the actual standalone simulated daemon workflow. Current UI tests also passed. Only `TestOptionalScreenshot` skipped because no export destination was supplied; the UI owner already created and inspected `toolkit-wasd-ui.png`. No acceptance or standalone simulator test skipped.

[Source/config/Mount-binary manifest](raw/validation-source-manifest.json) contains 25 files; aggregate path/hash digest `3a69a407752c0cfa5f468bf82885356054a583ed43f755bf7931475b4a3e28fe`. [Post-check consistency](raw/validation-source-consistency.json) confirms every recorded file remained unchanged. This manifest records the tested source and existing Mount daemon; finished WASD build/ABI identity is owned separately by Tycho in [deployment evidence](deployment.md).

## Acceptance and evidence boundaries

The tests in `apps/wasd/internal/acceptance` use production WASD controller/client code and the existing generated Mount API over private local Unix sockets. A synthetic gRPC server supplies controlled snapshots, lease semantics, per-client request high-water/dedup/conflict checks and response barriers. Public Transport/Watcher wrappers hold preparation or notification consumption where needed; no private controller fields or production modifications were used.

| Requirements | Verified local synthetic behavior |
|---|---|
| W01, W02 | Startup reads only; keys without manual permission cause no mutations; explicit ARM, ENABLE readback/preparation before lease/rate; stable persisted identity roots and identified mutations |
| W03, W06, W07, W13 | Independent RA/DEC release and opposing keys; late Acquire after KeyUp/focus loss releases its token without RATE; normal release does not DISABLE; DEC-only movement and client Close preserve service-owned RA tracking |
| W04, W05, W08 | Injected backend key/repeat/focus events, independent left/right Shift and live precision changes; repeats do not dispatch duplicate motion; held keys/focus return cannot restart old movement, while fresh explicit permission plus a new press works |
| W10, W12 | Latest desired state stays bounded under a blocked Acquire; UI callbacks remain responsive; STOP bypasses blocked normal work; queued ESTOP cannot be displaced by TrackingOff while the safety worker awaits an earlier response |
| W11, W14 | Cached telemetry expires while the next Read RPC remains blocked; manual permission is cleared, lease released, renewal/new RATE cease. UNKNOWN limits get no fallback; confirmed rate bounds apply; epoch changes cannot replay old input |
| W15 | Preferences reject executable ARM/lease/pressed/tracking state and hardware-limit overrides; shipped `docs/config.example.json` passes actual `config.Load` |
| W19 | Both real gRPC subscriptions consumed; either ordinary stream notice triggers authoritative readback within 500 ms with a 1000 ms fallback poll. Gap/epoch/error revoke manual control and stop renewal without auto-allow on recovery. A contiguous unsafe→healthy burst coalesced in the production queue retains invalidation and revokes active manual control |
| W18 | All execution is explicitly synthetic/local; no SSH, real Serial/camera endpoint, hardware command, target process, package or systemd installation by this tester |

Focused race regressions additionally verify:

- A request held after actual identity Prepare but before Execute is revalidated: RATE revoked by KeyUp, focus loss or STOP, and ENABLE revoked by focus loss, never reach gRPC Execute. This concerns unsent work, not cancellation of already admitted MCU commands.
- Delayed RA request 6 can follow DEC renewal 7 without STALE because `/ra` and `/dec` have stable independent high-water owners. Per-lane ordering prevents a lane overtaking its own preparation.
- A held renewal survives Shift, SetRates and Plus updates on the same live lease: both axis tokens persist, both rates update, manual remains enabled and no ReleaseLease occurs.
- RA-only StopTracking can revoke a lease whose Acquire reply is still delayed. Its later known-rejected cleanup does not fault or release the unrelated DEC lease; DEC continues renewing in the same epoch. The fake uses current Mount behavior, FAILED/REJECTED with the missing-lease message.

## Actual standalone simulated Mount workflow

The module checks execute `TestProductionClientAgainstStandaloneSimulatedMount`: production WASD backend/client → private Unix gRPC → standalone Mount server/controller → production serial actor with its in-memory byte simulator. The only invocation has explicit `--simulate`; there is no real-port fallback. Simulated identity is checked before mutation.

Exact tested Mount executable SHA256: `6710993064a0430c623a9e3ecd0f84eb539465b7b3fa9aa8147196e39b25ee68` (also printed in final logs).

The workflow verifies startup disarmed; explicit ARM; service tracking; simultaneous RA/DEC manual motion; **both actual lease expiry extensions from renewal replies while real telemetry/operation streams are active**, without false manual revocation; independent DEC release; service-owned tracking restoration after RA release; and backend Close preserving tracking. The daemon is shut down by SIGTERM with a bounded wait; no cleanup error occurred. Temporary socket/state is removed.

This is not a finished GUI window launch and does not model motor acceleration, GPIO timing or physical positioning. It proves the software client/service interaction under the documented simulator.

## Real GUI evidence, separately owned

Hubble's [real Ubuntu Fyne/X11 gate](toolkit-gate.md) confirms the mandatory keyboard, focus, minimize, both-Shift and layout cases on the documented Ubuntu/KWin X11 session. It does not claim Wayland support. Its final native harness exit 1 is preserved for an additional modal-close fixture failure; native modal close/restore was not verified. The gate requires explicit dialog suspension before Show and safe application-local routing through focusable controls.

Current module UI tests cover those wrappers and the later required fixes: STOP/ESTOP remain outside the settings Scroll and activate after scrolling; Shift KeyUp reaches the dispatcher after focus moves to Entry/button/check/slider. Synthetic painter tests do not replace the real native event gate or prove target launch of the finished app. W09/W16 and graphical parts of other criteria rely on their owner's evidence, not this tester's backend callbacks.

## Preserved history and corrections

Historical logs are immutable evidence, not relabelled final passes:

- [First acceptance](raw/validation-first-acceptance.log): initial 11 tests passed before additional review scenarios existed.
- [Freshness/admission first attempt](raw/validation-freshness-admission-first.log): actual source failures—captured RATE/ENABLE still dispatched after focus revocation; cached trust allowed renewal/new motion beyond stale age while Read blocked. [Corrected focused run](raw/validation-freshness-admission-fixed.log) passes, including separate KeyUp/STOP guards and independent-axis high-water ordering.
- [Renewal refinement](raw/validation-renewal-speed.log) and [late RA cleanup](raw/validation-late-ra-cleanup-first.log): first scoped executions were after owner fixes and passed; no pre-fix reproduction is claimed for these cases.
- `validation-pre-layout-*`: full/race/vet passed on the earlier immutable source, before the required fixed safety-row change. `validation-pre-streams-*`: all three passed on the post-layout source, before missing subscriptions were implemented. Each has its own source manifest/consistency evidence; neither is final-current evidence.
- [Streams first attempt](raw/validation-streams-first.log): ordinary telemetry update failed because a notice within the 50 ms throttle window was discarded without a deferred refresh. Simulator/gap/epoch/error/config tests already passed. [Corrected streams run](raw/validation-streams-fixed.log) passes after the coalesced timer fix.
- [Transient stream safety](raw/validation-stream-transient.log): producer-consumer barrier proves healthy sequence 3 carries sticky invalidation from transient unsafe sequence 2, without an artificial sequence gap. Owner fix landed before its first run; no pre-fix failure is claimed.

Final aggregate checks above include all corrections after the last explicit freeze. Repeated aggregate runs were prompted by actual required source changes; no additional successful sweeps were run after final green.

Physical Serial, Arduino reset/boot timing, telescope motion, real acceleration/position accuracy, finished-app target runtime and target GUI launch remain untested here. Hardware movement requires future explicit operator authorization. No network settings or existing Mount Service/firmware/Camera Service source were changed by this tester.
