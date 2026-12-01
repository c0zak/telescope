CXX ?= g++
CPPFLAGS += -IEQ3Controller
CXXFLAGS += -std=c++11 -O2 -Wall -Wextra -Werror -pedantic
SOURCES = EQ3Controller/Motion.cpp EQ3Controller/SerialProtocol.cpp
BUILD = .build/native

.PHONY: test sanitize
test: $(BUILD)/tests
	$(BUILD)/tests

$(BUILD)/tests: tests/native.cpp $(SOURCES) EQ3Controller/*.h
	mkdir -p $(BUILD)
	$(CXX) $(CPPFLAGS) $(CXXFLAGS) tests/native.cpp $(SOURCES) -o $@

sanitize:
	mkdir -p $(BUILD)
	$(CXX) $(CPPFLAGS) $(CXXFLAGS) -O1 -g -fsanitize=address,undefined -fno-omit-frame-pointer tests/native.cpp $(SOURCES) -o $(BUILD)/sanitized
	$(BUILD)/sanitized
