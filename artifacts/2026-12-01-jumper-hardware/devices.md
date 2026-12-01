# Устройства на jumper

Машиночитаемые адреса: [devices.json](devices.json). Сверять идентичность и capabilities при каждом подключении; номера `ttyACM0`/`video6`/`video7` динамические.

## Arduino Uno R3 — подтверждено Кеплером

Наблюдение: 2026-12-01T22:17:52+03:00, `jumper` → `motchenko-nix`, пользователь `vmotchenko` uid 1000, группа `dialout`.

- Предпочтительный путь: `/dev/serial/by-id/usb-Arduino__www.arduino.cc__0043_557353232353515050C1-if00` → `../../ttyACM0`.
- VID:PID `2341:0043`, serial `557353232353515050C1`, manufacturer `Arduino (www.arduino.cc)`, udev model `Uno R3 (CDC ACM)`, driver `cdc_acm`. Подтверждены udev и sysfs.
- USB bus 3, device 76, speed 12 Мбит/с; topology `3-5.1.1.3`.
- `/dev/ttyACM0`: char 166:0, permissions 0660, owner `root:dialout`.
- `ID_USB_INTERFACE_NUM=00`, `ID_USB_INTERFACES=:020201:0a0000:`, `ID_REVISION=0001`.
- Топологические альтернативы: `/dev/serial/by-path/pci-0000:00:14.0-usb-0:5.1.1.3:1.0` и `/dev/serial/by-path/pci-0000:00:14.0-usbv2-0:5.1.1.3:1.0` → `../../ttyACM0`.

Порт уже открыт процессом **serial-monitor PID 3790645**, PPID 2384306, user vmotchenko, FD 3u; binary `/home/vmotchenko/.arduino15/packages/builtin/tools/serial-monitor/0.15.0/serial-monitor`. На момент `ps` elapsed 32:02. Команда не открывала и не закрывала порт, не посылала команды и не вызывала reset. `lsof` предупреждал о недоступных docker overlay/nsfs и tracefs: отсутствие иных владельцев полностью не доказано.

## SVBONY SV105 — подтверждено Галилеем

Узлы, Device Caps, card/serial и by-id подтверждены Galileo; исходные `--all`, форматы, контролы и by-path сохранены в `raw/camera-tests.jsonl`.

- Захват: `/dev/v4l/by-id/usb-Sonix_Technology_Co.__Ltd._SVBONY_SV105_SN0001-video-index0` → `/dev/video6`; Device Caps `0x04200001`: Video Capture, Streaming, Extended Pix Format.
- Метаданные: `/dev/v4l/by-id/usb-Sonix_Technology_Co.__Ltd._SVBONY_SV105_SN0001-video-index1` → `/dev/video7`; Device Caps `0x04a00000`: Metadata Capture, Streaming, Extended Pix Format; UVCH size 10240. Это не второй видеопоток для изображения.
- serial `SN0001`, bus `usb-0000:00:14.0-5.1.1.4`, driver `uvcvideo`. USB speed 480 Мбит/с по Hubble.
- by-path: `/dev/v4l/by-path/pci-0000:00:14.0-usb-0:5.1.1.4:1.0-video-index0` (capture) и аналогичный `video-index1` (metadata); также существуют варианты с `usbv2`.

## Пределы устойчивости адресов

`by-id` переживает обычную перенумерацию узлов, но зависит от идентификаторов и правил udev. Уникальность serial между несколькими экземплярами не проверена; `SN0001` не доказывает уникальность камеры. `by-path` зависит от порта и цепочки хабов. Для сервиса сверять VID/PID/serial и effective Device Caps, не выбирать первый доступный serial/video. При конфликте владения Arduino требуется согласованная передача порта; это не выполнено в текущем задании.
