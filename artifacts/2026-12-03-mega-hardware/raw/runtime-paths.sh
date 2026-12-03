set -u
printf 'TIME\n';date --iso-8601=ns
printf '\nKNOWN TEMP PROJECT FILES\n'
for directory in /tmp/eq3-* /tmp/mount-service-* /tmp/camera-split-* /tmp/wasd-*; do
 [ -d "$directory" ] || continue
 [ "$(stat -c %u "$directory")" = "$(id -u)" ] || continue
 find "$directory" -maxdepth 2 -type f \( -name mount-service -o -name mountctl -o -name wasd -o -name camera-split -o -name '*config*.json' \) -print 2>/dev/null
 done
printf '\nKNOWN AVR TOOL CONFIG\n'
stat -c '%n %F %s %a %U:%G' /home/vmotchenko/.arduino15/packages/arduino/tools/avrdude/8.0.0-arduino1/bin/avrdude /home/vmotchenko/.arduino15/packages/arduino/tools/avrdude/8.0.0-arduino1/etc/avrdude.conf
printf '\nRECENT TARGET USB KERNEL EVENTS\n'
journalctl -k --since '-15 min' --no-pager -o short-iso 2>&1 | sed -n '/usb 3-5.1.1.3/p;/ftdi_sio/p;/ttyUSB0/p;/over-current/p;/Permission denied/p;/Hint:/p'
