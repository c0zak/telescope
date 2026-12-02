# Mega 2560 Rev3: pin mapping для будущего подключения

**Контракт source, не выполненная аппаратная операция.** Периферия отключена; ничего не подключалось, не переключалось и не прошивалось. Все новые проверки LOCAL/SYNTHETIC. Будущая проверка проводов/платы/питания требует отдельного GO пользователя.

| Сигнал | Arduino label | ATmega2560 bit |
|---|---|---|
|RA STEP|D8|PH5|
|RA DIR|D9|PH6|
|RA EN (LOW active)|D10|PB4|
|DEC STEP|D11|PB5|
|DEC DIR|D12|PB6|
|DEC EN (LOW active)|D13|PB7|
|FOCUS IN1|D2|PE4|
|FOCUS IN2|D3|PE5|
|FOCUS IN3|D4|PG5|
|FOCUS IN4|D7|PH4|

Внешние Arduino labels сохранены, внутренние PORT bits отличаются от Uno. Masked HAL пишет только назначенные B/H/E/G bits, устанавливает безопасные latch до DDR, сохраняет остальные GPIO и UART0. EN-port обновляется первым; emergency устанавливает оба EN HIGH и снимает все четыре coil bits. Точный source/protocol: [PROTOCOL.md](../../firmware/docs/PROTOCOL.md).

Coils размещены на трёх физических портах: обновление — последовательные инструкции, а не одна атомарная запись всех обмоток. Current Mega ELF 20/20 SIM phase accounting учитывает завершённое обновление ISR и сохраняет raw port traces; это не измерение реальных промежуточных напряжений. Timer0 не меняется. Mega1280 mapping не реализован.

Mega Serial path/VID:PID/serial неизвестны. В будущей inventory нужно определить именно фактически подключённую Mega; использовать Uno by-id как установленный Mega address нельзя. Прежняя схема питания FOCUS/ULN2003 описана в [WASD_FOCUS.md](../../WASD_FOCUS.md); этот перенос не доказывает направление, механику, фазовые напряжения, ток или нагрузку и не разрешает физический тест.
