// Resource-only companion. Reuses Halley's calibrated public Sim without changing it.
// This executable accepts local AVR ELFs only and never opens hardware or networking.
#define main eq3_functional_acceptance_main
#include "mega_pinmap_acceptance.cpp"
#undef main
#include <iomanip>

struct CpuWindow {
 uint64_t start=0,end=0,irqUnion=0,irqSum=0,timer1Count=0,timer1Cycles=0,timer1FullCycles=0,timer1Max=0,timer1LatencyMax=0,allMax=0;
 std::map<unsigned,uint64_t> count,total,maximum;
};
static CpuWindow windowStats(const Sim& s,uint64_t start,uint64_t end){
 CpuWindow w;w.start=start;w.end=end;
 std::vector<std::pair<uint64_t,uint64_t>> spans;
 for(const auto& q:s.allIrqs){
  const uint64_t stop=q.start+q.duration;
  if(q.start>=end||stop<=start)continue;
  const uint64_t clipped=std::min(stop,end)-std::max(q.start,start);
  spans.push_back({std::max(q.start,start),std::min(stop,end)});w.irqSum+=clipped;w.total[q.vector]+=clipped;
  if(q.start>=start&&q.start<end){++w.count[q.vector];w.maximum[q.vector]=std::max(w.maximum[q.vector],q.duration);w.allMax=std::max(w.allMax,q.duration);}
 }
 std::sort(spans.begin(),spans.end());uint64_t left=0,right=0;
 for(auto p:spans){if(p.first>right){w.irqUnion+=right-left;left=p.first;right=p.second;}else right=std::max(right,p.second);}w.irqUnion+=right-left;
 for(auto q:s.irqSamples){if(q.start>=start&&q.start<end){++w.timer1Count;w.timer1FullCycles+=q.duration;w.timer1Max=std::max(w.timer1Max,q.duration);w.timer1LatencyMax=std::max(w.timer1LatencyMax,q.entryLatency);}if(q.start<end&&q.start+q.duration>start)w.timer1Cycles+=std::min(q.start+q.duration,end)-std::max(q.start,start);}
 return w;
}
static double edgeHz(const Sim& s,unsigned pin,uint64_t start,uint64_t end){
 std::vector<uint64_t> rises;for(auto e:s.edges)if(e.pin==pin&&e.high&&e.cycle>=start&&e.cycle<end)rises.push_back(e.cycle);
 check(rises.size()>20,"insufficient plateau edges");return double(rises.size()-1)*16000000.0/double(rises.back()-rises.front());
}
static void cpuWorkload(Sim& s){
 boot(s);s.command("CONFIG SET ACCEL RA 2000000");s.command("CONFIG SET ACCEL DEC 2000000");s.command("CONFIG SET ACCEL FOCUS 2000000");armBoth(s);s.command("ENABLE FOCUS");
 s.command("RATE RA 625000");s.command("RATE DEC -312500");s.command("RATE FOCUS 200000");
 // Same bounded warmup and keepalive in both profiles; no timing assumptions from wall clock.
 for(unsigned i=0;i<5;++i){s.command("PING");s.us(100000);}
 const uint64_t start=s.now(),end=start+800000ULL*16;const char* queries[]={"PING","STATUS RA","STATUS DEC","STATUS FOCUS","STATUS"};
 s.minSP=s.avr->ramend;s.metrics["max_STATUS_terminal_from_LF_injection_us"]=0;s.metrics["max_command_terminal_from_LF_injection_us"]=0;
 uint64_t maxScheduleLate=0;unsigned sent=0;
 for(unsigned slot=0;slot<8;++slot){const uint64_t scheduled=start+slot*100000ULL*16;if(s.now()<scheduled)s.cycles(scheduled-s.now());maxScheduleLate=std::max(maxScheduleLate,s.now()-scheduled);check(s.now()<end,"paced request overran measurement window");s.command(queries[slot%5]);++sent;}
 check(s.now()<end,"paced request response exceeded measurement window");s.cycles(end-s.now());const uint16_t windowMinSP=s.minSP;const uint64_t focusAtEnd=s.focusTransitions;const double windowStatusMax=s.metrics["max_STATUS_terminal_from_LF_injection_us"];
 // Complete an in-flight boundary ISR before reading interval records, outside the measurement.
 s.us(2000);const auto w=windowStats(s,start,end);const double ra=edgeHz(s,0,start,end),dec=edgeHz(s,3,start,end);
 std::vector<uint64_t> focus;for(auto e:s.focusEdges)if(e.second&&e.first>=start&&e.first<end)focus.push_back(e.first);
 check(focus.size()>20,"insufficient FOCUS phases");const double fhz=double(focus.size()-1)*16000000.0/(focus.back()-focus.front());
 check(std::fabs(ra-625)<625*.02&&std::fabs(dec-312.5)<312.5*.02,"default mount plateau mismatch");check(std::fabs(fhz-200)<4&&!s.focusInvalid,"FOCUS rate/phase mismatch");
 const auto active=s.command("STATUS");check(contains(active,"fault=NONE"),"fault in CPU workload: "+active);
 s.command("STOP ALL");s.us(20000);compareCounters(s);s.command("DISARM");s.us(1000);safePins(s);check(!s.focusMask,"FOCUS not released after cleanup");
 std::ofstream f(s.prefix+"-cpu.json");f<<std::setprecision(12);
 f<<"{\n  \"status\": \"DEFAULT_WORKLOAD_PASS\",\n  \"baseline\": "<<(s.baseline?"true":"false")<<",\n  \"window_start_cycle\": "<<start<<",\n  \"window_end_cycle\": "<<end<<",\n  \"window_cycles\": "<<end-start<<",\n  \"paced_requests\": "<<sent<<",\n  \"request_period_us\": 100000,\n  \"max_request_schedule_lateness_us\": "<<double(maxScheduleLate)/16<<",\n  \"irq_union_cycles\": "<<w.irqUnion<<",\n  \"irq_sum_cycles\": "<<w.irqSum<<",\n  \"irq_share_percent\": "<<100.0*w.irqUnion/(end-start)<<",\n  \"timer1_entries\": "<<w.timer1Count<<",\n  \"timer1_total_cycles_clipped\": "<<w.timer1Cycles<<",\n  \"timer1_mean_cycles\": "<<(w.timer1Count?double(w.timer1FullCycles)/w.timer1Count:0)<<",\n  \"timer1_max_cycles\": "<<w.timer1Max<<",\n  \"timer1_max_pending_to_entry_cycles\": "<<w.timer1LatencyMax<<",\n  \"all_observed_irq_max_cycles\": "<<w.allMax<<",\n  \"ra_observed_hz\": "<<ra<<",\n  \"dec_observed_hz\": "<<dec<<",\n  \"focus_observed_halfsteps_per_s\": "<<fhz<<",\n  \"focus_transitions_at_window_end\": "<<focusAtEnd<<",\n  \"static_sram_bytes\": "<<s.fw.datasize+s.fw.bsssize<<",\n  \"minimum_observed_sp_in_window\": "<<windowMinSP<<",\n  \"observed_stack_bytes_in_window\": "<<s.avr->ramend-windowMinSP<<",\n  \"observed_stack_to_static_margin_in_window\": "<<int(windowMinSP)-int(s.avr->ioend+1+s.fw.datasize+s.fw.bsssize)<<",\n  \"max_STATUS_terminal_from_LF_us\": "<<windowStatusMax<<",\n  \"fault\": \"NONE\",\n  \"observed_irq_vectors\": {";
 bool first=true;for(auto p:w.count){if(!first)f<<",";first=false;f<<"\n    \""<<p.first<<"\": {\"entries\": "<<p.second<<", \"cycles\": "<<w.total.at(p.first)<<", \"max_cycles\": "<<w.maximum.at(p.first)<<"}";}f<<"\n  },\n  \"interpretation\": \"IRQ occupancy only; foreground busy-loop is not idle CPU; simulation observation, not physical WCET\"\n}\n";
 check(w.timer1Count>0,"no Timer1 observations");check(w.irqUnion==w.irqSum,"nested IRQ overlap: per-vector sum cannot be treated as occupied time");
 std::cout<<"CPU_DEFAULT_PASS baseline="<<s.baseline<<" irq_percent="<<100.0*w.irqUnion/(end-start)<<" timer1_max="<<w.timer1Max<<" all_irq_max="<<w.allMax<<" RA_Hz="<<ra<<" DEC_Hz="<<dec<<" FOCUS_Hz="<<fhz<<"\n";
}
int main(int argc,char**argv){try{check(argc==4,"usage: cpu-comparison LOCAL.elf OUTPUT_PREFIX baseline|current");const std::string mode=argv[3];check(mode=="baseline"||mode=="current","invalid profile mode");Sim s(argv[1],argv[2],mode=="baseline");cpuWorkload(s);return 0;}catch(const std::exception&e){std::cerr<<"CPU_COMPARISON_FAIL "<<e.what()<<"\n";return 1;}}
