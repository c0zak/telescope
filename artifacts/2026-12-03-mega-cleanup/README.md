# Mega: consolidation перед первым commit и очисткой

Начинать с [STATE.md](STATE.md): текущая плата/FTDI readiness, новый ещё не реализованный pin/PWM/NTC plan, схема двух nFAULT pull-ups и незакрытая WASD validation.

Пользовательский workflow: артефакты → первый baseline commit → удаление ненужного Mega → второй commit. **На этом документальном этапе не выполнялись git mutations, удаление, SSH или hardware действия.** Camera Split/Mount Service/WASD и правила AGENTS сохраняются; historical source/artifacts должны попасть в первый commit до удаления, toolchains/deps/binary caches/secrets исключаются по отдельному inventory.

[Pinout](../2026-12-03-mega-pinplan/pinout.md) уже содержит два отдельных 4.7кОм от D42 к nFAULT; менять его не требовалось. Git inventory/staging evidence ведёт отдельный владелец, без пересечения с STATE/README.

Сохранён [candidate1.2.1 descriptor/SHA](candidate/candidate.json) и [ELF](candidate/EQ3Controller-1.2.1-MEGA2560-wip.elf)/[HEX](candidate/EQ3Controller-1.2.1-MEGA2560-wip.hex): **WORK IN PROGRESS / NOT VALIDATED**, не release1.2.0 и не разрешение flash.
