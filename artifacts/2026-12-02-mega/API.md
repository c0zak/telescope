# Mega: фактический board/profile contract

Сверено с [PROTOCOL.md](../../firmware/docs/PROTOCOL.md) и [go-profiles.md](go-profiles.md). Firmware 1.2.0/protocol 1 target MEGA2560; Mount/mountctl 1.2.0; WASD 0.2.1 metadata. Контракт source frozen и focused identity/race tests PASS; final full-suite/local build и current Mega resource proof PASS; review PASS. Только LOCAL/SYNTHETIC, никакого target/Serial/flash.

## Закрытые profiles

| Firmware | INFO board | CAPS FOCUS | Synthetic factory |
|---|---|---|---|
|1.0.0|UNO|0|NewLegacySimulator|
|1.1.0|UNO|1|NewUnoFocusSimulator|
|1.2.0|MEGA2560|1|NewSimulator / NewMegaSimulator (default)|

BOOT сохраняет `EVENT 0 0 BOOT EQ3Controller proto=1 fw=1.2.0`, HELLO — `HELLO proto=1 fw=1.2.0`. Board field в них нет. INFO содержит `proto=1 fw=1.2.0 board=MEGA2560`; точный профиль проверяется **до первого PING**, pinned CAPS — до Ready. Version/board/CAPS mismatch не становится fallback к произвольной плате. Mega1280/Nano и новый protocol/version не поддерживаются автоматически.

`--confirmed-firmware` описывает подтверждённую compatible firmware, но не отключает handshake/identity guard. USB VID/PID/by-id не являются firmware identity. Mega actual by-id неизвестен до будущей разрешённой inventory; Uno example нельзя выдавать за найденную Mega.

## Без изменений API и motion semantics

Generated protobuf, existing field/enum IDs и gRPC surface не меняются этим board port. Initial disabled logical SYSTEM outputs36 — прежнее шестибитное STEP/DIR/EN представление, не raw Mega PORTB. После движения DIR bits могут сохраняться при disabled EN: например54=EN36+DIR18 корректно и не означает включённые драйверы. FOCUS phase — логическое состояние прежней eight-phase последовательности.

RA/DEC STEP, FOCUS electrical halfsteps, rate units, finite bound 20, reference/lease/owned cancellation/STOP scopes/AUTO_OFF-HOLD остаются [FOCUS contract](../2026-12-02-focus/API.md). Space/STOP MOUNT только RA/DEC; STOP FOCUS только FOCUS; STOP ALL/ESTOP/DISARM — общий требуемый scope. WASD UI logic changes не планируются; обновляется metadata 0.2.1.

Local `mount-service --simulate` теперь выбирает Mega 1.2 по умолчанию, не реальную плату. Explicit old factories используются test owners для legacy profiles; нового CLI flag переключения profile не добавляется. CAPS focus0 по-прежнему отключает только FOCUS.

## Ресурсные границы

Новая память не ускоряет clock 16 MHz. Timer1 CTC 128 us и UART0 остаются источниками планирования/Serial, но actual Mega ELF требует собственных timing/stack/GPIO/UART measurements. Старые Uno ISR/stack gap не переносятся. Draft compile не использовался как runtime proof. Финальный current Mega ELF дал 20/20 AVR SIM; Flash 30848/static SRAM 1260, observed stack 421/minGap 6510, maxISR 1477/2048(injected fault path), STATUS 406.613мс. Полные raw manifests и ограничения — в README; это не physical/WCET claim.
