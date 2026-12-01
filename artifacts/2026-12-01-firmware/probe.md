# Query-only host probe

Кассини. Подготовка начата 01.12.2026, финальная локальная проверка после полуночи 02.12.2026 MSK. Артефакт сохранён в каталоге исходного задания 01.12.

Исходники и инструкция: [firmware/tools/firmware-probe](../../firmware/tools/firmware-probe/README.md). Протокол взят из [PROTOCOL.md](../../firmware/docs/PROTOCOL.md), frozen bootstrap `EQ3Controller` 1.0.0 / protocol 1 / UNO.

## Готовый бинарник

- Путь: `artifacts/2026-12-01-firmware/firmware-probe`.
- SHA256: `2217239a13715b0dfb0c708a1fc0de72a900b880f07122f692d3a70e9c1d5b4c`.
- Размер: 3 234 715 bytes.
- ELF 64-bit x86-64, **statically linked**, Go 1.24.4, CGO=0, `-trimpath`, только стандартная библиотека.
- Не меняет camera-split, C++ firmware, сетевые настройки, USB-питание или конфигурацию Arduino.

Сборка:

```sh
cd /home/codex/telescope/firmware/tools/firmware-probe
CGO_ENABLED=0 GOTOOLCHAIN=local GOPROXY=off go build -trimpath \
  -o ../../../artifacts/2026-12-01-firmware/firmware-probe .
```

## Защита от старого G/X-скетча

До открытия порта обязательны явный `--port` и `--confirmed-flash`. Последний означает операторское подтверждение **успешной записи и verify новой прошивки на данном устройстве**; инструмент сам не устанавливает этот факт.

Первые TX — только `HELLO 1` и `INFO` с числовыми session/request headers, без G и X. Полный правильный ACK и terminal identity обоих запросов обязательны перед любым PING. В старом диагностическом скетче G мог запускать крупный прогон; поэтому неизвестная прошивка, молчание, неверный board/version/session или BOOT/reset приводят к остановке, а не к попытке PING.

Allowlist: HELLO/INFO/CAPS/STATUS/STATUS RA/STATUS DEC/PING. Нет ARM, enable/motion/configuration, произвольных команд, интерактивного passthrough или автоматического DISARM. Новая HELLO устанавливает сессию согласно прошивке. Запросы строго последовательно ждут terminal response после ACK.

RX ограничен **255 bytes + CRLF**, TX request — **95 bytes + LF**, transcript — **256 KiB / 2048 events**, requests — 512. Раздельные RX/TX limits согласованы координатором, поскольку CAPS/STATUS длиннее 96 characters и используют bounded 256-byte TX frame прошивки. Только PING считается heartbeat. Default observation policy около 200 ms, post-identity request timeout не более 150 ms; аппаратный realtime этим не подтверждается.

Инструмент проверяет disarmed/linked/fault NONE, disabled commanded ENABLE mask, STEP LOW, RA/DEC IDLE/en=0, позиции zero-after-flash и отсутствие скоростей/коррекций/остатков/пульсов. Неожиданное состояние или timeout дают nonzero exit; GPIO/положение физически не измеряются.

## Локальные проверки — без Arduino

```sh
go test -race -count=1 -v ./...
go vet ./...
```

**PASS**, test package `firmware-probe` 1.760 s; vet exit 0. Использованы только локальные PTY `/dev/ptmx`, никаких реальных serial ports.

Тесты:

1. `TestMissingFlashGuardDoesNotOpenAnyPort`: factory открытия не вызывается без подтверждения.
2. `TestOldSketchSilenceTimesOutWithoutGOrX`: старый молчащий скетч — bounded timeout, ни G, ни X в TX.
3. `TestWrongIdentityCannotReachPing`: неверный board исключает PING.
4. `TestPartialCRLFFullQueryAndStationaryObservations`: принудительные read chunks по 3 bytes, CRLF, длинные CAPS/axis STATUS, корректная последовательность запросов и observation.
5. `TestSessionMismatchAndMissingACKFailClosed`: чужая сессия или terminal без ACK отклоняются.
6. `TestUnexpectedArmedEnabledPositionAndResetFail`: armed, enabled, ненулевая позиция и reset отклоняются.
7. `TestResetBetweenIdentityAndPingDoesNotSendG`: queued BOOT после INFO обнаруживается до следующего TX/PING.
8. `TestOversizedResponseAndTranscriptAreBounded`: >255-character RX и бюджет transcript завершаются ошибкой.
9. `TestTTYRawSettingsRestoredOnClose`: реальный local PTY raw mode и восстановление исходного termios; DTR вручную не переключается.
10. `TestCompleteRunBootReadOnlyAndJSONLSummary`: receive-only boot wait до первого TX, fresh nonzero session nonce, JSONL summary/counts и успешный полный run.

Отдельно проверен **собранный бинарник**, без открытия какого-либо порта: без аргументов, только `--confirmed-flash`, только `--port=/dev/MUST_NOT_OPEN`, а также positional `PING` — все четыре запуска вернули exit **2**, stdout пуст; сообщения об отсутствующих guard flags/запрете arbitrary arguments.

Во время разработки synthetic slow-chunk fixture с искусственными короткими sleeps давал scheduler-induced timeout; fixture заменён принудительным ограничением размера read без задержек. Это было поведение host-only теста, не аппаратный сбой. Финальные тесты прошли.

## Передача для последующего аппаратного readback

Tycho Brahe получил путь/SHA и прямое указание **не запускать probe на Arduino до отдельного manager all-clear после flash write+verify**. Подготовленный шаблон:

```sh
./firmware-probe --port <проверенный Arduino by-id> \
  --confirmed-flash --boot-wait=3s --observe=2s > probe.jsonl
```

Открытие Uno может вызвать reset. Другие владельцы serial должны быть остановлены оператором/координатором; TIOCEXCL защищает от последующих открытий, но не закрывает существующие. Raw 115200 8N1, nonblocking/select deadlines, исходный termios и HUPCL policy сохраняются/восстанавливаются на обычном закрытии.

**Кассини не открывал Arduino, не использовал SSH, не прошивал и не отправлял аппаратных команд.** Физическое readback, verify flash и последующие выводы должны фиксироваться отдельным исполняющим агентом. Этот артефакт подтверждает только код, PTY tests и локальную сборку.
