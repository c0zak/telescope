# EQ3 WASD: план поставки и границы проверки

## Статус

Этот файл — план build/deploy evidence, а не отчёт о запуске. Текущий итог: WASD собран, exact local ABI и безопасные help/version PASS; по отдельному GO выполнен CLI-only staging на jumper в private/tmp. Основное окно, API, Serial/камера и target packages не запускались/не менялись. Ранние планы ниже сохранены как хронология, фактическое исполнение описано в конце. Toolkit Fyne2.8.3 выбран после отдельного native gate; общий source freeze получен и build завершён, см. итог. Только Хаббл владеет отдельным разрешённым real-Ubuntu GUI gate; его результат будет указан ссылкой после handoff, а не угадан этим исполнителем.

## Целевой runtime

Ubuntu24.04 amd64 на jumper. WASD — клиент существующего Mount Service gRPC через приватный Unix socket. Он не должен открывать Serial, менять прошивку или реализовывать альтернативный API. Arduino и Camera Service не являются прямыми зависимостями GUI и не должны управляться установщиком приложения.

При выборе Fyne2.8.3 ожидается dynamic CGO1 GUI с OpenGL/X11, как у camera-split. Нельзя переносить утверждение «статические Go binaries без CGO runtime» от mount-service/mountctl на WASD. Исторический target baseline имеет glibc2.39 и нужные GL/X11 runtime libraries; это не свежая inventory WASD и не его ABI/runtime доказательство.

## Согласованный порядок будущих действий

1. Зафиксировать toolkit gate и source freeze у координатора. Получить exact entry point/module graph от Хаббла/Кассини, результаты требований и synthetic/race review от ответственных исполнителей.
2. По отдельному поручению выполнить локальный build/audit из [environment.md](environment.md): production CGO1/native GUI, SHA256/размер, ELF imported symbols, libraries и module settings. До готового ELF поля identity/ABI остаются pending.
3. Target copy/run выполняет только назначенный координатором владелец GUI в его явном scope. Этот план сам по себе не разрешает SSH, запуск окна на пользовательском display или target packages. Не менять display/session/network settings и не использовать неподтверждённые tunnel/listener способы.
4. После разрешённого копирования сверить SHA256 точного файла. Не устанавливать Go/protoc/компиляторы на jumper ради запуска GUI. Если ABI/runtime library фактически отсутствует, сообщить конкретный blocker вместо установки полного desktop/development набора.
5. GUI gate проверяет реальное press/release, focus loss, repeat, close и отсутствие автоматического ARM/движений. Синтетический Mount Service endpoint должен быть явно отдельным; никакого реального ARM/RATE/MOVE/PULSE без конкретного разрешения оператора. Параллельные GUI и API owners согласуют запуск, чтобы не конкурировать за endpoint/state.
6. Сохранить build identity, exact commands, GUI trace/screenshots при наличии, данные synthetic API и ограничения. Отдельно различать local compile/ABI PASS, local Xvfb smoke, real-Ubuntu input gate и фактические физические испытания. Они не заменяют друг друга.

## Артефакты и ownership

Тихо Браге: environment.md/deployment.md и будущий согласованный build/ABI evidence. Генриетта: artifact README/requirements/decisions и application README/docs. Кассини: go.mod/go.sum/backend. Хаббл: GUI/entrypoints и real-Ubuntu GUI gate. Галлей: тесты. Эти два файла не изменяют source, контракты Mount Service или прошлые firmware/camera artifacts.

На раннем этапе этого плана identity/target path/ABI были PENDING. Теперь binary/ABI/CLI-stage подтверждены в итоге ниже; main GUI runtime/физическое движение этим исполнителем не проверялись. Новых пакетов или target изменений для этого подготовительного этапа не потребовалось.

## Toolkit gate и готовность к последующему audit

Fyne выбран по [отдельному gate](toolkit-gate.md) и восьми обязательным real-Ubuntu/KWin X11 случаям. Общий native harness rc1 на дополнительном modal-close fixture сохранён честно; modal close/restore и WM_DELETE не объявляются проверенными. Этот выбор не является финальной проверкой main UI или physical movement.

Source ещё не frozen; production build/audit отсутствует. Подготовлен только local read-only ELF script и naming evidence в [environment.md](environment.md). После freeze exact SHA/manifest будет создан в raw/build-<sha12>-manifest.json с ограничением исторической target ABI evidence. Текущего manifest пока нет. Этот исполнитель не выполнял SSH/GUI/Serial/target actions; toolkit probe и его real session принадлежат отдельному владельцу Хабблу.

## Дополнительный source HOLD перед production build

После tiny UI refreeze (fixed top STOP/ESTOP outside Scroll и full-width Allow,6focusedUI-race PASS) координатор нашёл невыполненное требование WASD§4: telemetry/events subscriptions. Кассини дополняет минимальный stream consumer/bounded refresh. UI остаётся frozen; backend ждёт нового refreeze. Снимок36production-inputfiles b6fe41cbae75124d43dd711d1448297373905182fdb67e52049aba1337657512 сохранён в raw/build-source-prestreams-manifest.json как SUPERSEDED/pre-streams. На этом superseded HOLD production build/audit ещё не запускались. После нового freeze создан финальный manifest, см. итог.

## Фактическое исполнение: frozen build + bounded target CLI staging

### Identity

- Binary:`/home/codex/telescope/apps/wasd/bin/wasd`,38019280bytes.
- SHA256:`98938b116f8fa618cd9a8b4f2dc6e4b4a9c864f20c99972b2aeaf8abe0eca863`.
- Version:`eq3-wasd 0.1.0-dev`.
- Freeze:`wasd-0.1.0-dev-fyne2.8.3-f366cb9dcd5c`;37production files aggregate`f366cb9dcd5ce4f84d04cbbf182f621ecd857234f9904368c6e3a0e3337c4f39`, неизменны до/после build/audit.
- Build/local ABI PASS: [build identity](raw/build-final-identity.json), [ABI manifest](raw/build-current-manifest.json). CGO1/native dynamic GUI, maximumGLIBC2.38, no new strong imports versus verified camera baseline. Не статический GUI.
- Галлей отдельно подтвердил final full tests/race/vet green с unchanged source; общие тесты здесь не повторялись.

### Разрешённый target scope и факты

Перед началом Хаббл подтвердил отсутствие дальнейших SSH/GUI input действий; этот исполнитель был единственным владельцем финального SSH staging. После всех build/test gates выполнено по GO координатора:

1. Создан private temporary non-repository каталог `/tmp/eq3-wasd-cli-stage-0ay1ut4i`,mode0700.
2. Скопированы только exact WASD binary и README/docs; SHA binary сверён до и после target checks. Конкретные размеры/digests каждого файла в [target result](raw/target-stage-result.json).
3. Создан `docs/config.safe-unreachable.json`: endpoint`/tmp/eq3-wasd-cli-stage-0ay1ut4i/synthetic-only-NO-SERVER.sock` заведомо отсутствует, identity file в отдельном private-client subpath. Live default Mount socket не используется. Пример не загружался приложением, не включает ARM/lease/held state. SHA этого example`218db78b6345bf37fb2d0bbd707219558bca912a5b6d09a00d35c86dd283a07c`.
4. Read-only ldconfig подтвердил15 GL/X11 SONAMEs; ldd собственного trusted ELF exit0 без not-found/ABI errors.
5. Выполнены только `wasd --help` и `wasd --version`, оба exit0, version ровно`eq3-wasd 0.1.0-dev`. DISPLAY/WAYLAND_DISPLAY/XAUTHORITY удалены только из environment этих процессов. Private HOME/XDG остался без новых файлов.

Интервал target checks: `2026-12-02T12:02:28.373877+03:00` — `2026-12-02T12:02:28.579526+03:00`. Полная процедура и whitelist: [target-stage-cli.py](raw/target-stage-cli.py). Exact argv/stdout/stderr: raw/target-stage-command-00.txt(ldd),-01.txt(help),-02.txt(version); полный [target result](raw/target-stage-result.json), [safe config](raw/target-stage-config.safe-unreachable.json).

**Не выполнялось:** основное окно WASD, DISPLAY input/focus, Mount Service RPC, Arduino Serial open/reset, камера, физическое движение, новые пакеты/udev/modules/systemd/autostart/сеть. Не создавались service/desktop entries или TCP listeners. Никто не завершал чужие процессы. Target CLI PASS не выдаётся за main GUI/аппаратную проверку.

Каталог/tmp оставлен как staged artifact для проверки пользователем; это не постоянная установка и не гарантия хранения после reboot. Документы внутри staging являются snapshot момента копирования; локальные README/docs обновляются владельцем с финальными evidence. Дополнительный refresh docs, если потребуется, фиксируется отдельно без повторного запуска окна/API.

### Границы итогового вывода

Exact binary собран, ABI preflight и target loader/help/version подтверждены; нужные runtime libraries уже имеются, установка development toolchain на jumper не требуется. Native toolkit event gate, main UI synthetic tests, backend/full-race-vet и CLI staging — разные evidence. Native modal close/restore и WM_DELETE из дополнительного fixture прежнего toolkit gate не объявляются проверенными. Физических движений не выполнялось и разрешение на них этим отчётом не предоставляется.
