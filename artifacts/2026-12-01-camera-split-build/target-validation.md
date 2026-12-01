# Проверка camera-split на jumper

Дата: 01.12.2026. Единственный исполнитель аппаратного этапа — Galileo. Проверка разрешена пользователем: временное копирование готового приложения, загрузка уже установленного v4l2loopback с двумя выходами и проверка SV105 → два клиента. Сетевые настройки, пакеты, Arduino, USB-питание/reset/unbind и удалённые репозитории не изменялись.

## Результат

**PASS:** реальный `core.Engine` с production `linux.Backend` захватил SV105 одним FFmpeg-процессом и раздал поток через два других FFmpeg producer-процесса в `/dev/video40` и `/dev/video41`. Два независимых FFmpeg consumer-процесса одновременно прочитали и декодировали выходы. Это проверка того же Go backend/engine, который использует приложение; отдельные producer-команды в обход приложения не применялись.

Окно успешной проверки: **22:53:58.267032–22:54:04.572466+03:00**, сам Go integration test — **5.30 s**, exit 0. Исходный режим захвата в проверке — MJPG 640×480, requested 30 FPS, текущие controls manual exposure 300 / gain 100 / dynamic FPS 0. Controls намеренно не записывались.

| Проверка | Наблюдение |
|---|---|
| Источник | `/dev/v4l/by-id/usb-Sonix_Technology_Co.__Ltd._SVBONY_SV105_SN0001-video-index0` → `/dev/video6` |
| Виртуальный выход 1 | `/dev/video40`, label `camera-split-1` |
| Виртуальный выход 2 | `/dev/video41`, label `camera-split-2` |
| Клиент 1 | 40 декодированных YUYV кадров 640×480; каждый 614400 bytes; rc 0; stderr пуст |
| Клиент 2 | 60 декодированных YUYV кадров 640×480; каждый 614400 bytes; rc 0; stderr пуст |
| Согласованность | Все 40 MD5 клиента 1 найдены у клиента 2; 40 различных совпавших кадров |
| Независимость клиентов | После закрытия первого клиента engine оставался running, второй продолжил до 60 кадров |
| Engine | 66 полученных кадров, по 66 отправленных на каждый output; Go queue drops 0 |
| Частота | Engine InputFPS 16.6832 по host arrivals; это не sensor timestamps и не максимальная частота камеры |
| Preview | `PreviewLatest` вернул реальное изображение и ненулевую generation |
| Остановка | 55.722583 ms; state stopped, LastError пуст |
| Процессы | Одна physical capture, два output producer; все три reaped после Stop |
| Освобождение | `fuser` для source/metadata/video40/video41 после остановки пуст, rc 1 |
| Восстановление | Исходный YUYV 640×480 @ 30 восстановлен; полный `v4l2-ctl --all` до/после байт-в-байт равен, все controls совпали |
| Kernel | Только reset другой камеры `usb 3-3.4.3`; нет USB error/disconnect/over-current и нет reset целевой ветки SV105 `usb 3-5...` |

Нулевые Go queue drops не доказывают отсутствие потерь до Go/в USB. Тест короткий, не подтверждает длительную устойчивость, максимальную нагрузку/FPS, N>2, работу GUI на пользовательском дисплее или пригодность изображения для гидирования. Native GUI ранее проверен локально; на jumper GUI в чужой desktop не запускался. На jumper само приложение проверено `--version`, а реальный pipeline — отдельным Go test binary без Fyne, собранным из тех же production core/backend исходников.

## Первый консервативный abort и исправление

Первый запуск **22:50:47.520012–22:50:48.505168+03** был остановлен монитором за ~1 s до начала захвата: kernel зарегистрировал reset другой Logitech-камеры `usb 3-3.4.3`. USB error/disconnect/over-current и reset SV105 отсутствовали. Причинная связь reset с опросом не доказана; такие же события другой ветки были до этой работы. Controls и полный snapshot остались равны.

Discovery был уменьшен с `v4l2-ctl --all` до `--info` (QUERYCAP only), чтобы не читать controls/форматы всех несвязанных камер. Для выбранной камеры Describe и проверка negotiated формата сохранены. Новый fixture утверждает этот argv; scoped `go test ./internal/linux` и `go test -race ./internal/linux` прошли. Приложение пересобрано теми же флагами; ABI/GLIBC imports не изменились.

Координатор разрешил один focused retry. Его монитор останавливает тест при USB error/disconnect/over-current/failed на любой ветке или reset целевой ветки `usb 3-5...`; другие reset сохраняются отдельно. В успешной попытке снова зарегистрирован reset другой Logitech-ветки, без ошибок целевого тракта. Дальнейшие аппаратные повторы не выполнялись. Исходные abort-артефакты сохранены отдельно, не перезаписаны; подробности в `target-smoke/methodology-adjustment.md`.

## Изменения на jumper

До начала модуль v4l2loopback 0.15.3 был установлен, но не загружен, `/dev/video40` и `/dev/video41` отсутствовали; активных пользователей SV105 не было. `sudo -n` был доступен.

Выполнена единственная административная команда:

```sh
sudo -n modprobe v4l2loopback devices=2 video_nr=40,41 card_label=camera-split-1,camera-split-2 exclusive_caps=1,1
```

Модуль оставлен загруженным, два узла — готовыми для приложения, согласно разрешению пользователя. Оба узла имели пользовательские RW права через существующие ACL; права/udev не менялись. После закрытия producer узлы снова объявляют OUTPUT, формат после теста YUYV 640×480. Никаких автозапусков/постоянных modprobe-конфигов не создавалось; загрузка модуля не гарантирована после перезагрузки.

Временный каталог: `/tmp/camera-split-smoke-s_0wehjr` (0700). В нём оставлены:

- `camera-split`: актуальный native app, 32449488 bytes, SHA256 `8e5dea0b697ad3713613022d58df90dce4807b739a43f90f42025fca4be56f3f`.
- `camera-split-integration.test`: первоначальный harness, SHA256 `27b6e58fc6f67f75bf6513bbc4f95d2af3dcf14116b401ec2fe50917a4638ff5`.
- `camera-split-integration-v2.test`: успешный harness с QUERYCAP fix, SHA256 `da0d7d276358c8cbf7bee69e1d3a4a36b8d25a5d3db295299b08ea58e7ba8f53`.

Копирование выполнено SSH stdin через gate → jumper с BatchMode/StrictHostKeyChecking, без host-key updates, forwarding или multiplex sockets. Совпадение SHA проверено на target. `camera-split --version` → `camera-split dev`, rc 0. Readelf подтвердил максимум GLIBC 2.38; установленная target GLIBC 2.39 совместима, отдельный ABI audit Tycho подтвердил неизменность всех 112 GLIBC imports и DT_NEEDED.

## Артефакты и воспроизведение

Все относящиеся к этапу файлы — в `target-smoke/`:

- `inventory.jsonl`, `provision.jsonl` — исходная инвентаризация, единственный modprobe и проверка прав/labels/caps.
- `deployment*.json`, `querycap-target-binary-check.jsonl` — копирование, SHA и target `--version`/readelf.
- `hardware-run.jsonl`, `hardware-test.stdout.log`, `run-hardware-remote.py` — первый abort.
- `attempt-2-hardware-run.jsonl`, `attempt-2-hardware-test.stdout.log`, `run-hardware-attempt-2-remote.py` — успешная попытка, snapshots/restore и kernel journal.
- `consumer-1.framemd5`, `consumer-2.framemd5`, `summary.json` — извлечённые результаты клиентов и машинная сводка.
- `*-command.json` — точные SSH argv и remote scripts; SSH stderr сохранены отдельно.
- `querycap-fix-validation.json` — scoped tests/race.

Integration test находится в `apps/camera-split/internal/linux/jumper_integration_test.go`. По умолчанию он SKIP и не открывает устройства; для запуска требуются `CAMERA_SPLIT_HARDWARE_TEST=1`, явные `CAMERA_SPLIT_SOURCE` и `CAMERA_SPLIT_OUTPUTS`. Сам тест не загружает модуль и не меняет source controls. В этой сессии внешняя оболочка гарантировала ограничение времени, убийство только собственной process group и восстановление исходного формата в finally.
