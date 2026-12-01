#line 1 "/home/codex/telescope/firmware/EQ3Controller/EQ3Controller.ino"
#include <Arduino.h>
#include <avr/interrupt.h>
#include "Motion.h"
#include "SerialProtocol.h"

eq3::Motion motion;
eq3::SerialProtocol protocol(motion);

namespace {
volatile uint32_t timerTicks;
volatile uint8_t rxHead, rxTail, rxFailed;
volatile uint8_t rxBytes[64];
}

#line 37 "/home/codex/telescope/firmware/EQ3Controller/EQ3Controller.ino"
void setup();
#line 59 "/home/codex/telescope/firmware/EQ3Controller/EQ3Controller.ino"
void loop();
#line 15 "/home/codex/telescope/firmware/EQ3Controller/EQ3Controller.ino"
ISR(TIMER1_COMPA_vect) {
  motion.timerLate(TCNT1);
  const uint8_t outputs = motion.tick(++timerTicks);
  PORTB = uint8_t((PORTB & 0xC0) | outputs);
  if (TIFR1 & _BV(OCF1A)) {
    // Fail closed rather than silently lose ticks or issue catch-up pulses.
    motion.fail(eq3::Error::Timing);
    PORTB |= eq3::DisabledOutputs;
  }
}

ISR(USART_RX_vect) {
  const uint8_t status = UCSR0A;
  const uint8_t byte = UDR0; // read after status to capture UART error flags
  const uint8_t next = uint8_t((rxHead + 1) & 63);
  if ((status & (_BV(DOR0) | _BV(FE0) | _BV(UPE0))) || next == rxTail) {
    rxFailed = 1;
    motion.fail(eq3::Error::RxOverflow);
    PORTB |= eq3::DisabledOutputs;
  } else { rxBytes[rxHead] = byte; rxHead = next; }
}

void setup() {
  // Set latch before DDR. Only six existing mount pins become outputs.
  PORTB = uint8_t((PORTB & 0xC0) | eq3::DisabledOutputs);
  DDRB |= 0x3F;
  motion.begin();
  const uint8_t saved = SREG;
  cli();
  UCSR0A |= _BV(U2X0);
  UBRR0H = 0;
  UBRR0L = uint8_t(F_CPU / (8UL * 115200UL) - 1);
  UCSR0C = _BV(UCSZ01) | _BV(UCSZ00);
  UCSR0B = _BV(RXEN0) | _BV(TXEN0) | _BV(RXCIE0);
  TCCR1A = 0; // COM1A/COM1B disconnected: D9/D10 remain GPIO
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

