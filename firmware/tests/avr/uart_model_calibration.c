/* simavr UART read-only-status calibration, not production telescope firmware. */
#include <avr/io.h>
int main(void) {
  PORTB=36;DDRB=63;
#ifdef DISABLE_FIRST
  UCSR0B=0; /* Arduino core init() does this before setup(). */
#endif
#ifdef PRESERVE_STATUS
  UCSR0A |= _BV(U2X0);
#else
  UCSR0A = _BV(U2X0);
#endif
  UBRR0H=0;UBRR0L=16;
  UCSR0B=_BV(RXEN0)|_BV(TXEN0);
  UCSR0C=_BV(UCSZ01)|_BV(UCSZ00);
  const char* text="MODEL_OK\n";
  while(*text) {while(!(UCSR0A&_BV(UDRE0))) {} UDR0=*text++;}
  for(;;) {}
}
