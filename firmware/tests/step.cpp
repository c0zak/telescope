#include "StepHardware.h"
#include "Config.h"
#include <assert.h>
#include <stdint.h>
#include <stdio.h>
using namespace eq3;
int main() {
  uint32_t random=0x5EED1234;
  for(uint32_t n=0;n!=1000000;++n) {
    random=random*1664525UL+1013904223UL;
    const uint32_t increment=1+random%204472832UL;
    random=random*1664525UL+1013904223UL;
    const uint32_t remaining=1+random%increment;
    const uint16_t exact=uint16_t((uint64_t(remaining)*256+increment-1)/increment);
    assert(stepCrossing(remaining,increment)==exact);
  }
  const uint32_t rates[]={1,139046,312500,625000,HardwareRateCeiling};
  for(uint32_t rate:rates) {
    uint32_t phase=0;uint64_t count=0,last=0;
    const uint32_t ticks=rate==1 ? 7812500UL : 100000UL;
    for(uint32_t t=1;t<=ticks;++t) {
      const uint32_t increment=rate*TickUs, prior=phase;
      phase+=increment;
      if(phase>=PhaseOne) {
        phase-=PhaseOne;
        const uint64_t edge=uint64_t(t)*256+256+stepCrossing(PhaseOne-prior,increment);
        if(count) assert(edge-last>=1251); // ceiling period625.999us; ±0.5us rounding
        last=edge;++count;
      }
    }
    assert(count==uint64_t(ticks)*rate*TickUs/PhaseOne);
    if(rate==1) assert(count==1&&last==2000000512ULL); //1000s+256us lookahead
  }
  puts("STEP production crossing helper: 1million exact fractions, ceiling spacing, full1mHz mathematical period PASS (not AVR wall-time proof)");
}
