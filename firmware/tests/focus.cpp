#include "Motion.h"
#include "SerialProtocol.h"
#include <assert.h>
#include <stdint.h>
#include <stdio.h>
#include <limits.h>
#include <string>
using namespace eq3;
static const uint8_t sequence[8]={4,12,8,24,16,144,128,132};
struct FocusRig {
 Motion m; uint32_t t,energizedAt; uint64_t transitions,ra,dec; uint8_t priorB;
 FocusRig(uint32_t start=0):t(start),energizedAt(start),transitions(0),ra(0),dec(0),priorB(36){m.begin(start);m.hello();assert(m.arm()==Error::None);assert(m.enable(2,true)==Error::None);}
 void step(bool hb=true,bool fg=true) {
  AxisView before=m.view(2);bool was=m.focusEnergized();uint8_t index=m.focusPhase();
  ++t;if(hb&&t%1000==0)m.heartbeat();if(fg)m.foreground();uint8_t out=m.tick(t);
  if((out&1)&&!(priorB&1))++ra;
  if((out&8)&&!(priorB&8))++dec;
  priorB=out;
  AxisView after=m.view(2);bool energy=m.focusEnergized();uint8_t next=m.focusPhase();
  if(energy&&!was){energizedAt=t;assert(next==index);assert(after.position==before.position);}
  if(energy){assert(m.focusOutputs()==sequence[next]);}else assert(!m.focusOutputs());
  if(next!=index){
   assert(was&&energy&&m.armed()&&m.fault()==Error::None&&before.mode!=Mode::Idle);
   assert(uint32_t(t-energizedAt)>=(uint32_t(m.focusConfig().settleMs)*1000+TickUs-1)/TickUs);
   if(next==uint8_t((index+1)&7))assert(after.position==before.position+1);
   else {assert(next==uint8_t((index+7)&7));assert(after.position==before.position-1);}
   ++transitions;
  }else assert(after.position==before.position);
  m.control();
 }
 void run(uint32_t ticks){while(ticks--)step();}
 void finish(){uint32_t limit=100000;while(m.view(2).moveResult==Result::Running&&limit--)step();assert(m.view(2).moveResult==Result::Done);assert(m.fault()==Error::None);}
};
std::string drainF(SerialProtocol&p){std::string s;while(p.txReady()){s+=p.txPeek();p.txConsume();}return s;}
std::string wire(SerialProtocol&p,const std::string&s){for(char c:s)p.feed(c);p.feed('\n');return drainF(p);}
int main(){
 {FocusRig r;assert(!r.m.focusEnergized());r.run(10000);assert(!r.m.focusOutputs());
  assert(r.m.move(2,21,100000,false,1)==Error::Range);
  assert(r.m.move(2,0,100000,true,1)==Error::NotConfigured);
  assert(r.m.move(2,0,100000,false,1)==Error::None);r.run(10000);assert(!r.transitions&&!r.m.focusEnergized());
  assert(r.m.move(2,20,100000,false,2)==Error::None);r.finish();assert(r.transitions==20&&r.m.view(2).position==20);
  uint32_t done=r.t;r.run(3906);assert(r.transitions==20&&r.m.focusEnergized());r.run(2);assert(!r.m.focusEnergized());assert(r.m.view(2).enabled);assert(r.t-done>=3907);
  auto index=r.m.focusPhase();assert(r.m.move(2,-10,20000,false,3)==Error::None);r.step();assert(r.m.focusPhase()==index);assert(!r.m.focusReady());r.finish();assert(r.transitions==30&&r.m.view(2).position==10);
  assert(r.m.zero(2,1000)==Error::None&&r.m.focusReferenced());assert(r.m.move(2,1021,100000,true,4)==Error::Range);
  assert(r.m.move(2,1001,100000,true,5)==Error::None);r.finish();r.run(5000);assert(r.m.focusReferenced());assert(r.m.clearFocusReference()==Error::None);assert(r.m.move(2,1000,100000,true,6)==Error::NotConfigured);
 }
 {FocusRig r(UINT32_MAX-1000);assert(r.m.enable(0,true)==Error::None&&r.m.enable(1,true)==Error::None);
  assert(r.m.rate(0,139046)==Error::None&&r.m.rate(1,-100000)==Error::None);r.run(2000);
  assert(r.m.move(2,20,100000,false,3)==Error::None);
  assert(r.m.pulse(0,10000,500,4)==Error::None);assert(r.m.pulse(1,-10000,500,5)==Error::None);
  r.finish();assert(r.transitions==20&&r.ra>0&&r.dec>0);assert(r.m.view(0).base==139046&&r.m.view(1).base==-100000);
  auto ra=r.ra;r.m.stop(2);r.run(1000);assert(r.ra>ra);
  assert(r.m.rate(2,-100000)==Error::None);r.run(6000);assert(r.m.view(2).rate<0);r.m.stop(0);r.m.stop(1);auto steps=r.transitions;r.run(1000);assert(r.transitions>steps);
  r.m.fail(Error::Estop);assert(!r.m.focusOutputs()&&!r.m.focusEnergized());r.run(1000);assert(!r.m.view(2).enabled&&r.m.fault()==Error::Estop);
 }
 {FocusRig r;assert(r.m.zero(2,INT64_MAX)==Error::None);assert(r.m.move(2,1,100000,false,1)==Error::Overflow);
  assert(r.m.rate(2,100000)==Error::None);r.run(20000);assert(r.m.fault()==Error::Overflow&&!r.m.focusOutputs());
 }
 {FocusRig r;r.m.disarm();assert(r.m.setFocusConfig(0,1)==Error::None);assert(r.m.setFocusConfig(3,100)==Error::None);assert(r.m.setFocusConfig(2,0)==Error::Range);
  assert(r.m.arm()==Error::None&&r.m.enable(2,true)==Error::None);assert(r.m.move(2,100,100000,false,7)==Error::None);r.finish();r.run(10000);assert(r.transitions==100&&r.m.focusEnergized());r.m.enable(2,false);assert(!r.m.focusOutputs());
 }
 {FocusRig r;assert(r.m.zero(2,0)==Error::None);assert(r.m.rate(2,100000)==Error::None);r.run(3000);uint32_t max=10000;
  while(r.m.linked()&&max--)r.step(false,true);
  assert(r.m.fault()==Error::LinkLost&&!r.m.focusOutputs()&&!r.m.focusReferenced());
 }
 {Motion m;SerialProtocol p(m);drainF(p);wire(p,"9 1 HELLO 1");wire(p,"9 2 ARM");wire(p,"9 3 ENABLE FOCUS");assert(!m.focusOutputs());
  assert(wire(p,"9 4 CONFIG GET FOCUS").find("max_move=20")!=std::string::npos);
  assert(wire(p,"9 5 MOVE FOCUS 10 100000").find("RUNNING")!=std::string::npos);
  uint64_t count=0;uint8_t phase=0;
  for(uint32_t t=1;t<40000;++t){m.foreground();if(t%1000==0)m.heartbeat();m.tick(t);m.control();if(m.focusPhase()!=phase){++count;phase=m.focusPhase();}p.poll();drainF(p);}
  assert(count==10&&!m.focusEnergized());auto idx=m.focusPhase();assert(wire(p,"9 5 MOVE FOCUS 10 100000").find("DONE")!=std::string::npos);assert(!m.focusOutputs()&&m.focusPhase()==idx);
  wire(p,"9 6 STATUS FOCUS");assert(!m.focusOutputs());assert(wire(p,"9 7 ZERO FOCUS 0").find("DONE")!=std::string::npos);assert(m.focusReferenced());assert(wire(p,"9 8 REFERENCE FOCUS CLEAR").find("DONE")!=std::string::npos);assert(!m.focusReferenced());
 }
 {Motion m;SerialProtocol p(m);drainF(p);wire(p,"77 1 HELLO 1");wire(p,"77 2 ARM");wire(p,"77 3 ENABLE FOCUS");wire(p,"77 4 ENABLE RA");wire(p,"77 5 RATE RA 139046");wire(p,"77 6 RATE FOCUS 100000");
  for(uint32_t t=1;t<=8000;++t){m.foreground();if(t%1000==0)m.heartbeat();m.tick(t);m.control();p.poll();drainF(p);}
  auto pos=m.view(2).position;auto ra=m.view(0).position;
  for(char c:std::string("77 7 STATUS\n"))p.feed(c);
  assert(p.txReady());
  for(char c:std::string("77 8 STOP FOCUS\n"))p.feed(c);
  assert(m.view(2).mode==Mode::Idle&&m.view(2).rate==0&&m.view(0).base==139046);
  for(uint32_t t=8001;t<=9000;++t){m.foreground();if(t%1000==0)m.heartbeat();m.tick(t);m.control();}
  assert(m.view(2).position==pos&&m.view(0).position>ra);drainF(p);p.poll();assert(drainF(p).find("DONE 77 8")!=std::string::npos);
 }
 {Motion m;SerialProtocol p(m);drainF(p);wire(p,"4294967295 1 HELLO 1");wire(p,"4294967295 2 CONFIG SET MAX_MOVE FOCUS 4294967295");wire(p,"4294967295 3 CONFIG SET MAX_RATE FOCUS 1597444");wire(p,"4294967295 4 CONFIG SET ACCEL FOCUS 2000000");wire(p,"4294967295 5 ZERO FOCUS -9223372036854775808");wire(p,"4294967295 6 ARM");wire(p,"4294967295 7 ENABLE FOCUS");wire(p,"4294967295 8 MOVE FOCUS 4294967295 1597444");
  auto frame=wire(p,"4294967295 4294967295 STATUS FOCUS");assert(frame.size()<=TxBytes&&frame.find("left=4294967295")!=std::string::npos&&m.fault()==Error::None);
 }
 {FocusRig r;uint32_t rng=123,req=1;for(uint32_t n=0;n<100000;++n){rng=rng*1664525UL+1013904223UL;if(n%97==0){switch(rng%7){case 0:r.m.rate(2,int32_t(rng%200001)-100000);break;case 1:r.m.move(2,int64_t(rng%41)-20,100000,false,req++);break;case 2:r.m.stop(2);break;case 3:r.m.disarm();break;case 4:r.m.arm();r.m.enable(2,true);break;case 5:r.m.clearFocusReference();break;default:break;}}r.step();} }
 puts("FOCUS native: adjacent applied phases/exact finite/readiness/auto-off/hold/ref/maxfinite/wrap/mount-guide concurrency/dedup/fault/random100k PASS");
}
