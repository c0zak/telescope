# Mount Service: журнал развёртывания

## Текущий результат: stationary PASS

02.12.2026 после нового подтверждения оператора «Периферия подключена, приступай» Кеплер выполнил ограниченный stationary smoke на jumper, 10:51:19–10:51:41 MSK. Подробный [hardware-stationary.md](hardware-stationary.md), [machine summary](raw/hardware-summary.json), [cleanup](raw/hardware-cleanup.log). Это первый фактический target runtime Mount Service; ночная граница ниже сохранена как история, а не текущий запрет на уже разрешённый этап.

Frozen binaries из [binaries.md](binaries.md) переданы в `/tmp/eq3-mount-smoke.0ylrpKpj`, SHA256 совпали после копирования. Реальный daemon (`simulated=false`) подтвердил firmware1.0.0/proto1/UNO и новую session. За 20.116с наблюдения обе оси оставались disarmed/disabled/IDLE, позиции RA0/DEC0, tracking intent=false, без активных операций/leases. Желаемая конфигурация не применялась: max/acc/heartbeat CONFIRMED текущим readback, полные soft bounds UNKNOWN.

43 API вызова без ошибок; 100 PING, максимальный наблюдавшийся TX gap225.379мс при actual watchdog1000мс. Это короткий stationary результат, не WCET/нагрузочный тест. Wire включал HELLO и два штатных DISARM при shutdown: **no-motion, но не исключительно read-only**. ARM/ENABLE/RATE/MOVE/MOVE_TO/PULSE/ZERO/CONFIG SET/FAULT CLEAR/ESTOP не отправлялись.

Daemon завершился exit0, disarm_error=null, socket удалён, видимых держателей порта и тестовых процессов нет. Второй shutdown DISARM TX сохранён, его ответ отсутствует в bounded trace; первый имеет ACK/DONE. Это ограничение не скрывается и не превращается в электрическое подтверждение остановки. lsof также имеет предупреждения о недоступных mounts. Kernel journal за10:49:50–10:52:00 MSK без записей.

Временный каталог с binaries/config/logs и не удерживаемый пустой lock-файл оставлены для воспроизводимости. Постоянная служба не установлена и не работает; systemd/udev/modules/network/packages/firmware не менялись. Камера, движения, GPIO/механика/оптика и fault injection не проверялись. Новые аппаратные действия требуют отдельного поручения с оператором; этот PASS не разрешает движение автоматически.

Ранее прошитый Arduino EQ3Controller1.0.0/proto1, HEX`9cf5db01b695a947bfb0d0e3a545fe6462b8d8047455f8f86e1d58995a271506`, остаётся без изменений. Предыдущие Flash backup и rollback хранятся в artifacts/2026-12-01-firmware и не изменяются этой задачей. Новая прошивка сейчас не требуется.

## Историческая read-only inventory jumper — до отключения оборудования

Ниже — состояние до нового разрешённого этапа. Свежая inventory/cleanup находятся в hardware-stationary.md; утверждения «не открывался/не проверялся» в последующих исторических разделах относятся к тому прежнему моменту.

- Хост motchenko-nix, x86_64, glibc2.39.
- systemd255; `systemctl --user is-system-running` вернул running.
- `/run/user/1000`: uid1000, mode0700. `/run/user/1000/bus` существует как Unix socket.
- Среди `/proc/*/comm` не найдены mount-service/mountctl; пользовательские unit files по шаблонам eq3/mount-service не найдены; sockets с mount в имени на глубине2 `/run/user/1000` не найдены.
- Arduino stable path: `/dev/serial/by-id/usb-Arduino__www.arduino.cc__0043_557353232353515050C1-if00`; VID:PID2341:0043, serial557353232353515050C1 подтверждены udev.
- fuser/lsof не показывают держателей порта. Пользователь vmotchenko входит в dialout.

Это исторический ограниченный снимок до последнего запрета на SSH, а не актуальное состояние подключённого оборудования или гарантия отсутствия службы под произвольным именем. Новая проверка сейчас не выполняется. Перед фактическим daemon open требуется свежая проверка идентификаторов и владельцев. Ни аппаратный Serial, ни API socket Mount Service не открывались; systemctl использовался только для запросов через существующий user DBus.

Полный вывод: [runtime inventory](raw/toolchain-jumper-runtime-inventory.json).

## Исторический план перед stationary smoke

Предпочтительно передать только проверенные статические mount-service/mountctl linux/amd64 CGO0 во временный target-каталог после конкретного GO. Go/protoc/компиляторы и новые CGO runtime-библиотеки на jumper не устанавливать. SHA256 и размер проверяются локально и после копирования; локальные --version/--help не должны открывать порт.

Daemon, открывающий Arduino, может вызвать reset и требует отдельного согласованного аппаратного окна. Текущий допустимый будущий сценарий — только стационарные запросы состояния, без ARM/ENABLE/RATE/MOVE/MOVE_TO/PULSE/ZERO. Не завершать чужие процессы. Сервисные файлы/install/enable/start, udev, modules, удалённые пакеты, сетевые настройки, TCP listeners и SSH tunnels в этом подготовительном этапе не изменяются/не создаются. Публичный API планируется через приватный Unix socket.

Локальное окружение и команды: [environment.md](environment.md). Локальный portable ELF audit точных бинарников теперь завершён в binaries.md; фактического target runtime и аппаратных результатов Mount Service нет.

## Историческая ночная граница: только synthetic/local

После последнего сообщения оператора: никаких SSH, даже read-only hardware inventory; никаких Serial opens/reset, target daemon start/upload/deploy, systemd/udev/modules/network changes. Только чтение локальных бинарников и безопасные --version/--help после проверки, что эти ветки завершаются до транспорта. Локальные тесты используют fake controller/PTY и Unix sockets, без реального Arduino. Mount Service на jumper **не проверялся**: прежняя успешная прошивка и query-only firmware-probe — другой этап, их нельзя выдавать за Mount Service hardware PASS.

## Согласованный предварительный runbook — история подготовки

Этот раздел готовит работу вместе с оператором. Он не назначает расписание и не запускает ничего сам.

1. Оператор присутствует и подтверждает аппаратное окно; координатор задаёт конкретный scope и GO. Проверить локальный frozen manifest mount-service/mountctl: пути, SHA256, linux/amd64, CGO0, результаты synthetic/race/review. Текущие frozen binaries и manifest уже проверены локально в binaries.md; при новом source delta до аппаратного окна требуется обновить audit.
2. После GO — новая ограниченная SSH-проверка jumper, стабильного Arduino by-id/VID/PID/serial и прав пользователя. Убедиться, что нет другого владельца порта, работающего Mount Service или конфликтующего lock/socket. Не завершать чужие процессы и не удалять чужие sockets автоматически. Не считать текущей inventory, сделанную до отключения оборудования.
3. Передать только два проверенных runtime-бинарника и согласованную конфигурацию во временный target-каталог, сверить SHA256. Не устанавливать Go/protoc/компиляторы/CGO-библиотеки. На этом шаге не устанавливать и не включать systemd unit; тестовый процесс — явно согласованный foreground/background запуск владельцем теста.
4. Выбрать приватный Unix API socket внутри runtime-dir пользователя. Не включать TCP listener, сетевые туннели или другие сетевые настройки. Прежде чем открыть Arduino, убедиться, что текущий startup не содержит ARM, возобновления движений, автоматического FAULT CLEAR или произвольного Serial passthrough.
5. Единственный согласованный daemon открывает Serial; обычный Uno open может вызвать reset. Дождаться receive-only boot wait и проверенной firmware/protocol/board identity. До её подтверждения не отправлять PING: старый диагностический G/X-скетч опасен для такого запроса. При неизвестной identity, владельце порта, USB errors или timeout — остановить тест, сохранить данные, не пробовать baud/USB reset/силовые переключения автоматически.
6. Через mountctl выполнить только согласованные read-only info/caps/status и короткое наблюдение heartbeat/status. Проверять disarmed, драйверы disabled, RA/DEC IDLE, неизменные позиции и отсутствие выполняемых движений/коррекций. ARM/ENABLE/RATE/MOVE/MOVE_TO/PULSE/ZERO, реальные проверки ведения и нагрузки в этот базовый runbook не входят.
7. Отдельно записать смысл lease/arbitration/read-only API результатов; synthetic PASS не выдавать за физическую проверку. Не отключать кабели для fault injection без отдельного согласованного шага с оператором. Electrical GPIO/encoder или движение по изображению не заявлять измеренными без соответствующих измерений.
8. Остановить тестовый daemon штатно; проверить закрытие FD/освобождение lock/socket и отсутствие видимых держателей порта. Сохранить exact commands, config без секретов, timestamps, stdout/stderr, Serial transcript, kernel window, бинарные SHA256 и итог PASS/FAIL с ограничениями. Permanent service install/enable/start — отдельное действие, а не скрытое продолжение smoke.

Точные help/version entry points проверены в binaries.md; аппаратные команды утреннего smoke окончательно согласуются с координатором при операторе, вымышленные флаги не публикуются. Никаких запланированных автоматических утренних тестов нет.

## Исторический local audit до target smoke

[Portable ELF preflight](binaries.md) завершён для frozen manifest raw/toolchain-binary-runtime-manifest.json: оба CGO0/static/noGLIBC requirements, help exit0;daemon --version0.1.0-dev. Эти файлы можно использовать как будущие кандидаты утреннего smoke после нового GO; ночью на jumper они не копировались/не запускались. Hardware validation Mount Service остаётся NOT PERFORMED.
