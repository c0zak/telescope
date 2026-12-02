# Клиент Mount Service и конфигурация

**WASD metadata 0.2.2: noUI/client API change. Host1.2.1 defaultMegaSIM uses newelectricalprofile, rejects old1.2.0; D42 has no client/UI control field. Current final gates pending.** [Canonical mapping](../../../artifacts/2026-12-02-mega-pinmap/README.md). Только LOCAL/SYNTHETIC. Ранние Mega 1.2.0 profile/version statements ниже — история, не accepted current profile.

**Mega metadata 0.2.1:** UI/client API/config logic прежние; существующие five identity lanes и FOCUS semantics не меняются. Сервис1.2.0 поддерживает closed Mega 1.2 и legacy Uno 1.0/1.1; default --simulate выбирает Mega, не hardware. [Текущий board contract (FIRST)](../../../artifacts/2026-12-03-mega-cleanup/history.md). Новый local release gate PASS; старые validation ссылки ниже — история их версий.

Текущий source: [Config](../internal/config/config.go), [gRPC client](../internal/client/client.go), [identity](../internal/client/identity.go). Контракт сверён с frozen source; [final tests/race/vet и synthetic acceptance (FIRST)](../../../artifacts/2026-12-03-mega-cleanup/history.md) PASS. Это не аппаратная проверка движения.

## Только существующий API

Модуль импортирует generated `mount-service/gen/mount/v1` через локальный module replacement. Read получает GetInfo/GetStatus/GetConfiguration и проверяет совпадение service UUID. Mutation проходит Prepare: persistent root ID и монотонный request counter сохраняются до Execute, ожидаемый service epoch привязывается к запросу. Receipt проверяется по operation ID/epoch/client/request. Автоматический gRPC retry выключен. Потерянный результат не разрешает создать новый motion request и не означает физический STOP.

Socket — clean absolute Unix path; parent принадлежит пользователю и приватен 0700, socket — owned0600. Client identity хранится отдельно от preferences: private regular file0600 в owned0700 directory, no-symlink/single-link checks, flock и atomic rename/fsync счётчика. Identity не содержит ARM/lease/pressed state для восстановления управления. Один root ID образует ровно пять стабильных логических client ID с суффиксами `/ra`, `/dec`, `/focus`, `/control`, `/safety`. Axis Acquire/Rate/Renew/Release используют один owner своей оси; Обычные Prepare→Execute упорядочены внутри lane, safety не ждёт normal/renew lane. Для owned FOCUS Release отдельный bounded cleanup worker обходит удержанный ответ finite admission: более высокий request ID намеренно отменяет ещё не admitted нижний ID через STALE; уже admitted запрос остаётся deduplicated/tracked. Неизвестный результат не повторяется с новым ID. Общий persisted counter монотонен, пропуски между lane допустимы. Lifetime `.instance.lock` запрещает двум живым WASD процессам одновременно использовать один identity_file: вторая копия получает ошибку, первая продолжает работу. После restart root/counter сохраняются, исполнительские операции не восстанавливаются. Клиент не открывает Serial, не шлёт Arduino PING и не запускает/останавливает Mount Service.

## Telemetry и events

Production client использует существующие SubscribeTelemetry и SubscribeEvents. Два stream имеют независимые sequence/epoch cursors; один latest-notice slot ограничивает накопление и сохраняет sticky invalidation при замене сообщения. Gap, stream error/reconnect, смена epoch/session или небезопасное link state отзывают manual permission; последующее восстановление требует нового явного allow.

Уведомления запускают ограниченный authoritative Read статуса/конфигурации (не более20/с), periodic polling остаётся fallback. Старый обычный event sample не подменяет более новый authoritative snapshot. Subscription regressions и общий final test/race/vet pipeline PASS; прежние pre-streams и failed attempts сохранены отдельно как история.

## Пример preferences

[config.example.json](config.example.json) — частичный JSON поверх defaults. Заменить `1000` на свой UID, `/home/REPLACE_ME` на свой HOME; строковое расширение `$HOME`/`~` loader не выполняет. В примере явно выбран **synthetic** socket, но имя пути само по себе не доказывает симуляцию: смотреть `Info.Simulated`. Реальный service endpoint выбирается оператором явно; пример не разрешает аппаратное движение.

| Поля | Смысл и текущие defaults |
|---|---|
| socket / identity_file | API endpoint / отдельный persistent client ID и counter |
| invert_focus / rate_focus_mhz / precision_focus_rate_mhz |false /100000 /20000 halfstep mHz, independent client preferences |
| invert_ra / invert_dec | Независимая механическая инверсия, false |
| rate_ra_mhz / rate_dec_mhz | Предпочтительные скорости 100000/50000 STEP мГц |
| precision_factor / speed_step | Коэффициент precision0.2 / множитель регулировки1.25 |
| rpc_deadline_ms / poll_interval_ms |1500 /200 мс, client policy |
| stale_after_ms |3000 мс, порог локальной policy, не гарантия свежести MCU |
| lease_ttl_ms / renew_every_ms |2000 /400 мс, без собственного Arduino heartbeat |

Предпочтительные скорости — не hardware limits. Actual max/acc/gearing должны быть подтверждены сервисом; UNKNOWN не заменяется этими числами. Snapshot ReceivedAt — локальное монотонное время приёма, не sensor timestamp. Независимый watchdog каждые25мс проверяет возраст snapshot даже при заблокированном Read; это client policy, не аппаратный watchdog. Ненадёжное состояние блокирует новое управление и требует явного operator allow после восстановления.

Loader принимает один ограниченный JSON object, отклоняет unknown fields и невалидные timings/paths/rates. Hardware gearing, max/acc, guide параметры, ARM, lease tokens, pressed keys и execution replay в preferences не входят. Entry point — `cmd/wasd`; flags `--config PATH`, `--socket PATH`, `--version`. Без --config используется user config directory + `eq3-wasd/preferences.json`; отсутствующий default file допускается, явно заданный отсутствующий файл — ошибка. При закрытии сохраняются client preferences и размер окна. Текущие JSON ключи размера — `Width`/`Height`; они необязательны, поэтому частичный пример их не содержит. Приоритет --socket выше JSON. Ни config, ни identity не возобновляют ARM/lease/motion.

## FOCUS preferences и lease

Normal/fine FOCUS preferences — только желаемые скорости; max/acc/bound/hold/readiness берутся из actual confirmed service state. Preferences не содержат position reference и не изменяют hardware config автоматически. Logical enabled и energized — разные поля.

Q/E и finite используют один независимый `/focus` lease owner. Finite DONE проверяется по GetOperation/WaitOperation, затем lease освобождается при idle intent. Late Acquire/stop reply не возвращают obsolete motion. Собственный finite может быть прерван новым Q/E только через confirmed STOP; другой owner/Autofocus не отменяется. По каналам раздельные versions/quarantine: Space=RADEC, STOP FOCUS=FOCUS, STOP ALL=все. После смены session/epoch/reference state никакого autoreplay/auto ARM.
