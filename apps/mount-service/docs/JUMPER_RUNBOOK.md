# Утренний stationary-план Mount Service

**Stationary smoke выполнен PASS 02.12.2026 после нового подтверждения оператора.** [Фактический отчёт](../../../artifacts/2026-12-02-mount-service/hardware-stationary.md) содержит execution/cleanup и ограничения. Ниже сохранён согласованный предварительный план; он не разрешает повторное исполнение или движения. Прежняя ночная пауза аппаратных действий завершилась конкретным разрешением оператора, а не наступлением утра.

## Перед разрешённым этапом

Нужны окончательные binaries daemon/mountctl, SHA256, проверка CGO_ENABLED=0, результаты software tests/race/vet и release review. Фактические пути временного deployment фиксирует [deployment.md](../../../artifacts/2026-12-02-mount-service/deployment.md). На jumper не нужны Go, protoc, компиляторы и новые runtime-пакеты. User unit template не устанавливать и не включать в рамках stationary smoke.

## Последовательность после GO

1. Оператор подтверждает подключённую Uno и готовность stationary/no-motion этапа. Read-only inventory в environment — исторический снимок, не доказательство текущего подключения.
2. Единственный назначенный hardware-исполнитель сверяет by-id, VID:PID `2341:0043`, serial `557353232353515050C1`, права и владельцев порта. Чужие Serial monitors не завершать автоматически. VID/PID не доказывают firmware: требуется ранее подтверждённая EQ3Controller1.0.0/proto1/UNO. Сервис прошивку не загружает.
3. Передать только подготовленные binaries/config в согласованный временный каталог, проверить SHA. Без target packages, установки/enable systemd и новых аппаратных настроек. Физический профиль требует явный port и confirmed_firmware; неизвестные устройства не опрашиваются автоматически.
4. Один daemon открывает Serial, учитывает возможный reset, создаёт новую MCU session и выполняет HELLO 1 → INFO. **PING до точной identity запрещён:** старый G/X diagnostic может воспринять G как движение. Затем только PING heartbeat, CAPS, STATUS, STATUS RA/DEC и нужный read-only config readback. Ни ARM/ENABLE/RATE/MOVE/MOVE_TO/PULSE/ZERO/CONFIG SET, ни automatic fault clear/tracking restore.
5. Через приватный Unix gRPC/mountctl получить service UUID, capabilities, status/axes/config. Проверить firmware/protocol/board, живую новую session, armed=false, driver enable=false, IDLE, отсутствие base/correction/finite/pulse и tracking intent. Позиции не назначать: software counters и ENABLE — командные данные, не осциллограмма/энкодеры. UNKNOWN не заменять desired file; полные soft-limit bounds могут оставаться неизвестными.
6. Коротко наблюдать ограниченный read-only polling с heartbeat, сохранив TX/RX/API/logs/timeouts/UUID/session. Длительность и лимиты задаёт финальный проверенный профиль. Не демонстрировать persistence движениями.
7. Явно штатно остановить daemon в согласованный timeout. Safety shutdown допустим лишь при известной здоровой границе parser; результат сообщается по фактическим ответам. При неизвестной границе прекратить весь TX без LF/PING/STOP, дать firmware watchdog и не объявлять физическую остановку. Recovery — отдельный согласованный parser reset/DTR, новая session/identity, без auto ARM. Ошибка останавливает проверку, не запускает неизвестные команды повторно.
8. Сохранить digests, config, structured logs, Serial transcript, API responses и cleanup; проверить освобождение порта разрешённым способом. Stationary PASS не закрывает механические/оптические испытания и не разрешает следующие движения автоматически.

## Уровни доказательств

Локальные PTY/gRPC/sim tests — **SYNTHETIC**. Readback на Uno — STATIONARY только после фактического выполнения. Движения требуют отдельной координации с присутствующим оператором и оптической обратной связью. Прежняя прошивка и camera-split history не являются аппаратным тестом Mount Service.
