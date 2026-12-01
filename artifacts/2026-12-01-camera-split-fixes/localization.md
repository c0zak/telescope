# Camera Split: русский placeholder Fyne Select

Дата исследования: 01.12.2026. Компонент: `apps/camera-split/internal/desktop`. Версия toolkit: Fyne **2.8.3** из зафиксированного Go module cache. Проверка выполнялась локально, без SSH, устройств, установки пакетов или изменения локали ОС.

## Причина

Проверены исходники установленной зависимости:

- `fyne.io/fyne/v2@v2.8.3/widget/select.go`: `NewSelect` немедленно устанавливает `PlaceHolder: defaultPlaceHolder()`, а `defaultPlaceHolder` вызывает `lang.L("(Select one)")`.
- Встроенные каталоги `lang/translations/base.ru.json` и `base.en.json` этого ключа не содержат.
- `lang/lang.go`: при ошибке поиска `LocalizeKey` вызывает `fyne.LogError("Translation failure", err)`; добавление нового Select повторяет поиск и сообщение.
- Последующее присваивание приложением `camera.PlaceHolder` или `mode.PlaceHolder` происходит уже после первого поиска. Оно не устраняет причину. Динамические menu-controls также создают Select при каждом чтении настроек.

Таким образом, сообщение соответствует отсутствующему ключу в русском каталоге toolkit, а не проблеме камеры, USB или видеорежима.

## Исправление

Добавлен `internal/desktop/localization.go`: на этапе package initialization приложение регистрирует дополнение русского каталога через штатный `lang.AddTranslationsForLocale`:

```json
{"(Select one)":"(Выберите значение)"}
```

Регистрация завершается до создания виджетов и охватывает как исходные Select, так и заново создаваемые настройки камеры. Не изменяются module cache, файлы Fyne, логирование, системная локаль или выбранный пользователем язык. Другие встроенные русские переводы сохраняются.

## Почему предыдущая проверка пропустила дефект

Первоначальные UI-тесты и screenshot выполнялись при обычной локали тестового окружения; отдельно русский старт приложения не проверялся. Fyne выбирает localizer при инициализации импортируемого пакета. Простого `t.Setenv` внутри уже запущенного теста недостаточно: первоначальная настройка языка к этому времени выполнена.

Новый regression запускает **свежий процесс тестового бинарника**, передавая только ему `LANG=ru_RU.UTF-8`, `LANGUAGE=ru_RU:ru`, `LC_ALL=ru_RU.UTF-8`, `LC_MESSAGES=ru_RU.UTF-8`. Системные параметры и окружение других процессов не меняются.

Проверяется:

1. Реальная локаль процесса начинается с `ru`.
2. `lang.L("Copy") == "Копировать"`: русский язык сохранён, fallback на английский не используется как обход.
3. Новый placeholder переведён.
4. Создаётся всё окно с camera/mode/count Select и поддержанным menu-control.
5. Чтение настроек пересоздаёт menu-control; выполняются ClearSelected, Refresh и software canvas Capture.
6. Полный объединённый stdout/stderr дочернего процесса не содержит `Translation failure` или `not found in language`.

## Результат первой целевой проверки

```sh
GOTOOLCHAIN=local GOPROXY=off go test -tags x11 -mod=readonly ./internal/desktop -run TestRussianLocaleUIInitialization -count=1 -v
```

Рабочий каталог: `/home/codex/telescope/apps/camera-split`.

```text
=== RUN   TestRussianLocaleUIInitialization
    fresh Russian process output:
        === RUN   TestRussianLocaleUIInitialization
        RUSSIAN_UI_INITIALIZATION_OK
        --- PASS: TestRussianLocaleUIInitialization (0.06s)
        PASS
--- PASS: TestRussianLocaleUIInitialization (0.07s)
PASS
ok camera-split/internal/desktop 0.078s
```

Код завершения: **0**. Логирование не подавлялось. Проверка headless; настоящий русский native запуск на пользовательском компьютере в эту проверку не входит.

## Итоговая проверка после интерфейса до 10 выходов и persistent worker

```sh
GOTOOLCHAIN=local GOPROXY=off go test -race -tags x11 -mod=readonly ./internal/desktop -count=1 -v
```

Код завершения: **0**, итог: **PASS, 4.863s**, 7 тестов:

```text
TestRussianLocaleUIInitialization                         PASS
  fresh Russian process: RUSSIAN_UI_INITIALIZATION_OK
  Translation failure / not found in language: отсутствуют
TestPreviewOnlyLifecycleAndResponsiveImage                PASS
TestStartupPreparationTenOutputsAndCancellationFallback   PASS
TestCloseDetachesClientAndReconnectRestoresBusyOutputs    PASS
TestControlsRequireExplicitApplyAndRespectFlags           PASS
TestStartupFailureIsVisibleAndRestoresSelection           PASS
TestOutputCountAndDemoScreenshot                          PASS
```

Дополнительные проверки изменений интерфейса:

- Селектор предлагает 0–10 выходов. При недостатке доступных устройств запуск блокируется до подготовки/освобождения устройств или выбора меньшего количества.
- Подготовка пула вызывается асинхронно через `core.OutputPoolController.EnsureOutputPool(ctx, 10)` при создании окна; сам UI не выполняет привилегированные команды. Отмена авторизации не блокирует уже доступные выходы и просмотр.
- Закрытие окна вызывает только клиентский `Close` и отмену UI-поллера. `Stop` не вызывается. Тест проверяет продолжение поступления кадров после закрытия окна.
- Повторное подключение восстанавливает источник, режим и N=10 из `Status.Config`, даже если активные exclusive-caps выходы отсутствуют в списке свободных OUTPUT-узлов.
- Настройки/режимы не отправляются автоматически при восстановлении конфигурации.

Скриншот headless демонстрации 10 выходов сохранён в [preview-10-outputs.png](preview-10-outputs.png) и лично просмотрен. Видны 10 путей, кнопки запуска/остановки, preview и компактная статистика. В ходе просмотра устранено перекрытие динамически увеличившегося списка путей: панель явно обновляет layout после изменения списка. Этот screenshot использует симулированные `demo://discard/…`, а не настоящие устройства Linux.

Команда создания screenshot:

```sh
CAMERA_SPLIT_TEST_SCREENSHOT=/home/codex/telescope/artifacts/2026-12-01-camera-split-fixes/preview-10-outputs.png GOTOOLCHAIN=local GOPROXY=off go test -tags x11 -mod=readonly ./internal/desktop -run TestOutputCountAndDemoScreenshot -count=1
```

Код завершения: **0**, **PASS, 1.140s**. Native GUI smoke, административная подготовка настоящих устройств и функциональная проверка отдельного worker выполняются другими профильными участниками; этим документом их результаты не утверждаются.

## Уточнение визуальной проверки native reattach

При показе полноразмерного native screenshot инструментом просмотра правая панель повторно открытого окна выглядела чёрной. Первоначальная гипотеза об ошибке layout/clip была **опровергнута исходными пикселями**. Из изображений `validation-native-running10.png`, `validation-native-reattached10.png` и `validation-resize-native-reattach-after-resize.png` независимо извлечена область `310×300` с координатами `x=780, y=15` через установленный FFmpeg:

```sh
ffmpeg -hide_banner -v error -i <screenshot.png> -vf crop=310:300:780:15 -f rawvideo -pix_fmt rgb24 -
```

Во всех трёх случаях RGB-данные **байт-в-байт одинаковы**:

- SHA-256: `26ab8bfefe0efd190dd5f813482265b4a901dfa91aee9dc7f95c92ed2785e225`.
- Доля пикселей с `max(R,G,B)>64`: `2.879569892473118%`.
- Среднее значение RGB: `39.0544982078853`.

Отдельный [crop панели](validation-reattach-settings-crop.png) лично просмотрен: видны выбор камеры и режима, N=10 и кнопка остановки. Следовательно, это артефакт представления полноразмерного изображения инструментом просмотра; ошибка отображения приложения исходными данными не подтверждается. Изменение размера окна не изменило эти пиксели и не доказывает исправление layout.

Временный дополнительный `window.Content().Refresh()` после завершения UI-команды удалён полностью как неподтверждённое изменение. Все изменения RU-перевода, 10 выходов и persistent-worker сохранены. `window.go` после возврата имеет SHA-256 `45ef987b9422142c8cb1363efdb6a903abf195234d75baded2b94920edb4fa1c`. Новые полные/nativе прогоны из-за этой ложной визуальной тревоги не требуются; финальную cached-сборку исходного кода выполняет владелец сборки.
