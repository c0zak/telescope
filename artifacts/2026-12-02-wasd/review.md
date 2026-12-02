# WASD: независимое ревью

Вера Рубин,02.12.2026. **FINAL PASS — текущий frozen software/synthetic scope, qualified Ubuntu/X11 toolkit gate, exact binary ABI и CLI-only staging. Все исторические OPEN/PENDING ниже закрыты; main target GUI/physical movement не проверялись.** Scope: локальное чтение WASD.md, decisions.md, client/config/control source и сохранённых результатов; запись только этого файла. Reviewer не выполняет SSH, GUI, Serial либо hardware tests и не изменяет WASD/Mount Service/firmware source.

## Обязательные находки

1. **Pending ESTOP может быть заменён более слабым STOP_TRACKING.** `apps/wasd/internal/control/controller.go`, `SetTracking(false)`: безусловная запись `c.safety=STOP_TRACKING` обходит priority guard из stopLocked. Триггер: Estop→TrackingOff прежде, чем urgent worker забрал pending safety. Эффект: вместо ожидаемого ESTOP dispatch только STOP_RA. Передано Cassini/координатору немедленно. Требуется единый monotonic severity coalescer и targeted regression — OPEN.

## Предварительно просмотрено

Client использует существующие generated Mount v1 API и private owned Unix endpoint, не предоставляет raw Serial/TCP. Prepare выделяет persistent identity/request ID и сохраняет expected service epoch, Execute проверяет receipt identity. Read сверяет service UUID между Info/Status/Configuration. Startup Controller запускает только read/worker loops; публичные ARM/allow/tracking — явные действия, rate defaults — только preferences. Config не хранит ARM/lease/key state или аппаратные maximum/gearing; эти пределы должны приходить с confirmed service state.

В keyboard model RA/DEC desired вычисляются отдельно, противоположные клавиши нейтрализуют свою ось; normal neutral вызывает ReleaseLease, а не DISABLE. Left/Right Shift представлены отдельно. Down/repeat state и blocked-held keys отделены от logical pressed; inhibition очищает manual allow и требует нового разрешения, normal focus return не включает его.

Loop implementations ещё сохраняются владельцем: отсутствие незавершённых scaffold функций не объявлено финальным дефектом. Late Acquire cleanup, stale/lease renew, exact-key retry, independent-axis I/O и safety dispatch будут просмотрены по завершённым путям. Toolkit gate остаётся отдельным обязательным evidence: synthetic model tests не доказывают реальные KeyDown/KeyUp/focus/minimize/Alt-Tab/held-key/layout события Ubuntu окна. Физические движения монтировки не разрешены этим software gate.


2. **Freshness может истечь во время заблокированного Read без прекращения renewal.** `control/network.go/apply` вычисляет Trusted только при новом результате; inputActive/renew не проверяли monotonic age. Допустимая config RPCDeadline5000ms/StaleAfter1000ms позволяет продолжать renewal/новые команды после stale threshold, пока Read висит. Требуется независимая age-инвалидация по local receipt + controller sample age и focused blocked-Read regression — передано Cassini/root, OPEN.
3. **Задержанный Prepare может dispatch устаревший ENABLE/RATE после focus/keyUp/STOP.** `perform` выделял key через Prepare (identity flock может ждать), затем без generation/version check вызывал Execute. Caller проверял current до Prepare, а после только обработку результата. Требуется guard/cancellation до первого Execute, привязанный к current action/axis generation; уже admitted command отслеживается тем же key, late Acquire token освобождается. Передано Cassini/root, OPEN.

Source fix1 повторно прочитан: единый chooseSafetyLocked с severity ESTOP>DISARM>STOP_MOUNT>STOP_TRACKING, trackingOff использует его; отдельный safety loop не ждёт release/normal loop, Close учитывает pending/busy safety. Независимый11-case acceptance run существует; соответствующий deterministic ESTOP regression блокирует предыдущий STOP_MOUNT reply, затем проверяет ESTOP→TrackingOff и actual EMERGENCY_STOP RPC. Полный final gate пока не наступил.


Independent production-client/gRPC regressions воспроизвели findings2/3: [первый freshness/admission log](raw/validation-freshness-admission-first.log) EXIT1. Barrier стоит после actual Prepare, до Execute; focus revoke всё ещё пропускал ENABLE/SET_RATE. При blocked actual GetStatus и deadline5s/stale1s после1.2s manual allow/renew/newRate сохранялись. Это реальные воспроизведения, не объявленные passed runs.

4. **Concurrent same-client IDs могут обогнать друг друга.** Normal/release/safety/renew workers выделяют IDs одного persistent ClientID, но Execute идут параллельно. Mount HWM perClient отвергает ещё не исполненный lowerID, если higher ID соседней axis/renew пришёл раньше. Это может превратить обычный свежий input в STALE/fault и погасить обе оси. Передано владельцу для focused reorder assessment/admission ordering без блокировки safety; в отличие от намеренно устаревшего rate после release здесь generation остаётся current. Статус: source risk, воспроизведение ожидается.


## Повторное чтение backend fixes

Findings1–4 **SOURCE CLOSED**, focused evidence лично прочитано: [freshness/admission corrections](raw/validation-freshness-admission-fixed.log) EXIT0. Это four delayed ENABLE/RATE focus/keyup/stop subcases, blocked Read freshness expiry и forced HWM reorder (RA request6 /ra задержан, DEC renew7 /dec admitted, затем RA6 успешно без STALE).

Source: отдельный25ms freshness watchdog и прямые motion/renew freshness checks используют monotonic receipt age плюс timestamp контроллера; stale запрещает manual/renew и очищает allow. performGuarded проверяет актуальность до/после Prepare перед первым Execute, admitted operation reconciles тем же key. Четыре фиксированных persisted-root suffix identity domains /ra,/dec,/control,/safety и per-domain mutex сохраняют monotonic admission/lease ownership, safety не ждёт обычные RPC.

Renewal guard дополнительно отделён от rateVersion: Shift/speed/plus не инвалидируют действующий lease renewal. Первоначальное опасение false globalfault не записано как воспроизведённый дефект: current callback уже игнорировал errObsolete. Отдельный leaseGuard source просмотрен; Halley сообщил [focused shift/speed/plus PASS](raw/validation-renewal-speed.log), без утверждения предыдущего FAIL.

5. **Late RA cleanup после RA-only StopTracking может погасить DEC.** Удержать успешный RA Acquire reply после server admission, оставить DEC manual active; StopTracking отзывает только RA lease; late Acquire запускает Release уже отозванного RA token. urgentLoop считает ошибку устаревшей только при смене service epoch и делает global fault на expected revoked token, освобождая DEC. Передано Cassini/root для targeted assessment; нужна per-axis/generation/safety-obsolete cleanup policy. Source finding OPEN до результата владельца.

## Main UI early source review

Прочитаны `internal/ui/input.go`, window.go и cmd/wasd/main.go. Новых обязательных UIsource findings пока нет: explicit dialog suspension перед Show; modal close не разрешает manual; application-local scan codes вместо букв layout; один Space/Escape dispatcher на pad/buttons/checks/entries/sliders с подавлением стандартной Space активации; pad focus перед explicit Allow; no forced focus в repaint; close cleanup вне UI thread; monitor updates через fyne.Do с coalesced pending1; сохранение только client preferences после выхода. Startup только read/controller workers, не ARM/ENABLE/lease/rate.

[Toolkit gate](toolkit-gate.md) и toolkit-case-summary.json прочитаны:8core native Ubuntu/X11 cases подтверждены. JSON содержит также ninth modal case=false, а общий harness exit1 сохранён. Native modal close/restore и последующий WM_DELETE этим проходом NOT PERFORMED; main implementation обязан опираться на explicit dialog suspension, не на предполагаемый FocusLost. Не объявляем весь native harness PASS. Полные mainUI tests/native integration и freeze ещё ожидаются; физические движения не проверялись.


Finding5 **SOURCE CLOSED**: cleanup сохраняет исходные globalgeneration/axisversion; known FAILED/CANCELLED либо известный revoked/absent RPC rejection у superseded cleanup не создаёт global fault, unknown outcome по-прежнему fail-closed. Current source прочитан. [Первый focused late-RA-cleanup run](raw/validation-late-ra-cleanup-first.log) PASS: owner fix уже присутствовал до первого запуска, поэтому предыдущий FAIL не приписывается. Actual gRPC RA Acquire admitted reply held→StopTracking revokesRA→late oldtoken Release receives FAILED REJECTED, DEC остаётся на прежнем token/manual allow и продолжает renewal, без смены epoch. [Renew shift/speed/plus run](raw/validation-renewal-speed.log) также PASS; валидные RA/DEC tokens сохраняются.

Итог early completed-source assessment: все5 обязательных findings закрыты по текущему коду и focused evidence. Это **не финальный release verdict**: ещё нужны mainUI compile/tests, frozen-source общий tests/race/vet/native integration и binary/runtime audit. Mount Service/firmware сохраняются read-only; toolkit native GUI gate не является hardware-motion test.


## Последние bounded-scope исправления и freeze

Root review выявил обязательный WASD§4 gap: первоначально были только GET/poll, без telemetry/events subscriptions. Production Client теперь открывает оба существующих SubscribeTelemetry/SubscribeEvents RPC. Per-stream seq/epoch cursors независимы, fixed queue1 coalesces latest notices, metadata invalidations sticky, reconnect/error/gap немедленно inhibit manual/renew и требуют authoritative Read; healthy resync не включает manual автоматически. Контексты завершают readers, API/firmware не менялись.

Halley нашёл реальный lost-refresh-wake при ограничении20reads/s: обычный notice в первые50ms после Read терялся до fallback tick. Исправление deferred refresh лично просмотрено; [focused streams correction](raw/validation-streams-fixed.log) PASS, исходный [FAIL](raw/validation-streams-first.log) сохранён.

Reviewer нашёл возможное скрытие transient unsafe→healthy при latest coalescing: Status unsafe определялся слишком поздно consumer-ом, producer считал contiguous seq валидными. Source исправлен producer-side unsafeTransition до queue replacement: fault/link/stale/session/armed-down/enabled-down/missingAxis latch, normal initial disarmed/disabled не считается опасным переходом. [Actual production Watcher paused-consumer test](raw/validation-stream-transient.log) PASS: contiguous seq2fault→seq3healthy сохранил Invalid=true при healthy payload; active manual revoked/noRenew, без искусственного seqgap. Fix уже был перед первым тестом, предыдущий FAIL этому case не приписан. Обычные healthy interleavings в том же run сохранили реальные RA+DEC lease renewals и service tracking.

UI root finding safety controls внутриScroll закрыт: отдельный fixed top Border для ARM/DISARM/STOP/ESTOP, scrolling только body. Source regression проверяет неизменный видимый STOP при ScrollToBottom и доступность STOP/ESTOP, updated [PNG](toolkit-wasd-ui.png) лично осмотрен. UI owner также исправил ShiftUp после перехода pad→entry/button/check/slider: оба modifiers освобождаются и на других controls, movement Down оттуда не начинается. Final raw содержит8modifier subcases PASS.

**Current frozen module checks:** [tests](raw/validation-final-tests.log) EXIT0/12.278s; [race](raw/validation-final-race.log) EXIT0/13.486s; [vet](raw/validation-final-vet.log) EXIT0/0.319s лично прочитаны. Optional PNG test SKIP — не functional failure; существующий UI PNG указан отдельно. [Final source manifest](raw/validation-source-manifest.json)25/25файлов независимо совпали по size/SHA256, aggregate владельца `3a69a407752c0cfa5f468bf82885356054a583ed43f755bf7931475b4a3e28fe`. Pre-layout/pre-stream results сохранены как история, не текущий release proof.

Сохранность прежних компонентов проверена read-only: Mount Service frozen manifest44/44 exact; firmware source/harness manifest9/9 exact, ELF300485f350f643270fb61ff584a1006e05605d96aac492846a815da714d0e754 и HEX9cf5db01b695a947bfb0d0e3a545fe6462b8d8047455f8f86e1d58995a271506 не изменились. Никаких исключений для docs не понадобилось.

Software/source safety gate по указанному freeze — PASS; окончательная release identity/ABI/staging и document consistency ещё сверяются по готовности владельцев. Физических движений или аппаратного управления WASD это не доказывает.


## Финальное независимое заключение — PASS

Все обязательные source findings закрыты. Лично проверены текущие full tests/race/vet EXIT0,20acceptance (production generated gRPC client/controller→standalone Mount --simulate, оба stream RPC и обе обновляющиеся leases),7содержательных UI tests с8Shift subcases и fixed safety row. Optional screenshot-only case SKIP не подменён pass; существующий PNG отдельно осмотрен. Final module/source manifests совпали с workspace, старые failure/pre-* записи сохранены как история.

[Build identity](raw/build-final-identity.json), [ELF audit](raw/build-current-manifest.json) и [target CLI-stage raw](raw/target-stage-result.json) лично прочитаны:

| Поле | Подтверждённое значение |
|---|---|
| Binary | apps/wasd/bin/wasd,38019280bytes |
| SHA256 | `98938b116f8fa618cd9a8b4f2dc6e4b4a9c864f20c99972b2aeaf8abe0eca863` |
| Version / build | 0.1.0-dev,Go1.24.4,linux/amd64v1,x11,CGO1,dynamic |
| Production freeze | f366cb9dcd5ce4f84d04cbbf182f621ecd857234f9904368c6e3a0e3337c4f39 |
| ABI | maxGLIBC2.38; не static GUI; нет новых strong imports против проверенного camera baseline |
| Target staged file | /tmp/eq3-wasd-cli-stage-0ay1ut4i/wasd,exact same SHA |
| Target safe checks |15SONAMEs present,no missing;ldd/help/version exit0; DISPLAY variables removed only for these processes; private HOME/XDG files=[] |

Независимый local binary SHA совпал; все production build-source manifest entries совпали current. Target safe config указывает на заведомо отсутствующий Unix endpoint и не загружался приложением. CLI stages не открывали главное окно, Mount API, Serial или камеру. /tmp staging — временная копия, не постоянная установка/autostart. [Deployment](deployment.md) честно отличает исторический ABI baseline от свежего target loader/CLI preflight.

Native case mapping проверен отдельно: восемь успешных phase action intervals точно соответствуют исходным event counts8/40/10/8/13/15/31/10. Native autorepeat:1KeyDown+19TypedKey+1KeyUp; focus loss реально виден для Alt-Tab/minimize/text input. Исходный summary SHA совпал с [derived mapping](toolkit-required-case-mapping.json), failed ninth modal case/overall harness rc1 не изменён. Raw dialog_show sequence183 действительно manual_allow=false/desiredRA0/DEC0; это explicit suspension до Show, не native modal-close proof. Native modal close/restore и WM_DELETE NOT PERFORMED. Main dialog no-auto-enable подтверждён current local UI tests; toolkit proof относится к конкретному Ubuntu/KWin X11, не Wayland.

Final docs/source-status/link consistency просмотрены: application/artifact README, requirements/validation/deployment/toolkit mapping разделяют software/synthetic, real prototype events, target CLI staging и будущую физическую проверку. Проверенные локальные ссылки существуют. Предыдущий Mount stationary hardware PASS не выдаётся за WASD motion evidence. Mount44/44 и firmware9/9source/binary preservation checks выше остаются PASS.

**Незакрытых обязательных blockers для данного software release scope нет.** Итоговое главное окно WASD на target, реальное ручное управление монтировкой, движение/торможение, оптика и камера этим проектом ещё не испытывались. Позиции/rates — условные controller values, расчётная угловая скорость не encoder/image measurement. Этот review не даёт разрешения на движение или unattended hardware startup. Reviewer выполнял только локальные чтение/разбор evidence и запись этого отчёта, без SSH/GUI/Serial/новых тестов.
