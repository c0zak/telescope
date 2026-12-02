# Mount Service: согласованные решения

Дата: 02.12.2026. Источник — пять подробных уточнений пользователя, переданных координатором текущей реализации, и дополнительный ответ «ДА»: StopAxis(RA) также очищает tracking intent. Ниже зафиксирована семантика, не выдуманные цитаты/имена generated RPC. Она внесена в [MOUNT_SERVICE.md](../../MOUNT_SERVICE.md). Это требования, не протокол выполненных тестов.

## D1. Idempotence всех API mutations

Требуются стабильный client instance ID, client_request_id и expected_service_instance UUID. UUID сервиса меняется после restart, stale expected UUID отвергается до исполнения. Один и тот же key/body в текущем epoch возвращает тот же operation ID и **его текущее состояние**, без нового Serial ID; changed body — conflict. Не повторять старую неизвестную mutation как новую после restart.

Memory bounded, active operations pinned; завершённые op/cache могут вытесняться, но retired ID даёт STALE, не переисполнение. Client ledger/high-watermark сохраняется до конца service epoch. Новый client регистрируется неявно в пределах capacity; переполнение не разрешает забыть старый ledger и зарегистрировать тот же ID "с нуля". DB/персистентные exactly-once гарантии между restart не вводятся. Это относится также к safety/config/lease mutations.

## D2. Manual lease и отложенные команды

Lease token/generation проверяется непосредственно перед Serial dispatch. Key-up/Release/expiry/соответствующий STOP инвалидируют generation раньше, чем могут исполниться queued keypress/SetRate/restore. Проверки лишь при входе RPC недостаточно. Дубликат старой mutation не создаёт новый Serial ID и не возобновляет ручное движение.

Нормальное Release/expiry: остановить manual motion, затем восстановить ранее активный RA tracking intent только если сессия здорова и intent не был отменён. DEC возвращается в idle. Это не recovery после link/fault/UNCERTAIN. Обычный клиентский выход не прекращает daemon/tracking, heartbeat принадлежит daemon.

## D3. Tracking intent и Start/Stop

Intent отдельно от фактической base/rate. StartTracking требует valid session/no fault, **явно выполненный ARM**, отсутствие RA finite/manual lease на RA. Автоматический ENABLE RA допустим с ожиданием settle и последующим RATEconfigured; автоматический ARM запрещён. DEC для guide готовится отдельно, неподготовленная DEC — NOT_READY. Accepted target не равен достигнутой rate при acceleration.

Live-настройка configured rate реализуется typed SET_TRACKING_RATE enum, не отдельным RPC: при активном tracking без manual применяется guardedRATE; при manualpause меняется только target восстановления; без autoARM/autofilewrite. StopTracking выполняет STOP только RA, отменяет RA correction/intent, сохраняет RA ENABLE и не останавливает DEC/будущие каналы. Intent очищается также StopAxis(RA), StopMount, StopAll, ESTOP, DISARM, link loss, MCU reset, service restart и UNCERTAIN. **StopAxis(DEC) не очищает RA intent.** StopAxis(RA) включён по дополнительному явному ответу пользователя; нельзя восстанавливать tracking после него через старый release/expiry callback.

## D4. Timeout/UNCERTAIN/parser boundary

Client RPC timeout/cancel не создаёт UNCERTAIN сам по себе, если сервер продолжает достоверно отслеживать операцию. Serial timeout/partial I/O и потеря результата — отдельные случаи; новый MOVE ID для повторения неизвестного движения запрещён.

Если parser boundary UNKNOWN, остановить **весь TX**, включая PING/STOP/ESTOP; не дописыватьLF. Ожидать firmware watchdog и не объявлять физическую остановку подтверждённой. Recovery — гарантированный MCU-parser reset/DTR, новая Serial session, HELLO/INFO identity/STATUS; без autoARM/tracking/опасной конфигурации. Диагностические/safety команды допустимы только при известных границах и соблюдении admission window.

## D5. Configuration knowledge

DESIRED/CONFIRMED/UNKNOWN учитываются per SessionEpoch. Доступные факты читаются CONFIG GET/STATUS; desired file не подставляется как фактическое состояние. Полные software-limit bounds не читаются из firmware: подтвердить их можно только успешным SET самих low/high bounds в той же SessionEpoch. Один limits flag не подтверждает low/high. Успешный SET означает полный требуемый protocol response, не ACK без ожидаемого DONE. После reset/reconnect прежние подтверждения UNKNOWN. Опасные настройки не применяются автоматически без операторской авторизации. Реализованный explicitintent field `operator_authorized` не является authentication; он входит в idempotency body.

## Границы реализации

Typed Go gRPC API через приватный Unix socket, headless daemon на jumper Ubuntu 24.04 amd64, pure-Go CGO 0 target binaries. Локально — только нужные protoc/plugins; на target не нужны Go/protoc/компиляторы/новые runtime-пакеты. No TCP/remote auth/DB/WASD GUI/INDI driver/camera changes/firmware changes. Original RPC names — логические предложения; компактный generated Execute enum допустим без потери семантики. Config format и CLI фиксируются по реализованному контракту владельца кода, не угадываются этим документом.

## Ночное ограничение оператора

Пользователь отключает Arduino/камеру и просит продолжать реализацию/тесты на синтетике. Сейчас запрещены hardware checks/Serial/reset/deploy и новые target-действия. Аппаратные тесты — только после его возвращения и явного подтверждения; никакого запуска по одному расписанию/часам. Задача software не приостановлена. Historical readonly target inventory не выдаётся за свежую физическую проверку. Утренний stationary/noARM план: [JUMPER_RUNBOOK.md](../../apps/mount-service/docs/JUMPER_RUNBOOK.md).
