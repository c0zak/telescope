# Mega2560: независимое ревью

Вера Рубин, 02.12.2026. **PASS — локально подготовленный Mega2560R3 candidate, только SYNTHETIC.** Обязательных открытых findings нет. Firmware и host binaries не загружались/не запускались на target, реальная разводка/плата/движение не проверялись. Reviewer читал локальные source/raw и сверял hashes; новых tests, SSH, Serial/device opens, GUI/hardware inputs, reset/flash или subagents не выполнял. Изменял только этот отчёт.

## HAL и race safety

Канон decisions.md прочитан. BoardConfig.h mapping: RA D8/D9/D10 → PH5/PH6/PB4; DEC D11/D12/D13 → PB5/PB6/PB7; Focus D2/D3/D4/D7 → PE4/PE5/PG5/PH4. Logical wire outputs отделены от физических registers. Board guard принимает ATmega2560 и сохранённый ATmega328P профиль, запрещает неизвестный AVR/Mega1280;16MHz обязателен.

Normal BoardIO masks: PB F0, PH70, PE30, PG20. Shared PORTH обновляет RA bits5/6 и Focus4 одной masked записью. Emergency PB OR90 снимает ENABLE LOW RA/DEC, PH очищает только Focus4 и сохраняет RA STEP/DIR для pulse drain, PE/PG очищают только Focus masks. boardBegin сначала ставит безопасные latches, затем DDR OR masks; посторонние bits сохраняются. Timer1 channels отключены в TCCR1A, tick128us сохранён.

Дополнительно перечислены все production PORT/DDR/digitalWrite/pinMode/board* occurrences. Рабочие GPIO calls существуют только в Timer1 ISR (boardWrite/timing emergency) и UART0 RX ISR (RX emergency), обычные nonnested ISR без ISR_NOBLOCK/sei. Foreground ENABLE/STOP/DISARM/fail обновляют Motion state под EQ3_ATOMIC/F_ATOMIC, PORTH не пишут. Единственный foreground boardBegin — setup до разрешения собственного Timer1/UART0. Следовательно foreground→ISR lost-update пути для shared PH не найдено.

## Actual Mega model и ресурсные доказательства

Прочитан mega_acceptance.cpp: ELF AVR/e_flags AVR6 проверяются, используется atmega2560, обязательны address_size3/RAMSTART0x200/RAMEND0x21ff/FLASHEND0x3ffff. IRQ Timer1=17 и USART0_RX=25 сверены с локальными avr-libc headers; physical hooks RA/DEC H/H/B/B/B/B с bits5/6/4/5/6/7. SP sampling использует фактическую SRAM geometry и run_cycle_limit=1, а не Uno2303. Focus читает PE4/PE5/PG5/PH4, logical phase encoding не выдаётся за raw PORTD.

Exact current manifest raw/firmware-release-manifest.json: ELF `8820579e86ff5789e1403d28153ef6f92005460ad93fb1fb8b0120854df6170d`, application HEX `fa89d27ff6c16bb576f3646b11fa6350b3cbef0f6538f60fc2b25f81d620c7ec`. Сами оба файла и все source/harness entries совпали при read-only SHA сверке.

raw/firmware-avr-instruction.log завершён SUMMARY20 cases/0 failures, release summary содержит20 cases. Flash30848/253952 bytes, static SRAM1260/8192, maximum sampled stack421/min gap6510 bytes, maximum observed ISR1477/2048 cycles, STATUS406.613ms, pending-to-ISR-entry872 cycles. Aggregate maxima/minima сверены с per-case metrics. Ресурсного blocker в покрытых сценариях не найдено.

Preservation fixture seeds unrelated PORT/DDR bits в B/H/E/G и проверяет concurrent movement, ESTOP и UART RX fault; raw per-port writes сохранены. TIMING injection происходит строго перед уникальным actual ELF SBIS pending-check: PC22956/flag2; после fault coilsLOW и ENHIGH. STOP trace показывает actual function entry RA_HIGH=1 и сохранённый полный in-flight pulse243.188us. Первый неудачный injection/alignment и coarse draft результаты сохранены отдельно, не подменяют final instruction-level proof.

Ограничения: SP sampled на instruction boundaries, не canary/formal maximum; ISR/latency — observed covered paths, не WCET. Focus sampler берёт stable state на ISR exit, не доказывает отсутствие кратких sub-ISR transient multiport states. UART simavr использует документированный one-shot UDRE bootstrap, bootloader не исполняется. Электрическое качество coils и механика не измерены.

## Host profile и Go regression gates

Прочитаны profiles.go, adapter/codec/simulator delta и negative cases. Закрытые profiles:1.0/UNO/focus0,1.1/UNO/focus1,1.2/MEGA2560/focus1, protocol1. BOOT/HELLO несут exact fw/proto, INFO — exact board; оба identity replies проверяются до identified/PING. Неизвестные board/version/protocol и mismatched triples не становятся READY. CAPS exact schema сохранена. Mega by-id/VID:PID не выдуманы. Documentation wording про board-in-BOOT/HELLO уточнено владельцем, лишнее wire поле не добавлялось.

raw/serial-profiles-race.log PASS2.320s подтверждает retained Uno и Mega, wrongboard1.2/UNO/MEGA1280/NANO и1.1/MEGA2560 до heartbeat. Шесть authoritative raw/validation-final-{mount-service,wasd}-{tests,race,vet}.log EXIT0: Mount7.869/10.040/0.294s, WASD24.780/27.690/0.322s. validation-source-manifest.json85entries, rehash mismatches0. Build frozen44 production entries также mismatches0. Go/UI semantics не расширялись за рамки board profile/version metadata; synthetic private cross-layer workflows отделены от физических испытаний.

## Exact local builds

| Binary | Version | Bytes | SHA256 |
|---|---|---:|---|
| mount-service |1.2.0|15978598|6675b2df346cc78b0d76bbee6b834375b0895051398e920660d2496dccf8f858|
| mountctl |1.2.0|15514164|dea9d4306ea28350eafdeb432b58517a7b3393e28d4fb675c14135ef1f9ed230|
| WASD |0.2.1|38201752|b9a14f7757c3b92570a9e60d753b7e843be079d652b4dc0616c83a0d9c19fb0e|

Local binary hashes совпали с manifest. Owner6 help/version EXIT0, privateHOME чистый; normal daemon/GUI/API/Serial не открывались. Mount/CLI staticCGO0; WASD dynamicCGO1/X11, maxGLIBC2.38, no new strong imports/neededSONAMEs against FOCUS baseline39bf50. Это historical ABI preflight, не текущий target runtime proof.

Сохранённые raw/uno-focus-1.1.0.{elf,hex} и original firmware/.build/focus-uno файлы совпали с прежними `71eb9df9c958c6437d67a237bd71f2870416734c85aa302b11b06cd82d52f79d` / `0943692afb5dbb366627d00320991ca292b7d735231684174d1acebe7da09db8`. Предыдущие artifacts остаются отдельным baseline, его resource числа на Mega не переносились.

**Граница PASS:** подготовка и synthetic software/model evidence. Никаких SSH/staging/реальных GPIO/фаз под нагрузкой/разводки/движения или flash. Будущий аппаратный этап требует нового явного GO пользователя; этот verdict не разрешает upload.

## Финальная documentation consistency

Прочитаны current firmware implementation report, Go validation summary и Mega README/API/wiring/requirements/build/deployment summaries. Exact firmware/binary versions, board profile, resource numbers, phase-sampling limitation, legacy baseline и NOT uploaded/physical NOT PERFORMED согласованы. Локальные ссылки десяти основных MD проверены чтением: broken0. Minor wording о outputs36 передано владельцу: это initial disabled значение, DIR bits после движения могут сохраняться (например54); это не runtime/source blocker. Новых обязательных findings нет.
