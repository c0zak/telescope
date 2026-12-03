#!/bin/sh
set -eu
if [ "$#" -lt 2 ]; then
  echo 'Usage: run-mega.sh LOCAL_MEGA2560.elf OUTPUT_PREFIX [case]' >&2
  echo 'Local AVR6 simulation only; never opens hardware/network.' >&2
  exit 2
fi
mega_test_dir=$(CDPATH= cd -- "$(dirname -- "$0")" && pwd)
case "$1" in *.elf) ;; *) echo 'Only local .elf input accepted' >&2; exit 2;; esac
if [ ! -f "$1" ]; then echo 'ELF file not found' >&2; exit 2; fi
mega_output_dir=$(dirname -- "$2")
mega_build_dir=${EQ3_AVR_BUILD_DIR:-"$mega_test_dir/../../.build/mega-step-avr/$(basename -- "$2")"}
mkdir -p "$mega_output_dir" "$mega_build_dir"
mega_snapshot="$mega_build_dir/input.elf"
cp -- "$1" "$mega_snapshot"
mega_elf_sha=$(sha256sum "$mega_snapshot")
mega_elf_sha=${mega_elf_sha%% *}
if [ -n "${EQ3_AVR_EXPECT_ELF_SHA256:-}" ] && [ "$mega_elf_sha" != "$EQ3_AVR_EXPECT_ELF_SHA256" ]; then
 echo 'ELF snapshot differs from requested candidate hash' >&2; exit 2
fi
mega_timer_source="$mega_test_dir/model-support/avr_timer_calibrated.c"
mega_port_source="$mega_test_dir/model-support/avr_ioport_calibrated.c"
if [ ! -f "$mega_timer_source" ] || [ ! -f "$mega_port_source" ]; then
 echo 'Both documented local timer and PIN model corrections are required' >&2; exit 2
fi
cp -- "$mega_timer_source" "$mega_build_dir/timer-model.c"
cp -- "$mega_port_source" "$mega_build_dir/ioport-model.c"
mega_timer_source="$mega_build_dir/timer-model.c"
mega_port_source="$mega_build_dir/ioport-model.c"
mega_timer_sha=$(sha256sum "$mega_timer_source"); mega_timer_sha=${mega_timer_sha%% *}
mega_port_sha=$(sha256sum "$mega_port_source"); mega_port_sha=${mega_port_sha%% *}
cc -std=c99 -O2 -I/usr/include/simavr -c "$mega_timer_source" -o "$mega_build_dir/calibrated-timer.o"
cc -std=c99 -O2 -I/usr/include/simavr -c "$mega_port_source" -o "$mega_build_dir/calibrated-ioport.o"
g++ -std=c++17 -O2 -Wall -Wextra -Werror -I/usr/include/simavr \
 "-DEQ3_TIMER_MODEL_SHA=\"$mega_timer_sha\"" "-DEQ3_IOPORT_MODEL_SHA=\"$mega_port_sha\"" \
 "$mega_test_dir/mega_pinmap_acceptance.cpp" "$mega_build_dir/calibrated-timer.o" "$mega_build_dir/calibrated-ioport.o" \
 -o "$mega_build_dir/avr-acceptance" -lsimavr -lelf
printf 'SIM_LOCAL ELF_SHA256=%s TIMER_MODEL_SHA256=%s IOPORT_MODEL_SHA256=%s\n' "$mega_elf_sha" "$mega_timer_sha" "$mega_port_sha"
exec "$mega_build_dir/avr-acceptance" "$mega_snapshot" "$2" "${3:-all}"
