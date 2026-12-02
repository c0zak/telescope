#pragma once
#include "BoardConfig.h"
#ifdef __AVR__
#include <avr/io.h>
namespace eq3 {
inline void boardWrite(uint8_t mount,uint8_t focus) {
#if defined(__AVR_ATmega2560__)
  // All six mount signals share one atomic port update, including both EN.
  // All four coil bits likewise change in one PORTC write.
  PORTA=uint8_t((PORTA&~0x3F)|megaA(mount));
  PORTC=uint8_t((PORTC&~0x0F)|megaC(focus));
#else // explicitly guarded ATmega328P only
  PORTB=uint8_t((PORTB&0xC0)|mount);
  PORTD=uint8_t((PORTD&~0x9C)|focus);
#endif
}
inline void boardEmergency() {
#if defined(__AVR_ATmega2560__)
  PORTA |= DisabledOutputs; // both EN inactive HIGH, preserve pulse drain
  PORTC &= uint8_t(~0x0F);
#else
  PORTB |= DisabledOutputs;
  PORTD &= uint8_t(~0x9C);
#endif
}
inline void boardBegin() {
  // D42 was already initialized by the Mega-only .init3 hook. No PORTL access.
  boardWrite(DisabledOutputs,0); // safe output latches precede DDR
#if defined(__AVR_ATmega2560__)
  DDRA |= 0x3F;
  DDRC |= 0x0F;
#else
  DDRB |= 0x3F;
  DDRD |= 0x9C;
#endif
}
}
#endif
