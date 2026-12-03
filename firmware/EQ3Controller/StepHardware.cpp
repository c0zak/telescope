#include "StepHardware.h"
#ifdef EQ3_HARDWARE_STEP
#include "Motion.h"
#include <avr/io.h>
#include <avr/interrupt.h>

namespace eq3 {
namespace {
enum Stage : uint8_t { Idle, Rising, Falling, Draining };
struct Pulse { volatile Stage stage; uint16_t rise, clear; uint32_t fallTick; uint16_t fallPhase; bool hadFall; };
Pulse pulses[2];
Motion* owner;
constexpr uint16_t HighCounts=514; //257us: above the existing minimum256us
constexpr uint16_t LowCounts=512;
constexpr uint16_t RewriteGuard=48; //24us; late branch extends HIGH safely

template<uint8_t I> struct Timer;
#define EQ3_TIMER(N,I,PORT,PIN,BIT) \
template<> struct Timer<I> { \
 static volatile uint8_t& a(){return TCCR##N##A;} \
 static volatile uint8_t& b(){return TCCR##N##B;} \
 static volatile uint8_t& flags(){return TIFR##N;} \
 static volatile uint8_t& mask(){return TIMSK##N;} \
 static volatile uint16_t& count(){return TCNT##N;} \
 static volatile uint16_t& compare(){return OCR##N##B;} \
 static bool high(){return PIN&_BV(BIT);} \
 static void latch(bool high){if(high) PORT|=_BV(BIT);else PORT&=uint8_t(~_BV(BIT));} \
 static constexpr uint8_t Match=_BV(OCF##N##B), Irq=_BV(OCIE##N##B); \
 static constexpr uint8_t Set=_BV(COM##N##B1)|_BV(COM##N##B0), Clear=_BV(COM##N##B1); \
};
EQ3_TIMER(5,0,PORTL,PINL,4)
EQ3_TIMER(3,1,PORTE,PINE,4)
#undef EQ3_TIMER

template<uint8_t I> void fall() {
  typedef Timer<I> T;
  // Latch LOW before disconnecting OC, including a previously HIGH latch.
  T::b()=0; T::latch(false); T::a()=0; T::mask()=0;
  T::flags()=T::Match;
  Pulse& p=pulses[I]; p.stage=Idle;
  p.fallTick=owner->now(); p.fallPhase=TCNT1;
  // Timer1 is non-nested: its counter can reset while its ISR/now_ update is
  // pending. A reset between phase/flag reads rounds the stamp forward, never
  // backward; LOW is measured conservatively from this service-time stamp.
  if(TIFR1&_BV(OCF1A)) {++p.fallTick;p.fallPhase=TCNT1;}
  p.hadFall=true;
  owner->stepFallen(I);
}
template<uint8_t I> void rise() {
  typedef Timer<I> T;
  Pulse& p=pulses[I];
  const uint16_t current=T::count();
  uint16_t target=uint16_t(p.rise+HighCounts);
  // The pending SET flag can survive arbitrarily long. Never write an expired
  // CLEAR compare and wait a full wrap. Extend HIGH from now when late.
  if(uint16_t(current-p.rise)>=HighCounts-RewriteGuard) target=uint16_t(current+HighCounts);
  p.clear=target;
  T::latch(true); T::a()=0; T::compare()=target;
  T::flags()=T::Match; T::a()=T::Clear; p.stage=Falling;
  owner->stepRisen(I);
}
template<uint8_t I> bool frozenHigh() {
  // Stop the timer before sampling the physical pin. Three CPU cycles exceed
  // the input synchronizer delay: neither an old PIN nor TCNT==OCR is taken as
  // evidence that an output edge has happened. No forced compare is used.
  asm volatile("nop\n\tnop\n\tnop" ::: "memory");
  return Timer<I>::high();
}
template<uint8_t I> void reconcile() {
  typedef Timer<I> T;
  Pulse& p=pulses[I];
  if(p.stage==Idle || !(T::flags()&T::Match)) return;
  const uint8_t clock=T::b(); T::b()=0;
  const bool high=frozenHigh<I>();
  if(p.stage==Rising && high) rise<I>();
  else if((p.stage==Falling || p.stage==Draining) && !high) fall<I>();
  if(p.stage!=Idle) T::b()=clock;
}
template<uint8_t I> bool arm(uint16_t offset) {
  typedef Timer<I> T;
  Pulse& p=pulses[I];
  reconcile<I>();
  if(p.stage!=Idle) return false;
  const uint16_t phase=TCNT1;
  if(phase+RewriteGuard>=offset) return false;
  // Conservatively measure LOW from falling-ISR service, never before the
  // physical fall. Long idle waits use the wrapping32-bit Timer1 clock.
  const uint32_t time=owner->now();
  if(p.hadFall && p.fallTick==time+1) return false; // pending tick, not long idle
  const uint32_t since=time-p.fallTick;
  if(p.hadFall && since<4 && uint32_t(since*256UL+offset)<uint32_t(p.fallPhase)+LowCounts)
    return false;
  T::b()=0; T::latch(false); T::a()=0;
  T::compare()=offset; p.rise=offset;
  T::flags()=T::Match; p.stage=Rising; T::mask()=T::Irq;
  T::a()=T::Set;
  // Same prescaler as Timer1. Copy its phase immediately before clock start;
  // the few register-write cycles form a measured fixed lookahead skew.
  T::count()=TCNT1; T::b()=_BV(CS11);
  return true;
}
template<uint8_t I> void stop() {
  typedef Timer<I> T;
  Pulse& p=pulses[I];
  T::b()=0; // freeze before inspecting the synchronized physical OC level
  if(p.stage==Idle) return;
  const bool high=frozenHigh<I>();
  if(p.stage==Rising && high) rise<I>();
  if(!high) {
    if(p.stage!=Rising) {fall<I>();return;}
    T::latch(false); T::a()=0; T::mask()=0; T::flags()=T::Match;
    p.stage=Idle; owner->stepFallen(I); return;
  }
  // No future SET is armed. Keep the existing valid CLEAR deadline: STOP
  // must not add another full HIGH interval to an ordinary in-flight pulse.
  // A genuinely late/ambiguous deadline is extended, never left a full wrap
  // away. Only repeated CLEAR is possible while draining.
  const uint16_t current=T::count();
  if(uint16_t(p.clear-current)>HighCounts) {
    T::latch(true); T::a()=0; p.clear=uint16_t(current+HighCounts);
    T::compare()=p.clear; T::flags()=T::Match; T::a()=T::Clear;
  }
  p.stage=Draining; T::mask()=T::Irq; T::b()=_BV(CS11);
}
}
void stepBegin(Motion& motion) {
  owner=&motion;
  TCCR5A=TCCR5B=TIMSK5=0; TCCR3A=TCCR3B=TIMSK3=0;
  for(uint8_t i=0;i!=2;++i){pulses[i].stage=Idle;pulses[i].hadFall=false;}
}
bool stepArm(uint8_t axis,uint16_t offset){return axis ? arm<1>(offset) : arm<0>(offset);}
void stepStop(uint8_t axis){if(!owner)return;if(axis)stop<1>();else stop<0>();}
void stepReconcile(uint8_t axis){if(!owner)return;if(axis)reconcile<1>();else reconcile<0>();}
template<uint8_t I> void interrupt() {
  if(pulses[I].stage==Idle)return;
  const bool high=Timer<I>::high();
  if(pulses[I].stage==Rising && high) rise<I>();
  else if(pulses[I].stage!=Rising && !high) fall<I>();
  else owner->fail(Error::Timing); // ambiguous pin/flag: never synthesize an edge
}
void stepInterrupt(uint8_t axis){if(axis)interrupt<1>();else interrupt<0>();}
}
#endif
