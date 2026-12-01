#!/bin/sh
set -eu
if [ "$#" -lt 2 ]; then
  echo 'Usage: run.sh LOCAL_FIRMWARE.elf OUTPUT_PREFIX [case]' >&2
  echo 'Simulator only: no Arduino port or network endpoint accepted.' >&2
  exit 2
fi
avr_test_dir=$(CDPATH= cd -- "$(dirname -- "$0")" && pwd)
case "$1" in *.elf) ;; *) echo 'Only a local .elf input is accepted.' >&2; exit 2;; esac
if [ ! -f "$1" ]; then echo 'ELF file not found' >&2; exit 2; fi
g++ -std=c++17 -O2 -Wall -Wextra -Werror -I/usr/include/simavr "$avr_test_dir/acceptance.cpp" -o "$avr_test_dir/avr-acceptance" -lsimavr -lelf
exec "$avr_test_dir/avr-acceptance" "$@"
