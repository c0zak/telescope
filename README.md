# Телескоп

Рабочее пространство системы управления телескопом. Приложения размещаются отдельными Go-модулями в `apps/`; документы испытаний и воспроизводимые результаты — в `artifacts/`.

- [Camera Split](apps/camera-split/README.md): нативный Go/Fyne GUI и отдельный worker, один V4L2-источник и до 10 outputs, поток сохраняется после закрытия окна.
- [Текущие исправления Camera Split](artifacts/2026-12-01-camera-split-fixes/README.md): RU placeholder, startup pool 10, daemon/preview-off и новые проверки.
- [Первоначальный Camera Split build](artifacts/2026-12-01-camera-split-build/README.md): исторический двухклиентский аппаратный PASS и окружение первой версии.
- [Mount Service](apps/mount-service/README.md): headless Go/gRPC daemon для единственного Serial-владения; локальные проверки и реальный stationary smoke PASS, без испытаний движения.
- [Артефакты Mount Service](artifacts/2026-12-02-mount-service/README.md): API/lease/tracking/recovery решения, synthetic evidence и отдельный stationary hardware отчёт.
- [Firmware EQ3Controller](firmware/README.md): RA/DEC Uno v1 реально прошита; verify и stationary readback PASS, движения не проводились.
- [Артефакты firmware](artifacts/2026-12-01-firmware/README.md): решения, traceability, toolchain, проверки и действительный статус загрузки.
- [Протокол EQ3 v1.5](EQ3_drive_test_protocol_v1.5.md): оборудование, испытания и рабочие ограничения.
- [Инвентаризация jumper](artifacts/2026-12-01-jumper-hardware/README.md): устойчивые адреса, режимы, измерения и журналы.
- [AGENTS.md](AGENTS.md): правила машины, владелец команды и специализации.

Локальная сборка после подготовки окружения:

```sh
cd apps/camera-split
go build -tags x11 -mod=readonly -o bin/camera-split ./cmd/camera-split
bin/camera-split --demo
```

Готовый runtime на jumper не требует Go/GCC/headers. Новый отдельный worker/10 outputs прошёл реальный target-тест в fixes-пакете; native RU GUI/close/reattach также прошли проверку. Исторический двухклиентский PASS сохранён отдельно. Demo использует явно синтетический источник и simulated sinks.
