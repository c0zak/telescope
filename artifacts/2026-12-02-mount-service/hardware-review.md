# Mount Service: независимое ревью stationary hardware evidence

Вера Рубин,02.12.2026. **PASS — только stationary интеграция Mount Service с реальной Arduino.** Reviewer читал локальные сохранённые файлы и скрипты; SSH/Serial, новые тесты или аппаратные действия не выполнял. Frozen software [review.md](review.md) не изменён.

Прочитаны [отчёт исполнителя](hardware-stationary.md), inventory/transfer/execution/cleanup records, bounded runner и collection scripts, полные [API JSONL](raw/hardware-api.jsonl), [daemon/Serial trace](raw/hardware-daemon.log), [summary](raw/hardware-summary.json), [SHA manifest](raw/hardware-evidence-sha256.json). Независимая сверка всех14 hashes manifest с локальными evidence дала0несовпадений.

## Подтверждено из raw

- Exact binaries: daemon SHA256 `6710993064a0430c623a9e3ecd0f84eb539465b7b3fa9aa8147196e39b25ee68`; CLI `f12a5c4653113fb892de95ec9a50465f2b7f6cdbbddef0852d8b5d3f00330662`. Сохранённая SHA-проверка после переноса на target совпадает с независимо перечитанными текущими локальными binaries. Запуск — приватный `/tmp/eq3-mount-smoke.0ylrpKpj`, explicit Arduino by-id, confirmed firmware, simulate=false; source/static binary audit остался прежним.
- HELLO1→валидные HELLO/INFO proto1/fw1.0.0/UNO→первый PING подтверждены непосредственно порядком Serial trace. Receive-only BOOT marker в transcript отсутствует: обязательный startup reset/BOOT guard установлен кодом, но отдельного logged BOOT readback этот набор evidence не предоставляет.
- После startup CONNECTING/session0 сервис перешёл READY/simulated=false. Неподвижное наблюдение20.115644s, единственная рабочая session3056773205, service UUID0021ae50-a7d1-4447-85f0-0d6846c01227. Startup observations не выдаются за уже готовую MCU session.
- Независимо разобраны185TX и368RX, TX requestIDs ровно1..185 без пропусков. Allowlist: HELLO1×1, INFO×1, CAPS×1, PING×100, CONFIG GET×20, STATUS×20, STATUS RA×20, STATUS DEC×20, DISARM×2. ARM/ENABLE/RATE/MOVE/MOVE_TO/PULSE/ZERO/CONFIG SET/FAULT CLEAR/ESTOP отсутствуют.
- Все40Serial axis STATUS: disabled/IDLE, pos/base/corr/rate/target/left/pulse_ms0. Все20SYSTEM STATUS: armed0,linked1,faultNONE,outputs36. В наблюдаемом trace нет ERR/CANCELLED/EVENT fault/reconnect. Tracking intent=false, leases=[] и стабильные conditional positions проверены runner/API. Это commanded/readback состояния, не электрические измерения.
- Независимо подтверждены43API calls exit0 и максимальные7.738376ms cached API elapsed. Максимальный наблюдаемый TX-PING gap225.379ms при actual heartbeat1000ms. Это short-run observations, не Serial RTT, WCET или гарантия при движении/нагрузке.
- Runner выполнил SIGTERM собственного daemon, exit0, socket_exists=false, failure=null. Shutdown действительно отправил два DISARM: request184 имеет logged ACK/DONE, request185 — только logged TX. Для второго нет сохранённого reply из-за закрытия bounded trace worker; daemon сообщает disarm_error=null. Отсутствующий raw reply не восстановлен предположением. HELLO/DISARM меняют управляющее состояние, поэтому весь wire exchange не назван purely read-only.
- Preflight и post-run fuser/process scan не сообщают видимых владельцев Serial/daemon/CLI. lsof предупредил о недоступных Docker mounts/tracefs; отсутствие владельцев ограничено доступным снимком, не обещает полноту привилегированного аудита. После выхода остался пустой обычный mount.sock.lock и временный каталог; постоянно запущенный service/systemd unit не установлен. Доступный kernel window10:49:50–10:52:00MSK содержит `-- No entries --`; вывод не расширяется за это окно.

## Границы заключения

Подтверждена реальная stationary связь/API/heartbeat и штатное программное завершение на jumper02.12.2026 10:51:19–10:51:41MSK. Физические STEP/DIR/EN, отсутствие механического движения по измерению, точность позиций, моторное ведение/гидирование, оптика, fault injection и камера не проверялись. Stable pos0 не является encoder feedback; CAPS hw_wdt=false, программный heartbeat не аппаратный watchdog. Существующий firmware не перепрошивался, packages/network/udev/modules не менялись в просмотренных scripts.

Hardware-stationary.md честно отделяет эти результаты от прежней synthetic проверки и будущих motion tests. **Незакрытых обязательных findings по этому узкому evidence scope нет.** Этот review не авторизует следующий аппаратный запуск или движение.

После final doc readiness просмотрены текущие app/artifact README, deployment header и runbook header: stationary PASS отделён от исторического ночного запрета и от ещё не выполненных motion/GPIO/оптических испытаний; permanent service не заявлен, следующий запуск не авторизован автоматически. Противоречий с raw не обнаружено.
