# Local Git preflight and first-commit proposal

Read-only Git preflight complete. Before staging: no commit, file deletion, remote operation, SSH or hardware activity. Only approved local inventory/ignore preparation was performed. Root approved preparation; the first commit still requires the final index review and explicit GO.

Repository `/home/codex/telescope`: local `master`, sole commit `d8e7b8e` (Init); **no remotes**, one worktree. Existing configured author matches Init; no identity/config changes are needed. Applicable project AGENTS.md read; no nested AGENTS.md among project inputs. No non-sample Git hooks found.

Disk usage at preflight: `.local-tools`2.0GiB ignored; `apps`99MiB with app bin/build/dist ignored; `artifacts`120MiB; `firmware`18MiB; `.git`11MiB. External Go module cache is outside this repository. SDK/venvs/Arduino/tool caches remain ignored on disk and outside the commit. No source dependency downloads/build/tests are needed for this inventory.

First commit scope: current modified firmware/docs plus new Mount Service and WASD source/tests/docs, proto/generated Go stubs, pinned go.mod/go.sum; human artifacts and raw textual evidence, screenshots/schematic PNG/SVG/PDF; new pinplan and consolidated STATE. Preserve three small historical source-baseline tar.gz files (approximately126KiB total) as archived source inputs. Exclude new firmware/.build outputs, generated artifact ELF/HEX images and70MiB executable toolkit probes; root explicitly approved two small WIP1.2.1 candidate ELF/HEX snapshots under candidate/ with their descriptor/source bindings. These snapshots are not validated release images. Full path allowlist: [first-stage-paths.txt](raw/first-stage-paths.txt). It includes frozen STATE/README, candidate snapshots/descriptor and the applied .gitignore modification; regenerated before staging. Do not blanket git-add the tree.

Root-reviewed ignore additions, now applied (with explicit WIP candidate exceptions and without a blanket *.bin rule): [gitignore-proposed.diff](raw/gitignore-proposed.diff). Full excluded new paths/sizes: [first-excluded-files.json](raw/first-excluded-files.json). No file has been deleted; excluded historical binaries/rollback artifacts remain available on disk.

The initial commit already contains firmware/.build files and other generated executable/AVR images. Ignore rules cannot remove tracked files. Leave this existing history and index content intact in the first snapshot; removing/untracking obsolete build products is a separately reviewed second-commit cleanup, only after the first commit exists. Never amend/rewrite Init or run git clean/reset-hard.

[Exact counts and metadata](raw/git-preflight-summary.json); [full current tracked/new inventory](raw/git-files-inventory.json). Counts are a point-in-time proposal while other owners finalize documentation; security review by Vera and dependency review by Cassini are separate gates. The path list does not assert secret-free contents before that review.

## Root-reviewed candidate preservation

Explicit binary exceptions: `candidate/EQ3Controller-1.2.1-MEGA2560-wip.elf`151,792bytes (SHA256b7001c36782e7294c42d9146e67229086a69636948ee9e41b20a396244dba3c5) and `.hex`86,622bytes (SHA25610c0994a85f8f0834a7cd7ecb98d935f4bde6241828a190ce6c46ffd7a542fc4). Hashes and current source bindings match candidate.json. This verifies preservation identity only; WORK_IN_PROGRESS_NOT_VALIDATED, resource gate pending and unclassified WASD failure remain. Original build outputs remain untouched on disk. Existing tracked files, including88old firmware/.build paths, are retained in the first commit.
