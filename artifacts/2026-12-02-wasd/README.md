# WASD: артефакты 02.12.2026

**Статус: frozen implementation, full tests/race/vet и synthetic acceptance PASS; toolkit Fyne2.8.3/X11 выбран.** Восемь обязательных native cases Ubuntu/KWin X11 PASS. Полный harness rc1 на дополнительном modal-close fixture; native modal close/WM_DELETE NOT PERFORMED. Synthetic проверки не подменяют real gate. Backend findings исправлены; окончательные source-consistent tests12.278с/race13.486с/vet0.319с EXIT0. 20 acceptance и 7 содержательных UI tests PASS; optional PNG test skipped, owner PNG сохранён отдельно. Native build/ABI audit и target CLI-only staging PASS. Итоговое main GUI окно на target не запускалось; physical movement NOT PERFORMED. Движения монтировки не разрешены.

- [toolkit-ui-tests.md](toolkit-ui-tests.md): current main UI local wrapper/race проверки; screenshot не target native proof.
- [Native-case mapping](toolkit-required-case-mapping.json): восемь обязательных PASS и отдельно failed supplementary modal-close fixture без изменения raw summary.
- [toolkit-gate.md](toolkit-gate.md): реальный Ubuntu gate, ограничения и история попыток; не hardware/motion.
- [environment.md](environment.md), [deployment.md](deployment.md): локальный existing build набор и minimal target runtime result.
- [validation.md](validation.md): authoritative final tests/race/vet и 20 acceptance PASS, включая actual Mount simulator и stream regressions.
- [decisions.md](decisions.md): утверждённые правила ARM/manual allow/lease/input/stale state/toolkit.
- [requirements.md](requirements.md): критерии и уровни подтверждения.
- [Приложение](../../apps/wasd/README.md), [WASD.md](../../WASD.md).
- [Runtime и CLI preflight](../../apps/wasd/docs/jumper-runtime.md): target зависимости отдельно от build; audit/CLI preflight PASS, main GUI не запускалось.

Итоговые отчёты code/UI/validation/environment владельцев добавляются после появления реальных evidence paths. Mount Service API/generated protobuf и firmware не изменяются. Исторический stationary Mount Service PASS не является испытанием WASD или движений.

Final binary: `98938b116f8fa618cd9a8b4f2dc6e4b4a9c864f20c99972b2aeaf8abe0eca863`,38019280 bytes, version0.1.0-dev. [Identity](raw/build-final-identity.json), [ABI manifest](raw/build-current-manifest.json), [target CLI stage](raw/target-stage-result.json). Target `/tmp/eq3-wasd-cli-stage-0ay1ut4i/wasd`; SHA совпал,15 runtime libraries/ldd/help/version PASS без DISPLAY/API/Serial. GUI dynamic CGO1, не static; новых target packages нет. Toolkit gate, software acceptance и target CLI preflight — три отдельных доказательства, не испытание движения.
