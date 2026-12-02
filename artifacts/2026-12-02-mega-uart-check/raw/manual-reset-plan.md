# Pending manual-RESET probe plan

Wiring confirmed by user: adapter TX→Mega D0/RX0; RX→D1/TX0;5V→5V;common GND; no other connections. In particular no DTR/RTS/RESET wire and no connected GPIO drivers.

Await coordinator's explicit reset window before opening the port. No command in this plan has yet been run against the UART.

Use existing AVRDUDE8 binary/config, exact stable FTDI by-id, ATmega2560, Arduino Mega wiring/STK500v2 protocol,115200 only. The programmer may toggle adapter DTR/RTS, but these have no physical RESET connection. A user must press/release Mega RESET to enter its existing bootloader. This is a flash-resident AVR bootloader, not immutable ROM; absence/wrong bootloader or timing can prevent response without proving a dead MCU.

For each attempt:

```
timeout --signal=INT --kill-after=1s 8s \
 /home/vmotchenko/.arduino15/packages/arduino/tools/avrdude/8.0.0-arduino1/bin/avrdude \
 -N -C /home/vmotchenko/.arduino15/packages/arduino/tools/avrdude/8.0.0-arduino1/etc/avrdude.conf \
 -p m2560 -c wiring \
 -P /dev/serial/by-id/usb-FTDI_USB__-__Serial-if00-port0 \
 -b 115200 -n -D -U signature:r:<privateTMP>/signature-N.hex:h
```

-N ignores personal rc; -n disallows writes; -D disables autoerase. No -e/-F/-U write/fuse/EEPROM/flash operations. The only requested memory is3-byte chip signature. No arbitrary ASCII probe/PING, baud scan, firmware replacement or application movement command.

Maximum8attempts,1s gaps, each8s plus1s forced-stop limit; totalbounded below90s including checks. Stop immediately on rc0 and signature1e9801; any successfully returned other signature is a mismatch and stops the entire window. Preserve per-attempt times, exit codes, signature/output. Before attempts verify current by-id/bypath agreement, VID0403/PID6001, access and no visible foreign holder; never kill another process. End by confirming owned process/FD closure. Full privileged FD visibility was not established.
