#line 1 "/home/codex/telescope/firmware/EQ3Controller/SerialProtocol.h"
#pragma once
#include "Motion.h"

namespace eq3 {
class SerialProtocol {
 public:
  explicit SerialProtocol(Motion &motion);
  void feed(char byte);
  void poll();
  bool txReady() const { return txPosition_ < txLength_; }
  char txPeek() const { return tx_[txPosition_]; }
  void txConsume() { if (txReady()) ++txPosition_; }
  void rxOverflow();
  uint32_t session() const { return session_; }
  static const char *errorText(Error error);
 private:
  struct Record {
    char text[LineBytes];
    uint32_t id;
    Result state;
    Error error;
    bool reported;
  } records_[CacheEntries];
  Motion &motion_;
  char rx_[LineBytes], tx_[TxBytes];
  uint32_t session_, highWater_, lastPoll_, telemetryMs_, telemetryAt_;
  uint16_t txPosition_, txLength_;
  uint8_t rxLength_, cursor_;
  bool discard_, frameOverflow_, pendingLine_, pendingSafety_;
  Error inputError_, lastFault_;
  void line();
  void sync();
  void startFrame();
  void put(char byte);
  void text(const char *flashText);
  void number(uint64_t value);
  void signedNumber(int64_t value);
  void prefix(const char *kind, uint32_t id);
  void error(uint32_t session, uint32_t id, Error value);
  void ack(uint32_t id, bool running = false);
  void done(uint32_t id);
  void terminal(Record &record);
  void globalStatus(uint32_t id);
  void axisStatus(uint32_t id, uint8_t axis);
  void finishFrame();
  Record *find(uint32_t id);
  Record *reserve(uint32_t id);
  Error execute(char **tokens, uint8_t count, Record &record);
  static bool unsignedValue(const char *text, uint32_t &value);
  static bool signedValue(const char *text, int64_t &value);
  static uint8_t axis(const char *name);
  bool applySafety(const char *command);
};
}
