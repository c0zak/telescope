# Camera-split fixes: final binary ABI preflight

Current binary: `/home/codex/telescope/apps/camera-split/bin/camera-split`.

SHA256: `afe38295a68dc18fe28758a0ad46144d65a14ff2adec97d77b05181b42afbdb5`.
Size: 32662632 bytes (31.15 MiB).

Build information confirms Go1.24.4 linux/amd64, CGO_ENABLED=1, GOAMD64=v1, X11 tag, Fyne2.8.3. The source now includes the background worker via AF_UNIX, process locking, framed JSON and the root output-preparation helper. This report checks the actual executable; it does not exercise those features.

## Result

ABI preflight passes: all112 imported GLIBC symbol/version pairs exactly match the previously verified executable `8e5dea0b697ad3713613022d58df90dce4807b739a43f90f42025fca4be56f3f`. The direct DT_NEEDED list remains `libGL.so.1`, `libm.so.6`, `libc.so.6`. Maximum requirement is GLIBC_2.38, supported by jumperglibc2.39. No GLIBCXX/CXXABI requirement or direct libstdc++ dependency appears.

The existing read-only target audit verified those112 imported symbol/version pairs,15 GL/X11 runtime SONAMEs, the interpreter and glXGetProcAddress. Since exact imports and needed libraries are unchanged, that verification applies to this executable without a new SSH batch. No packages, driver/module operations, remote changes or device opens were performed in this check.

This is a static ABI preflight, not proof of target GUI/camera behavior or successful execution of the root helper. The coordinator and Galileo own the currently authorized runtime checks. CPU/preview/worker functional tests belong to Cassini and Halley.

## Evidence and reproduction

Previous audit, retained unchanged as history: [build audit](../2026-12-01-camera-split-build/binary-compatibility.md).

Current exact comparison: [abi-summary.json](raw/abi-summary.json).

Current raw output: [objdump](raw/abi-objdump.txt), [dynamic section](raw/abi-dynamic.txt), [versions](raw/abi-versions.txt), [build information](raw/abi-buildinfo.txt), [file identity](raw/abi-file.txt).

```sh
sha256sum apps/camera-split/bin/camera-split
stat -c '%n %s bytes' apps/camera-split/bin/camera-split
objdump -T apps/camera-split/bin/camera-split
readelf -W -d apps/camera-split/bin/camera-split
readelf -W -V apps/camera-split/bin/camera-split
go version -m apps/camera-split/bin/camera-split
```

The checksum was verified again after generating the report and remained unchanged.
