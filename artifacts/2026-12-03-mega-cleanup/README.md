# Mega: текущий контекст и SECOND cleanup

[STATE.md](STATE.md) — текущая плата/FTDI readiness, proposed STEP/PWM/NTC plan, два nFAULT pull-ups и неклассифицированный WASD test failure. [candidate](candidate/candidate.json) с ELF/HEX/SHA — WIP/NOT VALIDATED, не upload-ready release.

FIRST сохранён: `d4396d2393add0c80ca8fbec93664a14697a6580`. [История и восстановление](history.md), [точный SECOND scope](cleanup-plan.md). Новые ignored caches/deps/secrets не добавлялись; legacy tracked .build из Init попали в FIRST и удаляются SECOND.

Camera Split/Mount Service/WASD, нормативные требования, AGENTS и ownership сохраняются. Этот docs этап не выполняет удаление, commit, SSH/reset/device/flash. [Pinout](../2026-12-03-mega-pinplan/pinout.md) актуален и уже содержит два отдельных 4.7 кОм; не менялся.
