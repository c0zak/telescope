# Будущий INDI-адаптер: карта операций

Это концептуальное соответствие [исходного требования§15](../../../MOUNT_SERVICE.md) typed API Mount Service. INDI driver не реализован; PHD2/KStars/Ekos compatibility не проверена. Имена публичных RPC/actions сверяются с generated schema; логические операции не требуют отдельных одноимённых RPC.

| INDI property из требования | Логическая операция сервиса | Семантика/ограничение |
|---|---|---|
| TELESCOPE_MOTION_NS | Manual lease DEC + SET_RATE/STOP_AXIS/RELEASE_LEASE | Token/generation проверяется перед Serial; после release/expiry DEC idle. North/South требуют калиброванного соответствия DIR |
| TELESCOPE_MOTION_WE | Manual lease RA + SET_RATE/STOP_AXIS/RELEASE_LEASE | PriorRAtracking intent может быть suspended; только normal healthy release восстанавливает его. StopAxis(RA) отменяет intent, поэтому это не эквивалент нормального release с восстановлением |
| TELESCOPE_SLEW_RATE | Rate в STEP mHz и limits/acceleration из конфигурации | Общие коэффициенты в сервисе предварительные; клиент не дублирует их и не повышает лимиты автоматически |
| TELESCOPE_ABORT_MOTION | STOP_MOUNT/STOP_ALL либо EMERGENCY_STOP по нужной семантике | OrdinarySTOP сохраняет holding; ESTOP disable/fault. Все очищают tracking intent, не восстанавливают его автоматически |
| TELESCOPE_TRACK_STATE | START_TRACKING / STOP_TRACKING | Startтолько explicitARM/no fault/no RA finite/lease; StopтолькоRA/correction/intent, RAEN сохраняется, DECне затрагивается |
| TELESCOPE_TRACK_RATE | SET_TRACKING_RATE (`Execute`, rate_mhz), START_TRACKING/STOP_TRACKING | Intent отдельно от actual rate; accepted target не равен достигнутой rate. SET_TRACKING_RATE изменяет runtime target, не ARM-ит и не пишетфайл; при manualpause новое значение используется после здорового normalrelease |
| TELESCOPE_TIMED_GUIDE_NS | PULSE_GUIDE DEC | DEC заранее enabled/settled, иначе NOT_READY; base0 допускает оба механических знака |
| TELESCOPE_TIMED_GUIDE_WE | PULSE_GUIDE RA | Временная поправка поверх текущей base, локальная expiry наMCU; нормальная 0.5guide поправка не реверсируетRA |

Числовой пример из требований:RA base139046mHz, correction±69523mHz; DEC0.5guide correction≈34762mHz по рабочим коэффициентам. Это расчёт, не оптическая калибровка. Duration передаётся MCUвms; sleep+restore наGo не используется. Квантование/NOT_READY/повторныйPULSE/BUSY/opposite-signDIRguard и ограничения последней прошивки сохраняются: [PROTOCOL](../../../firmware/docs/PROTOCOL.md).

Каждая изменяющая операция адаптера, включая lease/STOP, обязана иметь stable client ID/client_request_id/current expected service UUID. Дубликат возвращает тот же op/currentstate, не новую MCU-команду. Старый epoch/retiredkey не воспроизводится. Safety не ограничивается владельцем lease, но UNKNOWNparserboundary запрещает весь TX; нельзя считать сетевой/RPCAbort подтверждением физической остановки.

GoTo/астрономические координаты/парковка/plate solving/меридианный переворот/полярная настройка не реализованы. Software STEP positions не выдаются за энкодеры или небесные координаты.
