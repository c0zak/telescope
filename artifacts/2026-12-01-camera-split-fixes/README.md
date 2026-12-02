# Camera Split: текущие исправления 01.12.2026

**PASS:** русский Fyne placeholder исправлен; startup pool до 10 outputs; отдельный непривилегированный worker сохраняет поток после закрытия окна и отключает ненужный preview. Локальные tests/race/vet, RU-regression, native close/reattach, same-binary detached-worker и ABI preflight прошли. Новый target service/worker/SV105→10 clients прошёл короткий аппаратный тест.

- [validation.md](validation.md): local tests/race/vet, native close/reconnect и разбор ложного визуального сигнала.
- [target-validation.md](target-validation.md): root preparation10 nodes, production worker/10 clients, detach/preview freeze и cleanup.
- [target-smoke/summary.json](target-smoke/summary.json): машинные результаты аппаратной серии.
- [outputs-research.md](outputs-research.md): driver limits/ABI, dynamicADD и local provision fixtures.
- [review-vera-rubin.md](review-vera-rubin.md): независимое ревью.
- [requirements.md](requirements.md): требования пользователя и границы приёмки.
- [service.md](service.md): CLI, worker/IPC/preview lease, headless/process доказательства; владелец Cassini.
- [localization.md](localization.md): причина RU-ошибки, исправление, свежий процесс и UI-тесты; владелец Hubble.
- [preview-10-outputs.png](preview-10-outputs.png): software UI с десятью simulated sinks, не физические устройства.
- [binary-compatibility.md](binary-compatibility.md): текущий checksum/ABI preflight; владелец Tycho Brahe.

Текущий бинарник: `apps/camera-split/bin/camera-split`, SHA256 `afe38295a68dc18fe28758a0ad46144d65a14ff2adec97d77b05181b42afbdb5`,32662632 байт (31.15 MiB). GUI и --worker работают от пользователя; только --prepare-outputs разрешён root. Никакой постоянной systemd/autostart/sudoers/polkit конфигурации не создаётся.

Инструкции: [приложение](../../apps/camera-split/README.md), [runtime на jumper](../../apps/camera-split/docs/jumper-runtime.md), [разработка](../../apps/camera-split/docs/development.md).

[Первоначальный build/двухклиентский аппаратный PASS (FIRST)](../2026-12-03-mega-cleanup/history.md) и [hardware-инвентаризация](../2026-12-01-jumper-hardware/README.md) сохранены без переписывания истории. Они не подтверждают десять физических clients или новый worker.

TargetPASS:10kernel nodes40…49 созданы/переиспользованы;10 клиентов×30 valid YUYV640×480,29 common unique MD5. Detach3.4s: input/alloutputs9→42, previewFrames 6/Encodes 5frozen; reconnectsame PID/source open 1. Observed9.7743 host FPS приrequested 30 не является гарантией 30 FPS. Stop 65.43ms+Shutdown очистилиtestPID/socket/fuser, nodesостались, camera snapshot byte-exact restored. KernelotherLogitechreset preserved/no targetreset; причина reset не объявляется исправленной.

Предварительное предположение о чёрной панели native reattach отклонено по независимым raw pixel crops: running/reattached/послеresize имеют одинаковый SHA256 `26ab8bfefe0efd190dd5f813482265b4a901dfa91aee9dc7f95c92ed2785e225` и mean39.0545. Это false visual alarm presentation-tool, не исправленный дефект приложения; исходная история сохранена в validation. Неподтверждённая refresh-правка не входит в итоговый код.
