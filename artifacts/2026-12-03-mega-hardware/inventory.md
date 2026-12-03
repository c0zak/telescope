# Первичная аппаратная инвентаризация — 03.12.2026

Проверка только чтением через существующий SSH gate→jumper, 19:49:32–19:50:45 MSK. TTY/video не открывались, DTR/RTS не переключались, сброса/прошивки/ARM/движения и изменения сетевых настроек не было. Serial далее передан Кеплеру; этот отчёт не подтверждает результат его следующих действий.

## FTDI и доступ

- Хост: motchenko-nix, user vmotchenko, UID1000, группа dialout.
- FTDI FT232B, USB VID:PID **0403:6001**, driver ftdi_sio, USB branch **3-5.1.1.3**; подключение в kernel journal 19:46:07.
- `/dev/serial/by-id/usb-FTDI_USB__-__Serial-if00-port0` → `/dev/ttyUSB0`.
- Независимая сверка топологии: `/dev/serial/by-path/pci-0000:00:14.0-usb-0:5.1.1.3:1.0-port0` → тот же ttyUSB0.
- Kernel descriptor **SerialNumber=0**: by-id не содержит уникального серийного номера. Нельзя использовать имя вслепую при нескольких одинаковых адаптерах.
- Права0660 root:dialout, текущему пользователю read/write доступны. Непривилегированный fuser держателей не показал; видимость чужих privileged FD не гарантируется. Перед открытием исполнитель повторяет проверку.
- USB определяет адаптер, не Mega за UART. Свежая подпись MCU и состояние firmware на этом этапе не читались.

## Действующие процессы и камера

На момент проверки нет процессов camera-split, mount-service, mountctl, wasd, ffmpeg или VLC и соответствующих project Unix sockets. Совпадающих user systemd units не обнаружено. KDE/kwin_x11/plasmashell принадлежат UID1000, Xorg запущен root на seat0/tty2. GUI не трогался.

Существуют loopback `/dev/video40`–`49` с именами camera-split-1…10, но fuser не показывает держателей. Это наличие устройств, не доказательство потока. Среди USB камер видны Integrated Camera и Logitech046d:0825 (`video4/5`); SV105 сейчас не перечислен. Диагностика отсутствия SV105 не расширялась, текущая аппаратная цель — Mega.

## Существующий инструмент прошивки

AVRDUDE **8.0-arduino.1** отвечает на безопасный help:

```
/home/vmotchenko/.arduino15/packages/arduino/tools/avrdude/8.0.0-arduino1/bin/avrdude
/home/vmotchenko/.arduino15/packages/arduino/tools/avrdude/8.0.0-arduino1/etc/avrdude.conf
```

Оба файла существуют и доступны, новые пакеты не устанавливались. Python3/timeout/fuser/lsof/v4l2-ctl/ffmpeg также доступны. CLI avrdude/arduino-cli в PATH не найдены; использовать полный проверенный путь.

## Найденные временные app files

Ограниченный поиск только в принадлежащих пользователю известных project-prefix `/tmp` каталогах обнаружил:

- `/tmp/eq3-mount-smoke.0ylrpKpj/{mount-service,mountctl,config.json}`.
- `/tmp/eq3-wasd-cli-stage-0ay1ut4i/wasd` и `docs/config.safe-unreachable.json`.
- `/tmp/eq3-wasd-focus-fix-6m_kos4i/wasd` и `docs/config.safe-unreachable.json`.
- `/tmp/camera-split-smoke-s_0wehjr/camera-split`.

На этом этапе они только перечислены, не запущены; версии и пригодность для новой firmware не следует угадывать по именам. Safe-unreachable WASD config не является конфигом реального управления. `/tmp` не гарантирует сохранность после перезагрузки.

## Исходные данные и handoff

[Первичный вывод](raw/inventory.txt), [точный скрипт](raw/inventory.sh), [известные app/tool пути и kernel window](raw/runtime-paths.txt), [скрипт второго чтения](raw/runtime-paths.sh). Использованы BatchMode=yes, StrictHostKeyChecking=yes, UpdateHostKeys=no, ForwardAgent=no, ControlMaster=no, ControlPath=none, ConnectTimeout=10 на обоих SSH hops. Ни чужие процессы, ни desktop/services/runtime не менялись.

По следующему поручению root Кеплер стал единственным serial исполнителем для отдельного signature/backup/upload/verify плана. Дополнительная software deployment подготовка пока остаётся read-only; этот inventory не разрешает ARM или движение.

## Подготовка app deployment — только чтение

[ABI/runtime preflight JSON](raw/app-runtime-preflight.json), [точный скрипт](raw/app-runtime-preflight.py). Текущий target: x86_64, glibc2.39. В ldconfig есть необходимые 64-bit libGL/libGLX/libGLdispatch, libc/libm и X11/Xcursor/Xrandr/Xinerama/Xi/Xxf86vm/Xext. Это наличие зависимостей, не запуск свежего ELF или GUI. Canonical WASD ранее требовал GLIBC2.38; Mount/mountctl собраны CGO0. Установки пакетов не требуются по этой проверке.

Старые remote файлы определены чтением SHA, без исполнения: Mount671099… (15 905 303Б), mountctl f12a5c… (15 499 016Б); WASD98938… и focus-fix978e4…; Camera Split AFE38295… (32 662 632Б). Старый `/tmp/eq3-mount-smoke.0ylrpKpj/config.json` содержит Uno by-id, поэтому для FTDI/Mega его использовать нельзя. Старые safe-unreachable WASD examples также не являются real-control config. Новые canonical host outputs нужно перенести отдельно, не перезаписывая эти исторические файлы.

Предлагаемая минимальная схема после отдельного handoff: новый private0700 каталог `mktemp -d /tmp/eq3-mega-1.3.0.XXXXXX` для трёх бинарников/явного конфигурационного примера; socket `/run/user/1000/eq3-mega-1.3.0/mount.sock`, с одинаковым явным `--socket` у Mount Service и WASD. `/run/user/1000` сейчас принадлежит UID1000, mode0700 и writable; proposed subdir ещё отсутствует. Никаких новых каталогов, файлов, sockets, units/autostart/udev и приложений этим preflight не создано.

Для будущего GUI зафиксированы только необходимые выбранные environment keys существующего plasmashell: DISPLAY=:0, XAUTHORITY=/tmp/xauth_RWEshU, XDG_RUNTIME_DIR=/run/user/1000, session=x11. Cookie не читался, input/focus не менялись. Запуск Mount Service открывает serial и должен ждать отдельного завершения Kepler signature/backup/upload/verify и освобождения TTY; preflight сам этого не делал. ARM/motion не выполнялись.

## Согласованный перенос двух host binaries

По следующему GO root выполнен только stage Mount Service/mountctl1.3.0 в новый `/tmp/eq3-mega-host-1.3.0-cb6rggws`, UID1000, mode0700. Оба файла mode0700. Mount SHA256 `625bb8afa5fb34a7849684abf7df3ddef66edd952544d811523f94ca89a410b3` (15 978 598Б); mountctl `45aea41942492ce780ac5ef1859905421a2cce3d6bc852f3929951d971d473ea` (15 514 188Б). Target hashes совпали с canonical local outputs; source bindings Mount проверены перед переносом. Каждый файл вернул0 на --help и --version.

[Полный stage manifest и вывод CLI](raw/host-stage.json), [точный transfer/check script](raw/stage-host.py). Передача — только новые private files вне репозитория через существующий SSH; старые binary/config не заменялись. WASD не переносился. Сервис, RPC, TTY и GUI не запускались; proposed runtime directory/socket ещё не созданы. Root передал дальнейшее управление сервером Cassini после отдельного Kepler verify/close и hardware handoff. Я сервер/Serial далее не управляю.
