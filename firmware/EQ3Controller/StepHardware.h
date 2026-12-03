#pragma once
#include <stdint.h>
#if defined(__AVR_ATmega2560__)
#define EQ3_HARDWARE_STEP 1
namespace eq3 {
class Motion;
void stepBegin(Motion& owner);
bool stepArm(uint8_t axis, uint16_t offset);
void stepStop(uint8_t axis);
void stepReconcile(uint8_t axis);
void stepInterrupt(uint8_t axis);
}
#endif
namespace eq3 {
// Exact bounded binary division for the crossing within a 128-us DDS sample.
// Return ceil(256 * remaining / increment), in half-us timer counts. The
// caller only uses this when 0 < remaining <= increment <= 204472832.
inline uint16_t stepCrossing(uint32_t remaining, uint32_t increment) {
  if (remaining == increment) return 256;
  uint16_t fraction=0;
  for (uint8_t bit=0;bit!=8;++bit) {
    remaining <<= 1; fraction <<= 1;
    if (remaining >= increment) {remaining -= increment; ++fraction;}
  }
  return uint16_t(fraction + (remaining != 0));
}
}
