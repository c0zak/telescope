# Mount Service: локальное окружение и переносимость

Дата: 02.12.2026. Прочитаны AGENTS.md и профильные требования MOUNT_SERVICE.md. Source/go.mod/go.sum принадлежат Кассини и не менялись этим этапом. Дополнительное ПО установлено только локально по действующему разрешению оператора. Runtime целевой хост — jumper; на него компиляторы и генераторы не нужны.

## Подтверждённые версии и пути

| Инструмент | Версия | Путь |
|---|---|---|
| Go | 1.24.4 linux/amd64, ранее установлен | /usr/bin/go |
| Protobuf compiler | libprotoc 3.21.12, Debian 3.21.12-11+deb13u1 | /usr/bin/protoc |
| Go protobuf generator | v1.36.10 | /home/codex/telescope/.local-tools/mount-service/bin/protoc-gen-go |
| Go gRPC generator | 1.5.1 | /home/codex/telescope/.local-tools/mount-service/bin/protoc-gen-go-grpc |

Версии генераторов выбрал владелец API Кассини. Оба бинарника статические ELF linux/amd64, собраны Go 1.24.4 с CGO_ENABLED=0. GOTOOLCHAIN=local исключал автоматическую загрузку другого Go toolchain; GOWORK=off исключал влияние workspace. goenv-w, системный PATH и сетевые настройки не изменялись. Runtime/manifests приложения не редактировались установщиком.

## Воспроизводимая установка

```sh
apt-cache policy protobuf-compiler
apt-get -s --no-install-recommends install protobuf-compiler
sudo -n env DEBIAN_FRONTEND=noninteractive apt-get -y --no-install-recommends install protobuf-compiler=3.21.12-11+deb13u1
GOBIN=/home/codex/telescope/.local-tools/mount-service/bin GOTOOLCHAIN=local CGO_ENABLED=0 GOWORK=off go install -trimpath google.golang.org/protobuf/cmd/protoc-gen-go@v1.36.10
GOBIN=/home/codex/telescope/.local-tools/mount-service/bin GOTOOLCHAIN=local CGO_ENABLED=0 GOWORK=off go install -trimpath google.golang.org/grpc/cmd/protoc-gen-go-grpc@v1.5.1
```

Apt: три новых пакета protobuf-compiler/libprotobuf32t64/libprotoc32t64, 0 обновлений и удалений; 1988 kB загрузки, 7260 kB дополнительного места. No-recommends: libprotobuf-dev не ставился, поскольку согласованная схема не импортирует well-known google/protobuf types. Индекс apt уже разрешал зависимости; apt update не требовался. Использован официальный Debian repository. Go использовал версионные upstream module paths и штатную проверку module checksums; число сетевых байт Go не измерялось, поэтому размер загрузки не выдумывается. Логи перечисляют реально загруженные версии. Каталог бинарных Go tools:

```text
17M	/home/codex/telescope/.local-tools/mount-service
```

## Проверка готовности

protoc --version и оба generator --version прошли. Временная схема proto3 с собственными Request/Reply и unary service сгенерировала smoke.pb.go и smoke_grpc.pb.go с указанными версиями; временные файлы удалены. Эта проверка подтверждает связку protoc/plugins, а не поведение Mount Service. Реальные schema generation, go mod и тесты приложения принадлежат Кассини и Галлею.

Для генерации без изменения глобального PATH укажите:

```text
--plugin=protoc-gen-go=/home/codex/telescope/.local-tools/mount-service/bin/protoc-gen-go
--plugin=protoc-gen-go-grpc=/home/codex/telescope/.local-tools/mount-service/bin/protoc-gen-go-grpc
--go_out=<out-dir> --go_opt=paths=source_relative
--go-grpc_out=<out-dir> --go-grpc_opt=paths=source_relative
```

Точная smoke-команда и заголовки сгенерированных файлов сохранены в raw/toolchain-readiness.json.

## Целевая среда

Исторический read-only SSH до последнего отключения оборудования подтвердил jumper=motchenko-nix, x86_64/glibc 2.39, systemd 255, user-manager running. /run/user/1000 принадлежит uid 1000 и имеет mode 0700; DBus user bus доступен. Проверенные имена mount-service/mountctl не встречены среди процессов; eq3/mount-service user units и sockets на глубине 2 runtime-dir не найдены. Uno VID:PID 2341:0043, serial 557353232353515050C1, stable by-id корректны, видимых держателей порта нет. Serial не открывался; reset/daemon/service не запускались. Это снимок состояния, его нужно повторить перед аппаратным GO.

План runtime: pure Go CGO_ENABLED=0, GOOS=linux, GOARCH=amd64, GOAMD64=v1. Конкретные mount-service/mountctl уже проверены локально: file/readelf/go buildinfo/SHA256/размер и безопасные help/version — см. binaries.md ниже. Фактический запуск на jumper не выполнялся. Runtime не нуждается в Go/protoc/CGO-библиотеках при подтверждённой статической сборке; права порта и Unix API socket остаются отдельными проверками.

## Доказательства

- raw/toolchain-inventory-00..03.txt — исходные версии и apt plan.
- [Apt install](raw/toolchain-protoc-install.txt).
- [protoc-gen-go install](raw/toolchain-install-protoc-gen-go.txt), [gRPC generator install](raw/toolchain-install-protoc-gen-go-grpc.txt).
- [Версии, buildinfo и generation smoke](raw/toolchain-readiness.json).
- [Размеры и SHA256 инструментов](raw/toolchain-binary-manifest.json).
- [Read-only target inventory](raw/toolchain-jumper-runtime-inventory.json).
- [План/журнал развёртывания](deployment.md).

## Последнее ограничение оператора

Ночная работа только synthetic/local. Новых SSH или аппаратных inventory после указания об отключении камеры/Arduino нет; target deployment и Serial open отложены до совместной утренней проверки с оператором. Автотест по расписанию не создавался. Дальнейший audit в этом артефакте — только локальные ELF/buildinfo/size/SHA256 и безопасные help/version, когда Кассини передаст frozen binaries. Прежняя firmware deployment не является аппаратным тестом Mount Service.

## Готовые runtime-бинарники: локальный audit

[Бинарные доказательства](binaries.md): mount-service15905303bytes/SHA256`6710993064a0430c623a9e3ecd0f84eb539465b7b3fa9aa8147196e39b25ee68`;mountctl15499016bytes/SHA256`f12a5c4653113fb892de95ec9a50465f2b7f6cdbbddef0852d8b5d3f00330662`. ОбаGo1.24.4CGO0linux/amd64GOAMD64v1 trimpath,staticELF/noPT_INTERP/noDT_NEEDED/noGLIBCversions. Только локальные help/version exit0;daemon0.1.0-dev. Никакогоtargetrun/Serial/SSH или аппаратного подтверждения Mount Service.
