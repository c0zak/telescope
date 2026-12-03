#pragma once
#include <stdint.h>
// Only reviewed AVR boards are accepted. Native tests exercise the primary
// Mega mapping without including avr/io.h or touching any physical registers.
#if defined(__AVR_ATmega2560__)
#define EQ3_BOARD_ID "MEGA2560"
#define EQ3_FW_VERSION "1.3.0"
#define EQ3_UART_RX_VECTOR USART0_RX_vect
#elif defined(__AVR_ATmega328P__)
#define EQ3_BOARD_ID "UNO"
#define EQ3_FW_VERSION "1.1.0"
#define EQ3_UART_RX_VECTOR USART_RX_vect
#elif defined(__AVR__)
#error "Unsupported board: only ATmega2560 and the preserved ATmega328P profile"
#else
#define EQ3_BOARD_ID "MEGA2560"
#define EQ3_FW_VERSION "1.3.0"
#endif
#if defined(__AVR__) && F_CPU != 16000000UL
#error "Reviewed EQ3 timing requires F_CPU=16000000"
#endif
namespace eq3 {
// Logical wire/generator bits, not physical AVR port bit numbers on Mega.
constexpr uint8_t RaStep=0, RaDir=1, RaEnable=2;
constexpr uint8_t DecStep=3, DecDir=4, DecEnable=5;
constexpr uint8_t DisabledOutputs=(1U<<RaEnable)|(1U<<DecEnable);
// Focus engine retains its logical phase encoding, including the old gaps.
// Mega2560 1.3.0: RA STEP D45/PL4, DIR/EN D23/24=PA1/2;
// DEC STEP D2/PE4, DIR/EN D26/27=PA4/5;
// FOCUS IN1/2/3/4 D37/36/35/34=PC0/1/2/3. Other ports are untouched.
inline uint8_t megaA(uint8_t mount) {return uint8_t(mount & 0x36);}
inline uint8_t megaC(uint8_t focus) {return uint8_t(((focus & 0x1C)>>2)|((focus & 0x80)>>4));}
}
