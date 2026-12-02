# Mega 2560 Rev3: согласованный канон переноса

Источник: пользователь разрешил «переписывай под arduino mega, пока на синтетике» и подтвердил модель «2560r3». Остальные implementation assignments ниже переданы координатором, не выдаются за verbatim quotes пользователя.

## Целевая плата и версии

- Arduino Mega 2560 Rev3, ATmega2560. Поддержка Mega1280 не запрошена и не добавляется.
- Firmware 1.2.0, protocol 1, точная board identity `MEGA2560` только в INFO. BOOT/HELLO сохраняют прежний wire shape: fw1.2.0/proto1 без board field. Host сопоставляет точные BOOT/HELLO, затем INFO/board до первого PING; новый wire field не добавляется ради wording.
- Mount Service/mountctl 1.2.0 поддерживают новый Mega 1.2 profile и прежние Uno 1.0/Uno 1.1 profiles. Совместимость определять по точной identity/protocol/actual CAPS, без ослабления guard.
- WASD 0.2.1: новая release metadata; UI logic changes не планируются.
- Более крупная память не означает более быстрый CPU: целевой clock 16 MHz. Timer1 CTC 128 мкс сохраняется, ресурсные/timing выводы требуют нового измерения actual Mega ELF, а не переноса Uno чисел.

## Внешние labels и внутренний HAL

Сохраняются внешние pin labels: RA STEP/DIR/EN=D8/D9/D10; DEC=D11/D12/D13; FOCUS IN1/IN2/IN3/IN4=D2/D3/D4/D7. Это контракт исходников, **не фактически проверенная разводка/подключение Mega**. Аппаратные провода сейчас не меняются и не испытываются.

Внутри AVR pin mappings отличаются от Uno. Новый HAL использует masked writes портов H/B/E/G и UART0 vectors; затрагиваются только назначенные bits. Logical output bitfield на wire сохраняется: initial disabled RA/DEC outputs36 — не raw Mega PORT register; после движения DIR bits могут сохраняться при отключённых EN. Существующие Serial semantics/units/leases/ref/stops/FOCUS holding policy сохраняются, кроме явно необходимого board profile расширения.

## Измерения и legacy baseline

Кеплер ведёт firmware/HAL/native/actual Mega AVR simulation; Кассини — Serial profiles/simulator/Go identity; Галлей — независимые Go acceptance; Тихо Браге — build/audit после freeze; Вера Рубин — review. Документация следует фактическим handoff и evidence, не предполагаемому успеху.

Старый Uno FOCUS 1.1 ELF SHA256 `71eb9df9c958c6437d67a237bd71f2870416734c85aa302b11b06cd82d52f79d`, app HEX `0943692afb5dbb366627d00320991ca292b7d735231684174d1acebe7da09db8` — immutable baseline. Существующие FOCUS artifacts/raw, source snapshots и прежние releases не переписываются.

Новые Flash/SRAM/observed stack/ISR/UART/phase/STEP метрики получены на current Mega ELF/harness; final 20/20 SIM PASS, ограничения — в итоговом отчёте/raw summary. Все source/board mappings и regression proofs должны быть связаны с exact ELF/source hashes. Больший запас памяти не заменяет timing/regression проверки.

## Неизменная текущая граница

**Всё LOCAL/SYNTHETIC.** Никаких SSH, Serial/device opens, target GUI, reset/upload/flash, подключения платы или аппаратных tests до нового явного GO пользователя. Текущий перенос не разрешает новое аппаратное окно. Физические STEP/DIR/coils/направление/нагрузка/разводка NOT PERFORMED.

Mega Serial by-id/VID:PID/serial неизвестны: они появятся только после отдельной будущей фактической inventory. Не копировать Uno by-id в Mega example как найденное устройство. Никаких сетевых настроек, новых services/autostart/udev и расширения scope на другой Mega model.
