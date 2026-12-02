# Camera Split: требования к исправлениям

Дата: 01.12.2026. Источник — уточнения пользователя после первой работающей версии. Это текущий объём; [первый build-пакет (FIRST)](../2026-12-03-mega-cleanup/history.md) остаётся историей.

| ID | Требование | Приёмка / граница |
|---|---|---|
| F1 | Устранить русскую ошибку `(Select one)` / Fyne Translation failure | Добавить отсутствующий ключ русского каталога приложения до создания Select; свежий RU-процесс без ошибок, язык/логирование не подменять |
| F2 | Выбирать до 10 потоков и готовить пул при запуске | Селектор 0–10; startup проверяет/добавляет недостающие owned outputs; существующие активные узлы не удаляются |
| F3 | Сохранять устройства после закрытия окна | GUI-close не удаляет loopback nodes и не выгружает модуль; reboot/autoload не заявляются |
| F4 | Сохранять живой поток при закрытом GUI | Capture/output принадлежат отдельному worker; detach и reconnect не открывают source повторно |
| F5 | Уменьшать лишнюю нагрузку без GUI | GUI polling/rendering прекращается, preview conversion/JPEG не растут; capture/decode для outputs продолжаются. Это функциональный counter proof, не CPU benchmark |
| F6 | Различать остановку потока и daemon | UIStop закрывает capture/outputs, worker остаётся idle; --stop-worker завершает worker, но не удаляет узлы |
| F7 | Оставить GUI/worker непривилегированными | Root разрешён только отдельной ветке --prepare-outputs=1..10; подготовка использует существующие sudo-n права или системный pkexec prompt, без новых policy |
| F8 | Не скачивать лишние зависимости на jumper | Используется существующий v4l2loopback 0.15.3 и bundled helper с ADD ioctl; новые utility/kernel/build пакеты не нужны |
| F9 | Сохранить single capture и независимый bounded fanout | Один source open, N outputs с очередями 1; source/writer error завершает сессию согласно прежней стратегии |
| F10 | Сохранить нативный desktop UI и controls boundary | Go/Fyne/X11; физические controls не проксируются виртуальным клиентам; demo отдельно от реального worker |

## Подготовка outputs

Драйвер принимает не более 8 устройств в начальном массиве загрузки; поэтому десять не создаются подстановкой `devices=10`. Helper использует имеющийся control endpoint и динамический V4L2_LOOPBACK_ADD, добавляет отсутствующие `camera-split-1..10`, переиспользует существующие узлы. Возможность ioctl и версия драйвера исследованы профильным исполнителем; фактическое создание 10 nodes подтверждается только target-отчётом. Никаких unload/remove на GUI-close.

При отказе/отмене административной подготовки пользователь сохраняет доступ к уже доступному N и preview-only; недоступный N не запускается. Не обещать ровно 10readers у одного узла: это отдельное ограничение драйвера.

## Разделение доказательств

Локальные unit/race/vet, свежий RU-процесс, отдельный same-binary headless demo-worker и counters freeze проверены. Native WM_DELETE/reconnect прошли. Первоначальное визуальное предположение о чёрной панели отклонено после независимого сравнения исходных пикселей: crops running/reattached/послеresize идентичны; UI-исправление по этому предположению не требовалось. Целевой production service/worker с 10 real clients проверен Galileo:10 nodes,10×30 валидных кадров,29 различных общих MD5; detach/preview-freeze/reconnect без повторного capture прошли. Это новый отчёт, не перенос старого двухклиентского PASS.

ABI preflight текущего бинарника прошёл без новых runtime-пакетов: SHA256 `afe38295a68dc18fe28758a0ad46144d65a14ff2adec97d77b05181b42afbdb5`,32662632 байт (31.15 MiB), max GLIBC 2.38≤target 2.39. ABI не подменяет реальные target GUI/worker/video тесты.

## Границы target PASS

Подготовка 10 outputs выполнена тем же bundledroot CLI, повторная подготовка идемпотентна. Worker/headless video проверены с реальной SV105; пользовательский native GUI на jumper не открывался. Сохранение после detach подтверждено, но поток затем намеренно остановлен/workershutdown для cleanup. Devices остаются, reboot persistence/autostart не настроены. Actual9.7743 FPS в коротком 10outputтесте приrequested 30 не является promised30 FPS или CPU benchmark, причина ограничения неизвестна. Source controls не записывались, snapshot восстановлен byte-exact. Длительная устойчивость и аппаратная запись controls остаются отдельными проверками.
