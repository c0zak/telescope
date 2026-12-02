#!/usr/bin/env python3
"""Local, read-only ELF audit. Never builds or executes WASD or uses SSH."""
import argparse
import datetime
import hashlib
import json
import os
from pathlib import Path
import re
import subprocess


def digest(path):
    return hashlib.sha256(path.read_bytes()).hexdigest()


def undefined_symbols(output):
    result = set()
    for line in output.splitlines():
        fields = line.split()
        if '*UND*' not in fields:
            continue
        index = fields.index('*UND*')
        if 'w' in fields[:index]:
            continue
        result.add((fields[-2].strip('()'), fields[-1]))
    return result


def number(value):
    return tuple(map(int, value.split('.')))


def main():
    parser = argparse.ArgumentParser(description=__doc__)
    parser.add_argument('--binary', required=True, type=Path)
    parser.add_argument('--expected-sha256', required=True)
    parser.add_argument('--source-freeze-id', required=True,
                        help='Coordinator supplied freeze label; does not itself grant permission.')
    parser.add_argument('--target-glibc', default='2.39')
    args = parser.parse_args()
    if not re.fullmatch(r'[0-9a-f]{64}', args.expected_sha256):
        parser.error('expected SHA256 must be 64 lowercase hex characters')
    binary = args.binary.resolve(strict=True)
    assert binary.is_file()
    assert digest(binary) == args.expected_sha256, 'binary differs from frozen handoff'
    raw = Path(__file__).resolve().parent
    artifact = raw.parent
    project = Path('/home/codex/telescope')
    historical = project/'artifacts/2026-12-02-wasd/focus-fix/raw'
    baseline = json.loads((historical/'build-current-manifest.json').read_text())
    baseline_symbols = undefined_symbols((historical/'build-978e4e43c76e-symbols.txt').read_text())
    previous_sonames = {
        'libGL.so.1', 'libm.so.6', 'libc.so.6', 'libGLdispatch.so.0', 'libGLX.so.0',
        'libX11.so.6', 'libxcb.so.1', 'libXau.so.6', 'libXdmcp.so.6',
        'libXcursor.so.1', 'libXrandr.so.2', 'libXinerama.so.1', 'libXi.so.6',
        'libXxf86vm.so.1', 'libX11-xcb.so.1',
    }
    prefix = 'build-'+args.expected_sha256[:12]
    commands = {
        'file': ['file', str(binary)],
        'header': ['readelf', '-W', '-h', str(binary)],
        'program': ['readelf', '-W', '-l', str(binary)],
        'dynamic': ['readelf', '-W', '-d', str(binary)],
        'versions': ['readelf', '-W', '-V', str(binary)],
        'symbols': ['objdump', '-T', str(binary)],
        'buildinfo': ['go', 'version', '-m', str(binary)],
    }
    outputs = {}
    for label, command in commands.items():
        completed = subprocess.run(command, capture_output=True, text=True, timeout=15,
                                   env={**os.environ, "GOTOOLCHAIN": "local",
                                        "GOPROXY": "off", "GOWORK": "off"})
        output = completed.stdout+completed.stderr
        (raw/(prefix+'-'+label+'.txt')).write_text(output)
        assert completed.returncode == 0, (label, completed.returncode, output)
        outputs[label] = output
    imports = undefined_symbols(outputs['symbols'])
    glibc = sorted({version.removeprefix('GLIBC_') for version, _ in imports
                    if re.fullmatch(r'GLIBC_[0-9.]+', version)}, key=number)
    needed = sorted(set(re.findall(r'Shared library: \[([^\]]+)\]', outputs['dynamic'])))
    new_imports = sorted(imports-baseline_symbols)
    new_sonames = sorted(set(needed)-previous_sonames)
    interpreter = re.findall(r'Requesting program interpreter:\s*([^\]]+)', outputs['program'])
    assert digest(binary) == args.expected_sha256, 'binary changed during audit'
    blockers = []
    if glibc and number(glibc[-1]) > number(args.target_glibc):
        blockers.append('GLIBC requirement exceeds historical target version')
    if interpreter != ['/lib64/ld-linux-x86-64.so.2']:
        blockers.append('unexpected or absent native GUI interpreter')
    info = outputs['buildinfo']
    for setting in ['CGO_ENABLED=1', 'GOOS=linux', 'GOARCH=amd64', 'GOAMD64=v1']:
        if setting not in info:
            blockers.append('missing expected setting: '+setting)
    if 'fyne.io/fyne/v2\tv2.8.3' not in info:
        blockers.append('Fyne version differs from chosen toolkit')
    if 'X86-64' not in outputs['header']:
        blockers.append('unexpected ELF machine')
    status = ('BLOCKED' if blockers else
              'PENDING_NEW_ABI_EVIDENCE' if new_imports or new_sonames else
              'PASS_HISTORICAL_ABI_PREFLIGHT')
    result = {
        'status': status,
        'checked_at_utc': datetime.datetime.now(datetime.timezone.utc).isoformat(),
        'source_freeze_id': args.source_freeze_id,
        'binary': str(binary),
        'bytes': binary.stat().st_size,
        'sha256': args.expected_sha256,
        'target_glibc_historical': args.target_glibc,
        'max_glibc_required': glibc[-1] if glibc else None,
        'glibc_required_versions': glibc,
        'glibcxx_cxxabi_requirements': sorted({v for v, _ in imports
                                              if v.startswith(('GLIBCXX_', 'CXXABI_'))}),
        'needed': needed,
        'interpreter': interpreter,
        'all_strong_imports': sorted(imports),
        'new_strong_imports_vs_verified_release_baseline': new_imports,
        'new_needed_vs_historical_15_target_sonames': new_sonames,
        'blockers': blockers,
        'baseline_sha256': baseline['sha256'],
        'raw_prefix': prefix,
        'scope': 'local read-only ELF/buildinfo audit; binary not executed; no SSH',
        'limits': [
            'Previous WASD978e4 exact ELF and target CLI ABI evidence only; not a new target inventory.',
            'GLFW dlopen/X11/GL vendor paths need GUI/runtime evidence beyond DT_NEEDED.',
            'No help/version, GUI, API, Serial or physical movement executed by this script.',
            'Toolkit event gate and final WASD UI validation are separate evidence.',
        ],
    }
    encoded = json.dumps(result, indent=2)+'\n'
    (raw/(prefix+'-manifest.json')).write_text(encoded)
    (raw/'build-current-manifest.json').write_text(encoded)
    print(encoded)
    return 1 if blockers else 2 if new_imports or new_sonames else 0


if __name__ == '__main__':
    raise SystemExit(main())
