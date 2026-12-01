# Camera Split: проверка локальной сборки и demo

Дата: 01.12.2026. Ответственный: Эдмонд Галлей (`halley`). Статус: **локальные проверки пройдены**. Проверка реальной камеры и virtual V4L2 outputs на jumper сюда не входит.

## Выполненные проверки

Рабочий каталог команд Go: `/home/codex/telescope/apps/camera-split`. Использованы `GOTOOLCHAIN=local GOPROXY=off GOSUMDB=off GOFLAGS=-mod=readonly`: проверка не скачивала зависимости и не меняла manifests. Исходники и тесты принадлежат профильным авторам; Галлей их не изменял.

| Проверка | Результат | Подтверждение |
|---|---|---|
| `go test -tags x11 -count=1 -timeout=90s ./...` | PASS, exit 0 | [validation-tests-x11.log](raw/validation-tests-x11.log) |
| `go test -race -tags x11 -count=1 -timeout=120s ./...` | PASS, exit 0 | [validation-race-x11.log](raw/validation-race-x11.log) |
| Финальный scoped UI rerun после последней правки preview/startup | PASS, 4 теста с `-race`, exit 0 | [validation-desktop-final.log](raw/validation-desktop-final.log) |
| `go vet -tags x11 ./...` | PASS, exit 0 | [validation-vet-x11.log](raw/validation-vet-x11.log) |
| Нативная сборка Linux/amd64, CGO, X11 | Готовый бинарник владельца сборки успешно запускается | `apps/camera-split/bin/camera-split`; см. нативные smoke ниже |
| `bin/camera-split --version` | `camera-split dev`, exit 0 | [validation-version.log](raw/validation-version.log) |
| Native `--demo`: окно и завершение | PASS: обнаружено окно `Camera Split — демонстрация`, SIGTERM → exit 0 | [validation-native.log](raw/validation-native.log), [окно](validation-native-window.png) |
| Native `--demo`: Start → живой preview → завершение | PASS: настоящий X11 ButtonPress/Release запускает синтетический источник; показан checkerboard/полоса, running и 51 полученный кадр; SIGTERM при работающем источнике → exit 0 | [validation-native-active.log](raw/validation-native-active.log), [живой preview](validation-native-active.png) |

Первичная компиляция Go/CGO занимает основную часть полного времени команд; время процесса не следует трактовать как длительность самих unit-тестов. Fyne/GLFW в подготовленной минимальной среде требует **`-tags x11`**. Первый запуск без этого тега завершился ошибкой отсутствующего `wayland-client-core.h` при сборке main, хотя core/desktop/linux tests прошли: [исходный лог](raw/validation-tests.log). Дополнительные Wayland-пакеты не устанавливались.

## Что проверяют существующие тесты

- Движок: один capture, независимый быстрый output при заблокированном медленном, ограниченная latest-frame очередь/счётчик замен, Stop заблокированных I/O, общая остановка при ошибке writer, rollback открытых устройств при ошибке старта, отмена context, изоляция snapshot/config. После ревью добавлена проверка недопустимых FPS (включая NaN/Inf) до открытия источника.
- Linux backend: capabilities конкретного узла вместо глобальных capabilities; исключение metadata/чужих loopback outputs; предпочтение by-id; разбор режимов/portrait/dedup, controls/menu/flags и согласованного формата; guards physical/foreign output; запрещённые значения controls не приводят к записи. Process fixtures проверяют полный кадр/владение буферами, обрыв кадра с диагностикой, отмену/Close заблокированных read/write, ошибку старта и ограниченный stderr. Эти fixtures не открывают аппаратные устройства.
- Fyne software test driver: preview-only при отсутствии virtual outputs, запуск/остановка и блокировка выбора источника, изменение размера/contain/stretch, видимая ошибка старта и восстановление выбора; controls меняются только по Apply с валидацией шага и sparse menu, inactive/unknown нельзя записать; выбор двух simulated discard outputs передаётся движку. [validation-smoke.png](validation-smoke.png) получен тестом N=2 и просмотрен.

Software driver и нативное окно проверены отдельно: первый позволяет проверить точные UI-состояния и N=2, второй подтверждает настоящий GLFW/X11 event loop, dispatch через `fyne.Do` и показ кадров после Start. Native screenshot показывает N=0; это только preview, virtual devices не создаются. Значение 16.3 FPS в одном кадре — моментальный счётчик синтетического demo под Xvfb/llvmpipe, не benchmark камеры и не обещание производительности на jumper.

## Воспроизведение нативного smoke

```sh
xvfb-run -a -s '-screen 0 1200x800x24 -nolisten tcp' python3 artifacts/2026-12-01-camera-split-build/raw/validation-native-smoke.py
CAMERA_SPLIT_NATIVE_CLICK=1 xvfb-run -a -s '-screen 0 1200x800x24 -nolisten tcp' python3 artifacts/2026-12-01-camera-split-build/raw/validation-native-smoke.py
```

Команды запускаются из `/home/codex/telescope`. Скрипт использует только `--demo`, снимает окно через FFmpeg x11grab и завершает свой процесс сигналом. Режим click использует существующую libX11/XSendEvent и координаты Start для окна 1100×720 при FYNE_SCALE=1; новых пакетов/служб не требует. TCP у Xvfb отключён. Первый пробный harness искал только старое свойство WM_NAME и не нашёл заголовок; исправлен детектор на `_NET_WM_NAME`: [первая попытка](raw/validation-native-attempt1.log). Это не зарегистрированный crash приложения. Во всех успешных native smoke stderr приложения пуст.

## Ограничения и непроверенное

- **UNTESTED:** реальные V4L2 camera→FFmpeg→v4l2loopback, несколько внешних consumers, negotiated mode на физической камере и изменение её controls. Demo discard sinks не являются Linux virtual cameras.
- **UNTESTED:** запуск приложения на jumper и фактические runtime-библиотеки/GUI-сеанс target. ABI-аудит профильного агента публикуется отдельно и не заменяет target execution.
- **UNTESTED:** длительная стабильность, нагрузочные пределы, end-to-end latency/USB dropped buffers. Краткая synthetic проверка этого не доказывает.
- Native Start/живой preview/SIGTERM при работающем источнике проверены. Отдельный native клик Stop/закрытие через кнопку оконного менеджера не проверены; программный UI Stop проверен software driver.

SSH, Arduino/serial, реальные камеры, kernel modules, package installation и сетевые настройки при этой проверке не использовались. Изменены только артефакты собственной validation-области. [Контрольные суммы итоговых исходников и бинарника](raw/validation-source-sha256.txt) фиксируют срез для продолжения работы.
