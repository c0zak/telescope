// Isolated ATmega2560 timer experiment. No Arduino, UART, external I/O or radio.
#include <avr/io.h>
#include <avr/interrupt.h>
#include <stdint.h>

volatile uint8_t command, active, stopped, ready;
volatile uint16_t requested_top=3199, edges, falls, tov_count;
static uint8_t stage;
static uint16_t rise_compare;

static void stop(void) {
  TCCR5B &= (uint8_t)~7;
  // Capture physical OC state before disconnecting. A HIGH pulse drains with
  // CLEAR-only normal compare; there is no hardware SET/BOTTOM after STOP.
  uint8_t high=PINL & _BV(4);
  if(high) PORTL |= _BV(4); else PORTL &= (uint8_t)~_BV(4);
  TCCR5A=0;
  active=0;
  if(high) {
    TCNT5=0; OCR5B=512; TIFR5=_BV(OCF5B)|_BV(TOV5);
    TCCR5A=_BV(COM5B1); TIMSK5=_BV(OCIE5B); stage=3;
    TCCR5B=_BV(CS51);
  } else { TIMSK5=0; stopped=1; }
}
ISR(TIMER5_OVF_vect) { ++tov_count; }
ISR(TIMER5_COMPB_vect) {
  if(stage==1) {
    ++edges;
    // SET-only cannot create another rising edge if this ISR is delayed.
    // CLEAR occurs on the original deadline, not at software ISR exit.
    uint16_t target=(uint16_t)(rise_compare+512);
    if((uint16_t)(TCNT5-rise_compare)>=480) target=TCNT5+512;
    OCR5B=target; TCCR5A=_BV(COM5B1); stage=2;
  } else if(stage==2) {
    ++falls;
    TCCR5B=0; TCCR5A=0; PORTL &= (uint8_t)~_BV(4);
    TIMSK5=0; active=0; stopped=1;
  } else if(stage==3) {
    ++falls; TCCR5B=0; TCCR5A=0; PORTL &= (uint8_t)~_BV(4);
    TIMSK5=0; stopped=1;
  }
}
int main(void) {
  PORTL=_BV(7); DDRL=_BV(7)|_BV(4); ready=1; sei();
  for(;;) if(command) {
    cli(); uint8_t c=command; command=0;
    if(c==1) {
      TCCR5B=0; TCCR5A=0; TCNT5=0;
      OCR5A=requested_top; OCR5B=512;
      TIFR5=0xff; TIMSK5=_BV(TOIE5); active=1; stopped=0; stage=0;
      TCCR5A=_BV(WGM51)|_BV(WGM50)|_BV(COM5B1);
      TCCR5B=_BV(WGM53)|_BV(WGM52)|_BV(CS51);
    } else if(c==2) OCR5A=requested_top;
    else if(c==3) stop();
    else if(c==4) {
      TCCR5B=0; TCCR5A=0; PORTL &= (uint8_t)~_BV(4);
      TCNT5=0; rise_compare=400; OCR5B=rise_compare;
      TIFR5=0xff; TIMSK5=_BV(OCIE5B); active=1; stopped=0; stage=1;
      TCCR5A=_BV(COM5B1)|_BV(COM5B0); TCCR5B=_BV(CS51);
    } else if(c==5) { cli(); for(;;) {} }
    sei();
  }
}
