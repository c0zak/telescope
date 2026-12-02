#include "SerialProtocol.h"
#include <limits.h>
#include <string.h>
#ifdef __AVR__
#include <avr/pgmspace.h>
#else
#define PSTR(s) (s)
#define pgm_read_byte(p) (*(p))
#endif

#ifdef __AVR__
#define TOKEN_CMP(s, literal) strcmp_P(s, PSTR(literal))
#else
#define TOKEN_CMP(s, literal) strcmp(s, literal)
#endif
namespace eq3 {
const char *SerialProtocol::errorText(Error e) {
  switch (e) {
    case Error::None: return PSTR("NONE");
    case Error::Syntax: return PSTR("SYNTAX");
    case Error::Range: return PSTR("RANGE");
    case Error::NotArmed: return PSTR("NOT_ARMED");
    case Error::Disabled: return PSTR("DISABLED");
    case Error::Busy: return PSTR("BUSY");
    case Error::Unsupported: return PSTR("UNSUPPORTED");
    case Error::NotConfigured: return PSTR("NOT_CONFIGURED");
    case Error::NotReady: return PSTR("NOT_READY");
    case Error::Session: return PSTR("SESSION");
    case Error::Version: return PSTR("VERSION");
    case Error::IdConflict: return PSTR("ID_CONFLICT");
    case Error::Stale: return PSTR("STALE");
    case Error::Fault: return PSTR("FAULT");
    case Error::LinkLost: return PSTR("LINK_LOST");
    case Error::Estop: return PSTR("ESTOP");
    case Error::Limit: return PSTR("LIMIT");
    case Error::Overflow: return PSTR("OVERFLOW");
    case Error::Timing: return PSTR("TIMING");
    case Error::Foreground: return PSTR("FOREGROUND");
    case Error::LineLong: return PSTR("LINE_LONG");
    case Error::TxOverflow: return PSTR("TX_OVERFLOW");
    case Error::RxOverflow: return PSTR("RX_OVERFLOW");
  }
  return PSTR("INTERNAL");
}
SerialProtocol::SerialProtocol(Motion &motion) : motion_(motion), session_(0),
  highWater_(0), lastPoll_(0), telemetryMs_(0), telemetryAt_(0), txPosition_(0),
  txLength_(0), rxLength_(0), cursor_(0), discard_(false), frameOverflow_(false), pendingLine_(false), pendingSafety_(false),
  inputError_(Error::None), lastFault_(Error::None) {
  memset(records_, 0, sizeof records_);
  text(PSTR("EVENT 0 0 BOOT EQ3Controller proto=1 fw=" EQ3_FW_VERSION "\n"));
}
void SerialProtocol::startFrame() {
  txPosition_ = txLength_ = 0;
  frameOverflow_ = false;
}
void SerialProtocol::put(char c) {
  if (txLength_ < TxBytes) tx_[txLength_++] = c;
  else frameOverflow_ = true;
}
void SerialProtocol::text(const char *s) {
  char c;
  while ((c = char(pgm_read_byte(s++)))) put(c);
}
void SerialProtocol::number(uint64_t n) {
  char reverse[20];
  uint8_t length = 0;
  do { reverse[length++] = char('0' + n % 10); n /= 10; } while (n);
  while (length) put(reverse[--length]);
}
void SerialProtocol::signedNumber(int64_t n) {
  if (n < 0) { put('-'); number(uint64_t(-(n + 1)) + 1); }
  else number(uint64_t(n));
}
void SerialProtocol::prefix(const char *kind, uint32_t id) {
  text(kind); put(' '); number(session_); put(' '); number(id);
}
void SerialProtocol::finishFrame() {
  if (frameOverflow_) {
    txPosition_ = txLength_ = 0;
    motion_.fail(Error::TxOverflow);
    inputError_ = Error::TxOverflow;
  }
}
void SerialProtocol::error(uint32_t session, uint32_t id, Error e) {
  text(PSTR("ERR ")); number(session); put(' '); number(id); put(' ');
  text(errorText(e)); put('\n');
}
void SerialProtocol::ack(uint32_t id, bool running) {
  prefix(PSTR("ACK"), id);
  if (running) text(PSTR(" RUNNING"));
  put('\n');
}
void SerialProtocol::done(uint32_t id) { prefix(PSTR("DONE"), id); put('\n'); }
void SerialProtocol::terminal(Record &r) {
  if (r.state == Result::Failed) error(session_, r.id, r.error);
  else {
    prefix(r.state == Result::Cancelled ? PSTR("CANCELLED") : PSTR("DONE"), r.id);
    put('\n');
  }
  r.reported = true;
}
bool SerialProtocol::unsignedValue(const char *s, uint32_t &n) {
  if (!*s) return false;
  n = 0;
  for (; *s; ++s) {
    if (*s < '0' || *s > '9') return false;
    uint8_t d = uint8_t(*s - '0');
    if (n > (UINT32_MAX - d) / 10) return false;
    n = n * 10 + d;
  }
  return true;
}
bool SerialProtocol::signedValue(const char *s, int64_t &n) {
  bool negative = *s == '-';
  if (negative) ++s;
  if (!*s) return false;
  uint64_t value = 0;
  const uint64_t limit = negative ? uint64_t(INT64_MAX) + 1 : uint64_t(INT64_MAX);
  for (; *s; ++s) {
    if (*s < '0' || *s > '9') return false;
    uint8_t d = uint8_t(*s - '0');
    if (value > (limit - d) / 10) return false;
    value = value * 10 + d;
  }
  if (negative) n = value == uint64_t(INT64_MAX) + 1 ? INT64_MIN : -int64_t(value);
  else n = int64_t(value);
  return true;
}
uint8_t SerialProtocol::axis(const char *name) {
  return !TOKEN_CMP(name, "RA") ? 0 : !TOKEN_CMP(name, "DEC") ? 1 : !TOKEN_CMP(name, "FOCUS") ? 2 : 255;
}
SerialProtocol::Record *SerialProtocol::find(uint32_t id) {
  for (uint8_t i = 0; i != CacheEntries; ++i)
    if (records_[i].state != Result::None && records_[i].id == id) return &records_[i];
  return nullptr;
}
SerialProtocol::Record *SerialProtocol::reserve(uint32_t id) {
  for (uint8_t k = 0; k != CacheEntries; ++k) {
    uint8_t i = uint8_t((cursor_ + k) % CacheEntries);
    Record &r = records_[i];
    if (r.state == Result::None || (r.state != Result::Running && r.reported)) {
      r.id = id; r.state = Result::Done; r.error = Error::None; r.reported = false;
      cursor_ = uint8_t((i + 1) % CacheEntries);
      return &r;
    }
  }
  return nullptr;
}
void SerialProtocol::globalStatus(uint32_t id) {
  prefix(PSTR("STATUS"), id);
  text(PSTR(" SYSTEM armed=")); number(motion_.armed());
  text(PSTR(" linked=")); number(motion_.linked());
  text(PSTR(" fault=")); text(errorText(motion_.fault()));
  text(PSTR(" outputs=")); number(motion_.outputs());
  text(PSTR(" ticks=")); number(motion_.now());
  text(PSTR(" heartbeat_ms=")); number(motion_.heartbeatMs());
  text(PSTR(" late_halfus=")); number(motion_.maxTimerLate()); put('\n');
}
void SerialProtocol::axisStatus(uint32_t id, uint8_t i) {
  AxisView a = motion_.view(i);
  prefix(PSTR("STATUS"), id); text(i == 2 ? PSTR(" FOCUS") : i ? PSTR(" DEC") : PSTR(" RA"));
  text(PSTR(" en=")); number(a.enabled);
  text(PSTR(" mode=")); text(a.mode == Mode::Idle ? PSTR("IDLE") :
                           a.mode == Mode::Move ? PSTR("MOVE") : PSTR("RATE"));
  text(PSTR(" pos=")); signedNumber(a.position);
  text(PSTR(" base=")); signedNumber(a.base);
  if (i != 2) { text(PSTR(" corr=")); signedNumber(a.correction); }
  text(PSTR(" rate=")); signedNumber(a.rate);
  text(PSTR(" target=")); signedNumber(a.target);
  text(PSTR(" left="));
  number(a.mode != Mode::Move ? 0 : a.target >= a.position ?
         uint64_t(a.target) - uint64_t(a.position) :
         uint64_t(a.position) - uint64_t(a.target));
  if (i != 2) { text(PSTR(" pulse_ms=")); number(a.pulseLeftMs); }
  text(PSTR(" max=")); number(a.maxRate);
  text(PSTR(" acc=")); number(a.acceleration);
  text(PSTR(" limits=")); number(a.limits);
  if (i == 2) {
    text(PSTR(" energized=")); number(motion_.focusEnergized());
    text(PSTR(" phase=")); number(motion_.focusPhase());
    text(PSTR(" ref=")); number(motion_.focusReferenced());
    text(PSTR(" ready=")); number(motion_.focusReady());
  }
  put('\n');
}
void SerialProtocol::focusConfig(uint32_t id) {
  Motion::FocusConfig c = motion_.focusConfig();
  ack(id); prefix(PSTR("DONE"), id);
  text(PSTR(" FOCUS_CONFIG hold=")); text(c.hold ? PSTR("HOLD") : PSTR("AUTO_OFF"));
  text(PSTR(" off_ms=")); number(c.offMs);
  text(PSTR(" settle_ms=")); number(c.settleMs);
  text(PSTR(" max_move=")); number(c.maxMove); put('\n');
}
Error SerialProtocol::execute(char **t, uint8_t n, Record &r) {
  const char *v = t[2];
  uint8_t a = n > 3 ? axis(t[3]) : 255;
  uint32_t u = 0, duration = 0;
  int64_t s = 0, high = 0;
  if (!TOKEN_CMP(v, "INFO") && n == 3) {
    ack(r.id); prefix(PSTR("DONE"), r.id);
    text(PSTR(" INFO proto=1 fw=" EQ3_FW_VERSION " board=" EQ3_BOARD_ID "\n"));
  } else if (!TOKEN_CMP(v, "CAPS") && n == 3) {
    ack(r.id); prefix(PSTR("DONE"), r.id);
    text(PSTR(" CAPS axes=RA,DEC,FOCUS rate=1 move=1 move_to=1 pulse=1 ramp=1 stop=1 estop=1 focus=1 heaters=0 eeprom=0 hw_wdt=0 window=1\n"));
  } else if (!TOKEN_CMP(v, "STATUS") && (n == 3 || n == 4)) {
    if (n == 4 && a == 255) return Error::Unsupported;
    ack(r.id);
    if (n == 3) globalStatus(r.id); else axisStatus(r.id, a);
  } else if (!TOKEN_CMP(v, "PING") && n == 3) {
    motion_.heartbeat(); ack(r.id); prefix(PSTR("DONE"), r.id); text(PSTR(" PONG\n"));
  } else if (!TOKEN_CMP(v, "ARM") && n == 3) {
    Error e = motion_.arm(); if (e != Error::None) return e;
    ack(r.id); done(r.id);
  } else if (!TOKEN_CMP(v, "DISARM") && n == 3) {
    if (!pendingSafety_) motion_.disarm();
    ack(r.id); done(r.id);
  } else if (!TOKEN_CMP(v, "ESTOP") && n == 3) {
    if (!pendingSafety_) motion_.fail(Error::Estop);
    ack(r.id); done(r.id);
  } else if (!TOKEN_CMP(v, "FAULT") && n == 4 && !TOKEN_CMP(t[3], "CLEAR")) {
    Error e = motion_.clearFault(); if (e != Error::None) return e;
    ack(r.id); done(r.id);
  } else if (!TOKEN_CMP(v, "STOP") && n == 4) {
    if (!TOKEN_CMP(t[3], "ALL")) {
      if (!pendingSafety_) motion_.stopAll();
    } else if (!TOKEN_CMP(t[3], "MOUNT")) {
      if (!pendingSafety_) { motion_.stop(0); motion_.stop(1); }
    }
    else if (a == 255) return Error::Unsupported;
    else if (!pendingSafety_) motion_.stop(a);
    ack(r.id); done(r.id);
  } else if ((!TOKEN_CMP(v, "ENABLE") || !TOKEN_CMP(v, "DISABLE")) && n == 4) {
    if (a == 255) return Error::Unsupported;
    Error e = motion_.enable(a, !TOKEN_CMP(v, "ENABLE"));
    if (e != Error::None) return e;
    ack(r.id); done(r.id);
  } else if (!TOKEN_CMP(v, "REFERENCE") && n == 5 && a == 2 && !TOKEN_CMP(t[4], "CLEAR")) {
    Error e = motion_.clearFocusReference(); if (e != Error::None) return e;
    ack(r.id); done(r.id);
  } else if (!TOKEN_CMP(v, "ZERO") && (n == 4 || n == 5)) {
    if (a == 255) return Error::Unsupported;
    if (n == 5 && !signedValue(t[4], s)) return Error::Range;
    Error e = motion_.zero(a, s); if (e != Error::None) return e;
    ack(r.id); done(r.id);
  } else if (!TOKEN_CMP(v, "RATE") && n == 5) {
    if (a == 255) return Error::Unsupported;
    if (!signedValue(t[4], s) || s < INT32_MIN || s > INT32_MAX) return Error::Range;
    Error e = motion_.rate(a, int32_t(s)); if (e != Error::None) return e;
    ack(r.id); done(r.id);
  } else if ((!TOKEN_CMP(v, "MOVE") || !TOKEN_CMP(v, "MOVE_TO")) && n == 6) {
    if (a == 255) return Error::Unsupported;
    if (!signedValue(t[4], s) || !unsignedValue(t[5], u)) return Error::Range;
    Error e = motion_.move(a, s, u, !TOKEN_CMP(v, "MOVE_TO"), r.id);
    if (e != Error::None) return e;
    r.state = motion_.view(a).moveResult;
    ack(r.id, r.state == Result::Running);
    if (r.state != Result::Running) done(r.id);
  } else if (!TOKEN_CMP(v, "PULSE") && n == 6) {
    if (a == 255) return Error::Unsupported;
    if (!signedValue(t[4], s) || s < INT32_MIN || s > INT32_MAX ||
        !unsignedValue(t[5], duration)) return Error::Range;
    Error e = motion_.pulse(a, int32_t(s), duration, r.id);
    if (e != Error::None) return e;
    r.state = Result::Running; ack(r.id, true);
  } else if (!TOKEN_CMP(v, "CONFIG") && n >= 4) {
    Error e = Error::None;
    if (n == 4 && !TOKEN_CMP(t[3], "GET")) {
      ack(r.id); prefix(PSTR("DONE"), r.id);
      text(PSTR(" CONFIG heartbeat_ms=")); number(motion_.heartbeatMs());
      text(PSTR(" telemetry_ms=")); number(telemetryMs_); put('\n');
      return Error::None;
    }
    if (n == 5 && !TOKEN_CMP(t[3], "GET") && !TOKEN_CMP(t[4], "FOCUS")) {
      focusConfig(r.id); return Error::None;
    }
    if (n < 6 || TOKEN_CMP(t[3], "SET")) return Error::Syntax;
    if (n == 6 && !TOKEN_CMP(t[4], "HEARTBEAT")) {
      if (!unsignedValue(t[5], u)) return Error::Range;
      e = motion_.setHeartbeat(u);
    } else if (n == 6 && !TOKEN_CMP(t[4], "TELEMETRY")) {
      if (!unsignedValue(t[5], u) || (u && (u < 250 || u > 60000))) return Error::Range;
      telemetryMs_ = u; telemetryAt_ = motion_.now();
    } else if ((n == 7 || n == 8) && (a = axis(t[5])) != 255) {
      if (n == 7 && a == 2 && !TOKEN_CMP(t[4], "HOLD")) {
        if (TOKEN_CMP(t[6], "AUTO_OFF") && TOKEN_CMP(t[6], "HOLD")) return Error::Range;
        e = motion_.setFocusConfig(0, !TOKEN_CMP(t[6], "HOLD"));
      } else if (n == 7 && a == 2 &&
                 (!TOKEN_CMP(t[4], "OFF_DELAY") || !TOKEN_CMP(t[4], "SETTLE") || !TOKEN_CMP(t[4], "MAX_MOVE"))) {
        if (!unsignedValue(t[6], u)) return Error::Range;
        e = motion_.setFocusConfig(!TOKEN_CMP(t[4], "OFF_DELAY") ? 1 : !TOKEN_CMP(t[4], "SETTLE") ? 2 : 3, u);
      } else if (n == 7 && !TOKEN_CMP(t[4], "MAX_RATE")) {
        if (!unsignedValue(t[6], u)) return Error::Range;
        e = motion_.setMaxRate(a, u);
      } else if (n == 7 && !TOKEN_CMP(t[4], "ACCEL")) {
        if (!unsignedValue(t[6], u)) return Error::Range;
        e = motion_.setAcceleration(a, u);
      } else if (n == 7 && !TOKEN_CMP(t[4], "LIMITS") && !TOKEN_CMP(t[6], "OFF")) {
        e = motion_.setLimits(a, false, 0, 0);
      } else if (n == 8 && !TOKEN_CMP(t[4], "LIMITS")) {
        if (!signedValue(t[6], s) || !signedValue(t[7], high)) return Error::Range;
        e = motion_.setLimits(a, true, s, high);
      } else return Error::Syntax;
    } else return Error::Unsupported;
    if (e != Error::None) return e;
    ack(r.id); done(r.id);
  } else return Error::Syntax;
  return Error::None;
}
void SerialProtocol::line() {
  if (rxLength_ && rx_[rxLength_ - 1] == '\r') --rxLength_;
  rx_[rxLength_] = 0;
  if (!rxLength_) return;
  // Extract numeric header without modifying the cached byte-exact request.
  char header[11];
  const char *p = rx_;
  uint32_t session = 0, id = 0;
  bool valid = true;
  for (uint8_t k = 0; k != 2; ++k) {
    while (*p == ' ') ++p;
    uint8_t len = 0;
    while (*p && *p != ' ') {
      if (len < 10) header[len++] = *p++; else { valid = false; break; }
    }
    header[len] = 0;
    uint32_t n;
    if (!valid || !unsignedValue(header, n) || !n) { valid = false; break; }
    if (!k) session = n; else id = n;
  }
  if (valid) while (*p == ' ') ++p;
  if (txReady()) {
    // A valid request can overlap an unsolicited DONE/EVENT/telemetry frame.
    // Keep exactly this unadmitted RX line until the current frame is complete.
    // This waits for transport only, never for a busy axis to finish.
    if (valid && session == session_ && motion_.linked() && id > highWater_)
      pendingSafety_ = applySafety(p);
    pendingLine_ = true;
    return;
  }
  startFrame();
  if (!valid) { error(session, id, Error::Syntax); return; }
  sync(); // preserve terminal result before a new operation reuses an axis slot
  const bool hello = !TOKEN_CMP(p, "HELLO 1");
  if (session == session_ && !motion_.linked()) {
    error(session, id, Error::Session); return;
  }
  if (session == session_) {
    Record *old = find(id);
    if (old) {
      if (strcmp(old->text, rx_)) error(session, id, Error::IdConflict);
      else if (old->state == Result::Running) ack(id, true);
      else terminal(*old);
      finishFrame(); return;
    }
    if (id <= highWater_) { error(session, id, Error::Stale); return; }
  }
  if (hello && (session != session_ || !motion_.linked())) {
    if (session == session_) { error(session, id, Error::Session); return; }
    // HELLO cancels every prior active operation. Retain the old-session
    // lifecycle before Motion clears its per-axis IDs for the new session.
    for (uint8_t i = 0; i != CacheEntries; ++i)
      if (records_[i].state == Result::Running) {
        records_[i].state = Result::Cancelled;
        records_[i].reported = false;
      }
    motion_.hello();
    // Report cancellations using the previous session before dropping its cache.
    for (uint8_t i = 0; i != CacheEntries; ++i)
      if (records_[i].state != Result::None && records_[i].state != Result::Running &&
          !records_[i].reported)
        terminal(records_[i]);
    memset(records_, 0, sizeof records_);
    session_ = session; highWater_ = 0;
  } else if (session != session_ || !motion_.linked()) {
    error(session, id, Error::Session); return;
  }
  Record *r = reserve(id);
  highWater_ = id;
  if (!r) { error(session, id, Error::Busy); return; }
  memcpy(r->text, rx_, rxLength_ + 1);
  char *tokens[9]; uint8_t count = 0;
  char *q = rx_;
  while (*q) {
    while (*q == ' ') ++q;
    if (!*q) break;
    if (count == 9) { count = 0; break; }
    tokens[count++] = q;
    while (*q && *q != ' ') ++q;
    if (*q) *q++ = 0;
  }
  Error e;
  if (hello) {
    motion_.heartbeat(); ack(id); prefix(PSTR("DONE"), id);
    text(PSTR(" HELLO proto=1 fw=" EQ3_FW_VERSION "\n")); e = Error::None;
  } else if (count >= 3 && !TOKEN_CMP(tokens[2], "HELLO")) e = Error::Version;
  else e = count >= 3 ? execute(tokens, count, *r) : Error::Syntax;
  if (e != Error::None) {
    r->state = Result::Failed; r->error = e;
    error(session, id, e);
  }
  r->reported = true;
  pendingSafety_ = false;
  finishFrame();
}
namespace {
bool word(const char *&p, const char *expected) {
  while (*p == ' ') ++p;
  size_t size = strlen(expected);
  if (strncmp(p, expected, size) || (p[size] && p[size] != ' ')) return false;
  p += size;
  while (*p == ' ') ++p;
  return true;
}
}
bool SerialProtocol::applySafety(const char *command) {
  const char *p = command;
  if (word(p, "ESTOP") && !*p) { motion_.fail(Error::Estop); return true; }
  p = command;
  if (word(p, "DISARM") && !*p) { motion_.disarm(); return true; }
  p = command;
  if (!word(p, "STOP")) return false;
  const char *axisName = p;
  if (word(p, "ALL") && !*p) { motion_.stopAll(); return true; }
  p = axisName;
  if (word(p, "MOUNT") && !*p) { motion_.stop(0); motion_.stop(1); return true; }
  p = axisName;
  if (word(p, "RA") && !*p) { motion_.stop(0); return true; }
  p = axisName;
  if (word(p, "DEC") && !*p) { motion_.stop(1); return true; }
  p = axisName;
  if (word(p, "FOCUS") && !*p) { motion_.stop(2); return true; }
  return false;
}
void SerialProtocol::feed(char c) {
  if (pendingLine_) {
    if (c == '\n' || c == '\r') return;
    // More than one unadmitted request violates the bounded host window.
    rxOverflow();
    return;
  }
  if (c == '\n') {
    if (discard_) {
      if (!txReady()) {
        startFrame(); error(session_, 0, inputError_ == Error::None ? Error::RxOverflow : inputError_);
      }
      discard_ = false;
    } else line();
    if (!pendingLine_) rxLength_ = 0;
    return;
  }
  if (discard_) return;
  if ((uint8_t(c) < 32 && c != '\r') || uint8_t(c) > 126) {
    discard_ = true; inputError_ = Error::Syntax;
    motion_.fail(Error::RxOverflow); return;
  }
  if (rxLength_ >= LineBytes - 1) {
    discard_ = true; inputError_ = Error::LineLong;
    motion_.fail(Error::RxOverflow); return;
  }
  rx_[rxLength_++] = c;
}
void SerialProtocol::rxOverflow() {
  motion_.fail(Error::RxOverflow); inputError_ = Error::RxOverflow;
  discard_ = true; pendingLine_ = pendingSafety_ = false; rxLength_ = 0;
}
void SerialProtocol::sync() {
  for (uint8_t a = 0; a != 3; ++a) {
    AxisView v = motion_.view(a);
    for (uint8_t k = 0; k != CacheEntries; ++k) {
      Record &r = records_[k];
      if (r.state != Result::Running) continue;
      Result result = r.id == v.moveId ? v.moveResult :
                      r.id == v.pulseId ? v.pulseResult : Result::Running;
      if (result != Result::Running) { r.state = result; r.reported = false; }
    }
  }
}
void SerialProtocol::poll() {
  uint32_t time = motion_.now();
  if (uint32_t(time - lastPoll_) >= PlanTicks) { lastPoll_ = time; sync(); }
  if (txReady()) return;
  if (pendingLine_) {
    pendingLine_ = false;
    line();
    rxLength_ = 0;
    return;
  }
  startFrame();
  if (inputError_ != Error::None) {
    prefix(PSTR("EVENT"), 0); text(PSTR(" INPUT "));
    text(errorText(inputError_)); put('\n'); inputError_ = Error::None;
    finishFrame(); return;
  }
  Error fault = motion_.fault();
  if (fault != lastFault_) {
    lastFault_ = fault;
    prefix(PSTR("EVENT"), 0); text(PSTR(" FAULT "));
    text(errorText(fault)); put('\n'); finishFrame(); return;
  }
  for (uint8_t k = 0; k != CacheEntries; ++k) {
    Record &r = records_[k];
    if (r.state != Result::None && r.state != Result::Running && !r.reported) {
      terminal(r); finishFrame(); return;
    }
  }
  if (session_ && motion_.linked() && telemetryMs_ && !rxLength_ &&
      uint32_t(time - telemetryAt_) >= telemetryMs_ * 1000UL / TickUs) {
    telemetryAt_ = time; globalStatus(0); finishFrame();
  }
}
}
