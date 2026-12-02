# WASD focus/ARM: UI correction

## Разделение причин

Пользователь сообщил startup-сообщение «Окно потеряло фокус», неработающий ARM и неактивное разрешение ручного управления. Read-only target-диагностика выполнена владельцем backend, не владельцем UI: служба READY, состояние свежее, пределы подтверждены, **FAULT=ESTOP, armed=false**, обе оси отключены. ESTOP является самостоятельным законным препятствием для ARM/manual; исправление UI его не снимает.

Дополнительно найдены две программные причины:

1. `OnStarted → Focus(pad)` может выполняться до native Foreground. `padFocus(true)` при ещё неизвестном `windowFocused=false` записывает focus-loss reason. Последующий Foreground делает `Focused=true`, но прежняя reason-строка сохраняется. Локальная read-only overlay-проверка воспроизвела одновременно `Focused=true` и прежнее сообщение. Здоровое confirmed состояние при этом само по себе не блокировало кнопки.
2. Реальный ARM action вызывал backend `actionGuard`, требовавший ручной pad-focus. Клик по кнопке освобождает pad-focus, поэтому ARM мог быть тихо отклонён как obsolete. Эту backend-причину исправил Cassini, отдельно от UI. Первоначальное утверждение владельца UI, что ARM не зависит от focus, было неполным: оно не учитывало вложенный `actionGuard` и отозвано.

## Минимальные изменения UI

- Текущий `Service.Fault` всегда отображается в строке состояния. ESTOP/другой fault получает приоритет над прежним input-focus reason и явно объясняет блокировку ARM/manual.
- ARM визуально недоступен при известном fault/недостоверном состоянии. STOP/ESTOP остаются доступны.
- UI запоминает, что native window-focus действительно был получен. Неизвестный initial focus и перенос focus внутри окна больше не выдаются за реальную потерю окна; подлинный последующий FocusLost по-прежнему показывается.
- Изменяется только представление reason. Backend state, manual allow, leases и реальные состояния контроллера этим представлением не меняются.
- ClearFault-кнопка не добавлялась; fault не очищается, ARM/ENABLE/движение не запускаются автоматически.

## Regression first

До UI patch запущены три новых теста. Результат **exit1**:

```text
TestControllerFaultTakesPriorityOverStaleFocusMessage FAIL
  header: ... ARM: false
  reason: Окно потеряло фокус: требуется новое разрешение
  controller fault masked
TestInitialPadBeforeForegroundDoesNotReportRealWindowLoss FAIL
  initial unknown focus is presented as an actual window loss
TestActualARMButtonWithPadFocusLostDispatchesExactlyOnce PASS
```

Последний тест уже использовал сохранённое отдельное backend-исправление Cassini. Он использует настоящий `control.Controller` и synthetic Transport: сначала реальный pad-focus снимается переводом в ARM button, затем выполняется Tap; ожидается ровно один ARM, без ENABLE/acquire/RATE/manual allow.

## После исправления

```sh
GOTOOLCHAIN=local GOPROXY=off go test -race -tags x11 -mod=readonly ./internal/ui -count=1 -v
```

Рабочий каталог `/home/codex/telescope/apps/wasd`. **PASS, exit0, 2.411s**: десять meaningful UI tests, включая три новых. Optional screenshot test пропущен в этом run. Исходный полный вывод: [raw/ui-race.log](raw/ui-race.log).

Тест initial order также проверяет, что после Foreground manual не включается автоматически, executive actions не появляются, а последующий настоящий FocusLost не подавляется.

[ui-estop.png](ui-estop.png) создан отдельно local software painter с временным test overlay и synthetic состоянием ESTOP/armed=false/axes-disabled. Это **не фотография реального target** и не physical test. Screenshot лично просмотрен: fault ESTOP является главной причиной, ARM/Allow отключены, safety buttons доступны. Вывод создания: [raw/ui-estop-screenshot.log](raw/ui-estop-screenshot.log). Overlay не изменял сохранённые исходники.

После focused PASS UI/main явно заморожены для общего validation и новой сборки 0.1.1-dev владельцами. Старые release/native artifacts, пользовательский процесс и старый бинарник не изменялись. В рамках этого исправления владелец UI не выполнял SSH, GUI input, hardware RPC или перезапуск приложения.
