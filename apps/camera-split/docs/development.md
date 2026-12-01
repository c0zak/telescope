# Camera Split: разработка и сборка

Эта страница — для машины разработки. На jumper готовый бинарник использует уже имеющиеся runtime-зависимости; Go/GCC/headers туда не требуются:[jumper-runtime.md](jumper-runtime.md).

Модуль `apps/camera-split`, module `camera-split`, go.mod Go 1.24.0, текущий toolchain 1.24.4, Fyne 2.8.3, CGO 1. Сборка:

```sh
cd /home/codex/telescope/apps/camera-split
go build -tags x11 -mod=readonly -o bin/camera-split ./cmd/camera-split
bin/camera-split --version
bin/camera-split --demo
```

`-tags x11` выбирает нативный X11/XWayland backend Fyne/GLFW. Обычная Linux-сборка без tag потребовала Wayland headers; дополнительные Wayland development packages не устанавливались. Фактический первоначальный локальный набор и footprint сохранены в [историческом environment.md](../../../artifacts/2026-12-01-camera-split-build/environment.md); этот отчёт не переписывается и не является списком установки на target.

## Текущая архитектура

- `cmd/camera-split`: mutually exclusive CLI branches, bundled root-helper, worker или GUI attach.
- `internal/service`: пользовательский daemon, приватный AF_UNIX IPC, запуск/подключение/preview leases, без HTTP/TCP.
- `internal/core`: single capture, latest-frame fanout, lifecycle, метрики, выключаемый preview.
- `internal/linux`: discovery/querycap, controls, FFmpeg I/O и preparation pool 10 через установленный loopback driver.
- `internal/desktop`: Fyne GUI/client, RU catalogue supplement, resize/controls/reattach.
- `internal/demo`: синтетический источник и 10 simulated sinks; отдельный demo-worker.

Закрытие GUI больше не означает Engine.Stop. Для исправления/тестирования всегда различать window detach, Stream Stop и Worker Shutdown. Статус-команда не должна создавать preview lease. Не удалять outputs при detach/Stop. Подробный контракт:[service.md](../../../artifacts/2026-12-01-camera-split-fixes/service.md).

## Проверки и артефакты

[Текущий fixes-index](../../../artifacts/2026-12-01-camera-split-fixes/README.md) содержит новые требования, localization/service/ABI и итоговые validation/target отчёты. Локальные full tests/race/vet и same-binary отдельный headless worker проверены. Для RU-regression нужен свежий процесс с RU environment: Fyne инициализирует localizer до тела обычного теста. Замена локали ОС/подавление логов не используются.

Counter freeze без GUI при растущем InputFrames/output counters — доказательство выключенной preview-ветки, не численный CPU benchmark. Native RU GUI/close/reattach и текущий target worker/10 clients прошли отдельные проверки. Предварительный визуальный сигнал о чёрной панели отвергнут независимым raw pixel-crop сравнением, неподтверждённая refresh-правка не включена в итог. Старый двухклиентский PASS сохранён как история.

Текущий бинарник 32662632 байт (31.15 MiB), SHA256 `afe38295a68dc18fe28758a0ad46144d65a14ff2adec97d77b05181b42afbdb5`. [ABI preflight](../../../artifacts/2026-12-01-camera-split-fixes/binary-compatibility.md) подтвердил прежние 112 GLIBC imports/max 2.38 и совместимость с target 2.39 без новых runtime-пакетов. Реальный target worker/10 outputs уже проверен [аппаратным отчётом](../../../artifacts/2026-12-01-camera-split-fixes/target-validation.md) на этой video/service версии. Гипотеза о GUI layout-дефекте отклонена по независимому pixel-crop сравнению; неподтверждённая refresh-правка не включена в итоговый бинарник.

Для рабочего GUI/worker root запрещён; privileged tests/helper всегда отделены от UI. Никаких package/module/device operations из обычной локальной validation без отдельного разрешения. Политика команды: [AGENTS.md](../../../AGENTS.md).
