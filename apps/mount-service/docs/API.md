# Mount Service: логический API-контракт

Current host 1.3.0 profiles: Uno 1.0.0/UNO/focus0, Uno 1.1.0/UNO/focus1, Mega 1.3.0/MEGA2560/focus1. Mega 1.2.0/1.2.1 отвергаются BOOT guard до TX; INFO board до PING/CAPS до Ready. Protobuf/API unchanged, NTC/heaterflags 0. Host logical SIM/build PASS не подтверждают OC waveform и не закрывают unresolved cachedTelemetry; firmware current 0843 имеет27 functional calibrated-model PASS. [Current STATE](../../../artifacts/2026-12-03-mega-no-d42/STATE.md).

Нормативные решения: [MOUNT_SERVICE.md](../../../MOUNT_SERVICE.md), [decisions.md (FIRST)](../../../artifacts/2026-12-03-mega-cleanup/history.md). Текущая схема: [mount.proto](../api/mount/v1/mount.proto), generated Go: [mount.pb.go](../gen/mount/v1/mount.pb.go), [gRPC client/server](../gen/mount/v1/mount_grpc.pb.go). Пакет `mount.v1`, сервис `Mount`, Go import `mount-service/gen/mount/v1`. Логические действия реализуются через единый `Execute(Mutation)`, не отдельными одноимёнными RPC. Локальные tests/race/vet и native SYNTHETIC workflow PASS; [валидация (FIRST)](../../../artifacts/2026-12-03-mega-cleanup/history.md). Наличие generated файлов само по себе не подтверждает поведение сервиса. Raw Serial passthrough не предоставляется.

## Реальный RPC surface

| RPC | Запрос → ответ |
|---|---|
| GetInfo / GetCapabilities |Empty → InfoResponse|
| GetStatus |Empty → StatusResponse|
| GetAxisStatus |AxisRequest → AxisState|
| GetConfiguration |Empty → Configuration|
| Execute |Mutation → Operation|
| GetOperation / WaitOperation |OperationRequest → Operation|
| SubscribeTelemetry / SubscribeEvents |SubscribeRequest → stream Event|

Mutation actions: ARM/DISARM, ENABLE_AXIS/DISABLE_AXIS, SET_RATE, MOVE_RELATIVE/MOVE_TO, PULSE_GUIDE, STOP_AXIS/STOP_MOUNT/STOP_ALL/EMERGENCY_STOP, SET_POSITION/CLEAR_FAULT/CLEAR_FOCUS_REFERENCE, SET_AXIS_CONFIGURATION/SET_HEARTBEAT/SET_TELEMETRY, START_TRACKING/STOP_TRACKING/SET_TRACKING_RATE, ACQUIRE_LEASE/RENEW_LEASE/RELEASE_LEASE. `GetTrackingState` — логическое чтение `GetStatus().tracking`, не дополнительный RPC. Lease/body fields и flags axis_configuration проверяются по schema, не raw строкам firmware. Mutation `operator_authorized` (field 15) — явное подтверждение намерения применить configuration changes, а не authentication mechanism; оно входит в body hash и должно сохраняться при retry.

## Units и модели

RA/DEC position/delta — signed int64 STEP, rate/correction — STEP mHz. FOCUS position/delta — signed int64 electrical halfsteps, rate — halfstep mHz, acceleration — halfstep mHz/s; FOCUS PULSE/correction не поддерживается. Duration — ms. DIR HIGH — положительное механическое направление. Коэффициенты EQ3 предварительные и хранятся централизованно, не дублируются клиентами. Позиции не являются encoder feedback, assigned rate не является измеренной физической скоростью.

Read-only queries сообщают текущий service instance UUID, MCU session/identity/CAPS/status, timestamps/staleness, состояние tracking intent/leases/операций и знания конфигурации. Subscribers bounded; медленный подписчик не блокирует heartbeat/Serial. FOCUS доступен только при actual CAPS focus=1; прежняя firmware focus0 возвращает отсутствие возможности. Heaters/AUX недоступны, без фиктивного успеха.

## Envelope и operation identity

Все mutations, включая safety/config/manual lease, требуют:

| Идентификатор | Смысл |
|---|---|
| `client_instance_id` | Один и тот же логический экземпляр клиента между его RPC/retry |
| `client_request_id` (uint64) | Монотонный request ID этого клиента в service epoch |
| `expected_service_instance_id` (UUID) | Явное ожидание текущего экземпляра daemon, чтобы старый запрос не превратился в новый после restart |

Read-only query позволяет узнать текущий service UUID. Его несовпадение отвергает mutation до Serial. Same accepted client/request/body возвращает **тот же op ID/текущий op state** и не выделяет новый Serial ID. Changed body — conflict. Cache bounded, active pinned, retired IDs STALE; client high-watermark не теряется при eviction op/cache. Capacity exhaustion не делает старый client ID "новым". Restart меняет epoch; durable exactly-once не обещается, DB нет.

ACK означает допуск MCU, ACK RUNNING допускает следующий serial request при продолжающейся finite operation. Обычный ACK не завершает ожидание DONE/STATUS/ERR. OperationState: PENDING/RUNNING/COMPLETED/CANCELLED/FAILED/UNKNOWN. Operation содержит service_instance_id/id/client_instance_id/client_request_id, action/axis, error_code/message, wire_session/wire_request и timestamps. OperationRequest передаёт service_instance_id+operation_id, чтобы не смешать историю разных daemon epochs. Get/Wait/подписки возвращают фактическое отслеженное состояние, не расчётный успех. Operation ID или service receipt сами по себе не доказывают MCU admission/завершение. COMPLETED относится к конкретному action: service-only изменение intent/lease не является физическим движением; START_TRACKING с принятым RATE не означает target_rate_reached. Client RPC timeout/cancel не является Stop или доказательством UNCERTAIN у отслеживаемой операции. Повторяется исходный API-key либо читается op ID; не создаётся новый motion request ради потерянного результата.

## Tracking

SET_TRACKING_RATE (Action 23, rate_mhz) меняет runtime configured tracking rate без записи файла/autoARM. Если tracking активно и RA не под manual lease, RATE применяется после guard; при manual pause обновляется только target для будущего восстановления. При отсутствии intent одна настройка rate не включает tracking.

StartTracking: valid session, no fault, explicit ARM, RA без finite/manual lease. Допустим автоматический ENABLE RA→settle→configured RATE; autoARM запрещён. Accepted target виден отдельно от actual rate, которая может ещё ramp-иться. DEC для guide отдельно должна быть ready; иначе NOT_READY.

StopTracking: STOP RA, clear RA correction/intent, RA ENABLE сохраняется, DEC/будущие каналы не затрагиваются. Intent отдельно от текущей RA frequency.

| Событие | RA tracking intent |
|---|---|
| Manual takeover | Сохраняется как suspended prior intent |
| Нормальный release/expiry | Восстановить только healthy/uncancelled prior intent после manual stop; DEC idle |
| StopTracking/StopAxis(RA)/StopMount/StopAll/ESTOP/DISARM | Очистить, queued restore недопустим |
| Link loss/MCU reset/service restart/UNCERTAIN | Очистить, auto-recovery tracking запрещён |
| StopAxis(DEC) | RA intent не очищает |

Lease token/generation инвалидируется на key-up/release/expiry/соответствующем STOP **до Serial dispatch**; stale queued rate/keypress/restore отбрасываются. Lease-generation проверяется у отправки, не только при принятии RPC. Safety не ограничивается владельцем lease, но по-прежнему требует актуальный mutation envelope и известный Serial boundary/window.

## Неопределённость и восстановление

Отличать client timeout, initial Serial response timeout, ожидание finite completion, partial write и неизвестный parser boundary. При boundary UNKNOWN — никакого TX, даже PING/STOP/ESTOP, и никакого "добавитьLF". Watchdog firmware остаётся защитой без заявления подтверждённой физической остановки. Recovery требует гарантированного MCU-parser reset/DTR и нового session/identity/readback; не autoARM/track/fault-clear/dangerous-config. Уже известные async ответы не превращаются в ответ "следующей строки" без session/request matching.

## Configuration knowledge

| Вид знания | Основание |
|---|---|
| DESIRED | Локальный intent/config, ещё не подтверждённый MCU |
| CONFIRMED | Фактический GET/STATUS либо полный успешный SET в текущей SessionEpoch для полей без readback |
| UNKNOWN (`SOURCE_UNKNOWN`) | Нет актуального подтверждения, reset/reconnect/stale state |

Полные low/high limits firmware не возвращает; flag limits=1 не подтверждает bounds. Они CONFIRMED только от успешного SET этой session. Новый SessionEpoch инвалидирует старое знание; desired file не заполняет UNKNOWN фактическими числами. Опасные настройки требуют операторской авторизации, не автоматического replay из файла.

## Ошибки registry по текущему коду

- FailedPrecondition/SERVICE_INSTANCE_CHANGED: expected service UUID не совпадает.
- InvalidArgument: отсутствует stable client ID/ненулевой request ID либо неподдерживаемые unknown protobuf fields.
- AlreadyExists/ID_CONFLICT: тот же ключ с другим body.
- OutOfRange/STALE: retired/out-of-order ID не выполняется заново.
- ResourceExhausted: client ledger capacity либо operation capacity, pinned активными операциями; старые client ledger не вытесняются.
- GetOperation NotFound: op уже не удерживается, но её retired mutation key всё равно STALE.

Эта таблица сверена с implementation Registry, а не утверждает пройденные тесты всей системы. Events bounded/latest, sequence gap требует GetStatus/GetOperation resync и не является подтверждением выполнения пропущенной операции.

## Текущее состояние реализации

Реализация, генерация, локальные tests/race/vet и standalone synthetic daemon/CLI workflow PASS. Точные доказательства и ограничения — в validation.md и serial.md артефактов. Этот исходный программный результат относится к RA/DEC release. Позднее его stationary smoke сохранён отдельно; FOCUS cross-layer/physical статус — только в текущих FOCUS artifacts, аппаратных FOCUS действий нет.

## Ограничения safety fallback и моделей

При исчерпании queue/registry valid current-epoch safety request может получить RESOURCE_EXHAUSTED без принятой idempotent operation. Отдельный ограниченный coalesced ESTOP latch — системная fail-closed реакция; она не превращает отклонённый запрос в успешный receipt. Wrong-epoch/conflicting/stale запрос не запускает этот fallback. Если emergency send не подтверждён, adapter закрывается, PING прекращается, состояние остаётся неопределённым; для этого failed safety latch нужен restart daemon.

Обычный partial-write recovery отдельно требует гарантированного parser reset и новой session, без auto ARM. Simulator STATUS мгновенный и не доказывает физическую ramp. Тест accepted target против reported rate использует controlled fake; software proof не является измерением движения.

## FOCUS: additive fields и safety scope

Axis.FOCUS=3, Action.CLEAR_FOCUS_REFERENCE=24; старые значения сохранены. AxisState17–24 передают energized/phase/reference/ready/hold/off/settle/max finite. AxisConfiguration9–16 — explicit setter flags/value, ConfigurationView11–15 — actual/provenance. Существующий Execute сохраняет единый idempotency boundary.

FOCUS конечные MOVE/MOVE_TO, как RATE, требуют независимый FOCUS lease/token/generation и actual confirmed bound(default20). MOVE_TO требует position reference. SET_POSITION и CLEAR_FOCUS_REFERENCE — explicit idle/no-lease actions. STOP_MOUNT не останавливает FOCUS; STOP_AXIS(FOCUS) не затрагивает RA tracking; STOP_ALL/ESTOP/DISARM имеют общий scope. Полная [таблица wire/API/config (FIRST)](../../../artifacts/2026-12-03-mega-cleanup/history.md) — без физических claims.
