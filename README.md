# Телескоп: текущая Mega

**Текущий hardware feedback: [OPERATOR_CONFIRMED — движение RA/DEC/FOCUS](artifacts/2026-12-03-mega-hardware/operator-confirmation.md).** Пользователь сообщил, что исправил проблемы соединений и двигателя фокусёра и подтвердил движение всех осей. Детали ремонта/точное время/измерения не сообщены; cachedTelemetry и calibration issues остаются открытыми.

Исходный [synthetic STATE до hardware этапа](artifacts/2026-12-03-mega-no-d42/STATE.md). D42/PL7 unused: startup HIGH удалён; два отдельных 4.7 кОм nFAULT pull-ups — к штатному 5V. RA45/DEC2, EN24/27, FOCUS, NormalTimer и API сохранены, NTC/PWM — резерв. Новый ELF 74d5/7 scoped SIM PASS; прежний 0843/27-case PASS — baseline с D42 HIGH. CachedTelemetry остаётся unresolved. Upload evidence теперь записано отдельно в [hardware/firmware report](artifacts/2026-12-03-mega-hardware/firmware/deployment.md); движение подтверждено оператором в записи выше.

- [Pin/timer source status](artifacts/2026-12-03-mega-pinplan/pinout.md): RA/DEC STEP WIP, FOCUS; два heater PWM и шесть NTC пока резерв, nFAULT имеет два отдельных 4.7 кОм pull-ups.
- [Текущая no-D42 правка](artifacts/2026-12-03-mega-no-d42/README.md).
- [Firmware](firmware/README.md), [wire protocol](firmware/docs/PROTOCOL.md).
- [Mount Service](apps/mount-service/README.md): единственный Serial owner, private Unix gRPC.
- [WASD](apps/wasd/README.md): ручное управление через сервис.
- [Camera Split](apps/camera-split/README.md): отдельный worker, до 10 виртуальных outputs, поток остаётся при закрытии GUI.
- [Исторический STEP evidence](artifacts/2026-12-03-mega-step/README.md), [historical with-D42 0843 ELF/HEX binding](artifacts/2026-12-03-mega-step/firmware/candidate.json); [исторический WIP 1.2.1 snapshot](artifacts/2026-12-03-mega-cleanup/candidate/candidate.json) — другая, незавершённая версия.
- [Camera evidence](artifacts/2026-12-01-camera-split-fixes/README.md), [USB/devices](artifacts/2026-12-01-jumper-hardware/README.md).
- [История FIRST commit](artifacts/2026-12-03-mega-cleanup/history.md), [план SECOND](artifacts/2026-12-03-mega-cleanup/cleanup-plan.md).
- [AGENTS.md](AGENTS.md): правила и владение командой.

Прежние source/SIM snapshots сохраняются как история; актуальные hardware сведения — в operator-confirmation и отдельном upload report. Это новая реализация после SECOND; cleanup STATE остаётся историческим snapshot, нормативные требования не переписываются. Зависимости и команды локальной сборки/подготовленного runtime — в docs каждого приложения.
