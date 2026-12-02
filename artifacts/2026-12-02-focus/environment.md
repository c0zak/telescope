# FOCUS: итоговое локальное окружение и build

**BUILD/ELF/CLI PASS. Только local/synthetic.** Периферия отключена; никаких SSH/target/staging/реальных GUI/Serial/reset/flash или сетевых изменений. Предыдущие аппаратные разрешения не использовались на этом этапе.

## Версии и ownership

FW1.1.0/proto1 — Кеплер (AVR/native/simavr, не дублируются здесь). Mount Service1.1.0 и mountctl1.1.0 — pure-Go binaries; WASD0.2.0 — CGO GUI. Кассини владел backend/API/manifests, Хаббл UI/CLI, Галлей acceptance/full/race/vet; этот владелец выполнил только host build/audit. Предыдущие release artifacts/raw immutable.

Существующий Go1.24.4, GCC14.2.0, Fyne2.8.3, X11/OpenGL headers, protoc3.21.12, protoc-gen-go1.36.10/protoc-gen-go-grpc1.5.1 достаточны. Module versions grpc1.76.0/protobuf1.36.10, Go minimum1.24.0. Новых пакетов/загрузок/компиляторов/container/sysroot не потребовалось. [Preflight inventory](raw/build-preflight-environment.json).

## Выполненные команды

Все команды использовали `GOTOOLCHAIN=local GOPROXY=off GOWORK=off GOOS=linux GOARCH=amd64 GOAMD64=v1`. Из apps/mount-service:

```sh
CGO_ENABLED=0 GOTOOLCHAIN=local GOPROXY=off GOWORK=off GOOS=linux GOARCH=amd64 GOAMD64=v1 \
 go build -trimpath -mod=readonly -ldflags '-X main.version=1.1.0' \
 -o bin/mount-service ./cmd/mount-service
CGO_ENABLED=0 GOTOOLCHAIN=local GOPROXY=off GOWORK=off GOOS=linux GOARCH=amd64 GOAMD64=v1 \
 go build -trimpath -mod=readonly -ldflags '-X main.version=1.1.0' \
 -o bin/mountctl ./cmd/mountctl
```

Из apps/wasd:

```sh
CGO_ENABLED=1 GOTOOLCHAIN=local GOPROXY=off GOWORK=off GOOS=linux GOARCH=amd64 GOAMD64=v1 \
 go build -trimpath -mod=readonly -tags x11 -ldflags '-X main.version=0.2.0' \
 -o bin/wasd ./cmd/wasd
```

Freeze`focus-fw1.1.0-mount1.1.0-wasd0.2.0-ab47732cd300`,43production Go/proto/mod inputs, aggregate`ab47732cd300cccc10f95b843a01f61f32aa9bfa695c72b324addb560e5c7751`, неизменны до/после всех build/audit. Все exit0, stdout/stderr пусты. Точные SHA/размеры:[binaries.md](binaries.md), [build manifest](raw/build-final-binaries.json).

## Проверки и границы

Mount/mountctl CGO0/static/noPT_INTERP/noDT_NEEDED/noGLIBC. WASD CGO1/native/X11/maxGLIBC2.38; сильные imports совпали с exact предыдущим978e4 baseline, историческая targetglibc2.39. Текущего target lookup/run нет. Safe local help/version всех3PASS до config/identity/API/GUI; private HOME/XDG без файлов, DISPLAY variables удалены. Новые binaries обычным режимом не запускались.

LegacyFW1.0.0/focus0 — synthetic compatibility contract: новое host ПО отключает FOCUS и сохраняет RA/DEC. Его functional evidence принадлежит acceptance/Serial owners; build/--version сами по себе эту совместимость не доказывают. Общий HAL aggregate идёт отдельным pipeline; выявленный test-only mutable-bin fixture переводится в private copy без изменения production43inputs, поэтому новый product rebuild не выполняется.

Точная help строка --confirmed-firmware пока сохраняет legacy label EQ3Controller1.0.0; это сохранено в raw output, не изменялось build owner. Actual compatibility определяется firmware protocol/CAPS и owner implementation, а не переименованием этой строки. Никаких аппаратных проверок из этого текста не следует.

Firmware1.1.0 ELF/HEX и ресурсы:[implementation-kepler.md](implementation-kepler.md); этот владелец не пересобирал/не прошивал Arduino. [Deployment NOT PERFORMED](deployment.md).
