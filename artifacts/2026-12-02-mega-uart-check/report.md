# Mega via USB–TTL: initial inventory

Status: **BASIC UART/BOOTLOADER READINESS PASS.** On2026-12-02 at23:58:22–23:58:23MSK, AVRDUDE successfully read ATmega2560 signature **1e9801** on the first attempt at115200baud; exit0. This verifies adapter→UART→bootloader communication and signature access, not all RAM/Flash/GPIO/timers/application or motor behavior.

User confirmed FTDI TX→Mega D0/RX0, RX→D1/TX0,5V→5V, common GND, and later FTDI DTR→100nF film capacitor→Mega RESET. Nothing else was connected. Coordinator authorized that reset and signature-only check. Exact FTDI identity/topology/access were rechecked; no visible port holder before or after. Port-owning process ended normally. No firmware/Flash/EEPROM/fuse writes or erase, no application/PING/motion commands. The3-byte signature was written only to a host output file, not to the MCU. Unknown application/startup state after AVRDUDE close was not tested.

Remote evidence directory: `/tmp/mega-uart-health.J0W6hI`; signature file `signature-1.hex`, text `0x1e,0x98,0x1`. Full exact command, timestamps, output and exitcode: [autoreset probe](raw/autoreset-probe.txt); [executed bounded script](raw/autoreset-probe.sh). Remaining two allowed attempts were not used because the first succeeded.

Initial inventory below is historical (23:40:58MSK) and did not open the port. ESP and previous Mega/WASD development remain paused.


- Adapter: FTDI FT232 UART, USB0403:6001, driver ftdi_sio.
- Current port: `/dev/serial/by-id/usb-FTDI_USB__-__Serial-if00-port0` → `/dev/ttyUSB0`.
- Physical-path alias: `/dev/serial/by-path/pci-0000:00:14.0-usb-0:5.1.1.3:1.0-port0`.
- Permissions:0660 root:dialout; user vmotchenko belongs to dialout and has read/write access.
- Unprivileged fuser showed no holders; this is not proof that every privileged process FD is visible.
- No unique adapter serial-number value appears in the udev ID_SERIAL string; the by-id name can collide with another identical adapter. Recheck identity/topology before use.
- USB enumeration identifies the FTDI adapter, not the Mega2560 behind UART.

Existing known AVRDUDE binary responds to help:
`/home/vmotchenko/.arduino15/packages/arduino/tools/avrdude/8.0.0-arduino1/bin/avrdude`.
Its existing config was recorded previously at sibling `../etc/avrdude.conf`; this inventory did not open a serial device or revalidate its complete version string. No tool was installed.

Initial pending plan (subsequently resolved above): confirm Mega RX0/D0 and TX0/D1 versus adapter TX/RX, common ground, supply arrangement, logic level, and whether DTR/RTS reaches RESET. Only after that and coordinator GO may one bounded bootloader/signature attempt be planned. A USB–TTL adapter alone cannot establish MCU health. Do not send PING or arbitrary bytes to unknown application firmware; do not scan baud rates, flash, erase or write fuses/EEPROM.

Raw evidence: [inventory output](raw/inventory.txt), [exact read-only script](raw/inventory.sh). SSH used existing gate→jumper with BatchMode, strict known-host checks, no agent forwarding or control sockets. No network settings changed.
