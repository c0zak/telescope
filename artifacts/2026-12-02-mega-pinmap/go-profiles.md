# Go profile revision for the approved Mega pinmap

The new electrically distinct candidate uses firmware1.2.1 / protocol1 / INFO boardMEGA2560. Exact accepted profiles now are:

|Firmware|Board|Focus|
|---|---|---|
|1.0.0|UNO|0|
|1.1.0|UNO|1|
|1.2.1|MEGA2560|1|

The never-uploaded Mega1.2.0 candidate is deliberately retired. Its BOOT literal is rejected by the decoder and closed profile selector before HELLO, PING or actuator commands. It is not silently aliased to the new wiring. The older `2026-12-02-mega` source/build/test artifacts remain historical evidence only.

`NewSimulator()` and `NewMegaSimulator()` now model1.2.1. Explicit Uno focus/legacy constructors remain available. No port path, USB serial or by-id value is guessed. BOOT and HELLO keep their existing firmware/protocol schema; INFO must verify the exact board before PING, and CAPS must match before Ready.

Mount Service/mountctl constants and build metadata use1.2.1, WASD0.2.2. Protobuf/API, GUI/input, stop domains, leases and motor behavior are unchanged on the Go side. A separately discussed constant HIGH hardware output does not create an API/control channel; its physical behavior is owned by firmware and the operator's pending decision.

Go source/manifests are explicitly frozen after focused `-race` PASS (2.265s), including retained simulator/FOCUS behavior and retired1.2.0 marker rejection: [raw log](raw/serial-profiles-race.log). Independent literal-BOOT zero-wire and cross-layer/final aggregate evidence is pending Halley. Final firmware candidate and build readiness remain coordinated separately while hardware decisions are outstanding.

No SSH, physical device, reset, flash, target copy, motor motion or network-setting operation was performed.
