#!/bin/sh
set -eu
cd "$(dirname "$0")"
mkdir -p .build/native
EQ3_TEST_CXX=${EQ3_TEST_CXX:-c++}
if [ "${1:-}" = "--sanitize" ]; then
  "$EQ3_TEST_CXX" -IEQ3Controller -std=c++11 -O1 -g -Wall -Wextra -Werror -pedantic \
    -fsanitize=address,undefined -fno-omit-frame-pointer \
    tests/native.cpp EQ3Controller/Motion.cpp EQ3Controller/SerialProtocol.cpp \
    -o .build/native/sanitized
  .build/native/sanitized
else
  "$EQ3_TEST_CXX" -IEQ3Controller -std=c++11 -O2 -Wall -Wextra -Werror -pedantic \
    tests/native.cpp EQ3Controller/Motion.cpp EQ3Controller/SerialProtocol.cpp \
    -o .build/native/tests
  .build/native/tests
fi
