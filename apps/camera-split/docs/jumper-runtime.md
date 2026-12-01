# Camera Split на jumper: runtime

Текущий вариант использует отдельный пользовательский worker и до 10 outputs. [Текущий fixes-пакет](../../../artifacts/2026-12-01-camera-split-fixes/README.md) отделён от первого двухклиентского build. Реальный production service/worker проверен с SV105 и 10 независимыми клиентами; [target-report](../../../artifacts/2026-12-01-camera-split-fixes/target-validation.md) отделён от первого двухклиентского build.

## Минимальные зависимости

На jumper уже подтверждены Ubuntu 24.04.5 LTS x86_64/glibc 2.39, ffmpeg 6.1.1-3ubuntu5, v4l2-ctl 1.26.1, runtime GL/X11 и существующий v4l2loopback 0.15.3. Go/GCC/development headers, новые kernel/utility packages на jumper не нужны. Нативное окно использует X11/XWayland, worker может работать без DISPLAY.

Текущий локальный бинарник: SHA256 `afe38295a68dc18fe28758a0ad46144d65a14ff2adec97d77b05181b42afbdb5`,32662632 байт (31.15 MiB). [ABI preflight](../../../artifacts/2026-12-01-camera-split-fixes/binary-compatibility.md):112 GLIBC imports совпали с ранее проверенными на target, max 2.38≤2.39, DT_NEEDED не изменился. Новых обязательных runtime-пакетов не выявлено. Это проверка конкретного бинарника, не всех последующих rebuild.

## Запуск и жизненный цикл

GUI запускается обычным пользователем из его графического desktop-сеанса. Бинарник присоединяется к существующему worker или создаёт отдельный same-binary `--worker`. Физический capture начинается после «Запустить». На старте проверяется pool 10; отсутствующие устройства helper добавляет с отдельными admin-правами, при необходимости появляется системный запрос авторизации. Окно/worker от root отвергаются.

Готовый временный бинарник уже размещён на jumper. Команды из desktop-терминала:

```sh
/tmp/camera-split-smoke-s_0wehjr/camera-split
/tmp/camera-split-smoke-s_0wehjr/camera-split --worker-status
/tmp/camera-split-smoke-s_0wehjr/camera-split --stop-worker
```

`--worker-status` выводит JSON, не открывает окно и не активирует preview. `--stop-worker` останавливает streams и daemon, не удаляя loopback nodes. UI-кнопка «Остановить» завершает только capture/outputs, daemon остаётся idle. Закрытие GUI только detach: живой поток и devices продолжаются. Повторный запуск GUI показывает ту же конфигурацию/статистику без повторного source-open.

После аппаратной проверки nodes40…49 остались, потоки и изолированный test worker штатно остановлены, source/metadata/outputs свободны поfuser. Исходный YUYV640×480@30 и полный snapshot/controls восстановлены byte-exact. Production GUI пользователя не открывался и его процессы не завершались.

## Пул устройств и привилегии

Приложение использует bundled `--prepare-outputs=10` helper с уже установленным драйвером, без загрузки дополнительных utilities. Существующие owned outputs сохраняются, недостающие добавляются динамически. GUI пробует существующий `sudo -n` доступ к фиксированной команде, затем `pkexec` при необходимости; пароли приложение не читает и policy не устанавливает. Отмена сохраняет preview-only и уже доступные outputs. Подробнее: [linux-setup.md](linux-setup.md).

Устройства и streams сохраняются после закрытия окна; device nodes не удаляются и модуль не выгружается при detach/Stop/worker shutdown. Постоянная boot/systemd/autostart/udev-конфигурация не создаётся. После перезагрузки/выгрузки модуля pool надо подготовить вновь; временный бинарник в `/tmp` может быть удалён системой.

## Ресурсы без окна

Capture и необходимое декодирование для outputs продолжаются. Preview RGBA/JPEG и GUI-rendering прекращаются после нормального detach, при аварии GUI lease истекает примерно через 3s. Локально counters freeze подтверждён в отдельном headless процессе при продолжающемся capture 10 streams; это функциональная проверка, не измерениеCPU %. Сохраняются ограничения кадров/FPS/error flags, описанные в [README](../README.md).

[Разработка](development.md) и фактический footprint локальной установки не относятся к runtime на jumper. Текущие target worker/10 outputs результаты подтверждены отдельно; пользовательское GUI на jumper не открывалось. Старый двухклиентский PASS сохранён как история.

## Аппаратные доказательства и ограничения

На jumper bundled root CLI --prepare-outputs=10 добавил 8nodes к существующим 2 через dynamicADD. Повторный вызов возвратил тот же pool; busy-pool Ensure10 также прошёл без root-helper/adminprompt. Ни права устройств, ни пакеты/policy/udev не менялись.

В окне 23:28:05.252308–23:28:12.060184+03 production worker PID 3816212 владел 1 capture+10 writers. Каждый из 10 клиентов получил 30 валидных YUYV640×480 кадров по 614400 bytes,29 различных MD5 общие всем. После client detach за 3.4s InputFrames/каждыйoutput9→42, preview Enabled false/Frames 6/Encodes 5 не менялись. Reconnect — тот жеPID/CaptureStarts 1. ExplicitStop 65.43ms, isolatedShutdown удалилPID/socket;10 nodes остались.

Actual host FPS 9.7743 в этой короткой серии приrequested 30: причина не локализована, это не steady-state performance benchmark и не гарантия 30 FPSна 10 выходах. Kernel сохранил reset другой Logitech-ветки, без ошибок/reset целевой SV105-ветки. Controls намеренно не записывались; полная аппаратная запись controls, длительная устойчивость и target GUI отдельно не проверены. Мощность/CPU % не измерялись.
