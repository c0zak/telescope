# Mega2560R3: local Go BUILD/ELF/CLI PASS

Готовы только host binaries. **Отдельный frozen Mega firmware/resource gate теперь закрыт20/20synthetic PASS по handoff координатора; Go build не подменяет эти измерения.** Никаких target/runtime/hardware действий.

| Binary | Версия | Размер, bytes | SHA256 |
|---|---|---:|---|
| mount-service | 1.2.0 | 15978598 | `6675b2df346cc78b0d76bbee6b834375b0895051398e920660d2496dccf8f858` |
| mountctl | 1.2.0 | 15514164 | `dea9d4306ea28350eafdeb432b58517a7b3393e28d4fb675c14135ef1f9ed230` |
| wasd | 0.2.1 | 38201752 | `b9a14f7757c3b92570a9e60d753b7e843be079d652b4dc0616c83a0d9c19fb0e` |

Пути: `/home/codex/telescope/apps/mount-service/bin/mount-service`, `/home/codex/telescope/apps/mount-service/bin/mountctl`, `/home/codex/telescope/apps/wasd/bin/wasd`. Локальные mutable bin outputs обновлены по rootGO; старые FOCUS/UNO/release artifacts/raw и target files/processes не менялись.

## Exact source и сборка

Freeze`mega-mount1.2.0-wasd0.2.1-4c7150c26b20`;44production Go/proto/mod/sum inputs, aggregate`4c7150c26b20b3ef44db9be9f1bbf5c0f7b5645f34d6501cb8653123bb7d201c`, совпали до/после каждой сборки/audit и после всех3. Изменённый count44 вместо предыдущих43 включает новый source file, не исключённый ради старого числа. Build02.12.2026 21:14:36–21:14:39MSK,3.44с,все exit0,stdout/stderr пусты. Go1.24.4 linux/amd64v1,trimpath/modreadonly, существующие pinned deps, без downloads/нового toolchain.

## ELF и безопасные help/version

Mount Service/mountctl:CGO0/static ELF64 x86-64, нет PT_INTERP/DT_NEEDED/GLIBC symbol versions. Runtime Go/protoc/CGO libraries не требуются при дальнейшем разрешённом target запуске; сам запуск здесь не проверялся.

WASD:CGO1/Fyne2.8.3/X11,dynamic ELF64 x86-64. [ABI manifest](raw/build-current-manifest.json): PASS_HISTORICAL_ABI_PREFLIGHT against previous FOCUS39bf50; maximumGLIBC2.38/historical target2.39, новых сильных imports/SONAMEs нет, прямых GLIBCXX/CXXABI требований нет. Это не static GUI и не текущий target proof.

Все6локальных --help/--version exit0: `mount-service 1.2.0`, `mountctl 1.2.0`, `eq3-wasd 0.2.1`. Branches ранние до config/identity/client/window; DISPLAY/WAYLAND_DISPLAY/XAUTHORITY удалены из environment этих процессов, private HOME/XDG directories пусты. Обычный daemon, GUI, реальные sockets/ports не открывались.

## Firmware отдельно

FW1.2.0/proto1/INFO boardMEGA2560 получена frozen handoff с20/20actual AVR simulation PASS. Exact Mega ELF/HEX/resource ссылки и ограничения приведены ниже; этот владелец не пересобирал/не измерял firmware. Старый Uno1.1 ELF71eb/HEX09436 сохранён как immutable baseline; его Flash/SRAM/timing не переносятся на Mega.

## Доказательства

- [Все3build/CLI identities](raw/build-final-binaries.json), [source manifest](raw/build-source-frozen-manifest.json).
- raw/build-mount-service-6675b2df346c-*, raw/build-mountctl-dea9d4306ea2-* и raw/build-wasd-b9a14f7757c3-* — file/readelf/buildinfo/help/version/full manifests.
- [WASD ABI identity](raw/build-b9a14f7757c3-manifest.json), [evidence SHA manifest](raw/build-evidence-manifest.json).
- [Environment/commands](environment.md), [deployment NOT PERFORMED](deployment.md).

## Финальный Mega firmware handoff — PREPARED / SYNTHETIC PASS

Координатор передал frozen firmware1.2.0/proto1/INFO boardMEGA2560 после20/20actual AVR simulation PASS и независимой проверки Веры. Этот build owner не повторял сборку или измерения.

- ELF SHA256:`8820579e86ff5789e1403d28153ef6f92005460ad93fb1fb8b0120854df6170d`.
- Application HEX SHA256:`fa89d27ff6c16bb576f3646b11fa6350b3cbef0f6538f60fc2b25f81d620c7ec`.
- [Firmware release manifest](raw/firmware-release-manifest.json), [AVR release summary](raw/firmware-avr-release-summary.json).
- Flash30848bytes; staticSRAM1260/8192bytes; observed stack421bytes и минимальный observed stack-to-static gap6510bytes.
- Максимальный observed ISR1477/2048cycles относится к injected-fault path; максимальный STATUS406.613ms. Это SYNTHETIC measurements, не WCET и не физическое аппаратное подтверждение.

Галлей отдельно завершил все6Go module tests/race/vet PASS на неизменном85-file Go/proto/config manifest. Production44inputs и все3готовых Go binaries остались неизменными; rebuild не нужен и не выполнялся. Ранний PENDING firmware reference в raw/build-final-binaries.json отражает момент Go build до этого handoff и сохранён как история.

**Итог: firmware и host artifacts подготовлены и синтетически проверены; deployment/hardware NOT PERFORMED.** Никаких SSH, staging, устройств, reset/flash или реальных GUI/движений. Для будущего аппаратного этапа требуется новое явное GO пользователя.
