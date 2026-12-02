# Текущее состояние телескопа — 03.12.2026

Короткая точка входа для продолжения после сокращения контекста. **Платформа — Arduino Mega2560R3, не ESP32. Новый pin/PWM/NTC plan ещё НЕ РЕАЛИЗОВАН. Current 1.2.1 не является полностью закрытым release.** В этом consolidation никаких hardware/git/delete действий нет.

## Реальная плата и UART

Mega через FTDI/UART0 отвечает: 02.12 в 23:58:22–23:58:23 MSK AVRDUDE прочитал ATmega2560 signature `1e9801`, exit0. Это basic bootloader/UART readiness, не проверка application/памяти/GPIO/моторов. **Нашу firmware на Mega не загружали; фактическое приложение MCU неизвестно.**

Пользователь подтвердил FTDI TX→D0/RX0, RX→D1/TX0, 5V→5V, общий GND и DTR→плёночный 100nF→RESET. По его сообщению других нагрузок не было. Это последняя аттестация, не новая сегодняшняя проверка. FTDI by-id `/dev/serial/by-id/usb-FTDI_USB__-__Serial-if00-port0` обозначает адаптер, не Mega; уникального serial у него не установлено, возможна коллизия. Перед будущим использованием нужна фактическая сверка, не слепое повторение пути.

[UART/signature report](../2026-12-02-mega-uart-check/report.md), [autoreset result](../2026-12-02-mega-uart-check/raw/autoreset-result.json). Flash/EEPROM/fuses не писались, erase не было.

## Актуальный pin plan — предложение, не source

| Назначение | План Mega |
|---|---|
|RA STEP / DIR / EN|D45 OC5B / D23 / D24|
|DEC STEP / DIR / EN|D2 OC3B / D26 / D27|
|FOCUS IN1/2/3/4|D37 / D36 / D35 / D34|
|Два heater PWM|D6 OC4A / D7 OC4B|
|Шесть NTC|A0–A5|
|HIGH для двух nFAULT pull-ups|D42 / PL7|

Timer1 — текущая timebase/FOCUS; предлагается Timer3 для DEC STEP, Timer5 для RA STEP, Timer4 для двух PWM. Это требует нового hardware-STEP backend и проверок, а не только смены номеров GPIO. Датчики/нагреватели/PWM backend сейчас не реализованы. [Полный актуальный pinout и timer rationale](../2026-12-03-mega-pinplan/pinout.md).

**nFAULT схема:** D42→отдельный 4.7кОм→nFAULT первого DRV8825; D42→другой 4.7кОм→nFAULT второго. Не один общий резистор, не прямое соединение fault outputs. Это pull-ups, **не ENABLE**: D24/D27 — отдельные active-LOW EN. D42 не читает fault; HIGH во время reset/bootloader firmware не гарантирует. Физическое подключение этой схемы не подтверждено readiness тестом.

## Что действительно в коде и проверено

- Source firmware **1.2.1** всё ещё использует RA STEP/DIR/EN=D22/23/24, DEC=D25/26/27, FOCUS=D37/36/35/34. D42/PL7 поднимается early `.init3` hook: latch HIGH до DDR, без переключения при ARM/DISARM/ESTOP/fault/STOP. Новые STEP D45/D2 и PWM/NTC в source отсутствуют.
- Последний полностью завершённый synthetic Mega baseline — **1.2.0 со старыми pins**, 20/20 actual AVR SIM + Go/build/review PASS; он не загружался. [Baseline](../2026-12-02-mega/README.md).
- Candidate **1.2.1** с PA/PC pinmap и D42 остался частично проверенным после пользовательского STOP. Scoped/host build PASS не означают complete release; firmware 21-case/resource gate не закрыт. [Candidate](../2026-12-02-mega-pinmap/README.md), [review](../2026-12-02-mega-pinmap/review.md), [host builds](../2026-12-02-mega-pinmap/binaries.md).
- Сохранён текущий **1.2.1 WIP / NOT VALIDATED**, не release: [descriptor и SHA256](candidate/candidate.json), [ELF](candidate/EQ3Controller-1.2.1-MEGA2560-wip.elf), [HEX](candidate/EQ3Controller-1.2.1-MEGA2560-wip.hex). Это preservation без нового build/test/upload и не замена завершённому baseline1.2.0.
- **WASD test failure сохранён, причина не классифицирована:** `TestCachedTelemetryExpiresWhileNextReadIsBlocked`. На отметке 1.2с observed manual allowed и отсутствовал release; спустя ещё 220мс новых RATE/renew не наблюдалось. Возможны fixture/deadline/in-flight Read completion либо реальный bug; расследование остановлено. **Не считать resolved или подтверждённым production safety-дефектом.** Последний полный WASD run EXIT1; повторная приёмка не завершена. [Exact failed run](../2026-12-02-mega-pinmap/raw/validation-final-wasd-tests.log). Прежние успешные versions не закрывают этот результат.

## Неактивная ESP32 ветка

ESP32-C6FH4 revision 0.1, 4MB Flash прошла только basic USB/ROM/FlashID и два небольших ROM reads; нашу firmware не загружали. [Диагностика](../2026-12-02-esp32-c6-check/report.md). ESP design сейчас оставлен/inactive, выбран Mega; SDK setup STOPPED/PARTIAL NOTREADY, не готовый toolchain или firmware. [Environment/STOP](../2026-12-02-esp32-c6-design/environment.md). Это история, не текущая платформа.

## Что сохраняется и порядок git/очистки

Camera Split, Mount Service и WASD — живые части проекта, сохраняются. AGENTS.md и владение командами не меняются. Текущая задача только локальная: никаких SSH/device/reset/flash или возобновления hardware по этому STATE.

Пользовательский порядок: **сначала сохранить эти артефакты → первый commit всей исторической source/artifact baseline → удалить не нужное Mega → второй commit**. До первого commit ничего не удалять. Toolchains/dependencies/downloads, binary/build caches и secrets исключаются из baseline commit по inventory; исторические source/artifacts должны попасть в него. Этот документ не утверждает, что stage/commit/delete уже выполнены: их выполняет назначенный координатором исполнитель отдельно.
