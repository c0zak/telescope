# Camera Split: независимый фоновый worker

Кассини. Дата: 01.12.2026. Реализация и локальная проверка завершены; физические устройства в этих тестах не открывались. Нативную проверку закрытия/повторного открытия GUI выполняет Галлей, целевой privileged helper и реальные V4L2 endpoints — Галилей в отдельных артефактах.

## Итоговая модель

Один непривилегированный процесс `--worker` владеет Engine, захватом камеры и процессами FFmpeg выходов. Нативный GUI — клиент. Закрытие GUI отключает только его IPC/polling и preview lease, не вызывает `Engine.Stop`. Повторный запуск GUI присоединяется к тому же worker и текущим конфигурации, статистике и потоку.

Worker запускается тем же бинарником с `Setsid`, stdin `/dev/null`, независимым контекстом процесса и файлами журнала. GUI не устанавливает systemd service, autostart, sudoers/polkit policy и не меняет сетевые настройки. Используется только AF_UNIX, без HTTP/TCP.

Кнопка «Остановить» останавливает потоки, оставляя worker живым. `--stop-worker` останавливает Engine и сам worker, удаляет его socket. V4L2 loopback endpoints не удаляются.

## CLI и диагностика

```sh
cd /home/codex/telescope/apps/camera-split
go build -tags x11 -mod=readonly -o bin/camera-split ./cmd/camera-split
bin/camera-split --version
bin/camera-split --demo
bin/camera-split --demo --worker-status
bin/camera-split --demo --stop-worker
```

Обычный запуск GUI использует реальный backend. `--worker` запускает только headless worker, до `app.NewWithID`, без требования `DISPLAY`. `--demo` выбирает отдельный синтетический источник и десять явно обозначенных программных discard sinks. Они не выдаются за Linux devices.

`--worker-status` — read-only JSON `core.Status`: `State`, `Config`, `InputFrames`, `InputFPS`, `Outputs`, `WorkerPID`, `CaptureStarts`, `PreviewEnabled`, `PreviewFrames`, `PreviewEncodes`. Эта команда **не активирует preview**. Для demo и реальных устройств используются разные socket/lock/log names, поэтому demo GUI не может случайно подключиться к реальному worker.

`--prepare-outputs=1..10` — отдельная ветка до GUI/worker, выполняющая только root provisioning helper и печатающая JSON devices. Нулевое/отрицательное/слишком большое значение, несовместимые флаги и непривилегированный вызов завершаются ошибкой, не открывая окно. UID 0 или EUID 0 запрещены для GUI и camera worker.

GUI асинхронно проверяет owned pool через worker. При наличии всех десяти узлов, включая занятые узлы своего работающего worker, helper не вызывается. При недостающих узлах клиент пробует существующее право `sudo -n -- <absolute executable> --prepare-outputs=10`, затем обычный `pkexec` authentication dialog при отсутствии права. Пароли не читаются. Используются только фиксированные root-owned `/usr/bin` или `/bin` executables, фиксированная команда и bounded diagnostics 4096 bytes; политика ОС не изменяется. Отмена/ошибка сохраняет доступ к уже существующим выходам.

## Снижение нагрузки без GUI

Worker Engine начинает с выключенным preview. Только poll активного GUI создаёт lease. Пока GUI открыт, отдельный latest-frame worker преобразует YUYV → RGBA не чаще 15 FPS; service кодирует JPEG только при запросе нового поколения кадра. GUI получает сжатое изображение, не raw YUYV.

При нормальном закрытии GUI выполняется detach: lease удаляется сразу, RGB/JPEG работа выключается, ссылки на последний preview освобождаются. Tombstone ClientID предотвращает повторную активацию запоздавшим отменённым poll. При аварийном завершении GUI lease истекает через 3 секунды с проверкой каждые 250 ms. Отключение одного GUI сохраняет lease второго.

Захват и нужное для виртуальных выходов MJPG→YUYV декодирование продолжаются. `PreviewFrames`/`PreviewEncodes` не растут без preview, а `InputFrames` и счётчики выходов продолжают расти. Эти свойства проверены тестами. Аппаратные timestamps и downstream delivery из этих счётчиков не следуют.

## IPC и границы

- Runtime: `$XDG_RUNTIME_DIR/camera-split/` (0700), fallback — private user-cache runtime, если XDG_RUNTIME_DIR отсутствует.
- Socket: `worker.sock` или `demo-worker.sock`, mode 0600. Directory/file ownership и права проверяются; symlink для lock/log leaf отклоняется.
- `flock` worker lock гарантирует одного владельца; отдельный launch lock координирует одновременные GUI launches. Активный чужой Unix socket и обычный файл не заменяются; stale socket удаляется только после получения worker lock и проверки владельца/типа.
- Журнал: private `camera-split/worker.log` под XDG_STATE_HOME, fallback user cache; demo имеет отдельный файл.
- Length-prefixed JSON: максимум 1 MiB request, 32 MiB response, максимум 16 одновременных запросов и 32 preview leases. Соединения имеют deadlines, отмена клиентского запроса закрывает его сокет. Streaming session использует **контекст worker**, а не контекст запроса GUI.
- `core.Controller` реализуют локальный Engine и service.Client. Client Snapshot/PreviewLatest возвращают локальный cache и не блокируют UI. Client backend не умеет открывать физические FrameReader/FrameWriter; это разрешено только worker.
- Core ограничивает конфигурацию десятью выходами. Захват один; каждый output и preview имеют очередь одного последнего кадра. Медленный output не накапливает память и не блокирует другие output workers.

## Финальная локальная проверка

```sh
CAMERA_SPLIT_TEST_BINARY=/home/codex/telescope/apps/camera-split/bin/camera-split \
  go test -race -mod=readonly -count=1 -v \
  ./internal/core ./internal/demo ./internal/service
```

Результат: **PASS**, core 1.020 s; service 10.031 s; demo без отдельных test files.

Проверены:

1. Slow output не останавливает capture/другой output; overwrite учитывается, source открывается один раз.
2. Ошибка output закрывает source; частичный startup откатывает уже открытые ресурсы; отмена контекста завершает worker goroutines; invalid FPS не открывает source.
3. GUI client detach сохраняет десять потоков; headless preview conversion/encoding counters не растут; reconnect использует тот же PID и `CaptureStarts == 1`.
4. Второй GUI сохраняет свой preview после detach первого; crash lease первого клиента истекает без остановки потоков.
5. Oversized requests, замена обычного файла под видом socket и небезопасные права отклоняются; helper diagnostics ограничены.
6. **Настоящий отдельный процесс текущего бинарника** `--worker --demo` запущен через `ConnectOrStart` с пустыми DISPLAY/WAYLAND_DISPLAY. После disconnect клиента через >3.2 s source и десятый sink продолжают работать, preview counters заморожены. Reconnect — тот же PID/sourceopen1; Stop останавливает streams, но daemon и десять simulated endpoints остаются; Shutdown удаляет socket. Этот тест прошёл за 3.65 s.
7. Отдельные CLI subprocesses с invalid/unprivileged `--prepare-outputs` аргументами завершаются до GUI/worker, тест 0.05 s.

## Бинарник этой проверки

- Путь: `/home/codex/telescope/apps/camera-split/bin/camera-split`.
- SHA256: `afe38295a68dc18fe28758a0ad46144d65a14ff2adec97d77b05181b42afbdb5`.
- Размер: 32 662 632 bytes.
- Go 1.24.4, Fyne 2.8.3, Linux amd64, CGO=1, build tag `x11`.
- `--version`: `camera-split dev`.

Артефакт фиксирует локальную реализацию и проверку; наличие драйвера, создание десяти физических V4L2 nodes, работа конкретных clients и аппаратный захват подтверждаются только отдельной целевой проверкой. Никаких SSH, установок пакетов или изменений сетевых настроек Кассини в этой работе не выполнял.

## Отменённая focused UI-сборка — только история

После добавления Hubble `window.Content().Refresh()` после асинхронного применения GUI state выполнена только cached native rebuild той же командой. Core, service и Linux adapter не менялись, полные тесты и аппаратный pipeline повторно не запускались.

- Сборка: PASS; `--version`: `camera-split dev`.
- Промежуточный SHA256, **не текущий и не для развёртывания**: `db0c9c261ac9e7086c9c25fa3752c174a34c568021fcb9006fe6f17d47ec48df`.
- Размер: 32 662 688 bytes.
- Этот промежуточный вариант отменён решением координатора и не предназначен для target.

Галлей отдельно уточнил: исходный PNG, воспринимавшийся чёрным, содержит нормальную панель при анализе raw pixels; поэтому утверждение «старый бинарник воспроизводимо падает на ROI, новый исправляет» **не подтверждено**. Дополнительный Refresh не объявляется доказанным исправлением rendering bug. Подтверждённый результат его проверки следует брать из артефакта Галлея.

Hubble удалил только неподтверждённый Refresh; повторная cached native build прошла и восстановила **байт-в-байт исходный проверенный бинарник**. Текущий SHA256 снова `afe38295a68dc18fe28758a0ad46144d65a14ff2adec97d77b05181b42afbdb5`, размер 32 662 632 bytes, `--version` — `camera-split dev`. Core/service/Linux adapter не менялись; новые полные, нативные или аппаратные тесты после восстановления не требуются, поскольку восстановлен тот же бинарник, на котором они уже выполнены. Координатор и ответственные агенты уведомлены.
