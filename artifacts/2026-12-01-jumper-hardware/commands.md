# Команды и воспроизводимость

## SSH

Каждый hop использовал существующие доверенные ключи хостов; ключи/конфигурация/known_hosts не изменялись. Опции: `-T -o BatchMode=yes -o StrictHostKeyChecking=yes -o UpdateHostKeys=no -o ForwardAgent=no -o ControlMaster=no -o ControlPath=none -o ConnectTimeout=10`. Схема: локально `ssh … gate 'ssh … jumper bash -s'`, команды передавались на stdin удалённого bash.

## Arduino — только чтение

```sh
hostname
id
pwd
ls -l /dev/serial/by-id /dev/serial/by-path /dev/ttyACM* /dev/ttyUSB* 2>/dev/null
command -v udevadm
command -v lsusb
command -v fuser
command -v lsof
date --iso-8601=seconds
udevadm info --query=all --name=/dev/ttyACM0
lsusb -d 2341:0043
readlink -f /sys/class/tty/ttyACM0/device/driver
readlink -f /sys/class/tty/ttyACM0/device
stat -c '%n %F permissions=%a owner=%U group=%G major=%t minor=%T' /dev/ttyACM0
fuser -v /dev/ttyACM0 2>&1
lsof -nP /dev/ttyACM0 2>&1
for p in /sys/class/tty/ttyACM0/device/../{idVendor,idProduct,serial,manufacturer,product,speed,busnum,devnum}; do if [ -f "$p" ]; then printf '%s: ' "$p"; cat "$p"; fi; done
ps -p 3790645 -o pid,ppid,user,etime,comm,args
readlink -f /dev/serial/by-id/usb-Arduino__www.arduino.cc__0043_557353232353515050C1-if00
```

Удалённые `/AGENTS.md`, `/home/AGENTS.md`, `$HOME/AGENTS.md` проверены чтением и отсутствуют. Один ранний sysfs-probe `device/../../../` дал родительский VIA Hub `2109:2813`; путь исправлен на `device/../`, Arduino затем подтверждена `2341:0043`. Итоговая идентификация не использует значения хаба.

## Камера

Все фактически исполненные команды, return codes, wall-time и stdout сохранены в `raw/camera-tests.jsonl`. Записи `initial` содержат `--all`, `--list-formats-ext`, `--list-ctrls-menus` и `ls -l /dev/v4l/by-path`; записи `test` — точные массивы `set.command`, `negotiated.command`, `capture.command`, `kernel.command`. Команды временно меняют формат/FPS камеры для испытаний; финальное восстановление записывается отдельно.

Пример шаблона **исполненных** capture-тестов (параметры каждого запуска см. JSONL):

```sh
v4l2-ctl -d /dev/v4l/by-id/usb-Sonix_Technology_Co.__Ltd._SVBONY_SV105_SN0001-video-index0 --set-fmt-video=width=1920,height=1080,pixelformat=MJPG --set-parm=30
v4l2-ctl -d /dev/v4l/by-id/usb-Sonix_Technology_Co.__Ltd._SVBONY_SV105_SN0001-video-index0 --get-fmt-video --get-parm
v4l2-ctl -d /dev/v4l/by-id/usb-Sonix_Technology_Co.__Ltd._SVBONY_SV105_SN0001-video-index0 --stream-mmap=4 --stream-count=150 --stream-to=/dev/null --verbose
```

Повторять capture можно только после проверки, что камера свободна. Serial-port в текущем задании не открывается и не настраивается.

## Окружение и журнал

Команды baseline и версии сохранены в `raw/environment-hubble.md`. Tycho Brahe: `journalctl -k -n 100 --no-pager -o short-iso`; раннее окно `journalctl -k --since=2026-12-01T22:17:00+03:00 --no-pager -o short-iso` в 22:18:32 вернуло `-- No entries --`. `dmesg` denied; sudo не использовался. Финальное независимое окно `journalctl -k --since=2026-12-01T22:17:00+03:00 --no-pager -o short-iso` прочитано в 22:23:48+03:00 и вернуло `-- No entries --`; см. `raw/kernel-final-tycho.md`.

## Дополнительная серия и восстановление

Точные ffmpeg decode/sample и exposure100 команды — в `raw/camera-tests.jsonl` (`kind=decode`) и `raw/camera-exposure-sample.jsonl` (`sample.command`, `exposure_comparison.set/capture/controls`, `final.restore`). Никаких capture-команд пользовательского лога агенты не повторяли.

Последний restore:

```sh
v4l2-ctl -d /dev/v4l/by-id/usb-Sonix_Technology_Co.__Ltd._SVBONY_SV105_SN0001-video-index0 --set-ctrl=exposure_time_absolute=300 --set-fmt-video=width=640,height=480,pixelformat=YUYV --set-parm=30
v4l2-ctl -d /dev/v4l/by-id/usb-Sonix_Technology_Co.__Ltd._SVBONY_SV105_SN0001-video-index0 --all
```

`initial.all.output == final.all.output` (последний final extra-серии): byte-exact true; подтверждено независимым чтением Vera Rubin. В CSV `timestamp_after_capture` — записанное время после capture, не начало. Для exposure comparison отдельного get-format/get-parm нет, negotiated-поля пусты; set-parm сообщил 30 FPS.
