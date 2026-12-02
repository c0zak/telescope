# Mega new-pinmap: environment и immutable Go build

**LOCAL Go BUILD/ELF/CLI PASS; firmware21-case/resource gate отдельно PENDING. Всё только SYNTHETIC.** Ни SSH/target/staging, реальные GUI/Serial/device opens, reset/upload/flash, packages/network changes. Старые release artifacts immutable.

## Read-only pin preflight

Cached ArduinoAVRcore1.8.8/CLI1.6.0/avr-g++7.3.0 поддерживают exact `arduino:avr:mega:cpu=atmega2560`. По установленному variants/mega/pins_arduino.h подтверждено:

| Назначение | Mega pin labels | Port bits |
|---|---|---|
| RA STEP/DIR/EN |22/23/24 |PA0/PA1/PA2 |
| DEC STEP/DIR/EN |25/26/27 |PA3/PA4/PA5 |
| FOCUS IN1/IN2/IN3/IN4 |37/36/35/34 |PC0/PC1/PC2/PC3 |
| Constant logical HIGH |42 |PL7 |

D28 не используется. D42 — постоянный logic output из early firmware init, независимый от runtime states; это не подтверждение аппаратного напряжения/мощности и не обещание состояния до выполнения firmware init. Электрические провода/нагрузки не проверялись. HAL/GPIO/UART0/Timer1 и21-case actual AVR simulation принадлежат Кеплеру, здесь не дублируются.

[Preflight JSON/source digest](raw/build-preflight-environment.json). Existing Go1.24.4/GCC14/Fyne2.8.3/X11/GL headers достаточны, новых пакетов/загрузок/toolchains нет.

## Actual Go build

Кассини передал Go profile/source freeze и focused green; root разрешил immutable build параллельно HAL aggregate и отдельному firmware gate. Freeze`mega-pinmap-mount1.2.1-wasd0.2.2-030856d93bc9`;44production inputs aggregate`030856d93bc98a8577a7b15f2b7b629ecd3769842b831c495e59ea7c81689f6e`, неизменны до/после всех build/audit. Source/manifests этим владельцем не менялись; UI logic не изменяется, нового native GUI gate здесь нет.

Из apps/mount-service:

```sh
CGO_ENABLED=0 GOTOOLCHAIN=local GOPROXY=off GOWORK=off GOOS=linux GOARCH=amd64 GOAMD64=v1 \
 go build -trimpath -mod=readonly -ldflags '-X main.version=1.2.1' \
 -o bin/mount-service ./cmd/mount-service
CGO_ENABLED=0 GOTOOLCHAIN=local GOPROXY=off GOWORK=off GOOS=linux GOARCH=amd64 GOAMD64=v1 \
 go build -trimpath -mod=readonly -ldflags '-X main.version=1.2.1' \
 -o bin/mountctl ./cmd/mountctl
```

Из apps/wasd:

```sh
CGO_ENABLED=1 GOTOOLCHAIN=local GOPROXY=off GOWORK=off GOOS=linux GOARCH=amd64 GOAMD64=v1 \
 go build -trimpath -mod=readonly -tags x11 -ldflags '-X main.version=0.2.2' \
 -o bin/wasd ./cmd/wasd
```

Все exit0,stdout/stderr пусты. [Exact identities/SHA](binaries.md), [build manifest](raw/build-final-binaries.json).

## ABI, version и compatibility

Mount/CLI staticCGO0/noGLIBC. WASD dynamicCGO1/X11/maxGLIBC2.38 с теми же сильными imports, что previousMegab9a14; historical target2.39. Текущего target lookup/run нет. Все6safe early help/version PASS с privateHOME/noDISPLAY и без созданных settings files; обычный app/API/Serial не запускались.

Закрытые profile:UNO1.0legacy,UNO1.1FOCUS и MEGA1.2.1/newpinmap. Старый MEGA1.2.0 электрически отличается и не принимается новым host; нельзя выдать его за новый firmware profile только потому, что boardINFO=MEGA2560. Protocol/CAPS/точная firmware identity остаются guards. Functional evidence профилей — у Serial/acceptance owners, не у --version.

Firmware1.2.1 exact ELF/HEX/resource21-case handoff пока PENDING отдельно; новых AVR builds/native/simavr этот владелец не запускал. [Deployment NOT PERFORMED](deployment.md).
