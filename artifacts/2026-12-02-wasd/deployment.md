# WASD: bounded staging и проверка запуска CLI

**Завершено:** exact binary поставлен во временный private каталог jumper, SHA/ldd/--help/--version PASS. Основное окно WASD, Mount RPC, Serial/камера и физические движения **не выполнялись**.

## Identity и место staging

- Локальный binary: `/home/codex/telescope/apps/wasd/bin/wasd`,38019280bytes.
- SHA256: `98938b116f8fa618cd9a8b4f2dc6e4b4a9c864f20c99972b2aeaf8abe0eca863`.
- Version: `eq3-wasd 0.1.0-dev`.
- Target: `/tmp/eq3-wasd-cli-stage-0ay1ut4i`,mode0700, вне репозиториев.
- Target check interval: `2026-12-02T12:02:28.373877+03:00` — `2026-12-02T12:02:28.579526+03:00`.

Build/ABI доказательства и команда: [environment.md](environment.md), [build identity](raw/build-final-identity.json), [ABI manifest](raw/build-current-manifest.json). Production source37files aggregate`f366cb9dcd5ce4f84d04cbbf182f621ecd857234f9904368c6e3a0e3337c4f39` не менялся до/после build/audit. CGO1 GUI динамический: GLIBC2.38, libGL/libm/libc; не статический Go runtime.

## Gate и фактические действия

После общего UI/backend freeze, focused/full tests/race/vet green и local ABI PASS координатор дал явный GO только на staging/runtime CLI. Хаббл заранее подтвердил остановку своих SSH/GUI input действий; этот исполнитель был единственным SSH owner финального шага.

1. Создан private temporary /tmp-каталог; скопированы exact WASD binary и README/docs. SHA совпал до и после target checks.
2. Создан `docs/config.safe-unreachable.json`: socket`/tmp/eq3-wasd-cli-stage-0ay1ut4i/synthetic-only-NO-SERVER.sock` заведомо отсутствует, identity file в отдельном private-client subpath. Live default Mount socket не используется. Пример не загружался приложением; ARM/lease/held state не сохраняются.
3. Read-only ldconfig подтвердил15 GL/X11 SONAMEs; ldd собственного trusted ELF exit0 без missing libraries/versions.
4. Выполнены только `wasd --help` и `wasd --version`, оба exit0; version stdout ровно`eq3-wasd 0.1.0-dev`. DISPLAY/WAYLAND_DISPLAY/XAUTHORITY удалены только из environment этих процессов, private HOME/XDG остался без файлов.

На target не ставились Go/protoc/компиляторы/пакеты; systemd/autostart/udev/modules/сетевые настройки не изменялись, TCP listeners/tunnels не создавались. Не открывались API/Serial/камера и основное окно; никаких ARM/ENABLE/RATE/MOVE/PULSE/ZERO или иного воздействия на монтировку не было. Чужие процессы не завершались.

## Документы и safe example

Staged README/docs — snapshot момента первой копии; их exact SHA сохранены в target result. После staging Генриетта обновила локальные README/docs финальными build/ABI фактами. По заключительному указанию координатора дополнительных действий/SSH не выполняется, поэтому target docs не обновлялись вторым проходом. Актуальная документация — локальные apps/wasd/README.md/docs. Этот исторический snapshot не влияет на exact binary identity и CLI доказательства.

Target safe example SHA256:`218db78b6345bf37fb2d0bbd707219558bca912a5b6d09a00d35c86dd283a07c`; [локальная копия](raw/target-stage-config.safe-unreachable.json). Конфигурация указывает на отсутствующий приватный synthetic-only endpoint и не является командой запуска с реальным Mount Service.

Каталог/tmp оставлен как staged artifact для пользователя. Это не постоянная установка и не гарантия хранения после reboot. Service/desktop entry не устанавливались. Будущий запуск main GUI с реальным API требует согласованного scope; этот отчёт не разрешает физическое движение.

## Доказательства

- [Полный target result и file digests](raw/target-stage-result.json).
- [ldd](raw/target-stage-command-00.txt), [help](raw/target-stage-command-01.txt), [version](raw/target-stage-command-02.txt).
- [Процедура staging](raw/target-stage-cli.py); stdin содержит только готовый binary/docs/safe example, без shell passthrough команд.
- [Evidence SHA manifest](raw/build-evidence-manifest.json).
- [История плана/HOLD](raw/deployment-planning-history.md).

## Что результат доказывает

Подтверждены exact build/ABI, наличие требуемых runtime libraries и безопасный CLI startup на jumper. Toolkit native input gate, main UI synthetic tests и backend tests документируются их владельцами. Не заявляются main GUI runtime-проверка этого binary, native modal close/restore/WM_DELETE из неуспешного дополнительного fixture, электрические GPIO или механическое движение. Предыдущие firmware/Mount Service испытания не выдаются за физический WASD тест.
