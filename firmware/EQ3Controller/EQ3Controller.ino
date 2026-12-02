#include <Arduino.h>
#include <avr/interrupt.h>
#include "Motion.h"
#include "BoardIO.h"
#include "SerialProtocol.h"

#if defined(__AVR_ATmega2560__)
// AVR crt falls through .init3 after stack/zero-register setup and before
// data/bss/constructors. No RAM/global access, calls, RET, or I-bit change.
// r24 is startup scratch; r1 and SREG I are preserved. Other PL bits survive.
void eq3EarlyLogicalHigh() __attribute__((naked,used,section(".init3")));
void eq3EarlyLogicalHigh() {
  asm volatile(
    "lds r24, %[port]\n\t"
    "ori r24, 0x80\n\t"
    "sts %[port], r24\n\t"
    "lds r24, %[ddr]\n\t"
    "ori r24, 0x80\n\t"
    "sts %[ddr], r24\n\t"
    : : [port] "n" (_SFR_MEM_ADDR(PORTL)), [ddr] "n" (_SFR_MEM_ADDR(DDRL))
    : "r24", "memory");
}
#endif

eq3::Motion motion;
eq3::SerialProtocol protocol(motion);

namespace {
volatile uint32_t timerTicks;
volatile uint8_t rxHead, rxTail, rxFailed;
volatile uint8_t rxBytes[64];
}

ISR(TIMER1_COMPA_vect) {
  motion.timerLate(TCNT1);
  const uint8_t outputs = motion.tick(++timerTicks);
  eq3::boardWrite(outputs,motion.focusOutputs());
  if (TIFR1 & _BV(OCF1A)) {
    // Fail closed rather than silently lose ticks or issue catch-up pulses.
    motion.fail(eq3::Error::Timing);
    eq3::boardEmergency();
  }
}

ISR(EQ3_UART_RX_VECTOR) {
  const uint8_t status = UCSR0A;
  const uint8_t byte = UDR0; // read after status to capture UART error flags
  const uint8_t next = uint8_t((rxHead + 1) & 63);
  if ((status & (_BV(DOR0) | _BV(FE0) | _BV(UPE0))) || next == rxTail) {
    rxFailed = 1;
    motion.fail(eq3::Error::RxOverflow);
    eq3::boardEmergency();
  } else { rxBytes[rxHead] = byte; rxHead = next; }
}

void setup() {
  eq3::boardBegin();
  motion.begin();
  const uint8_t saved = SREG;
  cli();
  UCSR0A |= _BV(U2X0);
  UBRR0H = 0;
  UBRR0L = uint8_t(F_CPU / (8UL * 115200UL) - 1);
  UCSR0C = _BV(UCSZ01) | _BV(UCSZ00);
  UCSR0B = _BV(RXEN0) | _BV(TXEN0) | _BV(RXCIE0);
  TCCR1A = 0; // all OC1 channels disconnected; reviewed pins remain GPIO
  TCCR1B = 0;
  TCNT1 = 0;
  OCR1A = uint16_t(F_CPU / 8UL * eq3::TickUs / 1000000UL - 1);
  TIFR1 = _BV(OCF1A);
  TIMSK1 = _BV(OCIE1A);
  TCCR1B = _BV(WGM12) | _BV(CS11);
  SREG = saved;
}

void loop() {
  motion.foreground();
  motion.control();
  if (rxFailed) { rxFailed = 0; protocol.rxOverflow(); }
  protocol.poll();
  for (uint8_t n = 0; n != eq3::TxBudget && protocol.txReady() &&
       (UCSR0A & _BV(UDRE0)); ++n) {
    UDR0 = uint8_t(protocol.txPeek()); protocol.txConsume();
  }
  for (uint8_t n = 0; n != eq3::RxBudget && rxTail != rxHead; ++n) {
    const uint8_t byte = rxBytes[rxTail];
    rxTail = uint8_t((rxTail + 1) & 63);
    protocol.feed(char(byte));
  }
}
