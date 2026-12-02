# Mount Service: требования и приёмка

Дата: 02.12.2026. Полный scope: [MOUNT_SERVICE.md](../../MOUNT_SERVICE.md), согласованные уточнения: [decisions.md](decisions.md). Ниже — проверяемые группы. Итоговое программное подтверждение — [validation.md](validation.md), Serial/PTY — [serial.md](serial.md), static build audit — [binaries.md](binaries.md). Это отдельные уровни доказательств: target STATIONARY выполнен позднее отдельно; PHYSICAL movement/optics не выполнялись.

| ID | Требование | Как подтверждается |
|---|---|---|
| M01 | Uno protocol1.0, single exclusive Serial owner, explicit verified-device config, no PING before HELLO/INFO, no autoARM | Codec/PTY/identity/lock tests; отдельный stationary readback |
| M02 | Window1, async session/request matching, heartbeat independent of clients/finite/slow subscribers | PTY dispatcher/flood/async tests |
| M03 | All mutations keyed client/request/expected service UUID; same body current same-op/no newSerial; conflict/STALE/highwater/pinned bounded cache | API/actor/idempotency/restart/eviction tests |
| M04 | Manual token/generation invalidated before serial dispatch; no stale rate/keypress after release/expiry/STOP | Queued-race/PTY tests |
| M05 | Healthy normal manual release restores prior uncancelled RA intent after manual stop; DEC idle | Actor/lease tests |
| M06 | StopAxis(RA) clears tracking intent; StopAxis(DEC) does not; safety/link/reset/restart/UNCERTAIN clear intent | Tracking/manual interleaving tests |
| M07 | StartTracking requires valid session/no fault/explicitARM/no RA finite/lease; autoENABLE+settle allowed, no autoARM; DEC NOT_READY separately | Actor/device tests, accepted target vs rate |
| M08 | StopTracking affects only RA/correction/intent, retainsEN, noDEC/futurechannel change | Actor/PTY tests |
| M09 | Client timeout not UNCERTAIN by itself; Serial unknown boundary stops ALLTX/noLF/noPING; guaranteed parser-reset recovery/newsession/no autoreplay | Partial I/O/timeout/reset PTY tests |
| M10 | ConfigDESIRED/CONFIRMED/UNKNOWN per Session; available readback; bounds only same-session acknowledged SET; no dangerous autoapply | Config/session/provenance tests |
| M11 | Typed gRPC/private Unixsocket, bounded read-only subscriptions, mountctl onlyAPI, no rawSerial API | gRPC/CLI/subscriber tests |
| M12 | PureGoCGO 0 linuxamd64 daemon+CLI forjumper, no targetcompilers/protoc/runtimepackage install | Binary audit+separate target smoke |
| M13 | Reproducible proto generation, Go clients/config/systemd template/logging/docs/INDI mapping | Generation/build/source review |
| M14 | No WASDGUI/INDIdriver/camera processing/firmware changes/DB/remoteTCP | Scope/source review |
| M15 | No unapproved realport/motion; software tests without Arduino, no falsephysical claims | Software vs stationary/physical evidence kept separate |

Tests/race/vet/build и generator версии фиксируют владельцы code/toolchain/validation. На момент local freeze реальный Serial этой реализацией не открывался; планировавшийся stationary этап только после явного подтверждения оператора и назначения исполнителя координатором, без ARM/motion. INDI/PHD2 compatibility и механика не заявляются до реальных адаптеров/испытаний.

Историческое ночное распоряжение: оборудование пользователь отключает, работа продолжается только на синтетике. В тот момент target hardware/deploy/Serial NOT PERFORMED; read-only inventory в environment исторический. Утренний runbook — план после возвращения и явного подтверждения оператора, с распределением исполнения координатором, не автоматический schedule.

Safety exhaustion fallback не обещает operation receipt отклонённому запросу: системный ESTOP latch может сработать отдельно от admission. При failed latch с закрытым adapter требуется restart. Partial-write recovery с гарантированным parser reset/new session проверяется отдельно; ни то ни другое не является физическим STOP proof.

Итог software: full tests, full race, vet и native SYNTHETIC CLI/daemon workflow PASS на зафиксированных binaries из binaries.md. M01–M11/M13 подтверждены в программном объёме validation/serial/review; M12 на local freeze — static portability PASS без target запуска. M14 — сохранённые границы source review; M15 на local freeze — аппаратные действия не выполнялись. Программные строки не заменяют отдельный аппаратный результат.

Дополнительный уровень STATIONARY: [hardware-stationary.md](hardware-stationary.md) — PASS на jumper после явного подтверждения оператора, реальные identity/readback/heartbeat/Unix API/cleanup без ARM/движений. HELLO и shutdown DISARM изменяют управляющее состояние, поэтому wire не строго read-only. M01/M02/M10–M12 получили этот ограниченный интеграционный результат; остальные motion/lease/recovery-сценарии остаются SYNTHETIC. PHYSICAL movement/GPIO/optics NOT PERFORMED.
