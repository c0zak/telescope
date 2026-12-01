#line 1 "/home/codex/telescope/firmware/EQ3Controller/Motion.h"
#pragma once
#include <stdint.h>
#include "Config.h"
#include "BoardConfig.h"

namespace eq3 {
enum class Error : uint8_t {
  None, Syntax, Range, NotArmed, Disabled, Busy, Unsupported, NotConfigured, NotReady,
  Session, Version, IdConflict, Stale, Fault, LinkLost, Estop, Limit,
  Overflow, Timing, Foreground, LineLong, TxOverflow, RxOverflow
};
enum class Mode : uint8_t { Idle, Rate, Move };
enum class Result : uint8_t { None, Running, Done, Cancelled, Failed };

struct AxisView {
  int64_t position, target, low, high;
  int32_t base, correction, rate;
  uint32_t maxRate, acceleration, pulseLeftMs;
  uint32_t moveId, pulseId;
  Result moveResult, pulseResult;
  Mode mode;
  bool enabled, limits;
};

class Motion {
 public:
  Motion();
  void begin(uint32_t now = 0);
  uint8_t tick(uint32_t now); // ISR only, no division, allocation, or Serial
  void control();            // foreground, interruptible planning
  void foreground();
  void hello();
  void heartbeat();
  Error arm();
  void disarm();
  void fail(Error error);
  Error clearFault();
  Error enable(uint8_t axis, bool enabled);
  Error rate(uint8_t axis, int32_t rate);
  Error move(uint8_t axis, int64_t value, uint32_t speed, bool absolute,
             uint32_t request);
  Error pulse(uint8_t axis, int32_t correction, uint32_t durationMs,
              uint32_t request);
  void stop(uint8_t axis); // immediate generator stop; keep driver state
  void stopAll();
  Error zero(uint8_t axis, int64_t value);
  Error setMaxRate(uint8_t axis, uint32_t value);
  Error setAcceleration(uint8_t axis, uint32_t value);
  Error setLimits(uint8_t axis, bool enabled, int64_t low, int64_t high);
  Error setHeartbeat(uint32_t ms);
  AxisView view(uint8_t axis) const;
  uint32_t now() const;
  bool armed() const { return armed_; }
  bool linked() const { return linked_; }
  Error fault() const { return fault_; }
  uint8_t outputs() const { return outputs_; }
  uint32_t heartbeatMs() const { return heartbeatMs_; }
  uint16_t maxTimerLate() const;
  void timerLate(uint16_t halfUs);

 private:
  struct Axis {
    volatile int64_t position, target, low, high;
    volatile int32_t base, correction, rate;
    volatile uint32_t phase, increment, pulseEnd;
    volatile uint32_t maxRate, acceleration, moveId, pulseId;
    volatile Result moveResult, pulseResult;
    volatile Mode mode;
    volatile bool enabled, limits;
    uint8_t highLeft, lowLeft, settle;
    bool actualEnabled, direction;
    volatile uint8_t revision;
    uint32_t rampRemainder;
  } axes_[2];
  volatile uint32_t now_, heartbeatEnd_, foregroundEnd_;
  uint32_t lastPlan_, heartbeatMs_;
  volatile bool armed_, linked_;
  volatile Error fault_;
  volatile uint8_t outputs_;
  volatile uint16_t maxTimerLate_;
  template<uint8_t I> void tickAxis(uint8_t &out, uint32_t time);
  void halt(uint8_t axis, bool disable);
  static uint32_t sqrt64(uint64_t value);
  static uint32_t magnitude(int32_t value);
};
}
