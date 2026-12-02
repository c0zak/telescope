# Mega new-pinmap: LOCAL Go BUILD/ELF/CLI PASS

Готовы host binaries нового электрического profile. Firmware1.2.1/21-case/resource gate — отдельно у Кеплера и пока PENDING; этот Go PASS не закрывает его. Никаких target/hardware действий.

| Binary | Версия | Размер, bytes | SHA256 |
|---|---|---:|---|
| mount-service | 1.2.1 | 15978598 | `5f5e0ec820b91eff028f6d1cbf6ae6dafca6f78b01f488fdb5b6ddd28514687e` |
| mountctl | 1.2.1 | 15514164 | `ab057356501f970f04d37c3dd8fe43fc0a30d21d0c0a9f658d1edfa3461584d7` |
| wasd | 0.2.2 | 38201752 | `1b3bd29329332db424b2ad02b23b2824155e14b86cd380a143313955b3d01d6f` |

Пути: `/home/codex/telescope/apps/mount-service/bin/mount-service`, `/home/codex/telescope/apps/mount-service/bin/mountctl`, `/home/codex/telescope/apps/wasd/bin/wasd`. Mutable local outputs обновлены по rootGO; старые Mega/FOCUS/UNO artifacts/raw и target files/processes не менялись.

Freeze`mega-pinmap-mount1.2.1-wasd0.2.2-030856d93bc9`;44production Go/proto/mod/sum inputs, aggregate`030856d93bc98a8577a7b15f2b7b629ecd3769842b831c495e59ea7c81689f6e`, совпали до/после каждой сборки/audit и после всех3. Build02.12.2026 21:55:43–21:55:46MSK,3.47с,все exit0,stdout/stderr пусты. Existing Go1.24.4/linuxamd64v1,trimpath/modreadonly,без новых deps/downloads.

## ELF/CLI

Mount/CLI CGO0/static ELF64 x86-64, нет PT_INTERP/DT_NEEDED/GLIBC symbol versions. WASD CGO1/Fyne2.8.3/X11,dynamic ELF64 x86-64; [ABI manifest](raw/build-current-manifest.json) PASS_HISTORICAL_ABI_PREFLIGHT against previous Megab9a14. MaximumGLIBC2.38/historical target2.39, новых сильных imports/SONAMEs и прямых GLIBCXX/CXXABI требований нет. Это не статический GUI и не target runtime proof.

Все6safe local --help/--version exit0: `mount-service 1.2.1`, `mountctl 1.2.1`, `eq3-wasd 0.2.2`. Early branches до config/identity/client/window; DISPLAY/WAYLAND_DISPLAY/XAUTHORITY удалены из environment этих процессов, private HOME/XDG directories пусты. Нормальный daemon/GUI, реальные sockets/ports не открывались.

## Firmware отдельно

FW ожидается1.2.1/proto1/INFO boardMEGA2560 с RA22/23/24,DEC25/26/27,FOCUS37/36/35/34 и constant logicD42/PL7 HIGH. Exact current ELF/HEX/21-case/resource manifest публикует Кеплер; этот владелец не пересобирает firmware и не переносит старые Mega1.2.0 metrics на новый profile.

## Evidence

- [Все3build/CLI identities](raw/build-final-binaries.json), [source manifest](raw/build-source-frozen-manifest.json).
- raw/build-mount-service-5f5e0ec820b9-*, raw/build-mountctl-ab057356501f-* и raw/build-wasd-1b3bd2932933-* — file/readelf/buildinfo/help/version/full manifests.
- [WASD ABI identity](raw/build-1b3bd2932933-manifest.json), [evidence SHA manifest](raw/build-evidence-manifest.json).
- [Environment/commands](environment.md), [deployment NOT PERFORMED](deployment.md).
