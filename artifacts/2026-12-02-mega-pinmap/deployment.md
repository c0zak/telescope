# Mega new-pinmap: deployment NOT PERFORMED

**Никаких SSH, Serial/device opens, target inventory/staging/GUI, reset/upload/flash/motion.** Все тесты только local/synthetic. Новое пользовательское разрешение на software pinmap не использовалось как аппаратное окно. Старые target files/процессы/ESTOP, firmware и release artifacts не затрагивались.

## Что готово локально

Mount Service1.2.1, mountctl1.2.1 и WASD0.2.2 собраны после explicit Go freeze/targeted green; exact ELF/ABI/early help-version PASS. [Binaries](binaries.md), [build identities](raw/build-final-binaries.json).44production inputs неизменны до/после. Mount/CLI staticCGO0; WASD dynamicCGO1/historicalABI2.38vsoldtarget2.39. Новых target paths нет, runtime на jumper не проверялся.

## Отдельный firmware/electrical profile

FW1.2.1 новый pinmap:RA22/23/24,DEC25/26/27,FOCUS37/36/35/34;D42PL7constantlogicHIGH из earlyinit, D28 unused. Это software contract и core mapping, не измеренная разводка/напряжение/нагрузка. Состояние GPIO до выполнения приложения не подтверждено этим отчётом.

Текущий Mega ELF/HEX/21-case GPIO+resource gate Кеплера PENDING независимо от успешного Go build. Этот владелец firmware не пересобирал/не прошивал. Старый MEGA1.2.0 не принимается новым host из-за другого электрического profile; это намеренный guard, а не повод снять identity checking. UNO1.0/1.1 compatibility проверяется отдельно синтетически.

Mega by-id/VID:PID/serial неизвестны: hardware inventory запрещена до нового GO. Uno address не выдаётся за найденный Mega device. Для любой будущей проверки проводов/платы, flash или движения нужно новое явное GO пользователя. Сейчас не создаются scheduled tests/systemd/autostart/udev/modules/network изменения или launch-команды, будто1.2.1 уже стоит на устройстве.

Старые Mega/FOCUS/UNO raw и resource evidence остаются immutable; текущие mutable local bin outputs обновлены по поручению и после build стабильны. [Environment/commands](environment.md), [evidence](binaries.md).
