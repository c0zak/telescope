# Независимое ревью Camera Split — Вера Рубин

Статус: **PASS для локального кода, сборки, synthetic validation и короткой аппаратной проверки Go Engine → два loopback-клиента на jumper; обязательных исправлений не найдено. GUI на jumper не проверен.** Дата: 01.12.2026.

Область: `apps/camera-split` (core, Linux backend, subprocess lifecycle, demo, Fyne UI, entrypoint, тесты и документация), требования R1–R10, доступные build-артефакты. `AGENTS.md` прочитан. Ревью выполняется только локальным чтением; reviewer не открывает физические устройства, SSH, не устанавливает пакеты и не запускает повторные широкие тесты. Единственный изменяемый reviewer файл — этот отчёт.

## Проверено по коду

- Один capture-процесс и fanout неизменяемых YUYV-кадров в независимые очереди ёмкостью один; медленный output заменяет ожидающий кадр. Preview работает отдельно, до 15 FPS. Ошибка reader/writer отменяет всю сессию.
- Запись output разрешается только после фактического probe: driver v4l2loopback, OUTPUT capability и card name с префиксом `camera-split`. Физические и посторонние loopback-узлы отвергаются до запуска writer. Эта проверка — ограничение выбора, не механизм владения ядром или резервирование устройства между probe и open.
- Controls направляются только физическому capture-источнику; ID сверяется с перечнем устройства, учитываются ranges, step, menu, read-only/inactive, затем выполняется readback. Virtual controls не проксируются к сенсору. Применённые physical controls не откатываются при Stop, что явно документировано.
- subprocess запускается через argv `exec.CommandContext`, без shell-конкатенации. Нет веб-сервера, root-helper, автоматических sudo/modprobe/udev или сетевой настройки. Диагностика subprocess ограничена 32 KiB, discovery stdout — 2 MiB, размеры кадра Linux backend — 128 MiB.
- Startup failure закрывает уже открытые reader/writers. Cancellation закрывает pipe и завершает/reaps subprocess; Stop ожидает workers. Mutex/Once и разграничение ресурсов просмотрены; явных deadlock/leak сценариев в рассмотренных путях не найдено.
- UI даёт выбор камеры, дискретного режима, N подготовленных outputs, показ путей, source controls с явным Apply, Stop и responsive preview слева/settings справа. Синтетический demo обозначен явно; demo sinks не выдаются за Linux virtual cameras.
- Preview PNG просмотрен через `view_image`: шахматная синтетика слева, настройки справа, два `demo://discard` выхода, Stop активен. Это headless UI-изображение, не доказательство native desktop или физической камеры.

## Ограничения, которые должны остаться в итоговом результате

Короткая camera→v4l2loopback проверка и два независимых consumers рассмотрены ниже; длительная работа, hotplug и GUI на jumper не проверены. FFmpeg raw pipe теряет V4L2 buffer flags и sensor timestamps; `Frame.Time` — host receipt, output dropped — замены очереди приложения. Драйвер loopback может иметь собственные controls/ограничения readers. Форматы MJPG/YUYV и дискретные mode перечисления ограничены явно; outputs всегда YUYV. Несовместимость ABI не исправляется наличием одинаковой архитектуры amd64.

Тесты в исходниках проверяют существенное поведение: slow sink isolation, writer failure, rollback, cancellation blocked I/O, child reaping, payload ownership, bounded diagnostics, per-node capabilities, опасные output targets, invalid controls, UI lifecycle и sparse menu IDs. Их фактические результаты приведены ниже.

## Замечания

Обязательных исправлений по текущему чтению нет. Незначительное расхождение: `docs/linux-setup.md` называет префикс `camera-split-`, а код и README допускают `camera-split`. Это не расширяет запись на физические/не-loopback узлы и не блокирует ревью.

## Фактическая валидация

Прочитаны [validation.md](validation.md) и исходные логи Halley: полные `go test -tags x11`, `go test -race -tags x11`, `go vet -tags x11` завершились exit 0. Повторный scoped desktop race после окончательной UI-правки также exit 0, четыре UI-теста PASS. Native x11 бинарник собран; `--version` exit 0. Native synthetic Xvfb smoke отдельно подтвердил создание настоящего окна и SIGTERM exit 0; дополнительный XSendEvent Start дал живой checkerboard preview и 51 кадр, затем SIGTERM во время capture exit 0. N=2, Apply, resize и Stop проверены software UI-driver; отдельный native клик Stop/WM close не заявляется.

Прочитан [binary-compatibility.md](binary-compatibility.md): для первоначального бинарника SHA256 `a50eaabb0d2d4e3a2ffe109d0ad0582228d88619b9ef841fd2cd92ecbb4dee24` статический ABI preflight PASS. Все 112 импортируемых GLIBC symbol/version pairs и 15 проверенных SONAME присутствуют на target; max requirement GLIBC_2.38 удовлетворяется target GLIBC 2.39. Это не проверка работы целевого desktop/GPU или камеры.

## Focused review: минимальный capability probe после abort

Просмотрены `internal/linux/backend.go:57` и `internal/linux/parse_test.go:109`: `probe` использует `v4l2-ctl --device <path> --info` вместо `--all`. Перечисление устройств больше не запрашивает controls/formats всех камер; selected source по-прежнему получает явные modes/controls и negotiated validation. Проверки физического источника, driver/OUTPUT/label output и разбор effective Device Caps не ослаблены. Fixture-тест проверяет точный argv и сохранение распознанной capture capability.

Scoped standard и race `./internal/linux` PASS, exit 0; источник [querycap-fix-validation.json](target-smoke/querycap-fix-validation.json). После этой небольшой правки полные тесты повторно reviewer не запускал. Новый native build подтверждён владельцем сборки; его SHA256 `8e5dea0b697ad3713613022d58df90dce4807b739a43f90f42025fca4be56f3f`, размер 32449488 байт, также записан в [deployment-querycap-fix.json](target-smoke/deployment-querycap-fix.json). Quick ABI раздел обновлённого [binary-compatibility.md](binary-compatibility.md) просмотрен: точный набор 112 GLIBC imports и DT_NEEDED не изменился, max GLIBC остаётся 2.38; предыдущая target проверка применима к новому бинарнику. **Current binary static ABI preflight: PASS.** Старый raw audit сохранён как история, актуальная идентичность указана отдельно.

Первый target attempt не скрыт: [hardware-run.jsonl](target-smoke/hardware-run.jsonl) содержит abort до capture при свежем reset Logitech на другой ветке `usb 3-3.4.3`; USB error/disconnect/over-current там не зафиксированы, причинная связь с приложением не установлена. Снимки controls и format после abort совпали с исходными; final fuser пуст. [methodology-adjustment.md](target-smoke/methodology-adjustment.md) отдельно объясняет QUERYCAP-изменение и единственный focused retry. Этот abort не считается ни успешным physical integration, ни доказанным дефектом SV105.

**Вердикт focused delta: PASS.** Последующее target-report review приведено ниже. Reviewer SSH/камеру/serial не открывал и production source не изменял.

## Focused review: target hardware artifacts

**PASS в заявленном коротком объёме.** Прочитаны [target-validation.md](target-validation.md), [summary.json](target-smoke/summary.json), исходные JSONL/stdout обеих попыток, provision/deployment/target-version записи, wrapper и opt-in `jumper_integration_test.go`. Это аудит сохранённых доказательств, не повторное физическое испытание reviewer.

- Harness использует `core.NewEngine(NewBackend())`, затем `Engine.Start/Stop`. Лог подтверждает один physical FFmpeg capture SV105 и два producer-процесса на `/dev/video40`/`41`; отдельные raw producer в обход Go engine не подставлены. Узлы предварительно проверены как v4l2loopback OUTPUT с labels `camera-split-1/2`.
- Независимо разобран `attempt-2-hardware-test.stdout.log`: у первого consumer 40 framemd5 строк, у второго 60; каждый payload 614400 байт (YUYV 640×480). Пересечение множества MD5 — ровно 40 различных кадров. Эти подсчёты совпадают с summary и извлечёнными клиентскими файлами.
- Лог после завершения первого consumer показывает engine running с 46 кадрами, второй затем завершается с 60. Финальный engine: 66 input frames, 66 frames на каждом output, queue drops 0. Это счётчики приложения, не доказательство отсутствия USB/сенсорных потерь.
- Stop занял 55.722583 ms; state stopped, LastError пуст. В stdout записаны ProcessState/reaped для всех трёх backend children. Оба consumers завершились rc 0 с пустым stderr; итоговый fuser source/metadata/outputs пуст (rc 1). PreviewLatest реального кадра проверен harness, target GUI не открывался.
- Независимо сравнены полные source `--all` строки до/после: байт-в-байт равны. Restore вернул YUYV 640×480 @30, controls не записывались. Рабочий режим теста MJPG 640×480 requested30 при exposure300/gain100 дал engine host-arrival FPS16.6832. Physical SetControl/GUI Apply на hardware не проверялись; их валидация/readback проверены fixture/UI-тестами.
- Target copy актуального приложения имеет SHA256 `8e5dea0b697ad3713613022d58df90dce4807b739a43f90f42025fca4be56f3f`, размер32449488; target `--version` rc0 и readelf записаны. Реальный pipeline запущен отдельным Go test binary с production core/Linux backend, не через Fyne UI. Локальный GUI smoke нельзя переносить на desktop jumper.
- Обе попытки сохраняют reset Logitech на другой ветке `usb 3-3.4.3`; причинность не установлена. Первый запуск ABORT до capture и второй PASS отделены. Итоговый kernel journal не пуст: в нём другой reset, но нет USB error/disconnect/over-current или reset целевой ветки `usb 3-5...`. Документ не объявляет USB-систему полностью без событий.
- Provision JSONL подтверждает единственный разрешённый `sudo -n modprobe ... exclusive_caps=1,1`. Модуль0.15.3 и два узла оставлены готовыми по разрешению пользователя; producer закрыт, узлы снова OUTPUT. Автозагрузка не создавалась. `/tmp/camera-split-smoke-s_0wehjr` с приложением и harness остаётся временным deployment; это явно перечислено. Пакеты, сеть, udev/права, Arduino и питание USB не изменялись в аппаратном этапе. Source format восстановлен; module/node teardown не выдаётся за выполненный rollback.

Ограничения: одна геометрия, N=2, несколько секунд, текущие controls; не проверены N>2, физическая запись source controls, GUI на jumper, длительная устойчивость, максимальный FPS/нагрузка, задержка и пригодность изображения для гидирования. Аппаратных повторов reviewer не запускал.

Финальные README, setup/runtime/development, требования и implementation notes после обновления Ливитт сверены: current SHA/размер/remote path, module loaded и временность `/tmp`, массив `exclusive_caps=1,1`, первый abort, другой Logitech reset, отсутствие physical control writes и граница local GUI/target engine согласованы с raw. Проверка локальных Markdown-ссылок в `apps/camera-split` и build-артефактах не обнаружила отсутствующих целей. **Итоговый verdict: PASS; обязательных исправлений к завершению заявленного этапа нет.**
