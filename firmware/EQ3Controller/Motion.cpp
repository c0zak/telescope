#include "Motion.h"
#include <limits.h>
#include <string.h>
#ifdef __AVR__
#include <util/atomic.h>
#include "BoardIO.h"
#define EQ3_ATOMIC ATOMIC_BLOCK(ATOMIC_RESTORESTATE)
#else
#define EQ3_ATOMIC for (bool once_ = true; once_; once_ = false)
#endif

namespace eq3 {
Motion::Motion() { begin(); }
void Motion::begin(uint32_t time) {
  memset(axes_, 0, sizeof axes_);
  memset(&focus_, 0, sizeof focus_);
  focus_.maxRate = focus_.acceleration = 200000;
  focus_.maxMove = 20; focus_.offMs = 500; focus_.settleMs = 20;
  focusOutputs_ = 0;
  now_ = lastPlan_ = time;
  heartbeatMs_ = DefaultHeartbeatMs;
  heartbeatEnd_ = time + (DefaultHeartbeatMs * 1000UL + TickUs - 1) / TickUs;
  foregroundEnd_ = time + ForegroundMs * 1000UL / TickUs;
  armed_ = linked_ = false;
  fault_ = Error::None;
  outputs_ = DisabledOutputs;
  maxTimerLate_ = 0;
  axes_[0].maxRate = 625000;
  axes_[1].maxRate = 312500;
  axes_[0].acceleration = axes_[1].acceleration = DefaultAcceleration;
}
uint32_t Motion::magnitude(int32_t n) {
  return n < 0 ? uint32_t(-(int64_t)n) : uint32_t(n);
}
uint32_t Motion::now() const {
  uint32_t n;
  EQ3_ATOMIC { n = now_; }
  return n;
}
void Motion::foreground() {
  EQ3_ATOMIC { foregroundEnd_ = now_ + ForegroundMs * 1000UL / TickUs; }
}
void Motion::heartbeat() {
  EQ3_ATOMIC {
    heartbeatEnd_ = now_ + (heartbeatMs_ * 1000UL + TickUs - 1) / TickUs;
  }
}
void Motion::hello() {
  EQ3_ATOMIC {
    disarm();
    for (uint8_t i = 0; i != 2; ++i) {
      axes_[i].moveId = axes_[i].pulseId = 0;
      axes_[i].moveResult = axes_[i].pulseResult = Result::None;
    }
    focus_.moveId = 0; focus_.result = Result::None;
    linked_ = true;
    heartbeat();
  }
}
Error Motion::arm() {
  Error e = Error::None;
  EQ3_ATOMIC {
    if (!linked_) e = Error::Session;
    else if (fault_ != Error::None) e = Error::Fault;
    else armed_ = true;
  }
  return e;
}
void Motion::halt(uint8_t i, bool disable) {
  Axis &a = axes_[i];
#ifdef EQ3_HARDWARE_STEP
  stepStop(i);
#endif
  a.base = a.correction = a.rate = 0;
  a.increment = a.phase = 0;
  a.mode = Mode::Idle;
  if (a.moveResult == Result::Running) a.moveResult = Result::Cancelled;
  if (a.pulseResult == Result::Running) a.pulseResult = Result::Cancelled;
  if (disable) { a.enabled = false; a.actualEnabled=false; a.settle=0; }
  a.rampRemainder = 0;
  ++a.revision;
}
void Motion::stop(uint8_t i) { EQ3_ATOMIC { if (i == 2) haltFocus(false); else halt(i, false); } }
void Motion::stopAll() { EQ3_ATOMIC { halt(0, false); halt(1, false); haltFocus(false); } }
void Motion::disarm() {
  EQ3_ATOMIC { armed_ = false; halt(0, true); halt(1, true); haltFocus(true);
#ifdef EQ3_HARDWARE_STEP
    outputs_ |= DisabledOutputs; boardEmergency();
#endif
  }
}
void Motion::fail(Error e) {
  EQ3_ATOMIC {
    if (fault_ == Error::None) fault_ = e;
    if (e == Error::LinkLost) { linked_ = false; focus_.referenced = false; }
    disarm();
  }
}
Error Motion::clearFault() {
  Error e = Error::None;
  EQ3_ATOMIC {
    if (!linked_) e = Error::Session;
    else if (armed_) e = Error::Busy;
    else fault_ = Error::None;
  }
  return e;
}
Error Motion::enable(uint8_t i, bool enabled) {
  Error e = Error::None;
  EQ3_ATOMIC {
    if (!enabled) { if (i == 2) haltFocus(true); else halt(i, true); }
    else if (!armed_ || fault_ != Error::None) e = Error::NotArmed;
    else if (i == 2) focus_.enabled = true;
    else axes_[i].enabled = true;
  }
  return e;
}
Error Motion::rate(uint8_t i, int32_t value) {
  if (i == 2) return rateFocus(value);
  Error e = Error::None;
  EQ3_ATOMIC {
    Axis &a = axes_[i];
    if (!armed_) e = Error::NotArmed;
    else if (!a.enabled) e = Error::Disabled;
    else if (a.mode == Mode::Move) e = Error::Busy;
    else if (magnitude(value) > a.maxRate ||
             int64_t(value) + a.correction > int64_t(a.maxRate) ||
             int64_t(value) + a.correction < -int64_t(a.maxRate)) e = Error::Range;
    else { a.base = value; a.mode = Mode::Rate; ++a.revision; }
  }
  return e;
}
Error Motion::move(uint8_t i, int64_t value, uint32_t speed, bool absolute,
                   uint32_t request) {
  if (i == 2) return moveFocus(value, speed, absolute, request);
  Error e = Error::None;
  EQ3_ATOMIC {
    Axis &a = axes_[i];
    int64_t target = value;
    if (!armed_) e = Error::NotArmed;
    else if (!a.enabled) e = Error::Disabled;
    else if (a.mode != Mode::Idle || a.rate || a.highLeft ||
             a.pulseResult == Result::Running) e = Error::Busy;
    else if (!speed || speed > a.maxRate) e = Error::Range;
    else if (!absolute && ((value > 0 && a.position > INT64_MAX - value) ||
                           (value < 0 && a.position < INT64_MIN - value)))
      e = Error::Overflow;
    else {
      if (!absolute) target = a.position + value;
      if (a.limits && (target < a.low || target > a.high)) e = Error::Limit;
      else if (target == a.position) {
        // A genuine no-op: preserve phase, hold/enable and all motion state.
        a.moveId = request;
        a.moveResult = Result::Done;
      }
      else {
        a.target = target;
        a.moveId = request;
        a.moveResult = Result::Running;
        a.base = target < a.position ? -int32_t(speed) : int32_t(speed);
        a.mode = Mode::Move;
        a.phase = a.rampRemainder = 0;
        ++a.revision;
      }
    }
  }
  return e;
}
Error Motion::pulse(uint8_t i, int32_t value, uint32_t ms, uint32_t request) {
  if (i == 2) return Error::Unsupported;
  Error e = Error::None;
  EQ3_ATOMIC {
    Axis &a = axes_[i];
    int64_t effective = int64_t(a.base) + value;
    if (!armed_) e = Error::NotArmed;
    else if (!a.enabled) e = Error::Disabled;
    else if (a.mode == Mode::Move || a.pulseResult == Result::Running) e = Error::Busy;
    else if (!a.actualEnabled || a.settle) e = Error::NotReady;
    else if (!ms || ms > MaxPulseMs || effective > int64_t(a.maxRate) ||
             effective < -int64_t(a.maxRate)) e = Error::Range;
    else {
      a.correction = value;
      a.pulseId = request;
      a.pulseResult = Result::Running;
      a.pulseEnd = now_ + (ms * 1000UL + TickUs - 1) / TickUs;
      a.mode = Mode::Rate;
      const int32_t desired = int32_t(effective);
      if (!a.rate || !desired || (a.rate < 0) == (desired < 0)) {
        // Guiding does not wait for the slew planner, including 1-ms pulses.
        a.rate = desired;
        a.increment = magnitude(desired) * TickUs;
      }
      ++a.revision;
    }
  }
  return e;
}
Error Motion::zero(uint8_t i, int64_t value) {
  if (i == 2) {
    Error e = Error::None;
    EQ3_ATOMIC {
      if (focus_.mode != Mode::Idle || focus_.rate) e = Error::Busy;
      else if (focus_.limits && (value < focus_.low || value > focus_.high)) e = Error::Limit;
      else { focus_.position = focus_.target = value; focus_.referenced = true; ++focus_.revision; }
    }
    return e;
  }
  Error e = Error::None;
  EQ3_ATOMIC {
    Axis &a = axes_[i];
    if (a.mode != Mode::Idle || a.rate || a.highLeft ||
        a.pulseResult == Result::Running) e = Error::Busy;
    else if (a.limits && (value < a.low || value > a.high)) e = Error::Limit;
    else { a.position = a.target = value; ++a.revision; }
  }
  return e;
}
Error Motion::setMaxRate(uint8_t i, uint32_t value) {
  if (armed_) return Error::Busy;
  if (!value || value > HardwareRateCeiling) return Error::Range;
  EQ3_ATOMIC { if (i == 2) focus_.maxRate = value; else axes_[i].maxRate = value; }
  return Error::None;
}
Error Motion::setAcceleration(uint8_t i, uint32_t value) {
  if (armed_) return Error::Busy;
  if (!value || value > MaxAcceleration) return Error::Range;
  EQ3_ATOMIC { if (i == 2) focus_.acceleration = value; else axes_[i].acceleration = value; }
  return Error::None;
}
Error Motion::setLimits(uint8_t i, bool enabled, int64_t low, int64_t high) {
  if (armed_) return Error::Busy;
  if (enabled && low >= high) return Error::Range;
  if (i == 2) {
    Error e = Error::None;
    EQ3_ATOMIC {
      if (enabled && (focus_.position < low || focus_.position > high)) e = Error::Limit;
      else { focus_.low = low; focus_.high = high; focus_.limits = enabled; }
    }
    return e;
  }
  Error e = Error::None;
  EQ3_ATOMIC {
    Axis &a = axes_[i];
    if (enabled && (a.position < low || a.position > high)) e = Error::Limit;
    else { a.low = low; a.high = high; a.limits = enabled; }
  }
  return e;
}
Error Motion::setHeartbeat(uint32_t ms) {
  if (armed_) return Error::Busy;
  if (ms < MinHeartbeatMs || ms > MaxHeartbeatMs) return Error::Range;
  heartbeatMs_ = ms;
  heartbeat();
  return Error::None;
}
AxisView Motion::view(uint8_t i) const {
  AxisView v;
  if (i == 2) {
    memset(&v, 0, sizeof v);
    EQ3_ATOMIC {
      v.position = focus_.position; v.target = focus_.target;
      v.low = focus_.low; v.high = focus_.high;
      v.base = focus_.base; v.rate = focus_.rate;
      v.maxRate = focus_.maxRate; v.acceleration = focus_.acceleration;
      v.moveId = focus_.moveId; v.moveResult = focus_.result;
      v.mode = focus_.mode; v.enabled = focus_.enabled; v.limits = focus_.limits;
    }
    return v;
  }
  const Axis &a = axes_[i];
  uint32_t pulseEnd, time;
  EQ3_ATOMIC {
#ifdef EQ3_HARDWARE_STEP
    stepReconcile(i);
#endif
    v.position = a.position; v.target = a.target;
    v.low = a.low; v.high = a.high;
    v.base = a.base; v.correction = a.correction; v.rate = a.rate;
    v.maxRate = a.maxRate; v.acceleration = a.acceleration;
    v.moveId = a.moveId; v.pulseId = a.pulseId;
    v.moveResult = a.moveResult; v.pulseResult = a.pulseResult;
    v.mode = a.mode; v.enabled = a.enabled; v.limits = a.limits;
    pulseEnd = a.pulseEnd; time = now_;
  }
  v.pulseLeftMs = v.pulseResult == Result::Running && int32_t(pulseEnd - time) > 0 ?
      (uint32_t(pulseEnd - time) * TickUs + 999) / 1000 : 0;
  return v;
}
uint32_t Motion::sqrt64(uint64_t n) {
  uint64_t bit = uint64_t(1) << 62, result = 0;
  while (bit > n) bit >>= 2;
  while (bit) {
    if (n >= result + bit) { n -= result + bit; result = (result >> 1) + bit; }
    else result >>= 1;
    bit >>= 2;
  }
  return uint32_t(result);
}
void Motion::control() {
  const uint32_t time = now();
  uint32_t elapsed = uint32_t(time - lastPlan_);
  if (elapsed < PlanTicks) return;
  lastPlan_ = time; // bounded: never replay old ramp updates in a burst
  // Integrate actual elapsed time once, without replay loops. Longer stalls
  // already fault in the ISR; cap protects dormant/disarmed wrap intervals.
  const uint32_t maxElapsed = (ForegroundMs * 1000UL) / TickUs;
  if (elapsed > maxElapsed) elapsed = maxElapsed;
  for (uint8_t i = 0; i != 2; ++i) {
    int64_t pos, target;
    int32_t current, base, correction;
    uint32_t accel, remainder;
    uint8_t revision;
    Mode mode;
    EQ3_ATOMIC {
      const Axis &a = axes_[i];
#ifdef EQ3_HARDWARE_STEP
      stepReconcile(i);
#endif
      pos = a.position; target = a.target;
      current = a.rate; base = a.base; correction = a.correction;
      accel = a.acceleration; revision = a.revision; mode = a.mode;
      remainder = a.rampRemainder;
    }
    int32_t wanted = mode == Mode::Idle ? 0 : base + correction;
    if (mode == Mode::Move) {
      uint64_t remaining = target >= pos ? uint64_t(target) - uint64_t(pos) :
                                          uint64_t(pos) - uint64_t(target);
      // Avoid multiplication overflow for huge signed-64 moves; cap before sqrt.
      uint32_t cap = magnitude(base);
      uint64_t capSquared = uint64_t(cap) * cap;
      uint64_t scale = uint64_t(accel) * 2000;
      if (remaining <= capSquared / scale)
        cap = sqrt64(remaining * scale);
      wanted = base < 0 ? -int32_t(cap) : int32_t(cap);
    }
    // Guiding uses its own immediate rate policy, not the slew acceleration.
    // A sign reversal still decelerates through zero before DIR can change.
    bool correctionActive;
    EQ3_ATOMIC { correctionActive = axes_[i].pulseResult == Result::Running; }
    int32_t next = current;
    if (correctionActive && (!current || !wanted || (current < 0) == (wanted < 0)))
      next = wanted;
    else {
      int32_t rampTarget = current && wanted && ((current < 0) != (wanted < 0)) ? 0 : wanted;
      const uint32_t elapsedUs = elapsed * TickUs;
      uint32_t step;
      if (accel <= (UINT32_MAX - remainder) / elapsedUs) {
        const uint32_t work = accel * elapsedUs + remainder;
        remainder = work % 1000000UL;
        step = work / 1000000UL;
      } else {
        const uint64_t work = uint64_t(accel) * elapsedUs + remainder;
        remainder = uint32_t(work % 1000000UL);
        step = uint32_t(work / 1000000UL);
      }
      if (next < rampTarget) {
        int64_t n = int64_t(next) + step;
        next = n > rampTarget ? rampTarget : int32_t(n);
      } else if (next > rampTarget) {
        int64_t n = int64_t(next) - step;
        next = n < rampTarget ? rampTarget : int32_t(n);
      }
    }
    EQ3_ATOMIC {
      Axis &a = axes_[i];
      if (a.revision == revision && armed_ && a.enabled) {
        a.rate = next;
        a.increment = magnitude(next) * TickUs;
        a.rampRemainder = remainder;
        if (!next && !a.base && !a.correction) a.mode = Mode::Idle;
      }
    }
  }
  controlFocus(elapsed);
}
uint8_t Motion::outputs() const {
  uint8_t value;
  EQ3_ATOMIC {
#ifdef EQ3_HARDWARE_STEP
    stepReconcile(0); stepReconcile(1);
#endif
    value=outputs_;
  }
  return value;
}
#ifdef EQ3_HARDWARE_STEP
void Motion::stepRisen(uint8_t i) {
  Axis& a=axes_[i];
  // Overflow/limits were checked before the one and only SET was armed.
  a.position=a.direction ? a.position+1 : a.position-1;
  outputs_ |= uint8_t(1U<<(i ? DecStep : RaStep));
}
void Motion::stepFallen(uint8_t i) {
  Axis& a=axes_[i]; a.highLeft=0;
  outputs_ &= uint8_t(~(1U<<(i ? DecStep : RaStep)));
  if(a.mode==Mode::Move && a.position==a.target) {
    a.base=a.rate=0; a.increment=a.phase=0; a.mode=Mode::Idle;
    a.moveResult=Result::Done; ++a.revision;
  }
}
#endif
void Motion::timerLate(uint16_t halfUs) {
  if (halfUs > maxTimerLate_) maxTimerLate_ = halfUs;
}
uint16_t Motion::maxTimerLate() const {
  uint16_t value;
  EQ3_ATOMIC { value = maxTimerLate_; }
  return value;
}
template<uint8_t I>
void Motion::tickAxis(uint8_t &out, uint32_t time) {
    Axis &a = axes_[I];
#ifndef EQ3_HARDWARE_STEP
    const uint8_t stepMask = uint8_t(1U << (I ? DecStep : RaStep));
#endif
    const uint8_t dirMask = uint8_t(1U << (I ? DecDir : RaDir));
    const uint8_t enMask = uint8_t(1U << (I ? DecEnable : RaEnable));
    const uint32_t intervalIncrement = a.increment;
    const int32_t intervalRate = a.rate;
#ifndef EQ3_HARDWARE_STEP
    if (a.lowLeft) --a.lowLeft;
    if (a.highLeft && !--a.highLeft) {
      out &= uint8_t(~stepMask);
      a.lowLeft = LowTicks;
      if (a.mode == Mode::Move && a.position == a.target) {
        a.base = a.rate = 0;
        a.increment = a.phase = 0;
        a.mode = Mode::Idle;
        a.moveResult = Result::Done;
        ++a.revision;
      }
    }
#endif
    if (a.pulseResult == Result::Running && int32_t(time - a.pulseEnd) >= 0) {
      a.correction = 0;
      a.pulseResult = Result::Done;
      // Restore *current* base immediately at expiry. No USB involvement.
      a.rate = a.base;
      a.increment = magnitude(a.base) * TickUs;
      ++a.revision;
    }
    if (!a.enabled || !armed_ || fault_ != Error::None) {
      out |= enMask;
      a.actualEnabled = false;
      return;
    }
    out &= uint8_t(~enMask);
    if (!a.actualEnabled) {
      a.actualEnabled = true;
      a.settle = EnableTicks;
    }
    if (a.settle) { --a.settle; return; }
    if (a.mode == Mode::Idle || !intervalIncrement) return;
    const bool direction = intervalRate >= 0;
    if (a.direction != direction) {
      if (a.highLeft) return;
      a.direction = direction;
      if (direction) out |= dirMask; else out &= uint8_t(~dirMask);
      a.settle = DirectionTicks;
      a.phase = 0; // phase reset on physical reversal only
      return;
    }
    // At pulse expiry integrate the interval just elapsed at its old rate,
    // then the restored base applies to subsequent intervals.
    uint32_t phase = a.phase + intervalIncrement;
    if (phase >= PhaseOne) {
      if (a.highLeft || a.lowLeft) {
        fail(Error::Timing); out |= DisabledOutputs; return;
      }
      const int64_t position = a.position;
      if ((direction && position == INT64_MAX) ||
          (!direction && position == INT64_MIN)) {
        fail(Error::Overflow); out |= DisabledOutputs; return;
      }
      if (a.limits && ((direction && position >= a.high) ||
                       (!direction && position <= a.low))) {
        fail(Error::Limit); out |= DisabledOutputs; return;
      }
      a.phase = phase - PhaseOne;
#ifdef EQ3_HARDWARE_STEP
      // DDS integration is unchanged. Interpolate the crossing inside the
      // elapsed sample, shifted by a fixed256us lookahead. No division in ISR.
      const uint16_t offset=uint16_t(256+stepCrossing(PhaseOne-(phase-intervalIncrement),intervalIncrement));
      a.highLeft=1; // in-flight OC pulse, cleared only by physical falling
      if(!stepArm(I,offset)){a.highLeft=0;fail(Error::Timing);out|=DisabledOutputs;return;}
#else
      a.position = direction ? position + 1 : position - 1;
      a.highLeft = HighTicks;
      out |= stepMask;
#endif
    } else a.phase = phase;
}
uint8_t Motion::tick(uint32_t time) {
  now_ = time;
  if (armed_ && int32_t(time - foregroundEnd_) >= 0) fail(Error::Foreground);
  if (linked_ && int32_t(time - heartbeatEnd_) >= 0) fail(Error::LinkLost);
#ifdef EQ3_HARDWARE_STEP
  stepReconcile(0); stepReconcile(1);
#endif
  uint8_t out = outputs_;
  tickAxis<0>(out, time);
  tickAxis<1>(out, time);
  tickFocus(time);
  if (fault_ != Error::None || !armed_) out |= DisabledOutputs;
#ifdef EQ3_HARDWARE_STEP
  out=uint8_t((out&~0x09)|(outputs_&0x09));
#endif
  outputs_ = out;
  return out;
}
}
