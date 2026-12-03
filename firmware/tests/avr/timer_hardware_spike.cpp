// Host executor for the isolated ELF. Actual AVR instructions and OC pin model.
#include <sim_avr.h>
#include <sim_elf.h>
#include <sim_io.h>
#include <sim_irq.h>
#include <avr_ioport.h>
#include <cstdint>
#include <iostream>
#include <stdexcept>
#include <string>
#include <vector>
struct Edge {uint64_t t; bool high; uint32_t pc;};
static void check(bool b,const char* s){if(!b)throw std::runtime_error(s);}
struct Sim {
 avr_t* a; elf_firmware_t fw{}; std::vector<Edge> edges; std::vector<uint64_t> starts; bool high=false;
 explicit Sim(const char* path){check(!elf_read_firmware(path,&fw),"ELF");a=avr_make_mcu_by_name("atmega2560");check(a&&!avr_init(a),"model");avr_load_firmware(a,&fw);a->frequency=16000000;
 avr_irq_register_notify(avr_io_getirq(a,AVR_IOCTL_IOPORT_GETIRQ('L'),4),pin,this);
 avr_irq_register_notify(avr_iomem_getirq(a,0x121,"clock-watch",AVR_IOMEM_IRQ_ALL),clockNotify,this);
 run(20000);check(get("ready"),"startup");}
 ~Sim(){avr_terminate(a);}
 static void clockNotify(avr_irq_t*,uint32_t value,void*p){auto&s=*static_cast<Sim*>(p);if((value&7)==2)s.starts.push_back(s.a->cycle);}
 static void pin(avr_irq_t*,uint32_t v,void* p){auto& s=*static_cast<Sim*>(p);bool h=v&1;if(h!=s.high){s.high=h;s.edges.push_back({s.a->cycle,h,s.a->pc});}}
 unsigned addr(const char* n){for(unsigned i=0;i<fw.symbolcount;++i)if(std::string(fw.symbol[i]->symbol)==n)return fw.symbol[i]->addr&0xffff;throw std::runtime_error(n);}
 unsigned get(const char* n){return a->data[addr(n)];}
 unsigned get16(const char* n){unsigned p=addr(n);return a->data[p]|(unsigned(a->data[p+1])<<8);}
 void set(const char* n,unsigned x){unsigned p=addr(n);a->data[p]=x&255;a->data[p+1]=x>>8;}
 void cmd(unsigned x){a->data[addr("command")]=x;run(300);}
 void run(uint64_t n){uint64_t end=a->cycle+n;while(a->cycle<end){int r=avr_run(a);check(r!=cpu_Crashed&&r!=cpu_Done,"CPU");}}
 unsigned rises()const{unsigned n=0;for(auto e:edges)n+=e.high;return n;}
 void widths(){for(size_t i=1;i<edges.size();++i)if(!edges[i].high)if(edges[i].t-edges[i-1].t<4096){std::cerr<<"WIDTH "<<edges[i].t-edges[i-1].t<<" at "<<edges[i-1].t<<".."<<edges[i].t<<" pc "<<std::hex<<edges[i].pc<<std::dec<<"\n";check(false,"short HIGH");}}
};
int main(int argc,char**argv){try{check(argc>=2,"ELF argument");
 if(argc==3&&std::string(argv[2])=="clock") {
   const unsigned counts[]={0,1,1000,65534,65535};
   for(unsigned value:counts) {
     Sim s(argv[1]);s.cmd(15);s.run(3200);s.cmd(16);s.run(32000);s.cmd(17);s.set("requested_count",value);s.cmd(18);
     unsigned prior=s.rises();s.run(32000);check(s.rises()==prior,"OC edge while clock stopped");s.cmd(19);
     std::cout<<"CLOCK count="<<value<<" before="<<s.get16("freezeBefore")<<" after="<<s.get16("freezeAfter")<<" again="<<s.get16("freezeAgain")<<" written="<<s.get16("writtenCount")<<" resumed="<<s.get16("resumedCount")<<"\n";
     check(s.get16("freezeBefore")>100,"counter running control");
     check(s.get16("freezeAfter")>=s.get16("freezeBefore")&&s.get16("freezeAfter")<=s.get16("freezeBefore")+4,"CS0 froze actual counter");
     check(s.get16("freezeAgain")==s.get16("freezeAfter"),"CS0 retains counter through long wait");
     check(s.get16("writtenCount")==value,"TCNT write while stopped readable exactly");
     check(s.get16("resumedCount")==value,"CS8 preserves counter at immediate read before next modeled clock");
     s.run(6400);check(s.rises()==prior+1,"one remaining OCR compare after resume");
     uint64_t delta=s.edges.back().t-s.starts.back();std::cout<<"RESUMED_COMPARE cycles="<<delta<<" expected=3208\n";check(delta>=3207&&delta<=3209,"remaining OCR deadline");
     s.cmd(20);s.run(16000);check(s.get("pendingBefore")==4&&s.get("pendingDuring")==4,"OCF preserved on stop");
     s.cmd(19);check(s.get("pendingAfter")==4,"OCF preserved on resume");
   }
   std::cout<<"SUMMARY CLOCK PASS\n";return 0;
 }

 {Sim s(argv[1]);s.cmd(1);s.run(16*20000);check(s.rises()>8,"PWM OC missing");s.set("requested_top",1599);s.cmd(2);s.run(16*10000);s.cmd(3);unsigned n=s.rises();s.run(16*5000);check(n==s.rises()&&!s.high,"PWM STOP");std::cout<<"PASS PWM OC/top-update/stop; edges="<<n<<" TOV="<<s.get("tov_count")<<"\n";}
 for(unsigned phase=0;phase<50;++phase){Sim s(argv[1]);s.cmd(4);s.run(phase*160);s.cmd(3);unsigned n=s.rises();s.run(16*10000);check(n==s.rises()&&!s.high,"STOP extra rising");if(s.get("edges")!=s.rises())std::cerr<<"PHASE "<<phase<<" ledger "<<s.get("edges")<<" actual "<<s.rises()<<"\n";check(s.get("edges")==s.rises(),"STOP pending position reconcile");s.widths();}
 std::cout<<"PASS normal compare SET/CLEAR STOP 50 phase offsets\n";
 {Sim s(argv[1]);s.cmd(4);s.run(3600);s.cmd(5);s.run(16*10000);check(s.rises()==1,"masked ISR repeated rising");std::cout<<"PASS masked ISR has no repeated rising\n";}
 {Sim s(argv[1]);s.cmd(4);s.cmd(5);s.run(16*100000);if(s.rises()!=1){for(auto e:s.edges)std::cerr<<"EDGE "<<e.t<<" "<<e.high<<" pc "<<std::hex<<e.pc<<std::dec<<"\n";}check(s.rises()==1,"masked compare coalescing extra rising");s.cmd(3);s.run(16*5000);check(!s.high&&s.get("edges")==1,"pending stop reconcile");s.widths();std::cout<<"PASS pending-rise STOP after100ms masked ISR; exactcount1\n";}
 {Sim s(argv[1]);s.cmd(4);s.cmd(5);s.run(16*100000);s.cmd(11);s.run(16*5000);check(s.rises()==1&&!s.high,"late ISR fall deadline wrap");s.widths();std::cout<<"PASS late riseISR reschedules fall without65536tick wait\n";}
 {Sim s(argv[1]);s.cmd(4);s.cmd(6);s.run(16*10000);check(s.rises()==1&&!s.high,"TCNT wrap");s.widths();std::cout<<"PASS compare across16bitTCNT wrap\n";}
 {Sim s(argv[1]);s.cmd(7);s.run(16*100000);check(s.rises()==1&&s.high,"Normal SET control acrosswrap");s.cmd(8);s.run(16*100000);check(s.rises()==1&&s.high,"Normal SET OCRupdate control");std::cout<<"PASS independentNormalSET acrosswrap+OCRwrite noCLEAR\n";}
 {Sim s(argv[1]);s.cmd(9);s.run(16*100000);check(s.rises()==1&&!s.high,"Normal CLEAR control acrosswrap");s.cmd(8);s.run(16*100000);check(s.rises()==1&&!s.high,"Normal CLEAR OCRupdate control");std::cout<<"PASS independentNormalCLEAR acrosswrap+OCRwrite noSET\n";}
 {Sim s(argv[1]);s.cmd(12);check(s.get("gpioResult")==15,"GPIO output high/low/PINtoggle/pullup");s.cmd(13);auto* pin=avr_io_getirq(s.a,AVR_IOCTL_IOPORT_GETIRQ('B'),0);avr_raise_irq(pin,0);s.cmd(14);check(!s.get("gpioRead"),"GPIO external LOW");avr_raise_irq(pin,1);s.cmd(14);check(s.get("gpioRead")==1,"GPIO external HIGH");std::cout<<"PASS independentGPIO output0/1 PINtoggle pullup external0/1\n";}
 std::cout<<"SUMMARY PASS\n";return 0;
 }catch(const std::exception&e){std::cerr<<"FAIL "<<e.what()<<"\n";return 1;}}
