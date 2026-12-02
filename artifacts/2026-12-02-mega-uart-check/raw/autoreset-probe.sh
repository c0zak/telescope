set -u
port=/dev/serial/by-id/usb-FTDI_USB__-__Serial-if00-port0
path=/dev/serial/by-path/pci-0000:00:14.0-usb-0:5.1.1.3:1.0-port0
a=/home/vmotchenko/.arduino15/packages/arduino/tools/avrdude/8.0.0-arduino1/bin/avrdude
conf=/home/vmotchenko/.arduino15/packages/arduino/tools/avrdude/8.0.0-arduino1/etc/avrdude.conf
date --iso-8601=ns
[ -e "$port" ] && [ -e "$path" ] && [ "$(readlink -f "$port")" = "$(readlink -f "$path")" ] || exit 20
props=$(udevadm info --query=property --name="$port")
printf '%s\n' "$props" | sed -n '/^DEVNAME=/p;/^ID_VENDOR_ID=/p;/^ID_MODEL_ID=/p;/^ID_SERIAL=/p;/^ID_PATH=/p'
printf '%s\n' "$props" | sed -n '/^ID_VENDOR_ID=0403$/p' | read -r expected || exit 21
printf '%s\n' "$props" | sed -n '/^ID_MODEL_ID=6001$/p' | read -r expected || exit 22
[ -r "$port" ] && [ -w "$port" ] && [ -x "$a" ] && [ -r "$conf" ] || exit 23
if fuser "$port"; then printf 'STOP foreign holder\n';exit 24;fi
work=$(mktemp -d /tmp/mega-uart-health.XXXXXX)
printf 'PRIVATE_TMP=%s\n' "$work"
for n in 1 2 3; do
 if fuser "$port"; then printf 'STOP foreign holder\n';exit 24;fi
 date --iso-8601=ns
 printf 'ATTEMPT=%s ARGV=timeout --signal=INT --kill-after=1s 10s %s -N -C %s -p m2560 -c wiring -P %s -b 115200 -n -D -U signature:r:%s/signature-%s.hex:h\n' "$n" "$a" "$conf" "$port" "$work" "$n"
 timeout --signal=INT --kill-after=1s 10s "$a" -N -C "$conf" -p m2560 -c wiring -P "$port" -b 115200 -n -D -U "signature:r:$work/signature-$n.hex:h" > "$work/attempt-$n.log" 2>&1
 rc=$?
 printf 'ATTEMPT_RC=%s\n' "$rc"
 cat "$work/attempt-$n.log"
 if [ -f "$work/signature-$n.hex" ]; then
  cat "$work/signature-$n.hex"
  python3 - "$work/signature-$n.hex" <<'PY'
import sys,re,pathlib
s=pathlib.Path(sys.argv[1]).read_text();v=re.findall(r'0x[0-9a-fA-F]+',s)
b=bytes(int(x,16) for x in v)
print('SIGNATURE_HEX='+b.hex())
sys.exit(0 if b==bytes.fromhex('1e9801') else 2)
PY
  sigrc=$?
  if [ "$rc" -eq 0 ] && [ "$sigrc" -eq 0 ]; then printf 'RESULT=PASS_SIGNATURE_1e9801\n';break;fi
  printf 'STOP signature mismatch or incomplete result\n';exit 25
 fi
 sleep 1
done
date --iso-8601=ns
printf 'FINAL_HOLDERS\n'
fuser -v "$port" 2>&1 || true
