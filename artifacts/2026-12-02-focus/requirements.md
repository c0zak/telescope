# FOCUS: критерии приёмки

Нормативный источник: [decisions.md](decisions.md), [WASD_FOCUS.md](../../WASD_FOCUS.md). Критерии ниже отделены от доступных результатов; current-release software/build gates PASS, аппаратный этап не выполняется. Software/AVR SIM не являются физическими полушагами или измерением механики.

| ID | Проверяемый контракт | Доказательства |
|---|---|---|
| F01 | Согласованное обновление компонентов; новое ПО поддерживает old FW1.0.0 focus0, protobuf IDs/RADEC semantics сохранены | Source/API compatibility tests |
| F02 | Восемь фаз; соседний переход=1 halfstep, restore последней фазы без counter; STATUS/duplicate не energize | Native + actual AVR SIM GPIO |
| F03 | enabled/energized отдельно; normal auto-off сохраняет enabled; новая принятая motion отменяет старый timer и ждёт readiness | Timing/state tests |
| F04 | Int64 conditional position, MOVE_TO только после operator position-set; reboot/lost reference требует новой привязки; без mm/fake 45 mm bounds | Protocol/API/config tests |
| F05 | Space/STOP MOUNT RADEC only, STOP FOCUS only, STOP ALL all, ESTOP/DISARM all; quarantine per channel | Firmware/Serial/service/UI tests |
| F06 | QE+finite 1/10/100 одна independent Focus lease; conflict finite/QE явно определён, stale queue нет; DONE release без active user action | Arbitration/concurrency tests |
| F07 | Focus loss/close/expiry отменяют только собственные Focus operations; mount tracking/guiding/manual не затрагиваются | Synthetic service/UI tests |
| F08 | Configurable 100/20/max 200 halfsteps/s, accel/decel 200/s², auto-off 500 ms, phase ready 20 ms; controlled reversal/exact finite/DONE boundary | Native/AVR timing tests |
| F09 | Safe mouse press/hold/up outside widget либо отказ continuous mouse без global hook; keyboard и finite в приоритете | Local UI wrapper tests; native scope отдельно |
| F10 | Compact Focus без PULSE-bloat, Flash/SRAM/stack/ISR/Serial под 3 motors и RADEC regressions; critical shortage→report/stop before flash | UNO build + current ELF AVR SIM/resource report |

Численный conservative max finite displacement и finite/QE arbitration должны быть явно зафиксированы владельцами контракта, а не придуманы документацией. FOCUS PULSE/Autofocus algorithm/INDI driver/heaters/auto calibration вне scope. Physical direction, шаги/мм, скорость под нагрузкой, люфт и механические пределы UNKNOWN до отдельно разрешённых испытаний.

## Доступные доказательства до общего gate

Firmware/Serial owner [implementation-kepler.md](implementation-kepler.md) завершил current-ELF 18/18 AVR SIM, native ASan/UBSan, Serial 22/race и bounded fuzz. F02–F05/F08/F10 покрыты в описанном SIM объёме; физические свойства этим не подтверждаются. Resource observations: Flash 30484, static SRAM 1260, stack 413/minGap 374, ISR 1208/2048, STATUS 340.552мс; это observed, не formal bound.

Backend [implementation.md](implementation.md) и [UI evidence](ui-toolkit.md) содержат scoped synthetic результаты, включая owned preemption/STOP isolation/legacy focus0/finitebound 20. Local Xvfb 6/6 — не новый Ubuntu/реальный FOCUS proof. Общая source-consistent cross-layer tests/race/vet и local immutable host build/ABI/CLI PASS; release review PASS в отдельном отчёте.

## Финальный программный результат

[authoritative validation evidence](raw/validation-source-manifest.json): оба module full tests/race/vet EXIT0,39 Mount acceptance(10 FOCUS),25 WASD acceptance(2 новых top-level+9 новых cross-layer subcases), source consistency unchanged. Три config examples проверены actual Config.Load. Это software coverage F01–F09 в описанном validation scope; F02/F03/F05/F08/F10 дополняются current-ELF 18/18 AVR SIM и resource report. F09 continuous mouse не реализован по утверждённому fallback, keyboard/finite tested; realUbuntu/target FOCUS events не заявляются. [binaries.md](binaries.md) — local exact build/ELF/CLI, [deployment.md](deployment.md) — NOT PERFORMED. PHYSICAL upload/движение/направление/нагрузка/мм остаются NOT PERFORMED и не разрешены.
