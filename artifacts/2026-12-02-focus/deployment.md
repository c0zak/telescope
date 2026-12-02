# FOCUS: deployment NOT PERFORMED

**Никаких SSH, target inventory/staging, реальных GUI/Serial/device opens, reset/flash/motion.** Пользователь отключил периферию, все текущие проверки только local/synthetic. Старые target files/процессы/реальный ESTOP не затронуты. Предыдущие разрешения аппаратных действий не использовались для FOCUS.

## Что готово локально

После owner freeze собраны Mount Service1.1.0, mountctl1.1.0, WASD0.2.0; local ELF и ранние help/version прошли. Exact identities:[binaries.md](binaries.md), [build-final-binaries.json](raw/build-final-binaries.json). Mount/mountctl CGO0/static; WASD CGO1/X11, historical ABI preflight против978e4/maxGLIBC2.38. Новых target paths нет, runtime на jumper не проверялся.

Firmware1.1.0/proto1 собрана и measured отдельно Кеплером:[report](implementation-kepler.md). Этот владелец не повторял AVR build/native/simavr и не загружал firmware. Старый firmware hardware PASS относится к старой версии и не подтверждает FOCUS.

## Что нельзя выводить из результатов

Local synthetic acceptance, AVR simulation, static ELF или help/version не означают, что FOCUS подключён правильно, фазовый порядок/направление/ход/нагрузка измерены или мотор двигался. Новое host ПО обязано поддерживать legacyFW1.0/focus0; это software compatibility contract, не свежий target proof. Позиции — условные полушаги, не mm и не энкодер.

Для любого будущего аппаратного этапа нужно новое явное GO пользователя. Сейчас не создаются автоматические утренние проверки, systemd/autostart/udev/modules/network изменения или launch-команды, будто новая firmware уже на target. Старые release artifacts/raw остаются неизменными; mutable local bin outputs обновлены по поручению.

[Окружение и команды](environment.md), [новые binaries и ограничения](binaries.md). Этот отчёт — завершённая фиксация отсутствия deployment, а не ожидаемый target PASS.
