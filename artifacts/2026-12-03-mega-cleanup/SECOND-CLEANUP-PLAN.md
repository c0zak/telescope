# Second cleanup — proposed only

First snapshot exists: `d4396d2393add0c80ca8fbec93664a14697a6580`. Approved core deletion completed; exact results are in [second-core-deleted.json](raw/second-core-deleted.json). The nine reviewed historic directories are now removed after Henrietta links READY and root GO; see [historical deletion manifest](raw/second-historic-deleted.json). No second commit yet. Exact bounded roots/files and per-file hashes are in [second-delete-proposed.json](raw/second-delete-proposed.json). Apparent-byte sum: **1688284293**; filesystem block recovery may differ.

Remove only after root GO: local firmware/.build; stopped ESP SDK/tools; its isolated PDF-renderer venv/wheel cache; generated toolkit/test/probe executable outputs; reproducible apps/*/bin outputs; the exact nine obsolete AVR sources/harness outputs listed by Kepler/root. Preserve source/module dependencies, active Mega harness, all native tests, protocols/tools, current WIP candidate and failed-test evidence. Arduino and protobuf local tools and system packages are outside cleanup scope. No target/jumper deletion or access.

App output identities are preserved in committed artifacts/2026-12-02-mega-pinmap/raw/build-final-binaries.json and camera-split-fixes/raw/abi-summary.json; exact current hashes also appear in this manifest. Local readable /proc exe scan found no telescope executables and local fuser was unavailable; installed lsof and fresh /proc exe/cwd/fd/maps checks found no visible references immediately before deletion. No process may be killed. App source remains rebuildable.

Dependencies: current Makefile produces firmware/.build/native outputs; current run-mega.sh compiles the retained mega_pinmap_acceptance.cpp into firmware/.build/mega-pinmap-avr. Obsolete run.sh/acceptance harness is deliberately removed only under the separate approved scope; Kepler owns replacement wrapper documentation. firmware-probe source remains in firmware/tools/firmware-probe and can rebuild its removed executable. Renderer outputs (official schematic PDF/PNG/SVG) remain in committed ESP artifacts unless later root/Henrietta specifically archives/removes those directories.

Old artifact directories were selected by Henrietta and approved by root; their complete tracked contents were verified as blobs in the first snapshot before removal. Current candidate WIP images/source bindings, latest pinplan, 1.2.1 unclassified failure logs, and live camera evidence remain protected.

FIRST whitespace limitation: full staged diff-check returned2406 whitespace warnings entirely in raw artifact outputs/CRLF HEX. Outside artifacts the source check passed. Root explicitly approved keeping exact evidence bytes/hashes; nothing was normalized. A snapshot is not a new successful release/test claim.

## Completed approved cleanup

Core roots/files:22 entries,1,688,284,293apparent bytes removed;98tracked blobs verified in FIRST. Post-verification firmware build cache:162,744bytes removed after saved test.sh PASS. Historic directories:9 roots,18131487apparent bytes removed;1545 FIRST blobs verified. No process killed, target access, system package change, network operation or Git history rewrite. Current 1.2.1 WIP candidate remains preserved; this cleanup does not resolve its resource/WASD gates or implement the new pinmap.
