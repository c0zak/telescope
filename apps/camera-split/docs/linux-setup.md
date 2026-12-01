# Подготовка пула Camera Split

Текущий GUI при запуске проверяет pool из 10 owned virtual cameras. Это отдельная подготовка устройств, не автоматический старт capture. Уже имеющиеся active outputs своего worker сохраняются; удаление/выгрузка на закрытии окна не выполняются.

## Обычный путь

Окно и worker непривилегированные. При полном пуле helper не вызывается. Если nodes не хватает, GUI/service пробует существующее `sudo -n` право, затем стандартный `pkexec` admin-диалог; пользователь может отменить. Программа не создаёт sudoers/polkit rules и не читает пароль. Недоступный N блокирует Start, но доступный меньший N и N=0 остаются.

Точная административная ветка того же бинарника:

```sh
# Только отдельная разрешённая подготовка: GUI/worker от root не запускаются.
sudo -n -- /absolute/path/camera-split --prepare-outputs=10
```

Для helper допустимо 1..10; смешивание с --worker/--stop-worker/--worker-status/--demo,0/отрицательные/>10 значения и вызов без root отвергаются. При обычном GUI запуске fixed helper invocation формирует сам service; выбирать arbitrary command через GUI нельзя.

## Почему не devices=10

На установленном v4l2loopback 0.15.3 начальный массив устройств ограничен 8. Десять создаются через существующий control endpoint и динамический ADD ioctl, а не командой `modprobe … devices=10`. Используется код приложения; скачивать v4l2loopback-ctl или новый драйвер для этого не нужно. [Исследование/проверки](../../../artifacts/2026-12-01-camera-split-fixes/README.md).

Имена owned pool — `camera-split-1`…`camera-split-10`. Подготовка переиспользует существующие owned nodes и добавляет только отсутствующие. Занятые чужие устройства не становятся output по номеру `/dev/videoN`. На jumper helper уже добавил 8 недостающих nodes без module reload: полныйpool `/dev/video40`…`/dev/video49`, labels1…10. Второй CLI-вызов идемпотентен, active-busy Ensure10 не повторяет root-helper. [Target-report](../../../artifacts/2026-12-01-camera-split-fixes/target-validation.md).

Виртуальный драйвер имеет собственные служебные controls; physical exposure/gain через него не проксируются. До 10 outputs приложения — не обещание неограниченного числа readers каждого узла.

## Сохранение и остановка

Закрыть окно — detach, streams и nodes остаются. UIStop — остановить streams, worker и nodes остаются. `--stop-worker` — завершить daemon, nodes остаются. Это не reboot persistence: постоянная загрузка модуля/systemd/autostart/udev не настраивается. Без GUI preview conversion/JPEG отключаются, необходимый capture/outputs продолжаются.

## Физический источник

Выбирайте capture-node по фактическим capabilities; metadata-node не является изображением. Существующие by-id предпочтительны при проверке идентичности/однозначности, `/dev/videoN` может меняться. Исторический адрес SV105: [devices.json](../../../artifacts/2026-12-01-jumper-hardware/devices.json). Жёсткого значения этого адреса в приложении нет.
