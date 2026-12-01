# Контролы камеры

Исходное чтение: 2026-12-01T22:19:07.283625+03:00. Источник: `v4l2-ctl --list-ctrls-menus` в `raw/camera-tests.jsonl`, initial.controls. Это исходные значения до тестов; изменения и финальное сравнение приведены ниже.

```text

User Controls

                     brightness 0x00980900 (int)    : min=-64 max=64 step=1 default=0 value=0 flags=0x00001000
                       contrast 0x00980901 (int)    : min=0 max=64 step=1 default=32 value=32 flags=0x00001000
                     saturation 0x00980902 (int)    : min=0 max=128 step=1 default=64 value=64 flags=0x00001000
                            hue 0x00980903 (int)    : min=-40 max=40 step=1 default=0 value=0 flags=0x00001000
        white_balance_automatic 0x0098090c (bool)   : default=1 value=1
                          gamma 0x00980910 (int)    : min=72 max=500 step=1 default=100 value=100 flags=0x00001000
                           gain 0x00980913 (int)    : min=0 max=100 step=1 default=0 value=100 flags=0x00001000
           power_line_frequency 0x00980918 (menu)   : min=0 max=2 default=1 value=1 (50 Hz)
				0: Disabled
				1: 50 Hz
				2: 60 Hz
      white_balance_temperature 0x0098091a (int)    : min=2800 max=6500 step=1 default=4600 value=4600 flags=inactive, 0x00001000
                      sharpness 0x0098091b (int)    : min=0 max=6 step=1 default=3 value=3 flags=0x00001000
         backlight_compensation 0x0098091c (int)    : min=0 max=2 step=1 default=1 value=1 flags=0x00001000

Camera Controls

                  auto_exposure 0x009a0901 (menu)   : min=0 max=3 default=3 value=1 (Manual Mode)
				1: Manual Mode
				3: Aperture Priority Mode
         exposure_time_absolute 0x009a0902 (int)    : min=1 max=5000 step=1 default=157 value=300 flags=0x00001000
     exposure_dynamic_framerate 0x009a0903 (bool)   : default=0 value=0
```

Режим исходно ручной (`auto_exposure=1`); `exposure_time_absolute=300`, `gain=100`, `exposure_dynamic_framerate=0`, авто-баланс белого включён. Диапазон экспозиции 1–5000 — значения V4L2-контрола; физическая длительность отдельно не измерена.

После основной матрицы изменена только ручная экспозиция до 100 для MJPG 640×480: контрол прочитан как 100 при прежнем gain 100; steady cadence вырос с 16.6590 до 29.9752 FPS. После пробы восстановлены экспозиция 300, YUYV 640×480 и 30 FPS. Исходный `initial.all.output` и последний `final.all.output` **байт-в-байт равны**, независимо проверено Vera Rubin. Все controls и reported format/FPS восстановлены. Источник последнего snapshot: `raw/camera-exposure-sample.jsonl`, final, 22:23:09.057718+03:00.

В нашей серии не выполнялись sweep gain, автоматической экспозиции и всех комбинаций controls. Отдельный пользовательский лог имеет другие снимки controls; см. [user-provided-camera-check.md](user-provided-camera-check.md), он не замещает наши baseline/final значения.
