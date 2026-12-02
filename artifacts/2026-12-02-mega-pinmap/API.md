# Mega 1.2.1: electrical profile и неизменный API

Source contract: [decisions.md](decisions.md), [PROTOCOL.md](../../firmware/docs/PROTOCOL.md). Mount/mountctl 1.2.1, WASD 0.2.2 metadata, firmware 1.2.1/protocol 1/INFO boardMEGA2560. Scoped profile/race PASS; current final firmware/resource/full-suite/build/review ещё ожидаются. Только LOCAL/SYNTHETIC, новая версия не загружена.

## Закрытые profiles

| Firmware | INFO board | FOCUS | Роль |
|---|---|---|---|
|1.0.0|UNO|0|Legacy RA/DEC|
|1.1.0|UNO|1|Legacy Uno FOCUS|
|1.2.1|MEGA2560|1|Текущая PA/PC pinmap + independent D42|

**Mega 1.2.0 не поддерживается:** это прежняя H/B/E/G pinmap, никогда не загружавшийся candidate. Совпадения board/proto недостаточно; retired 1.2.0 отвергается BOOT/profile guard до PING, без перехода к arbitrary firmware. BOOT/HELLO имеют proto/fw без board; INFO exactboard проверяется до PING, pinned CAPS до Ready. NewSimulator/NewMegaSimulator default 1.2.1; factories Uno 1.0/1.1 сохранены для compatibility tests.

Typed protobuf/API/units/leases/ref/stops/FOCUS holding не меняются. SYSTEM outputs — logical STEP/DIR/EN bitfield, не PORTA: initial disabled36, после движения DIR bits могут сохраняться (например54=EN36+DIR18). Координаты FOCUS — conditional electrical halfsteps, не мм; finite20/позиционная reference/owned preemption правила прежние.

## Новая электрика не создаёт API

Motor mapping — [wiring.md](wiring.md). D42/PL7 — постоянно reserved pure logical HIGH после early firmware init, не ENABLE/питание и не safety actuator. PL0–PL6 сохраняются; ARM/DISARM/ESTOP/fault/STOP его не переключают. Нет нового Serial command, protobuf field, UI button или config setter. D28/PA6 свободен. HIGH в reset/bootloader не гарантируется firmware; внешний pull-up при необходимости — отдельное аппаратное решение, не текущая выполненная операция.

Старые artifacts2026-12-02-mega и FOCUS immutable. Новые hashes/metrics только из current 1.2.1 reports; прошлые20/20 и размеры не переименовываются в новый PASS. Actual Mega USB identity/by-id неизвестны, target/Serial/upload/hardware NOT PERFORMED.
