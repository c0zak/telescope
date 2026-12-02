# Mega pinmap: утверждённые решения

Источник: новая authoritative таблица пользователя Uno→Mega. Версии и closed-profile policy ниже выбраны координатором для различения электрических профилей; это не выдуманные цитаты пользователя.

## Новая таблица

Целевая плата: Arduino Mega 2560 Rev3 / ATmega2560,16MHz. Mapping AVR bits сверено Кеплером с установленным Arduino core, не измерено на физической плате.

| Сигнал | Прежний Uno label | Новый Mega label | ATmega2560 bit |
|---|---:|---:|---|
|RA STEP|D8|D22|PA0|
|RA DIR|D9|D23|PA1|
|RA EN|D10|D24|PA2|
|DEC STEP|D11|D25|PA3|
|DEC DIR|D12|D26|PA4|
|DEC EN|D13|D27|PA5|
|FOCUS IN1|D2|D37|PC0|
|FOCUS IN2|D3|D36|PC1|
|FOCUS IN3|D4|D35|PC2|
|FOCUS IN4|D7|D34|PC3|

RA/DEC ENABLE остаётся active LOW. Указываются Arduino labels, не позиции контактов на произвольном разъёме. Новая разводка не включает D13/встроенный LED/bootloader LED-путь в motor outputs. D0/D1 не заняты моторами и остаются UART; D5/D6/A0–A5 также свободны по новой схеме. Arduino labels A0–A5 не следует путать с AVR bits PA0–PA5: последние в этой таблице соответствуют D22–D27. Mega USB by-id/VID:PID/serial неизвестны до будущей разрешённой inventory.

## Версии и совместимость

- Firmware 1.2.1 / protocol 1 / INFO board=MEGA2560 — новый electrical profile.
- Mount Service/mountctl 1.2.1 принимает только exact Uno 1.0.0/UNO/focus0, Uno 1.1.0/UNO/focus1 и Mega 1.2.1/MEGA2560/focus1 profiles.
- Старый Mega 1.2.0 с прежними D8–D13/D2–D7 не принимается: rejected до первого PING. Старый candidate не загружался; его source/ELF/HEX/raw — immutable history, не текущая pinmap.
- BOOT/HELLO сохраняют прежнюю форму proto/fw без board field; exact board проверяется только в INFO до PING, CAPS — до Ready. Новых protobuf/Serial полей ради pinmap нет.
- WASD 0.2.2 — metadata release; API/UI/motion/lease/ref/holding logic не меняются.

Timer1 CTC 128us/16MHz, logical wire outputs и RADEC/FOCUS semantics сохраняются. Физические PORTA/PORTC не подменяют logical шестибитное SYSTEM outputs. Все новые build/resource/regression proofs требуют current 1.2.1 hashes; старые metrics 1.2.0 не выдаются за новый gate.

## Baseline и границы

Immutable old Mega 1.2.0 ELF `8820579e86ff5789e1403d28153ef6f92005460ad93fb1fb8b0120854df6170d`, app HEX `fa89d27ff6c16bb576f3646b11fa6350b3cbef0f6538f60fc2b25f81d620c7ec`. Предыдущие mega/FOCUS artifacts/raw не переписываются.

**ALL LOCAL/SYNTHETIC.** Никаких SSH, Serial/device opens, reset/upload/flash, target GUI/staging, подключения или аппаратных испытаний. Новая таблица не означает выполненного переподключения. Физические направления/напряжения/разводка NOT PERFORMED. Новое аппаратное окно — только отдельный явный GO пользователя; текущий scope только pinmap patch без дополнительных features.

## Уточнение v2: независимый логический HIGH

**Дополнительное требование пользователя:** выделить один пин «под общую подтяжку приводов», уточнено «вообще независим, чисто логический пин»; со старта HIGH. Это не выход питания двигателей, не ENABLE и не новый safety actuator.

**Выбор координатора:** D42=PL7, подтверждён Кеплером по установленному core и официальному pinout; это обычный GPIO без UART/I2C/SPI/PWM/IRQ роли. Предварительный D28 отменён, D28/PA6 остаётся свободным. D42 резервируется в проекте постоянно для этой роли. Нельзя обещать, что физически он «никогда не понадобится» другим будущим идеям; обещание — не переиспользовать его в рамках данного проекта без явного изменения договорённости.

Firmware 1.2.1 сохраняет PL0–PL6 и устанавливает только PORTL7 latch HIGH **до** DDRL7 output при самой ранней инициализации firmware. Затем ARM/DISARM/ESTOP/fault/STOP и прочие runtime состояния не переключают D42: он остаётся независимо HIGH. Нового API/Serial/UI control field нет. Это часть ещё не выпущенного candidate1.2.1 вместе с новой motor pinmap, без других функций.

До начала firmware, при reset/bootloader GPIO может быть входом: HIGH с момента подачи питания этим кодом не гарантируется. Если требуется HIGH и в этот интервал, нужна внешняя pull-up по отдельной аппаратной схеме/проверке. Никакая внешняя подтяжка сейчас не подключается и не проверяется. Всё LOCAL/SYNTHETIC, аппаратных действий нет.
