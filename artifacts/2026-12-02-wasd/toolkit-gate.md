# WASD: Fyne 2.8.3, реальный Ubuntu event gate

Дата: 02.12.2026, примерно 11:28:40–11:28:48 MSK. Решение: **Fyne 2.8.3 / Linux X11 подходит для реализации при перечисленных ниже ограничениях ввода.** Это проверка оконных событий, не проверка телескопа.

## Среда и границы

Реальный `jumper` (`motchenko-nix`), Ubuntu, активная X11-сессия `:0`, X.Org 21.1.11, `kwin_x11`, раскладки `us,ru`. Подключение только по существующей SSH-цепочке gate→jumper. Пользователь явно разрешил GUI gate и предоставил спокойный интервал рабочего стола. Xvfb/synthetic tests не использовались вместо реального окна.

Probe имеет два собственных окна MAIN/HELPER, журналирует только их события и не импортирует Mount Service, Serial, камеру или исполнительные RPC. Утилиты и библиотеки уже установлены; пакеты, systemd и сетевые настройки не изменялись. Все временные target-файлы размещались в собственном `/tmp/wasd-toolkit-*` и удалены.

Исходник: `apps/wasd/cmd/wasd-toolkit-probe/main.go`.

Бинарник: `toolkit-probe`, SHA-256 `45f3340570f5385b1234c6931fd135597b0eada925936fa7650172dd2e8e30b1`.

Команда локальной сборки (из существующего camera-split module, без изменения его manifests):

```sh
CGO_ENABLED=1 GOAMD64=v1 GOTOOLCHAIN=local GOPROXY=off go build -tags x11 -mod=readonly -o /home/codex/telescope/artifacts/2026-12-02-wasd/toolkit-probe /home/codex/telescope/apps/wasd/cmd/wasd-toolkit-probe/main.go
```

Точная процедура и транспорт: `toolkit-native-procedure.py`, `toolkit-runner.py`; исходные SHA, target temp-path и процедура записаны в `toolkit-run-metadata.json`.

## Фактически подтверждено

| Сценарий | Результат и доказательство |
|---|---|
| Реальные KeyDown/KeyUp | PASS: события настоящего окна Fyne, scan codes W=25, A=38, S=39, D=40 |
| Независимые RA/DEC inputs | PASS: после KeyUp W в probe остаётся desired RA=+1 при DEC=0; это локальное вычисление, не RPC |
| Native autorepeat | PASS: удержание W даёт один KeyDown и много TypedKey; KeyUp поступает отдельно |
| Оба Shift | PASS: после отпускания LeftShift RightShift остаётся true и precision остаётся true |
| Независимость us/ru | PASS: одна физическая W-позиция имеет scan code25 в обеих группах; русская раскладка может давать пустой KeyEvent.Name, TypedRune при этом `ц` |
| STOP при удержанном W | PASS: после Space желаемое направление0, repeat не возобновляет; после release и нового press направление появляется снова |
| Настоящий Alt-Tab | PASS: между собственными окнами; MAIN получает FocusLost, затем FocusGained; удержанная клавиша не включает manual автоматически |
| Minimize/restore | PASS: оконный менеджер подтверждает `WM_STATE=[3,0]` (Iconic); MAIN получает FocusLost и FocusGained; удержанная клавиша не возобновляет manual |
| Ввод текста | PASS: вход в собственный Entry вызывает потерю фокуса pad и manual=false; возвращение pad не включает manual |

Проверяемые assertions и счётчики находятся в `toolkit-case-summary.json`, действия — `toolkit-native-actions.jsonl`, исходные события — `toolkit-native-events.jsonl`. Target stderr probe пуст.

## Ограничения, обязательные для основной реализации

1. Использовать `Physical.ScanCode` с привязкой через уже используемый GLFW; `KeyEvent.Name` букв недостаточен для русской раскладки. Не вводить глобальный keyboard hook.
2. Canvas KeyDown/KeyUp не проходят при focusable widgets. Pad и принадлежащие приложению focusable controls должны иметь app-local маршрутизацию. Space/Escape направляются в один dispatcher и не должны дополнительно активировать ARM/Allow кнопки или менять текст.
3. FocusLost/manual suspension и blocked-until-fresh-release — явная политика приложения. GLFW синтезирует releases при потере фокуса; их нельзя считать доказательством физического отпускания и автоматическим разрешением движения.
4. Отдельного public minimize callback Fyne нет. На проверенной Ubuntu/KWin X11 реальное сворачивание выдаёт FocusLost и safety-path работает. Поддержка другой оконной платформы этим gate не подтверждается.
5. **Перед каждым собственным диалогом explicit Suspend/SetDialogOpen(true) выполняется до Show.** Нельзя полагаться на FocusLost: modal overlay не обязан его выдавать. Close dialog не включает manual автоматически.

## Честные неполные/неуспешные части harness

Финальный harness завершился с кодом1 на дополнительном modal-close assertion. Это не переименовано в общий PASS. После F3 исходные события подтверждают `dialog_show` с manual=false; ожидаемый автоматический FocusLost не поступил. Кроме того, fixture вычислил координату close-button до завершения layout и не закрыл popup. Следовательно, native modal close/restore и последующий адресный WM_DELETE этим проходом **не проверены**. Основные обязательные native gate cases выше успели пройти и имеют отдельные assertions. Локальные unit/headless tests explicit dialog guard требуются в основной реализации отдельно.

Предыдущие попытки сохранены как `toolkit-attempt1-*`, `toolkit-attempt2-*`, `toolkit-attempt3-*`: первое ожидание desired state не учитывало собственную блокировку после начальной смены фокуса; второй проход остановлен guard при переключении в чужой Thunderbird; третий остановлен слишком строгой трактовкой промежуточного active-window0 при KWin minimize. В окончательной процедуре при active0 клавиши не отправляются, адресно активируется собственный HELPER; положительный чужой XID по-прежнему прерывает ввод.

## Завершение

Probe закрыт, held keys отпущены, исходный focus `0x520000d`, layout group1 и pointer `[2686,675]` восстановлены. Последующие remote GUI/input проверки остановлены по окончании выделенного интервала. Дальнейшая реализация и synthetic validation выполняются локально. Физических движений и исполнительных RPC не было.

## Точное соответствие исходного summary и required cases

Исходный `toolkit-case-summary.json` **не изменён**: его историческое поле `mandatory_native_cases` содержит девять записей, включая восемь true и одну false `modal_dialog_suspends_no_resume`. Название поля не означает, что все девять прошли. Точное производное соответствие находится в `toolkit-required-case-mapping.json`; там сохранён SHA исходного summary и исходный harness exit1.

Отдельная проверка исходной записи `dialog_show` (sequence183) подтверждает native explicit suspend: `manual_allow=false`, `desired_ra=0`, `desired_dec=0`. По исходнику запись выполняется до `popup.Show`. Это post-hoc assertion на настоящем raw event; она **не переименовывает failed modal-close phase в PASS** и не доказывает закрытие диалога. Основная реализация отдельно прошла локальный `TestExplicitDialogGuardPrecedesShowAndDoesNotReenable` с race detector, включая безопасный Space в модальном окне и отсутствие auto-enable после закрытия.

Read-only проверка `command -v Xvfb` на jumper вернула `XVFB_NOT_INSTALLED`. Пакеты не устанавливались. Final main-UI native startup на отдельном виртуальном target DISPLAY не выполнялся; новый ввод на настоящем рабочем столе также не выполнялся.
