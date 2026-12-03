#include "Motion.h"
#include <limits.h>
#ifdef __AVR__
#include <util/atomic.h>
#define F_ATOMIC ATOMIC_BLOCK(ATOMIC_RESTORESTATE)
#else
#define F_ATOMIC for (bool once_ = true; once_; once_ = false)
#endif
namespace eq3 {
uint8_t Motion::phasePins(uint8_t i) {
  // IN1 D2, IN2 D3, IN3 D4, IN4 D7. Flash switch, no SRAM table.
  switch (i & 7) {
    case 0: return 0x04; case 1: return 0x0C; case 2: return 0x08;
    case 3: return 0x18; case 4: return 0x10; case 5: return 0x90;
    case 6: return 0x80; default: return 0x84;
  }
}
bool Motion::focusReady() const {
  bool ready;
  F_ATOMIC { ready = focus_.energized && int32_t(now_ - focus_.readyEnd) >= 0; }
  return ready;
}
Error Motion::clearFocusReference() {
  Error e = Error::None;
  F_ATOMIC {
    if (focus_.mode != Mode::Idle || focus_.rate) e = Error::Busy;
    else focus_.referenced = false;
  }
  return e;
}
Motion::FocusConfig Motion::focusConfig() const {
  FocusConfig c;
  F_ATOMIC { c.maxMove = focus_.maxMove; c.offMs = focus_.offMs; c.settleMs = focus_.settleMs; c.hold = focus_.hold; }
  return c;
}
Error Motion::setFocusConfig(uint8_t kind, uint32_t value) {
  if (armed_) return Error::Busy;
  if (kind > 3 || (kind == 0 && value > 1) ||
      (kind == 1 && value > 60000) || (kind == 2 && (!value || value > 60000)) ||
      (kind == 3 && !value)) return Error::Range;
  F_ATOMIC {
    if (kind == 0) focus_.hold = value;
    else if (kind == 1) focus_.offMs = uint16_t(value);
    else if (kind == 2) focus_.settleMs = uint16_t(value);
    else focus_.maxMove = value;
  }
  return Error::None;
}
void Motion::idleFocus() {
  Focus &a = focus_;
  a.base = a.rate = 0; a.increment = a.fraction = 0; a.remainder = 0;
  a.mode = Mode::Idle;
  a.offPending = a.energized && !a.hold;
  if (a.offPending) a.offEnd = now_ + (uint32_t(a.offMs) * 1000UL + TickUs - 1) / TickUs;
  ++a.revision;
}
void Motion::haltFocus(bool disable) {
  if (focus_.result == Result::Running) focus_.result = Result::Cancelled;
  idleFocus();
  if (disable) {
    focus_.enabled = focus_.energized = focus_.offPending = false;
    focusOutputs_ = 0;
  }
}
Error Motion::rateFocus(int32_t value) {
  Error e = Error::None;
  F_ATOMIC {
    Focus &a = focus_;
    if (!armed_ || fault_ != Error::None) e = Error::NotArmed;
    else if (!a.enabled) e = Error::Disabled;
    else if (a.mode == Mode::Move) e = Error::Busy;
    else if (magnitude(value) > a.maxRate) e = Error::Range;
    else if (!value && a.mode == Mode::Idle) { /* preserve idle timer and no energy */ }
    else {
      a.base = value; a.mode = Mode::Rate;
      if (value) a.offPending = false;
      ++a.revision;
    }
  }
  return e;
}
Error Motion::moveFocus(int64_t value, uint32_t speed, bool absolute, uint32_t id) {
  Error e = Error::None;
  F_ATOMIC {
    Focus &a = focus_;
    int64_t target = value;
    if (!armed_ || fault_ != Error::None) e = Error::NotArmed;
    else if (!a.enabled) e = Error::Disabled;
    else if (a.mode != Mode::Idle || a.rate) e = Error::Busy;
    else if (absolute && !a.referenced) e = Error::NotConfigured;
    else if (!speed || speed > a.maxRate) e = Error::Range;
    else if (!absolute && ((value > 0 && a.position > INT64_MAX - value) ||
                           (value < 0 && a.position < INT64_MIN - value))) e = Error::Overflow;
    else {
      if (!absolute) target = a.position + value;
      uint64_t distance = target >= a.position ? uint64_t(target) - uint64_t(a.position) :
                                                uint64_t(a.position) - uint64_t(target);
      if (distance > a.maxMove) e = Error::Range;
      else if (a.limits && (target < a.low || target > a.high)) e = Error::Limit;
      else if (!distance) { a.moveId = id; a.result = Result::Done; }
      else {
        a.target = target; a.moveId = id; a.result = Result::Running;
        a.base = target < a.position ? -int32_t(speed) : int32_t(speed);
        a.mode = Mode::Move; a.offPending = false;
        a.fraction = a.remainder = 0; ++a.revision;
      }
    }
  }
  return e;
}
void Motion::controlFocus(uint32_t elapsed) {
  int64_t pos, target;
  int32_t current, base;
  uint32_t accel, remainder;
  uint8_t revision;
  Mode mode;
  F_ATOMIC {
    const Focus &a = focus_;
    if (!armed_ || !a.enabled || !a.energized || int32_t(now_ - a.readyEnd) < 0) return;
    pos = a.position; target = a.target; current = a.rate; base = a.base;
    accel = a.acceleration; remainder = a.remainder; revision = a.revision; mode = a.mode;
  }
  int32_t wanted = mode == Mode::Idle ? 0 : base;
  if (mode == Mode::Move) {
    uint64_t left = target >= pos ? uint64_t(target) - uint64_t(pos) : uint64_t(pos) - uint64_t(target);
    uint32_t cap = magnitude(base);
    const uint64_t squared = uint64_t(cap) * cap;
    const uint64_t scale = uint64_t(accel) * 2000;
    if (left <= squared / scale) cap = sqrt64(left * scale);
    wanted = base < 0 ? -int32_t(cap) : int32_t(cap);
  }
  int32_t goal = current && wanted && ((current < 0) != (wanted < 0)) ? 0 : wanted;
  uint64_t work = uint64_t(accel) * (elapsed * TickUs) + remainder;
  uint32_t delta = uint32_t(work / 1000000UL);
  remainder = uint32_t(work % 1000000UL);
  int32_t next = current;
  if (current < goal) next = int64_t(current) + delta > goal ? goal : current + int32_t(delta);
  else if (current > goal) next = int64_t(current) - delta < goal ? goal : current - int32_t(delta);
  uint32_t nextIncrement=magnitude(next)*TickUs;
#ifdef __AVR__
  // CLI's memory barrier alone does not force pure register arithmetic to
  // finish first. AVR GCC/LTO deferred __umoddi3 into the publish block.
  // Operand dependencies materialize both values while IRQs remain enabled.
  asm volatile("" : "+r"(remainder), "+r"(nextIncrement) : : "memory");
#endif
  F_ATOMIC {
    Focus &a = focus_;
    if (a.revision != revision || !armed_ || !a.enabled || !a.energized) return;
    a.rate = next; a.increment = nextIncrement; a.remainder = remainder;
    if (!next && !a.base && a.mode != Mode::Idle) idleFocus();
  }
}
void Motion::tickFocus(uint32_t time) {
  Focus &a = focus_;
  if (!armed_ || !a.enabled || fault_ != Error::None) {
    a.energized = false; focusOutputs_ = 0; return;
  }
  if (a.mode == Mode::Idle) {
    if (a.offPending && int32_t(time - a.offEnd) >= 0) {
      a.offPending = false; a.energized = false; focusOutputs_ = 0;
    }
    return;
  }
  if (!a.energized) {
    // Only accepted, nonzero new motion can reach this branch; no query/ENABLE
    // or dedup response creates coil energy. Restore is never a counted step.
    if (!a.base) return;
    a.energized = true; focusOutputs_ = phasePins(a.index);
    a.readyEnd = time + (uint32_t(a.settleMs) * 1000UL + TickUs - 1) / TickUs;
    return;
  }
  if (int32_t(time - a.readyEnd) < 0 || !a.increment || !a.rate) return;
  const bool direction = a.rate > 0;
  if (a.direction != direction) { a.direction = direction; a.fraction = 0; }
  uint32_t next = a.fraction + a.increment;
  if (next < PhaseOne) { a.fraction = next; return; }
  const bool positive = a.rate > 0;
  const int64_t position = a.position;
  if ((positive && position == INT64_MAX) || (!positive && position == INT64_MIN)) {
    fail(Error::Overflow); return;
  }
  if (a.limits && ((positive && position >= a.high) || (!positive && position <= a.low))) {
    fail(Error::Limit); return;
  }
  a.index = uint8_t((a.index + (positive ? 1 : 7)) & 7);
  focusOutputs_ = phasePins(a.index);
  a.position = positive ? position + 1 : position - 1;
  a.fraction = next - PhaseOne;
  if (a.mode == Mode::Move && a.position == a.target) {
    a.result = Result::Done; idleFocus();
  }
}
}
