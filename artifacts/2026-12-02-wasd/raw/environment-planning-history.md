# EQ3 WASD: окружение и план переносимой GUI-сборки

Дата:02.12.2026. Исполнитель:Тихо Браге. Прочитаны AGENTS.md, профильные разделы WASD.md и исторические отчёты camera-split. Текущий результат: production WASD собран после общего source freeze, локальный ELF/ABI audit и безопасные help/version пройдены. По отдельному GO выполнен только target CLI staging/startup без окна/API/Serial; итог и точные evidence ниже. Ранние планы/HOLD сохранены как хронология.

## Области ответственности

Кассини — единственный владелец go.mod/go.sum и backend/API. Хаббл — GUI/toolkit/entry points и единственный исполнитель GUI SSH gate на Ubuntu. Галлей — автоматические/synthetic тесты. Тихо Браге — эти environment.md/deployment.md, будущая согласованная сборка и ELF audit. Генриетта подтвердила владение README/другими docs и не меняет эти два файла. Source/manifests, новые packages, GUI/Serial, target packages и сетевые настройки этим исполнителем не затрагивались. Позднее отдельно разрешён bounded SSH staging CLI-only, описанный в итогах ниже.

## Подтверждённое локальное окружение

| Компонент | Фактическое состояние |
|---|---|
| OS | Debian13, x86-64; локальная glibc2.41 из ранее подготовленного окружения |
| Go | go1.24.4 linux/amd64 |
| GCC | Debian14.2.0-19 |
| Native g++ |14.2.0 ранее установлен для host tests |
| Fyne | v2.8.3 уже есть в `/home/codex/go/pkg/mod/fyne.io/fyne/v2@v2.8.3` |
| OpenGL pkg-config | gl1.2 |
| X11 pkg-config | x11 1.8.12 |
| X extensions | xcursor1.2.3, xrandr1.5.4, xinerama1.1.4, xi1.8.2, xxf86vm1.1.4 |
| Xvfb/Mesa | ранее установлены и проверены для camera-split; новый GUI-тест здесь не запускался |

Команды чтения выполнены без изменений:

```sh
go version
gcc --version
pkg-config --modversion gl x11 xcursor xrandr xinerama xi xxf86vm
pkg-config --cflags --libs gl x11 xcursor xrandr xinerama xi xxf86vm
```

Последняя команда возвращает `-lGL -lX11 -lXcursor -lXrandr -lXinerama -lXi -lXxf86vm`. Уже установленный локальный набор native headers: gcc/libc6-dev/pkg-config/libgl1-mesa-dev/libx11-dev/libxcursor-dev/libxrandr-dev/libxinerama-dev/libxi-dev/libxxf86vm-dev. Новая установка сейчас не нужна. Fyne/runtime module versions для WASD окончательно фиксирует Кассини, а не установщик; наличие кэша не является решением о выборе toolkit.

## Восстановленный метод camera-split

[Исторический ELF audit](../2026-12-01-camera-split-fixes/binary-compatibility.md) и [machine-readable comparison](../2026-12-01-camera-split-fixes/raw/abi-summary.json): camera-split собирался **локально на Debian13**, Go1.24.4, CGO_ENABLED=1, GOAMD64=v1, Fyne2.8.3, native X11 tag. Контейнер, Ubuntu sysroot и статическая native GUI-сборка для этого не использовались.

Готовый camera-split ELF SHA256`afe38295a68dc18fe28758a0ad46144d65a14ff2adec97d77b05181b42afbdb5` имел112 импортов GLIBC, максимумGLIBC_2.38; прямые DT_NEEDED:libGL.so.1/libm.so.6/libc.so.6. Это проходило по исторически проверенной jumperglibc2.39. В том отдельном этапе read-only target audit подтвердил все112 symbol/version pairs и15 GL/X11 SONAMEs, включая динамически загружаемые X11 extensions. Позже runtime GUI проверял другой исполнитель.

Метод переносимости — **сборка конкретного ELF и проверка его настоящих ABI-требований**, а не предположение, что любая сборка на glibc2.41 требует2.41, или обещание совместимости по одному номеру compiler. Исторический PASS camera-split не является PASS нового WASD: app и зависимости могут добавить новые импорты.

## Условный минимальный WASD build plan

1. Дождаться решения toolkit после реального GUI gate Хаббла: key down/up, repeat, focus loss и close должны соответствовать требованиям. Fyne2.8.3 — кандидат по уже применяемому стеку; окончательное решение по Fyne принято координатором после native gate, см. обновление ниже.
2. Кассини фиксирует module graph с существующими сгенерированными Mount Service gRPC clients. Не дублировать protobuf API и не регенерировать его ради GUI; source и manifests пишет только их владелец. Новые module downloads — только при необходимости и под его контролем. Go toolchain не обновлять автоматически.
3. После source freeze и конкретного поручения собрать один normal GUI ELF, если выбран Fyne:

```sh
# План, пока НЕ выполнен. ENTRYPOINT подтверждает Хаббл при freeze.
cd /home/codex/telescope/apps/wasd
CGO_ENABLED=1 GOOS=linux GOARCH=amd64 GOAMD64=v1 \
 GOTOOLCHAIN=local GOPROXY=off \
 go build -trimpath -mod=readonly -tags x11 -o bin/wasd <ENTRYPOINT>
```

`-tags x11` воспроизводит использованный camera-split профиль и исключает ненужный Wayland build path; корректность ввода в реальной Ubuntu session подтверждает GUI gate. Не менять глобальный go env/PATH. Версию через linker -X передавать только если entry point действительно объявит такую переменную. Не выдумывать --version/--help, если они не реализованы.
4. Fyne native GUI использует CGO/OpenGL/X11. Не обещать CGO0 или статический runtime; headless/ci test driver не является поставляемым GUI. Race/tests — отдельные тестовые сборки Галлея, не production artifact для target.
5. Никаких новых CMake/IDE/drivers/modules/target-dev-packages при существующем достаточном наборе. Если выбран иной toolkit или появится фактический compile blocker, сначала зафиксировать необходимую зависимость/размер/область и согласовать с координатором; не добавлять запасной стек заранее.

## План ELF/ABI audit после сборки

- Зафиксировать SHA256, размер, file, Go buildinfo: выбранный toolkit, CGO, GOOS/GOARCH/GOAMD64, module versions, trimpath и доступные build settings.
- readelf program headers/dynamic/version sections + objdump dynamic symbols: PT_INTERP, DT_NEEDED, полный набор требуемых GLIBC/GLIBCXX/CXXABI symbol/version pairs. Сравнить maximum GLIBC с исторической target2.39; не ограничиваться только максимумом, если есть новые symbol pairs.
- Сравнить imports и динамические SONAMEs с уже сохранённым camera-split target baseline. Идентичные подтверждённые пары можно использовать как историческое ABI evidence. Новые пары или библиотеки остаются неподтверждёнными до отдельной разрешённой проверки; этот исполнитель сейчас не выполняет SSH.
- Учесть GLFW dlopen для X11/extensions и GL vendor paths: DT_NEEDED неполон для GUI. Наличие библиотек не доказывает key/focus semantics, доступ к display, GL context или корректность safety UI.
- Если конкретный ELF требует GLIBC выше2.39 — сообщить blocker и варианты build-against-compatible-sysroot; не ставить контейнеры/sysroot/target packages и не менять окружение автоматически. Пока таких данных нет и fallback не нужен.
- Help/version можно запускать локально только после чтения branch до GUI/API connect. Нормальный запуск GUI, API mutation, SSH/Serial остаются вне этого build plan. GUI gate и synthetic API tests принадлежат другим владельцам.

## Текущее состояние

План готов, локальные зависимости достаточны для исторического Fyne/X11 профиля. Native toolkit event gate выполнен отдельно Хабблом и имеет ограничения ниже. На стадии этого плана production binary ожидал source freeze; позднее freeze получен и binary/ABI результаты приведены ниже. Никакого WASD runtime/target PASS в этом отчёте нет. Развёртывание: [deployment.md](deployment.md).

## Обновление: toolkit выбран, source ещё не frozen

Координатор выбрал Fyne2.8.3 после восьми обязательных real-Ubuntu/KWin X11 случаев. Источник: [toolkit-gate.md](toolkit-gate.md), [case summary](toolkit-case-summary.json). Это решение о возможности реализации native key/focus semantics, не blanket PASS готового WASD.

Сохранён общий harness rc1 на дополнительном modal-close fixture: modal overlay не гарантирует FocusLost, координата close-button была вычислена до layout. Native modal close/restore и последующий WM_DELETE этим проходом не проверены. Основная UI должна explicit Suspend/SetDialogOpen(true) до Show, не возобновлять manual после закрытия и отдельно покрывать эти пути synthetic/headless тестами. Восемь подтверждённых обязательных случаев не переименовывают весь harness в PASS. Прототип toolkit-probe также не является production WASD binary.

История до финального freeze: Хаббл писал main UI, Кассини устранял backend regressions. Тогда build/ABI не выполнялся. После Shift-release/layout и telemetry/events fixes владельцы передали общий freeze; выполненный build приведён ниже.

## Подготовленный локальный audit script и имена evidence

Скрипт [raw/wasd-elf-audit.py](raw/wasd-elf-audit.py) подготовлен и проверен только на синтаксическую корректность; **на WASD не запускался**. Он не собирает и не выполняет приложение, не запускает SSH/GUI/API/Serial. Единственные subprocess — file/readelf/objdump/go version -m; Go command использует GOTOOLCHAIN=local/GOPROXY=off/GOWORK=off без изменения глобального окружения.

Будущее согласованное применение после frozen handoff:

```sh
python3 artifacts/2026-12-02-wasd/raw/wasd-elf-audit.py \
 --binary /abs/path/to/frozen/wasd \
 --expected-sha256 <64-lowercase-hex-from-builder> \
 --source-freeze-id <coordinator-freeze-label>
```

Поле freeze label — metadata, само по себе не даёт разрешения. SHA256 обязательно совпадает до и после чтения. Неожиданный файл/изменение во время проверки вызывает остановку.

Планируемые имена:

- `raw/build-<sha12>-file.txt`, `-header.txt`, `-program.txt`, `-dynamic.txt`, `-versions.txt`, `-symbols.txt`, `-buildinfo.txt`.
- `raw/build-<sha12>-manifest.json` — identity-specific результат с полным SHA256, размером, freeze label, imports, SONAMEs, blocker/limitations.
- `raw/build-current-manifest.json` — ссылка по содержимому на текущий exact identity после выполненного audit; сейчас не создан, чтобы не изображать готовый результат.

Классификация: `BLOCKED`/exit1 при требовании GLIBC выше исторической2.39 или неверном expected build profile; `PENDING_NEW_ABI_EVIDENCE`/exit2 при новых сильных symbol/version imports или SONAMEs относительно сохранённого проверенного camera baseline; `PASS_HISTORICAL_ABI_PREFLIGHT`/exit0 только при отсутствии этих новых требований. PASS остаётся исторической ABI preflight, а не новым target runtime/GUI proof. GLFW dlopen/vendor/display paths и поведение UI проверяются отдельно. Help/version по-прежнему не выполняются автоматически и требуют чтения конкретного entry point.

Никаких новых пакетов, downloads, сборок, GUI, SSH или Serial в этом обновлении не было.

## Дополнительный source HOLD перед production build

После tiny UI refreeze (fixed top STOP/ESTOP outside Scroll и full-width Allow,6focusedUI-race PASS) координатор нашёл невыполненное требование WASD§4: telemetry/events subscriptions. Кассини дополняет минимальный stream consumer/bounded refresh. UI остаётся frozen; backend ждёт нового refreeze. Снимок36production-inputfiles b6fe41cbae75124d43dd711d1448297373905182fdb67e52049aba1337657512 сохранён в raw/build-source-prestreams-manifest.json как SUPERSEDED/pre-streams. Production WASD build/audit **не запускались**. На этом pre-streams HOLD final manifest ещё не было; теперь он создан после нового freeze, см. итог.

## Итог: final build и exact ABI audit

Общий explicit freeze получен от владельцев backend/manifests и GUI/main после исправлений stream sticky-unsafe, Shift-release и fixed safety row. Галлей подтвердил final full tests/race/vet PASS с неизменностью его source manifest; этот исполнитель не повторял общий тестовый набор.

| Поле | Результат |
|---|---|
| Binary | `/home/codex/telescope/apps/wasd/bin/wasd` |
| Version | `eq3-wasd 0.1.0-dev` |
| SHA256 | `98938b116f8fa618cd9a8b4f2dc6e4b4a9c864f20c99972b2aeaf8abe0eca863` |
| Размер |38019280 bytes (36.26 MiB), обычный ELF с debug info |
| Freeze label | `wasd-0.1.0-dev-fyne2.8.3-f366cb9dcd5c` |
| Production inputs |37 Go/mod/sum files WASD и local Mount Service replacement |
| Input aggregate | `f366cb9dcd5ce4f84d04cbbf182f621ecd857234f9904368c6e3a0e3337c4f39` |
| Build interval |02.12.2026 11:59:55–12:01:57 MSK, exit0, stdout/stderr пусты |
| Native profile |Go1.24.4 / GCC14, CGO1, Linux amd64/v1, Fyne2.8.3, X11, trimpath |

Точная выполненная команда из apps/wasd:

```sh
CGO_ENABLED=1 GOOS=linux GOARCH=amd64 GOAMD64=v1 \
 GOTOOLCHAIN=local GOPROXY=off GOWORK=off \
 go build -trimpath -mod=readonly -tags x11 \
 -ldflags '-X main.version=0.1.0-dev' -o bin/wasd ./cmd/wasd
```

Source input hashes совпали до сборки, после сборки и после audit; новый код/manifests этим владельцем не менялись. Binary SHA повторно сверён после всех локальных проверок. См. [frozen inputs](raw/build-source-frozen-manifest.json) и [build identity](raw/build-final-identity.json).

Audit exit0: `PASS_HISTORICAL_ABI_PREFLIGHT`. ELF64 x86-64 с interpreter `/lib64/ld-linux-x86-64.so.2`, динамический CGO GUI.112 GLIBC symbol/version imports + unversioned glXGetProcAddress уже входят в сохранённый проверенный camera baseline; новых сильных imports нет. Maximum GLIBC_2.38 ниже исторической target2.39. DT_NEEDED:libGL.so.1/libm.so.6/libc.so.6; прямых GLIBCXX/CXXABI требований нет. Это не статический GUI и не доказательство запуска main window.

Локальные --help и --version выполнены только после чтения entry point: они выходят до UserConfigDir/config/client/GUI. DISPLAY/WAYLAND_DISPLAY/XAUTHORITY удалены из environment этих процессов; отдельные временные HOME/XDG directories остались пустыми. Оба exit0; version stdout ровно`eq3-wasd 0.1.0-dev`. Нормальный запуск WASD/API/Serial не выполнялся.

Evidence: [current ABI manifest](raw/build-current-manifest.json), [identity ABI manifest](raw/build-98938b116f8f-manifest.json), raw/build-98938b116f8f-{file,header,program,dynamic,versions,symbols,buildinfo,help,version}.txt. [Evidence SHA manifest](raw/build-evidence-manifest.json).

## Target startup — отдельный ограниченный PASS

После final HAL green и local ABI PASS координатор дал отдельный GO на SSH staging CLI-only.02.12.2026 12:02:28 MSK exact binary и docs сохранены на jumper в `/tmp/eq3-wasd-cli-stage-0ay1ut4i` mode0700. SHA binary совпал. Все15 GL/X11 runtime SONAMEs разрешаются, ldd exit0 без missing libraries/versions, --help/--version exit0 без DISPLAY/новых файлов настроек. Установка target packages/служб не потребовалась. GUI окно, ввод, API, Serial и камера не запускались.

Это подтверждает загрузку ELF и безопасный CLI startup на target, а не физическое управление/полный GUI main window. Исторический native toolkit gate и synthetic final tests остаются отдельными видами evidence. Полный runtime log и точный путь: [deployment.md](deployment.md), [target result](raw/target-stage-result.json).
