# Mount Service: артефакты 02.12.2026

**Статус:** согласованные решения и логический API-контракт зафиксированы; реализация/генерация, статическая сборка, full tests/race/vet и native SYNTHETIC daemon/CLI workflow PASS. Runtime — headless Go daemon на jumper через приватный Unix gRPC socket. После нового подтверждения оператора выполнен реальный stationary smoke на jumper: **PASS, simulated=false**, 20.116с без ARM/движений; daemon остановлен и порт освобождён. Движение, GPIO/механика/оптика NOT PERFORMED. Подробности и ограничения — в hardware-stationary.md.

- [decisions.md](decisions.md): пять уточнений и дополнительное StopAxis(RA)→clear intent.
- [requirements.md](requirements.md): группы приёмки и уровни проверок.
- [environment.md](environment.md): фактически установленный локальный минимальный protobuf toolchain; владелец Tycho.
- [serial.md](serial.md): production Serial actor, 18 local unit/PTY cases, race/vet и bounded fuzz PASS; не Arduino.
- [implementation.md](implementation.md): реализация, exact generation/build commands и известные ограничения.
- [binaries.md](binaries.md): оба CGO=0 static Linux/amd64 binaries, размеры/SHA256 и portable audit PASS.
- [validation.md](validation.md): итоговые SYNTHETIC/PTY/gRPC/CLI evidence и ограничения; full tests/race/vet/native workflow PASS.
- [review.md](review.md): независимое ревью и история закрытых находок.
- [hardware-stationary.md](hardware-stationary.md): реальный stationary PASS, команды/telemetry/cleanup и ограничения trace.
- [deployment.md](deployment.md): отдельный target-план/журнал; hardware outcome не подменяется local tests.
- [Утренний stationary plan](../../apps/mount-service/docs/JUMPER_RUNBOOK.md): план и ссылка на выполненный stationary smoke; не разрешение новых движений.
- [INDI mapping](../../apps/mount-service/docs/INDI_MAPPING.md): концептуально, адаптер/compatibility не реализованы.
- [mountctl CLI](../../apps/mount-service/docs/CLI.md): финальные flags/receipt/retry;13 CLI scoped race tests и vet PASS, общие build/integration результаты отдельно.
- [API.md](../../apps/mount-service/docs/API.md): логические guarantees, idempotency/leases/tracking/uncertainty/config knowledge.
- [Приложение](../../apps/mount-service/README.md): актуальные инструкции сборки/synthetic runtime и ссылка на target результат.

Исходные требования: [MOUNT_SERVICE.md](../../MOUNT_SERVICE.md). Точный firmware wire: [PROTOCOL.md](../../firmware/docs/PROTOCOL.md). Firmware и camera-split не изменяются. Видеоподсистема и прежние firmware/build истории сохранены.

Native workflow проверил оба JSON-примера, stable client ID/монотонные request IDs, same-key operation reuse, restart epoch rejection, независимость daemon от закрытия watch и graceful shutdown/socket cleanup. Raw [workflow log](raw/validation-native-workflow.log), [полные JSONL](raw/validation-native-events.jsonl), [tests](raw/validation-final-tests.log), [race](raw/validation-final-race.log), [vet](raw/validation-final-vet.log). Ранние неуспешные попытки сохранены как история и не заменяют итоговый PASS.
