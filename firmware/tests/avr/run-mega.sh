#!/bin/sh
set -eu
if [ "$#" -lt 2 ]; then
  echo 'Usage: run-mega.sh LOCAL_MEGA2560.elf OUTPUT_PREFIX [case]' >&2
  echo 'Local AVR6 Mega2560 simulation only; never opens hardware or network.' >&2
  exit 2
fi
mega_test_dir=$(CDPATH= cd -- "$(dirname -- "$0")" && pwd)
case "$1" in *.elf) ;; *) echo 'Only local .elf input accepted' >&2; exit 2;; esac
if [ ! -f "$1" ]; then echo 'ELF file not found' >&2; exit 2; fi
mega_build_dir="$mega_test_dir/../../.build/mega-pinmap-avr"
mkdir -p "$mega_build_dir"
g++ -std=c++17 -O2 -Wall -Wextra -Werror -I/usr/include/simavr "$mega_test_dir/mega_pinmap_acceptance.cpp" -o "$mega_build_dir/avr-acceptance" -lsimavr -lelf
exec "$mega_build_dir/avr-acceptance" "$@"
