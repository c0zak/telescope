# ESP32-C6 local development environment — preflight/install plan

Status: **STOPPED at user request: only the pin plan is in scope now. LOCAL TOOLCHAIN PARTIAL, NOT READY.** No further downloads/install/build are running. The owned idf_tools process was interrupted with SIGINT and exited130. Existing partial caches/logs are preserved; nothing resumes automatically.

Completed: planned apt install (10new/0upgrade/0remove); official ESP-IDF6.1.1 source archive downloaded, SHA256 verified, extracted719,947,827bytes and16symlinks restored; C6 GDB archive43,045,928bytes downloaded/extracted. RISC-V GCC download stopped partway (exact cached bytes in raw/toolchain-stop-status.json). Remaining compiler/tools and Python environment were not completed. No firmware/project generation/build, no SSH, USB/Serial/reset or target installation. An additional PDF-renderer installation was proposed but not authorized and was not started.

The remaining text is the **reviewed historical installation plan**, not a completion claim. Do not execute it until the user expands scope again.

## Existing environment

Debian 13 amd64, Python 3.13.5; python3-venv installed, venv/ensurepip available. pip, CMake, Ninja, ESP-IDF, esptool and riscv32-esp-elf are absent from PATH. Existing GCC/G++14 and Go1.24.4 are retained. Git/curl/tar/xz exist; unzip does not, so Python zipfile can extract the SDK. No ~/.espressif or ~/esp was found. Approximately20GiB free on the root filesystem at preflight. Existing Arduino AVR tools are unrelated to ESP32-C6 and will not be reused.

## Choice and bounded footprint

Choose official ESP-IDF **v6.1.1**, current stable release published2026-11-16, with its prescribed C6 compiler. Its source Python-version checker accepts Python>=3.10, including installed3.13; dependency-wheel resolution has not yet been attempted, so compatibility of every Python dependency is not claimed before installation.

Use the **full release asset**, not GitHub-generated source archives. Espressif says the release asset contains .git and all submodules. Extracted vendor SDK is treated as fixed input: no git clone/fetch/pull/checkout/submodule-update commands. Official older v5.5.6 full archive is2,146,536,906bytes versus327,907,855bytes for6.1.1, so it is not the smaller archive option.

SDK: `esp-idf-v6.1.1.zip`,327,907,855bytes; official release SHA256:
`07572e75dd4ea96aea493af1614f3314ea90c5e205259b485d2c809e8d45986d`.

C6-required Linux-amd64 tool downloads from version-pinned official tools.json:

| Tool | Version | Download bytes |
|---|---|---:|
| riscv32-esp-elf-gdb | 17.1_20260402 | 43045928 |
| riscv32-esp-elf | esp-15.2.0_20251204 | 393927372 |
| openocd-esp32 | v0.12.0-esp32-20260831 | 2677335 |
| esp-rom-elfs | 20260528 | 4902355 |
| esp-clangd | esp-21.1.3_20260408 | 17077740 |

The official export checks require these C6 tools; retaining the small GDB/OpenOCD/clangd components avoids bypassing that check. No Xtensa compiler, esp-clang compiler (417MB), QEMU, other-target compilers, Arduino-ESP SDK or ESP-IDF desktop installer is planned. OpenOCD is a local executable only: it is not run against hardware and installs no target service/udev changes.

SDK+tools exact archive total: **789538585bytes**. Core Python packages are estimated50–150MB additional download, not measured/resolved yet. Total estimate including apt is0.9–1.0GB. Installed SDK+toolchain+venv estimate4–6GB plus download archives; these are planning estimates, not measured unpacked sizes. Stop and report if dependency resolution introduces a much larger download or unsupported Python; do not silently install another Python or all target tools.

APT simulation: `cmake ninja-build gperf flex bison`, `--no-install-recommends`,10new packages,0upgraded,0removed;17.0MB archives,61.5MB installed. CMake3.31.6-2, Ninja1.12.1-1, gperf3.2.1-1, flex2.6.4-8.2+b4, bison3.8.2+dfsg-1+b2. Additional libs are new CMake dependencies, not replacements/upgrades. Exact plan in raw/toolchain-apt-plan.txt. No apt update is needed to resolve this plan. No network-related packages/settings are part of it. System pip/python-dev/libssl-dev/libffi-dev are not planned unless a specific required wheel/build failure justifies them.

## Planned commands after root review

Run from /home/codex/telescope, using a local tools directory excluded from project source. No shell-profile or global environment writes:

```sh
sudo -n apt-get install --no-install-recommends cmake ninja-build gperf flex bison
mkdir -p .local-tools/esp32-c6/downloads .local-tools/esp32-c6/sdk .local-tools/esp32-c6/tools
curl -fL --retry 2 -o .local-tools/esp32-c6/downloads/esp-idf-v6.1.1.zip https://github.com/espressif/esp-idf/releases/download/v6.1.1/esp-idf-v6.1.1.zip
# Verify SHA256 against the exact release hash above BEFORE extracting.
# Inspect ZIP member paths/expanded size and extract with Python zipfile into sdk/.
# Resolve actual extracted root before setting IDF_PATH; do not assume archive root.
export IDF_TOOLS_PATH=/home/codex/telescope/.local-tools/esp32-c6/tools
export IDF_PATH=/home/codex/telescope/.local-tools/esp32-c6/sdk/esp-idf-v6.1.1
python3 "$IDF_PATH/tools/idf_tools.py" install --targets esp32c6
python3 "$IDF_PATH/tools/idf_tools.py" install-python-env --features core
# Only local tool/version/dependency checks follow; no project build yet.
```

The exact archive root and executable flags will be confirmed from the installed pinned archive before executing dependent commands. IDF installs its core constrained Python environment, including esptool; a second unrelated esptool venv is unnecessary. Save actual constraints and pip freeze after installation. Tool archive SHA256/URLs/versions are preserved in raw/toolchain-install-plan.json; tools.json is preserved unchanged. Source archive hash is an official published expected hash, not a local verification result yet.

## Primary sources

- [Official v6.1.1 release and complete archive](https://github.com/espressif/esp-idf/releases/tag/v6.1.1).
- [Official C6 Linux setup](https://docs.espressif.com/projects/esp-idf/en/v6.1.1/esp32c6/get-started/linux-macos-setup-legacy.html).
- [Pinned official tools.json](https://github.com/espressif/esp-idf/blob/v6.1.1/tools/tools.json).
- [Pinned Python requirements](https://github.com/espressif/esp-idf/blob/v6.1.1/tools/requirements/requirements.core.txt).

Hardware/software functional readiness is not established by this preflight. Historical ROM identification belongs to ../2026-12-02-esp32-c6-check/ and is not a new hardware test.

## Narrow document-renderer exception after STOP

Root separately authorized only a private PDF renderer for the pin-plan reading task. Installed PyMuPDF1.26.7 from one24,115,727byte wheel with no Requires-Dist dependencies into `.local-tools/pinout-docs-venv`. No system packages added for the renderer. Official Waveshare schematic rendered at240dpi and as SVG: [PNG](raw/schematic-page1-240dpi.png), [SVG](raw/schematic-page1.svg), [manifest](raw/pinout-render-manifest.json). ESP-IDF/compiler setup remains STOPPED/PARTIAL NOTREADY; no firmware project/build, SSH or devices involved.
