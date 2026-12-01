# Camera Split: реализация и продолжение

Дата: 01.12.2026. **Локальный бинарник собран, пакетные и race-тесты прошли; статический ABI preflight для jumper прошёл.** Vet и native Start-preview/SIGTERM smoke прошли. Реальный production Go engine с SV105 и двумя клиентами на jumper прошёл короткий аппаратный тест; target desktop GUI не открывался.

## Структура

Monorepo `/home/codex/telescope`; отдельный Go-модуль `apps/camera-split`, module `camera-split`, Go 1.24.0 в go.mod, toolchain 1.24.4, Fyne 2.8.3, CGO 1. Локальный repository не содержит remote.

| Путь | Назначение |
|---|---|
| `cmd/camera-split` | CLI и запуск нативного окна |
| `internal/core` | Контракты, жизненный цикл, fanout, preview conversion и метрики |
| `internal/linux` | V4L2 discovery/controls и FFmpeg capture/output processes |
| `internal/demo` | Явно синтетическая камера и 4 simulated discard sinks |
| `internal/desktop` | Fyne UI, contain/stretch и controls |

CLI: обычный запуск — Linux-backend без capture до кнопки «Запустить». `--demo` выбирает синтетический источник без OS camera access; simulated sinks не являются Linux-камерами. `--version` выводит default `camera-split dev` либо заданную ldflags main.version.

## Поток кадров и остановка

Один физический FFmpeg читает камеру и выдаёт raw YUYV. Движок распределяет immutable W×H×2 frames в независимые output workers и preview. У каждого output и preview latest queue ёмкостью 1, старый ожидающий кадр заменяется. Preview worker работает отдельно от capture, ticker 15 Hz, YUYV→RGBA BT.601 limited-range только для отображения. Source controls сериализованы с lifecycle.

Каждый virtual output имеет свой FFmpeg writer stdin rawYUYV→v4l2. Медленный writer не накапливает очередь и не задерживает другие writers. Ошибка capture или writer отменяет **всю сессию**, закрывает I/O и retains diagnostics; независимое восстановление одного упавшего output не реализовано. Stop ждёт завершения работников.

## Linux-backend

Discovery проверяет Device Caps через QUERYCAP-only v4l2-ctl --info, отделяет physical capture от metadata/loopback, предпочитает by-id→by-path→videoN. Поддерживаются дискретные MJPG/YUYV modes; stepwise/continuous перечисления явно отклоняются. Outputs проверяются как v4l2loopback с текущей OUTPUT capability и card name prefix `camera-split`; чужие video nodes не выбираются для записи.

После первого frame capture backend читает negotiated format/FPS. FFmpeg stderr ограничен 32 KiB; cancel/Close kills+reaps subprocesses, поздняя ошибка init может проявиться при первом read/write. Controls применяются только к physical source с set/get readback, range/step/menu/read-only/inactive validation; при Stop не откатываются. Physical exposure/gain не проксируются клиентам virtual outputs, хотя собственные driver controls у loopback существуют.

## UI и метрики

Preview слева, прокручиваемые настройки справа, split draggable, contain/stretch. Текущий UI выбирает количество N и первые N подходящих outputs, показывает пути; произвольное отдельное назначение узлов не реализовано. N=0 — только preview. Controls integer/boolean/menu применяются явно, затем перечитываются; unknown/read-only/inactive не пишутся. UI source/mode/N блокируются в активной сессии. Масштаб окна не меняет output frames.

InputFPS — arrival decoded frame в Go, не sensor clock или end-to-end latency. Output Frames — успешные записи в output-adapter pipe, не подтверждение downstream reader. Dropped — только overwrite нашей latest queue, не аппаратные потери SV105/USB/FFmpeg. Raw pipe не экспортирует приложению надёжные V4L2 error flags каждого буфера. Preview colour range не калиброван: core использует BT.601 limited, FFmpeg не нормализует source range явно.

## Сборка и проверки

Рабочая команда: `go build -tags x11 -mod=readonly -o bin/camera-split ./cmd/camera-split` из Go-модуля. Default build без tag проверен и остановился на отсутствии wayland-client-core.h; выбран X11/XWayland, дополнительные Wayland development packages не устанавливались.

- [environment.md](environment.md): локальная разрешённая подготовка, Go/GCC/FFmpeg/v4l2/GLX/Xvfb и footprint; это не target-набор.
- [validation.md](validation.md): фактические команды full-tests/race/native smoke/vet; аппаратный pipeline ими не проверен.
- [preview.png](preview.png), [validation-smoke.png](validation-smoke.png): software UI-тесты с синтетикой; не кадры SV105.
- [validation-native-active.png](validation-native-active.png): действующее нативное Fyne/GLFW-окно под Xvfb после «Запустить», N=0, 51 frame; затем SIGTERM во время capture завершился кодом 0. Native Stop-click отдельно не проверялся; Stop/N=2 проверены software UI-тестами.
- [review-vera-rubin.md](review-vera-rubin.md): независимое ревью.

## Jumper: проверенный runtime и аппаратный результат

[Read-only runtime-аудит](jumper-runtime.md) нашёл существующие FFmpeg 6.1.1/v4l2-ctl 1.26.1 и runtime GL/X11. Go/GCC/headers на target не нужны. Существующий v4l2loopback 0.15.3 после отдельного пользовательского разрешения загружен с `exclusive_caps=1,1`: outputs `/dev/video40/41`, labels `camera-split-1/2`, RW через уже имеющиеся ACL. Boot-конфигурация и udev не менялись, module оставлен загруженным.

[ABI-аудит](binary-compatibility.md) актуального бинарника прошёл: max GLIBC 2.38≤target2.39,112 imported symbol/version pairs и 15 SONAMEs доступны, missing packages нет. Текущий SHA256 `8e5dea0b697ad3713613022d58df90dce4807b739a43f90f42025fca4be56f3f`, размер 32449488 байт (30.95 MiB), `--version`: `camera-split dev`. Этот же бинарник скопирован в `/tmp/camera-split-smoke-s_0wehjr/camera-split`; прежний a50e… superseded после узкой QUERYCAP-only правки, исходные audit-логи сохранены как история.

[Target-validation](target-validation.md): successful window 22:53:58.267032–22:54:04.572466+03:00, Go integration test 5.30 s. Физический capture MJPG 640×480 requested 30, exposure 300/gain 100, фактический InputFPS 16.6832. Engine получил 66 frames, по 66 отправил в outputs, Go QueueDropped 0; preview сгенерирован. Это метрики движка/pipe, не sensor clock или гарантия отсутствия потерь до Go.

Клиент 1 прочёл 40 валидных YUYV 640×480 кадров по 614400 bytes; клиент 2 — 60. Все 40 MD5 первого найдены у второго,40 различных совпавших кадров. После завершения первого клиента engine оставался running, второй дочитал60. Stop 55.722583ms, три FFmpeg producer reaped, fuser source/metadata/outputs пуст. Исходный YUYV 640×480@30 восстановлен, controls и полный --all совпали byte-exact. Source controls намеренно не записывались; эта серия не проверяет аппаратный SetControl.

Первый abort до capture и raw обоих запусков сохранены. В обоих окнах зарегистрирован reset другой Logitech-ветки USB3-3.4.3; причина неизвестна, на целевой ветке SV105 USB3-5… ошибок/reset/disconnect/over-current нет. Discovery изменён с --all на --info, чтобы не опрашивать controls/форматы всех посторонних камер; это не доказанное исправление Logitech-reset. Scoped backend tests/race и rebuild прошли, ABI imports не изменились.

## Продолжение

Для готового запуска в desktop-терминале jumper: `/tmp/camera-split-smoke-s_0wehjr/camera-split`, затем выбрать SV105/MJPG 640×480@30/N=2 и «Запустить». Сам GUI на target ещё не открывался; локальный native demo и реальный target engine — разные подтверждения. В `/tmp` файл временный, загрузка loopback после reboot автоматически не настроена. Подробности: [README приложения](../../apps/camera-split/README.md), [target-runtime](../../apps/camera-split/docs/jumper-runtime.md), AGENTS.md.

Длительная устойчивость, N>2, все modes/controls, аппаратная запись controls, пользовательский target GUI и пригодность изображения для гидирования остаются открытыми. Дополнительных испытаний после завершённой серии команда не выполняет.
