# Camera Split: артефакты разработки 01.12.2026

**Локальная сборка и проверки завершены:** native x11 build, full package tests, full race, vet, активный native demo под Xvfb — PASS. Статический ABI preflight точного бинарника для jumper — PASS. На jumper real production engine/Linux-backend проверен с SV105 и двумя v4l2loopback-клиентами: PASS. Нативное окно на jumper не открывалось; GUI проверен локально.

| Артефакт | Содержание |
|---|---|
| [requirements.md](requirements.md) | Требования, критерии приёмки и пределы закрытого короткого аппаратного теста |
| [implementation-notes.md](implementation-notes.md) | Итоговая архитектура, контракты, метрики, ограничения и продолжение |
| [environment.md](environment.md) | Локальные build-пакеты, версии, фактические команды/footprint; владелец Tycho Brahe |
| [jumper-runtime.md](jumper-runtime.md) | Read-only исходная инвентаризация target перед разрешённой загрузкой loopback-модуля |
| [binary-compatibility.md](binary-compatibility.md) | Статический ABI preflight актуального checksum для jumper: PASS, история rebuild сохранена |
| [target-validation.md](target-validation.md) | Реальный Go engine/SV105→два outputs→два клиента, restore, история abort/retry |
| [target-smoke/summary.json](target-smoke/summary.json) | Машиночитаемые результаты клиентов и engine |
| [validation.md](validation.md) | Фактические тесты/build/race/vet/native smoke и логи; владелец Halley |
| [review-vera-rubin.md](review-vera-rubin.md) | Независимое ревью исходников и границ проверки |
| [preview.png](preview.png) | Headless software UI screenshot с синтетикой |
| [validation-smoke.png](validation-smoke.png) | Software UI lifecycle с двумя simulated sinks |
| [validation-native-active.png](validation-native-active.png) | Реальное Fyne/GLFW окно --demo под Xvfb после Start, N=0 |

Программа: [apps/camera-split/README.md](../../apps/camera-split/README.md). Локальный бинарник: `apps/camera-split/bin/camera-split` (32449488 байт/30.95 MiB), `--version`: `camera-split dev`.

Runtime на jumper и local development разделены в документации. На target не устанавливались Go/GCC/headers/GUI build-пакеты: необходимые runtime уже имелись. Подготовленный бинарник находится в `/tmp/camera-split-smoke-s_0wehjr/camera-split`; существующий module загружен, `/dev/video40/41` доступны пользователю. Boot-конфигурация/udev не менялись.

Аппаратный тест 5.30 s: source MJPG 640×480requested 30/exposure 300/gain 100→actual 16.6832 FPS; клиенты 40/60 валидных кадров,40 различных совпавших MD5. После завершения первого второй продолжил; Stop 55.7ms,3 FFmpeg producers reaped, fuser пуст; исходный формат/controls snapshot восстановлен byte-exact. Source controls намеренно не записывались.

Первая попытка прервана до capture и сохранена; оба kernel-окна содержат reset другой Logitech-ветки, без ошибок целевого SV105-тракта. Устранение reset discovery-правкой не доказано. Короткий pipeline PASS не доказывает target GUI, аппаратную запись controls, N>2, длительную устойчивость или все modes. Исторический осмотр jumper сохранён в [hardware-артефактах](../2026-12-01-jumper-hardware/README.md).

Репозиторий локальный, remote не настроен; commits/push/pull/MR в рамках задания не выполняются.
