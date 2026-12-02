# Mega 2560 Rev3: перенос и доказательства

**Контракты/source profiles готовы; scoped identity/race PASS. Current Mega ELF/resource/full-suite/local build PASS; независимое review PASS.** Пользователь подтвердил Mega 2560 R3 и разрешил перенос только на синтетике. Ни Mega, ни Serial/target не открываются, загрузки firmware и аппаратных испытаний нет.

- [decisions.md](decisions.md): канон board/version/compatibility/HAL/границ.
- [API.md](API.md): точные closed profiles и неизменная API semantics.
- [wiring.md](wiring.md): external labels/internal mapping, без аппаратного proof.
- [go-profiles.md](go-profiles.md): source contract и focused checks владельца backend.
- [implementation-kepler.md](implementation-kepler.md): final20/20 actual Mega ELF, resource limits и preserved fixture history.
- [validation.md](validation.md): authoritative6Go checks,85inputs/source consistency и private-service acceptance.
- [binaries.md](binaries.md), [environment.md](environment.md), [deployment.md](deployment.md): local exact builds/CLI/ABI, NOT deployed.
- [review.md](review.md): независимый final PASS, только SYNTHETIC prepared/NOT uploaded.
- [requirements.md](requirements.md): критерии и уровни доказательств.
- [Прежний Uno FOCUS пакет](../2026-12-02-focus/README.md): immutable baseline, не Mega proof.

Firmware 1.2.0/proto1/MEGA2560, Mount/mountctl 1.2.0, WASD 0.2.1 — целевой комплект. Actual contracts, current ELF/binaries и измерения зафиксированы владельцами; ссылки ниже. Mega1280 не поддерживается. Фактический Mega by-id/разводка/электрические тайминги UNKNOWN до отдельно разрешённого аппаратного этапа.

## Итог локальной подготовки

Firmware 1.2.0/protocol 1/MEGA2560: **20/20 actual Mega ELF AVR SIM PASS**, включая instruction-boundary GPIO/UART/ISR сценарии. [Firmware report](implementation-kepler.md), [exact release manifest](raw/firmware-release-manifest.json), [AVR summary](raw/firmware-avr-release-summary.json). ELF `8820579e86ff5789e1403d28153ef6f92005460ad93fb1fb8b0120854df6170d`, app HEX `fa89d27ff6c16bb576f3646b11fa6350b3cbef0f6538f60fc2b25f81d620c7ec`.

Flash 30848/253952 байт, static SRAM 1260/8192 байт; observed stack 421 байт/min gap 6510 байт. Максимальный наблюдавшийся ISR 1477/2048 cycles включает injected fault path; loaded STATUS 406.613мс. Это measurements исследованной SIM матрицы, **не WCET/formal stack bound и не физическая GPIO/USB/механическая проверка**. Фазы на трёх портах оцениваются после завершённого обновления; отдельные port-write traces сохранены, simultaneous physical coil switching не заявляется.

Mount tests 7.869с/race 10.040с/vet 0.294с, WASD tests 24.780с/race 27.690с/vet 0.322с — все EXIT0;85 Go/proto/config inputs unchanged.43 Mount/25 WASD acceptance включают 9 настоящих private Unix cross-layer cases с текущим Mega --simulate, exact INFO до mutations и negative/held INFO guards. [Validation report](validation.md), [source consistency](raw/validation-source-consistency.json). Optional PNG skip не скрывает пропущенную acceptance: GUI-owner evidence отдельное, новые реальные Ubuntu события не выполнялись.

[Host binaries](binaries.md): Mount/mountctl 1.2.0, WASD 0.2.1, exact 3 SHA, local build/ELF и 6 safe CLI PASS. Mount/mountctl static CGO0, WASD dynamic CGO1 с historical ABI preflight; новой target inventory/ABI-runtime проверки нет. [Environment](environment.md), [deployment](deployment.md)=NOT PERFORMED, [review](review.md) — независимый verdict.

Никакой upload/Serial/SSH/reset/target staging/GUI/движений. Новые версии **подготовлены только локально**, реальные Mega USB identity/by-id и wiring UNKNOWN. Первый аппаратный шаг требует нового явного GO, не выполняется автоматически после software PASS.
