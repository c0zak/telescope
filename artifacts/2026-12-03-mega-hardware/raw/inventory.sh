set -u
date --iso-8601=ns
hostname
id
printf '\nUSB\n'
lsusb
printf '\nSERIAL ALIASES\n'
ls -l /dev/serial/by-id /dev/serial/by-path 2>/dev/null || true
for node in /dev/ttyUSB* /dev/ttyACM*; do
 [ -e "$node" ] || continue
 printf '\nSERIAL %s\n' "$node"
 stat -c '%n %F %a %U:%G' "$node"
 udevadm info --query=property --name="$node" | sed -n '/^DEVNAME=/p;/^DEVPATH=/p;/^ID_VENDOR/p;/^ID_MODEL/p;/^ID_SERIAL/p;/^ID_USB_DRIVER/p;/^ID_PATH=/p'
 printf 'USER_ACCESS read='; test -r "$node" && printf yes || printf no
 printf ' write='; test -w "$node" && printf yes || printf no
 printf '\nHOLDERS\n'; fuser -v "$node" 2>&1 || true
 done
printf '\nVIDEO SYSFS AND HOLDERS (no device open)\n'
for node in /sys/class/video4linux/video*; do
 [ -d "$node" ] || continue
 printf '%s ' "$node";cat "$node/name"
 fuser -v "/dev/$(basename "$node")" 2>&1 || true
 done
printf '\nPROJECT AND DESKTOP PROCESSES\n'
ps -eo uid,pid,ppid,etimes,comm,args | awk '$5 ~ /^(camera-split|mount-service|mountctl|wasd|ffmpeg|vlc|Xorg|Xwayland|kwin_x11|kwin_wayland|plasmashell|serial-monitor)$/ {print}'
printf '\nPROJECT UNIX SOCKETS\n'
ss -xlpn | sed -n '/mount-service/p;/mount.sock/p;/camera-split/p;/wasd/p'
printf '\nUSER UNIT STATUS\n'
systemctl --user --no-pager --plain list-units --all 2>&1 | sed -n '/mount-service/p;/camera-split/p;/wasd/p;/Failed to connect/p'
printf '\nEXISTING TOOLS\n'
for tool in avrdude arduino-cli python3 timeout fuser lsof v4l2-ctl ffmpeg; do command -v "$tool" || true;done
a=/home/vmotchenko/.arduino15/packages/arduino/tools/avrdude/8.0.0-arduino1/bin/avrdude
if [ -x "$a" ]; then "$a" -? 2>&1 | tail -n 8;fi
printf '\nSESSION\n'
loginctl list-sessions --no-legend 2>&1 || true
