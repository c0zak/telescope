# Camera Split

Нативное настольное приложение Go/Fyne для Linux: один физический V4L2-источник и до **10** независимых виртуальных видеовыходов. Поток принадлежит отдельному фоновому worker; окно можно закрыть, сохранив захват и работу клиентов.

Текущий пакет: [исправления и проверки](../../artifacts/2026-12-01-camera-split-fixes/README.md). Локальные tests/race/vet и отдельный headless worker проверены; новый service/worker прошёл короткий аппаратный тест с SV105 и десятью независимыми клиентами. Нативный RU GUI/close/reattach также проверен: PASS. [Первоначальная версия с двумя выходами (FIRST)](../../artifacts/2026-12-03-mega-cleanup/history.md) сохранена как история, её аппаратный PASS не подменяет новую проверку.

## Сборка и запуск

```sh
cd /home/codex/telescope/apps/camera-split
go build -tags x11 -mod=readonly -o bin/camera-split ./cmd/camera-split
./bin/camera-split
```

Нужно графическое окружение X11 либо XWayland. Native Wayland backend этим build не используется. Runtime на jumper и локальная разработка разделены: [jumper-runtime.md](docs/jumper-runtime.md), [development.md](docs/development.md). Новые build-пакеты на jumper для запуска готового бинарника не нужны.

Обычный запуск присоединяет окно к уже работающему пользовательскому worker либо запускает его тем же бинарником в отдельном процессе. Физический capture начинается после «Запустить». На старте асинхронно проверяется пул десяти принадлежащих приложению outputs; если узлов не хватает, приложение пытается выполнить отдельный helper с уже имеющимся `sudo -n` правом, затем предлагает системный `pkexec`-диалог при необходимости. Окно и worker не запускаются от root. Подробности и отмена подготовки: [linux-setup.md](docs/linux-setup.md).

## Готовый запуск на jumper

В терминале своего desktop-сеанса на jumper:

```sh
/tmp/camera-split-smoke-s_0wehjr/camera-split
```

Десять nodes `/dev/video40`…`/dev/video49` с labels `camera-split-1`…`camera-split-10` уже подготовлены и оставлены после теста. Пользовательские RW обеспечены существующими системными правилами; модуль не перезагружался. На момент завершения проверки streams/worker остановлены, камера свободна. Следующий GUI сам запускает/подключает worker; повторная подготовка полного pool не вызывает admin prompt. Путь `/tmp` временный, boot/systemd/autostart не настраивались.

Короткий [target-тест](../../artifacts/2026-12-01-camera-split-fixes/target-validation.md) дал каждому из 10 клиентов 30 валидных YUYV640×480 кадров и 29 общих различных MD5. После detach3.4s worker/всеoutputs продолжили поток, preview counters замерли; reconnect сохранилPID/source-open1. Actual host FPS 9.7743 приrequested 30 — не обещание 30 FPSна 10 выходах, причина не локализована. Нативное окно на пользовательском дисплее jumper этим тестом не открывалось.

## Работа с окном

- Слева — preview, справа — прокручиваемые настройки источника/режима/выходов; разделитель перетаскивается. «Растянуть изображение» меняет только отображение preview, не геометрию output-кадров.
- Выберите физическую камеру, дискретный MJPG/YUYV-режим и N от 0 до 10. N=0 — толькоpreview. Пути выбранных outputs показаны; используется первый N подходящих узлов. При недостатке доступных устройств «Запустить» недоступно до подготовки/освобождения узлов либо выбора меньшего N.
- Controls источника integer/boolean/menu применяются отдельно кнопкой «Применить», затем перечитываются. Read-only/inactive не записываются; unknown types доступны только для чтения. Изменённые physical controls не откатываются автоматически по Stop.
- «Остановить» завершает capture и output-процессы, оставляя worker живым и виртуальные узлы на месте. Закрытие окна **не останавливает поток**: оно отсоединяет GUI и отключает его preview.
- Повторный запуск окна показывает состояние того же worker: источник, режим, N, счётчики. Конфигурация восстановления не отправляет повторный Start или записи controls.

Русский placeholder Fyne исправлен добавлением перевода приложения до создания Select; сообщения `(Select one)`/`Translation failure` не подавляются лог-фильтром, причина исправлена. Локаль ОС и язык пользователя не меняются. [Доказательства](../../artifacts/2026-12-01-camera-split-fixes/localization.md).

## Управление worker

```sh
# Только статус JSON, без открытия окна и без включения preview.
./bin/camera-split --worker-status
# Остановить capture и фоновый процесс; loopback-узлы остаются.
./bin/camera-split --stop-worker
# Запустить headless worker вручную; DISPLAY не требуется.
./bin/camera-split --worker
```

GUI обычно сам выполняет запуск/подключение, вручную стартовать worker заранее необязательно. `--worker`, `--stop-worker`, `--worker-status` — взаимоисключающие режимы. IPC — приватный AF_UNIX socket пользователя, без HTTP/TCP. Постоянные systemd/autostart/sudoers/polkit настройки не создаются. Это сохранение процесса после закрытия GUI, не обещание автозапуска/сохранения потоков после перезагрузки.

## Demo

```sh
./bin/camera-split --demo
./bin/camera-split --demo --worker-status
./bin/camera-split --demo --stop-worker
```

Demo использует отдельный worker/socket, синтетическую камеру и десять явно обозначенных программных discard sinks. Это не Linux-видеоустройства. Demo не подключается к реальному worker.

## Ресурсы, видео и границы

Worker открывает физический источник один раз; каждый output имеет независимый writer и очередь одного последнего кадра. Медленный output не накапливает память и не блокирует другие writers. Ошибка capture/writer останавливает всю сессию; независимое восстановление одного упавшего writer не реализовано.

Без GUI capture и нужное для outputs декодирование продолжаются. Preview RGBA conversion, JPEG encoding и GUI-rendering не выполняются после detach; при аварийном завершении GUI preview lease истекает примерно через 3 секунды. Это проверено остановкой counters `PreviewFrames/PreviewEncodes` при продолжающемся росте видеосчётчиков; CPU-проценты здесь не измерялись. Второй открытый GUI сохраняет свой preview.

Outputs — YUYV выбранного размера. Их служебные controls принадлежат loopback-драйверу и не проксируют exposure/gain физической камеры. N≤10 — ограничение приложения; количество одновременных readers отдельного узла дополнительно ограничено драйвером. InputFPS — arrival decoded frame в Go, output Frames — запись в producer pipe, Dropped — overwrite очереди приложения. Эти метрики не являются sensor timestamps, подтверждением downstream delivery или счётчиками USB-ошибок. FFmpeg raw pipe не экспортирует надёжный V4L2 error flag каждого буфера. Preview BT.601 limited-range не является фотометрической калибровкой.

Linux-backend выбирает physical capture по capabilities, исключает metadata-only/loopback из источников, предпочитает существующие by-id→by-path→videoN. Поддерживаются дискретные MJPG/YUYV modes; stepwise/continuous перечисления явно отклоняются. Outputs проверяются как v4l2loopback с label prefix `camera-split`; собственные активные outputs узнаются и при reconnect.

## Документы

- [Текущие требования](../../artifacts/2026-12-01-camera-split-fixes/requirements.md), [service](../../artifacts/2026-12-01-camera-split-fixes/service.md), [локализация](../../artifacts/2026-12-01-camera-split-fixes/localization.md), [ABI](../../artifacts/2026-12-01-camera-split-fixes/binary-compatibility.md).
- [Исторический осмотр устройств](../../artifacts/2026-12-01-jumper-hardware/devices.json): адреса служат справкой, не жёсткими константами программы.
- [AGENTS.md](../../AGENTS.md): правила машины и команды.
