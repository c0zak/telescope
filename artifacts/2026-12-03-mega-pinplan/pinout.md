# Mega2560R3: пересмотр распиновки

**Current no-D42 patch:** D42 unused; nFAULT pull-ups к штатному 5V. Старые 0843/27-case STEP данные ниже historical, новый 74d5 binding/scoped 7 AVR PASS. RA45/DEC2/EN24/27/FOCUS unchanged, NTC/PWM reserve.

**CURRENT NO-D42: SCOPED LOCAL SIM 7 PASS; THERMAL RESERVE**,03.12.2026. STEP+pins теперь реализуются в firmware 1.3.0: RA D45/Timer5, DEC D2/Timer3, выбран NormalTimer SET/CLEAR, не Fast PWM. CurrentELF 0843 прошёл27 functional AVR SIM; partial coverage/model limits в STATE; аппаратное подключение/flash не выполнялись. NTC/heater PWM остаются только резервом. [Current STATE](../2026-12-03-mega-no-d42/STATE.md).

## Рекомендуемая таблица

| Сигнал | Arduino Mega | MCU / функция |
|---|---|---|
| RA STEP |D45 |PL4 / OC5B, Timer5 |
| RA DIR / EN active LOW |D23 / D24 |PA1 / PA2 |
| DEC STEP |D2 |PE4 / OC3B, Timer3 |
| DEC DIR / EN active LOW |D26 / D27 |PA4 / PA5 |
| FOCUS IN1/IN2/IN3/IN4 |D37/D36/D35/D34 |PC0/PC1/PC2/PC3 |
| nFAULT pull-ups двух DRV8825 |штатный 5V |два отдельных 4.7 кОм; D42/PL7 unused |
| Обогрев1 PWM |D6 |PH3 / OC4A |
| Обогрев2 PWM |D7 |PH4 / OC4B |
| NTC1..6 |A0..A5 |PF0..PF5 / ADC0..ADC5 |
| FTDI UART0 RX/TX |D0/D1 |PE0/PE1, резерв связи |
| Резерв I2C SDA/SCL |D20/D21 |PD1/PD0 |
| Резерв SPI |D50..D53 |PB3..PB0 |

D13/LED не используется. Прежние STEP D22/D25 освобождаются. D5/OC3A и D46/OC5A оставляем неиспользуемыми: каналы A резервируются под TOP частоты осей. D2 занят STEP; D3/D18/D19/D20/D21 сохраняют возможность внешних IRQ при отсутствии интерфейсного конфликта. Энкодеры этим планом не добавляются.

D42/PL7 больше не источник HIGH: startup hook и reservation удалены по новой пользовательской правке. От штатного5V к nFAULT каждого DRV8825 идёт **свой отдельный4.7кОм**. Это pull-ups FAULT, не ENABLE: **D24/D27 остаются отдельными active-LOW EN**. MCU не получает fault readback этой схемой. Физическое переподключение этим software этапом не выполнялось.

## Таймеры и предел аппаратного STEP

| Таймер | Назначение |
|---|---|
| Timer0 |Системное время Arduino, сохраняется |
| Timer1 |Прежний128мкс tick: FOCUS/safety/scheduler |
| Timer2 |Резерв |
| Timer3 |Независимый STEP DEC |
| Timer4 |Два heater PWM: общий carrier, независимые duty |
| Timer5 |Независимый STEP RA |

Текущий выбранный backend — **NormalTimer**, prescale8: SET→riseISR→hardware CLEAR→fallISR/rearm;2 IRQ/step, programmed HIGH 257us. Timer1 fractional DDS/ramp/PULSE сохраняется, crossing interpolation+fixed 256us lookahead. Предложенный ранее FastPWM/double-buffered TOP не является текущей реализацией.

Это WIP backend, **не physical waveform proof и не zero-CPU**. Приёмка обязана подтвердить, что реализация способна сохранить дробные/очень низкие скорости до1мГц (нужен extended-period/fallback scheduler), точный finite count/DONE без лишнего STEP, ramp/реверс, PULSE/base restoration, DIR setup/hold и STOP при HIGH. GPIO↔OC переключение не должно создавать паразитный фронт. STEP D45/PL4 использует masked PORTL access, unused PL7 сохраняется без forcing HIGH/LOW. Новый scoped 7 AVR gate PASS, включая input/default seeds и 4 foreignDDR/latchstates; старый D42-HIGH proof historical.

## Температура и обогрев

Шесть NTC помещаются во встроенный10-битный ADC, внешний ADC не требуется; A6..A15 остаются резервом. Опрос — последовательно/неблокирующе в foreground, не в STEP ISR. Тип NTC, номиналы делителей, коэффициенты/калибровка и требуемая точность пока не заданы. MOSFET-модули/нагреватели и частота PWM также не выбраны; два heater channels используют одну частоту Timer4.

Требования будущей реализации: heater duty0 при старте/DISARM/ESTOP/link loss/fault; неисправный или устаревший датчик выключает связанный обогрев. Нужны внешние gate pull-down, безопасное disabled-state EN и STEP LOW при reset. GPIO не питает нагреватели, силовое напряжение не подаётся на ADC.

Вариант RA D11/OC1A, DEC D5/OC3A и heaters D44/D45/Timer5 тоже возможен, но потребует переноса текущего Timer1 scheduler и менее удобен для buffered-TOP/fixed-HIGH STEP. Предложенная таблица сохраняет Timer1; производительность будущего backend ещё не измерена.

Источники: [официальный Mega pinout](https://docs.arduino.cc/resources/pinouts/A000067-full-pinout.pdf), [Arduino AVR core Mega variant](../../.local-tools/arduino/data/packages/arduino/hardware/avr/1.8.8/variants/mega/pins_arduino.h), [Microchip ATmega2560 §17.9.2–17.9.3](https://www.microchip.com/bin/mchp/product-ds.ATmega2560.pdf). Текущий Timer1: [EQ3Controller.ino](../../firmware/EQ3Controller/EQ3Controller.ino), pulse guards: [Config.h](../../firmware/EQ3Controller/Config.h).

Historical with-D42 STEP 0843 evidence: [STATE](../2026-12-03-mega-no-d42/STATE.md), [actual27-case acceptance](../2026-12-03-mega-step/testing/validation.md), [v3 CPU comparison](../2026-12-03-mega-step/build/cpu-summary.md). IRQ fraction выросла39.2538→44.1750%, CPU improvement не заявляется; NTC/heaterPWM остаются резервом.
