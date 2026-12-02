# Ввод WASD и границы управления

| Ввод | Действие |
|---|---|
| W / S | DEC + / − механическое направление |
| A / D | RA − / + механическое направление |
| Left Shift / Right Shift | Precision, пока удерживается хотя бы один Shift |
| + / = / − | Изменение предпочитаемой скорости в подтверждённых пределах |
| Q / E | FOCUS − / +, electrical halfsteps, независимо от RA/DEC |
| Space | StopMount только RA/DEC и очистка tracking intent |
| STOP FOCUS / STOP ALL | Только FOCUS / все моторизированные каналы |
| Escape / закрытие | Прекращение manual control, release и выход; штатное tracking не выключается |

Инверсия RA/DEC независима. Направления не объявляются North/South/East/West без калибровки. Одновременно допустимы обе оси; противоположные клавиши нейтрализуют только свою ось. Автоповтор не создаёт motion RPC и не разблокирует клавишу затронутого канала после STOP.

Фокус потерян, окно свёрнуто, открыт диалог или активен текстовый ввод — release manual control и блокировка WASD. После этого нужен новый явный manual allow и свежее нажатие, а не возврат фокуса или repeat удержанной клавиши. Late Acquire возвращает token через ReleaseLease без движения. STOP/ESTOP остаются доступны.

Обычный release не делает DISABLE. RA tracking restore выполняет только сервис; DEC-only manual не вмешивается в RA. Неизвестные аппаратные пределы не заменяются константами. Stale state прекращает новые команды и lease renewal, сбрасывает manual allow, показывает причину; release выполняется, если связь позволяет.

Подробный источник: [согласованные решения (FIRST)](../../../artifacts/2026-12-03-mega-cleanup/history.md). Обязательные реальные Ubuntu/KWin X11 event cases PASS в [toolkit gate (FIRST)](../../../artifacts/2026-12-03-mega-cleanup/history.md); полный harness rc1 на дополнительном modal-close fixture, native modal close/WM_DELETE не проверены. Перед dialog Suspend выполняется до Show. Финальные UI/backend tests PASS на synthetic/local уровне; движения не разрешены.

## Работа с текущим окном

Окно показывает соединение API и Arduino, SIMULATED marker, ARM/manual allow, программные позиции, desired/reported rates и tracking intent/pause/accepted/reached. Выбрать RA и/или DEC для manual allow; нажать ARM явно, затем «Разрешить управление». Allow подготавливает выбранные драйверы и переводит фокус на WASD pad, но само не начинает движение. Только свежее нажатие клавиши задаёт RATE.

Скорости задаются отдельными RA/DEC полями/слайдерами, общей регулировкой +/− и колесом над slider. Поле редактирования приостанавливает manual control; после него снова требуется явное разрешение и свежий ввод. Инверсия осей независима. Кнопки tracking используют только штатный сервисный API; base sidereal rate клиент не вычисляет.

ARM/DISARM/STOP/ESTOP закреплены вне прокрутки; help dialog содержит собственные STOP/ESTOP. STOP/ESTOP доступны независимо от manual allow. Space в Entry или на focused button направляется в safety dispatcher и не должен дополнительно активировать ARM/Allow или вставлять пробел. Собственный help dialog вызывает SetDialogOpen(true) до Show; закрытие dialog не разрешает manual автоматически. Native modal close не был проверен toolkit harness: локальные wrapper tests — отдельный уровень evidence.

WASD close освобождает своё ручное управление и сохраняет preferences, не останавливая Mount Service и штатное RA tracking. На реальном оборудовании эта последовательность ещё не проверена; код/GUI synthetic evidence не подтверждает моторное движение.

Локальные [UI wrapper tests (FIRST)](../../../artifacts/2026-12-03-mega-cleanup/history.md) отдельно проверяют Space routing, dialog guard, unknown limits, оба Shift/quarantine и неизменную видимость safety row. Software PNG не является native target запуском итогового WASD.

## FOCUS в текущем UI

Компактный блок содержит «Разрешить FOCUS» и конечные ±1/10/100. Кнопки finite сохраняют pad focus: отпускание Q/E и WASD независимо. Непрерывных mouse Q/E нет; keyboard Q/E primary, Shift выбирает отдельную точную FOCUS rate. Finite при QE held/finite pending недоступен, без queue. Пресеты 100 disabled при actual max finite 20 до явного authorized изменения bound.

Settings ниже показывают actual enabled/energized/phase/ready/reference/remaining/operation, hold/off/settle/bound. «Задать координату» и «Сбросить привязку» — idle/no-lease actions. После редактирования позиции заново разрешить FOCUS; MOVE TO доступен только при actual reference. Значения — полушаги, без миллиметров и проверенных физических направлений.

«Разрешаю изменение настроек FOCUS» и «Применить настройки FOCUS» требуют DISARM/idle. Ввод текста/dropdown использует прежний safety suspend, поэтому после настройки нужно новое явное manual allow. Штатный STOP FOCUS не прерывает RA tracking/guide/manual и не обязан сразу обесточить обмотки: AUTO_OFF 500 мс/HOLD отдельно от enabled. STOP ALL/ESTOP/DISARM охватывают все каналы по policy.

Текущая FOCUS версия тестируется SYNTHETIC. Прежний real Ubuntu RADEC toolkit gate не подтверждает native Q/E или мотор; новый local Xvfb/fixture evidence фиксируется отдельно в FOCUS artifacts. Hardware, flash, target GUI/Serial не выполняются до нового разрешения.
