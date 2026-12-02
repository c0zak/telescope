# WASD independent acceptance plan

Owner: Halley. Historical planning note; completed evidence and exact limits are in [validation.md](validation.md).


Execution is local and synthetic only. Production Mount Service and firmware are read-only. No SSH, real Serial/camera endpoint, hardware command, target process or package installation belongs to this task. Real Fyne/Ubuntu event verification belongs to Hubble and must be cited separately from these backend tests. Canon: `WASD.md`, `decisions.md`, `requirements.md` (W01–W18).

Planned backend acceptance through a private Unix gRPC fixture, after constructor/API agreement with Cassini:

1. Startup performs reads only. Manual enable requires explicit operator ARM and axis ENABLE readiness before any lease/rate; a normal key release keeps manual permission and uses the service lease-release policy.
2. Each axis has independent pressed/opposed state, lease and release. DEC-only movement never cancels RA tracking. Both Shift keys jointly select precision mode; releasing one while the other is held remains precise. Auto-repeat does not dispatch duplicate motion.
3. Delayed lease acquisition after key release/focus loss/manual disable is cleaned up without stale RATE. Latest desired state wins under delayed RPC and command backlog remains bounded. Release/STOP has priority over starting fresh movement.
4. Held/repeated STOP, focus regain and subsequent keys cannot revive prior motion; only the approved fresh-manual-enable policy permits a new start. STOP blocks held keys until release/new press; focus loss also clears manual permission and focus return alone cannot re-enable it.
5. Stale state during motion disables manual permission and ceases renewals; release is attempted when the transport permits. No old held keys or token replay after reconnect, epoch/session change or fault.
6. A synthetic daemon workflow exercises the actual client/controller/lease contract, explicitly confirming simulated identity before any mutation. It does not replace real GUI event verification or physical tests.

Final verification: sequential offline/read-only module tests, race detector and vet after owner freeze; build/artifact hashes and observed limitations recorded. Focused failures are preserved and classified before final aggregate runs. No production edits by this tester.
