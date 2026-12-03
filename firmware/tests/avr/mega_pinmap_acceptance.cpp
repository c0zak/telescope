// Actual compiled AVR ELF simulation only. This executable never opens hardware ports.
#include "../../EQ3Controller/Config.h"
#include <sim_avr.h>
#include <elf.h>
#include <sim_elf.h>
#include <sim_io.h>
#include <sim_irq.h>
#include <sim_interrupts.h>
#include <avr_ioport.h>
#include <avr_uart.h>
#include <avr_timer.h>
#include <sim_core.h>
#include <sim_cycle_timers.h>
#include <algorithm>
#include <array>
#include <deque>
#include <cstdint>
#include <filesystem>
#include <fstream>
#include <functional>
#include <map>
#include <sstream>
#include <cmath>
#include <iostream>
#include <stdexcept>
#include <string>
#include <vector>

#ifndef EQ3_TIMER_MODEL_SHA
#define EQ3_TIMER_MODEL_SHA "stock"
#endif
#ifndef EQ3_IOPORT_MODEL_SHA
#define EQ3_IOPORT_MODEL_SHA "stock"
#endif
namespace fs=std::filesystem;
static void check(bool value,const std::string& message){if(!value)throw std::runtime_error(message);}
struct Edge{uint64_t cycle;unsigned pin;bool high;};
struct Line{uint64_t cycle,start;bool raHighAtStart;std::string value;};
struct StopCall{uint64_t cycle;unsigned axis;bool stepHigh;};
struct IrqSample{uint64_t start,duration,entryLatency;};
struct Sim{
 bool baseline=false;
 struct FreezeSample{uint64_t cycle,expected,lastEdge;bool high;unsigned stage,flags,mode,pc;};std::vector<FreezeSample> stopFreezes;
 uint64_t stopWatchUntil=0;bool stopFreezeCaptured=false;

 uint32_t failPC=UINT32_MAX,pulsesAddress=UINT32_MAX;bool firstFailSeen=false;
 struct PcTrace{uint64_t cycle;uint32_t pc;bool interrupts,pending,Timer1;uint16_t sp;};std::deque<PcTrace> pcHistory;
 void firstFailProbe(){
  if(firstFailSeen||avr->pc!=failPC){return;}firstFailSeen=true;
  std::ofstream f(prefix+"-first-fail.txt");uint16_t sp=uint16_t(avr->data[0x5d])|(uint16_t(avr->data[0x5e])<<8);
  f<<"cycle="<<now()<<" PC="<<avr->pc<<" error_r22="<<unsigned(avr->data[22])<<" SP="<<sp<<" Timer1_running="<<irqActive<<" Timer1_start="<<irqStart<<" elapsed="<<(irqActive?now()-irqStart:0)<<"\n";
  f<<"stack_bytes_after_SP";for(unsigned i=1;i<=12;++i)f<<" "<<unsigned(avr->data[sp+i]);f<<"\n";
  for(unsigned a:{0x36U,0x38U,0x3aU,0x80U,0x81U,0x84U,0x85U,0x90U,0x91U,0x94U,0x95U,0x9aU,0x9bU,0x120U,0x121U,0x124U,0x125U,0x12aU,0x12bU,0x106U,0x10aU})f<<"reg["<<a<<"]="<<unsigned(avr->data[a])<<"\n";
  f<<"pins=";for(bool p:pins)f<<p;f<<"\npulses_address="<<pulsesAddress<<" bytes=";if(pulsesAddress<uint32_t(avr->ramend)-28)for(unsigned i=0;i<28;++i)f<<unsigned(avr->data[pulsesAddress+i])<<",";f<<"\nPC_history cycle byte_PC I OCF1A Timer1_running SP\n";for(auto q:pcHistory)f<<q.cycle<<" "<<q.pc<<" "<<q.interrupts<<" "<<q.pending<<" "<<q.Timer1<<" "<<q.sp<<"\n";
  std::cout<<"FIRST_FAIL cycle="<<now()<<" PC="<<avr->pc<<" error="<<unsigned(avr->data[22])<<" elapsed_Timer1="<<(irqActive?now()-irqStart:0)<<"\n";
 }
 static constexpr const char* currentPinNames[6]={"D45","D23","D24","D2","D26","D27"};
 struct OcHook{Sim*self;unsigned axis;};std::array<OcHook,2> ocHooks{};
 struct OcPhase{uint64_t cycle,phase,period;unsigned axis;bool high,pending;};std::vector<OcPhase> ocPhases;
 std::vector<Edge> ocEdges;std::array<bool,2> ocKnown{},ocHigh{};
 struct PinSample{uint64_t cycle;unsigned axis;bool irq,pad,latch;uint8_t controlA,controlB,flags;};
 std::vector<PinSample> pinSamples;uint8_t samplePending=0;
 struct ExtraIrq{Sim*self;unsigned vector;uint64_t start=0,count=0,total=0,max=0;bool running=false;};
 std::array<ExtraIrq,4> extraIrqs{};
 struct AllIrq{uint64_t start,duration;unsigned vector;};std::vector<AllIrq> allIrqs;
 uint8_t d42ExpectedLatch=0,d42ExpectedDDR=0;uint64_t d42CheckedInstructions=0;
 void seedUnused42(bool high,bool output=false){
  d42ExpectedLatch=high?0x80:0;d42ExpectedDDR=output?0x80:0;
  avr->data[0x10b]=uint8_t((avr->data[0x10b]&0x7f)|d42ExpectedLatch);
  avr->data[0x10a]=uint8_t((avr->data[0x10a]&0x7f)|d42ExpectedDDR);
  metrics[high?"D42_seed_HIGH_tested":"D42_seed_LOW_tested"]=1;
 }
 static void ocNotify(avr_irq_t*,uint32_t v,void*p){auto&h=*static_cast<OcHook*>(p);bool high=v&1;if(!h.self->ocKnown[h.axis]||h.self->ocHigh[h.axis]!=high){h.self->ocKnown[h.axis]=true;h.self->ocHigh[h.axis]=high;h.self->ocEdges.push_back({h.self->now(),h.axis?3U:0U,high});auto*t=h.self->timer('1');uint64_t period=t->tov_cycles;h.self->ocPhases.push_back({h.self->now(),period?(h.self->now()-t->tov_base)%period:0,period,h.axis,high,bool(h.self->avr->data[0x36]&2)});}}
 static void extraIrqNotify(avr_irq_t*,uint32_t v,void*p){auto&h=*static_cast<ExtraIrq*>(p);if(v){h.start=h.self->now();h.running=true;}else if(h.running){auto n=h.self->now()-h.start;h.running=false;++h.count;h.total+=n;h.max=std::max(h.max,n);h.self->allIrqs.push_back({h.start,n,h.vector});}}
 avr_timer_t* timer(char name){for(auto*p=avr->io_port;p;p=p->next)if(p->irq_ioctl_get==uint32_t(AVR_IOCTL_TIMER_GETIRQ(name)))return reinterpret_cast<avr_timer_t*>(p);throw std::runtime_error("timer model not found");}
 void samplePads(){for(unsigned a=0;a<2;++a)if(samplePending&(1U<<a)){char port=baseline?'A':a?'E':'L';unsigned bit=baseline?(a?3:0):4;avr_ioport_state_t state{};check(avr_ioctl(avr,AVR_IOCTL_IOPORT_GETSTATE(port),&state)==0,"physical pad state ioctl");bool pad=bool(state.pin&(1U<<bit));unsigned base=a?0x90:0x120;pinSamples.push_back({now(),a,pins[a?3:0],pad,bool(state.port&(1U<<bit)),avr->data[base],avr->data[base+1],avr->data[a?0x38:0x3a]});check(pad==pins[a?3:0],"model PIN read != observed physical GPIO IRQ");}samplePending=0;}

 std::vector<std::pair<uint64_t,uint8_t>> focusEdges;
 uint8_t focusMask=0;int lastFocus=-1;int64_t focusPosition=0;uint64_t focusTransitions=0,focusWake=0,focusMinReady=UINT64_MAX;bool focusInvalid=false;
 struct PortEvent {uint64_t cycle;char port;uint8_t value;};
 struct PortHook {Sim* self;char port;};std::array<PortHook,7> portHooks{};
 std::vector<PortEvent> portEvents;
 static void portNotify(avr_irq_t*,uint32_t value,void*p){auto& h=*static_cast<PortHook*>(p);h.self->portEvents.push_back({h.self->now(),h.port,uint8_t(value)});if(h.port=='C')h.self->sampleFocusMask(uint8_t(((value&7)<<2)|((value&8)<<4)));}
 static void uartIrqNotify(avr_irq_t*,uint32_t value,void*p){if(!value)static_cast<Sim*>(p)->sampleFocus();}
 void sampleFocus(){
  // Stable physical coil state after all masked port writes in one ISR.
  const uint8_t mask=uint8_t(((avr->data[0x28]&7)<<2)|((avr->data[0x28]&8)<<4));
  sampleFocusMask(mask);
 }
 void sampleFocusMask(uint8_t mask){
  if(mask==focusMask)return;
  focusEdges.push_back({now(),mask});
  if(mask){const uint8_t sequence[8]={4,12,8,24,16,144,128,132};int index=-1;for(int i=0;i<8;++i)if(sequence[i]==mask)index=i;
   if(index<0)focusInvalid=true;
   if(!focusMask){focusWake=now();if(lastFocus>=0&&lastFocus!=index)focusInvalid=true;}
   else if(index>=0&&lastFocus>=0){int delta=(index-lastFocus+8)%8;if(delta==1)++focusPosition;else if(delta==7)--focusPosition;else focusInvalid=true;++focusTransitions;focusMinReady=std::min(focusMinReady,now()-focusWake);}
   lastFocus=index;
  }
  focusMask=mask;
 }
 uint32_t startupHook=UINT32_MAX,copyDataPC=UINT32_MAX,bssPC=UINT32_MAX,ctorsPC=UINT32_MAX;

 avr_t* avr=nullptr;elf_firmware_t fw{};avr_irq_t* input=nullptr;
 struct Hook{Sim* self;unsigned pin;};std::array<Hook,6> hooks{};
 std::array<bool,6> pins{};std::array<bool,6> known{};
 std::vector<Edge> edges;std::vector<Line> lines;std::vector<std::pair<uint64_t,std::string>> transmissions;std::vector<StopCall> stopCalls;uint32_t stopAddress=UINT32_MAX;std::vector<IrqSample> irqSamples;std::map<std::string,double> metrics;std::string partial;std::string prefix;
 uint64_t partialStart=0,pendingCycle=0;bool partialRaHigh=false,trackStack=false;uint16_t minSP=UINT16_MAX;int64_t signedPosition[2]={0,0};
 uint64_t irqStart=0,irqCount=0,irqTotal=0,irqMax=0,irqMin=UINT64_MAX;bool irqActive=false;
 uint32_t sid=12345,rid=0;uint64_t lastLF=0;unsigned udrAccesses=0,bootstrapCount=0,udreSet=0,udreClear=0;bool udreKnown=false,udreState=false;
 explicit Sim(const std::string& elf,const std::string& out,bool old=false):baseline(old),prefix(out){
  fs::path op(out);if(op.has_parent_path())fs::create_directories(op.parent_path());
  std::cout<<"MODEL timer="<<EQ3_TIMER_MODEL_SHA<<" ioport="<<EQ3_IOPORT_MODEL_SHA<<" baseline="<<baseline<<"\n";
  check(elf_read_firmware(elf.c_str(),&fw)==0,"ELF load failed");
  {std::ifstream file(elf,std::ios::binary);Elf32_Ehdr header{};file.read(reinterpret_cast<char*>(&header),sizeof header);check(file.good()&&header.e_machine==EM_AVR&&(header.e_flags&0x7f)==6,"ELF is not the AVR6 Mega2560 architecture");}
  avr=avr_make_mcu_by_name("atmega2560");check(avr,"missing ATmega2560 model");
  check(avr_init(avr)==0,"avr_init failed");avr->frequency=16000000;avr->run_cycle_limit=1;avr->run_cycle_count=1;
  avr_load_firmware(avr,&fw);avr->frequency=16000000;
  check(avr->address_size==3&&avr->ramend==0x21ff&&avr->ioend+1==0x200&&avr->flashend==0x3ffff,"incorrect Mega2560 model memory/address geometry");minSP=avr->ramend;
  metrics["MCU_address_bytes"]=avr->address_size;metrics["MCU_SRAM_START"]=avr->ioend+1;metrics["MCU_RAMEND"]=avr->ramend;metrics["MCU_FLASHEND"]=avr->flashend;metrics["Timer1_vector"]=17;metrics["UART0_RX_vector"]=25;
  for(uint32_t i=0;i<fw.symbolcount;++i){std::string name=fw.symbol[i]->symbol;uint32_t addr=fw.symbol[i]->addr;
   if(name=="_ZN3eq36Motion4stopEh")stopAddress=addr;
   if(name=="_ZN3eq36Motion4failENS_5ErrorE")failPC=addr;
   if(name=="_ZN3eq312_GLOBAL__N_16pulsesE")pulsesAddress=addr&0xffff;
   if(name=="_Z19eq3EarlyLogicalHighv")startupHook=addr;
   if(name=="__do_copy_data")copyDataPC=addr;
   if(name=="__do_clear_bss")bssPC=addr;
   if(name=="__do_global_ctors")ctorsPC=addr;
  }
  check(copyDataPC<bssPC&&bssPC<ctorsPC,"CRT data/BSS/constructor ordering mismatch");
  if(!baseline)check(startupHook==UINT32_MAX,"removed D42 init3 hook still present");
  metrics["custom_D42_init3_hook_present"]=startupHook!=UINT32_MAX;metrics["copy_data_PC"]=copyDataPC;metrics["clear_bss_PC"]=bssPC;metrics["global_ctors_PC"]=ctorsPC;

  uint32_t flags=0;avr_ioctl(avr,AVR_IOCTL_UART_SET_FLAGS('0'),&flags);
  const char ports[6]={baseline?'A':'L','A','A',baseline?'A':'E','A','A'};const uint8_t bits[6]={uint8_t(baseline?0:4),1,2,uint8_t(baseline?3:4),4,5};
  for(unsigned i=0;i<6;++i){hooks[i]={this,i};auto* irq=avr_io_getirq(avr,AVR_IOCTL_IOPORT_GETIRQ(ports[i]),bits[i]);check(irq,"Mega physical pin IRQ missing");avr_irq_register_notify(irq,pinNotify,&hooks[i]);}
  for(unsigned a=0;a<2;++a){ocHooks[a]={this,a};auto*q=avr_io_getirq(avr,AVR_IOCTL_TIMER_GETIRQ(a?'3':'5'),TIMER_IRQ_OUT_COMP+AVR_TIMER_COMPB);check(q,"hardware OC IRQ missing");avr_irq_register_notify(q,ocNotify,&ocHooks[a]);}
  const unsigned vectors[4]={23,25,33,48};for(unsigned i=0;i<4;++i){extraIrqs[i].self=this;extraIrqs[i].vector=vectors[i];auto*q=avr_get_interrupt_irq(avr,vectors[i]);check(q,"ISR vector missing");avr_irq_register_notify(q+AVR_INT_IRQ_RUNNING,extraIrqNotify,&extraIrqs[i]);}
  const char names[7]={'A','C','B','H','E','G','L'};
  for(unsigned i=0;i<7;++i){portHooks[i]={this,names[i]};avr_irq_register_notify(avr_io_getirq(avr,AVR_IOCTL_IOPORT_GETIRQ(names[i]),IOPORT_IRQ_REG_PORT),portNotify,&portHooks[i]);}
  avr_irq_register_notify(avr_get_interrupt_irq(avr,25)+AVR_INT_IRQ_RUNNING,uartIrqNotify,this);
  auto* output=avr_io_getirq(avr,AVR_IOCTL_UART_GETIRQ('0'),UART_IRQ_OUTPUT);
  avr_irq_register_notify(avr_iomem_getirq(avr,0xC6,"UDR0-observe",AVR_IOMEM_IRQ_ALL),udrNotify,this);
  avr_irq_register_notify(avr_iomem_getirq(avr,0xC0,"UDRE0-observe",5),udreNotify,this);
  input=avr_io_getirq(avr,AVR_IOCTL_UART_GETIRQ('0'),UART_IRQ_INPUT);check(input&&output,"UART0 IRQ missing");avr_irq_register_notify(output,uartNotify,this);
  auto* timer=avr_get_interrupt_irq(avr,17);check(timer,"Timer1 COMPA IRQ missing");avr_irq_register_notify(timer+AVR_INT_IRQ_RUNNING,timerNotify,this);avr_irq_register_notify(timer+AVR_INT_IRQ_PENDING,pendingNotify,this);
 }
 ~Sim(){dump();if(avr){avr_terminate(avr);}}
 static void udreNotify(avr_irq_t*,uint32_t value,void* p){auto& s=*static_cast<Sim*>(p);bool set=value&1;if(!s.udreKnown||set!=s.udreState){if(set)++s.udreSet;else++s.udreClear;s.udreState=set;s.udreKnown=true;}}
 static void udrNotify(avr_irq_t*,uint32_t,void* p){++static_cast<Sim*>(p)->udrAccesses;}
 static void pendingNotify(avr_irq_t*,uint32_t value,void* p){if(value){auto& s=*static_cast<Sim*>(p);s.pendingCycle=s.avr->cycle;}}
 static void pinNotify(avr_irq_t*,uint32_t value,void* p){auto& h=*static_cast<Hook*>(p);auto& s=*h.self;bool high=value&1;if(!s.known[h.pin]||s.pins[h.pin]!=high){s.edges.push_back({s.avr->cycle,h.pin,high});s.known[h.pin]=true;s.pins[h.pin]=high;if(h.pin==0||h.pin==3)s.samplePending|=uint8_t(1U<<(h.pin==3));if(high&&(h.pin==0||h.pin==3)){unsigned a=h.pin==0?0:1;s.signedPosition[a]+=s.pins[a?4:1]?1:-1;}}}
 static void uartNotify(avr_irq_t*,uint32_t value,void* p){auto& s=*static_cast<Sim*>(p);char c=char(value&255);if(s.partial.empty()){s.partialStart=s.avr->cycle;s.partialRaHigh=s.pins[0];}if(c=='\n'){s.lines.push_back({s.avr->cycle,s.partialStart,s.partialRaHigh,s.partial});std::cout<<"UART "<<s.avr->cycle<<" "<<s.partial<<"\n";s.partial.clear();}else if(c!='\r')s.partial+=c;}
 static void timerNotify(avr_irq_t*,uint32_t value,void* p){auto& s=*static_cast<Sim*>(p);if(value){s.irqStart=s.avr->cycle;s.irqActive=true;}else if(s.irqActive){s.sampleFocus();uint64_t d=s.avr->cycle-s.irqStart;s.irqActive=false;++s.irqCount;s.irqTotal+=d;s.irqMax=std::max(s.irqMax,d);s.irqMin=std::min(s.irqMin,d);s.irqSamples.push_back({s.irqStart,d,s.irqStart>=s.pendingCycle?s.irqStart-s.pendingCycle:0});s.allIrqs.push_back({s.irqStart,d,17});}}
 void bootstrap(){check(bootstrapCount==0,"bootstrap already applied");check((avr->data[0xC1]&0x08)!=0,"TXEN not configured");check(udrAccesses==0&&lines.empty()&&partial.empty(),"bootstrap must precede all UDR accesses");check((avr->data[0xC0]&0x20)==0,"bootstrap not needed: UDRE already set");avr->data[0xC0]|=0x20;++bootstrapCount;std::cout<<"SIMAVR_UDRE_BOOTSTRAP count=1 cycle="<<now()<<" before_first_UDR=1\n";}
 avr_uart_t* uart(){for(auto* p=avr->io_port;p;p=p->next)if(p->irq_ioctl_get==AVR_IOCTL_UART_GETIRQ('0'))return reinterpret_cast<avr_uart_t*>(p);throw std::runtime_error("UART model object not found");}
 uint64_t now()const{return avr->cycle;}
 void cycles(uint64_t n){uint64_t end=now()+n;while(now()<end){
 pcHistory.push_back({now(),avr->pc,bool(avr->sreg[S_I]),bool(avr->data[0x36]&2),irqActive,uint16_t(uint16_t(avr->data[0x5d])|(uint16_t(avr->data[0x5e])<<8))});if(pcHistory.size()>3000)pcHistory.pop_front();firstFailProbe();
 if(avr->pc==stopAddress){unsigned axis=avr->data[22];stopCalls.push_back({now(),axis,pins[axis==1?3:0]});if(axis==0){stopWatchUntil=now()+8000;stopFreezeCaptured=false;}}
 uint8_t priorClock=avr->data[0x121],priorMode=avr->data[0x120];uint64_t expected=0;
 if(!baseline&&!stopFreezeCaptured&&now()<stopWatchUntil&&(priorClock&7)==2){auto*t=timer('5');expected=t->tov_base+t->comp[AVR_TIMER_COMPB].comp_cycles;if(expected<now())expected+=t->tov_cycles;}
 uint32_t instructionPC=avr->pc;int state=avr_run(avr);if(samplePending)samplePads();
 if(expected&&!stopFreezeCaptured&&!irqActive&&!extraIrqs[2].running&&!extraIrqs[3].running&&(avr->data[0x121]&7)==0){uint64_t last=0;for(auto e:edges)if(e.pin==0)last=e.cycle;unsigned stage=pulsesAddress<avr->ramend?avr->data[pulsesAddress]:255;stopFreezes.push_back({now(),expected,last,pins[0],stage,unsigned(avr->data[0x3a]),unsigned(priorMode),instructionPC});stopFreezeCaptured=true;}
 if(!baseline){check((avr->data[0x10a]&0x80)==d42ExpectedDDR,"firmware changed unused/foreign D42 DDRL7");check((avr->data[0x10b]&0x80)==d42ExpectedLatch,"STEP/runtime changed unused D42 latch");++d42CheckedInstructions;}
 uint16_t sp=uint16_t(avr->data[0x5D])|(uint16_t(avr->data[0x5E])<<8);if(trackStack&&sp>=avr->ioend+1&&sp<=avr->ramend)minSP=std::min(minSP,sp);check(state!=cpu_Crashed&&state!=cpu_Done,"CPU stopped/crashed");}}
 void us(uint64_t n){cycles(n*16);}
 void until(std::function<bool()> ready,uint64_t timeoutUs,const std::string& why){uint64_t end=now()+timeoutUs*16;while(!ready()&&now()<end)cycles(128);check(ready(),why);}
 void send(const std::string& text){transmissions.push_back({now(),text});for(char c:text){if(c=='\n')lastLF=now();avr_raise_irq(input,uint8_t(c));cycles(1400);}}
 std::string command(const std::string& verb,bool allowError=false){uint32_t id=++rid;size_t start=lines.size();std::string key=std::to_string(sid)+" "+std::to_string(id);send(key+" "+verb+"\n");std::string response;
  until([&]{for(size_t i=start;i<lines.size();++i){const auto& l=lines[i].value;if(l.rfind("DONE "+key,0)==0||l.rfind("STATUS "+key+" ",0)==0||l.rfind("ERR "+key+" ",0)==0||l=="ACK "+key+" RUNNING"){response=l;return true;}}return false;},500000,"no response to "+verb);
  double latency=double(now()-lastLF)/16;metrics["max_command_terminal_from_LF_injection_us"]=std::max(metrics["max_command_terminal_from_LF_injection_us"],latency);if(verb.rfind("STATUS",0)==0)metrics["max_STATUS_terminal_from_LF_injection_us"]=std::max(metrics["max_STATUS_terminal_from_LF_injection_us"],latency);std::cout<<"RESPONSE_LATENCY_US "<<latency<<" REQUEST "<<key<<" "<<verb<<"\n";
  if(!allowError) { check(response.rfind("ERR ",0)!=0,"command failed: "+response); }
  return response;
 }
 size_t rises(unsigned pin)const{size_t count=0;for(auto e:edges)if(e.pin==pin&&e.high)++count;return count;}
 void dump(){
  {std::ofstream f(prefix+"-stop-freezes.csv");f<<"cycle,next_compare,last_physical_edge,HIGH,stage,TIFR5,priorTCCR5A,instruction_PC\n";for(auto q:stopFreezes)f<<q.cycle<<","<<q.expected<<","<<q.lastEdge<<","<<q.high<<","<<q.stage<<","<<q.flags<<","<<q.mode<<","<<q.pc<<"\n";}
  metrics["hardware_step_profile"]=baseline?0:1;
  for(const auto&h:extraIrqs){metrics["IRQ"+std::to_string(h.vector)+"_count"]=double(h.count);metrics["IRQ"+std::to_string(h.vector)+"_total_cycles"]=double(h.total);metrics["IRQ"+std::to_string(h.vector)+"_max_cycles"]=double(h.max);}
  {std::ofstream f(prefix+"-oc-timer1-phase.csv");f<<"cycle,Timer1_phase_cycles,period,axis,high,OCF1A\n";for(auto q:ocPhases)f<<q.cycle<<","<<q.phase<<","<<q.period<<","<<q.axis<<","<<q.high<<","<<q.pending<<"\n";}
  {std::ofstream f(prefix+"-oc-edges.csv");f<<"cycle,axis,high\n";for(auto e:ocEdges)f<<e.cycle<<","<<(e.pin==0?"RA":"DEC")<<","<<e.high<<"\n";}
  {std::ofstream f(prefix+"-pin-samples.csv");f<<"cycle,axis,irq,pad,latch,TCCRA,TCCRB,TIFR\n";for(auto e:pinSamples)f<<e.cycle<<","<<e.axis<<","<<e.irq<<","<<e.pad<<","<<e.latch<<","<<unsigned(e.controlA)<<","<<unsigned(e.controlB)<<","<<unsigned(e.flags)<<"\n";}
  {std::ofstream f(prefix+"-all-irqs.csv");f<<"start_cycle,duration_cycles,vector\n";for(auto e:allIrqs)f<<e.start<<","<<e.duration<<","<<e.vector<<"\n";}
  metrics["D42_unused_input_checked_instructions"]=double(d42CheckedInstructions);metrics["D42_final_latch"]=bool(avr->data[0x10b]&0x80);metrics["D42_final_DDR_output"]=bool(avr->data[0x10a]&0x80);
  metrics["FOCUS_halfstep_transitions"]=double(focusTransitions);metrics["FOCUS_signed_phase_position"]=double(focusPosition);
  metrics["FOCUS_invalid_phase"]=focusInvalid;metrics["FOCUS_final_output_mask"]=focusMask;
  if(focusMinReady!=UINT64_MAX)metrics["FOCUS_min_restore_to_transition_us"]=double(focusMinReady)/16;
  {std::ofstream f(prefix+"-focus-phases.csv");f<<"cycle,time_us,focus_logical_mask\n";for(auto e:focusEdges)f<<e.first<<","<<double(e.first)/16<<","<<unsigned(e.second)<<"\n";}
  {std::ofstream f(prefix+"-raw-ports.csv");f<<"cycle,time_us,port,value\n";for(auto e:portEvents)f<<e.cycle<<","<<double(e.cycle)/16<<","<<e.port<<","<<unsigned(e.value)<<"\n";}
  fs::path p(prefix);if(p.has_parent_path())fs::create_directories(p.parent_path());std::ofstream gpio(prefix+"-edges.csv");gpio<<"cycle,time_us,pin,value\n";for(auto e:edges)gpio<<e.cycle<<","<<double(e.cycle)/16<<","<<(baseline?("D"+std::to_string(e.pin+22)):std::string(currentPinNames[e.pin]))<<","<<e.high<<"\n";std::ofstream sent(prefix+"-tx.log");for(auto t:transmissions){sent<<t.first<<" ";for(char c:t.second){if(c=='\n')sent<<"\\n";else if(c=='\r')sent<<"\\r";else sent<<c;}sent<<"\n";}std::ofstream uart(prefix+"-uart.log");for(auto l:lines)uart<<l.cycle<<" "<<l.value<<"\n";std::ofstream frames(prefix+"-uart-frames.csv");frames<<"last_byte_cycle,first_byte_cycle,RA_HIGH_at_first_byte,line\n";for(auto l:lines)frames<<l.cycle<<","<<l.start<<","<<l.raHighAtStart<<","<<l.value<<"\n";if(!partial.empty())uart<<"PARTIAL "<<partial<<"\n";std::ofstream summary(prefix+"-metrics.txt");summary<<"SIM MCU=atmega2560 frequency=16000000 app_reset_vector=0 bootloader=not_included\ncycles="<<now()<<" timer1_isr_count="<<irqCount<<" min_cycles="<<(irqCount?irqMin:0)<<" max_cycles="<<irqMax<<" mean_cycles="<<(irqCount?double(irqTotal)/irqCount:0)<<" tick_budget_cycles="<<(eq3::TickUs*16)<<"\nra_rising_edges="<<rises(0)<<" dec_rising_edges="<<rises(3)<<" final_logical_outputs=";unsigned pb=0;for(unsigned i=0;i<6;++i)if(pins[i])pb|=1U<<i;summary<<pb<<"\n";for(const auto& m:metrics)summary<<m.first<<"="<<m.second<<"\n";summary<<"min_observed_SP="<<minSP<<" observed_stack_bytes="<<(avr->ramend-minSP)<<" static_SRAM="<<(fw.datasize+fw.bsssize)<<" observed_stack_to_static_margin="<<(int(minSP)-int(avr->ioend+1+fw.datasize+fw.bsssize))<<"\n";std::ofstream irqfile(prefix+"-irq.csv");irqfile<<"start_cycle,duration_cycles,pending_to_entry_cycles\n";for(auto q:irqSamples)irqfile<<q.start<<","<<q.duration<<","<<q.entryLatency<<"\n";summary<<"bootstrap_count="<<bootstrapCount<<" udr_accesses="<<udrAccesses<<" natural_UDRE_observed_set="<<udreSet<<" natural_UDRE_observed_clear="<<udreClear<<"\n";summary<<"UCSR0A="<<unsigned(avr->data[0xC0])<<" UCSR0B="<<unsigned(avr->data[0xC1])<<" UBRR0L="<<unsigned(avr->data[0xC4])<<" PC="<<avr->pc<<"\n";std::cout<<"METRIC prefix="<<prefix<<" cycles="<<now()<<" isr_count="<<irqCount<<" isr_max="<<irqMax<<" isr_min="<<(irqCount?irqMin:0)<<" ra="<<rises(0)<<" dec="<<rises(3)<<" LOGICAL="<<pb<<"\n";}
};
static int64_t field(const std::string& line,const std::string& key){auto p=line.find(" "+key+"=");check(p!=std::string::npos,"missing field "+key+" in "+line);return std::stoll(line.substr(p+key.size()+2));}
static bool contains(const std::string& line,const std::string& text){return line.find(text)!=std::string::npos;}
static void safePins(const Sim& s){check(s.pins[2]&&s.pins[5]&&!s.pins[0]&&!s.pins[3],"outputs not STEPLOW/ENHIGH");}
static void boot(Sim& s,bool patch=true){
 s.us(20000);safePins(s);check(s.rises(0)==0&&s.rises(3)==0,"STEP before session/ARM");
 if(patch){s.bootstrap();s.us(10000);}
 s.trackStack=true;
 check(contains(s.command("HELLO 1"),"HELLO proto=1"),"HELLO identity");
 check(contains(s.command("INFO"),(s.baseline?"fw=1.2.1 board=MEGA2560":"fw=1.3.0 board=MEGA2560")),"INFO identity");
 check(contains(s.command("CAPS"),"focus=1 heaters=0 eeprom=0 hw_wdt=0"),"CAPS unsupported channels");
 auto status=s.command("STATUS");check(contains(status,"armed=0 linked=1 fault=NONE"),"unsafe startup status: "+status);
 check(field(status,"outputs")==36,"unexpected startup PORTB");
 s.command("STATUS RA");s.command("STATUS DEC");check(s.rises(0)==0&&s.rises(3)==0,"query produced STEP");
}
static void armBoth(Sim& s){s.command("ARM");s.command("ENABLE RA");s.command("ENABLE DEC");}
static void compareCounters(Sim& s){s.us(10000);check(field(s.command("STATUS RA"),"pos")==s.signedPosition[0],"RA reported position != GPIO signed edges");check(field(s.command("STATUS DEC"),"pos")==s.signedPosition[1],"DEC reported position != GPIO signed edges");}
static void timing(Sim& s,bool allowLongHigh=false){
 if(!s.baseline){for(auto e:s.edges)if((e.pin==0||e.pin==3)&&e.high){bool match=false;for(auto o:s.ocEdges)if(o.pin==e.pin&&o.high&&o.cycle==e.cycle){match=true;break;}check(match,"physical STEP rising has no hardware OC compare edge");}for(auto q:s.pinSamples)if(q.irq){check((q.controlA&3)==0&&(q.controlB&0x18)==0,"STEP not Normal timer mode");check((q.controlB&7)==2,"STEP timer not prescaler8");}}

 check(s.bootstrapCount==1,"UART model bootstrap count must be exactly one");check(s.udreSet>20&&s.udreClear>20,"natural UDRE transitions not observed after bootstrap");
 check(s.irqCount>0,"Timer1 ISR not observed");check(s.irqMax<eq3::TickUs*16,"Timer1 ISR exceeds configured tick budget");
 uint64_t maxEntry=0;for(auto q:s.irqSamples)maxEntry=std::max(maxEntry,q.entryLatency);s.metrics["max_pending_to_Timer1_entry_cycles"]=double(maxEntry);
 for(unsigned a=0;a<2;++a){unsigned st=a?3:0,dir=a?4:1,en=a?5:2;uint64_t rise=0,fall=0,lastDir=0,lastEnable=0;bool enabled=false;uint64_t minHigh=UINT64_MAX,maxHigh=0,minLow=UINT64_MAX,minDirSetup=UINT64_MAX,minDirHold=UINT64_MAX,minEnable=UINT64_MAX;
  for(auto e:s.edges){
   if(e.pin==en){enabled=!e.high;if(enabled)lastEnable=e.cycle;}
   if(e.pin==dir){if(rise&&e.cycle>rise)minDirHold=std::min(minDirHold,e.cycle-rise);lastDir=e.cycle;}
   if(e.pin!=st)continue;
   if(e.high){check(enabled,"STEP rose while driver disabled");if(fall)minLow=std::min(minLow,e.cycle-fall);if(lastDir)minDirSetup=std::min(minDirSetup,e.cycle-lastDir);if(lastEnable)minEnable=std::min(minEnable,e.cycle-lastEnable);rise=e.cycle;}
   else if(rise){minHigh=std::min(minHigh,e.cycle-rise);maxHigh=std::max(maxHigh,e.cycle-rise);fall=e.cycle;}
  }
  std::string n=a?"DEC_":"RA_";
  if(minHigh!=UINT64_MAX){s.metrics[n+"min_HIGH_us"]=double(minHigh)/16;s.metrics[n+"max_HIGH_us"]=double(maxHigh)/16;check(minHigh>=256*16,"STEP HIGH shorter than256us contract");if(!allowLongHigh)check(maxHigh<=eq3::TickUs*16*(eq3::HighTicks+1),"STEP HIGH excessively delayed");}
  if(minLow!=UINT64_MAX){s.metrics[n+"min_LOW_us"]=double(minLow)/16;check(minLow>=256*16,"STEP LOW shorter than256us contract");}
  if(minDirSetup!=UINT64_MAX){s.metrics[n+"min_DIR_setup_us"]=double(minDirSetup)/16;check(minDirSetup>=256*16,"DIR setup shorter256us");}
  if(minDirHold!=UINT64_MAX){s.metrics[n+"min_DIR_hold_from_rise_us"]=double(minDirHold)/16;check(minDirHold>=eq3::TickUs*16,"DIR hold too short");}
  if(minEnable!=UINT64_MAX){s.metrics[n+"min_ENABLE_setup_us"]=double(minEnable)/16;check(minEnable>=2048*16,"ENABLE setup shorter2.048ms");}
 }
}
static void smoke(Sim& s){boot(s);timing(s);}
static void caseFinite(Sim& s){
 boot(s);s.command("CONFIG SET ACCEL RA 2000000");s.command("CONFIG SET ACCEL DEC 2000000");armBoth(s);
 size_t ra=s.rises(0),dec=s.rises(3);s.command("MOVE RA 25 100000");uint32_t r=s.rid;s.command("MOVE DEC -19 80000");uint32_t d=s.rid;
 auto done=[&](uint32_t id){std::string t="DONE "+std::to_string(s.sid)+" "+std::to_string(id);for(auto l:s.lines)if(l.value==t)return true;return false;};
 s.until([&]{return done(r)&&done(d);},700000,"finite dual completion");s.us(10000);
 check(s.rises(0)-ra==25,"RA finite rising-edge count");check(s.rises(3)-dec==19,"DEC finite rising-edge count");check(s.signedPosition[0]==25&&s.signedPosition[1]==-19,"finite direction counts");compareCounters(s);
 s.command("MOVE_TO RA 0 100000");r=s.rid;s.command("MOVE_TO DEC 0 80000");d=s.rid;
 s.until([&]{return done(r)&&done(d);},700000,"reverse finite completion");s.us(10000);check(s.rises(0)-ra==50&&s.rises(3)-dec==38,"reverse finite exact edges");check(s.signedPosition[0]==0&&s.signedPosition[1]==0,"round trip GPIO counts");compareCounters(s);s.command("DISARM");s.us(1000);safePins(s);timing(s);
}
static void stress(Sim& s){
 boot(s);armBoth(s);s.command("PULSE RA 625000 700");s.command("PULSE DEC -312500 700");s.us(30000);
 uint64_t first=s.now(),end=first+250000*16;unsigned requests=0;
 while(s.now()<end){s.command(requests%4==0?"PING":requests%4==1?"STATUS RA":requests%4==2?"STATUS DEC":"STATUS");++requests;}
 s.metrics["UART_stress_stop_and_wait_requests"]=requests;s.metrics["UART_stress_window_us"]=double(s.now()-first)/16;
 for(unsigned a=0;a<2;++a){std::vector<uint64_t> r;for(auto e:s.edges)if(e.pin==(a?3:0)&&e.high&&e.cycle>=first)r.push_back(e.cycle);check(r.size()>30,"not enough plateau edges");double hz=double(r.size()-1)*16000000/(r.back()-r.front());s.metrics[a?"DEC_observed_plateau_Hz":"RA_observed_plateau_Hz"]=hz;double target=a?312.5:625;check(std::fabs(hz-target)<target*.02,"plateau rate mismatch");}
 s.command("STOP MOUNT");s.us(20000);compareCounters(s);auto status=s.command("STATUS");check(contains(status,"fault=NONE"),"fault during serial/max-rate stress");s.metrics["reported_late_halfus"]=double(field(status,"late_halfus"));s.command("DISARM");s.us(1000);safePins(s);timing(s);
}
static void stopDuringPulse(Sim& s){
 boot(s);armBoth(s);s.command("PULSE DEC 312500 60000");bool acceptedHigh=false;
 // A bounded LF phase sweep avoids a candidate-specific parser-latency guess.
 // Every request still traverses the actual UART and unmodified firmware parser.
 for(unsigned attempt=0;attempt<32&&!acceptedHigh;++attempt){
  s.command("PING");s.command("PULSE RA 625000 900");s.us(10000);
  uint32_t id=++s.rid;std::string key=std::to_string(s.sid)+" "+std::to_string(id);
  s.send(key+" STOP RA");s.us(4000);size_t before=s.rises(0);
  s.until([&]{return s.rises(0)>before;},3000,"STOP fixture awaiting RA rising edge");
  s.cycles(attempt*1024);size_t callStart=s.stopCalls.size();uint64_t origin=s.now();s.send("\n");
  s.until([&]{for(auto l:s.lines)if(l.value=="DONE "+key)return true;return false;},500000,"STOP terminal");
  s.us(2000);size_t dec=s.rises(3),ra=s.rises(0);s.us(10000);
  check(s.rises(0)==ra,"RA resumed after STOP");check(s.rises(3)>dec,"STOP RA interrupted independent DEC");check(!s.pins[2],"STOP removed RA hold");
  for(size_t n=callStart;n<s.stopCalls.size();++n){auto call=s.stopCalls[n];if(call.axis!=0||!call.stepHigh)continue;
   acceptedHigh=true;s.metrics["STOP_alignment_attempts"]=attempt+1;s.metrics["STOP_LF_injection_cycle"]=double(origin);
   s.metrics["STOP_function_entry_cycle"]=double(call.cycle);s.metrics["STOP_function_entry_delay_from_LF_injection_us"]=double(call.cycle-origin)/16;
   uint64_t rise=0,fall=0;for(auto e:s.edges)if(e.pin==0){if(e.high&&e.cycle<=call.cycle)rise=e.cycle;if(!e.high&&e.cycle>call.cycle){fall=e.cycle;break;}}
   check(rise&&fall&&fall>rise,"STOP pulse trace incomplete");s.metrics["STOP_in_flight_pulse_HIGH_us"]=double(fall-rise)/16;check(fall-rise>=eq3::TickUs*16,"STOP shortened in-flight STEP HIGH");
  }
 }
 s.metrics["STOP_actual_function_entry_RA_HIGH"]=acceptedHigh?1:0;check(acceptedHigh,"bounded STOP alignment never reached HIGH");
 s.command("STOP MOUNT");s.us(20000);compareCounters(s);s.command("DISARM");s.us(1000);safePins(s);timing(s);
}
static void estop(Sim& s){
 boot(s);armBoth(s);s.command("PULSE RA 625000 900");s.command("PULSE DEC -312500 900");s.us(20000);
 s.command("ESTOP");uint64_t origin=s.lastLF;s.us(1000);safePins(s);size_t ra=s.rises(0),dec=s.rises(3);s.us(10000);check(s.rises(0)==ra&&s.rises(3)==dec,"post-ESTOP spontaneous resume");
 for(auto e:s.edges)if((e.pin==2||e.pin==5)&&e.high&&e.cycle>=origin)s.metrics[e.pin==2?"ESTOP_RA_disable_from_LF_injection_us":"ESTOP_DEC_disable_from_LF_injection_us"]=double(e.cycle-origin)/16;
 check(contains(s.command("STATUS"),"armed=0 linked=1 fault=ESTOP"),"ESTOP latch/session");check(contains(s.command("RATE RA 1000",true),"NOT_ARMED"),"ESTOP did not require ARM");s.command("FAULT CLEAR");check(contains(s.command("RATE RA 1000",true),"NOT_ARMED"),"clear implicitly armed");s.us(10000);check(s.rises(0)==ra&&s.rises(3)==dec,"clearing fault resumed old motion");s.command("ARM");s.command("ENABLE RA");s.command("PULSE RA 100000 30");s.us(60000);check(s.rises(0)>ra,"fresh ARM did not permit a new ESTOP-recovery move");s.command("DISARM");s.us(1000);compareCounters(s);timing(s);
}
static void heartbeat(Sim& s){
 boot(s);check(contains(s.command("CONFIG SET HEARTBEAT 100",true),"RANGE"),"heartbeat below500ms accepted");s.command("CONFIG SET HEARTBEAT 500");armBoth(s);s.command("PULSE RA 625000 900");s.command("PULSE DEC -312500 900");s.command("PING");uint64_t origin=s.lastLF;s.us(560000);safePins(s);
 size_t ra=s.rises(0),dec=s.rises(3);check(ra>0&&dec>0,"heartbeat test never moved");s.us(10000);check(s.rises(0)==ra&&s.rises(3)==dec,"link-loss resumed motion");
 for(auto e:s.edges)if((e.pin==2||e.pin==5)&&e.high&&e.cycle>=origin){double dt=double(e.cycle-origin)/16;s.metrics[e.pin==2?"LINK_LOST_RA_disable_from_PING_LF_injection_us":"LINK_LOST_DEC_disable_from_PING_LF_injection_us"]=dt;check(dt>=499000&&dt<502000,"heartbeat disable latency");}
 check(contains(s.command("RATE RA 1000",true),"SESSION"),"link-loss kept old session");s.sid=54321;s.rid=0;s.command("HELLO 1");check(contains(s.command("STATUS"),"fault=LINK_LOST"),"fresh HELLO silently cleared link fault");s.command("FAULT CLEAR");check(contains(s.command("RATE RA 1000",true),"NOT_ARMED"),"link recovery auto-armed");s.us(10000);check(s.rises(0)==ra&&s.rises(3)==dec,"new session restored stale operation");s.command("ARM");s.command("ENABLE RA");s.command("PING");s.command("PULSE RA 100000 30");s.us(60000);check(s.rises(0)>ra,"fresh ARM did not permit new link-recovery move");s.command("DISARM");s.us(1000);timing(s);
}
static void negative(Sim& s){
 boot(s);check(contains(s.command("MOVE RA 1 1000",true),"NOT_ARMED"),"unarmed MOVE accepted");check(contains(s.command("BOGUS",true),"SYNTAX"),"malformed command not rejected");check(contains(s.command("STATUS HEATER",true),"UNSUPPORTED"),"future channel not explicit");armBoth(s);s.command("PULSE RA 625000 900");s.us(20000);
 s.send(std::to_string(s.sid)+" "+std::to_string(++s.rid)+" "+std::string(120,'X')+"\n");s.us(10000);safePins(s);check(contains(s.command("STATUS"),"fault=RX_OVERFLOW"),"overlong input did not latch RX_OVERFLOW");s.us(1000);timing(s);
}
static void rxError(Sim& s){
 boot(s);armBoth(s);s.command("PULSE RA 625000 900");s.command("PULSE DEC 312500 900");s.us(20000);avr_raise_irq(s.input,UART_INPUT_FE|uint8_t('X'));s.us(10000);safePins(s);s.send("\n");s.us(5000);check(contains(s.command("STATUS"),"fault=RX_OVERFLOW"),"UART framing error did not fail closed");timing(s);
}
static void reset(Sim& s){
 boot(s);armBoth(s);s.command("PULSE RA 625000 900");s.command("PULSE DEC -312500 900");s.us(20000);check(s.rises(0)>0&&s.rises(3)>0,"reset test never moved");timing(s);uint64_t resetCycle=s.now();s.trackStack=false;s.d42ExpectedLatch=s.d42ExpectedDDR=0;avr_reset(s.avr);s.us(20000);safePins(s);size_t r=s.rises(0),d=s.rises(3);s.us(10000);check(s.rises(0)==r&&s.rises(3)==d,"application reset resumed operations");s.metrics["MCU_reset_at_cycle"]=double(resetCycle);s.metrics["UART_bootstraps_per_first_boot_only"]=s.bootstrapCount;
}

static void zeroMove(Sim& s){
 boot(s);armBoth(s);size_t ra=s.rises(0),dec=s.rises(3);
 s.command("MOVE RA 0 625000");s.command("MOVE_TO DEC 0 312500");s.us(100000);
 check(s.rises(0)==ra&&s.rises(3)==dec,"zero-distance MOVE produced later unbounded STEP");
 compareCounters(s);s.command("DISARM");s.us(1000);safePins(s);timing(s);
}
static void finiteStress(Sim& s){
 boot(s);s.command("CONFIG SET ACCEL RA 2000000");s.command("CONFIG SET ACCEL DEC 2000000");armBoth(s);s.command("PING");
 s.command("MOVE RA 120 400000");uint32_t r=s.rid;s.command("MOVE DEC -80 250000");uint32_t d=s.rid;
 auto done=[&](uint32_t id){std::string t="DONE "+std::to_string(s.sid)+" "+std::to_string(id);for(auto l:s.lines)if(l.value==t)return true;return false;};
 uint64_t deadline=s.now()+900000*16;unsigned queries=0;
 while(!(done(r)&&done(d))&&s.now()<deadline){s.command(queries%4==0?"PING":queries%4==1?"STATUS RA":queries%4==2?"STATUS DEC":"STATUS");++queries;}
 check(done(r)&&done(d),"finite braking under serial stress did not complete");s.us(10000);
 check(s.rises(0)==120&&s.rises(3)==80,"finite stress exact GPIO target");compareCounters(s);
 check(contains(s.command("STATUS"),"fault=NONE"),"finite stress latched fault");s.metrics["finite_stress_queries"]=queries;
 s.command("DISARM");s.us(1000);safePins(s);timing(s);
}
static void numericStatus(Sim& s){
 boot(s);s.sid=UINT32_MAX;s.rid=UINT32_MAX-15;s.command("HELLO 1");
 s.command("ZERO RA 9223372036854775807");s.command("ZERO DEC -9223372036854775808");
 s.command("CONFIG SET MAX_RATE RA 1597444");s.command("CONFIG SET MAX_RATE DEC 1597444");
 s.command("CONFIG SET ACCEL RA 2000000");s.command("CONFIG SET ACCEL DEC 2000000");
 s.command("CONFIG SET LIMITS RA -9223372036854775808 9223372036854775807");
 s.command("CONFIG SET LIMITS DEC -9223372036854775808 9223372036854775807");
 check(field(s.command("STATUS RA"),"pos")==INT64_MAX,"max signed64 STATUS");
 check(field(s.command("STATUS DEC"),"pos")==INT64_MIN,"min signed64 STATUS");
 check(contains(s.command("STATUS"),"fault=NONE"),"numeric status fault");safePins(s);check(s.rises(0)==0&&s.rises(3)==0,"numeric queries moved pins");timing(s);
}
static void sessionDedup(Sim& s){
 boot(s);armBoth(s);s.command("MOVE RA 1000 625000");check(s.rid==10,"session fixture request id");s.us(10000);
 s.sid=54321;s.rid=0;s.command("HELLO 1");s.command("ARM");s.command("ENABLE DEC");s.rid=9;
 s.command("PULSE DEC 312500 100");uint64_t begin=s.now();
 s.us(50000);std::string cancelled="CANCELLED 54321 10";for(auto l:s.lines)check(l.value!=cancelled,"old-axis session ledger cancelled new-session pulse");
 s.until([&]{for(auto l:s.lines)if(l.value=="DONE 54321 10")return true;return false;},100000,"new session pulse did not finish");
 s.metrics["new_session_pulse_until_done_us"]=double(s.now()-begin)/16;
 size_t dec=s.rises(3);s.rid=9;s.command("PULSE DEC 312500 100");s.us(20000);check(s.rises(3)==dec,"duplicate replayed completed pulse");
 s.rid=9;check(contains(s.command("PULSE DEC 300000 100",true),"ID_CONFLICT"),"different-body duplicate not rejected");
 s.rid=10;s.command("DISARM");s.us(1000);safePins(s);timing(s);
}

static void shortPulses(Sim& s){
 boot(s);armBoth(s);s.us(3000);size_t start=s.rises(3);
 constexpr unsigned count=100;constexpr uint32_t rate=100000;
 for(unsigned i=0;i<count;++i){
  if(i%10==0)s.command("PING");
  s.command("PULSE DEC -100000 1");uint32_t id=s.rid;std::string terminal="DONE "+std::to_string(s.sid)+" "+std::to_string(id);
  s.until([&]{for(auto l:s.lines)if(l.value==terminal)return true;return false;},20000,"short PULSE terminal");
  s.us(eq3::TickUs);
 }
 s.us(2000);uint64_t ticks=(1000+eq3::TickUs-1)/eq3::TickUs;
 uint64_t expected=uint64_t(count)*rate*eq3::TickUs*ticks/1000000000ULL;
 check(s.rises(3)-start==expected,"short guiding pulses lost phase/rate before planner");
 check(s.signedPosition[1]==-int64_t(expected),"short pulse GPIO direction count");compareCounters(s);
 check(contains(s.command("STATUS"),"fault=NONE"),"short pulse latched fault");
 s.metrics["short_pulse_request_count"]=count;s.metrics["short_pulse_requested_ms"]=1;s.metrics["short_pulse_rate_mHz"]=rate;s.metrics["short_pulse_rounded_ticks"]=double(ticks);s.metrics["short_pulse_expected_GPIO_edges"]=double(expected);
 s.command("DISARM");s.us(1000);safePins(s);timing(s);
}

static bool terminalF(const Sim&s,uint32_t id){for(auto l:s.lines)if(l.value=="DONE "+std::to_string(s.sid)+" "+std::to_string(id))return true;return false;}
static void focusConcurrent(Sim&s){
 boot(s);armBoth(s);s.command("ENABLE FOCUS");check(!s.focusMask,"ENABLE energized FOCUS");
 s.command("RATE RA 139046");s.command("RATE DEC -100000");s.command("PING");s.command("MOVE FOCUS 20 100000");uint32_t f=s.rid;
 s.command("PULSE RA 10000 800");s.command("PULSE DEC -10000 800");
 uint64_t deadline=s.now()+1200000*16;unsigned n=0;
 while(!terminalF(s,f)&&s.now()<deadline){s.command("PING");s.command(n++%3==0?"STATUS FOCUS":n%3==1?"STATUS RA":"STATUS DEC");}
 check(terminalF(s,f),"FOCUS finite did not finish under mount+guide+UART load");check(s.focusTransitions==20&&s.focusPosition==20&&!s.focusInvalid,"phase counted target mismatch");
 check(s.rises(0)>0&&s.rises(3)>0,"mount stalled with FOCUS");check(field(s.command("STATUS FOCUS"),"pos")==20,"FOCUS STATUS != actual PORTD transitions");
 s.command("STOP MOUNT");size_t ra=s.rises(0),dec=s.rises(3);s.command("PING");s.us(100000);check(s.rises(0)==ra&&s.rises(3)==dec,"STOP MOUNT failed");
 s.command("PING");s.us(450000);s.command("PING");check(!s.focusMask&&s.focusTransitions==20,"auto-off/no-extra-afterDONE");
 s.command("RATE FOCUS 0");s.command("MOVE FOCUS 0 100000");s.command("ZERO FOCUS 20");s.command("MOVE_TO FOCUS 20 100000");s.command("REFERENCE FOCUS CLEAR");s.command("STATUS FOCUS");check(!s.focusMask,"no-op/reference/query energized FOCUS");
 s.command("MOVE FOCUS -10 20000");f=s.rid;
 deadline=s.now()+1500000*16;while(!terminalF(s,f)&&s.now()<deadline){s.command("PING");s.command("STATUS FOCUS");}
 check(terminalF(s,f)&&s.focusPosition==10&&s.focusTransitions==30&&!s.focusInvalid,"reverse exact phases");check(s.focusMinReady>=20000*16,"readiness shorter20ms");
 s.command("DISARM");s.us(1000);safePins(s);check(!s.focusMask,"DISARM coil release");timing(s);
}
static void focusTripleFinite(Sim&s){
 boot(s);s.command("CONFIG SET ACCEL RA 2000000");s.command("CONFIG SET ACCEL DEC 2000000");armBoth(s);s.command("ENABLE FOCUS");
 s.command("MOVE RA 120 400000");uint32_t r=s.rid;s.command("MOVE DEC -80 250000");uint32_t d=s.rid;s.command("MOVE FOCUS 20 100000");uint32_t f=s.rid;
 uint64_t until=s.now()+1500000*16;unsigned q=0;
 while(!(terminalF(s,r)&&terminalF(s,d)&&terminalF(s,f))&&s.now()<until){s.command("PING");s.command(q++%3==0?"STATUS RA":q%3==1?"STATUS DEC":"STATUS FOCUS");}
 check(terminalF(s,r)&&terminalF(s,d)&&terminalF(s,f),"triple finite completion");check(s.rises(0)==120&&s.rises(3)==80&&s.focusTransitions==20&&s.focusPosition==20,"triple finite exactGPIO");check(!s.focusInvalid,"triple invalid phase");s.command("DISARM");s.us(1000);check(!s.focusMask,"triple disarm");timing(s);
}
static void focusFaults(Sim&s){
 boot(s);s.command("CONFIG SET HOLD FOCUS HOLD");s.command("ARM");s.command("ENABLE FOCUS");
 check(contains(s.command("MOVE_TO FOCUS 1 100000",true),"NOT_CONFIGURED"),"unreferencedMOVE_TO accepted");
 check(contains(s.command("MOVE FOCUS 21 100000",true),"RANGE"),"finite bound21 accepted");check(!s.focusMask,"rejected commands energized");
 s.command("ZERO FOCUS 0");s.command("MOVE FOCUS 1 100000");uint32_t f=s.rid;
 while(!terminalF(s,f)){s.command("PING");s.command("STATUS FOCUS");}
 s.command("PING");s.us(600000);check(s.focusMask&&s.focusTransitions==1,"HOLD policy did notretainphase");s.command("PING");
 s.command("ESTOP");s.us(1000);check(!s.focusMask,"ESTOP didn'tclearcoils");s.command("FAULT CLEAR");s.command("ARM");s.command("ENABLE FOCUS");s.command("RATE FOCUS 100000");s.command("PING");s.us(1050000);
 check(!s.focusMask,"linkloss didn'tclearcoils");check(!s.focusInvalid,"faultinvalidphase");timing(s);
}
static void focusNumeric(Sim&s){
 boot(s);s.sid=UINT32_MAX;s.rid=UINT32_MAX-20;s.command("HELLO 1");
 s.command("CONFIG SET MAX_MOVE FOCUS 4294967295");s.command("CONFIG SET MAX_RATE FOCUS 1597444");s.command("CONFIG SET ACCEL FOCUS 2000000");
 s.command("CONFIG SET OFF_DELAY FOCUS 60000");s.command("CONFIG SET SETTLE FOCUS 60000");
 s.command("ZERO FOCUS -9223372036854775808");s.command("ARM");s.command("ENABLE FOCUS");s.command("MOVE FOCUS 4294967295 1597444");
 auto line=s.command("STATUS FOCUS");check(field(line,"pos")==INT64_MIN,"focussigned64min");check(field(line,"left")==4294967295LL,"focusmaxboundremaining");check(contains(line,"ref=1"),"focusreference");
 check(line.size()<=255,"FOCUS STATUS line too long");s.command("CONFIG GET FOCUS");s.command("DISARM");s.us(1000);check(!s.focusMask&&!s.focusTransitions,"numeric readiness/no-step");check(s.avr->data[0x30]==0,"Mega A0-A5 DDRF changed");check((s.avr->data[0x2d]&0x08)==0&&(s.avr->data[0x101]&0x18)==0x18&&(s.avr->data[0x102]&0x18)==0,"reserved D5 input/D6-D7 safeLOW mismatch");check(s.avr->data[0xa0]==0&&s.avr->data[0xa1]==0&&s.avr->data[0x72]==0,"reserved Timer4 enabled");timing(s);
}
static void megaPreservation(Sim&s){
 boot(s);
 // Synthetic seed of otherwise unused output latches/DDRs, never physical IO.
 const uint16_t ports[]={0x22,0x28,0x25,0x102,0x2e,0x34,0x10b};const uint8_t masks[]={uint8_t(s.baseline?0xc0:0xc9),0xf0,0xff,uint8_t(s.baseline?0xff:0xe7),uint8_t(s.baseline?0xfc:0xec),0xff,uint8_t(s.baseline?0x6f:0xef)};
 const uint16_t ddrs[]={0x21,0x27,0x24,0x101,0x2d,0x33,0x10a};const uint8_t seeds[]={0x80,0xa0,0xa5,0x42,0x2c,0x35,0x25};
 uint8_t portOld[7],ddrOld[7];
 for(unsigned i=0;i<7;++i){s.avr->data[ports[i]]|=seeds[i];s.avr->data[ddrs[i]]|=seeds[i];portOld[i]=s.avr->data[ports[i]]&masks[i];ddrOld[i]=s.avr->data[ddrs[i]]&masks[i];}
 auto preserved=[&]{for(unsigned i=0;i<7;++i){check((s.avr->data[ports[i]]&masks[i])==portOld[i],"unrelated Mega PORT changed");check((s.avr->data[ddrs[i]]&masks[i])==ddrOld[i],"unrelated Mega DDR changed");}};
 armBoth(s);s.command("ENABLE FOCUS");s.command("RATE RA 139046");s.command("RATE DEC 100000");s.command("MOVE FOCUS 10 100000");uint32_t f=s.rid;
 while(!terminalF(s,f)){s.command("PING");s.command("STATUS FOCUS");preserved();}
 check(s.focusTransitions==10&&!s.focusInvalid,"seeded-port phase mismatch");s.command("ESTOP");s.us(1000);preserved();check(!s.focusMask,"ESTOP allcoilsLOW with sentinel pins");safePins(s);
 s.command("FAULT CLEAR");s.command("ARM");s.command("ENABLE FOCUS");s.command("RATE FOCUS -100000");s.us(100000);preserved();
 avr_raise_irq(s.input,UART_INPUT_FE|uint8_t('X'));s.us(10000);preserved();check(!s.focusMask,"UART RX error allcoilsLOW");safePins(s);timing(s);
}
static void megaTimingFault(Sim&s){
 boot(s);armBoth(s);s.command("ENABLE FOCUS");s.command("RATE FOCUS 100000");s.command("PULSE RA 625000 900");s.command("PULSE DEC 312500 900");s.us(50000);check(s.focusMask,"timing fault test never energized");
 // Synthetic late-compare flag injection after ISR's GPIO write and before its
 // pending-compare check. No instruction/firmware patch or physical timer change.
 bool armed=false;uint32_t flagRead=UINT32_MAX;unsigned matches=0;
 // Locate the actual compiled SBIS TIFR1,OCF1A instruction (objdump verified).
 uint32_t isrStart=UINT32_MAX,isrEnd=s.fw.flashsize;
 for(uint32_t i=0;i<s.fw.symbolcount;++i)if(std::string(s.fw.symbol[i]->symbol)=="__vector_17")isrStart=s.fw.symbol[i]->addr;
 check(isrStart<s.fw.flashsize,"Timer1 ISR symbol missing");
 for(uint32_t i=0;i<s.fw.symbolcount;++i){uint32_t a=s.fw.symbol[i]->addr;if(a>isrStart&&a<isrEnd)isrEnd=a;}
 for(uint32_t pc=isrStart;pc+1<isrEnd;pc+=2)if(s.avr->flash[pc]==0xb1&&s.avr->flash[pc+1]==0x9b){flagRead=pc;++matches;}
 s.metrics["TIMING_Timer1_symbol_start"]=isrStart;s.metrics["TIMING_Timer1_symbol_end"]=isrEnd;
 check(matches==1,"unique compiled Timer1 pending-check instruction missing");
 uint64_t deadline=s.now()+20000*16;
 while(s.now()<deadline&&!armed){
  if(s.irqActive&&s.avr->pc==flagRead){
   avr_int_vector_t* vector=nullptr;for(auto* candidate:s.avr->interrupts.vector)if(candidate&&candidate->vector==17)vector=candidate;
   check(vector,"Timer1 model vector missing");check(avr_raise_interrupt(s.avr,vector),"could not inject Timer1 compare");
   s.metrics["TIMING_injected_before_pending_check_PC"]=flagRead;s.metrics["TIMING_injected_pending_flag"]=s.avr->data[0x36]&2;armed=true;
  }else s.cycles(1);
 }
 check(armed,"timing injection window missing");s.us(2000);check(!s.focusMask,"TIMING fault did notclearcoils");safePins(s);
 auto status=s.command("STATUS");check(contains(status,"fault=TIMING"),"TIMING notlatched");timing(s);
}
static void unused42(Sim&s){
 boot(s);check(!(s.avr->data[0x10a]&0x80)&&!(s.avr->data[0x10b]&0x80),"D42 not untouched input/latch at startup");
 for(bool high:{false,true}){
  // Sentinel latch only: DDRL7 stays input. No voltage is asserted for a floating pin.
  s.seedUnused42(high);s.command("PING");armBoth(s);s.command("ENABLE FOCUS");s.command("RATE FOCUS 100000");
  size_t ra=s.rises(0),dec=s.rises(3);s.command("MOVE RA 12 100000");uint32_t r=s.rid;s.command("MOVE DEC -9 80000");uint32_t d=s.rid;
  auto done=[&](uint32_t id){std::string key="DONE "+std::to_string(s.sid)+" "+std::to_string(id);for(auto l:s.lines)if(l.value==key)return true;return false;};
  s.until([&]{return done(r)&&done(d);},700000,"D42 seeded finite completion");s.us(1000);
  check(s.rises(0)-ra==12&&s.rises(3)-dec==9,"D42 seed altered finite count");s.command("PING");
  s.command("PULSE RA 625000 80");s.command("PULSE DEC 312500 80");s.us(10000);s.command("STOP RA");s.us(100000);compareCounters(s);
  s.command("DISARM");s.us(1000);safePins(s);check(!s.focusMask,"DISARM didnotreleaseFocus");
  check(!(s.avr->data[0x10a]&0x80)&&(s.avr->data[0x10b]&0x80)==s.d42ExpectedLatch,"D42 seed was not preserved");
 }
 timing(s);
}

static void foreign42(Sim&s){
 boot(s);check(!(s.avr->data[0x10a]&0x80),"normal startup took D42 DDR ownership");
 for(unsigned state=0;state<4;++state){
  // Host-only foreign GPIO sentinel; firmware must preserve all four states.
  s.seedUnused42(state&1,state&2);s.command("PING");armBoth(s);s.command("ENABLE FOCUS");s.command("RATE FOCUS 100000");
  s.command("PULSE RA 625000 900");s.command("PULSE DEC 312500 900");s.us(10000);s.command("STOP RA");s.us(2000);
  size_t r=s.rises(0),d=s.rises(3);s.until([&]{return s.rises(3)>d;},5000,"foreign D42 STOP interrupted DEC");check(s.rises(0)==r,"foreign D42 STOP resumed RA");
  s.command("ESTOP");s.us(1000);safePins(s);check(!s.focusMask,"foreign D42 ESTOP coil state");compareCounters(s);
  check((s.avr->data[0x10a]&0x80)==s.d42ExpectedDDR&&(s.avr->data[0x10b]&0x80)==s.d42ExpectedLatch,"foreign D42 bit was not preserved");s.command("FAULT CLEAR");
 }
 s.metrics["D42_foreign_DDR_latch_states_checked"]=4;timing(s);
}

static void hardwareCeiling(Sim&s){
 boot(s);s.command("CONFIG SET MAX_RATE RA 1597444");s.command("CONFIG SET MAX_RATE DEC 1597444");s.command("CONFIG SET ACCEL RA 2000000");s.command("CONFIG SET ACCEL DEC 2000000");
 armBoth(s);s.command("ENABLE FOCUS");s.command("RATE FOCUS 200000");s.command("RATE RA 1597444");s.command("RATE DEC -1597444");
 for(unsigned i=0;i<5;++i){s.us(180000);s.command("PING");}
 uint64_t start=s.now();unsigned q=0;
 while(s.now()<start+300000*16){unsigned kind=q++%3;s.command(kind==0?"PING":kind==1?"STATUS RA":"STATUS DEC");}
 auto finalState=s.command("STATUS");check(contains(finalState,"fault=NONE"),"ceiling safety fault: "+finalState);
 for(unsigned a=0;a<2;++a){std::vector<uint64_t> r;for(auto e:s.edges)if(e.pin==(a?3:0)&&e.high&&e.cycle>=start)r.push_back(e.cycle);check(r.size()>300,"ceiling plateau sample too short");double hz=(r.size()-1)*16000000.0/(r.back()-r.front());s.metrics[a?"ceiling_DEC_Hz":"ceiling_RA_Hz"]=hz;check(std::fabs(hz-1597.444)<1597.444*.01,"hardware ceiling rate mismatch under triple motor/Serial");}
 check(s.focusTransitions>100&&!s.focusInvalid,"ceiling simultaneousFocus phases");s.metrics["ceiling_serial_queries"]=q;
 s.command("STOP MOUNT");s.us(3000);compareCounters(s);check(contains(s.command("STATUS"),"fault=NONE"),"ceiling latched fault");s.command("DISARM");s.us(1000);timing(s);
}
static void hardwareStall(Sim&s){
 boot(s);armBoth(s);s.command("PULSE RA 625000 900");
 s.until([&]{return !s.pins[0]&&(s.avr->data[0x120]&0x30)==0x30&&(s.avr->data[0x121]&7)==2;},20000,"no armed SET for stalled-CPU control");
 size_t n=s.rises(0);avr_sreg_set(s.avr,S_I,0);uint64_t begin=s.now();
 // Synthetic interrupt-mask fault: execute actual firmware instructions with
 // I gated off at each boundary; timers/registers/pins remain unmodified.
 while(s.now()<begin+110000*16){avr_sreg_set(s.avr,S_I,0);s.cycles(1);}
 check(s.rises(0)==n+1,"stalled CPU produced repeated/absent SET across timer wraps");check(s.pins[0],"unserviced SET unexpectedly cleared");
 s.metrics["masked_interrupt_cycles"]=double(s.now()-begin);s.metrics["masked_interrupt_timer_wraps"]=double(s.now()-begin)/524288;
 avr_sreg_set(s.avr,S_I,1);s.until([&]{return !s.pins[0];},3000,"late SET ISR did not arm bounded CLEAR");
 s.command("STOP RA");s.us(10000);compareCounters(s);timing(s,true);
}
static void hardwareLowRate(Sim&s){
 boot(s);armBoth(s);s.command("RATE RA 1");s.command("RATE DEC -1");
 uint64_t begin=s.now();for(unsigned i=0;i<6;++i){s.us(200000);s.command("PING");}
 check(s.rises(0)==0&&s.rises(3)==0,"1mHz long-wait emitted premature/chunked rising");
 s.metrics["actual_AVR_1mHz_no_edge_interval_us"]=double(s.now()-begin)/16;s.metrics["full_1000_second_AVR_period_simulated"]=0;
 // A short correction must contribute its density immediately even while the
 // underlying 1mHz period is much longer than the actual observation window.
 for(unsigned i=0;i<20;++i){s.command("PULSE RA 100000 1");s.us(2000);}
 check(s.rises(0)==2,"short guide density was lost inside long base period");check(s.rises(3)==0,"RA guide affected independent low-rate DEC");
 s.command("STOP MOUNT");compareCounters(s);s.command("DISARM");s.us(1000);timing(s);
}
static void hardwareRearm(Sim&s){
 boot(s);s.command("CONFIG SET MAX_RATE RA 1597444");armBoth(s);s.command("PULSE RA 625000 50");s.us(60000);
 s.command("DISARM");size_t before=s.rises(0);uint64_t en=0;
 s.command("ARM");s.command("ENABLE RA");for(auto e:s.edges)if(e.pin==2&&!e.high)en=e.cycle;
 check(en,"rearm physical enable absent");s.command("PULSE RA 1597444 20");s.us(30000);
 check(s.rises(0)>before,"rapid rearm never moved");uint64_t first=0;for(auto e:s.edges)if(e.pin==0&&e.high&&e.cycle>en){first=e.cycle;break;}
 check(first>=en+2048*16,"rearm skipped real enable setup interval");s.metrics["rearm_EN_to_first_STEP_us"]=double(first-en)/16;
 s.command("DISARM");s.us(1000);compareCounters(s);timing(s);
}

static void hardwareStopBoundary(Sim&s){
 boot(s);armBoth(s);s.command("PULSE DEC 312500 60000");
 uint64_t delay=26000,entryToFreeze=160;unsigned high=0,low=0;uint64_t nearRise=UINT64_MAX,nearFall=UINT64_MAX;
 // Every STOP is parsed over real emulated UART. The LF phase is adjusted at
 // single CPU-cycle resolution; no PC/register/GPIO edge is forced.
 for(unsigned trial=0;trial<80;++trial){
  s.command("PING");s.command("PULSE RA 625000 900");s.us(4000);
  std::string key=std::to_string(s.sid)+" "+std::to_string(++s.rid);s.send(key+" STOP RA");
  size_t r=s.rises(0);s.until([&]{return s.rises(0)>r;},3000,"boundary rising anchor");uint64_t anchor=0;for(auto e:s.edges)if(e.pin==0&&e.high)anchor=e.cycle;
  bool wantFall=trial>=40;int skew=int(trial%40)-20;
  uint64_t target=anchor+51200+(wantFall?4112:0);uint64_t inject=target>delay?target-delay:target;
  if(skew<0)inject-=unsigned(-skew);else inject+=unsigned(skew);
  if(inject>s.now()){s.cycles(inject-s.now());}uint64_t sent=s.now();size_t freezes=s.stopFreezes.size(),calls=s.stopCalls.size();s.send("\n");
  s.until([&]{for(auto l:s.lines)if(l.value=="DONE "+key)return true;return false;},500000,"boundary STOP reply");s.us(2000);
  uint64_t entry=0;for(size_t n=calls;n<s.stopCalls.size();++n)if(s.stopCalls[n].axis==0){entry=s.stopCalls[n].cycle;break;}
  if(entry)delay=entry-sent+entryToFreeze;
  if(s.stopFreezes.size()>freezes){auto f=s.stopFreezes[freezes];if(entry&&f.cycle>=entry)entryToFreeze=f.cycle-entry;delay=f.cycle-sent;if(f.high)++high;else++low;
   uint64_t delta=f.cycle>target?f.cycle-target:target-f.cycle;if(wantFall)nearFall=std::min(nearFall,delta);else nearRise=std::min(nearRise,delta);
  }
  size_t final=s.rises(0),d=s.rises(3);s.until([&]{return s.rises(3)>d;},5000,"RA boundary STOP stopped DEC");check(final==s.rises(0),"boundary STOP resumed/additional STEP");check(!s.pins[0],"boundary STOP left STEP HIGH");
  check(field(s.command("STATUS RA"),"pos")==s.signedPosition[0],"boundary physical rising/report mismatch");
 }
 s.metrics["STOP_boundary_LF_single_cycle_trials"]=80;s.metrics["STOP_freeze_high_samples"]=high;s.metrics["STOP_freeze_low_samples"]=low;s.metrics["STOP_min_distance_to_predicted_rise_CPUcycles"]=double(nearRise);s.metrics["STOP_min_distance_to_predicted_fall_CPUcycles"]=double(nearFall);
 check(high&&low,"boundary sweep did not cover both physical HIGH/LOW STOP");s.command("STOP MOUNT");s.us(3000);compareCounters(s);s.command("DISARM");s.us(1000);timing(s);
}

static void hardwareFallBoundary(Sim&s){
 boot(s);s.command("CONFIG SET MAX_RATE RA 700000");s.command("CONFIG SET MAX_RATE DEC 650000");s.command("CONFIG SET ACCEL RA 2000000");s.command("CONFIG SET ACCEL DEC 2000000");armBoth(s);s.command("ENABLE FOCUS");s.command("RATE FOCUS 200000");s.command("RATE RA 700000");s.command("RATE DEC -650000");
 for(unsigned i=0;i<8;++i){s.us(150000);s.command(i%3==0?"STATUS RA":i%3==1?"STATUS DEC":"PING");}
 s.command("STOP MOUNT");s.us(3000);uint64_t near=UINT64_MAX;unsigned pending=0,falls=0;
 for(auto q:s.ocPhases)if(!q.high&&q.period){++falls;near=std::min(near,std::min(q.phase,q.period-q.phase));if(q.pending)++pending;}
 check(falls>1000,"fall boundary sample insufficient");s.metrics["fall_nearest_Timer1_boundary_CPUcycles"]=double(near);s.metrics["fall_with_OCF1A_pending_samples"]=pending;s.metrics["fall_Timer1_phase_samples"]=falls;
 check(near<=32,"no actual fall within2us of Timer1 boundary");check(contains(s.command("STATUS"),"fault=NONE"),"fall-boundary workload fault");compareCounters(s);s.command("DISARM");s.us(1000);timing(s);
}
int main(int argc,char**argv){
 if(argc<3){std::cerr<<"Usage: avr-acceptance LOCAL_FIRMWARE.elf OUTPUT_PREFIX [all|smoke|smoke-bootstrap|finite|stress|stop|estop|heartbeat|negative|rx-error|reset|uart-calibration]\nSimulator only; no hardware devices opened.\n";return 2;}
 std::string mode=argc>3?argv[3]:"all";
 if(mode=="uart-calibration"){try{Sim s(argv[1],argv[2]);s.us(20000);check(!s.lines.empty()&&s.lines[0].value=="MODEL_OK","simavr UART calibration could not transmit (inspect UCSR0A)");std::cout<<"RESULT PASS uart-calibration\n";return 0;}catch(const std::exception&e){std::cerr<<"RESULT FAIL "<<e.what()<<"\n";return 1;}}
 if(mode=="smoke"){try{Sim s(argv[1],argv[2]);boot(s,false);timing(s);return 0;}catch(const std::exception&e){std::cerr<<"RESULT FAIL unpatched smoke: "<<e.what()<<"\n";return 1;}}
 std::vector<std::pair<std::string,std::function<void(Sim&)>>> cases={{"hardware-fall-boundary",hardwareFallBoundary},{"hardware-stop-boundary",hardwareStopBoundary},{"hardware-ceiling",hardwareCeiling},{"hardware-stall",hardwareStall},{"hardware-lowrate",hardwareLowRate},{"hardware-rearm",hardwareRearm},{"d42-unused",unused42},{"d42-foreign-sentinel",foreign42},{"mega-preserve",megaPreservation},{"mega-timing-fault",megaTimingFault},{"focus-numeric",focusNumeric},{"focus-concurrent",focusConcurrent},{"focus-triple",focusTripleFinite},{"focus-faults",focusFaults},{"smoke-bootstrap",smoke},{"finite",caseFinite},{"stress",stress},{"stop",stopDuringPulse},{"estop",estop},{"heartbeat",heartbeat},{"negative",negative},{"rx-error",rxError},{"reset",reset},{"zero-move",zeroMove},{"finite-stress",finiteStress},{"numeric-status",numericStatus},{"session-dedup",sessionDedup},{"short-pulses",shortPulses}};
 int failures=0,executed=0;
 for(auto& c:cases){if(mode=="base21"&&c.first.rfind("hardware-",0)==0)continue;if(mode!="all"&&mode!="base21"&&mode!=c.first)continue;++executed;try{Sim s(argv[1],std::string(argv[2])+"-"+c.first);c.second(s);std::cout<<"RESULT PASS "<<c.first<<"\n";}catch(const std::exception&e){++failures;std::cerr<<"RESULT FAIL "<<c.first<<" "<<e.what()<<"\n";}}
 if(!executed){std::cerr<<"Unknown case\n";return 2;}std::cout<<"SUMMARY cases="<<executed<<" failures="<<failures<<" UART_SIM=simavr1.6-with-documented-one-shot-UDRE-bootstrap\n";return failures?1:0;
}
