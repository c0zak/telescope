# Mega upload: write and readback verification PASS

03.12.2026,16:56:21UTC /19:56:21MSK. Motor-winding power was kept OFF by the
operator during backup/reset/upload. The operator separately confirmed the new
wiring and free10–20step travel; that authorization was not used for movement
by this executor.

Current application: fw1.3.0/proto1/MEGA2560, **no D42 source HIGH**.
RA STEP/DIR/EN D45/23/24; DEC D2/26/27; FOCUS D37/36/35/34. Each DRV8825
nFAULT has its own4.7kΩ pull-up to5V. D42 is unused. NTC/PWM remain reserved,
without added ADC acquisition or heater control.

## Candidate and transport binding

[local-preflight.json](local-preflight.json) verifies all12declared source
hashes, ELF/HEX byte hashes/sizes, AVR6 identity, no old startup-HIGH symbol,
and Intel HEX checksums/address bounds. The exact app-only HEX contains32994
bytes at0x0000–0x80e1; no bootloader addresses are included.

- HEX SHA256: `f2f940a971402d9df4b49c655b958fe2f5e49db3c9a688a0a1f45607fa555e5c`.
- ELF SHA256: `74d53f51829f6d868b8a3570977512cfbd1576425a13ab8082b04dfbfcf12344`.
- Signature read twice: `1e9801` (ATmega2560).
- FTDI0403:6001, ftdi_sio, no established unique USB serial.
- By-id: `/dev/serial/by-id/usb-FTDI_USB__-__Serial-if00-port0` → `/dev/ttyUSB0`.
- By-path: `/dev/serial/by-path/pci-0000:00:14.0-usb-0:5.1.1.3:1.0-port0`.

Both links were matched immediately before access; by-id identifies the FTDI
adapter, not an independently identified Mega board. Before every avrdude
operation the topology/permissions and empty fuser result were checked.
The previously operator-attested FTDI connection uses TX→RX0/D0, RX→TX0/D1,
common GND,5V and DTR through100nF to RESET. Successful bootloader access was
observed here; capacitor/wiring values were not physically measured.

SSH used the existing gate→jumper route, with BatchMode=yes,
StrictHostKeyChecking=yes, UpdateHostKeys=no, ForwardAgent=no,
ControlMaster=no, ControlPath=none and ConnectTimeout=10 at both hops.
No SSH/network configuration or remote repositories were changed.
Only a private temporary directory `/tmp/eq3-mega-no-d42.Adb1SW` was created
on jumper. The transferred HEX hash was checked there before access.

## Backup and programming

AVRDUDE8.0-arduino.1:
`/home/vmotchenko/.arduino15/packages/arduino/tools/avrdude/8.0.0-arduino1/bin/avrdude`,
with sibling `etc/avrdude.conf` explicitly selected. `-N` ignored per-user rc.
Installed Arduino AVR1.8.8 `boards.txt` corroborates m2560, wiring and115200baud.

Two separate read-only invocations requested signature and full flash using
`-p m2560 -c wiring -b115200 -n -D -A`. Each read262144bytes; both copies
match SHA256 `0ca71993b4a7317975883f35bd9c5f5d3f70cf7a3511bf850d21fde864df0a9d`.
The copies were fetched locally and made read-only; see
[backup-summary.json](backup-summary.json) and
[backup-bindings.json](backup-bindings.json). They represent the returned full
address range, not an independent proof of bootloader read-protection/content
or a classified identity of the previous application.

Application programming requested only:

```text
-p m2560 -c wiring -P <verified-by-id> -b115200 -D
-U flash:w:/tmp/eq3-mega-no-d42.Adb1SW/application.hex:i
```

No `-V`, signature override, chip erase, fuse or EEPROM operation was requested.
Normal avrdude auto-verification read the programmed bytes back and reported
`32994 bytes of flash verified`, exit0. Write8.31seconds, readback7.09seconds.
Exact executed commands, UTC phase timestamps and raw receipts are retained in
[transport.py](transport.py), [transport-events.jsonl](transport-events.jsonl),
[raw/upload.stdout](raw/upload.stdout) and [upload-receipt.json](upload-receipt.json).

## Ownership handoff and limits

The root coordinator was notified immediately after verified upload. All
avrdude/SSH child processes completed. A fresh **read-only fuser** check found
no owner; no raw stationary TTY was opened afterward. Exact released-port
receipt: [serial-handoff.json](serial-handoff.json).

Root transferred sole Serial ownership to Cassini/MountService for BOOT,
HELLO→INFO before PING, CAPS/STATUS/config readback. Winding power was to remain
OFF until that service connection's DTR resets completed. This executor sent
no HELLO, ARM, ENABLE, motion, ZERO, config setter or fault-clear command.
Stationary protocol identity and subsequent controlled movement are separate
stages owned by that executor, not claims of this upload report. Software
default-disabled state is not an electrical GPIO/coil measurement or physical
timing proof.
