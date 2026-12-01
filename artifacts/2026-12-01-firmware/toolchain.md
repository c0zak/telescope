# Окружение сборки прошивки EQ3

Дата подготовки: 01.12.2026. Исполнитель: Тихо Браге.

Прочитаны AGENTS.md, FIRMWARE.md и decisions.md. Оператор разрешил установку дополнительного ПО локально и последующую прошивку через jumper. В этом этапе выполнены только локальная установка инструментов и удалённая инвентаризация без открытия Serial. Исходники прошивки не изменялись.

## Установленные инструменты

| Инструмент | Подтверждённая версия | Назначение |
|---|---|---|
| Arduino CLI | 1.6.0, commit 50a0e80da | Сборка Arduino |
| Arduino AVR Boards | arduino:avr@1.8.8 | Core для FQBN arduino:avr:uno |
| AVR C++ | avr-g++ 7.3.0, пакет 7.3.0-atmel3.6.1-arduino7 | Компиляция ATmega328P |
| AVRDUDE локально | 8.0-arduino.1 | Инструмент core; локальное устройство не открывалось |
| GCC / native C++ | gcc/g++ 14.2.0-19 | Сборка программных тестов на компьютере |
| Go, ранее установлен | 1.24.4 linux/amd64 | Другие приложения проекта |

CLI и все его данные расположены в игнорируемом Git каталоге `/home/codex/telescope/.local-tools/arduino`. Системный PATH и настройки shell не изменялись. Обязателен явный config-file, чтобы использовать этот core:

```sh
/home/codex/telescope/.local-tools/arduino/bin/arduino-cli version
/home/codex/telescope/.local-tools/arduino/bin/arduino-cli --config-file /home/codex/telescope/.local-tools/arduino/arduino-cli.yaml core list
/home/codex/telescope/.local-tools/arduino/bin/arduino-cli --config-file /home/codex/telescope/.local-tools/arduino/arduino-cli.yaml board details --fqbn arduino:avr:uno
/home/codex/telescope/.local-tools/arduino/bin/arduino-cli --config-file /home/codex/telescope/.local-tools/arduino/arduino-cli.yaml compile --fqbn arduino:avr:uno --warnings all --build-path <ignored-build-dir> <sketch-dir>
/home/codex/telescope/.local-tools/arduino/data/packages/arduino/tools/avr-gcc/7.3.0-atmel3.6.1-arduino7/bin/avr-size -A <elf>
```

Config задаёт directories.data, directories.downloads и directories.user внутри того же toolchain-каталога. Команды board list, monitor, upload не выполнялись. Реальная компиляция новой прошивки и её тесты — задачи Кеплера и Галлея, они не подменены проверкой доступности core.

## Источники и проверка целостности

Использованы официальный репозиторий arduino/arduino-cli и downloads.arduino.cc:

- [Релиз Arduino CLI 1.6.0](https://github.com/arduino/arduino-cli/releases/tag/v1.6.0), опубликован 10.11.2026.
- [Архив CLI Linux x86-64](https://github.com/arduino/arduino-cli/releases/download/v1.6.0/arduino-cli_1.6.0_Linux_64bit.tar.gz): 20111675 байт, SHA256 `321ee249f44c78053234fec0f36101092bc6021bf24939e15e0cc2449c5ed250`.
- [Официальные checksums](https://github.com/arduino/arduino-cli/releases/download/v1.6.0/1.6.0-checksums.txt): SHA256 файла `fc14918bcf5671454a039db7e3de91d83d7dde9994970a83164e968bb02583a3`.

Digest архива совпал и с официальным release asset digest, и с файлом checksums. Digest файла checksums также совпал с release metadata. Проверка отдельной цифровой подписи не заявляется. Из архива извлечён только исполняемый arduino-cli.

Core установлен командами:

```sh
/home/codex/telescope/.local-tools/arduino/bin/arduino-cli --config-file /home/codex/telescope/.local-tools/arduino/arduino-cli.yaml core update-index
/home/codex/telescope/.local-tools/arduino/bin/arduino-cli --config-file /home/codex/telescope/.local-tools/arduino/arduino-cli.yaml core install arduino:avr@1.8.8
```

Обе команды завершились с кодом 0. Все четыре скачанных архива core и его инструментов дополнительно проверены локальным SHA256 против официального package index. URL, размеры и ожидаемые digests: [выбранные записи индекса](raw/toolchain-core-selected-official-index.json). Фактические digests: [проверка архивов](raw/toolchain-core-checksums-verified.json).

Объём архивов: CLI 20.1 MB; AVR core 7.16 MB; AVR GCC 37.63 MB; AVRDUDE 1.48 MB; обязательный arduinoOTA 2.72 MB. CLI при инициализации дополнительно установил штатные ctags, serial-discovery, serial-monitor, dfu-discovery, mdns-discovery: около 10 MB архивов. Эти инструменты не запускались как службы или сетевые слушатели; OTA не использовался. Полная Arduino IDE и дополнительные семейства плат не устанавливались. Каталог инструментов с распакованными файлами и кэшем занимает 445 MiB.

## Native C++ для тестов

GCC 14 для C уже был установлен, но g++/c++ отсутствовал. Под действующим разрешением оператора установлен только необходимый frontend и его зависимости:

```sh
apt-get -s --no-install-recommends install g++
sudo -n env DEBIAN_FRONTEND=noninteractive apt-get -y --no-install-recommends install g++
```

5 новых пакетов, 0 обновлений, 0 удалений; 14.5 MB загрузки, 60.5 MB дополнительного места. Сетевые пакеты и настройки не изменялись. Make/CMake и другие ненужные инструменты не добавлялись. g++ --version подтверждает 14.2.0. Логи: [план](raw/toolchain-host-cpp-simulation.txt), [установка](raw/toolchain-host-cpp-install.txt), [версия](raw/toolchain-host-cpp-version.txt).

## Доказательства

- [Исходная локальная инвентаризация](raw/toolchain-local-before.txt), [уточнённая проверка каждого executable в PATH](raw/toolchain-local-path-inventory-corrected.txt).
- [Метаданные официального релиза](raw/toolchain-arduino-cli-release.json), [файл checksums](raw/toolchain-arduino-cli-official-checksums.txt).
- [Обновление индекса](raw/toolchain-core-update-index.txt), [установка core](raw/toolchain-core-install.txt).
- [CLI version](raw/toolchain-cli.txt), [список core](raw/toolchain-core-list.txt), [параметры Uno](raw/toolchain-uno-board-details.txt), [AVR compiler](raw/toolchain-avr-gpp.txt), [AVRDUDE help](raw/toolchain-avrdude.txt).

Развёртывание и его ограничения записаны отдельно в [deployment.md](deployment.md). Доступность инструментария подтверждена. Позднее по отдельным GO выполнены backup, application upload с verify и query-only stationary probe — см. deployment.md. Физические движения и измерения электрических сигналов не выполнялись.

## Дополнительная проверка реального AVR ELF: simavr

По поручению координатора в рамках действующего разрешения на локальное ПО установлен simavr 1.6+dfsg-3+b3, libsimavr-dev/libsimavr2 той же версии и libelf-dev 0.192-4. План: 7 новых пакетов, 3 небольших обновления zlib/zstd, 0 удалений; сетевые пакеты и настройки не изменялись. GDB, GUI и recommends не устанавливались.

```sh
apt-get -s --no-install-recommends install simavr libsimavr-dev libelf-dev
sudo -n env DEBIAN_FRONTEND=noninteractive apt-get -y --no-install-recommends install simavr libsimavr-dev libelf-dev
pkg-config --cflags --libs simavr libelf
```

Фактический объём по apt:

```text
Need to get 2765 kB of archives.
After this operation, 5657 kB of additional disk space will be used.
```

CLI: /usr/bin/simavr. Headers: /usr/include/simavr. Link: -lsimavr -lelf; добавлять -I/usr/include/simavr при include без префикса simavr/.

Tiny C API smoke компилируется с -Wall -Wextra -Werror, создаёт модель atmega328p с frequency=16000000 и получает IRQ PB0 и UART0 RX. Это подтверждает доступность модели и API, а не корректность прошивки или измерение физических сигналов. ELF/ISR/GPIO/Serial-тесты реальной программы выполняет Галлей после сборки Кеплером. Установщик не открывал Serial и не запускал AVR-код реального устройства.

Доказательства: [план](raw/toolchain-simavr-plan.txt), [установка](raw/toolchain-simavr-install.txt), [версии, flags и smoke](raw/toolchain-simavr-readiness.json), [исходник API smoke](raw/toolchain-simavr-api-smoke.c).
