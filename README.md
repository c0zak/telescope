# Телескоп: текущая Mega

Начинать с [STATE.md](artifacts/2026-12-03-mega-cleanup/STATE.md). Платформа — Mega 2560R3 через FTDI; UART signature 1e9801 подтверждена, application MCU неизвестно, нашу firmware туда не загружали. Source 1.2.1/WASD0.2.2 — незавершённый candidate с неклассифицированным test failure. Новый STEP D45/D2 + PWM/6NTC plan ещё НЕ РЕАЛИЗОВАН.

- [Новый pin/timer plan](artifacts/2026-12-03-mega-pinplan/pinout.md): RA/DEC/FOCUS, два heater PWM, шесть NTC и два отдельных 4.7 кОм nFAULT pull-ups.
- [Firmware](firmware/README.md), [wire protocol](firmware/docs/PROTOCOL.md).
- [Mount Service](apps/mount-service/README.md): единственный Serial owner, private Unix gRPC.
- [WASD](apps/wasd/README.md): ручное управление через сервис.
- [Camera Split](apps/camera-split/README.md): отдельный worker, до 10 виртуальных outputs, поток остаётся при закрытии GUI.
- [Текущий candidate/evidence](artifacts/2026-12-02-mega-pinmap/README.md), [preserved WIP ELF/HEX](artifacts/2026-12-03-mega-cleanup/candidate/candidate.json).
- [Camera evidence](artifacts/2026-12-01-camera-split-fixes/README.md), [USB/devices](artifacts/2026-12-01-jumper-hardware/README.md).
- [История FIRST commit](artifacts/2026-12-03-mega-cleanup/history.md), [план SECOND](artifacts/2026-12-03-mega-cleanup/cleanup-plan.md).
- [AGENTS.md](AGENTS.md): правила и владение командой.

На этапе очистки аппаратные операции, upload и сбросы не выполнялись. Текущий этап — локальная очистка после snapshot; нормативные требования и приложение не меняются. Зависимости и команды локальной сборки/подготовленного runtime — в docs каждого приложения.
