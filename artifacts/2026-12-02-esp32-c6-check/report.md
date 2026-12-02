# ESP32-C6-PICO — BASIC READINESS PASS

02.12.2026: Espressif native USB/Serial и ROM отвечают. Установленный пользователем esptool5.7.0 подтвердил **ESP32-C6FH4(QFN32), revisionv0.1**, baseMAC`54:32:04:29:55:94`.

Устойчивый путь:

```text
/dev/serial/by-id/usb-Espressif_USB_JTAG_serial_debug_unit_54:32:04:29:55:94-if00
```

Сейчас это/dev/ttyACM0,USB303a:1001,drivercdc_acm; пользователь имеетRW, видимых держателей после проверки нет. Название изготовителя самой PICO-платы genericUSBdescriptor не устанавливает.

FlashJEDEC manufacturer20/device4016,размер4MB. SecureBootDisabled,FlashEncryptionDisabled,securityflags0. Два ROM-чтения только bootheader0x0000..0x0fff дали4096байт каждое и одинаковый SHA256`8fe6858a67a5c13d335ab7fdd774f606473bee3f0a8c99e2cac756edb0179091`; первые8байт`e903021010c18640`. Полный chip/NVS не читались, бинарный содержимое не печаталось. Копии0600 остались в private/tmp/esp32-c6-rom-read-0jabrcnx; локально сохранены только metadata/логи.

**Все5ROM-команд exit0**: read-mac,flash-id,get-security-info,два read-flash4096. Explicit ESP by-id/baud115200/connect-attempts1,первый authorizedusb-reset,далее no-reset,всегда no-stub/after-no-reset. Были volatileSPIsetup/register operations дляFlashID/read, но Flash/eFuse/постоянная config не записывались; erase/stub/OTA/app/radio не выполнялись.

**Плата оставлена в ROM bootloader**, неизвестная заводская программа не запускалась. Для её последующего запуска понадобится отдельное действие оператора; автоматически reset/run не выполняется.

Это проверка USB/ROM/FlashID и стабильности небольшого read, не полный тест RAM/Flash/GPIO/радио/программы или телескопа. Mega и прежняя WASD-задача не возобновлялись. После результата аппаратные действия завершены.

Evidence: [summary](raw/summary.json), [exact5commands/times/rc/stdout/stderr](raw/rom-command-manifest.json), [ROM result](raw/rom-probe-result.json), [два чтения](raw/bootheader-read-result.json), [tool/version/identity preflight](raw/resume-tool-preflight.json), [SHA manifest](raw/evidence-sha256.json). Первоначальная metadata esptool4.10.0 не использовалась для установки: portable vendoring/download/transfer отменены, actual tool5.7.0 предоставлен пользователем.
