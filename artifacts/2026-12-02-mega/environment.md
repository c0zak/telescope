# Mega2560R3: local environment и Go build

**Go BUILD/ELF/CLI и frozen Mega firmware SYNTHETIC PASS. Всё LOCAL/SYNTHETIC; deployment NOT PERFORMED.** Ни SSH, ни target/staging, реальные GUI/Serial/device opens, reset/upload/flash, packages/network changes. Старые FOCUS/UNO/release artifacts не меняются.

## Mega toolchain preflight

Уже установленные ArduinoCLI1.6.0/AVRcore1.8.8/avr-g++7.3.0 поддерживают exact `arduino:avr:mega:cpu=atmega2560`. Read-only board details exit0, без discovery/compile/device opens. Core:ATmega2560,16MHz,applicationFlash253952bytes,SRAM8192bytes,variantmega/boardAVR_MEGA2560. Новых core/IDE/packages/downloads не требуется.

[Preflight JSON и source digest](raw/build-preflight-environment.json), [boards metadata](raw/build-preflight-mega-boards-excerpt.txt). Core pin labels, не фактическая разводка:

| Канал | Pins | Mega mapping |
|---|---|---|
| UART0 RX/TX |D0/D1 |PE0/PE1 |
| FOCUS IN1/IN2/IN3/IN4 |D2/D3/D4/D7 |PE4/PE5/PG5/PH4 |
| RA STEP/DIR/EN |D8/D9/D10 |PH5/PH6/PB4 |
| DEC STEP/DIR/EN |D11/D12/D13 |PB5/PB6/PB7 |

Core timer table D11/D12=TIMER1A/B; HAL защищает GPIO от hardware compare output, UART0/masked H/B/E/G реализует Кеплер. Wire outputs36 — logical bitfield, не raw Mega PORTB. Большая память не ускоряет CPU:16MHz остаётся. Этот владелец HAL/AVR/native/simavr не дублирует.

## Actual immutable Go build

Существующий Go1.24.4/GCC14/Fyne2.8.3/X11/GL headers. Source/manifests Кассини, UI logic неизменна; новый native GUI gate этим build owner не проводился. Freeze`mega-mount1.2.0-wasd0.2.1-4c7150c26b20`;44production inputs aggregate`4c7150c26b20b3ef44db9be9f1bbf5c0f7b5645f34d6501cb8653123bb7d201c`, неизменны до/после всех build/audit. Root явно разрешил Go build параллельно отдельному firmware/resource gate и Go aggregate.

Из apps/mount-service:

```sh
CGO_ENABLED=0 GOTOOLCHAIN=local GOPROXY=off GOWORK=off GOOS=linux GOARCH=amd64 GOAMD64=v1 \
 go build -trimpath -mod=readonly -ldflags '-X main.version=1.2.0' \
 -o bin/mount-service ./cmd/mount-service
CGO_ENABLED=0 GOTOOLCHAIN=local GOPROXY=off GOWORK=off GOOS=linux GOARCH=amd64 GOAMD64=v1 \
 go build -trimpath -mod=readonly -ldflags '-X main.version=1.2.0' \
 -o bin/mountctl ./cmd/mountctl
```

Из apps/wasd:

```sh
CGO_ENABLED=1 GOTOOLCHAIN=local GOPROXY=off GOWORK=off GOOS=linux GOARCH=amd64 GOAMD64=v1 \
 go build -trimpath -mod=readonly -tags x11 -ldflags '-X main.version=0.2.1' \
 -o bin/wasd ./cmd/wasd
```

Все3exit0,stdout/stderr пусты. Точные metadata/SHA/размеры:[binaries.md](binaries.md), [build-final-binaries.json](raw/build-final-binaries.json). Новые пакеты/Go toolchain не ставились; goenv/PATH/сеть не изменялись.

## Audit и ограничения

Mount/CLI CGO0/static/noPT_INTERP/noDT_NEEDED/noGLIBC. WASD CGO1/native/X11/maxGLIBC2.38, сильные imports совпали с FOCUS39bf50, historical target2.39. [ABI manifest](raw/build-current-manifest.json). Никакого текущего target lookup/run, GUI/runtime compatibility proof с Mega hardware этим audit не заявляется.

Все6safe local help/version PASS до config/state/client/window,private HOME/XDG пусты и DISPLAY variables удалены. Новые binaries обычным режимом не запускались. Справка --port ещё содержит legacyслово Uno; это не найденный Mega by-id и не разрешение использовать старый адрес. Actual Mega VID/PID/serial неизвестны до будущего разрешённого inventory.

Exact profiles1.0.0/UNO legacy focus0,1.1.0/UNO focus1,1.2.0/MEGA2560 focus1 — закрытый synthetic compatibility contract владельцев Serial/API. Go aggregate проходит отдельно, а build/version сами по себе эту функциональную совместимость не доказывают. MCU board identity относится к INFO, не добавляется произвольно в BOOT/HELLO.

FW1.2.0 ELF/HEX/timing/stack/resource frozen handoff получен после20/20synthetic PASS; exact ссылки и metrics ниже. Старые Uno1.1 resources не переносятся на Mega. [Deployment NOT PERFORMED](deployment.md).

## Финальный Mega firmware handoff — PREPARED / SYNTHETIC PASS

Координатор передал frozen firmware1.2.0/proto1/INFO boardMEGA2560 после20/20actual AVR simulation PASS и независимой проверки Веры. Этот build owner не повторял сборку или измерения.

- ELF SHA256:`8820579e86ff5789e1403d28153ef6f92005460ad93fb1fb8b0120854df6170d`.
- Application HEX SHA256:`fa89d27ff6c16bb576f3646b11fa6350b3cbef0f6538f60fc2b25f81d620c7ec`.
- [Firmware release manifest](raw/firmware-release-manifest.json), [AVR release summary](raw/firmware-avr-release-summary.json).
- Flash30848bytes; staticSRAM1260/8192bytes; observed stack421bytes и минимальный observed stack-to-static gap6510bytes.
- Максимальный observed ISR1477/2048cycles относится к injected-fault path; максимальный STATUS406.613ms. Это SYNTHETIC measurements, не WCET и не физическое аппаратное подтверждение.

Галлей отдельно завершил все6Go module tests/race/vet PASS на неизменном85-file Go/proto/config manifest. Production44inputs и все3готовых Go binaries остались неизменными; rebuild не нужен и не выполнялся. Ранний PENDING firmware reference в raw/build-final-binaries.json отражает момент Go build до этого handoff и сохранён как история.

**Итог: firmware и host artifacts подготовлены и синтетически проверены; deployment/hardware NOT PERFORMED.** Никаких SSH, staging, устройств, reset/flash или реальных GUI/движений. Для будущего аппаратного этапа требуется новое явное GO пользователя.
