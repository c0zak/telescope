# Mega STEP+pins — scoped local SIM PASS

Начинать с [STATE.md](STATE.md). Canonical firmware 1.3.0 ELF 0843 —27/27 functional AVR SIM, native/SAN 4 и source/disassembly review PASS. Host 1.3.0/WASD 0.2.3 local build/SIM PASS в своём объёме. **CachedTelemetry 2 PASS/1FAIL остаётся unresolved; общий проект не объявлен полностью закрытым. Hardware/upload не выполнялись.**

- [decisions.md](decisions.md), [pinplan source status](../2026-12-03-mega-pinplan/pinout.md).
- [Firmware implementation](firmware/implementation.md), [candidate/ELF/HEX binding](firmware/candidate.json), [compiler ordering fix](firmware/critical-section.md), [калиброванная v3-модель](firmware/spike.md).
- [Host/profile evidence](host/implementation.md), [canonical builds/ABI/CLI и CPU comparison](build/README.md).
- [Independent27-case report](testing/validation.md), [exact inputs/results](testing/final-acceptance.json), [testing status](testing/status.md), [review](review.md): конкретные workloads и ограничения; не физические измерения.
- [Cleanup STATE](../2026-12-03-mega-cleanup/STATE.md) — frozen snapshot до реализации, не нынешний outcome.

NormalTimer SET→hardware CLEAR→rearm, Timer1 DDS сохранён. NTC/heaterPWM reserve only, no thermalAPI. Final matched v3 IRQ fraction 39.2538→44.1750%(+4.9212п.п.): CPU improvement не заявляется. Near-rise subcycle/rearm coverage и representative1мГц proof ограничены явно в STATE. Старые drafts/v2 metrics не подменяют final evidence.

[Canonical v3 CPU comparison](build/cpu-summary.md), [run manifest](build/cpu-v3-run-manifest.json), [canonical firmware build](build/firmware-binaries.json). Final ELF/HEX byte-identical владельческому candidate; v2 CPU comparison не текущий результат.
