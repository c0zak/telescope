/* EQ3: loaded simultaneous 90-degree test.
 * Reconstructed from EQ3_drive_test_protocol_v1.4.md, section 4.2.
 * Arduino Uno, DRV8825. Serial 115200: G = run; X = abort.
 * No automatic homing, tracking, reversal, or repeated run.
 * Check balance, clearances and cable travel before G.
 * STEP counters are commanded edges, not encoder measurements.
 */
#include <Arduino.h>
#include <stdint.h>

const uint32_t EXPECTED_MS = 4792320UL;
const uint32_t PULSE_US = 20UL;

struct Axis {
  uint8_t stepPin, dirPin, enPin;
  uint32_t target, period;
  uint32_t sent, deadline, highSince, maxLate, resyncs, finishMs;
  bool high, done;
};
Axis ra  = {8, 9, 10, 2995200UL, 1600UL, 0, 0, 0, 0, 0, 0, false, false};
Axis dec = {11,12,13, 1497600UL, 3200UL, 0, 0, 0, 0, 0, 0, false, false};

struct WrapEvent { uint32_t elapsedMs, raSent, decSent; bool bothMoving; };
const uint8_t WRAP_LOG_CAPACITY = 3;
WrapEvent wrapLog[WRAP_LOG_CAPACITY];
uint32_t startUs, startMs, previousUs, wrapCount;
bool running = false, consumed = false;

void initAxis(Axis &a) {
  // Set output latch first: DRV8825 ENABLE is active LOW.
  digitalWrite(a.enPin, HIGH);
  pinMode(a.enPin, OUTPUT);
  digitalWrite(a.stepPin, LOW);
  pinMode(a.stepPin, OUTPUT);
  digitalWrite(a.dirPin, HIGH);
  pinMode(a.dirPin, OUTPUT);
}

void resetAxis(Axis &a, uint32_t t) {
  a.sent = a.highSince = a.maxLate = a.resyncs = a.finishMs = 0;
  a.high = a.done = false;
  a.deadline = t + a.period;
}

// Signed comparison is valid here: individual intervals are much less than 2^31 us.
void tickAxis(Axis &a) {
  if (a.done) return;
  uint32_t now = micros();
  if (a.high) {
    if ((uint32_t)(now - a.highSince) >= PULSE_US) {
      digitalWrite(a.stepPin, LOW);
      a.high = false;
      if (a.sent == a.target) {
        a.done = true;
        a.finishMs = millis() - startMs;
      }
    }
    return;
  }
  if ((int32_t)(now - a.deadline) < 0) return;
  uint32_t late = now - a.deadline;
  if (late > a.maxLate) a.maxLate = late;
  digitalWrite(a.stepPin, HIGH);
  a.highSince = micros(); // measure minimum pulse width after the rising edge
  a.high = true;
  ++a.sent;
  if (late >= a.period / 2) {
    a.deadline = now + a.period;
    ++a.resyncs;
  } else {
    a.deadline += a.period;
  }
}

void observeWrap(uint32_t now) {
  if (now < previousUs) {
    if (wrapCount < WRAP_LOG_CAPACITY) {
      WrapEvent &e = wrapLog[wrapCount];
      e.elapsedMs = millis() - startMs;
      e.raSent = ra.sent;
      e.decSent = dec.sent;
      e.bothMoving = !ra.done && !dec.done;
    }
    ++wrapCount;
  }
  previousUs = now;
}

void printAxis(const __FlashStringHelper *label, const Axis &a) {
  Serial.println(label);
  Serial.print(F("Target STEP:  ")); Serial.println(a.target);
  Serial.print(F("Actual STEP:  ")); Serial.println(a.sent);
  Serial.print(F("Max late, us: ")); Serial.println(a.maxLate);
  Serial.print(F("Resyncs:      ")); Serial.println(a.resyncs);
  Serial.print(F("Finished:     ")); Serial.println(a.done ? F("YES") : F("NO"));
  Serial.print(F("Finish, ms:   ")); Serial.println(a.finishMs);
  Serial.println();
}

void finishTest(bool aborted) {
  uint32_t endUs = micros();
  observeWrap(endUs);
  uint32_t elapsedMs = millis() - startMs;
  uint64_t elapsedUs = (uint64_t(wrapCount) << 32) + endUs - startUs;
  // No more rising STEP edges. Drivers stay enabled until the test ends.
  digitalWrite(ra.enPin, HIGH);
  digitalWrite(dec.enPin, HIGH);
  digitalWrite(ra.stepPin, LOW);
  digitalWrite(dec.stepPin, LOW);
  ra.high = dec.high = false;
  running = false;

  Serial.println(aborted ? F("TEST ABORTED") : F("TEST COMPLETE"));
  Serial.print(F("Expected, ms: ")); Serial.println(EXPECTED_MS);
  Serial.print(F("Elapsed millis, ms: ")); Serial.println(elapsedMs);
  Serial.print(F("Elapsed micros, ms: ")); Serial.println((uint32_t)(elapsedUs / 1000ULL));
  Serial.print(F("Remaining us: ")); Serial.println((uint16_t)(elapsedUs % 1000ULL));
  Serial.print(F("Time error, ms: ")); Serial.println((int32_t)(elapsedMs - EXPECTED_MS));
  Serial.println();
  printAxis(F("RA"), ra);
  printAxis(F("DEC"), dec);
  Serial.println(F("MICROS OVERFLOW TEST"));
  Serial.print(F("Start micros: ")); Serial.println(startUs);
  Serial.print(F("End micros:   ")); Serial.println(endUs);
  Serial.print(F("Overflows:    ")); Serial.println(wrapCount);
  bool both = false;
  for (uint8_t i = 0; i < WRAP_LOG_CAPACITY && i < wrapCount; ++i) {
    const WrapEvent &e = wrapLog[i];
    Serial.print(F("Overflow #")); Serial.println(i + 1);
    Serial.print(F("Time, ms: ")); Serial.println(e.elapsedMs);
    Serial.print(F("RA STEP:  ")); Serial.println(e.raSent);
    Serial.print(F("DEC STEP: ")); Serial.println(e.decSent);
    both |= e.bothMoving;
  }
  Serial.print(F("Overflow while both moving: ")); Serial.println(both ? F("YES") : F("NO"));
  bool pass = !aborted && ra.done && dec.done && ra.sent == ra.target && dec.sent == dec.target &&
              ra.resyncs == 0 && dec.resyncs == 0 && both;
  Serial.print(F("SOFTWARE TEST: ")); Serial.println(pass ? F("PASS") : F("FAIL / REVIEW"));
  Serial.println(F("Check physical axis positions. Reset only after safe repositioning."));
}

void beginTest() {
  consumed = true;
  Serial.println(F("START: both axes HIGH; X aborts. No output until end."));
  Serial.flush();
  digitalWrite(ra.dirPin, HIGH);
  digitalWrite(dec.dirPin, HIGH);
  digitalWrite(ra.enPin, LOW);
  digitalWrite(dec.enPin, LOW);
  delay(2); // allow driver enable/direction to settle before first STEP
  startMs = millis();
  startUs = micros();
  previousUs = startUs;
  wrapCount = 0;
  resetAxis(ra, startUs);
  resetAxis(dec, startUs);
  running = true;
}

void setup() {
  initAxis(ra);
  initAxis(dec);
  Serial.begin(115200);
  Serial.println(F("EQ3 LOADED 90 DEG TEST"));
  Serial.println(F("RA 2995200 STEP / 1600 us; DEC 1497600 STEP / 3200 us."));
  Serial.println(F("Check balance and clearance. G = start once; X = abort."));
}

void loop() {
  // Read at most one byte per loop; no blocking serial output during movement.
  if (Serial.available()) {
    int c = Serial.read();
    if (c == 'X' || c == 'x') {
      if (running) finishTest(true);
      else {
        digitalWrite(ra.enPin, HIGH);
        digitalWrite(dec.enPin, HIGH);
      }
      return;
    }
    if ((c == 'G' || c == 'g') && !running && !consumed) beginTest();
  }
  if (!running) return;
  observeWrap(micros());
  tickAxis(ra);
  tickAxis(dec);
  if (ra.done && dec.done) finishTest(false);
}
