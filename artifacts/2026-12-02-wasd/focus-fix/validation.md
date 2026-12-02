# WASD focus-fix validation

Owner: Halley. Current source after operator-focus/ESTOP-message fixes: **PASS**, 2026-12-02. Initial release evidence in the parent directory remains immutable; this report covers the subsequent fix.

## Final checks

After explicit backend/manifests and GUI refreeze, sequentially from `apps/wasd`, with `GOTOOLCHAIN=local GOPROXY=off GOSUMDB=off`:

| Check | Result | Evidence |
|---|---|---|
| `go test -tags x11 -mod=readonly -count=1 -v -timeout=90s ./...` | PASS, exit 0, 13.931 s | [tests](raw/validation-final-tests.log) |
| `go test -race -tags x11 -mod=readonly -count=1 -v -timeout=120s ./...` | PASS, exit 0, 14.805 s | [race](raw/validation-final-race.log) |
| `go vet -tags x11 -mod=readonly ./...` | PASS, exit 0, 0.368 s | [vet](raw/validation-final-vet.log) |

All 23 top-level acceptance tests ran, including the production client/private Unix gRPC fixtures and actual standalone Mount daemon with explicit `--simulate`. All current UI tests passed (10 meaningful tests). Only optional screenshot export skipped because no destination was supplied; the UI owner separately created `ui-estop.png`. No acceptance or simulator case skipped.

[Manifest](raw/validation-source-manifest.json): 26 files, source/config/example plus existing Mount executable. Aggregate path/hash digest `dbe71bcd470c449c787cdaf383cd50a61e0d1816a2dc0b7182898ac47a4b18cf`. [Consistency](raw/validation-source-consistency.json) confirms no recorded file changed during checks. Build/version/binary/ABI evidence for 0.1.1-dev is separately owned in [deployment.md](deployment.md).

## Independent new regressions

[Focused run](raw/validation-operator-buttons.log), exit 0, 1.107 s. Tests in `apps/wasd/internal/acceptance/operator_buttons_test.go` use the production controller/client and a generated gRPC server on a private local Unix socket:

- Healthy fresh state, `SetFocused(false)`, then explicit ARM and StartTracking: each reaches Execute exactly once; startup sends zero mutations, and manual keyboard permission remains off. An operator button does not require the keyboard pad to own focus.
- Fresh cached ESTOP, then explicit ARM: no mutation is sent, including ARM or ClearFault; the public reason includes ESTOP. This fixture simulates a fault; it does not clear a real controller fault.
- Actual identity Prepare for ARM is held before Execute, then STOP changes the cancellation generation. STOP is dispatched and the released ARM never reaches Execute. Removing pad-focus dependence does not permit stale captured commands.

The backend owner had already supplied the fix before the first scoped execution, so no pre-fix independent failure is claimed. The original source diagnosis is recorded by the owners/reviewer. Manual ENABLE and RATE safety guards remain covered by existing focus-loss/preparation/KeyUp/STOP regressions in the final aggregate run.

The UI owner's additional regressions (also included in the aggregate) cover fault-priority rendering/ARM availability, suppressing the startup focus warning while preserving real focus loss and no auto-allow, and an actual controller/button-focus ARM interaction. [UI focused race evidence](raw/ui-race.log) and [review](review.md) provide their scope.

## Existing integration remains green

The full checks retain all previous axis/lease, stale telemetry, late admission, safety priority, stream gap/error/epoch and sticky transient-unsafe regressions. The actual simulated Mount workflow checks SIMULATED identity before mutations, explicit ARM, tracking, both-axis manual movement, both lease renewals while real telemetry/operation streams are active, independent release, service-owned tracking restoration, and client Close preserving tracking. The subprocess has bounded SIGTERM cleanup.

Exact simulated Mount executable SHA256 remains `6710993064a0430c623a9e3ecd0f84eb539465b7b3fa9aa8147196e39b25ee68`, printed in final logs. The simulator does not prove motor physics, acceleration, GPIO timing or physical positioning. Detailed original coverage and earlier failed/corrected history remain in the immutable [initial validation](../validation.md).

## Limits and safety boundary

This tester used only local synthetic gRPC/transport/simulator endpoints: no SSH, real Serial/camera endpoint, hardware command, target process, network setting or package installation. Existing real-controller ESTOP was **not cleared**. A fixed operator-focus guard does not authorize or bypass a hardware fault.

No new native target GUI-input test or physical movement was performed for this fix. The original real Ubuntu toolkit gate is separate evidence; local painter/controller tests do not imply a fresh native application launch. Target staging/CLI-only audit, if performed by its authorized owner, is described only in deployment evidence. Initial release artifacts were not rewritten and no additional successful sweeps followed final green.
