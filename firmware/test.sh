#!/bin/sh
set -eu
cd "$(dirname "$0")"
mkdir -p .build/native
EQ3_TEST_CXX=${EQ3_TEST_CXX:-c++}
if [ "${1:-}" = "--sanitize" ]; then
  set -- -O1 -g -fsanitize=address,undefined -fno-omit-frame-pointer
  EQ3_TEST_SUFFIX=sanitized
else
  set -- -O2
  EQ3_TEST_SUFFIX=tests
fi
"$EQ3_TEST_CXX" -IEQ3Controller -std=c++11 -Wall -Wextra -Werror -pedantic "$@" \
  tests/native.cpp EQ3Controller/Motion.cpp EQ3Controller/Focus.cpp EQ3Controller/SerialProtocol.cpp EQ3Controller/StepHardware.cpp \
  -o ".build/native/$EQ3_TEST_SUFFIX"
".build/native/$EQ3_TEST_SUFFIX"
"$EQ3_TEST_CXX" -IEQ3Controller -std=c++11 -Wall -Wextra -Werror -pedantic "$@" \
  tests/focus.cpp EQ3Controller/Motion.cpp EQ3Controller/Focus.cpp EQ3Controller/SerialProtocol.cpp EQ3Controller/StepHardware.cpp \
  -o ".build/native/focus-$EQ3_TEST_SUFFIX"
".build/native/focus-$EQ3_TEST_SUFFIX"
"$EQ3_TEST_CXX" -IEQ3Controller -std=c++11 -O2 -Wall -Wextra -Werror -pedantic \
  tests/mega_board.cpp -o .build/native/mega-board-tests
.build/native/mega-board-tests
"$EQ3_TEST_CXX" -IEQ3Controller -std=c++11 -Wall -Wextra -Werror -pedantic "$@" \
  tests/step.cpp -o ".build/native/step-$EQ3_TEST_SUFFIX"
".build/native/step-$EQ3_TEST_SUFFIX"
