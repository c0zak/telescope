# Mega 2560 Rev3: критерии приёмки

Источник: [decisions.md](decisions.md). Текущие Mega software/build/SIM gates PASS; baseline Uno/FOCUS PASS не подменяет этот новый evidence. Аппаратный этап NOT PERFORMED.

| ID | Контракт | Уровень подтверждения |
|---|---|---|
| G01 | ATmega2560/Mega 2560 Rev3 only; fw1.2.0/proto1 boardMEGA2560 | Compile/profile/identity tests |
| G02 | External labels RA8/9/10, DEC11/12/13, FOCUS2/3/4/7; actual H/B/E/G masked HAL | Source audit + native/current Mega ELF GPIO SIM |
| G03 | UART0 vectors, bounded Serial/parser/identity/window/dedup/unknown recovery сохранены | Current ELF UART SIM + Go/PTY |
| G04 | Timer1 CTC 128 us и16MHz, RA/DEC STEP/pulse/ramp/FOCUS phase contracts без регрессий | Actual Mega ELF cycles/GPIO/UART tests |
| G05 | Logical output bitfield остаётся wire mapping, не raw ports | Codec/status/initial-disabled36 tests; DIR retention |
| G06 | Mount/mountctl 1.2 поддерживают Mega 1.2 и Uno 1.0/1.1 без relaxed identity guard | Exact profile/legacy/negative tests |
| G07 | WASD 0.2.1 metadata, существующие RADEC/FOCUS UI/lease/ref/stops не меняются | Version/build + regressions |
| G08 | Flash/SRAM/observed stack/ISR/Serial resource proof привязан к new exact ELF | Resource manifest + scoped SIM limits |
| G09 | Old Uno FOCUS ELF/HEX/artifacts/raw сохранены; current source/binaries hashes | Baseline/source consistency audit |
| G10 | Никаких hardware/SSH/upload/придуманного Mega by-id или wiring proof | Evidence provenance / deployment NOT PERFORMED |

LOCAL native/PTY/Xvfb/AVR SIM, historical ABI preflight и PHYSICAL hardware — разные уровни. Приборные GPIO/внешние провода/реальная плата этим переносом не подтверждаются. Никаких автоматических будущих tests/flash по времени.

## Финальные уровни подтверждения

G01–G05/G08/G09: current Mega ELF 20/20 AVR SIM и hash-bound firmware manifest; legacy Uno baseline сохранён. Пины/HAL verified в source/SIM, не на проводах. Flash 30848, static SRAM 1260/8192, observed stack 421/minGap 6510, maxISR 1477/2048(injectedfaultpath), STATUS 406.613мс — не WCET/physical proof.

G06/G07/G09: оба Go модуля full tests/race/vet PASS,85inputs unchanged,43 Mount/25 WASD acceptance и9currentMega private-service subcases. G07 metadata 0.2.1, UI logic не менялась. Host build/ELF/help/version3binaries PASS. Полные identities/limits — [binaries.md](binaries.md), saved raw validation/firmware manifests. G10: deployment NOT PERFORMED; actual Mega by-id/разводка/физическое поведение не проверены. [review.md](review.md) фиксирует независимую оценку. Старые FOCUS artifacts/raw immutable.

Final prose: [firmware/resource report](implementation-kepler.md), [Go validation](validation.md), [build identities](binaries.md), [review PASS](review.md). Все эти уровни LOCAL/SYNTHETIC; deployment NOT PERFORMED и не разрешён текущим software gate.
