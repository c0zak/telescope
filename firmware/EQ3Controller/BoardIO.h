#pragma once
#include "BoardConfig.h"
#ifdef __AVR__
#include <avr/io.h>
namespace eq3 {
inline void boardWrite(uint8_t mount,uint8_t focus) {
#if defined(__AVR_ATmega2560__)
  // DIR/EN on PORTA; hardware OC exclusively owns STEP D45/PL4,D2/PE4.
  // All four coil bits likewise change in one PORTC write.
  PORTA=uint8_t((PORTA&~0x36)|megaA(mount));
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
  // Initialize only reviewed outputs; preserve unrelated GPIO including PL7.
  boardWrite(DisabledOutputs,0); // safe output latches precede DDR
#if defined(__AVR_ATmega2560__)
  DDRA |= 0x36;
  PORTL &= uint8_t(~0x10); PORTE &= uint8_t(~0x10);
  DDRL |= 0x10; DDRE |= 0x10;
  // Heater D6/D7 remain reserved LOW; Timer4 is not enabled.
  TCCR4A=TCCR4B=TIMSK4=0; // undo Arduino init's timer defaults explicitly
  PORTH &= uint8_t(~0x18); DDRH |= 0x18;
  DDRC |= 0x0F;
#else
  DDRB |= 0x3F;
  DDRD |= 0x9C;
#endif
}
}
#endif
