# Target validation: десять выходов и независимый worker

01.12.2026. Единственный target executor — Galileo. Выполнены согласованные изменения: атомарная замена временного бинарника, подготовка недостающих kernel loopback nodes через проверенный root helper, короткий прогон реального production `--worker` с SV105 и десятью клиентами. Пакеты, сетевые настройки, Arduino, USB-питание/reset/unbind, udev/ACL/sudoers/polkit и чужие процессы не изменялись.

## Итог

**PASS:** десять настоящих устройств `/dev/video40`…`/dev/video49` созданы/переиспользованы; реальный Go service worker одновременно передал SV105 десяти независимым FFmpeg-клиентам. Закрытие production service.Client (тот же detach, который вызывает GUI) оставило worker и потоки работающими; предпросмотр перестал вычисляться и кодироваться. Повторное подключение использовало тот же worker и тот же однократный захват.

Перед работой (23:24:59+03) fuser source/metadata/выходов был пуст, camera-split/physical FFmpeg процессов и production worker sockets не найдено. Поэтому существующую пользовательскую сессию не останавливали. На target графическое окно не открывалось; реальный backend/worker проверен headless, desktop ранее отдельно проверен локально.

## Deployment и подготовка

В `/tmp/camera-split-smoke-s_0wehjr/camera-split` атомарно заменён binary через промежуточный файл и rename. Это не завершает старый процесс, если он ещё держал бы предыдущий inode. Новый binary: **32662632 bytes**, SHA256 **afe38295a68dc18fe28758a0ad46144d65a14ff2adec97d77b05181b42afbdb5**. SHA после копирования совпал, `--version` вернул `camera-split dev`. Tycho подтвердил прежние112GLIBCimports/DT_NEEDED/maxGLIBC2.38 для target2.39.

В23:27:00 выполнено:

```sh
sudo -n -- /tmp/camera-split-smoke-s_0wehjr/camera-split --prepare-outputs=10
```

Существующий v4l2loopback0.15.3 не выгружался и не перезагружался. DynamicADD создал8 недостающих nodes42…49, существующие40/41 переиспользованы. Labels — строго camera-split-1…camera-split-10, exclusive caps, пользовательские RW права через существующие системные правила. Затем тот же helper вызван второй раз: возвращён тот же пул10, дополнительных nodes нет. Так проверен путь dynamicADD за пределами initial module parameter MAX_DEVICES8. Права устройств не менялись.

## Реальный service/worker тест

Окно: **23:28:05.252308–23:28:12.060184+03**, Go test **5.71s**, exit0. Использованы отдельные временные XDG_RUNTIME_DIR и XDG_STATE_HOME внутри `/tmp/camera-split-smoke-s_0wehjr`, чтобы проверка не управляла production worker пользователя. Worker запущен production `service.ConnectOrStart` как отдельный unprivileged процесс `camera-split --worker`, без GUI/Display.

Источник: SV105 by-id capture, MJPG640×480 requested30FPS. Controls ни разу не записывались; фактические исходные manual exposure300/gain100/dynamicFPS0 сохранены.

| Проверка | Результат |
|---|---|
| Worker | PID3816212, CaptureStarts1 |
| Реальные дочерние процессы worker | В `/proc` наблюдалась ровно1 FFmpeg physical capture +10 FFmpeg output producer |
| Выходы | video40…49, десять разных kernel devices |
| Клиенты | 10 concurrent FFmpeg consumers; каждый получил30 декодированных кадров YUYV640×480,614400bytes/frame,rc0,stderrпуст |
| Общий upstream | 29 различных MD5 одновременно присутствуют у всех10 клиентов |
| После detach/Close клиента | Worker running; за3.4s InputFrames9→42 и каждый output Frames9→42 |
| Preview без клиента | PreviewEnabledfalse, PreviewFrames6→6, PreviewEncodes5→5 |
| Reconnect | Тот же PID3816212 и CaptureStarts1; новый физический захват не запущен |
| Активный pool | `EnsureOutputPool(10)` при CAPTURE-busy outputs успешен без административной подготовки/создания новых nodes |
| Explicit Stop | 65.427777ms, state stopped, LastErrorпуст |
| Counters | 42 input,42 на каждом из10 outputs, Go queue drops0 |
| Завершение test worker | Isolated daemon shutdown; его socket и `/proc/PID` исчезли; worker logпуст |
| Освобождение | Source/metadata/все10выходов: fuserпуст,rc1 |
| Сохранение nodes | Все10 kernel devices остались после explicitStop и после daemon shutdown |
| Восстановление source | YUYV640×480@30; полный `v4l2-ctl --all` snapshot до/после байт-в-байт равен; controls совпали |
| Kernel | Только известный reset ДРУГОЙ Logitech-ветки usb3-3.4.3; нет USBerror/disconnect/over-current/failed и нет reset target/upstreamSV1053-5… |

После теста внешний redundant `--stop-worker` вернул отсутствие isolatedsocket, потому что harness уже штатно завершил свой worker. Это ожидаемый повторный cleanup, не провал потока. Принудительного убийства worker не потребовалось.

## Практические ограничения

В этой короткой серии actual host-arrival FPS **9.7743**, а не requested30. Причина ограничения не локализована; не приписывать её CPU, камере или USB без дальнейшего измерения. Ранее были другие значения при другой серии/нагрузке. Тест подтверждает десять действующих выходов и продолжение потока, но не гарантирует30FPS на10выходах, длительную устойчивость, максимальные разрешения или отсутствие USB/V4L2 потерь до Go. Нулевые Go queue drops относятся только к очередям приложения.

Frame timestamps — получение декодированного кадра хостом, не sensor timestamps. Мощность/энергопотребление не измерялись; стабильные preview counters подтверждают выключение preview обработки/кодирования, а не количественную экономию ватт. Совместимость с10FFmpeg-клиентами не заменяет проверку конкретных будущих INDI/PHD2/браузерных программ.

Kernel devices сохраняются при закрытии GUI и worker, пока загружен модуль; автозагрузку после reboot не настраивали. Реальный живой поток продолжался после detach, а затем намеренно остановлен отдельной командой для завершения проверки: произвольный захват после теста не оставлен.

## Оставшееся состояние

- Модуль v4l2loopback остаётся загруженным; nodes40…49 готовы, без producer после cleanup.
- Production GUI/worker пользователя не запускались и не завершались.
- Актуальное приложение находится в `/tmp/camera-split-smoke-s_0wehjr/camera-split`.
- Там же оставлен gated harness `camera-split-service-integration.test`,6127834bytes,SHA256 `5efc97560e38b9dc1ebb0cf24eea75352663e34e63cc636b0f560ee64313dbaf`.
- Временные runtime/state папки — `runtime-service` и `state-service`; socketудалён, lock/logфайлы могут оставаться, worker.logпуст.
- Ничьи процессы не убивались. Камера свободна, исходный формат и controls восстановлены.

## Артефакты

Каталог `target-smoke/` содержит initial-inventory.jsonl, deployment.json, prepare-ten.jsonl (оба реальных CLI helper вызова), service-hardware-run.jsonl, service-hardware-test.stdout.log,10файлов consumer-NN.framemd5, summary.json, точные SSHargv/remote scripts в *-command.json и run-service-hardware-remote.py. stderr записаны в JSON/отдельный лог. Guarded harness — apps/camera-split/internal/linux/jumper_service_integration_test.go; без CAMERA_SPLIT_HARDWARE_SERVICE_TEST1 он SKIP.
