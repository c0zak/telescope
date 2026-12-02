# ESP32-C6: архитектурная оценка до согласования pin plan

Только исследование. Код, зависимости, настройки, устройства и прежний незавершённый telemetry test не изменялись. Распиновку и вариант платы определяет отдельный hardware plan.

## Сохраняемые границы

Mount Service actor, lease/dedup/epoch, finite operations, STOP-домены, gRPC Unix socket и WASD сохраняются. Нужен отдельный закрытый профиль firmware/protocol/board для ESP32-C6; точную версию согласовать после pin plan. Нельзя принимать произвольное `ESP32*`, подменять им AVR-профили или использовать старые пути USB/by-id как факты новой платы.

Текущий `tty_linux.go:214` делает AVR DTR-reset. Это не готовый reset для C6 native USB Serial/JTAG: там DTR/RTS могут управлять reset/download mode. Нужна явная transport/reset policy для выбранного разъёма платы, проверенная последовательность и свежий BOOT перед HELLO/INFO/PING. Простое открытие порта, очистка RX или переподключение без доказанного сброса парсера не решают неопределённость partial write. При недоказанной границе остановить передачу и полагаться на firmware watchdog; не дописывать LF/STOP к частичной команде. [Espressif reset modes](https://docs.espressif.com/projects/esptool/en/latest/esp32c6/esptool/advanced-options.html).

Native USB Serial/JTAG — фиксированный CDC/JTAG-периферийный блок, не USB OTG/TinyUSB; GPIO12/13 заняты USB. Нужно отделить протокол от ESP boot/log output: после protocol BOOT в этом канале не должно быть посторонних runtime printf/logs. Сохранить bounded framing, ACK/terminal correlation и window1. Sleep во время работы отключить: USB недоступен в light/deep sleep, в deep sleep отключается USB PHY. [USB guide](https://docs.espressif.com/projects/esp-idf/en/stable/esp32c6/api-guides/usb-serial-jtag-console.html).

## Граница firmware port

Повторно использовать арифметику Motion/Focus и протокол; заменить AVR Timer1/UART0/PORT, `.init3`, PSTR/PROGMEM и ATOMIC layer. Сейчас non-AVR ветви Motion/Focus atomic macros — заглушки для native tests, а не синхронизация RTOS.

Один bounded protocol/control task и GPTimer ISR достаточны как исходная схема. Сначала сохранить текущий tick128мкс; не повышать частоты без измерений. ISR только считает движение, обновляет GPIO и контролирует deadlines; без USB, ADC/I2C, логов, malloc и ожиданий. Данные и reachable ISR functions должны соответствовать IRAM/DRAM/cache-safe требованиям выбранной версии ESP-IDF. Shared state и 64-битные счётчики защищать короткими ISR/task-compatible critical sections. [GPTimer](https://docs.espressif.com/projects/esp-idf/en/stable/esp32c6/api-reference/peripherals/gptimer.html), [ISR cache safety](https://docs.espressif.com/projects/esp-idf/en/stable/esp32c6/api-reference/system/intr_alloc.html).

Потеря USB определяется не наличием кабеля, а существующим PING watchdog. По deadline: STEP остановить, EN выключить, FOCUS обмотки LOW, будущие heater PWM0. Возвращение USB не восстанавливает ARM/движение/нагрев. USB buffering либо медленные sensor reads не должны блокировать контроль watchdog/foreground. Radio stacks не инициализировать; никакой TCP/API или изменения сетевых настроек не требуется.

## Резерв NTC/нагревателей

LEDC C6 имеет6 каналов в low-speed mode; резерв двух независимых PWM duty не требует software PWM в motion ISR. До отдельной реализации GPIO/PWM нагревателей держать LOW/0, без автономного регулирования. Состояние GPIO до запуска приложения требует аппаратной безопасной обвязки, а не обещания firmware. [LEDC](https://docs.espressif.com/projects/esp-idf/en/stable/esp32c6/api-reference/peripherals/ledc.html).

NTC4/6, native ADC против external ADC/I2C и конкретные GPIO — решение pin plan. Будущее чтение выполнять вне motion ISR; raw ADC не объявлять температурой без известных характеристик/калибровки NTC. Зарезервированные контакты не означают рабочую capability: до реализованных датчиков/heater control соответствующие возможности не рекламировать как доступные. Новые protobuf actions, PID/термостат и автоматический нагрев сейчас не предлагаются.

## До implementation

Нужны утверждённые pin plan/board и выбранный USB path/reset mechanism. После этого: закрытый профиль + synthetic USB/reset/framing tests, C6 cross-build, timing/stack/resource measurements и проверка fail-closed radio-off startup. Аппаратные тесты, USB path inventory и flash требуют отдельного GO.
