# WASD 0.1.1-dev: focus и операторские кнопки

**Исправление 0.1.1-dev готово: tests/race/vet, build/ABI и отдельный target CLI staging PASS.** Независимый release review фиксируется в отдельном отчёте. Первоначальный release 0.1.0-dev и его raw evidence не переписываются.

## Что исправлено

Пользователь сообщил startup focus message и отсутствие реакции ARM. В backend найдена неверная привязка операторских ARM/StartTracking к фокусу WASD pad. Эти действия отделены от guard ручного клавиатурного движения. UI показывает актуальный controller fault приоритетнее старого focus reason. Правила manual allow, focus loss и свежего нажатия для движения сохраняются.

Read-only проверка сервиса в момент диагностики показала свежий READY, но latched ESTOP и disarmed. Это отдельное состояние: исправленная кнопка ARM не должна обходить ESTOP. Mount Service API/firmware не меняются; кнопка ClearFault в WASD не добавляется.

## Действия оператора после поставки

Оператор сам закрывает старое окно WASD; исполнители не завершают его процесс. Новый binary: `/tmp/eq3-wasd-focus-fix-6m_kos4i/wasd`,38 024 040 bytes, SHA256 `978e4e43c76e6a5bac04dccacfe793d8dda989c910420d4e08fa7a8d6ddd54a2`, version 0.1.1-dev. Старый файл/процесс не заменялись. После закрытия старого окна оператор запускает новый самостоятельно:

```sh
/tmp/eq3-wasd-focus-fix-6m_kos4i/wasd --socket /tmp/eq3-mount-smoke.0ylrpKpj/runtime/mount.sock
```

Этот запуск GUI/real API мы не выполняли: staging проверил только libraries/ldd/help/version без DISPLAY/API/Serial.

Если после проверки причины оператор намеренно снимает текущий ESTOP, существующий CLI выполняет:

```sh
/tmp/eq3-mount-smoke.0ylrpKpj/mountctl --socket /tmp/eq3-mount-smoke.0ylrpKpj/runtime/mount.sock fault clear
```

Это синтаксис существующего клиента, не выполненная нами команда; путь mountctl подтверждён историческим read-only снимком 12:09:44 MSK, а не новым исполнительским запросом. ClearFault должен оставить систему DISARMED. Затем ARM и «Разрешить управление» — отдельные явные действия в GUI. Ни автоматического fault clear, ни автоматического ARM/движения нет. Не снимать fault вслепую: сначала оператор определяет и устраняет причину.

## Уровни доказательств

Финальные tests 13.931с/race 14.805с/vet 0.368с завершились EXIT0, source consistency unchanged. 23 acceptance tests и 10 содержательных UI tests PASS; optional PNG test skipped. Backend focused cases дополнительно проверили ARM/StartTracking без pad focus, ESTOP без executive request/ClearFault и отмену ожидающего ARM через STOP. Exact binary audit/stage PASS; source consistency unchanged. Отдельные [validation.md](validation.md), [UI notes](ui-notes.md), [environment.md](environment.md), [deployment.md](deployment.md), [review.md](review.md). Никаких executive mutations, ClearFault/ARM или аппаратных движений этим документом не выполнялось. Исходная [поставка](../README.md) и новая patch evidence — разные этапы.
