#include <stdio.h>
#include <simavr/sim_avr.h>
#include <simavr/sim_elf.h>
#include <simavr/avr_ioport.h>
#include <simavr/avr_uart.h>
int main(void) {
 avr_t *a=avr_make_mcu_by_name("atmega328p");
 if(!a)return 2;
 if(avr_init(a)!=0)return 3;
 a->frequency=16000000;
 avr_irq_t *pb0=avr_io_getirq(a,AVR_IOCTL_IOPORT_GETIRQ('B'),0);
 avr_irq_t *uart0=avr_io_getirq(a,AVR_IOCTL_UART_GETIRQ('0'),UART_IRQ_INPUT);
 if(!pb0 || !uart0)return 4;
 printf("model=%s frequency=%u PB0_IRQ=%s UART0_RX_IRQ=%s flash_end=%u ram_end=%u\n",a->mmcu,a->frequency,pb0->name,uart0->name,a->flashend,a->ramend);
 avr_terminate(a);
 return 0;
}
