#include "Motion.h"
#include "SerialProtocol.h"
#include <assert.h>
#include <stdint.h>
#include <stdio.h>
#include <limits.h>
#include <string>
#include <vector>

using namespace eq3;
struct Rig {
  Motion m;
  uint32_t ticks;
  uint8_t pins;
  uint64_t edges[2];
  uint32_t highAt[2], lastFall[2];
  uint32_t dirAt[2], enableAt[2];
  bool timingCheck;
  Rig(uint32_t start = 0) : ticks(start), pins(DisabledOutputs),
    edges{0,0}, highAt{0,0}, lastFall{0,0}, dirAt{0,0}, enableAt{0,0}, timingCheck(true) {
    m.begin(start); m.hello(); assert(m.arm() == Error::None);
    assert(m.enable(0, true) == Error::None);
    assert(m.enable(1, true) == Error::None);
  }
  void step(bool plan = true, bool heartbeat = true, bool foreground = true) {
    ++ticks;
    if (foreground) m.foreground();
    if (heartbeat && ticks % 1000 == 0) m.heartbeat();
    uint8_t next = m.tick(ticks);
    for (uint8_t i = 0; i != 2; ++i) {
      uint8_t mask = uint8_t(1 << (i ? DecStep : RaStep));
      uint8_t dir = uint8_t(1 << (i ? DecDir : RaDir));
      uint8_t en = uint8_t(1 << (i ? DecEnable : RaEnable));
      if ((pins & en) && !(next & en)) enableAt[i] = ticks;
      if ((pins & dir) != (next & dir)) {
        assert(!(next & mask));
        if (edges[i]) assert(uint32_t(ticks-highAt[i]) >= HighTicks);
        dirAt[i] = ticks;
      }
      if ((next & mask) && !(pins & mask)) {
        assert(m.armed() && m.fault()==Error::None);
        assert(m.view(i).mode!=Mode::Idle);
        assert(!(next & (1 << (i ? DecEnable : RaEnable))));
        if (timingCheck && edges[i]) assert(uint32_t(ticks-lastFall[i]) >= LowTicks);
        assert(uint32_t(ticks-enableAt[i]) >= EnableTicks);
        if (dirAt[i]) assert(uint32_t(ticks-dirAt[i]) >= DirectionTicks);
        ++edges[i]; highAt[i] = ticks;
      }
      if (!(next & mask) && (pins & mask)) {
        if (timingCheck) assert(uint32_t(ticks-highAt[i]) >= HighTicks);
        lastFall[i] = ticks;
      }
    }
    pins = next;
    if (plan) m.control();
  }
  void run(uint32_t count) { while (count--) step(); }
  void finish(uint8_t axis, uint32_t maxTicks = 5000000) {
    while (m.view(axis).moveResult == Result::Running && maxTicks--) step();
    assert(m.view(axis).moveResult == Result::Done);
    assert(m.fault() == Error::None);
  }
};
std::string drain(SerialProtocol &p) {
  std::string out;
  while (p.txReady()) { out += p.txPeek(); p.txConsume(); }
  return out;
}
std::string send(SerialProtocol &p, const char *s) {
  for (; *s; ++s) p.feed(*s);
  p.feed('\n'); return drain(p);
}
void motionTests() {
  { Rig r; r.run(100); r.m.disarm();
    assert(r.m.arm()==Error::None); assert(r.m.enable(0,true)==Error::None);
    assert(r.m.pulse(0,1000,1,1)==Error::NotReady);
    for(unsigned n=0;n<EnableTicks;++n) {assert(r.m.pulse(0,1000,1,1)==Error::NotReady);r.step();}
    assert(r.m.pulse(0,1000,1,1)==Error::None);
  }
  { Motion m; assert(!m.armed()); assert(m.outputs() == 36);
    assert(m.rate(0, 1000) == Error::NotArmed); }
  { Rig r;
    for (uint8_t a=0;a!=2;++a) {
      AxisView before=r.m.view(a);
      assert(r.m.move(a,0,100000,false,1+a)==Error::None);
      AxisView after=r.m.view(a);
      assert(after.base==before.base && after.rate==before.rate && after.enabled==before.enabled);
      assert(after.mode==Mode::Idle && after.moveResult==Result::Done);
      assert(r.m.move(a,after.position,100000,true,3+a)==Error::None);
    }
    r.run(100000);assert(!r.edges[0]&&!r.edges[1]&&r.m.fault()==Error::None);
  }
  { Rig r; assert(r.m.move(0,100,625000,false,1)==Error::None);
    assert(r.m.move(1,-80,312500,false,2)==Error::None);
    r.finish(0); r.finish(1);
    assert(r.edges[0]==100 && r.edges[1]==80);
    assert(r.m.view(0).position==100 && r.m.view(1).position==-80);
    assert(r.m.move(0,0,625000,true,3)==Error::None); r.finish(0);
    assert(r.edges[0]==200 && r.m.view(0).position==0); }
  { Rig r; r.m.rate(0,139046); r.run(100000);
    auto before=r.edges[0]; r.run(10000000UL / TickUs);
    assert(r.edges[0]-before==1390 || r.edges[0]-before==1391);
    assert(r.m.pulse(0,69523,500,10)==Error::None);
    r.run(1000); assert(r.m.view(0).rate==208569);
    assert(r.m.rate(0,100000)==Error::None);
    r.run(16000); assert(r.m.view(0).correction==0);
    assert(r.m.view(0).rate==100000);
    r.m.stop(0); auto count=r.edges[0]; r.run(100);
    assert(r.edges[0]==count && r.m.view(0).enabled);
    r.m.fail(Error::Estop); r.run(5);
    assert((r.pins&36)==36 && !r.m.armed());
    assert(r.m.clearFault()==Error::None); assert(r.m.arm()==Error::None); }
  { Rig r(UINT32_MAX-1000); r.m.rate(0,139046); r.run(10000);
    assert(r.m.fault()==Error::None && r.edges[0]);
    assert(r.m.pulse(1,-100000,100,4)==Error::None); r.run(4000);
    assert(r.m.view(1).pulseResult==Result::Done); }
  { Rig r; r.m.rate(0,625000); r.run(100000);
    for(uint32_t i=0;i<32000;++i) r.step(true,false);
    assert(r.m.fault()==Error::LinkLost && !r.m.armed() && !r.m.linked());
    assert((r.pins&36)==36); r.m.hello();
    assert(r.m.arm()==Error::Fault); assert(r.m.clearFault()==Error::None); }
  { Rig r; r.m.rate(0,10000);
    for(uint32_t i=0;i<4000;++i) r.step(true,true,false);
    assert(r.m.fault()==Error::Foreground); }
  { Rig r; r.m.stopAll(); r.m.disarm();
    assert(r.m.zero(0,INT64_MAX)==Error::None); r.m.arm(); r.m.enable(0,true);
    assert(r.m.move(0,1,1000,false,2)==Error::Overflow);
    assert(r.m.rate(0,100000)==Error::None); r.run(50000);
    assert(r.m.fault()==Error::Overflow); }
  { Rig r; r.m.disarm(); assert(r.m.setLimits(0,true,-3,3)==Error::None);
    r.m.arm(); r.m.enable(0,true); assert(r.m.rate(0,100000)==Error::None);
    r.run(100000); assert(r.m.view(0).position==3 && r.m.fault()==Error::Limit); }
}
void protocolTests() {
  Motion m; SerialProtocol p(m); auto banner=drain(p);
  assert(banner=="EVENT 0 0 BOOT EQ3Controller proto=1 fw=1.3.0\n");
  assert(send(p,"55 1 HELLO 1")=="ACK 55 1\nDONE 55 1 HELLO proto=1 fw=1.3.0\n");
  assert(send(p,"55 2 INFO").find("INFO proto=1 fw=1.3.0 board=MEGA2560")!=std::string::npos);
  assert(send(p,"55 3 STATUS RA").find("pos=0 base=0 corr=0 rate=0")!=std::string::npos);
  assert(send(p,"55 4 ARM").find("DONE")!=std::string::npos);
  send(p,"55 5 ENABLE RA");
  assert(send(p,"55 6 MOVE RA 100 100000").find("RUNNING")!=std::string::npos);
  assert(send(p,"55 6 MOVE RA 100 100000").find("RUNNING")!=std::string::npos);
  assert(send(p,"55 6 MOVE RA 101 100000").find("ID_CONFLICT")!=std::string::npos);
  assert(send(p,"55 7 MOVE RA 100 100000").find("BUSY")!=std::string::npos);
  for(uint32_t t=1;t<100000;++t){m.foreground(); if(t%1000==0)m.heartbeat();m.tick(t);m.control();p.poll();drain(p);}
  assert(m.view(0).position==100);
  assert(send(p,"55 6 MOVE RA 100 100000").find("DONE 55 6")!=std::string::npos);
  send(p,"55 8 INFO");send(p,"55 9 INFO");send(p,"55 10 INFO");send(p,"55 11 INFO");
  assert(send(p,"55 6 MOVE RA 100 100000").find("STALE")!=std::string::npos);
  assert(send(p,"55 12 RATE RA 2147483648").find("RANGE")!=std::string::npos);
  assert(send(p,"55 13 ZERO RA 9223372036854775808").find("RANGE")!=std::string::npos);
  assert(send(p,"55 14 ESTOP").find("DONE")!=std::string::npos);
  assert(!m.armed() && m.linked());
  send(p,"55 15 FAULT CLEAR"); assert(m.fault()==Error::None);
  assert(send(p,"55 16 STATUS").find("armed=0")!=std::string::npos);
  send(p,"55 17 INFO");
  for(int i=0;i<100;++i) p.feed('x');
  p.feed('\n');drain(p);p.poll();drain(p);
  assert(m.fault()==Error::RxOverflow);
}
void regressionTests() {
  // Historical loaded 90-degree command counts, now with actual acceleration.
  Rig r;
  assert(r.m.move(0,2995200,625000,false,1)==Error::None);
  assert(r.m.move(1,1497600,312500,false,2)==Error::None);
  uint32_t budget=50000000;
  while (budget--) {
    r.step();
    if ((r.ticks & 1023)==0 && r.m.view(0).moveResult==Result::Done &&
        r.m.view(1).moveResult==Result::Done) break;
  }
  assert(budget && r.m.fault()==Error::None);
  assert(r.edges[0]==2995200 && r.edges[1]==1497600);
  assert(r.m.view(0).position==2995200 && r.m.view(1).position==1497600);
  printf("historical loaded counters: RA=%llu DEC=%llu ticks=%u PASS\n",
         (unsigned long long)r.edges[0],(unsigned long long)r.edges[1],r.ticks);
  assert(r.m.move(0,-2995200,625000,false,3)==Error::None);
  assert(r.m.move(1,-1497600,312500,false,4)==Error::None);
  budget=50000000;
  while (budget--) {
    r.step();
    if ((r.ticks & 1023)==0 && r.m.view(0).moveResult==Result::Done &&
        r.m.view(1).moveResult==Result::Done) break;
  }
  assert(budget && r.m.fault()==Error::None);
  assert(r.edges[0]==5990400 && r.edges[1]==2995200);
  assert(r.m.view(0).position==0 && r.m.view(1).position==0);
  puts("historical loaded reverse: 8985600 real emitted edges, return to zero PASS");

  Rig independent;
  assert(independent.m.move(0,166400,139046,false,1)==Error::None);
  const int32_t deltas[4]={66560,-33280,66560,33280};
  uint8_t stage=0;
  assert(independent.m.move(1,deltas[stage++],312500,false,2)==Error::None);
  budget=12000000;
  while (budget--) {
    independent.step();
    if ((independent.ticks & 31)==0) {
      if (stage<4 && independent.m.view(1).moveResult==Result::Done) {
        assert(independent.m.move(1,deltas[stage],312500,false,2+stage)==Error::None);
        ++stage;
      }
      if(stage==4 && independent.m.view(0).moveResult==Result::Done &&
          independent.m.view(1).moveResult==Result::Done) break;
    }
  }
  assert(budget && independent.m.fault()==Error::None);
  assert(independent.edges[0]==166400 && independent.edges[1]==199680);
  assert(independent.m.view(1).position==133120);
  puts("historical independent fractional RA+four DEC segments/reversals PASS");

  // Fractional period through a synthetic micros() wrap (clock remains uint32 ticks).
  for (uint8_t wrap=0;wrap!=4;++wrap) {
    Rig w(UINT32_MAX-1000);
    w.run(100);
    assert(w.m.pulse(0,139046,1000,1)==Error::None);
    w.run(1000000UL/TickUs+10);
    assert(w.m.view(0).pulseResult==Result::Done && w.m.fault()==Error::None);
    assert(w.edges[0]>=138 && w.edges[0]<=140);
  }
}
void rampAndPhaseTests() {
  { Rig r;r.m.rate(0,100000);
    for(uint32_t t=0;t<200;++t) r.step(false);
    r.m.control();
    // One 25.6-ms update at 250 Hz/s, not one nominal1.024-ms update.
    assert(r.m.view(0).rate==6400);
    for(uint32_t t=0;t<200;++t) r.step(false);
    r.m.control();assert(r.m.view(0).rate==12800);
  }
  { Rig r; r.m.rate(0,500000); r.m.rate(1,250000); r.run(30000);
    int32_t previous=r.m.view(0).rate;
    assert(previous==500000);
    assert(r.m.rate(0,-500000)==Error::None);
    bool reachedZero=false, negative=false;
    for (uint32_t t=0;t<50000;++t) {
      r.step();
      int32_t rate=r.m.view(0).rate;
      if (!rate) reachedZero=true;
      if(rate<0) { assert(reachedZero); negative=true; }
      assert(rate>=-500000 && rate<=500000);
    }
    assert(negative && r.m.view(0).rate==-500000 && r.m.fault()==Error::None);
    auto decBefore=r.edges[1];r.m.stop(0);r.run(1000000UL/TickUs);
    assert(r.edges[1]-decBefore>=249 && r.edges[1]-decBefore<=251);
  }
  { Rig r; r.m.rate(0,139046); r.run(30000);
    uint64_t initial=r.edges[0], integral=0;
    for(uint32_t k=0;k<20000;++k) {
      if(k%2000==0) assert(r.m.pulse(0,69523,100,10+k)==Error::None);
      if(k%2000==10) assert(r.m.pulse(0,-69523,100,11+k)==Error::Busy);
      int32_t rate=r.m.view(0).rate;
      r.step();
      integral += uint64_t(rate)*TickUs;
    }
    uint64_t actual=r.edges[0]-initial, ideal=integral/PhaseOne;
    assert(actual+2>=ideal && actual<=ideal+2); // unknown initial phase + expiry tick
    assert(r.m.fault()==Error::None);
  }
  { Rig r; r.m.disarm(); r.m.zero(0,INT64_MIN); r.m.arm();r.m.enable(0,true);
    assert(r.m.move(0,-1,1000,false,1)==Error::Overflow);
    r.m.rate(0,-100000);r.run(30000);assert(r.m.fault()==Error::Overflow); }
  { Rig r; r.m.disarm(); assert(r.m.setMaxRate(0,HardwareRateCeiling)==Error::None);
    r.m.arm(); r.m.enable(0,true); r.m.rate(0,int32_t(HardwareRateCeiling));
    r.run(100000);assert(r.m.fault()==Error::None && r.edges[0]>10000); }
}
void protocolBoundaryTests() {
  Motion m; SerialProtocol p(m);drain(p);
  send(p,"4294967295 1 HELLO 1");
  assert(send(p,"4294967295 2 ZERO RA -9223372036854775808").find("DONE")!=std::string::npos);
  auto line=send(p,"4294967295 3 STATUS RA");
  assert(line.find("pos=-9223372036854775808")!=std::string::npos);
  assert(line.size()<=TxBytes && m.fault()==Error::None);
  assert(send(p,"4294967295 4 ZERO RA 9223372036854775807").find("DONE")!=std::string::npos);
  assert(send(p,"4294967295 5 MOVE HEATER 1 1").find("UNSUPPORTED")!=std::string::npos);
  assert(send(p,"4294967295 6 CONFIG SET HEARTBEAT 10000").find("DONE")!=std::string::npos);
  send(p,"4294967295 7 ARM");send(p,"4294967295 8 ENABLE RA");
  assert(send(p,"4294967295 9 MOVE_TO RA -9223372036854775808 625000").find("RUNNING")!=std::string::npos);
  line=send(p,"4294967295 10 STATUS RA");
  assert(line.size()<=TxBytes && m.fault()==Error::None);
  assert(line.find("left=18446744073709551615")!=std::string::npos);
  line=send(p,"4294967295 4294967295 STATUS RA");
  assert(line.size()<=TxBytes && m.fault()==Error::None);
  assert(line.find("left=18446744073709551615")!=std::string::npos);
  // Replacing a session cancels the previous finite operation explicitly.
  line=send(p,"99 1 HELLO 1");
  assert(line.find("CANCELLED 4294967295 9")!=std::string::npos);
  assert(line.find("DONE 99 1 HELLO")!=std::string::npos && !m.armed());
  assert(m.heartbeatMs()==10000); // session changes retain RAM config
  // Reusing a numeric ID in a new session must not match an old axis ledger.
  send(p,"99 2 ARM"); send(p,"99 3 ENABLE DEC");
  for(uint32_t t=1;t<=32;++t){m.foreground();m.tick(t);m.control();}
  assert(send(p,"99 9 PULSE DEC 100000 500").find("RUNNING")!=std::string::npos);
  std::string observed;
  for(uint32_t t=33;t<133;++t) {
    m.foreground();m.tick(t);m.control();p.poll();observed+=drain(p);
  }
  assert(observed.find("CANCELLED 99 9")==std::string::npos);
  assert(m.view(1).pulseResult==Result::Running);
  m.begin();assert(m.heartbeatMs()==1000 && m.view(0).position==0);

  Motion flood; SerialProtocol f(flood);drain(f);
  send(f,"77 1 HELLO 1");send(f,"77 2 ARM");send(f,"77 3 ENABLE RA");
  send(f,"77 4 MOVE RA 100 100000");
  const char *busy="77 5 INFO\n";for(;*busy;++busy)f.feed(*busy); // leave TX undrained
  const char *estop="77 6 ESTOP\n";for(;*estop;++estop)f.feed(*estop);
  assert(!flood.armed() && flood.fault()==Error::Estop);
  for(uint32_t k=1;k<20;++k){flood.tick(k);flood.foreground();f.poll();drain(f);}
  assert((flood.outputs()&36)==36);
}
void asyncTransportTests() {
  Motion m; SerialProtocol p(m);drain(p);
  send(p,"70 1 HELLO 1");
  send(p,"70 2 CONFIG SET TELEMETRY 250");
  for(uint32_t t=1;t<=2000;++t){m.foreground();m.tick(t);m.control();}
  p.poll(); assert(p.txReady());
  for(uint8_t i=0;i<10;++i)p.txConsume(); // partially transmitted optional frame
  const char *ping="70 3 PING\n";for(;*ping;++ping)p.feed(*ping);
  assert(m.fault()==Error::None);
  drain(p);p.poll();assert(drain(p).find("PONG")!=std::string::npos);
  assert(m.fault()==Error::None);
  send(p,"70 4 CONFIG SET TELEMETRY 0");send(p,"70 5 ARM");send(p,"70 6 ENABLE RA");
  send(p,"70 7 MOVE RA 1 100000");
  uint32_t t=2001;
  for(;t<5000 && m.view(0).moveResult!=Result::Done;++t) {
    m.foreground();m.tick(t);m.control();
  }
  assert(m.view(0).moveResult==Result::Done);
  p.poll();assert(p.txReady()); // asynchronous DONE overlaps a valid new request
  ping="70 8 PING\n";for(;*ping;++ping)p.feed(*ping);
  assert(m.fault()==Error::None);
  assert(drain(p).find("DONE 70 7")!=std::string::npos);
  p.poll();assert(drain(p).find("PONG")!=std::string::npos);
  // STOP applies before an in-flight asynchronous telemetry frame is drained.
  send(p,"70 9 RATE RA 100000");
  send(p,"70 10 CONFIG SET TELEMETRY 250");
  for(uint32_t k=0;k<2000;++k){m.foreground();m.tick(++t);m.control();}
  p.poll(); assert(p.txReady());
  const char *stop="70 11 STOP  RA  \n";for(;*stop;++stop)p.feed(*stop);
  assert(m.view(0).base==0 && m.view(0).rate==0 && m.view(0).enabled);
  drain(p);p.poll();assert(drain(p).find("DONE 70 11")!=std::string::npos);
}
void randomizedStateTests() {
  Rig r;
  uint32_t random=0x613ba12d, request=1;
  for(uint32_t t=0;t<200000;++t) {
    random^=random<<13;random^=random>>17;random^=random<<5;
    if(t%8192==0) {
      r.m.hello();r.m.clearFault();r.m.arm();
      r.m.enable(0,true);r.m.enable(1,true);
      r.m.rate(0,100000);r.m.rate(1,-50000);
    }
    if((t&15)==0 && t%8192>=512) {
      uint8_t a=uint8_t(random&1);
      switch((random>>1)%15) {
        case 0:r.m.stop(a);break;
        case 1:r.m.rate(a,int32_t(random%200001)-100000);break;
        case 2:r.m.move(a,int64_t(random%41)-20,100000,false,request++);break;
        case 3:r.m.move(a,r.m.view(a).position,100000,true,request++);break;
        case 4:r.m.pulse(a,int32_t(random%100001)-50000,1+random%50,request++);break;
        case 5:r.m.disarm();break;
        case 6:r.m.fail(Error::Estop);break;
        case 7:r.m.hello();break;
        case 8:r.m.clearFault();break;
        case 9:r.m.arm();break;
        case 10:r.m.enable(a,true);break;
        case 11:r.m.enable(a,false);break;
        case 12:r.m.zero(a,int64_t(random%101)-50);break;
        case 13:r.m.setAcceleration(a,1+random%MaxAcceleration);break;
        case 14:r.m.stopAll();break;
      }
    }
    r.step(); // every rising edge asserts non-IDLE/armed/enabled/fault-free
  }
  assert((r.edges[0]+r.edges[1])>0);
  puts("randomized 200000 FSM/tick steps: no idle/disarmed/fault rising edge PASS");
}
void sessionAliasTests() {
  for(uint8_t kind=0;kind!=2;++kind) {
    Motion m;SerialProtocol p(m);drain(p);
    send(p,"1 1 HELLO 1");send(p,"1 2 ARM");
    uint32_t t=0;
    send(p,!kind?"1 3 ENABLE DEC":"1 3 ENABLE RA");
    while(t<32){m.foreground();m.tick(++t);m.control();}
    if(!kind) send(p,"1 7 MOVE DEC 1000 100000");
    else send(p,"1 7 PULSE RA 100000 3000");
    for(;t<5000;) {m.foreground();if(t%1000==0)m.heartbeat();m.tick(++t);m.control();p.poll();drain(p);}
    auto oldPosition=m.view(kind?0:1).position;
    assert(oldPosition!=0);
    auto reply=send(p,"2 1 HELLO 1");
    assert(reply.find("CANCELLED 1 7")!=std::string::npos);
    assert(m.view(kind?0:1).position==oldPosition);
    send(p,"2 2 ARM");
    send(p,!kind?"2 3 ENABLE RA":"2 3 ENABLE DEC");
    for(uint32_t k=0;k<32;++k){m.foreground();m.tick(++t);m.control();}
    if(!kind) send(p,"2 7 PULSE RA 100000 3000");
    else send(p,"2 7 MOVE DEC 1000 100000");
    std::string observed;
    for(uint32_t k=0;k<1000;++k) {
      m.foreground();if(t%1000==0)m.heartbeat();m.tick(++t);m.control();p.poll();observed+=drain(p);
    }
    assert(observed.find("CANCELLED 2 7")==std::string::npos);
    assert(observed.find("DONE 2 7")==std::string::npos);
    assert((!kind?m.view(0).pulseResult:m.view(1).moveResult)==Result::Running);
  }
  puts("session generation aliases and preserved conditional positions PASS");
}
void maximumFrameTests() {
  Motion m;SerialProtocol p(m);drain(p);send(p,"4294967295 1 HELLO 1");
  m.setMaxRate(0,HardwareRateCeiling);m.setAcceleration(0,MaxAcceleration);
  m.zero(0,INT64_MIN);m.arm();m.enable(0,true);
  m.move(0,INT64_MAX,HardwareRateCeiling,true,100);
  m.stop(0);m.rate(0,-int32_t(HardwareRateCeiling));
  for(uint32_t t=1;t<=16;++t){m.foreground();m.tick(t);}
  m.pulse(0,int32_t(HardwareRateCeiling*2),60000,101);
  m.control();
  auto line=send(p,"4294967295 4294967295 STATUS RA");
  assert(m.fault()==Error::None && line.size()<=TxBytes);
  assert(line.find("target=9223372036854775807")!=std::string::npos);
  assert(line.find("corr=3194888")!=std::string::npos);
}
void shortPulseTests() {
  Rig r;
  assert(r.m.pulse(1,-100000,1,1)==Error::NotReady);
  r.run(100);
  uint64_t before=r.edges[1];
  for(uint32_t k=0;k<1000;++k) {
    assert(r.m.pulse(1,-100000,1,k+2)==Error::None);
    for(uint8_t n=0;n<8;++n) r.step(false);
    assert(r.m.view(1).pulseResult==Result::Done);
    r.step(false);
  }
  // 1000 * eight128-us slots * 100 STEP/s, carrying every fractional remainder.
  assert(r.edges[1]-before==102);
  assert(r.m.view(1).correction==0 && r.m.view(1).rate==0);
  r.m.disarm();assert(r.m.setHeartbeat(100)==Error::Range);
  assert(r.m.setHeartbeat(500)==Error::None);
  puts("1000 one-ms pulses: 102 emitted edges with retained phase; readiness/HB limits PASS");
}
int main(){
  puts("Native Motion is the preserved DDS reference; physical OC backend is exercised by actual AVR ELF acceptance");
  motionTests();protocolTests();rampAndPhaseTests();protocolBoundaryTests();
  asyncTransportTests();sessionAliasTests();maximumFrameTests();shortPulseTests();randomizedStateTests();regressionTests();
  puts("native: motion, timing, phase, ramp, faults, wrap, protocol, dedup, overflow, history PASS");
}
