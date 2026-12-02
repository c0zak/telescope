# FOCUS: фактический wire/API/config contract

Сверено с [PROTOCOL.md](../../firmware/docs/PROTOCOL.md), [mount.proto](../../apps/mount-service/api/mount/v1/mount.proto), Config Mount/WASD и handoff владельцев. Это контракт реализации; контракты, local build/ABI/CLI и final tests/race/vet/cross-layer PASS; независимое review PASS. Всё SYNTHETIC, новая версия не прошивалась и на target не запускалась.

## Версии и CAPS

Согласованный комплект: firmware 1.1.0 / protocol 1, Mount Service и mountctl 1.1.0, WASD 0.2.0. Новое ПО явно поддерживает прежнюю firmware 1.0.0/proto1/focus0: FOCUS недоступен, RA/DEC сохраняются. Новая firmware сообщает fw 1.1.0, axes=RA,DEC,FOCUS, focus=1. Старые выпущенные binaries с новой firmware не поддерживаются; выбор основан на точной identity/protocol и actual CAPS, не предположении по имени USB.

## Additive protobuf

Существующий service `mount.v1.Mount` и Execute(Mutation) сохранены. Старые field IDs и enum values не перенумерованы.

| Добавление | Значение/назначение |
|---|---|
| Axis.FOCUS |3|
| Action.CLEAR_FOCUS_REFERENCE |24, explicit idle invalidate |
| AxisState fields 17–24 |energized, phase, position_referenced, ready, hold_mode, auto_off_delay_ms, settle_ms, max_finite_steps |
| AxisConfiguration fields 9–16 |явные set flags/value для hold/off/settle/max finite |
| AxisConfigurationView fields 11–15 |hold/source и observed off/settle/max finite |

Position/delta для FOCUS — signed int64 **электрические полушаги**; rate — halfstep mHz, acceleration — halfstep mHz/s. Названия protobuf `*_steps` сохраняются ради совместимости, но не означают RA/DEC STEP или миллиметры. Corr/PULSE для FOCUS нет. Существующие service epoch/client request/dedup/operation/UNKNOWN правила применяются без обхода.

## Lease, finite и остановки

FOCUS lease независима от RA/DEC. SET_RATE и FOCUS MOVE_RELATIVE/MOVE_TO требуют того же owner/token/generation; RATE/finite разных владельцев не смешиваются. Finite нельзя поставить в очередь при активном finite; WASD дополнительно отказывает finite при QE intent. Новое QE прерывает только собственный finite через подтверждённый STOP FOCUS; RATE допускается только при ещё действительном latest input/lease/generation. KeyUp до stop reply исключает RATE.

Default max finite 20 — абсолютный displacement MOVE и MOVE_TO, не величина абсолютной координаты. Preset 100 visible/disabled, пока operator-authorized config не поднял actual confirmed bound ≥100. Ни автоизменения bound, ни fake 45 мм limits нет. После finite DONE lease освобождается, если нет активного input. Focus loss/close/expiry отменяют собственные FOCUS operations; чужое владение/будущий Autofocus не отменяются.

| Действие | Scope |
|---|---|
| Space / STOP_MOUNT |RA/DEC, clear RA tracking intent; FOCUS не затрагивается |
| STOP_AXIS + FOCUS |Только FOCUS и его input quarantine |
| STOP_ALL |Все моторизированные каналы |
| EMERGENCY_STOP / DISARM |Все исполнительные каналы по общей safety policy |

Обычный STOP немедленно прекращает phase transitions; coils остаются под AUTO_OFF/HOLD policy. DISABLE/DISARM/ESTOP/fault/link loss принудительно дают LOW на всех четырёх FOCUS outputs.

## Reference и обмотки

`enabled` — logical permission, `energized` — физически выставленная фаза. ENABLE сам не energize. Новая принятая ненулевая motion восстанавливает последнюю фазу, ждёт 20 мс readiness, затем движется. Restore не меняет counter, но может неизмеримо сдвинуть ротор. Только соседний phase transition меняет counter на ±1; duplicate/query/нулевой displacement не energize и не продлевают idle timer.

SET_POSITION/ZERO в idle без lease устанавливает conditional software coordinate/reference. CLEAR_FOCUS_REFERENCE в idle без lease явно инвалидирует её после известного ручного вмешательства. MOVE_TO без reference отвергается. Reboot/link loss сбрасывает reference; normal auto-off сохраняет counter/reference, не обещая механического положения. Энкодера/Home/автопоиска упора нет.

## Конфигурация

Mount Config `focus` — DESIRED: max_rate_mhz=200000, acceleration_mhz_per_s=200000, hold_mode=AUTO_OFF, auto_off_delay_ms=500, settle_ms=20, max_finite_steps=20. Поле steps_per_degree=0 не является калибровкой; мм/угловой пересчёт FOCUS не используется. Примеры: [SIM](../../apps/mount-service/docs/config.simulated.json), [hardware template](../../apps/mount-service/docs/config.hardware.example.json). File не применяет настройки автоматически.

Изменение реальных параметров: явный DISARM → operator_authorized SET_AXIS_CONFIGURATION с нужными set flags → actual CONFIG GET FOCUS/readback. SET_POSITION/CLEAR_FOCUS_REFERENCE — отдельные явные действия, а не config authorization flag. Существующие low/high limits не подтверждаются file values.

WASD preferences: rate_focus_mhz=100000, precision_focus_rate_mhz=20000, invert_focus=false. Это host preferences, не actual max/acc/hold/bound. [JSON example](../../apps/wasd/docs/config.example.json) не сохраняет ARM/leases/reference/execution для replay. Client identities теперь имеют отдельный стабильный `/focus` lane вместе с `/ra`, `/dec`, `/control`, `/safety`; один persisted root/counter и lifetime instance lock сохранены.

## Wire и mountctl

Wire сохраняет общий синтаксис ENABLE/DISABLE/RATE/MOVE/MOVE_TO/STOP/ZERO/STATUS FOCUS; invalidation — `REFERENCE FOCUS CLEAR`. Настройки: `CONFIG GET FOCUS`, SET HOLD/OFF_DELAY/SETTLE/MAX_MOVE FOCUS. Точные bounded replies/ranges — только в PROTOCOL.md владельца firmware.

mountctl принимает focus в status/enable/disable/rate/move/move-to/position/zero/stop/lease. Для конечных FOCUS операций global --lease-token и --lease-generation обязательны. Invalidate: `reference clear focus`. `pulse focus` отвергается. Config: global --authorize-safety-config затем `config set focus --hold-mode AUTO_OFF|HOLD --off-delay-ms N --settle-ms N --max-finite-steps N`; maxrate/accel/limits flags сохранены. Все global flags до verb; единицы в receipts отличают HALF STEP от RA/DEC STEP.

## Резерв интеграций

Будущий REL_FOCUS_POSITION соответствует lease-owned MOVE_RELATIVE; ABS_FOCUS_POSITION — MOVE_TO только с действующей conditional reference; FOCUS_ABORT_MOTION — STOP_AXIS(FOCUS). Это mapping существующего typed executor, не реализованный INDI driver/Autofocus algorithm и не доказательство совместимости клиентов или механики.
