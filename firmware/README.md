# EQ3 firmware: Mega STEP 1.3.0, no-D42 candidate

**Current no-D42 patch:** startup HIGH/.init3 и reservation удалены, PL7 не настраивается этим приложением; два отдельных 4.7 кОм nFAULT pull-ups — к штатному 5V. Новый ELF 74d5/7 scoped SIM PASS. Старые 0843/27-case metrics ниже — historical baseline с HIGH, не proof новой правки.

[Current STATE](../artifacts/2026-12-03-mega-no-d42/STATE.md). RA STEP D45/OC5B Timer5 и DEC D2/OC3B Timer3 используют NormalTimer SET→hardware CLEAR→rearm. DIR/EN D23/24 и D26/27, FOCUS D37/36/35/34 сохраняются; D42/PL7 unused, startup HIGH hook удалён. Timer1 DDS/ramp/PULSE остаётся128мкс. NTC/PWM — только резерв.

Историческая firmware 0843 с D42 HIGH прошла 27/27 functional actualAVR SIM на калиброванной v3-модели, native/SAN и source/disassembly review PASS в описанном scope. Это не физический waveform/WCET proof; ограничения near-rise/low-rate/rearm остаются в STATE. CachedTelemetry 2 PASS/1 FAIL — отдельный unresolved project gate. Реальная Mega ранее ответила signature 1e9801; application неизвестно, нашу firmware туда не загружали.

- [PROTOCOL.md](docs/PROTOCOL.md), [ARCHITECTURE.md](docs/ARCHITECTURE.md).
- [Новые artifacts](../artifacts/2026-12-03-mega-step/README.md), [pinplan status](../artifacts/2026-12-03-mega-pinplan/pinout.md).
- [Требования](../FIRMWARE.md); [cleanup history](../artifacts/2026-12-03-mega-cleanup/history.md) и сохранённый старый 1.2.1 candidate — исторические, не текущий 1.3.0 ELF.

Локальные native checks: `./firmware/test.sh`; sanitizer: `./firmware/test.sh --sanitize`. Standalone wrapper не требует make; нужен C++ compiler, EQ3_TEST_CXX задаёт его явно. Для AVR compile — Arduino CLI/core и FQBN `arduino:avr:mega:cpu=atmega2560`; exact local command подготовлен в [build/README.md](../artifacts/2026-12-03-mega-step/build/README.md).

Actual AVR acceptance и current ELF запускает владелец тестов; [runner docs](tests/avr/README.md). Старый cleanup ELF 1.2.1 нельзя выдавать за новую timer acceptance. На этом STEP этапе hardware/reset/upload/flash не выполнялись.

[Final firmware/source binding](../artifacts/2026-12-03-mega-step/firmware/candidate.json), [independent acceptance](../artifacts/2026-12-03-mega-step/testing/validation.md), [final v3 CPU](../artifacts/2026-12-03-mega-step/build/cpu-summary.md). Observed IRQ fraction выросла39.2538→44.1750%; CPU improvement не заявляется. STOP near-fall 20/25cycles покрыт, near-rise subcycle и ultra-rapid UART rearm coverage частичны; actual 1мГц trace 1.261s не 1000s waveform. Ни hardware, ни upload не выполнялись.
