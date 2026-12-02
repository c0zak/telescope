# Mega new pinmap + D42: независимое ревью

Вера Рубин, 02.12.2026. **EARLY / финальный gate PENDING current firmware/resource и aggregate evidence.** Только локальные reads и этот отчёт; новых tests, SSH, Serial/device opens, GUI/hardware inputs, reset/flash/subagents нет. Старые Mega/FOCUS artifacts не меняются.

Прочитаны decisions.md v2, BoardConfig/BoardIO/ino, serial profiles/codec и новые pinmap harness paths. RA D22/23/24=PA0/1/2, DEC D25/26/27=PA3/4/5; Focus D37/36/35/34=PC0/1/2/3. Installed Mega core pins_arduino.h подтверждает labels; D42=PL7, NOT_ON_TIMER; D28=PA6 остаётся свободным. Analog labels A0..5 — другой порт F, не PA0..5.

Normal writes: PORTA mask3F и PORTC mask0F; emergency OR36 в A и clears C0F, сохраняя DIR/STEP drain и unrelated bits. DDRA3F/DDRC0F маски сохранены. Старые H/B/E/G actuator writes в Mega branch отсутствуют, Uno fallback отдельно guarded. PORTL7 latch HIGH записывается перед DDRL7 output; OR80 сохраняет PL0..6. Ни normal, ни DISARM/ESTOP/timing/RX fault runtime paths PORTL/DDRL не пишут. Ровно одна startup boardBegin assignment, D42 не является EN/power/safety actuator.

Early-init wording уточняется с владельцем: текущий boardBegin вызывается первым в setup, после Arduino init/constructors; init3 hook пока отсутствует. Это pending clarification сохранённого draft, не объявлено финальным source defect. Reset/bootloader HIGH не обещан; требование внешней pull-up в этом интервале — отдельный будущий hardware scope.

Host profiles закрыты: Uno1.0/1.1 +Mega1.2.1; bootMarker1.2.0 удалён из accepted set, negative test его отвергает до heartbeat. BoardMEGA2560 проверяется INFO до PING, CAPS schema без изменений. UI/schema/lease/ref логика не расширялась.

Новый mega_pinmap_acceptance.cpp использует actual A0..5 hooks, C0..3 phase decoding, PL7/DDR per-instruction observer и PL0..6 sentinel preservation. Mega geometry3bytePC/SRAM0x200..0x21ff/vector17/25 сохранены. Старый mega_acceptance.cpp — immutable previous profile harness, не текущие GPIO readers. high42 draft21cases содержит20PASS и1FAIL старого STOP alignment; пока не выдаётся за complete PASS. Ожидается final current-hash binding/evidence.

## Approved .init3 delta: source/disassembly review

Координатор утвердил минимальную Mega-only early hook. Current source/firmware-init3-objdump.txt прочитаны: init2 задаёт r1=0/SREG=0/SP21ff; hook0x5b4..0x5c4 содержит ровно LDS/ORI/STS PORTL010B и LDS/ORI/STS DDRL010A, затем fallthrough в __do_copy_data0x5c8. Нет CALL/RET, stack operations, global RAM, C++/WDT calls. r24 — startup scratch; r1/I flag не меняются, PL0..6 сохраняются OR80. BoardBegin повторно PORTL/DDRL не пишет. Early-init clarification CLOSED по source; финальное exact ELF/model trace binding pending. HIGH до reset/bootloader/init2 не требуется и не обещается.

## Host frozen build evidence

Три local binary bytes сверены SHA: Mount1.2.1 `5f5e0ec820b91eff028f6d1cbf6ae6dafca6f78b01f488fdb5b6ddd28514687e`15978598bytes; mountctl1.2.1 `ab057356501f970f04d37c3dd8fe43fc0a30d21d0c0a9f658d1edfa3461584d7`15514164bytes; WASD0.2.2 `1b3bd29329332db424b2ad02b23b2824155e14b86cd380a143313955b3d01d6f`38201752bytes. Build44production entries rehash mismatches0,6owner help/version EXIT0. Это local build/CLI gate, firmware readiness им не подменяется. Scoped serial-profiles-race.log2.265s PASS прочитан; final aggregate пока не объявлен.
