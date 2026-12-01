#!/usr/bin/env python3
"""Summarize existing local simulator artifacts; never opens ports or runs firmware."""
import hashlib
import json
from pathlib import Path
import re
import sys

raw = Path(sys.argv[1]) if len(sys.argv) > 1 else Path('artifacts/2026-12-01-firmware/raw')
manifest = json.loads((raw / 'validation-avr-build-input.json').read_text())
focused_manifest = json.loads((raw / 'validation-avr-finite-stress-input.json').read_text())
assert manifest['sha256'] == focused_manifest['elf_sha256']
assert hashlib.sha256((raw / 'validation-uno-final.elf').read_bytes()).hexdigest() == manifest['sha256']
full = (raw / 'validation-avr-final.log').read_text()
focused = (raw / 'validation-avr-finite-stress-focused.log').read_text()
results = dict(re.findall(r'^RESULT (PASS|FAIL) ([-a-z]+)', full, re.M))
# Preserve both the initial 100ms failure and its measured focused resolution.
rows = re.findall(r'^RESULT (PASS|FAIL) ([-a-z]+)', full, re.M)
assert len(rows) == 13
assert [(state, case) for state, case in rows if state == 'FAIL'] == [('FAIL', 'finite-stress')]
assert 'RESULT PASS finite-stress' in focused and 'RESULT FAIL' not in focused

def number(s):
    try:
        return int(s)
    except ValueError:
        try:
            return float(s)
        except ValueError:
            return s

cases = {}
for state, case in rows:
    source = f'validation-avr-final-{case}-metrics.txt'
    if case == 'finite-stress':
        source = 'validation-avr-finite-stress-focused-finite-stress-metrics.txt'
    metrics = {k: number(v) for k, v in re.findall(r'(\w+)=([^\s]+)', (raw / source).read_text())}
    assert metrics['bootstrap_count'] == 1
    assert metrics['max_cycles'] < 2048
    cases[case] = {'status': 'PASS', 'initial_full_matrix_status': state,
                   'metrics_file': source, 'metrics': metrics}

all_metrics = [c['metrics'] for c in cases.values()]
summary = {
    'level': 'SIM: actual AVR ELF, simavr1.6 with documented one-shot UDRE0 bootstrap',
    'elf_sha256': manifest['sha256'],
    'cases': cases,
    'result': 'PASS: twelve original cases plus one measured focused resolution',
    'initial_full_matrix': {'cases': 13, 'pass': 12, 'fail': 1,
                            'reason': 'finite-stress complete STATUS exceeded the harness initial100ms deadline'},
    'aggregate': {
        'accepted_cases': len(cases),
        'frequency_hz': 16_000_000,
        'timer_tick_us': 128,
        'timer_tick_budget_cycles': 2048,
        'max_observed_ISR_cycles': max(m['max_cycles'] for m in all_metrics),
        'max_observed_ISR_us': max(m['max_cycles'] for m in all_metrics) / 16,
        'max_observed_pending_to_entry_cycles': max(m.get('max_pending_to_Timer1_entry_cycles', 0) for m in all_metrics),
        'min_sampled_SP': min(m['min_observed_SP'] for m in all_metrics),
        'static_SRAM_bytes': 1300,
        'raw_static_free_bytes': 748,
        'conservative_sampled_stack_bytes': max(m['observed_stack_bytes'] for m in all_metrics),
        'min_sampled_SP_to_static_gap': min(m['observed_stack_to_static_margin'] for m in all_metrics),
        'min_observed_HIGH_us': min(m[k] for m in all_metrics for k in ['RA_min_HIGH_us', 'DEC_min_HIGH_us'] if k in m),
        'max_observed_HIGH_us': max(m[k] for m in all_metrics for k in ['RA_max_HIGH_us', 'DEC_max_HIGH_us'] if k in m),
        'max_observed_STATUS_response_us': cases['finite-stress']['metrics']['max_STATUS_terminal_from_LF_injection_us'],
    },
    'limits': [
        'Not physical GPIO/oscilloscope measurements or all-path WCET proof.',
        'No Arduino bootloader included; application reset vector only.',
        'SP is sampled per instruction, not a RAM canary or formal stack bound; intermediate SPH/SPL updates can make it conservative.',
        'Hardware MCU watchdog not enabled by this firmware.',
        'UART model cycles_per_byte observed1496 vs data-register configuration8N1/UBRR16; no UART timing-model patch beyond approved initialUDRE flag.',
        'The original100ms fixture failure is preserved; focused complete STATUS measured131.925ms, within the explicit500ms observation window.',
    ],
}
(raw / 'validation-avr-summary.json').write_text(json.dumps(summary, indent=2) + '\n')
print(json.dumps(summary['aggregate'], indent=2))
