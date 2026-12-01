# Журнал развёртывания прошивки Arduino

## Статус

**02.12.2026: прошивка загружена и readback verification пройдена.** До записи локально сохранены две совпадающие копии предыдущей Flash и application-only rollback HEX. После verify выполнен query-only probe: PASS, обе оси программно disarmed/disabled/IDLE, позиции0. Команды движения не отправлялись. EEPROM не читалась и не записывалась; fuse/lock/bootloader не записывались. Подробности и исходные логи ниже. Исторические записи о pending относятся к ранним этапам и сохранены как хронология.

Оператор разрешил загружать скетчи через jumper и устанавливать дополнительное ПО локально. Новые удалённые пакеты не устанавливались. Запрещены ARM/MOVE и иные команды движения на этом этапе, запись fuse/lock/bootloader, изменение питания/USB, сетевых настроек и туннелей. Этот журнал не является разрешением на движение.

## Хронология подготовки

1. 01.12.2026 23:47:28 MSK: read-only SSH через gate на motchenko-nix. Сверены идентификаторы Arduino, права, видимые владельцы порта и существующие инструменты. Ни один Serial-порт не открывался.
2. Найдены существующие AVRDUDE и config в пользовательском Arduino toolchain. Проверены ELF/ldd и help-only invocation без port. Первоначально target zsh отверг незакавыченный `-?` как glob; повтор с `"-?"` завершился с кодом 0. Оба вывода сохранены; первый не запускал AVRDUDE.
3. Локально установлен и проверен минимальный Arduino toolchain, отдельно native g++. Кеплеру и Галлею переданы версии и команды. Запуск их компиляции/тестов фиксируется их собственными артефактами.

## Устройство

| Параметр | Фактическое значение |
|---|---|
| Хост | motchenko-nix, jumper через gate |
| Target архитектура / glibc | x86_64 / 2.39 |
| Stable Serial path | /dev/serial/by-id/usb-Arduino__www.arduino.cc__0043_557353232353515050C1-if00 |
| Текущий node | /dev/ttyACM0 |
| VID:PID | 2341:0043 |
| Serial | 557353232353515050C1 |
| Driver | cdc_acm |
| Права | crw-rw---- root:dialout |
| Пользователь | vmotchenko, входит в dialout |
| Видимые владельцы | fuser/lsof не показали владельцев; lsof предупредил о недоступных docker/tracefs mountpoints, поэтому абсолютная полнота не заявляется |

Перед фактическим открытием порта идентификаторы и отсутствие владельцев нужно проверить повторно. Процессы не завершались.

Существующий инструмент на jumper:

```text
/home/vmotchenko/.arduino15/packages/arduino/tools/avrdude/8.0.0-arduino1/bin/avrdude
/home/vmotchenko/.arduino15/packages/arduino/tools/avrdude/8.0.0-arduino1/etc/avrdude.conf
avrdude version 8.0-arduino.1
```

Help работает; все зависимости ldd разрешаются. Копировать portable toolchain или устанавливать удалённые пакеты для загрузки не требуется.

## Предыдущие исходники и backup

Локальный исторический EQ3_Loaded_90_Test.ino сохранён без изменений. SHA256: `4fa5703f7ee2ea0fae30edaf6520bfa000ece4f3bfe64b66488b8fe9ab1b3e4a`. Его setup сначала выключает драйверы и не запускает движение автоматически; G/g запускает крупный диагностический прогон, X/x останавливает. G/X отправлять в рамках подготовки нельзя. Наличие этого файла не доказывает, что в Arduino сейчас находится именно этот образ.

Ограниченный поиск только внутри известного `/home/vmotchenko/Arduino` на глубину 3 не обнаружил ino/hex. Поиск по всему домашнему каталогу не выполнялся. На этапе исходной инвентаризации образ ещё не читался; позже он сохранён в PHASE1, описанной ниже. Даже read-only avrdude открывает порт и может сбросить Arduino.

## Исходный план до получения GO (исполнение зафиксировано ниже)

1. Получить у координатора проверенный application HEX и разрешение выполнить backup/flash. Сверить SHA256 и диапазон данных HEX: только приложение ниже 32256 байт / 0x7e00; не использовать with_bootloader image.
2. Повторно проверить USB identity, by-id, права и видимых владельцев. Не завершать чужие мониторы автоматически.
3. В согласованное окно прочитать Flash и, если загрузчик действительно поддерживает чтение, EEPROM. Для AVRDUDE использовать arduino programmer, ATmega328P, 115200 baud, явный config, `-N` для игнорирования ~/.avrduderc, `-n` для запрета записи, `-D` для запрета auto-erase, `-A` для сохранения хвоста FF. Сохранить файлы, digests и логи локально до перезаписи. Чтение через загрузчик не доказывает достоверность защищённых областей или EEPROM; неподдерживаемое чтение требуется явно отметить и согласовать до перезаписи.
4. Передать только проверенный application HEX во временный target-каталог и сверить digest. Записать приложение с `-D`, без `-e`, без записей fuse/lock/bootloader; штатную readback verification не отключать (`-V` не использовать). EEPROM не записывать. Сетевые туннели, listeners и socat не нужны.
5. Зафиксировать точный результат проверки. Последующие команды протокола должны быть согласованы с владельцем реализации и оставаться без движения: без ARM/MOVE. Программный статус безопасного состояния не выдавать за измерение уровней физических выводов.

## Исходные выводы

- [Инвентаризация устройства и прав](raw/toolchain-jumper-inventory.txt).
- [Только известные каталоги tools/Arduino](raw/toolchain-jumper-known-paths.txt).
- [Первоначальный help/ldd](raw/toolchain-jumper-avrdude-help.txt).
- [Корректный help-only AVRDUDE](raw/toolchain-jumper-avrdude-help-corrected.txt).
- [Локальный toolchain](toolchain.md).

Все SSH-подключения: BatchMode=yes, StrictHostKeyChecking=yes, UpdateHostKeys=no, ForwardAgent=no, ControlMaster=no, ControlPath=none, ConnectTimeout=10. Ключи и known_hosts не изменялись. Операции записи в удалённые репозитории и сетевые настройки не выполнялись.

## Предыдущий offline preflash gate — SUPERSEDED, не прошивался

Координатор передал frozen application HEX, ELF и query-only probe. SHA256 всех трёх файлов совпали с ожидаемыми. Intel HEX проверен построчно: длины, контрольные суммы, EOF, отсутствие пересечений, адресный диапазон только приложения. Снимки HEX/ELF сохранены отдельно от изменяемого build-каталога. Полный результат: [offline-preflight.json](raw/deployment-offline-preflight.json).

| Артефакт | SHA256 |
|---|---|
| application HEX | `73366db8d1416cf834beab710b5c3284f0db5d0764eb6fbab2c3f9d9f67ffe64` |
| ELF | `6e487f9e0635ff82d0f008d056689d897e7febeaa4d761ad733f1eeb28765ae9` |
| query-only probe | `2217239a13715b0dfb0c708a1fc0de72a900b880f07122f692d3a70e9c1d5b4c` |

HEX содержит 22344 байт данных; максимальный адрес `0x5747`, строго ниже границы приложения `0x7e00`. Образ with_bootloader не используется. По отчёту сборщика Flash22344 байт, статическая SRAM1300 байт; оставшиеся748 байт не считаются измеренным запасом стека. Тайминги/stack проверяет Галлей, независимое ревью — Вера.

### EEPROM: известное ограничение стандартного Uno Optiboot

Локальный официальный исходник core1.8.8 `bootloaders/optiboot/optiboot.c`, строки446–455: STK_READ_PAGE поддерживает только Flash и игнорирует байт типа памяти. Поэтому успешное `-U eeprom:r` может вернуть Flash вместо EEPROM. Универсальные команды также игнорируются (строки370–374); чтение fuse через этот путь не заявляется. EEPROM-read не будет выполняться или выдаваться за достоверный backup без подтверждённой поддержки фактического загрузчика.

После разрешения координатора планируется двойное чтение всех32768 байт Flash в одной сессии avrdude; сравнение размера и digest, reset vector и bootloader region с сохранённым официальным Optiboot reference. До записи потребуется локальная копия backup и отдельный rollback application HEX с адресами ниже0x7e00. Любая неоднозначность чтения Flash или подписи останавливает процедуру для решения координатора. Несовпадение версии загрузчика с reference фиксируется как unknown и само по себе не блокирует запись при достоверной копии приложения; fuse не читаются. Никакая восстановительная запись автоматически не выполняется.

План флагов проверен по ранее сохранённому help AVRDUDE8.0: `-N` действительно запрещает ~/.avrduderc; `-D` запрещает autoerase; `-A` сохраняет хвостFF; `-n` запрещает запись. Не используются `-F`, `-e`, `-V`, fuse/lock/bootloader/EEPROM writes. Штатный Arduino Uno upload recipe также использует arduino programmer115200 и `-D`.

[Подготовленные команды](raw/deployment-planned-commands.sh) — только шаблон, не выполнялся. После backup gate запись и probe разделены: probe запрещён до доказанной успешной записи и verify. Он использует только HELLO/INFO/CAPS/STATUS/PING; guard-флаг сам по себе не доказывает прошивку. На старом G/X-скетче любой PING опасен; до verify ничего подобного не отправляется.

**На момент этого gate: никаких новых SSH-действий, открытия Serial, backup/reset/flash или probe не было. Ожидается GO координатора.**

### Решение координатора по EEPROM и bootloader provenance

Вариант принят координатором до открытия порта: неподдерживаемый EEPROM-read не выполнять и не заявлять backup. Standard flash-only Optiboot upload с `-D`, без `-e` и без EEPROM writes сохраняет EEPROM, не читая её. Совпадение boot region с официальным reference полезно для provenance, однако несовпадение версии не создаёт нового разрешительного gate: записать unknown, не читать EEPROM/fuse. Обязательные backup gates — ожидаемая подпись ATmega328P, успешные два полноразмерных чтения Flash и совпадение их digest, сохранённая локальная копия приложения. Это решение ещё не является GO на Serial: окончательные HAL/review gates остаются у координатора.

## Текущий frozen кандидат — PULSE/HB fix, 02.12.2026

Предыдущий HEX73366/ELF6e487 заменён до какого-либо открытия Serial или прошивки; исторические доказательства сохранены с пометкой superseded. Текущий единственный планируемый application HEX: `raw/deployment-candidate-app.hex` (снимок `firmware/.build/uno/EQ3Controller.ino.hex`), SHA256`9cf5db01b695a947bfb0d0e3a545fe6462b8d8047455f8f86e1d58995a271506`. Текущий ELF SHA256`300485f350f643270fb61ff584a1006e05605d96aac492846a815da714d0e754`. Probe не менялся: SHA256`2217239a13715b0dfb0c708a1fc0de72a900b880f07122f692d3a70e9c1d5b4c`.

Минимальная повторная проверка Intel HEX прошла: контрольные суммы всех записей, длины, EOF, отсутствие пересечений; 22770 байт данных, адреса0..`0x58f1`, строго ниже0x7e00. Сборщик сообщил Flash22770 и статическую SRAM1302, остаток746 байт до динамического стека. Это не новое физическое измерение.

Новый source delta: короткий1ms PULSE получает фазу при admission только при уже выдержанном ENABLE; иначе NOT_READY. Минимальный heartbeat500ms, default1000ms. Wire identity и query-only probe неизменны. Источник этих описаний — Кеплер/координатор; функциональные доказательства принадлежат отдельным native/sanitizer/SIM/review артефактам.

Текущая проверка: [JSON](raw/deployment-offline-preflight-current-9cf5.json). История: [superseded73366](raw/deployment-offline-preflight-superseded-73366.json), [старый HEX](raw/deployment-candidate-superseded-73366.hex), [старый ELF](raw/deployment-candidate-superseded-6e487.elf). Planned upload filename на target остаётся `$WORKDIR/EQ3Controller.ino.hex`, но перед копированием и записью допускается только новый SHA9cf5, не прежний73366.

**Это НЕ GO на Serial.** До окончательного подтверждения координатора после свежих HAL14/SIM и ревью сохраняется запрет на backup/reset/upload/probe. Повторных проверок AVRDUDE, SSH или toolchain не выполнялось.

## PHASE1 выполнена по явному GO координатора

```json
{
  "phase": "backup-only",
  "started": "2026-12-02T00:31:44.261802+03:00",
  "device_properties": {
    "DEVPATH": "/devices/pci0000:00/0000:00:14.0/usb3/3-5/3-5.1/3-5.1.1/3-5.1.1.3/3-5.1.1.3:1.0/tty/ttyACM0",
    "DEVNAME": "/dev/ttyACM0",
    "MAJOR": "166",
    "MINOR": "0",
    "SUBSYSTEM": "tty",
    "USEC_INITIALIZED": "1727610796447",
    "ID_BUS": "usb",
    "ID_MODEL": "0043",
    "ID_MODEL_ENC": "0043",
    "ID_MODEL_ID": "0043",
    "ID_SERIAL": "Arduino__www.arduino.cc__0043_557353232353515050C1",
    "ID_SERIAL_SHORT": "557353232353515050C1",
    "ID_VENDOR": "Arduino__www.arduino.cc_",
    "ID_VENDOR_ENC": "Arduino\\x20\\x28www.arduino.cc\\x29",
    "ID_VENDOR_ID": "2341",
    "ID_REVISION": "0001",
    "ID_TYPE": "generic",
    "ID_USB_MODEL": "0043",
    "ID_USB_MODEL_ENC": "0043",
    "ID_USB_MODEL_ID": "0043",
    "ID_USB_SERIAL": "Arduino__www.arduino.cc__0043_557353232353515050C1",
    "ID_USB_SERIAL_SHORT": "557353232353515050C1",
    "ID_USB_VENDOR": "Arduino__www.arduino.cc_",
    "ID_USB_VENDOR_ENC": "Arduino\\x20\\x28www.arduino.cc\\x29",
    "ID_USB_VENDOR_ID": "2341",
    "ID_USB_REVISION": "0001",
    "ID_USB_TYPE": "generic",
    "ID_USB_INTERFACES": ":020201:0a0000:",
    "ID_USB_INTERFACE_NUM": "00",
    "ID_USB_DRIVER": "cdc_acm",
    "ID_USB_CLASS_FROM_DATABASE": "Communications",
    "ID_VENDOR_FROM_DATABASE": "Arduino SA",
    "ID_MODEL_FROM_DATABASE": "Uno R3 (CDC ACM)",
    "ID_PATH_WITH_USB_REVISION": "pci-0000:00:14.0-usbv2-0:5.1.1.3:1.0",
    "ID_PATH": "pci-0000:00:14.0-usb-0:5.1.1.3:1.0",
    "ID_PATH_TAG": "pci-0000_00_14_0-usb-0_5_1_1_3_1_0",
    "ID_MM_CANDIDATE": "1",
    "DEVLINKS": "/dev/serial/by-id/usb-Arduino__www.arduino.cc__0043_557353232353515050C1-if00 /dev/serial/by-path/pci-0000:00:14.0-usb-0:5.1.1.3:1.0 /dev/serial/by-path/pci-0000:00:14.0-usbv2-0:5.1.1.3:1.0",
    "TAGS": ":systemd:",
    "CURRENT_TAGS": ":systemd:"
  },
  "real_port": "/dev/ttyACM0",
  "kernel_before": "-- No entries --\n",
  "workdir": "/tmp/eq3-firmware-phase1-1ldxg8qe",
  "EQ3Controller.ino.hex_sha256": "9cf5db01b695a947bfb0d0e3a545fe6462b8d8047455f8f86e1d58995a271506",
  "firmware-probe_sha256": "2217239a13715b0dfb0c708a1fc0de72a900b880f07122f692d3a70e9c1d5b4c",
  "kernel_before_backup": "-- No entries --\n",
  "kernel_after_backup": "-- No entries --\n",
  "success": true,
  "finished": "2026-12-02T00:31:55.333436+03:00",
  "backup_files": {
    "flash-before-a.bin": {
      "size": 32768,
      "sha256": "524ddb00b729cb069d89f0a8485d17ffa7fdc1fa1e102cbf1eb49268eed08dbd"
    },
    "flash-before-b.bin": {
      "size": 32768,
      "sha256": "524ddb00b729cb069d89f0a8485d17ffa7fdc1fa1e102cbf1eb49268eed08dbd"
    }
  },
  "local_backups_saved_before_write": true,
  "rollback": {
    "path": "/home/codex/telescope/artifacts/2026-12-01-firmware/raw/deployment-rollback-application-only.hex",
    "sha256": "5d8b3f3270661567bea174330a25c22fe9b5bdfd78129de49d8a063116141f1b",
    "data_bytes": 32256,
    "max_address": 32255
  },
  "reset_vector_hex": "0c94a5010c94cd01",
  "official_bootloader_known_bytes_match": true,
  "official_bootloader_reference_bytes_compared": 502,
  "eeprom_read": false,
  "application_written": false,
  "probe_executed": false
}
```

Подпись ATmega328P проверена AVRDUDE; два чтения Flash выполнены в одном соединении,32768байт каждое, копии совпали и сохранены локально до любой записи. Application-only rollback HEX содержит только0..0x7dff, полный Flash backup для записи не используется. Boot region comparison — информационный provenance, не чтение fuse. EEPROM не читалась. App не записывался, probe и любые команды протокола не отправлялись. Ожидается отдельный WRITE GO.

## PHASE2/PHASE3 по явному GO координатора

```json
{
  "phase": "write-verify-then-stationary-probe",
  "started": "2026-12-02T00:31:44.261802+03:00",
  "phase2_started": "2026-12-02T00:32:59.001869+03:00",
  "workdir": "/tmp/eq3-firmware-phase1-1ldxg8qe",
  "device_properties": {
    "DEVPATH": "/devices/pci0000:00/0000:00:14.0/usb3/3-5/3-5.1/3-5.1.1/3-5.1.1.3/3-5.1.1.3:1.0/tty/ttyACM0",
    "DEVNAME": "/dev/ttyACM0",
    "MAJOR": "166",
    "MINOR": "0",
    "SUBSYSTEM": "tty",
    "USEC_INITIALIZED": "1727610796447",
    "ID_BUS": "usb",
    "ID_MODEL": "0043",
    "ID_MODEL_ENC": "0043",
    "ID_MODEL_ID": "0043",
    "ID_SERIAL": "Arduino__www.arduino.cc__0043_557353232353515050C1",
    "ID_SERIAL_SHORT": "557353232353515050C1",
    "ID_VENDOR": "Arduino__www.arduino.cc_",
    "ID_VENDOR_ENC": "Arduino\\x20\\x28www.arduino.cc\\x29",
    "ID_VENDOR_ID": "2341",
    "ID_REVISION": "0001",
    "ID_TYPE": "generic",
    "ID_USB_MODEL": "0043",
    "ID_USB_MODEL_ENC": "0043",
    "ID_USB_MODEL_ID": "0043",
    "ID_USB_SERIAL": "Arduino__www.arduino.cc__0043_557353232353515050C1",
    "ID_USB_SERIAL_SHORT": "557353232353515050C1",
    "ID_USB_VENDOR": "Arduino__www.arduino.cc_",
    "ID_USB_VENDOR_ENC": "Arduino\\x20\\x28www.arduino.cc\\x29",
    "ID_USB_VENDOR_ID": "2341",
    "ID_USB_REVISION": "0001",
    "ID_USB_TYPE": "generic",
    "ID_USB_INTERFACES": ":020201:0a0000:",
    "ID_USB_INTERFACE_NUM": "00",
    "ID_USB_DRIVER": "cdc_acm",
    "ID_USB_CLASS_FROM_DATABASE": "Communications",
    "ID_VENDOR_FROM_DATABASE": "Arduino SA",
    "ID_MODEL_FROM_DATABASE": "Uno R3 (CDC ACM)",
    "ID_PATH_WITH_USB_REVISION": "pci-0000:00:14.0-usbv2-0:5.1.1.3:1.0",
    "ID_PATH": "pci-0000:00:14.0-usb-0:5.1.1.3:1.0",
    "ID_PATH_TAG": "pci-0000_00_14_0-usb-0_5_1_1_3_1_0",
    "ID_MM_CANDIDATE": "1",
    "DEVLINKS": "/dev/serial/by-path/pci-0000:00:14.0-usbv2-0:5.1.1.3:1.0 /dev/serial/by-path/pci-0000:00:14.0-usb-0:5.1.1.3:1.0 /dev/serial/by-id/usb-Arduino__www.arduino.cc__0043_557353232353515050C1-if00",
    "TAGS": ":systemd:",
    "CURRENT_TAGS": ":systemd:"
  },
  "real_port": "/dev/ttyACM0",
  "kernel_before_write": "-- No entries --\n",
  "upload_returncode": 0,
  "write_and_verify_pass": true,
  "verified_at": "2026-12-02T00:33:07.266971+03:00",
  "kernel_after_write": "-- No entries --\n",
  "probe_returncode": 0,
  "probe_records_count": 100,
  "probe_summary": [
    {
      "time": "2026-12-01T21:33:12.938016684Z",
      "elapsed_us": 5295572,
      "type": "summary",
      "detail": "PASS: identity confirmed, both axes stationary/disarmed, drivers disabled (commanded state, not electrical measurement)",
      "tx": 32,
      "rx": 66
    }
  ],
  "kernel_after_probe": "-- No entries --\n",
  "success": true,
  "finished": "2026-12-02T00:33:13.341486+03:00"
}
```

Исходные write/verify и query-only transcript сохранены отдельно. Факт программного состояния не является измерением электрических GPIO или положения монтировки. Движение не разрешалось.

## Итог фактической загрузки и неподвижной проверки

Операторское разрешение на прошивку и последовательные GO координатора соблюдены. Выполнена одна backup-сессия, одна application-write с автоматической verify и один query-only probe; автоматических повторов, смены baudrate или ручного USB reset не было.

| Этап | Время MSK | Подтверждённый результат |
|---|---|---|
| Backup | 02.12.2026 00:31:44–00:31:55 | Подпись1E950F; два чтения по32768байт в одном соединении, по4.19с; digest совпал |
| Запись и autoverify | 00:32:59–00:33:07 |22770байт записано за3.66с, readback2.92с, `22770 bytes of flash verified`, exit0 |
| Query-only probe | 00:33:07–00:33:12 |3с receive-only boot wait, затем HELLO/INFO guard и2с наблюдения;32TX/66RX, exit0, PASS |
| Закрытие и журнал | До00:33:13 | fuser/lsof не показывают владельцев, процесс probe завершён; kernel journal с00:31:44: `-- No entries --` |

Текущий application HEX SHA256`9cf5db01b695a947bfb0d0e3a545fe6462b8d8047455f8f86e1d58995a271506`; точный скопированный файл проверен на target до записи. AVRDUDE работал с явным config и `-N -D`, без`-e/-V/-F`, fuse/lock/bootloader/EEPROM writes. Перепрошит только диапазон0..0x58f1;178страниц,14pad-байт остаются внутри application space. Данные прежнего приложения за пределами нового образа не объявляются стёртыми.

Предыдущая полная Flash: обе локальные копии SHA256`524ddb00b729cb069d89f0a8485d17ffa7fdc1fa1e102cbf1eb49268eed08dbd`. Application-only rollback HEX: SHA256`5d8b3f3270661567bea174330a25c22fe9b5bdfd78129de49d8a063116141f1b`, данные только0..0x7dff. Backup сохранён **до** любой записи.502известных байта загрузчика совпали с официальным reference Optiboot; EEPROM не читалась из-за известного неподдерживаемого поведения. Её сохранение опирается на flash-only upload без chip erase, а не на независимое чтение EEPROM.

В transcript только HELLO1, INFO, PING, CAPS, STATUS, STATUSRA и STATUSDEC. HELLO/INFO идентифицировали EQ3Controller1.0.0/proto1/UNO до первого PING. В период receive-only boot wait зарегистрированы две BOOT-строки: одна буферизованная/неполная и одна полная после обычного открытия; после начала запросов BOOT/reset не было. Это наблюдение transcript, не осциллограмма reset.

Все наблюдавшиеся статусы: SYSTEM armed0/linked1/faultNONE/outputs36; RA/DEC en0/IDLE/pos0 и нулевые base/corr/rate/target/left/pulse_ms. Последняя диагностика SYSTEM late_halfus63(31.5мкс) — программный счётчик, не физическое измерение jitter. ARM/ENABLE/RATE/MOVE/MOVE_TO/PULSE/ZERO или иные команды воздействия не отправлялись. Разрешение на физическое движение этим результатом не предоставляется.

Тест доказывает запись/verify указанного образа и корректные ответы неподвижного программного состояния. Он не подтверждает электрические уровни выводов, реальную механическую неподвижность по независимому датчику, точность ведения или работоспособность движения под нагрузкой.

### Итоговые артефакты

- [Manifest размеров и SHA256](raw/deployment-artifact-manifest.json).
- [Две Flash-копии: A](raw/deployment-flash-before-a.bin), [B](raw/deployment-flash-before-b.bin).
- [Rollback только приложения](raw/deployment-rollback-application-only.hex).
- [Загруженный HEX](raw/deployment-candidate-app.hex), [его ELF](raw/deployment-candidate-app.elf).
- [Write/verify stderr](raw/deployment-upload.stderr), [stdout](raw/deployment-upload.stdout).
- [Полный probe transcript](raw/deployment-probe.jsonl), [stderr](raw/deployment-probe.stderr), [независимый разбор allowlist/статусов](raw/deployment-stationary-transcript-review.json).
- [PHASE1 summary](raw/deployment-phase1-summary.json), [PHASE2/3 summary](raw/deployment-phase2-summary.json); полные команды и выводы в raw/deployment-phase1-command-* и raw/deployment-phase2-command-*.

Target temporary directory: `/tmp/eq3-firmware-phase1-1ldxg8qe`; там оставлены загруженные файлы и логи. Не считать/tmp постоянным хранилищем: нужные backups и доказательства уже сохранены локально. Порт не оставлен открытым; прежние сторонние процессы не завершались. Новых удалённых пакетов, сетевых настроек или туннелей не создавалось.
