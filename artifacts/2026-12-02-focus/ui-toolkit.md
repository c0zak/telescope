# FOCUS: границы UI/input

Реализация использует существующий Fyne 2.8.3 и application-local physical scancode dispatcher. Q/E дополняют WASD; оба Shift независимы. Новые проверки только SYNTHETIC, без SSH, устройства, hardware RPC или реального рабочего стола. Старый native proof WASD не подтверждает Q/E.

## Непрерывное управление мышью

Не реализуется: текущий Fyne desktop.Mouseable MouseUp маршрутизируется по hit-test и drag state; обычный widget.Button запускает Tapped только после отпускания и очищает canvas focus. Нет достаточного доказательства безопасного MouseUp вне widget/window для непрерывного движения. Global hooks, unsafe/native pointer capture не применяются. Разрешённый пользователем приоритет: keyboard Q/E и явные finite ±1/10/100.

## Безопасность

STOP MOUNT/Space должен освобождать и блокировать только RA/DEC, STOP FOCUS — только FOCUS, STOP ALL/ESTOP — все соответствующие каналы. Потеря окна, text entry, modal dialog и закрытие отменяют собственные manual/finite действия без автоматического восстановления. Смена software rate/invert не применяет hardware configuration. Hold policy имеет отдельные desired/actual и явное authorized Apply; software position не гарантирует механическую координату.

Результаты новых UI tests и финальная readiness будут добавлены после заморозки API/controller.

## Проверки

- `GOTOOLCHAIN=local GOPROXY=off GOWORK=off go test -mod=readonly -tags x11 -race -v ./internal/ui`: PASS; raw/ui-tests-race.log. Содержит предыдущие regression ARM/fault/dialog/Space, новые availability/bound20/explicitconfig/QE/quarantine, actual-controller scopedStop/finite и guarded hold-choice Space tests.
- `ui-preview.png`: headless Fyne canvas, SYNTHETIC sample, не hardware screenshot.
- Native synthetic: `go build -mod=readonly -tags x11,focusprobe -o .../toolkit-probe ./cmd/wasd-focus-probe`; затем `python3 artifacts/2026-12-02-focus/toolkit-native-synthetic.py` из корня workspace. LOCAL Xvfb создан процедурой с `-displayfd` (выбран свободный :0), `-nolisten tcp`, software OpenGL; этот display не рабочий стол jumper/Ubuntu. libXtst отсутствует: XSendEvent/XWarpPointer только в собственный XID, не XTest. All six assertions PASS: mouse STOP MOUNT сохраняет Q; finite10 сохраняет D+manual+padfocus; STOP FOCUS сохраняет D; Space сохраняет Q; independent Shift release; text entry сбрасывает manual/input. Raw toolkit-native-{events.jsonl,result.json,stderr.log}; исходники и SHA сохранены toolkit-source/ и raw/toolkit-source-sha256.txt. Test-only buildtag focusprobe; Mount client и RPC отсутствуют.
- Первый native synthetic run: те же первые пять assertions PASS, последний text fixture timeout: поле выбрано ниже видимой области. Этот raw сохранён raw/toolkit-attempt1/. В повторе изменены test-only geometry на видимое RA поле и порядок temporary-directory cleanup после остановки своего процесса. Ошибка fixture не названа production defect.
- `go test -mod=readonly -race ./cmd/mountctl`: PASS, synthetic Unix fake gRPC. Typed focus finite lease + HALF STEP receipt, config explicit authorization/fields, invalid reference/pulse/config rejection; --help/--version до identity/RPC.

Непрерывный mouse capture, новые реальные Ubuntu события, Arduino и физическая FOCUS-механика не проверялись. После этих проверок source freeze передаётся координатору; общий integration gate выполняет отдельный test owner.
