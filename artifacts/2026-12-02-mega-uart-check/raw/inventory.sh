set -u
date --iso-8601=ns
hostname
id
lsusb
ls -l /dev/serial/by-id /dev/serial/by-path 2>/dev/null || true
for node in /dev/ttyUSB* /dev/ttyACM*; do
 [ -e "$node" ] || continue
 printf '\nPORT %s\n' "$node"
 stat -c '%n %F %a %U:%G' "$node"
 udevadm info --query=property --name="$node" | sed -n '/^DEVNAME=/p;/^DEVPATH=/p;/^ID_VENDOR/p;/^ID_MODEL/p;/^ID_SERIAL/p;/^ID_USB_DRIVER/p;/^ID_PATH=/p'
 printf 'USER_ACCESS read='; test -r "$node" && printf yes || printf no
 printf ' write='; test -w "$node" && printf yes || printf no
 printf '\nHOLDERS\n'
 fuser -v "$node" 2>&1 || true
 done
printf '\nKNOWN TOOLS\n'
for tool in avrdude arduino-cli python3 timeout fuser lsof; do command -v "$tool" || true; done
a=/home/vmotchenko/.arduino15/packages/arduino/tools/avrdude/8.0.0-arduino1/bin/avrdude
if [ -x "$a" ]; then "$a" -? 2>&1 | head -n 8; fi
