# Текущий Mega 1.3.0 без D42 HIGH — scoped SIM 7 PASS

**Новая пользовательская правка supersedes D42 logical HIGH/permanent reservation. D42/PL7 unused: приложение не задаёт его latch/DDR и не forces HIGH/LOW.** Early `.init3` hook/constant/helper удалены; STEP PL4 masked RMW сохраняет unrelated PL7. Default input и сохранённое foreign DDR/latch — разные ситуации, не обещание физического LOW или заданного voltage.

## Схема и неизменные каналы

nFAULT первого DRV8825 → свой 4.7 кОм → штатный 5V; второго → другой 4.7 кОм → штатный 5V. Не один общий резистор, не D42 и не прямое соединение fault outputs. Это pull-ups, не ENABLE/fault readback.

RA STEP D45/OC5B, DIR D23, active-LOW EN D24; DEC STEP D2/OC3B, DIR D26, EN D27. FOCUS D37/36/35/34. NTC A0–A5/heaterPWM D6/D7/Timer4 — только резерв. Firmware/Mount/mountctl 1.3.0, WASD 0.2.3 сохранены; STEP/protocol/API/closed profile не меняются, предыдущая 1.3.0 firmware не развёртывалась.

## Exact текущий candidate и доказательства

[ELF/HEX/source binding](firmware/candidate.json): ELF `74d53f51829f6d868b8a3570977512cfbd1576425a13ab8082b04dfbfcf12344`, HEX `f2f940a971402d9df4b49c655b958fe2f5e49db3c9a688a0a1f45607fa555e5c`. Flash 32994 байт, static SRAM 1286 байт; hardware_tested=false/uploaded=false.

[Independent scoped report](testing/validation.md), [final-acceptance.json](testing/final-acceptance.json), [resource observations](testing/resource-observations.json): **7/7 PASS на fresh ELF**, native board-map PASS отдельно. Проверены unused D42 latch0/1 input/default, четыре host-seeded foreign DDR7×latch состояния, smoke, finite, hardware ceiling, triple FOCUS и STOP. Sentinel seeds — test fixture, не измерение платы. Initial missing-PING/LINK_LOST fixture failure сохранён в report, не переименован в PASS.

Новый full27/Go/UI/CPU/model rerun **не выполнялся**. [Старый 0843 full27/CPU](../2026-12-03-mega-step/README.md) описывает with-D42 variant; его PASS/тайминги не являются свежими числами для 74d5. Shared STEP semantics/source прежние, но вывод здесь ограничен 7 scoped cases и compiled size.

CachedTelemetry2PASS/1FAIL остаётся unresolved/not fixture-only; removal D42 его не закрывает. [Cleanup snapshot](../2026-12-03-mega-cleanup/STATE.md) и старые reports/raw/candidate сохранены без переписывания.

Реальная Mega ранее отвечала signature1e9801 через FTDI; application неизвестно, нашу firmware туда не загружали. Физическое переподключение новой pull-up схемы этим software этапом не выполнялось. На этом этапе git/SSH/device/reset/upload/flash/hardware действия не выполнялись.
