# WASD на jumper: текущий pinmap release 0.2.2

Комплект firmware/Mount/mountctl 1.2.1 и WASD 0.2.2 готовится только LOCAL/SYNTHETIC. [Current artifacts](../../../artifacts/2026-12-02-mega-pinmap/README.md), [pinmap/profiles](../../../artifacts/2026-12-02-mega-pinmap/API.md). Новых target paths/actualMegaUSB identity нет, никакого SSH/staging/GUI/Serial/flash до нового явного GO.

WASD — Fyne/X11 CGO1 GUI, не static Mount Service binary. Для будущего runtime передаётся готовый binary, не Go/protoc/headers/build toolchain. Actual новый ELF/ABI и зависимости фиксирует владелец build; пока исходят из проверяемого current hash, не из старой версии GUI. Новые packages/target changes не выполняются, универсальной apt-команды нет.

[Прежний audit 0.2.1](../../../artifacts/2026-12-02-mega/binaries.md), [FOCUS 0.2.0](../../../artifacts/2026-12-02-focus/binaries.md), [старый target CLI stage](../../../artifacts/2026-12-02-wasd/focus-fix/deployment.md) — immutable historical evidence. Это не новый target proof и не команды запуска текущей pinmap. Ранний native Ubuntu toolkit gate и local Xvfb tests не являются hardware испытанием FOCUS.

Новая Mega 1.2.1 pinmap отличается от retired never-uploaded1.2.0; старый профиль отвергается host до PING. D42 — только independent purelogic HIGH после early firmware init, не ENABLE или питание и не API control. Reset/bootloader HIGH требует отдельного аппаратного решения, если он необходим от подачи питания; сейчас оно не подключается.

WASD не запускает/останавливает Mount Service, не открывает Arduino и не изменяет Serial profile. Его socket выбирает существующий service endpoint; по инструкции допустим только явно synthetic socket. Runtime/ABI проверка, futurehardwareinventory и пользовательское разрешение — отдельные этапы, не автоматический deploy после локального PASS.
