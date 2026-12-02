# FOCUS: независимое ревью

Вера Рубин, 02.12.2026. **PASS — локальная подготовка и SYNTHETIC software evidence.** Обязательных открытых findings нет. Firmware/host binaries подготовлены, **не загружены и не запущены на jumper**. Flash, SSH, реальные Serial/GUI/device opens и физические действия в этом этапе запрещены и reviewer не выполнялись. Reviewer читал локальные source/raw, сверял hashes и изображение; новых тестов не запускал, изменял только этот отчёт.

## Требования и source review

Прочитаны WASD_FOCUS.md и decisions.md со всеми восемью уточнениями и coordinator v2: default finite displacement 20, owned QE preemption, независимые каналы/STOP targetsets, условная reference, mouse-hold исключён. Проверены completed firmware Focus.cpp/Motion/SerialProtocol/BoardConfig, serial profiles/codec, Go lease/finite/config paths, WASD controller/client/streams и UI/CLI.

- Логические enabled и energized разделены. ENABLE, STATUS и duplicate replay не восстанавливают питание. Новое ненулевое движение восстанавливает последнюю фазу без изменения counter и ждёт readiness; старый auto-off timer отменяется. Normal STOP сохраняет HOLD/AUTO_OFF policy; DISABLE/DISARM/fault/link loss принудительно снимают питание.
- D2/D3/D4/D7 masks соответствуют восьми заданным halfsteps. PORTD mask сохраняет остальные выводы. Finite counter меняется только при соседнем phase transition; достижение target ставит DONE и прекращает transitions. Signed overflow, conditional reference и actual finite bound проверены; Go MOVETO displacement использует big.Int. Это software assessment, не измерение механики.
- Independent Focus lease сохраняет token/generation при owned cleanup/QE preempt. KeyUp до STOP reply не допускает RATE; чужой новый owner не затрагивается поздними ответами/Close. Scoped STOP MOUNT сохраняет Focus, STOP FOCUS — RA/DEC, STOP ALL/ESTOP/DISARM глобальные. Focus-only stream invalidation не отключает RA/DEC; общий fault/link/session/epoch по-прежнему fail closed.
- Новые wire enum/field numbers additive. Legacy firmware1.0.0/focus0 не получает Focus queries; matching BOOT/HELLO/INFO profile обязателен до PING. New1.1.0 получает подтверждённые actual Focus fields; desired file не заменяет actual/reference. FOCUS PULSE отвергается.
- Explicit ARM/StartTracking не требуют pad focus; manual ENABLE/RATE сохраняют более строгие guards. Text/modal/window loss снимают permission; автоматического ARM/Allow нет. Mouse continuous input отсутствует. Scoped pad buttons сохраняют focus; обычный config/input interaction снимает разрешение.

## Findings и закрытие

| Finding | Исправление и проверка |
|---|---|
| STOP_MOUNT отменял pending Focus I/O через общий `all` condition | Pending targetset учитывает mountOnly. RATE/MOVE subtests PASS в raw/validation-mount-reference-pending.log. Whole log EXIT1 относится к отдельному config fixture; subsequent raw/validation-mount-reference-readback.log EXIT0. |
| Go SETTLE принимал0..10000 при wire1..60000 | Core и desired config используют1..60000; current source прочитан, aggregate зелёный. |
| Explicit STOP FOCUS ждал ordinary Focus mutex | STOP_AXIS использует safety identity/lane. Owned RELEASE_LEASE сохраняет Focus identity, отдельные mutex/cleanup worker. raw/validation-wasd-priority.log:2 cases PASS/EXIT0, включая чужого нового owner после late reply/Close. |

raw/validation-wasd-first.log отдельно подтверждает owned finite DONE release/QE preemption и KeyUp-before-STOP-reply no RATE. Известные rejected obsolete cleanup не отключают другой канал; unknown transport outcome остаётся fail closed.

## Текущие проверки

Обе Go modules full tests/race/vet: все шесть authoritative raw/validation-final-*.log EXIT0. Mount7.296/8.700/0.384s, WASD22.667/26.824/0.418s. Revised WASD regular/race исполняют private snapshot exact Mount `b99b1a3…640b`; current-source Focus test service `e4e567…2553` тоже private и только --simulate. Старые pre-snapshot logs сохранены отдельно. Mount inputs не менялись при test-only fixture correction, поэтому Mount stages не повторялись.

Current validation-source-manifest.json:84 entries, aggregate `092697fdd9b55aeddedfe3c03a1605036069dc201cb4fed0f9dfe4b4ffa1e61b`; read-only rehash mismatches0. Build frozen43 production entries также mismatches0. Разные aggregate scopes не смешиваются. Mutable product outputs исключены из source-authority проверки.

UI race и local native toolkit result прочитаны:6/6 assertions PASS в isolated Xvfb/XSendEvent с recording controller, без Mount RPC. Synthetic ui-preview.png просмотрен: независимые STOP controls видны, ±100 выключены при bound20. Первый native text fixture timeout честно сохранён; geometry correction не объявлена production fix. Это не доказательство реального Ubuntu desktop, GPIO или механики.

## Firmware resource gate

Release manifest и оба файла сверены: ELF `71eb9df9c958c6437d67a237bd71f2870416734c85aa302b11b06cd82d52f79d`, application HEX `0943692afb5dbb366627d00320991ca292b7d735231684174d1acebe7da09db8`. Все source entries совпали. raw/firmware-avr-release.log:18 cases/0 failures; summary содержит18 cases. Старые failed STOP alignment/intermediate traces сохранены.

30484 bytes Flash,1260 static SRAM; max observed ISR1208/2048 cycles, min sampled stack/static gap374 bytes, max observed stack413 bytes, max STATUS terminal340.552ms, pending-to-ISR-entry886 cycles. Triple trace: RA120/DEC80/FOCUS20 transitions, invalid phase0, final Focus LOW. Concurrent:30 Focus transitions/net10. Resource blocker в покрытых путях не найден. Это observed SIM paths, **не WCET, не canary/physical watermark, не hardware guarantee**. UART simavr использует документированный one-shot UDRE bootstrap; bootloader не исполняется.

serial-final-race.log: профили/strict telemetry, finite lifecycle, partial-write silence, identity guard, local PTY cancellation и malformed seeds PASS. Local PTY не является Arduino.

## Exact local builds

| Binary | Version | Bytes | SHA256 |
|---|---|---:|---|
| mount-service |1.1.0|15965436|b99b1a3f617e1b0fab072ddb197469a63e389a8460b94eed193e65b7732a640b|
| mountctl |1.1.0|15514164|83b8cfa69980fc48f0a56534a3501f80965ab33dd0972ff3fbe3ff137d43cc20|
| WASD |0.2.0|38201752|39bf50f01da201bfcfd5021b50e91e43990b639844832c66deb6580b6a636ac0|

Сами local files совпали с raw/build-final-binaries.json. Owner6 help/version invocations EXIT0, до normal GUI/API/Serial. Mount/mountctl CGO0/static; WASD CGO1/X11, requiredGLIBC≤2.38, новых strong imports/needed SONAMEs против historical verified baseline нет. Это historical ABI preflight; target compatibility/runtime заново не проверялись.

Прочитанные финальные environment.md/binaries.md/deployment.md согласованы с current identities и deployment NOT PERFORMED. Minor: daemon --help confirmed-firmware text ещё называет1.0.0; runtime guards/profile1.0.0 и1.1.0 корректны. Production freeze ради этой строки не менялся.

**Граница PASS:** software подготовлено и проверено synthetic. Направление/фазы под нагрузкой, ход, физическая координата, GPIO timing, питание и реальная механика не измерены. Будущий аппаратный этап требует отдельного явного разрешения пользователя; текущий PASS не разрешает flash или движение.

## Финальная согласованность документации

После final readiness прочитаны current FOCUS README/requirements/API и app README summaries; finite20/reference/energy/scoped STOP/owned lease, versions и граница NOT uploaded согласованы с source/evidence. Локальные ссылки девяти основных MD проверены чтением: broken0. HAL prose может дополнять сохранённые authoritative raw; существующие raw и manifests достаточны для настоящего verdict. Дополнительных обязательных замечаний нет.
