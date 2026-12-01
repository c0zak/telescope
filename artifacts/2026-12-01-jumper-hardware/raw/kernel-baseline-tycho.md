# Журнал ядра — исходная проверка Тихо Браге

Источник: read-only SSH, remote 2026-12-01T22:18:15+03:00, `motchenko-nix`, user `vmotchenko` uid 1000, groups adm/dialout/… . Это отчёт агента, не полный stdout.

`dmesg --ctime --level=emerg,alert,crit,err,warn`: отказ `Operation not permitted`; sudo не применялся. `journalctl -k -n 100 --no-pager -o short-iso` доступен.

Исторические события до текущих испытаний:

- 21:45:55+03:00: `usb 3-5.1.1 clear tt 3 (93c3) error -71` (повторяется); массовые disconnect ветки 3-5; `usb usb4-port1` и `usb3-port5 over-current condition`.
- 21:46:02: переобнаружены Arduino VID:PID 2341:0043 serial 557353232353515050C1, ttyACM0 и SV105 0ac8:3520 SN0001 uvcvideo.
- Последний иной reset до сессии — 22:01:27 на USB3-3.4.3, другой камере.

В последних 100 записях нет новых событий 22:01:27–22:18:15. Дополнительная проверка `journalctl -k --since=2026-12-01T22:17:00+03:00 --no-pager -o short-iso` при remote 22:18:32 вернула `-- No entries --`.

Полная матрица Галилея началась remote 2026-12-01T22:19:07.283625+03:00. Ранний отдельный probe был около 22:18; ошибочное предварительное обозначение окна probe «22:19–22:20» не используется. Финальное полное окно журнала сохраняется отдельно после завершения всех захватов.
