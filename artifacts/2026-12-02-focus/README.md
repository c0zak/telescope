# FOCUS: реализация и доказательства

**Контракты/source frozen; firmware/native/AVR и scoped Serial/UI/CLI проверки PASS. Host binaries/build/ELF/local help/version также PASS; общие Mount/WASD tests/race/vet, cross-layer suite и независимое review PASS.** Периферия отключена; текущий этап полностью SYNTHETIC. Ни flash, ни Serial/device opens, SSH/target GUI или движения не разрешены до нового явного GO пользователя.

- [decisions.md](decisions.md): восемь утверждённых уточнений и implementation v2.
- [requirements.md](requirements.md): F01–F10, отдельные уровни доказательств.
- [API.md](API.md): actual protobuf/wire/config/lease mapping.
- [implementation-kepler.md](implementation-kepler.md): exact firmware/Serial source/ELF/HEX,18/18 AVR SIM, native sanitizer и Serial 22/race/fuzz.
- [implementation.md](implementation.md): Mount/WASD backend, owned cleanup/stream/generation contract.
- [ui-toolkit.md](ui-toolkit.md): scoped UI/mountctl race, local Xvfb synthetic 6/6; continuous mouse fallback.
- [environment.md](environment.md), [binaries.md](binaries.md), [deployment.md](deployment.md): финальные local build/audit PASS и deployment NOT PERFORMED владельца Tycho.
- [authoritative validation evidence](raw/validation-source-manifest.json): authoritative full tests/race/vet,39 Mount/25 WASD acceptance и cross-layer FOCUS; [план](validation-plan.md) сохранён как история.
- [review.md](review.md): независимое ревью и история findings.
- [WASD_FOCUS.md](../../WASD_FOCUS.md), [PROTOCOL.md](../../firmware/docs/PROTOCOL.md).

## Firmware: проверенный local candidate

Firmware1.1.0/protocol 1 ELF `71eb9df9c958c6437d67a237bd71f2870416734c85aa302b11b06cd82d52f79d`, app HEX `0943692afb5dbb366627d00320991ca292b7d735231684174d1acebe7da09db8`. [Exact manifest](raw/firmware-serial-release-manifest.json), [AVR summary](raw/firmware-avr-release-summary.json). Это локальный candidate, не прошитая Arduino.

Flash 30484/32256 байт; static SRAM 1260/2048 байт. Наблюдавшиеся максимум stack 413 байт/min gap 374 байта, ISR 1208/2048 cycles(75.5мкс при tick 128 мкс), loaded STATUS 340.552мс. Эти числа привязаны к текущему ELF и исследованным SIM сценариям, не являются формальным WCET/stack bound и не доказывают электрические/механические тайминги. Simavr использует документированный одноразовый UDRE bootstrap, bootloader не исполняется; production firmware этого патча не содержит. Предыдущий failed STOP-alignment fixture сохранён, финальный PC-entry HIGH proof и полный 18/18 PASS отделены от него.

## Ограничения поставки

Release matrix: firmware 1.1.0/proto1, Mount/mountctl 1.1.0, WASD 0.2.0. Новое ПО поддерживает oldFW1.0.0/focus0; старые выпущенные binaries с новой firmware не поддерживаются. Protobuf IDs и RA/DEC semantics сохранены. Текущие config examples frozen после согласования владельца, actual loader проверку публикует test owner.

Направление, полушаги/мм,45 мм bounds, нагрузка/люфт/максимальная физическая скорость UNKNOWN. При известной потере механической привязки нужен explicit invalidate/new position-set; software ref не encoder. Initial release/focus-fix artifacts immutable. Первый физический тест 10–20 полушагов и любая загрузка — только отдельное новое разрешение после оценки ресурсов; сейчас не выполняются.

## Готовые host binaries: только local

Mount Service 1.1.0, mountctl 1.1.0 и WASD 0.2.0 собраны из неизменившегося owner freeze; все 6 local help/version PASS. Exact размеры/SHA/source manifest — [binaries.md](binaries.md), [build identities](raw/build-final-binaries.json). Mount/mountctl static CGO0; WASD dynamic CGO1 с historical ABI preflight против ранее проверенного baseline, не текущий target audit. Никаких новых target paths, установки или запуска нет. Mutable local bin обновлены по поручению, старые target files/процессы и initial artifacts неизменны.

## Итог программной приёмки

Mount tests 7.296с/race 8.700с/vet 0.384с и WASD tests 22.667с/race 26.824с/vet 0.418с: все EXIT0. Source consistency и Mount inputs unchanged=true.39 Mount acceptance включают 10 новых FOCUS;25 WASD acceptance включают 2 новых top-level и 9 новых cross-layer subcases с настоящим standalone новым Mount --simulate. Все 3 config examples actual Config.Load PASS. Optional PNG test skip не означает отсутствие сохранённого UI owner PNG.

Raw current logs: validation-final-{mount-service,wasd}-{tests,race,vet}.log. [Manifest 84 files](raw/validation-source-manifest.json), [consistency](raw/validation-source-consistency.json). Прежние first-fail/pre-snapshot/fixture attempts сохранены как история, не подменяют final PASS. Доказательства firmware AVR, Go service/GUI и local build различаются; ни один уровень не является физическим испытанием.
