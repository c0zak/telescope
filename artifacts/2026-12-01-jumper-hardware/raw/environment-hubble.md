# Окружение jumper — Хаббл

Источник: read-only SSH, 2026-12-01T22:17:58+03:00. Hostname `motchenko-nix`.

- Ubuntu 24.04.5 LTS Noble (`VERSION_ID=24.04`), Linux `7.0.0-42-generic #42~24.04.1-Ubuntu SMP PREEMPT_DYNAMIC x86_64`.
- Intel Core Ultra 7 165U, 14 online logical CPUs (0–13); `lscpu` сообщает 12 cores/socket, 1 socket, 400–4900 MHz.
- RAM: total 30 GiB, used 23 GiB, free 2.7 GiB, available 6.9 GiB. Swap: total 8 GiB, used 4.4 GiB, free 3.6 GiB.
- Uptime 20 days 25 min, 16 users; load averages 2.06, 1.89, 1.83.
- `v4l2-ctl` 1.26.1 (`/usr/bin/v4l2-ctl`); ffmpeg 6.1.1-3ubuntu5 (GCC 13); Python 3.12.3; usbutils 017; udevadm 255; journalctl установлен.
- SSH user `vmotchenko`, uid 1000. Groups: adm,dialout,cdrom,sudo,dip,plugdev,users,lpadmin,docker.
- `journalctl -k` доступен; `dmesg` — `Operation not permitted`. Повышение привилегий не применялось.

USB-топология: USB3 root 480M → port5 hub071/5p → port1 hub072/5p → port1 hub074/4p → port3 Arduino076 cdc_acm 12M (interfaces0,1); port4 SV105077 uvcvideo 480M (interfaces0,1). Параллельная USB4 root 20000M/x2 → port1 hub011 5000M → port1 hub012 5000M → port1 hub013 5000M. Скорость SuperSpeed-хабов не является скоростью камеры.

Другие video-устройства: USB3-3.4.3 dev010 и USB3-9 dev009, не SV105. Последний иной reset до проверки — 22:01:27 на USB3-3.4.3; также 21:56:53 reset на том же устройстве.

Выполнены только команды чтения: `date -Is`, `hostname`, `cat /etc/os-release`, `uname -a`, `lscpu | head -24`, `free -h`, `uptime`, `command -v` для перечисленных утилит, `v4l2-ctl --version`, `ffmpeg -version | head -3`, `python3 --version`, `lsusb --version`, `udevadm --version`, `lsusb -t`, `id`, `journalctl -k -n5 --no-pager`, `dmesg --level=err,warn | tail -15`.

Это переданный агентом отчёт, не полный необработанный stdout.
