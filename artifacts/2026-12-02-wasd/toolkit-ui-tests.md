# WASD UI: локальные проверки и области ответственности

Исходники UI: `apps/wasd/internal/ui/`, entrypoint `apps/wasd/cmd/wasd/`. Backend и manifests принадлежат Cassini; final full-suite — Halley; final build/ELF audit — Tycho. Здесь зафиксированы только выполненные владельцем UI проверки.

## Focused safety tests

```sh
WASD_TEST_SCREENSHOT=/home/codex/telescope/artifacts/2026-12-02-wasd/toolkit-wasd-ui.png GOTOOLCHAIN=local GOPROXY=off go test -race -tags x11 -mod=readonly ./internal/ui -count=1 -v
```

Рабочий каталог: `/home/codex/telescope/apps/wasd`.

Результат **PASS, exit0, 2.212s**:

1. `TestSpaceInEntryAndButtonStopsWithoutActivationOrDuplicate`: Space передаётся в STOP из focused Entry/button; не активирует ARM, не меняет текст, repeat не создаёт дубликаты STOP.
2. `TestExplicitDialogGuardPrecedesShowAndDoesNotReenable`: explicit dialog guard до появления overlay; Space работает в modal context, не нажимает Close дополнительно; закрытие не возвращает manual allow.
3. `TestUnknownLimitsBlockManualButNeverSafety`: неизвестные пределы выбранной оси блокируют разрешение manual; STOP/ESTOP остаются доступны. Можно явно выбрать только ось с известными пределами.
4. `TestPhysicalKeysShiftAndSyntheticReleaseQuarantine`: scancode работает при неизвестном/нелатинском Name, обе Shift независимы, synthesized focus-loss release не возобновляет удержанное направление.
5. `TestSafetyRowStaysVisibleWhenSettingsScroll`: safety row находится вне scroll, STOP сохраняет screen position и видимость после ScrollToBottom, обе safety-кнопки выполняются; текст Allow помещается.
6. `TestAllowClickRetainsPadFocusUntilReadyAndEntryReleases`: настоящий `control.Controller` с synthetic Transport; на старте нет executive operations; click Allow возвращает focus pad; после async ENABLE/readiness новый Down приводит к RATE; Entry вызывает ReleaseLease, а не StopMount/StopTracking; возврат pad не включает manual автоматически.
7. `TestOptionalScreenshot`: standalone PNG текущего интерфейса создан software painter, без устройств. Это визуальная проверка локального fake-state, не target native proof.

PNG: [toolkit-wasd-ui.png](toolkit-wasd-ui.png). Лично просмотрен. ARM/DISARM/STOP/ESTOP закреплены сверху, вне прокручиваемого содержимого; кнопка разрешения управления полноширинная. В модальном help есть собственные всегда доступные STOP/ESTOP.

До narrow fixed-row правки scoped vet `go vet -tags x11 -mod=readonly ./internal/ui ./cmd/wasd ./cmd/wasd-toolkit-probe` прошёл с exit0; финальный source-consistent vet после refreeze выполняет владелец общей валидации. Не выдаём старый scoped vet за новый полный gate.

## Запуск и безопасность

`wasd --help` и `wasd --version` обрабатываются до вычисления config directory, чтения preferences, создания gRPC client и GUI. Version linker variable: `main.version`. `--socket` задаёт уже существующий приватный Mount Service endpoint; приложение не запускает/останавливает daemon и не использует Serial.

Закрытие — asynchronous `Controller.Close`, который освобождает ручные leases. Штатное tracking приложение самостоятельно не останавливает. Сохраняются только клиентские preferences; ARM, tokens и pressed state не записываются.

Реальный native toolkit gate имеет отдельный честный отчёт [toolkit-gate.md](toolkit-gate.md), включая один failed supplementary modal-close fixture. Физическая монтировка этим этапом не тестировалась.

## Последний узкий Shift-release regression и refreeze

После первоначальной проверки найден реальный дефект: ShiftDown на pad → фокус Entry/button/check/slider → ShiftUp в этом control не попадал в общий dispatcher. Следующее свежее нажатие Shift классифицировалось как повтор. Движение при этом не возобновлялось, но precision после редактирования мог не включиться до ещё одного release.

Сначала выполнен новый `TestModifierReleaseOnOtherControlsDoesNotStickPrecision` без исправления. Реальный результат: **FAIL, exit1**, все восемь комбинаций Entry/button/check/slider × LeftShift/RightShift дали:

```text
fresh Shift press was classified as repeat after release in another control
```

Минимальное исправление: `input.release(..., motion=false)` допускает LeftShift/RightShift release; Entry также передаёт этот release в dispatcher и сохраняет собственный `Entry.KeyUp` для текстового выделения. KeyDown направлений/модификаторов из прочих controls не включается, manual allow не восстанавливается.

Финальная scoped команда:

```sh
GOTOOLCHAIN=local GOPROXY=off go test -race -tags x11 -mod=readonly ./internal/ui -count=1 -v
```

Результат **PASS, exit0, 2.487s**: семь meaningful UI tests, включая все восемь Shift subcases. `TestOptionalScreenshot` пропущен, поскольку env destination не задан. Это не меняет уже созданный и просмотренный PNG: исправление событий не меняет layout. Source после этой проверки явно REFREEZE для общего full/race/vet и final binary audit владельцами.
