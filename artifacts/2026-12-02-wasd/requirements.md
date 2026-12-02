# WASD: критерии приёмки

Источник: [WASD.md](../../WASD.md), [согласованные решения](decisions.md). Таблица — критерии. Реальный обязательный toolkit gate PASS в указанной среде, focused synthetic evidence отдельно; final synthetic acceptance/full tests/race/vet PASS, binary audit и target CLI-only staging PASS.

| ID | Критерий | Доказательство |
|---|---|---|
| W01 | Существующий generated Mount gRPC, без Serial/API/firmware изменений | Source/review + synthetic integration |
| W02 | Startup без ARM/ENABLE/motion; явный ARM и manual allow с readiness/settle | Client state-machine tests |
| W03 | W/S DEC, A/D RA; независимые axes/inversion/opposing keys | Unit + synthetic integration |
| W04 | Настоящие KeyDown/KeyUp без global hook; repeat не motion/new intent | Реальный Ubuntu event gate + unit |
| W05 | Left/Right Shift независимы, precision меняется во время движения | Real event + state-machine tests |
| W06 | ReleaseLease; late Acquire после release/focus loss освобождён без motion | Delayed RPC regressions |
| W07 | Release одной оси не останавливает другую; DEC не прерывает RA tracking | Synthetic service integration |
| W08 | STOP блокирует held keys до отпускания/нового press | Real event + synthetic tests |
| W09 | Focus/minimize/dialog/text input сбрасывают manual allow; focus return не restart | Реальное окно Ubuntu |
| W10 | Ограниченный in-flight RPC, последнее состояние, stop priority, stale replies invalid | Race/concurrency tests |
| W11 | UNKNOWN не fallback; stale telemetry останавливает новые motion/renewal, release по связи | State/timeout tests |
| W12 | Space StopMount clears intent; ESTOP без confirmation и независимо allow | Synthetic API + UI |
| W13 | Tracking restore только сервисом; обычный release не DISABLE; close не StopTracking | Integration tests |
| W14 | Скорости по actual config, не менять hardware max/acc; видимая preliminary conversion | Config/readback tests |
| W15 | Локальный config только preferences, без ARM/lease/pressed/execution restore | Persistence tests |
| W16 | UI status/ошибки/leases/позиции/rates/tracking/ENABLE, без видео/лишних panels | UI review |
| W17 | Build/test/race, exact binary identity и target runtime audit | Отдельные отчёты владельцев |
| W18 | Нет реальных движений; real GUI test отдельно от synthetic и hardware | Evidence provenance |
| W19 | Реальные SubscribeTelemetry + SubscribeEvents, bounded notices/resync; gap/epoch/error revoke, no auto allow | Production stream integration tests |

Уровни различаются: UNIT/SYNTHETIC, REAL UBUNTU GUI EVENTS, TARGET RUNTIME AUDIT и PHYSICAL MOVEMENT. Последний не разрешён и NOT PERFORMED. Toolkit gate выполнен на реальном Ubuntu/KWin X11: выбран Fyne2.8.3. Восемь обязательных native cases PASS; полный harness rc1 на дополнительном modal-close fixture. Native modal close/WM_DELETE не проверены. Final implementation/UI/race/vet/ABI outcomes не выводятся из prototype gate.

## Итог программной приёмки

На текущем frozen source full tests12.278с, full race13.486с, vet0.319с завершились EXIT0; [validation.md](validation.md), raw validation-final-{tests,race,vet}.log. 20 acceptance tests включают production WASD client/controller → настоящий private Unix Mount --simulate daemon, dual stream/renew interleaving и W19 gap/epoch/error/freshness. Config example проверен через Config.Load. Семь содержательных UI tests PASS; optional PNG test skip не означает отсутствие сохранённого владельцем PNG.

W01–W03/W05–W08/W10–W15/W19 подтверждены программно в указанном validation scope. W04/W09 и native-порции ввода — отдельный toolkit gate в конкретной Ubuntu/KWin X11 среде. W16 — local UI tests/owner PNG, не итоговый native target запуск. W17 final build/ABI и target CLI-only staging PASS, без main GUI startup. W18: PHYSICAL MOVEMENT NOT PERFORMED и не разрешено. Реальные Mount Service и firmware source остаются без изменений.
