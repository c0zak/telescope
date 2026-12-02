# Mount Service: локальный audit готовых бинарников

Проверено 02.12.2026 после frozen handoff Кассини. Только локальные чтение ELF/buildinfo, SHA256 и help/version. Никаких SSH, Serial, target deploy, запуска daemon в обычном режиме или обращения mountctl к default API socket не выполнялось. Действует ночное ограничение оператора; утренних автоматических тестов нет.

## Идентичность

| Бинарник | Размер, bytes | SHA256 |
|---|---:|---|
| mount-service | 15905303 | `6710993064a0430c623a9e3ecd0f84eb539465b7b3fa9aa8147196e39b25ee68` |
| mountctl | 15499016 | `f12a5c4653113fb892de95ec9a50465f2b7f6cdbbddef0852d8b5d3f00330662` |

Бинарники находятся в `/home/codex/telescope/apps/mount-service/bin/`. Оба: ELF64 x86-64, Go1.24.4, CGO_ENABLED=0, GOOS=linux, GOARCH=amd64, GOAMD64=v1, trimpath. gRPC1.76.0/protobuf1.36.10 включены в Go binary, а не являются отдельно устанавливаемыми runtime-пакетами. Фактические module versions и доступные build settings сохранены в raw buildinfo. Linker -X со значением версии сообщил сборщик; этот флаг не записан в buildinfo данной trimpath-сборки, зато версия подтверждена прямым --version ниже.

## Результат portable preflight

file сообщает statically linked. readelf не содержит PT_INTERP и DT_NEEDED; dynamic section отсутствует, symbol version section отсутствует. У этих двух конкретных бинарников нет GLIBC/GLIBCXX требований или зависимости от локальной Debian glibc2.41. На jumper не требуется устанавливать Go/protoc/компиляторы или CGO shared libraries для этих binary.

Это проверка статической переносимости Linux/amd64, а не фактического запуска на Ubuntu24.04. Нужны существующий Linux kernel с поддерживаемыми Go syscalls, корректные права Serial/runtime Unix socket и дальнейший согласованный stationary test с оператором. Target аппаратный этап Mount Service не выполнялся. Прошлая firmware deployment не является доказательством работы Mount Service.

## Безопасные локальные entry points

Перед выполнением прочитаны entry points и DefaultSocket: daemon flag.Parse/--version/--help завершаются до config.Load, service.Listen и controller.Start; mountctl --help заканчивается до DefaultStatePath/client.Dial. DefaultSocket только формирует строку из uid. Package init, открывающий транспорт, в этих entry points не обнаружен.

Фактически выполнено только:

```sh
apps/mount-service/bin/mount-service --help
apps/mount-service/bin/mount-service --version
apps/mount-service/bin/mountctl --help
```

Все exit0. Daemon --version: `mount-service 0.1.0-dev`. У mountctl флаг --version не реализован и не проверялся; его build identity взята из go version -m и SHA256. Запуски выполнялись в отдельном пустом временном cwd/HOME/XDG_RUNTIME_DIR/XDG_STATE_HOME; файлы состояния не созданы. Реальный Serial и реальный API endpoint не открывались. CLI info/status не выполнялись этим audit; synthetic workflow — отдельная задача Галлея.

## Воспроизведение

```sh
sha256sum apps/mount-service/bin/mount-service apps/mount-service/bin/mountctl
file apps/mount-service/bin/mount-service apps/mount-service/bin/mountctl
readelf -W -l apps/mount-service/bin/mount-service
readelf -W -d apps/mount-service/bin/mount-service
readelf -W -V apps/mount-service/bin/mount-service
go version -m apps/mount-service/bin/mount-service
readelf -W -l apps/mount-service/bin/mountctl
readelf -W -d apps/mount-service/bin/mountctl
readelf -W -V apps/mount-service/bin/mountctl
go version -m apps/mount-service/bin/mountctl
```

Доступные build settings читаются из каждого binary, runtime version daemon подтверждена его --version; новых сборок, тестовых пакетов или downloads этот audit не выполнял. SHA256 повторно проверены после audit, файлы не изменились.

## Доказательства

- [Итоговый manifest](raw/toolchain-binary-runtime-manifest.json).
- [Полный mount-service audit](raw/toolchain-binary-mount-service-audit.json), [mountctl audit](raw/toolchain-binary-mountctl-audit.json).
- Отдельные file/readelf/buildinfo/help/version выводы: raw/toolchain-binary-mount-service-* и raw/toolchain-binary-mountctl-*.
- [Окружение](environment.md), [отложенный deployment и утренний runbook](deployment.md).
