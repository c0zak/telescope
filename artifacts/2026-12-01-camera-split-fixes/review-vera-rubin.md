# Camera Split fixes — независимое ревью Веры Рубин

Дата: 01.12.2026. `AGENTS.md` прочитан. Только локальное чтение исходников/артефактов; reviewer не выполняет SSH, hardware, установку пакетов или повторные широкие тесты. Единственная область записи — этот отчёт.

## Root provisioner: focused security review

**PASS / ALL CLEAR для заявленного узкого создания недостающих pool-узлов. Обязательных исправлений до target ADD не найдено.** Это review кода, не разрешение reviewer на физическое действие; исполнение координирует основной агент.

Просмотрены `internal/linux/provision.go`, `provision_ioctl_linux.go`, unsupported вариант, fixture-тесты и ранняя helper-ветка `cmd/camera-split/main.go`. Сверены primary-source research/layout и [outputs-validation.json](outputs-validation.json): обычные Linux tests exit 0, race exit 0 (32.439 s), без аппаратных устройств.

- `PrepareOutputs` требует real UID=0 и effective UID=0; диапазон 0..10. Count0 — строгий no-op. CLI helper принимает 1..10 и исключает worker/demo/stop-worker; возвращается до GUI/worker startup. GUI/worker под effective root отвергаются.
- Привилегированный доступ только к фиксированному `/dev/v4l2loopback`: O_NOFOLLOW/O_CLOEXEC, fstat root-owned character device. Произвольные пути/fd/helper команды снаружи API не принимаются; private hooks предназначены только для fixtures.
- Control ABI зафиксирован на 0.15.3, config72bytes, label offset8, announce_all_caps offset68; VERSION/QUERY/ADD ioctl соответствуют сохранённому исследованию заголовка. REMOVE/unload/reload отсутствуют.
- Flock на control inode сериализует наши helper-процессы и учитывает отмену context. Сначала полная инвентаризация/план, затем ADD; exact ownership labels camera-split-1..10. Duplicate labels и несовместимые caps отклоняются до мутации. Existing nodes не перенастраиваются, включая занятые; foreign minors и существующие filesystem nodes пропускаются. Гонка с внешним provisioner может привести к явному ADD error, не overwrite.
- Partial failure сохраняет уже созданные узлы с явной ошибкой. Удаления или попытки отката через REMOVE нет. `OutputPool` read-only включает активные CAPTURE-only exclusive-caps endpoints; это позволяет не принимать занятый producer за отсутствующий узел.
- При отсутствующем control node и незагруженном модуле запускается только фиксированный абсолютный `/sbin/modprobe` либо `/usr/sbin/modprobe` с `v4l2loopback devices=0`, минимальным env и bounded diagnostics. Existing module не перезагружается; packages/network/udev/permissions не меняются.
- Fixture-тесты покрывают создание10из2, повторную идемпотентность, два concurrent helper, foreign collision, partial ENOMEM, UID/EUID/version/layout, lock timeout, missing-module bootstrap и active pool. Прочитаны фактические passed logs, тесты повторно reviewer не запускал.

Ограничения: flock координирует только cooperating helpers; label — соглашение владения, не криптографическое доказательство. Kernel ADD и udev/ACL доступность десяти узлов впоследствии отдельно подтверждены target smoke ниже. Read-only OutputPool не резервирует device от будущего внешнего изменения. Первоначальный provisioner all-clear был дан до target ADD.

## Остальной объём

### Worker IPC/lifecycle: code review

**PASS по коду и локальным фактическим проверкам**, подробности ниже.

- Worker запускается тем же абсолютным executable в отдельной session (`Setsid`), с stdin `/dev/null` и пустыми DISPLAY/WAYLAND_DISPLAY. GUI владеет только клиентом; Close отменяет poller и посылает detach, не Stop. Захват принадлежит worker context, не контексту отдельного RPC/окна. Явные Stop и shutdown различены.
- IPC — только AF_UNIX; runtime-directory mode0700 с проверкой owner, socket0600. Private files требуют O_NOFOLLOW/owned regular0600, socket не заменяет foreign file/symlink или активного listener. Launch/worker flock предотвращают дублирующий старт собственных workers; stale owned socket удаляется только после проверки.
- Framing ограничивает request1MiB, response32MiB, одновременно16 connections,32 preview leases. Соединения имеют deadline/cancellation. После detach поздний poll того же clientID не возобновляет preview: bounded1024 tombstones на60s. Crash lease истекает через3s с sweep250ms, другой живой клиент сохраняет свою lease.
- Без leases отключены YUYV→RGBA и JPEG preview generation, preview cache освобождается, capture/output workers продолжают работу. Reattach использует тот же PID/захват; API `--worker-status` не создаёт preview lease. Последняя клиентская картинка не является отдельным screen-capture сервисом.
- Helper orchestration исправлена по review-рекомендациям: sudo/pkexec берутся только из фиксированных `/usr/bin`/`/bin` с проверкой root-owned executable без group/other write; argv фиксирован на абсолютный текущий binary + bounded count. Вывод ограничен4096B. Приложение не читает пароль и не меняет polkit/sudo policy. Ошибка уже запущенного helper не вызывает автоматический второй privileged prepare через pkexec.
- Persistent output endpoints не удаляются при Stop/Close/shutdown. Worker и GUI запрещены при real/effective root; privileged ветка CLI завершается до GUI/daemon. Сетевые настройки, автозагрузка/системные service units и udev не добавляются.

Граница доверия — процессы того же Unix UID. Private socket ограничивает других пользователей, но не обещает изоляцию от вредоносного процесса с тем же UID. Worker log находится в private пользовательском каталоге; возможные ambient stderr-сообщения библиотеки не являются per-frame telemetry. GUI-сессия X11 и рабочий sensor pipeline не подтверждаются только IPC fixtures.

### UI/Russian locale: reviewed and tested

`internal/desktop/localization.go` добавляет штатный русский перевод отсутствующего Fyne key `(Select one)` до создания Select; исходники зависимости, системная локаль и логирование не изменяются. Fresh-process regression проверяет реальный `ru_RU`, сохранение русского `Copy`, создание/пересоздание menu Select и отсутствие translation diagnostics.

Прочитан [localization.md](localization.md): итоговый scoped race run 7 UI tests PASS4.863s, screenshot test PASS1.140s. Покрыты startup prepare10, отмена admin authorization с сохранением существующих2 outputs, explicit retry, выбор10, Close without Stop, continued frames и reattach busy10 с восстановлением source/mode/count. [preview-10-outputs.png](preview-10-outputs.png) независимо открыт через view_image: синтетика слева, N10/все10 путей/кнопки и компактная статистика справа, перекрытия не обнаружены. Это synthetic/headless UI test, не реальная десятка kernel endpoints.

Обязательных исправлений в просмотренном UI/IPC коде не найдено.

### Фактическая локальная валидация окончательного бинарника

Прочитан [service.md](service.md): targeted `CAMERA_SPLIT_TEST_BINARY=... go test -race -mod=readonly -count=1 -v ./internal/core ./internal/demo ./internal/service` PASS (core1.020s/service10.031s). Реальный отдельный процесс текущего binary `--worker --demo` с пустыми DISPLAY продолжил10 sinks после detach >3.2s; preview counters заморожены; reattach сохранилPID/CaptureStarts1, Stop оставилdaemon/endpoints, shutdown удалилsocket. Invalid/unprivileged helper CLI проверен отдельными subprocesses, без root/device mutation.

Дополнительно непосредственно прочитаны raw Halley: [tests](raw/validation-tests.log), [race](raw/validation-race.log), [vet](raw/validation-vet.log) — все EXIT0. [Native lifecycle log](raw/validation-native.log) и [events](raw/validation-native-events.jsonl) подтверждают native X11 GUI на русском, Start N10, WM_DELETE exit0, headless continuation и reattach:

- Binary SHA256 `afe38295a68dc18fe28758a0ad46144d65a14ff2adec97d77b05181b42afbdb5`; authoritative final AFE run workerPID501312, CaptureStarts1.
- После закрытия первого GUI и3.4s worker running: InputFrames170, все10 outputs170; PreviewEnabledfalse, PreviewFrames34/PreviewEncodes23.
- Ещё через0.7s input/output192, preview counters по-прежнему34/23. Это непосредственно подтверждает прекращение preview processing при продолжающемся splitting, а не только наличие процесса.
- Новый GUI присоединился к тому жеworker с InputFrames305, CaptureStarts1; preview снова включён. Второй WM_DELETE exit0, explicit stop-worker exit0. Фактические GUI logs не содержат прежней translation failure.

**Итог локального UI/IPC/security review: PASS.** Native этот сценарий использовал synthetic camera и10 simulated sinks, не kernel devices; нельзя переносить его на аппаратный запуск. Target evidence отдельно проверен ниже. Reviewer тесты/GUI/hardware повторно не запускал.

## Финальный target evidence audit

**PASS.** Прочитаны [target-validation.md](target-validation.md), [summary.json](target-smoke/summary.json), реальные provision/deployment/inventory/run JSONL, stdout и opt-in service harness. Повторных действий на jumper reviewer не выполнял.

- `prepare-ten.jsonl` подтверждает два настоящих root CLI вызова `--prepare-outputs=10`, оба rc0 возвращают тот же mapping camera-split-1..10 → video40..49. Начальный пул содержал40/41; после первого вызова42..49 появились, после второго дополнительных nodes нет. Все10 узлов RW и loopback capabilities/labels проверены. Удаления, reload модуля и изменения udev/ACL не выполнялись.
- Production `service.ConnectOrStart` запускает отдельный непривилегированный `camera-split --worker` с реальным SV105 в изолированных runtime/state test dirs. `/proc` raw фиксирует1 physical capture+10 output writers. Это production worker/IPC path, не fake-backend и не прямой FFmpeg fanout вместо приложения.
- Независимо разобраны все10 `consumer-NN.framemd5`: ровно30 строк у каждого, каждый payload614400 bytes (YUYV640×480), у каждого30 различных MD5; пересечение всех10 множеств — **29 различных MD5**. Это совпадает со stdout/summary; все10 consumers rc0, stderr пуст.
- Raw status до/после detach3.4s: workerPID3816212/CaptureStarts1 не изменились, InputFrames и каждый из10 output Frames **9→42**, Drops0. PreviewEnabledfalse, PreviewFrames **6→6**, PreviewEncodes **5→5**. Reconnect сохранил тот жеPID/sourceopen1; EnsureOutputPool10 на busyCAPTURE pool вернул успех без новой admin preparation.
- Explicit Stop **65.427777ms**, stopped/LastError пуст. Штатный isolated daemon shutdown удалил socket и `/proc/PID`; worker.log пуст. Итоговый fuser source/metadata/all10 outputs пуст (rc1), все10 kernel nodes остались. Redundant cleanup stop-worker на уже отсутствующем socket не выдаётся за неудачу рабочих потоков.
- Независимое сравнение полных source `--all` до/после — **byte-exact equal**. YUYV640×480@30 и controls восстановлены; source controls в этой серии не записывались.
- Local current binary SHA независимо перечитан: **afe38295a68dc18fe28758a0ad46144d65a14ff2adec97d77b05181b42afbdb5**, тот же hash в target deployment;32662632 bytes, remote path `/tmp/camera-split-smoke-s_0wehjr/camera-split`. Target GUI не открывался: native RU GUI/window-close проверены локально, hardware service — headless на jumper.
- Kernel journal содержит reset другой Logitech-ветки3-3.4.3; целевых SV105/upstream reset и USB error/disconnect/over-current нет в сохранённом окне. Причинность другого reset не установлена и не объявляется исправленной.

Практические границы: аппаратный test5.71s, MJPG640×480 requested30 при exposure300/gain100 дал **actual host-arrival9.7743FPS**, а не гарантированные30. Нет доказательства длительной устойчивости/all modes, количественной экономии CPU/ватт или физической записи controls. Проверена функциональная остановка preview conversion/encoding при сохранённом потоке. Devices сохраняются пока загружен модуль; reboot/autostart не настраивались. Потоки проверки намеренно остановлены cleanup, произвольный capture не оставлен.

## Разбор ложного визуального сигнала и финальные документы

Итоговый [validation.md](validation.md) прочитан: первичное подозрение на чёрную панель **отозвано**, подтверждённого production UI defect нет. [Raw pixel audit](raw/validation-panel-original-pixels.json) показывает одинаковый ROI SHA256 `26ab8bfefe0efd190dd5f813482265b4a901dfa91aee9dc7f95c92ed2785e225` для running/reattached/послеresize. [Исходный crop](validation-reattach-settings-crop.png) независимо открыт reviewer: labels/selectors/Stop видны. Нельзя описывать resize/root-refresh как исправление доказанного бага. Промежуточный DB0 binary и `validation-final-*` сохранены как superseded diagnostics; production AFE восстановлен byte-exact, DB0 не приписан target deployment.

После ready Ливитт проверены текущие docs/CLI/status/remote path/hash/pool persistence и границы local GUI vs target headless. Проверка локальных Markdown-ссылок в root README, `apps/camera-split` и fixes-artifacts: отсутствующих целей нет. **Финальный verdict: PASS, обязательных исправлений к заявленному fixes-пакету не найдено.**
