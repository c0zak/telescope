# Будущий stationary этап Mount Service

**Технический план; на этапе очистки не выполнялся.** [STATE](../../../artifacts/2026-12-03-mega-cleanup/STATE.md): Mega через FTDI имеет signature 1e9801, application неизвестно, нашей firmware нет; current 1.2.1 candidate не завершён. Прежние smoke/flash результаты — [FIRST history](../../../artifacts/2026-12-03-mega-cleanup/history.md).

Для stationary проверки назначенный исполнитель сверяет фактические adapter/board identity, порт/права/владельцев; чужие процессы не завершает. Runtime рассчитывает на known verified firmware и source-consistent release. Никаких угадываний baud/PIO, blind --confirmed-firmware или переноса Uno by-id на Mega.

Только согласованный bounded профиль: receive/reset policy → exact BOOT/HELLO → INFO board/proto/fw → PING/CAPS/STATUS, без ARM/ENABLE/RATE/MOVE/PULSE/ZERO/CONFIG SET. Записать timestamps/identity/session/API/Serial/cleanup. Driver states/counters — telemetry, не физические измерения. Unknown parser boundary останавливает весь TX без LF/PING/STOP, recovery отдельно без autoARM. Cleanup и fault clear не подменяют наблюдённое подтверждение physical stop.

Готовым static CGO0 binaries не нужны Go/protoc/компиляторы на target; user unit не установлен и автозапуск не настраивается этим планом. Закрытие WASD не останавливает daemon, завершение foreground daemon выполняет bounded DISARM policy. На этапе очистки движения/flash и автозапуск не выполнялись.
