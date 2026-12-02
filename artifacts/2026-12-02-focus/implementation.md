# FOCUS Go implementation

Owner Cassini: Mount typed device contract, additive protobuf/generated API, control/config/service integration; WASD client/control/config. Hubble owns UI/main and mountctl, Kepler owns firmware/serial. No hardware, SSH, Serial opens, reset or deployment in this phase.

## Frozen contract

- Firmware 1.1.0/proto1, Mount Service and mountctl1.1.0, WASD0.2.0. New components also support verified legacy firmware1.0.0/focus0. Old binary compatibility is not claimed.
- `Axis.FOCUS=3`, existing values/field numbers unchanged. `CLEAR_FOCUS_REFERENCE=24`; only explicit position-set establishes conditional reference in the current MCU session. No Home/physical coordinate guarantee.
- Device AxisStatus adds actual energized/phase/ready/reference and hold policy/readback. `FocusConfigAt` records actual CONFIG GET FOCUS receipt; desired file values never become confirmed readback automatically.
- Focus config defaults:100000mHz normal,20000mHz fine, max200000mHz, acceleration200000mHz/s; AUTO_OFF500ms, phase settle20ms, max finite displacement20 halfsteps. Increasing the actual bound requires explicit authorized configuration while disarmed. Finite100 is unavailable at the default bound.
- FOCUS MOVE/TO require the same owner's current FOCUS lease; competitors receive BUSY/NOT_READY, not an execution queue. MOVE_TO also needs explicit reference. Both operations check absolute displacement against actual confirmed bound without int64 overflow.
- STOP MOUNT targets RA/DEC generations, pending work, leases and active operations only. STOP FOCUS targets FOCUS. STOP ALL/ESTOP/DISARM retain all-channel semantics. Common transport/session faults remain global.
- WASD adds a fifth stable `/focus` identity lane and independent channel permission/quarantine. QE preempts its own finite operation by releasing its lease (wire STOP FOCUS), awaiting confirmed cleanup, then acquiring a fresh lease and submitting RATE only for still-current input. Finite DONE releases the lease when no user input remains. No late replay of unknown commands.
- Explicit STOP_AXIS uses the independent safety identity/dispatcher. Owned FOCUS release keeps the `/focus` lease owner but uses a dedicated bounded cleanup worker/mutex, so it can bypass a blocked finite admission. Its higher request ID intentionally supersedes any lower request that was not yet admitted (STALE means no execution); already-admitted lower requests remain deduplicated and tracked. No unknown command is retried with a fresh ID.
- Focus-only stale/disable stream transitions are sticky before latest-slot coalescing and revoke FOCUS only. Unknown future axis enums are ignored; common link/fault/epoch changes still revoke all.

## Evidence

Backend/proto/generated/device/WASD client/control/config and manifests are explicitly source-frozen. Independent focused evidence is green:

- `raw/validation-wasd-first.log`: first actual cross-layer WASD FOCUS cases.
- `raw/validation-mount-reference-pending.log`: STOP MOUNT preserves pending FOCUS RATE/MOVE admission and its lease while revoking RA/DEC.
- `raw/validation-wasd-priority.log`: an already-admitted finite MOVE with held ordinary response is stopped by explicit STOP FOCUS or owned lease release before unblocking that response. RA tracking and a subsequently acquired foreign FOCUS owner remain protected from late cleanup/Close.

The first executions of the priority cases already contained the fixes; no failing-run claim is made. Kepler serial/model and Hubble UI/CLI have separate frozen-source evidence. Halley owns one final full/race/vet aggregate; Tycho owns immutable local binary build and ABI audit. These final reports are pending. No physical proof or hardware execution is claimed. Earlier release/focus-fix artifacts remain immutable.
