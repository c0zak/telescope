CXX ?= g++
CPPFLAGS += -IEQ3Controller
CXXFLAGS += -std=c++11 -O2 -Wall -Wextra -Werror -pedantic
SOURCES = EQ3Controller/Motion.cpp EQ3Controller/Focus.cpp EQ3Controller/SerialProtocol.cpp EQ3Controller/StepHardware.cpp
BUILD = .build/native

.PHONY: test sanitize
test: $(BUILD)/tests $(BUILD)/focus-tests $(BUILD)/mega-board-tests $(BUILD)/step-tests
	$(BUILD)/tests
	$(BUILD)/focus-tests
	$(BUILD)/mega-board-tests
	$(BUILD)/step-tests

$(BUILD)/step-tests: tests/step.cpp EQ3Controller/StepHardware.h EQ3Controller/Config.h
	mkdir -p $(BUILD)
	$(CXX) $(CPPFLAGS) $(CXXFLAGS) tests/step.cpp -o $@

$(BUILD)/tests: tests/native.cpp $(SOURCES) EQ3Controller/*.h
	mkdir -p $(BUILD)
	$(CXX) $(CPPFLAGS) $(CXXFLAGS) tests/native.cpp $(SOURCES) -o $@

$(BUILD)/focus-tests: tests/focus.cpp $(SOURCES) EQ3Controller/*.h
	mkdir -p $(BUILD)
	$(CXX) $(CPPFLAGS) $(CXXFLAGS) tests/focus.cpp $(SOURCES) -o $@

$(BUILD)/mega-board-tests: tests/mega_board.cpp EQ3Controller/BoardConfig.h
	mkdir -p $(BUILD)
	$(CXX) $(CPPFLAGS) $(CXXFLAGS) tests/mega_board.cpp -o $@

sanitize:
	mkdir -p $(BUILD)
	$(CXX) $(CPPFLAGS) $(CXXFLAGS) -O1 -g -fsanitize=address,undefined -fno-omit-frame-pointer tests/native.cpp $(SOURCES) -o $(BUILD)/sanitized
	$(BUILD)/sanitized

	$(CXX) $(CPPFLAGS) $(CXXFLAGS) -O1 -g -fsanitize=address,undefined -fno-omit-frame-pointer tests/focus.cpp $(SOURCES) -o $(BUILD)/focus-sanitized
	$(BUILD)/focus-sanitized

	$(CXX) $(CPPFLAGS) $(CXXFLAGS) -O1 -g -fsanitize=address,undefined -fno-omit-frame-pointer tests/step.cpp -o $(BUILD)/step-sanitized
	$(BUILD)/step-sanitized
