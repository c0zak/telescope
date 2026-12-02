# Mega pinmap 1.2.1: подготовка

**Контракты/source profiles готовы; scoped identity/race PASS. Final current firmware/resources/full-suite/build/review ещё ожидаются.** Новая таблица пользователя: RA D22/23/24, DEC D25/26/27, FOCUS IN1..4 D37/36/35/34. Дополнительно D42/PL7 — permanently reserved независимый logical HIGH после early firmware init, не питание/ENABLE; reset/bootloader HIGH не гарантирован. D28 остаётся свободным. Только LOCAL/SYNTHETIC, ничего не подключалось и не загружалось.

- [decisions.md](decisions.md): authoritative table и closed electrical profiles.
- [API.md](API.md): retired 1.2.0/accepted1.2.1 guard и неизменный typed API.
- [wiring.md](wiring.md): PA/PC motor map, logical D42 и reset/bootloader границы.
- [requirements.md](requirements.md): критерии новой pinmap.
- [Прежний Mega 1.2.0 (FIRST)](../2026-12-03-mega-cleanup/history.md): immutable old-pin candidate, не загружался, новым host отвергается до PING.

Целевой комплект: fw/Mount/mountctl 1.2.1/protocol 1/MEGA2560, WASD 0.2.2. Новые binaries/metric hashes не придуманы; будут добавлены по handoff владельцев. Mega USB identity/by-id неизвестны, hardware/deployment NOT PERFORMED.
