# WASD: минимальный runtime на jumper

Current WASD 0.2.3/Mount 1.3.0 binaries локально готовы: Mount/CLI static CGO0, GUI dynamic CGO1/X11, GLIBC floor 2.38/directlibs unchanged. Это local ELF/CLI audit; нового target/GUI execution нет. Firmware current 0843 scopedSIM 27 PASS; cachedTelemetry unresolved.

Состояние и ограничения — [STATE](../../../artifacts/2026-12-03-mega-no-d42/STATE.md); полная прежняя история — [FIRST](../../../artifacts/2026-12-03-mega-cleanup/history.md). Текущий candidate не является hardware-ready release; новых target запусков этой страницей не выполняется.

WASD — dynamic CGO1/Fyne 2.8.3/X11 GUI, не static Mount binary. Нужен X11/XWayland desktop и runtime GL/X11: libGL/libm/libc, X11/Xcursor/Xrandr/Xinerama/Xi/Xxf86vm и их системные зависимости. На Ubuntu 24.04/glibc 2.39 эти libraries ранее были подтверждены; current retained binary audit — [current local build/ABI](../../../artifacts/2026-12-03-mega-step/build/README.md), его historical ABI preflight не является новым GUI target test.

На jumper не нужны Go/protoc/GCC/development headers ради готового binary. Не предлагать большой apt/development набор: при будущем разрешённом deployment сначала проверить exact ELF/ldd и существующие libraries, устанавливать только действительно missing runtime dependencies по отдельному согласованному действию. Само приложение не требует ffmpeg/v4l2: это зависимости отдельного Camera Split.

WASD использует private owned Unix socket существующего Mount Service, не запускает daemon и не обращается к Arduino. Его ранние --help/--version завершаются до config/client/window; это loader/CLI preflight, не доказательство GUI/input/motor behavior. Реальные USB identity/firmware подтверждаются отдельно, без переноса старых Uno/ESP launch paths.
