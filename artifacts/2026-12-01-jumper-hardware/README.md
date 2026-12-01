# Jumper: Arduino Uno и SVBONY SV105

Дата задания: 01.12.2026. **Сбор и сводка измерений завершены; независимое итоговое ревью Vera Rubin: PASS.** Проверены устройства на `jumper` (`motchenko-nix`), доступ через `gate`. Все артефакты локальные; основной протокол не изменён.

## С чего продолжать следующей сессии

1. Прочитать [devices.json](devices.json) и [devices.md](devices.md): там устойчивые адреса, назначение capture/metadata и текущий владелец serial.
2. Для камеры использовать `/dev/v4l/by-id/usb-Sonix_Technology_Co.__Ltd._SVBONY_SV105_SN0001-video-index0`; index1 — метаданные, не изображение. Проверять VID/PID/serial/effective Device Caps и уникальность устройства при каждом запуске.
3. Для Arduino использовать `/dev/serial/by-id/usb-Arduino__www.arduino.cc__0043_557353232353515050C1-if00`; на момент проверки порт держал `serial-monitor` PID 3790645. Не открывать его параллельно и не посылать команды без согласования управления; открытие Uno может вызвать reset.
4. Перед повторным захватом убедиться, что камера свободна. Для SSH/операций соблюдать действующие пользовательские правила и актуальный scope разрешения; разрешение этой диагностической серии не является разрешением на движения/прошивку/сетевые изменения.
5. Прочитать [test-results.md](test-results.md), [camera-controls.md](camera-controls.md) и [decisions-and-open-questions.md](decisions-and-open-questions.md), затем использовать точные команды из [commands.md](commands.md) и raw JSONL.

## Основные факты

- Идентифицированы Arduino Uno R3 и SV105; существуют by-id и by-path. `ttyACM0`, `video6`, `video7` — динамические цели на момент проверки. Своих udev-правил/симлинков не создавали.
- Камера имеет 14 уникальных объявленных сочетаний format/resolution/FPS: MJPG и YUYV, 7 размеров. В 17 V4L2 capture-запусках (14 baseline + 2 длинные пробы + 1 exposure comparison) получены **2770 dequeued / 2766 без error flag / 4 error-flagged**; один YUYV-буфер короткий.
- При ручной экспозиции 300 / gain 100 MJPG давал около 16.66 FPS. При экспозиции 100 / том же gain 100 MJPG 640×480 дал 29.9752 FPS steady. **16.67 не предел камеры.**
- Отдельный [пользовательский лог](user-provided-camera-check.md) показывает MJPG 1920×1080 около 30 FPS при exposure 100 / gain 20 и одну строку `dropped buffers: 1`; время запуска неизвестно, агенты этот capture не повторяли.
- MJPG 1080p декодирован через ffmpeg в отдельной 10-секундной пробе (164 выходных кадра, rc 0). PNG получен, просмотрен и тёмен/малоконтрастен; читаемой мишени нет, фокус не подтверждён.
- Исходный и последний `--all` **байт-в-байт равны**: финально YUYV 640×480, negotiated 30, manual exposure 300, gain 100, dynamic framerate 0. Это восстановление настроек, не рекомендация такого профиля.
- Доступный kernel journal с 22:17:00 до проверки 22:23:48+03:00 пуст; это не отменяет V4L2 error flags. Arduino командой не открывалась, serial-monitor не прерывался, движения не запускались.

## Индекс артефактов

| Файл | Содержание / происхождение |
|---|---|
| [devices.json](devices.json) | Машиночитаемые устойчивые адреса, роли узлов, serial_busy |
| [devices.md](devices.md) | Идентификация, права/владелец порта, by-id/by-path и ограничения |
| [camera-modes.csv](camera-modes.csv) | 14 объявленных режимов, числа дублирующих дескрипторов |
| [camera-controls.md](camera-controls.md) | Исходные ranges/default/current, проба exposure100, восстановление |
| [capture-results.csv](capture-results.csv) | 17 capture-запусков: requested/negotiated/measured, dq/error/short, CPU/wall |
| [test-results.md](test-results.md) | Методика, таблица матрицы, ошибки, decode/sample/exposure и пределы |
| [user-provided-camera-check.md](user-provided-camera-check.md) | Отдельный пользовательский 1080p30 лог и отличающиеся snapshots controls |
| [commands.md](commands.md) | SSH-ограничения и точные диагностические команды |
| [decisions-and-open-questions.md](decisions-and-open-questions.md) | Требования протокола, методические/архитектурные предложения, открытые вопросы |
| [team.md](team.md) | 10 субагентов-астрономов и границы работы |
| [review-vera-rubin.md](review-vera-rubin.md) | Независимый итоговый read-only аудит: PASS |
| [raw/camera-tests.jsonl](raw/camera-tests.jsonl) | Galileo: initial, 14 baseline, 2 extended, decode, final; команды/выводы/rc/wall |
| [raw/camera-exposure-sample.jsonl](raw/camera-exposure-sample.jsonl) | Galileo: sample, exposure100, restore/final |
| [raw/camera-results-analysis.json](raw/camera-results-analysis.json) | Galileo: разобранные 17 captures, sums, controls compare, sample stats, exploratory note |
| [raw/camera-sample.png](raw/camera-sample.png) | Один декодированный снимок 1920×1080 |
| [raw/camera-tests-ssh.stderr.log](raw/camera-tests-ssh.stderr.log) | SSH stderr основной серии (пустой) |
| [raw/camera-exposure-sample-ssh.stderr.log](raw/camera-exposure-sample-ssh.stderr.log) | SSH stderr дополнительной серии (пустой) |
| [raw/arduino-kepler.txt](raw/arduino-kepler.txt) | Kepler: переданный raw с сокращёнными дублирующими udev-полями |
| [raw/environment-hubble.md](raw/environment-hubble.md) | Hubble: переданный отчёт окружения и USB-топологии |
| [raw/kernel-baseline-tycho.md](raw/kernel-baseline-tycho.md) | Tycho Brahe: исторические ошибки отдельно от начала текущего окна |
| [raw/kernel-final-tycho.md](raw/kernel-final-tycho.md) | Tycho Brahe: независимое итоговое окно kernel journal |
| [raw/fps-review-halley.md](raw/fps-review-halley.md) | Halley: независимый пересчёт первых FPS и методические ограничения |

## Исходный контекст и границы

Исходный документ: [EQ3_drive_test_protocol_v1.5.md](../../EQ3_drive_test_protocol_v1.5.md), SHA256 `e2958bfb76fde413613891a99993530137e11f73e25d2b571ecf22e37959ee7f`. Новые измерения отделены от исторических положений протокола и от пользовательского лога.

В `/home/codex/telescope` и родительских каталогах `.git` и дополнительные `AGENTS.md` не обнаружены. Артефакты записаны локально по поручению пользователя; удалённые repo-файлы не менялись. Настройки сети, USB-питания, udev и прошивка не менялись. Камеру открывал только `galileo`; Arduino идентифицирована без открытия порта командой. Короткие тесты не доказывают долговременную устойчивость USB с активным управлением приводами или качество гидирования.
