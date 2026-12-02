#include "BoardConfig.h"
#include <assert.h>
#include <stdint.h>
#include <stdio.h>
#include <string.h>
using namespace eq3;
int main(){
 assert(!strcmp(EQ3_BOARD_ID,"MEGA2560")&&!strcmp(EQ3_FW_VERSION,"1.2.1"));
 assert(MegaLogicHighPin==42);
 for(unsigned old=0;old<256;++old){uint8_t value=megaLogicHigh(old);assert(value&0x80);assert((value&0x7f)==(old&0x7f));}
 const uint8_t phases[]={0,4,12,8,24,16,144,128,132};
 for(unsigned m=0;m<64;++m)for(uint8_t f:phases)for(unsigned old=0;old<256;++old){
  uint8_t a=uint8_t((old&0xc0)|megaA(m));
  uint8_t c=uint8_t((old&0xf0)|megaC(f));
  // Independent destination mapping from official Mega variant pin table.
  for(unsigned bit=0;bit<6;++bit)assert(((a>>bit)&1)==((m>>bit)&1));
  assert((c&1)==((f>>2)&1));assert(((c>>1)&1)==((f>>3)&1));
  assert(((c>>2)&1)==((f>>4)&1));assert(((c>>3)&1)==((f>>7)&1));
  assert((a&0xc0)==(old&0xc0));assert((c&0xf0)==(old&0xf0));
 }
 puts("Mega1.2.1 D22..27=PA0..5,D37/36/35/34=PC0..3,64mount/9phase/256unrelated patterns PASS");
}
