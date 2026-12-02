# Mega 1.2.1: текущая pinmap, не выполненное подключение

Таблица пользователя, AVR bits подтверждены установленным core владельцем firmware. **Не hardware proof:** периферия отключена, проводов/платы/напряжений мы не проверяли и не переподключали. Никаких SSH/device/reset/upload до нового явного GO.

| Сигнал | Arduino Mega | ATmega2560 |
|---|---|---|
|RA STEP / DIR / EN|D22 / D23 / D24|PA0 / PA1 / PA2|
|DEC STEP / DIR / EN|D25 / D26 / D27|PA3 / PA4 / PA5|
|FOCUS IN1 / IN2 / IN3 / IN4|D37 / D36 / D35 / D34|PC0 / PC1 / PC2 / PC3|
|Независимый logical HIGH|D42|PL7|

ENABLE RA/DEC — active LOW. HAL использует назначенные PA0–PA5 и PC0–PC3, сохраняя остальные port bits. Логические wire outputs не равны raw PORTA. Старые Mega 1.2.0 D8/D9/D10,D11/D12/D13,D2/D3/D4/D7 — retired history, новой firmware не соответствуют.

D42 latch HIGH устанавливается до DDRL7 output в early firmware init, PL0–PL6 сохраняются. После этого logical level независим от всех ARM/DISARM/ESTOP/fault/STOP состояний. Он не питает приводы и не управляет их ENABLE. D42 permanently reserved в проекте, не обещание любой возможной будущей схемы. D28 свободен. При reset/bootloader GPIO может быть входом: HIGH от момента подачи питания требует отдельной внешней подтяжки, если это нужно оператору. Сейчас она не монтируется/не тестируется.

D13 не motor output: встроенный LED/bootloader LED-путь не включён в разводку двигателя. D0/D1 остаются UART и не заняты motors; D5/D6 и Arduino A0–A5 свободны. Arduino A0–A5 не то же, что AVR PA0–PA5 (здесь D22–D27). Mega by-id/VID:PID/serial неизвестны до будущей фактической inventory; Uno address не подставляется.

Timer1 CTC128us/16MHz и движение RADEC/FOCUS сохраняются; новые GPIO/phase/ISR/resource proofs публикует владелец actual current ELF. Source или AVR SIM не доказывают реальное направление/нагрузку/питание/voltage. Новых hardware tests или автоматического flash по времени нет.
