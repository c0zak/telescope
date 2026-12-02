# Mount Service — независимое ревью

Вера Рубин,02.12.2026. **PASS — независимое ревью кода и локальные SYNTHETIC/PTY/gRPC/native проверки. Все обязательные findings ниже закрыты; исторические OPEN/PENDING относятся к моменту обнаружения.** Область: только локальный код/документы/сохранённые результаты, запись только этого файла. Reviewer не запускает SSH/TTY/hardware/deploy/install либо повторные broad tests. Физические испытания Mount Service не выполнялись; историческая проверка firmware не является проверкой Mount Service.

Прочитаны AGENTS.md, MOUNT_SERVICE.md (FULLMOUNT_SERVICE.md отсутствует), decisions.md, API.md, registry/controller/actions/background/views, service listener/server/main, serial actor/codec/TTY и CLI client identity/envelope. Реализация ещё меняется владельцами; незавершённые scaffolds не объявляются финальными дефектами.

## Обязательные находки, переданные владельцам немедленно

1. **Firmware ERR ошибочно становится успешной операцией.** `internal/serial/adapter.go`, `serve.finish`: ERR/CANCELLED превращался в Reply.EventError, но outcome.err оставался nil. Controller мог вернуть COMPLETED для отклонённого PULSE/CONFIG. Требуется typed explicit rejection (обычный ERR не UNCERTAIN) и реальный adapter regression; Kepler исправляет, Cassini добавил shared RejectedError propagation. Пока финальные проверки не просмотрены — OPEN.
2. **RPC cancel между wire write и ACK теряет отслеживание уже выполняющейся операции.** `internal/control/controller.go`, `send`, и `internal/serial/adapter.go`, `Send`: первый wireCtx связан с RPC до ответа, Send возвращает ctx.Canceled после уже отправленного MOVE; controller получает CANCELLED без wire identity, actor продолжает MCU-операцию. Требуется чёткий lifetime handoff на first-byte dispatch, после которого ожидание/registry живёт под daemon context независимо от RPC. Нужен actual adapter fake-transport regression с cancel до ACK, не только fake Adapter. Передано Cassini/Kepler — OPEN.
3. **Key-up/Release откладывает инвалидирование lease до I/O worker.** `internal/control/controller.go`, Execute исключает RELEASE_LEASE из раннего revoke, `actions.go` revoke только внутри run. Если urgent worker занят прежним запросом, queued manual RATE может уйти уже после принятого Release. Требуется синхронный validate-owner/token/generation и revoke до queue без I/O; сохранить intent для нормального восстановления. Invalid чужой Release не должен инвалидировать lease. Нужен regression с blocked urgentworker — OPEN.
4. **Успешные software limits остаются UNKNOWN из-за разных source tags.** `control/views.go` принимал CONFIRMED, serial adapter писал CONFIRMED_SETTER. Cassini исправил чтение source; source delta просмотрен, final regression pending.
5. **Timing validation опирается на desired watchdog вместо actual readback.** `config.Validate` может разрешить desired10000/requestTimeout5000, но firmware после reset реально1000, настройки автоматически не отправляются. Adapter handshake пока не отвергает несовместимый actual budget. Требуется проверка фактического heartbeat после CONFIG GET/SET перед movement-ready. Default500/200/1000 сам по себе совместим. Передано Kepler — OPEN.

6. **AcquireLease commit не атомарен с generation check.** `control/actions.go` проверял current после wire STOP, затем отпускал lock и без повторной проверки создавал новый lease/generation. STOP/UNCERTAIN между этими шагами позволял stale acquire создать lease после revoke. Требуется CAS-style gen/global check внутри commit lock. Передано Cassini — OPEN.

7. **Safety obligation теряется при overflow публичной urgent queue.** Execute STOP_RA сначала удаляет lease/revokes generation, затем может вернуть QUEUE_FULL. Если очередь заполнена DEC-only jobs, RA STOP не гарантирован, удалённая lease больше не истечёт, ранее отправленный RA RATE может продолжаться при daemon PING. Требуется coalesced stop obligation или явный fail-closed путь, сохраняющий bounded реакцию, а не только FAILED receipt. Передано Cassini — OPEN.

Неблокирующие замечания: stream after-sequence из предыдущего epoch после низкого fresh snapshot может подавлять live events до старого high sequence; требуется reset cursor/documented resync. Structured audit lifecycle/command/config logging пока незавершён владельцем и будет проверен перед freeze.

## Предварительно подтверждённые решения

Registry хранит client high-watermark до конца service epoch, ограничивает регистрацию клиентов вместо eviction, pinned active records, deterministic full mutation hash, current operation clone на exact retry, changed body conflict и retired STALE. Expected service UUID отвергается до исполнения/нового Serial ID. CLI persistent0600 state/0700 parent, separate flock inode, fsync+atomic rename; explicit retry сохраняет старый epoch и body, auto-retry не читает новый epoch.

Serial actor: fixed command95/reply255 limits, strict decimal/field parsing, central writer, known-frame retry с тем же ID/body, bounded queues/events/trace, initial HELLO→INFO до PING, explicit confirmed firmware/path, mandatory DTR reset+fresh exact BOOT before recovery. Partial write не дописывается LF и покидает actor loop до нового reset, noautoARM/tracking/dangerous-config. Эти решения не заменяют проверки перечисленных ошибок.

Private Unix socket с owned0700 parent/0600 endpoint, flock/O_NOFOLLOW lock, отказ заменить active/foreign socket; TCP/raw Serial passthrough/root helper отсутствуют. Daemon запрещает root. Slow stream latest-only buffer не блокирует actor, server.Stop не ждёт бесконечного GracefulStop. Simulator явно отдельный in-process режим, не fallback на реальный порт.

Финальный verdict, полные источники synthetic tests/race/vet/binaries и ограничения будут добавлены после owner readiness. Числа/статусы незавершённых прогонов не угадываются.


## Повторное чтение source deltas

Все7 перечисленных находок сейчас **SOURCE CLOSED, TEST EVIDENCE PENDING**:

- Serial finish возвращает typed RejectedError для ERR/CANCELLED; Controller сохраняет firmware code вместо success. Send после queue reservation ожидает actor outcome без select RPC.Done, actor проверяет caller ctx перед первым байтом, frame completion живёт под actor deadline. RPC остаётся отдельным ожиданием Execute. После first-byte cancel результат/terminal не теряется.
- Public urgent job резервирует queue slot до изменения metadata. Worker ожидает gate; только после reserve API синхронно проверяет release token/owner/generation и revoke либо выполняет safety revoke. При overflow metadata не меняются, lease/expiry obligation сохраняется. Admitted safety cleanup живёт под daemon context независимо от RPC cancellation.
- Acquire commit повторно проверяет gen/global/link/ARM/fault под тем же lock, где создаёт новую lease. Stale commit не заменяет revoke новой generation.
- Bounds reader принимает CONFIRMED_SETTER; actor validTiming сверяет actual STATUS heartbeat с effective timeout+interval+margin и проверяет SETHeartbeat до отправки. Startup достигает READY только после этих readbacks.
- Audit events уходят в bounded128 channel без блокировки; overflow считается. Stream after cursor из предыдущего большого epoch сбрасывается по fresh snapshot. CLI/client source дополнительно полностью прочитан; новых обязательных дефектов не найдено.

Source review не заменяет воспроизведение новых interleavings. Владельцам передан запрос на focused regressions earlyRelease с blocked urgentworker, urgentqueue overflow с сохранением expiry и Acquire commit после Stop; Serial owner должен покрыть explicit ERR/NOT_READY, after-first-byte cancel и actual timing rejection. Final PASS ожидает их сохранённые результаты и общие checks.


## Дополнительные focused concurrency findings

8. SET_RATE success callback после concurrent clearAll мог безусловно вернуть registry.State=RUNNING и добавить active, хотя clearAll уже пометил UNKNOWN/сменил generation/global. Проверка только stopConfirmed не покрывает loss/UNCERTAIN. Передано Cassini: commit guard current generation/global + не перезаписывать terminal/UNKNOWN.
9. Late старый Release/expiry STOP без generation guard может остановить новую lease после нового Acquire; restore guard уже существует, но cleanup STOP тоже требует generation-aware policy либо stop obligation, блокирующей новый acquire до cleanup. Передано Cassini для проверки точного interleaving.

Пересмотр overflow fallback: current safety.go использует отдельный coalesced ESTOP latch, priority urgentworker и bounded Send; при ошибке закрывает adapter и прекращает PING с явным STOP_UNCONFIRMED. ready блокируется safetyFault до explicit recovery. Serial отдельно резервирует safetyQueue4 и может вытеснять обычный actor job. Поэтому старое ignored directESTOP Senderr больше не оставляет RATE+PING бесконечно. Внешний physical STOP не подтверждается без ответа; watchdog fallback не выдаётся за измерение. Требуется final saturation regression, не новая аппаратная проверка.


Повторно прочитаны и последние fixes8/9: `uncertainEpoch` и terminal-state guards до late active insertion, conditional registry RUNNING update; per-axis stopObligations блокируют новый Acquire/конфликтующее движение до подтверждения соответствующего STOP, поэтому старый cleanup не пересекается с новой lease. Acquire CAS проверяет generation/global/здоровье под commit lock. Source CLOSED; focused acceptance evidence ожидается.


10. **Linux read error может аварийно завершить daemon.** `serial/tty_linux.go` возвращал syscall.Read n=-1 при EIO/EBADF; `serial/adapter.go/readFrames` делал buf[:n] до проверки err. Это реальный disconnect error path, не только произвольный fake. Подтверждено чтением установленного Go syscall wrapper (n=int(r0), errno сохраняется). Передано Kepler: normalize low-level read count и validate count до slice, focused injectednegative/oversized count regressions.
11. **Lease deadman зависит от wall clock.** Координатор нашёл, reviewer подтвердил UnixNano comparisons/time.Unix deadline в expiry/lease/SET_RATE. При переводе часов назад lease могла жить дольше при продолжающемся heartbeat. Требуется private time.Time с monotonic component для всех validation/expiry/renew/context deadline; protobuf Unix timestamp остаётся display-only. Owner Cassini исправляет, изменение часов машины для теста не требуется и не разрешено.


Negative-read guard/normalize source и genuine Linux PTYdisconnect regression повторно прочитаны; root monotonic-lease fix повторно сверён: все authority comparisons используют private time.Time, UnixNano — только display. Эти source findings закрыты.

Прочитаны первые сохранённые focused evidence: [production serial/gRPC integration attempt](raw/validation-critical-integration.log) действительно подтвердил real actor cancel-beforeACK, explicit ERR_NOT_READY/CANCELLED, blocked-urgent Release и late restore. Его aggregate EXIT1 не скрывается: capacity fixture считал легитимный новый ARM→STATUS readback лишним wire action. Исправленный baseline дал [capacity+overflow PASS](raw/validation-fixed-findings.log), EXIT0. Старый expected FAILED для overflow также исправлен: пока STOP не подтверждён корректен UNKNOWN, не преждевременный success/failure physical claim.

Отдельный actual core defect, найденный Halley: disconnect раньше первого50ms expiry tick мог сохранять tracking intent из-за незаполненной link history. Source fix просмотрен: Start инициализирует history snapshot, onEvent немедленно проверяет смену link/session; [все8 safety/link subcases PASS](raw/validation-disconnect-fixed.log), включая immediate disconnect. Предыдущие mixed failing attempts остаются provenance, не выдаются за итоговые passed runs.


## Проверенные финальные evidence (часть gate)

Лично прочитаны [serial checks manifest](raw/serial-checks.json), native/race/vet/fuzz raw. Все8 manifest source/test SHA256 независимо совпали с текущими файлами.18native cases PASS, включая actual owned PTY raw/exclusive/termios restore/disconnect, written-frame cancellation и invalid read counts; scoped race/vet PASS, bounded parser fuzz208966inputs за3s PASS. Это local synthetic/PTY, не Arduino.

[Full-cache safety regression](raw/validation-full-cache-safety.log) PASS EXIT0 подтверждает real-controller policy при pinned operation capacity и ранее активном manual RATE: valid EmergencyStop приводит к глобальному fail-closed ESTOP latch даже при отказе registry; receipt не выдаёт ложное successful operation admission. Это системная реакция на exhaustion, отдельная от normally admitted idempotent mutation.

[Полный ./... race](raw/validation-final-race.log) EXIT0 и [vet](raw/validation-final-vet.log) EXIT0 лично прочитаны. Первый regular full-test EXIT1 сохранён; его два fixture failures классифицированы владельцем, corrected final evidence ожидается. Не называем старый failed log пройденным.

Независимый SHA256 текущих binaries совпал с [static portable audit](binaries.md): mount-service `6710993064a0430c623a9e3ecd0f84eb539465b7b3fa9aa8147196e39b25ee68`,15905303bytes; mountctl `f12a5c4653113fb892de95ec9a50465f2b7f6cdbbddef0852d8b5d3f00330662`,15499016bytes. Manifest подтверждает Linux/amd64v1,Go1.24.4,CGO0,без PT_INTERP/DT_NEEDED/GLIBC symbol requirements. Это static local portability audit, не target запуск.


## Финальное независимое заключение — PASS (SOFTWARE / SYNTHETIC ONLY)

Все обязательные source findings закрыты и повторно прочитаны. Финальные сохранённые результаты проверены лично, без повторного запуска тестов:

| Проверка | Источник | Результат |
|---|---|---|
| Полный regular Go suite | [validation-final-tests.log](raw/validation-final-tests.log) | EXIT0 |
| Полный Go race suite | [validation-final-race.log](raw/validation-final-race.log) | EXIT0 |
| Полный go vet | [validation-final-vet.log](raw/validation-final-vet.log) | EXIT0 |
| Serial18native + race/vet + parser fuzz | [serial-checks.json](raw/serial-checks.json) и linked raw | PASS; все manifest hashes совпали current |
| Real production adapter → gRPC cancel-beforeACK / explicit ERR / CANCELLED | production adapter integration в final suite | PASS |
| Queue/cache exhaustion, blocked urgent Release, stale restore, safety/link clear | scoped preserved raw + final suite | PASS |
| Настоящие native daemon + mountctl | [workflow script](raw/validation-native-workflow.py), [log](raw/validation-native-workflow.log), [полные54events](raw/validation-native-events.jsonl) | PASS/EXIT0,2.412s |
| Static portable binaries | [binaries.md](binaries.md), runtime manifest | exact SHA совпали независимому local read |

Первый failed regular suite сохранён [отдельно](raw/validation-initial-full-tests.log), не превращён в passed run. Два последних fixture дефекта исправлены: короткий observing RPC мог выиграть fresh admission и сам отменить queued request; fake adapter нельзя «воскресить» после намеренного permanent close на failed safety. Исправленные fixtures разделяют normal parser-reset recovery и failed-safety restart policy. Это не скрывает реальный immediate-disconnect bug, для которого source correction и8subcase PASS приведены выше.

Native raw/script привязаны к указанным двум exact binaries, используют исключительно `--simulate` и приватные temporary Unix/state paths. Независимо проверены полные JSONL responses: initial noARM, explicit ARM/tracking, normal manual release restore, same PULSE key→тот же operation ID/Serial request25 без новой logical admission, changed body conflict, finite operation RUNNING→COMPLETED, tracking сохраняется после закрытия watch/client. Stable client ID и14автоматических requestIDs1..14 сохранены между отдельными CLI процессами; identity file0600. После restart новый service UUID, noARM/no tracking intent; retry старого epoch отклонён до receipt/dispatch. Оба daemon завершены SIGTERM exit0, sockets удалены. Симуляционный config фактически выполнен, аппаратный example проверен как unconfirmed/empty-port и отвергнут до открытия устройства.

Отдельно зафиксирована boundary политики overload: если mutation registry/urgent capacity исчерпаны, валидный safety request может инициировать системный coalesced ESTOP fail-closed latch с UNKNOWN/ResourceExhausted, а не нормальный successful operation receipt. При неподтверждённом safety stop adapter закрывается и PING прекращается; физическая остановка не утверждается. Обычная accepted mutation сохраняет exact-key/current-state dedup и retired STALE. Возобновление после permanent safety failure требует явного service restart/operator recovery, затем отдельного ARM; old intent/leases не восстанавливаются.

**Mount Service на jumper/Arduino не запускался и физически не испытывался.** Локальный SIM не доказывает physical motion/ramp, loss-of-steps detection, USB/DTR поведение конкретной Arduino или совместимость с PHD2/INDI driver. STATUS rate/position — условные controller values, не encoder feedback; CAPS hw_wdt0, heartbeat не аппаратный watchdog. Static CGO0 audit не является target runtime test. Камерная подсистема не входит в эту реализацию. Утренний hardware этап — только после возвращения и явного подтверждения оператора, с координацией и первоначальным stationary/noARM планом; часы сами по себе не дают разрешения.

Обязательных незакрытых blockers для завершённого ночного software/synthetic объёма нет. Review не является разрешением на unattended hardware deployment или движение.


Финальная consistency сверка после готовности владельцев: [validation.md](validation.md), implementation.md, serial.md, application/artifact README, API/CLI/requirements/runbook прочитаны по итоговым статусам. SYNTHETIC PASS и Mount hardware NOT PERFORMED согласованы; разные recovery policies и явное подтверждение вернувшегося оператора сохранены. В собственном review локальные ссылки существуют. Независимая сверка [final source/binary manifest](raw/validation-source-manifest.json):44/44файла совпали по размеру/SHA256 с текущим workspace; aggregate, заявленный владельцем, `93ab6ddcfde2efc6db92e7da29d29804ce822621b55d5b186ec340545f69e37a`. Финальный вердикт **PASS в software/synthetic scope**, незакрытых обязательных находок нет.
