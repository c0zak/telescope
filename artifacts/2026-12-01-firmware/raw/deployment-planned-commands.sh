# CURRENT CANDIDATE SHA256 9cf5db01b695a947bfb0d0e3a545fe6462b8d8047455f8f86e1d58995a271506
# Source snapshot: artifacts/2026-12-01-firmware/raw/deployment-candidate-app.hex
# Previous73366 candidate SUPERSEDED, never upload.
# TEMPLATE ONLY: do not execute before coordinator GO.
# All files belong in one newly created target /tmp directory, outside repos.
# Each avrdude invocation opens/resets the Arduino; no automatic retries.

AVRDUDE=/home/vmotchenko/.arduino15/packages/arduino/tools/avrdude/8.0.0-arduino1/bin/avrdude
AVRCONF=/home/vmotchenko/.arduino15/packages/arduino/tools/avrdude/8.0.0-arduino1/etc/avrdude.conf
PORT=/dev/serial/by-id/usb-Arduino__www.arduino.cc__0043_557353232353515050C1-if00
WORKDIR=<new-target-tmp-dir>

# Backup session, read-only, strict m328p signature (expected 1e950f).
# No -F override. No -e, no fuse/lock/bootloader writes.
# Full flash output preserved including FF tail; read twice in one connection.
"$AVRDUDE" -N -C "$AVRCONF" -p m328p -c arduino -b 115200 -P "$PORT" -n -D -A -v \
 -U "flash:r:$WORKDIR/flash-before-a.bin:r" \
 -U "flash:r:$WORKDIR/flash-before-b.bin:r" \
 > "$WORKDIR/backup.stdout" 2> "$WORKDIR/backup.stderr"

# STOP FOR GATE: signature 1e950f, exit0, both files32768bytes,
# identical SHA256, nonempty/nonuniform application, validresetvector,
# Bootloader reference comparison is informational; unknown version alone
# does not block a verified application backup. Copy backups/logs locally first.
# Create rollback application HEX below0x7e00 only; never fullflashwrite.
# Do not call EEPROM read a backup unless actual bootloader supports it:
# standard Uno Optiboot ignores memorytype and reads flash instead.

# Write is a separate step, only after backup gate and coordinator release.
# -D disables autoerase. Default autoverify remains enabled (no -V).
"$AVRDUDE" -N -C "$AVRCONF" -p m328p -c arduino -b 115200 -P "$PORT" -D -v \
 -U "flash:w:$WORKDIR/EQ3Controller.ino.hex:i" \
 > "$WORKDIR/upload.stdout" 2> "$WORKDIR/upload.stderr"

# STOP FOR GATE: exit0 plus log proves written+verified exact image.
# No probe on ambiguous write/verify, no retries, no implicitrollback.
# Only after write+verify and explicit coordinator probe release:
"$WORKDIR/firmware-probe" --port "$PORT" --confirmed-flash --boot-wait=3s --observe=2s \
 > "$WORKDIR/probe.jsonl" 2> "$WORKDIR/probe.stderr"

# Finally inspect fuser/holders, kernel errors and copy all logs locally.
# Never send ARM/ENABLE/RATE/MOVE/MOVE_TO/PULSE/ZERO.
