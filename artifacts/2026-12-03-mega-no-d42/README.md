# Mega 1.3.0 no-D42: 7 scoped local SIM PASS

**D42/PL7 unused, startup HIGH/.init3/reservation удалены.** nFAULT каждого DRV8825 имеет собственный4.7кОм pull-up к штатному 5V, не к GPIO. RA45/DEC2, EN24/27, FOCUS/NormalTimer/API unchanged; NTC/PWM — резерв.

[STATE.md](STATE.md), [7-case independent report](testing/validation.md), [inputs/results](testing/final-acceptance.json), [firmware/source/binary binding](firmware/candidate.json), [implementation](firmware/implementation.md). Fresh ELF 74d53f…12344/HEX f2f940…55e5c, Flash 32994/static SRAM 1286, version 1.3.0.

Default/input latch0/1 и четыре foreign DDR7×latch состояния сохранены без writes, связанные smoke/finite/ceiling/FOCUS/STOP cases PASS. Это **не physical LOW, voltage или hardware proof**. Native board-map PASS отдельно. Старый [0843 full27/CPU](../2026-12-03-mega-step/README.md) — historical with-D42 baseline; новый full27/Go/UI/CPU rerun не выполнялся. CachedTelemetry unresolved не закрывается этой правкой.

Version 1.3.0 сохранена для ещё не развёрнутого STEP candidate. Git/SSH/device/reset/upload/hardware действия документационным этапом не выполнялись; новый candidate не загружен.
