# Mega2560R3: пересмотр распиновки

**PROPOSAL — NOT APPLIED**,03.12.2026. Только предложение для согласования: код, сборки, tests, SSH, GPIO и подключения не менялись. Предыдущее ПО1.2.1 эту таблицу не реализует.

## Рекомендуемая таблица

| Сигнал | Arduino Mega | MCU / функция |
|---|---|---|
| RA STEP |D45 |PL4 / OC5B, Timer5 |
| RA DIR / EN active LOW |D23 / D24 |PA1 / PA2 |
| DEC STEP |D2 |PE4 / OC3B, Timer3 |
| DEC DIR / EN active LOW |D26 / D27 |PA4 / PA5 |
| FOCUS IN1/IN2/IN3/IN4 |D37/D36/D35/D34 |PC0/PC1/PC2/PC3 |
| Общий HIGH для подтяжек nFAULT двух DRV8825 |D42 |PL7, постоянный выход HIGH; не ENABLE |
| Обогрев1 PWM |D6 |PH3 / OC4A |
| Обогрев2 PWM |D7 |PH4 / OC4B |
| NTC1..6 |A0..A5 |PF0..PF5 / ADC0..ADC5 |
| FTDI UART0 RX/TX |D0/D1 |PE0/PE1, резерв связи |
| Резерв I2C SDA/SCL |D20/D21 |PD1/PD0 |
| Резерв SPI |D50..D53 |PB3..PB0 |

D13/LED не используется. Прежние STEP D22/D25 освобождаются. D5/OC3A и D46/OC5A оставляем неиспользуемыми: каналы A резервируются под TOP частоты осей. D2 занят STEP; D3/D18/D19/D20/D21 сохраняют возможность внешних IRQ при отсутствии интерфейсного конфликта. Энкодеры этим планом не добавляются.

D42 — общий источник HIGH: от него к nFAULT каждого DRV8825 идёт **свой резистор4.7кОм**. Это подтяжки FAULT, не управление ENABLE: **D24/D27 остаются отдельными active-LOW EN**. При5V и двух одновременно LOW nFAULT суммарный ток через резисторы около2.13мА. D42 работает выходом и не даёт fault readback. Текущая прошивка не загружена; HIGH во время reset/bootloader этим назначением не гарантируется.

## Таймеры и предел аппаратного STEP

| Таймер | Назначение |
|---|---|
| Timer0 |Системное время Arduino, сохраняется |
| Timer1 |Прежний128мкс tick: FOCUS/safety/scheduler |
| Timer2 |Резерв |
| Timer3 |Независимый STEP DEC |
| Timer4 |Два heater PWM: общий carrier, независимые duty |
| Timer5 |Независимый STEP RA |

STEP на **OCnB** оставляет возможность Fast PWM с **double-buffered OCRnA как TOP**, а OCRnB — длительностью HIGH. Это удобнее ICRn как динамический TOP: ICRn не буферизирован, уменьшение TOP ниже TCNTn может пропустить совпадение. Простое CTC-toggle на A даёт50% duty и не обеспечивает короткий HIGH на очень низких скоростях; CTC также не имеет PWM double buffering.

Это резерв возможностей, **не готовый backend и не zero-CPU**. Будущая реализация обязана сохранить дробные/очень низкие скорости до1мГц (нужен extended-period/fallback scheduler), точный finite count/DONE без лишнего STEP, ramp/реверс, PULSE/base restoration, DIR setup/hold и STOP при HIGH. GPIO↔OC переключение не должно создавать паразитный фронт. D45 и D42 делят PORTL: все будущие операции RA обязаны сохранять PL7 HIGH; прежний HAL автоматически не подходит. Reset/bootloader HIGH не гарантируется.

## Температура и обогрев

Шесть NTC помещаются во встроенный10-битный ADC, внешний ADC не требуется; A6..A15 остаются резервом. Опрос — последовательно/неблокирующе в foreground, не в STEP ISR. Тип NTC, номиналы делителей, коэффициенты/калибровка и требуемая точность пока не заданы. MOSFET-модули/нагреватели и частота PWM также не выбраны; два heater channels используют одну частоту Timer4.

Требования будущей реализации: heater duty0 при старте/DISARM/ESTOP/link loss/fault; неисправный или устаревший датчик выключает связанный обогрев. Нужны внешние gate pull-down, безопасное disabled-state EN и STEP LOW при reset. GPIO не питает нагреватели, силовое напряжение не подаётся на ADC.

Вариант RA D11/OC1A, DEC D5/OC3A и heaters D44/D45/Timer5 тоже возможен, но потребует переноса текущего Timer1 scheduler и менее удобен для buffered-TOP/fixed-HIGH STEP. Предложенная таблица сохраняет Timer1; производительность будущего backend ещё не измерена.

Источники: [официальный Mega pinout](https://docs.arduino.cc/resources/pinouts/A000067-full-pinout.pdf), [Arduino AVR core Mega variant](../../.local-tools/arduino/data/packages/arduino/hardware/avr/1.8.8/variants/mega/pins_arduino.h), [Microchip ATmega2560 §17.9.2–17.9.3](https://www.microchip.com/bin/mchp/product-ds.ATmega2560.pdf). Текущий Timer1: [EQ3Controller.ino](../../firmware/EQ3Controller/EQ3Controller.ino), pulse guards: [Config.h](../../firmware/EQ3Controller/Config.h).
