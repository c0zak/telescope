# SECOND: согласованный план сокращения

FIRST baseline: `d4396d2393add0c80ca8fbec93664a14697a6580`. Порядок пользователя: артефакты → первый commit → удаление ненужной истории → второй commit. Этот документ перечисляет scope; сам не выполняет удаление или git mutations.

## Исторические каталоги на удаление

Только следующие 9 каталогов `artifacts/` после сохранённого FIRST:

- `2026-12-01-camera-split-build`
- `2026-12-01-firmware`
- `2026-12-02-mount-service`
- `2026-12-02-wasd`
- `2026-12-02-focus`
- `2026-12-02-mega`
- `2026-12-02-mega-uart-check`
- `2026-12-02-esp32-c6-check`
- `2026-12-02-esp32-c6-design`

## Сохраняется в актуальном дереве

- Живые приложения Camera Split, Mount Service и WASD, текущая firmware и нормативные документы.
- `artifacts/2026-12-01-camera-split-fixes` и `2026-12-01-jumper-hardware`.
- `artifacts/2026-12-02-mega-pinmap`: незавершённый candidate/failed evidence, без подмены PASS.
- `artifacts/2026-12-03-mega-pinplan`: актуальное предложение D45/D2/PWM/NTC, НЕ РЕАЛИЗОВАНО.
- Этот cleanup/STATE/history пакет и `candidate/` с ELF/HEX/SHA/WIP descriptor.
- AGENTS.md/владелец команды; runtime/source не меняются документационным этапом.

## Документационные изменения

Root README и firmware/apps README становятся короткими входами в STATE и текущие contracts. Устаревшие Uno/ESP инструкции запуска не остаются current workflow. Нормативные FIRMWARE/MOUNT_SERVICE/WASD/WASD_FOCUS: только historical-link repair и короткая платформенная отметка, без изменения требований. В retained reports исправляются только ссылки на удаляемые каталоги; raw evidence не редактируется.

Host dependencies/build/run instructions остаются в apps/docs; не подменять dynamic WASD GUI статическим Mount binary и не ставить build toolchain на jumper ради готовых binaries. FTDI/signature facts и nFAULT схема сохранены в STATE; большие отчёты не копируются заново. История доступна по [FIRST_SHA](history.md).

Файлы source/tests для отдельного cleanup ведёт их владелец, не этот docs этап. Удаление выполняет отдельный исполнитель только после docs/link readiness, второй commit — после review конечного diff. На этапе документационной очистки SSH/device/reset/flash и аппаратные действия не выполнялись.
