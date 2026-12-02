# WASD focus fix — независимое ревью

Вера Рубин,02.12.2026. **FINAL PASS — узкий focus/fault fix, current synthetic/UI regressions и точный новый binary/ABI/CLI-stage проверены.** Запись только этого нового отчёта. Предыдущий [release review](../review.md) и его исторический binary SHA98938b116f8fa618cd9a8b4f2dc6e4b4a9c864f20c99972b2aeaf8abe0eca863 не изменяются.

Scope: пользователь сообщил startup «Окно потеряло фокус», ARM не реагирует, Allow disabled. Координатор/исполнитель отдельно выяснили read-only, что live service READY/fresh, но реальный контроллер ESTOP/disarmed/disabled. Reviewer не выполняет SSH, GUI/input, Serial, runtime restart либо hardware tests и не выводит физические состояния из кода.

## Завершённый backend delta

Первоначальный ARM/StartTracking использовал manual actionGuard, требовавший фокуса pad. Обычный click focusable button отнимал этот focus до admission, поэтому явная команда исчезала как obsolete. `runAction` теперь выбирает отдельный operatorGuard только для ARM/START_TRACKING: актуальные generation, service epoch и telemetry freshness обязательны, pad focus не требуется. ENABLE preparation, ACQUIRE/SET_RATE/RENEW сохраняют более строгие manual/focus/lease guards. STOP-generation до first Execute по-прежнему отменяет отложенный ARM.

ARM при известном fault не отправляется и сообщает блокировку ESTOP; нет autoARM, FaultClear, ENABLE или manual allow. Это корректно отделяет source bug кнопки от существующего состояния контроллера: unfocused healthy ARM обязан dispatch, ESTOP ARM обязан не dispatch. Allow при disarmed/fault остаётся недоступным до реального разрешённого восстановления, автоматическое исправление firmware state не входит в scope.

Прочитаны3 независимых gRPC acceptance scenarios: explicit ARM+StartTracking при pad unfocused без auto manual; ESTOP blocks ARM/no mutation audit; prepared ARM, затем STOP generation →ARM не исполняется. Passed logs будут добавлены после owner readiness. UI patch ещё сохраняется и не объявляется финальным defect/pass до чтения.

Итоговый gate требует focused UI button-focus regressions, явного fault reason priority/startup text, полного current suite после freeze, exact нового binary/source identity и build/ABI evidence. Live ESTOP не очищается; работающее приложение никто автоматически не завершает/перезапускает в этом scope. Новые управляющие кнопки/контракты Mount Service/firmware не добавляются.


## Итог UI и текущих регрессий

UI delta лично прочитан: FAULT явно показан в header и primary reason, ESTOP блокирует ARM/Allow, STOP/ESTOP остаются доступны. Причина initial pad-before-Foreground не выдаётся за реальную потерю окна; seenWindowFocus различает startup, focus на внутренней кнопке и настоящий последующий WindowFocusLost. Изменения presentation не включают manual и не ослабляют клавиатурные guards. ClearFault button/API action не добавлен.

[UI race raw](raw/ui-race.log):10содержательных tests PASS/2.411s. Новые3 UI scenarios проверяют ESTOP priority/no mutations/safety buttons, startup focus ordering/no ARM, и **реальный production Controller с Canvas.Focus(ARM) до Tap**: ARM ровно1, без ENABLE/lease/RATE/manual allow. [Три независимых gRPC operator cases](raw/validation-operator-buttons.log) PASS EXIT0: healthy unfocused explicit ARM+StartTracking exactly once; ESTOP no ARM/no clear; prepared ARM отменён STOP generation до Execute. Reviewer эти тесты повторно не запускал.

Текущие [full tests](raw/validation-final-tests.log) EXIT0/13.931s, [race](raw/validation-final-race.log) EXIT0/14.805s, [vet](raw/validation-final-vet.log) EXIT0/0.368s лично прочитаны. Все23acceptance +10UI tests, включая прежние stale/lease/stream/safety paths, прошли. Optional PNG test skip не объявлен функциональным failure; rendering screenshot отдельный optional artifact. [Source manifest](raw/validation-source-manifest.json)26/26файлов независимо совпали size/SHA256, aggregate `dbe71bcd470c449c787cdaf383cd50a61e0d1816a2dc0b7182898ac47a4b18cf`.

## Новый release identity и ограниченный target stage

[Build identity](raw/build-final-identity.json), [current ELF audit](raw/build-current-manifest.json), [target raw](raw/target-stage-result.json) лично прочитаны. Независимый local SHA/размер совпал:

```text
version eq3-wasd 0.1.1-dev
SHA256 978e4e43c76e6a5bac04dccacfe793d8dda989c910420d4e08fa7a8d6ddd54a2
size 38024040 bytes
source freeze 30859b423b64aea028153fb8b786bb79de563dfa5671cf0081b7587a078676a7
new target file /tmp/eq3-wasd-focus-fix-6m_kos4i/wasd
```

Production build-source manifest entries независимо совпали current. CGO1/linux-amd64v1/x11 dynamic binary, maxGLIBC2.38, audit blockers=[]; это не static GUI. После копирования на target exact SHA/size те же. Raw ldconfig/library result15SONAMEs present/no missing; ldd/help/version exit0. DISPLAY variables сняты только в environment этих CLI процессов, private HOME/XDG files=[]; GUI/config/API/Serial не запускались. Safe config указывает на заведомо отсутствующий private endpoint и не выдаётся за real-runtime configuration. Новый каталог0700 отдельно от старого файла/работающего GUI, старый PID не kill/restart/replace. Staged docs — snapshot, локальные актуальные отчёты являются полным release evidence.

## Вердикт и границы

**PASS, обязательных незакрытых findings в этом bug-fix scope нет.** Исправлены silent pad-focus rejection явных ARM/tracking buttons и маскировка ESTOP ложным startup focus message. При healthy state явный ARM теперь отправляется даже при focus на кнопке; при реальном ESTOP он намеренно не отправляется. Allow остаётся disabled до разрешённого восстановления реального контроллера и явного ARM — это правильное ограничение, не обещание автоматического исправления live state.

ESTOP на реальном контроллере не очищался этим fix, новые ARM/tracking/движения и реальный main GUI runtime не проверялись. Работавшее приложение не завершали и не перезапускали автоматически; переход на0.1.1 — действие оператора. Исторический0.1.0-dev release/его ABI/native gate facts не перезаписаны и не приписаны новому binary. Reviewer выполнял только локальное чтение/разбор evidence и запись этого файла; SSH/GUI/hardware input/новые tests не выполнял.

Final README/appREADME/deployment после готовности владельцев просмотрены: exact0.1.1 SHA/path/version и scope согласованы. Restart выполняет оператор после закрытия старого окна; условный CLI fault-clear явно приведён как ещё не выполненное действие после проверки причины, затем отдельные ARM/Allow. Автоматическое восстановление или реальный GUI test не приписаны. Дополнительных обязательных исправлений документации нет.
