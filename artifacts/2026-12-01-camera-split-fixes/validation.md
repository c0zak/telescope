# Camera Split: проверка исправлений

Ответственный: Галлей. Дата: 01.12.2026. **Статус: PASS для локальной проверки кода, RU-локализации, production IPC и нативного demo lifecycle.** Проверка реальных десяти V4L2 outputs на jumper сюда не входит.

Итоговый бинарник `apps/camera-split/bin/camera-split`: SHA256 **`afe38295a68dc18fe28758a0ad46144d65a14ff2adec97d77b05181b42afbdb5`**. После диагностической ветки восстановлен этот же исходный бинарник; [финальная проверка SHA](raw/validation-final-binary-sha256.txt) подтверждает точное совпадение. Новые full/native прогоны после восстановления не нужны: приведённые основные проверки выполнены на этом AFE-бинарнике/исходном срезе. Validation не меняла исходники или manifests.

## Проверки кода

Выполнены по одному полному прогону с `GOTOOLCHAIN=local GOPROXY=off GOSUMDB=off GOFLAGS=-mod=readonly` из `apps/camera-split`:

| Команда | Результат | Лог |
|---|---|---|
| `go test -tags x11 -count=1 -timeout=120s ./...` | PASS, exit 0 | [tests](raw/validation-tests.log) |
| `go test -race -tags x11 -count=1 -timeout=120s ./...` | PASS, exit 0 | [race](raw/validation-race.log) |
| `go vet -tags x11 ./...` | PASS, exit 0 | [vet](raw/validation-vet.log) |

Пакеты: core, desktop, Linux parsers/process/provision fixtures и production service IPC. Физические gated tests обычными прогонами не включались. Работа настоящего окна проверялась отдельно ниже, не подменялась software test driver.

## Нативный production lifecycle

Команда: `xvfb-run -a -s '-screen 0 1200x800x24 -nolisten tcp' python3 artifacts/2026-12-01-camera-split-fixes/raw/validation-native-lifecycle.py`.

RU окружение: `LANG=ru_RU.UTF-8 LC_ALL=ru_RU.UTF-8 LANGUAGE=ru_RU:ru`; `FYNE_SCALE=1`, software OpenGL. Private XDG runtime/state/config/cache из временного каталога mode 0700 изолировали worker от пользовательского сеанса. Использовались настоящий AF_UNIX controller и отдельный `--worker`, без fake controller. Только синтетическая камера и десять simulated discard sinks — kernel virtual cameras этим demo не создаются.

[Harness](raw/validation-native-lifecycle.py), [общий лог](raw/validation-native.log), [структурированные события](raw/validation-native-events.jsonl). Все status-пробы выполнялись через `--demo --worker-status`, без preview lease.

1. В настоящем окне выбрано N=10 и нажата Start. Работающий checkerboard/полоса и десять `demo://discard/...` показаны на [скриншоте](validation-native-running10.png).
2. Окно закрыто **WM_DELETE_WINDOW**, без Stop и без убийства worker. GUI завершился с exit 0; worker PID `501312` продолжил получать/распределять кадры.
3. После 3.4 и 4.1 с без GUI все десять выходов продолжали работу; между этими пробами RGB/JPEG preview-счётчики не увеличивались.
4. Повторное GUI подключилось к тому же PID: `CaptureStarts=1`, десять выходов сохранены, preview возобновился. [Reattached screenshot](validation-native-reattached10.png), [непосредственный crop настроек из того же файла](validation-reattach-settings-crop.png) подтверждают controls/source/mode/selected10. Второго capture не запускалось.
5. Второе WM_DELETE_WINDOW завершило GUI с exit 0. `--demo --stop-worker` выполнился с exit 0; socket удалён, `/proc/501312` отсутствует. Фоновых процессов проверки не осталось.

| Проба | InputFrames | Каждый из 10 Outputs.Frames | PreviewEnabled | PreviewFrames | PreviewEncodes | CaptureStarts |
|---|---:|---:|---|---:|---:|---:|
| До первого закрытия | 62 | 62 | true | 31 | 21 | 1 |
| Без GUI, +3.4 с | 170 | 170 | false | 34 | 23 | 1 |
| Без GUI, +4.1 с | 192 | 192 | false | 34 | 23 | 1 |
| Повторное подключение | 305 | 305 | true | 89 | 60 | 1 |

Между первой пробой и фактическим закрытием снимался screenshot, поэтому preview-счётчики успели немного вырасти; headless-сравнение делается между двумя пробами после закрытия. Все десять очередей в этом коротком demo имели Dropped=0. PreviewFrames считает преобразования preview, PreviewEncodes — JPEG encoding; их заморозка подтверждает остановку этих операций. **Точная экономия CPU не измерялась.** Это не аппаратные dropped-frame метрики. Отдельный preview sequence status CLI не публикует; ради проверки не выполнялся poll, который активировал бы preview.

## Русская локализация

В корректно подготовленном sandbox оба настоящих GUI stdout/stderr-лога пусты: [GUI1](raw/validation-gui-1.log), [GUI2](raw/validation-gui-2.log). Ошибка перевода `(Select one)` не воспроизводилась при выборе source/mode/N=10 и повторном открытии.

Первоначальный проход сохранён в [validation-attempt1](raw/validation-attempt1/validation-native.log). Его GUI1 содержит два предупреждения о cache-directory из-за не созданного заранее parent XDG_CACHE_HOME в harness; ошибок перевода нет. Для основного прохода state/config/cache parents созданы mode 0700, оба GUI лога чистые. Это исправление тестового окружения, не приложения.

## Отозванная визуальная диагностика

При просмотре полного reattach PNG через инструмент изображения правая область выглядела чёрной. Первоначальное заключение о UI-регрессии **отозвано**: извлечение RGB-пикселей из того же исходного PNG показывает нормальные labels/buttons. Авторитетные доказательства — actual PNG pixels, не ошибочная интерпретация полноразмерного inline-представления.

[Проверка ROI и metadata](raw/validation-panel-original-pixels.json): исходные PNG 1200×800, RGB24; ROI x=780, y=15, width=310, height=300 содержит 279000 RGB bytes. У running, reattached и resize-probe **одинаковый** ROI SHA256:

`26ab8bfefe0efd190dd5f813482265b4a901dfa91aee9dc7f95c92ed2785e225`.

Во всех трёх ROI доля pixels max(R,G,B)>64 равна 0.0287956989, среднее RGB 39.0544982. [Crop исходного reattach](validation-reattach-settings-crop.png) просмотрен отдельно: панель видна. Поэтому resize-probe не доказывает баг приложения и не является old-fail/new-pass. Evidence оставлено в [resize log](raw/validation-resize-native.log) и screenshots; диагностическая root-refresh правка была удалена владельцем, исходный AFE SHA восстановлен. **Подтверждённого source bug панели и исправления такого бага нет.**

Пока шло уточнение, дополнительная проверка промежуточного, впоследствии отменённого DB0-бинарника уже успела закончиться с PASS и cleanup; её файлы `validation-final-*` сохранены только как диагностическая история. Они не определяют итоговый SHA, не подменяют основные AFE-результаты и не доказывают устранение дефекта. Повторных full tests из-за ложной визуальной диагностики не выполнялось.

## Границы

Никаких SSH, реальной камеры/serial, kernel module операций, package installation или вызова root-helper в рамках этой проверки. Физическое создание/сохранение десяти loopback устройств, реальная камера с десятью consumers и поведение после reboot здесь **UNTESTED**. Synthetic worker подтверждает продолжение текущей сессии после закрытия GUI, не автозапуск после завершения worker/выхода пользователя/перезагрузки. Предыдущие hardware-отчёты не приписываются новой версии автоматически.

[Контрольные суммы исходников и бинарника](raw/validation-source-sha256.txt) фиксируют основной проверенный срез. Основные PASS-результаты и исправление ошибочной визуальной интерпретации переданы координатору и профильным владельцам.
