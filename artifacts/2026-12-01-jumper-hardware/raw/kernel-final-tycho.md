# Итоговое окно kernel journal — Тихо Браге

Read-only SSH, remote date `2026-12-01T22:23:48+03:00`.

```sh
journalctl -k --since=2026-12-01T22:17:00+03:00 --no-pager -o short-iso
```

Фактический результат:

```text
-- No entries --
```

Окно охватывает исходное чтение 22:17:29, матрицу 22:19:07.283625–22:22:27.105677, дополнительный sample/exposure100 с 22:23:00.950760 и восстановление 22:23:09.057718; все timestamps +03:00. Новых kernel-событий, включая USB/UVC/reset/disconnect/−71/over-current, в доступном journal за это окно нет. Это не доказывает отсутствие потерь/ошибок кадров: V4L2 error flags в тестах присутствовали.

Старые ошибки повторно подтверждены командой:

```sh
journalctl -k --since=2026-12-01T21:45:50+03:00 --until=2026-12-01T21:45:59+03:00 --no-pager -o short-iso | tail -n 25
```

Все следующие события имеют timestamp `2026-12-01T21:45:55+03:00`: повторяющиеся `usb 3-5.1.1: clear tt 3 (93c3) error -71`; disconnect USB3-5 / 3-5.1 / 3-5.1.1 / 3-5.1.1.3 / 3-5.1.1.4 / 3-5.1.5 / 3-5.5; reset high-speed USB3-3.4.3 device10; `usb usb4-port1: over-current condition`; USB4-1 / 4-1.1 / 4-1.1.1 disconnect; `usb usb3-port5: over-current condition`.

`dmesg` — `Operation not permitted`; sudo не использовался. Настройки/файлы/USB не менялись. SSH обеих ступеней: BatchMode=yes, StrictHostKeyChecking=yes, UpdateHostKeys=no, ForwardAgent=no, ControlMaster=no, ControlPath=none, ConnectTimeout=10. Помимо блока `-- No entries --`, данный файл является переданным отчётом агента, а не полным raw stdout старого журнала.
