# Local cleanup: independent review

Vera Rubin, 2026-12-03. Scope: read-only audit of the proposed first local snapshot and later deletion plan. No Git mutations, source edits, deletions, remote/SSH/network/device operations or tests performed by reviewer. Only this note is written.

## First-commit proposal

Read `git-preflight.md`, raw/first-stage-paths.txt, raw/gitignore-proposed.diff and first-excluded-files.json. At review time the index was empty. Proposal contains1865 explicit relative paths (~22.6MB), with264 generated new paths excluded (~83.2MB). Existing tracked build artifacts remain untouched in the first snapshot; untracking/deletion belongs to the later separately reviewed step. Do not blanket-add the tree.

Read-only checks of all1865 proposed files: no absolute/parent-traversal/.git paths, no symlinks, no missing files, no ELF executable, no individual file above1MiB. Standard private-key/GitHub/OpenAI/AWS credential-shape checks found no matching file; this limited check is not a proof of absence of every possible secret. No secret values were printed. Required application source, protobuf schema/generated gRPC, tests and pinned module manifests are present. AGENTS/current normative files/camera-split remain preserved through tracked history/current tree.

The proposed exclusions correctly cover local toolchains/caches/app bin outputs and new firmware/.build output. The two untracked toolkit-probe executables alone account for approximately70MB and should stay out of the first commit. Small source-baseline archives and textual/raw evidence remain included. The three proposed tar.gz archives were read without extraction:17/15/13 members, no symlink/hardlink/absolute/parent traversal entry and no standard credential-shape hit inside source members.

## Preservation decision resolved

The broad artifacts/**/*.elf|hex exclusions also omit small hash-bound baseline images and any new recovery copy of the current unfinished Mega1.2.1 candidate. Excluding is not deletion, but exact bytes would not be recoverable from the first commit alone. Coordinator approved narrow candidate exceptions. The staged candidate ELF/HEX total238414bytes and descriptor are explicitly WORK_IN_PROGRESS_NOT_VALIDATED, resource gate NOT_FINALIZED, last WASD result FAILED_UNCLASSIFIED, not uploaded/tested. Snapshot SHA and current source-binding entries were independently checked: mismatches0. These are preservation bytes, not a reproducible-build validation or release approval. Ordinary build binaries remain excluded. Reviewer did not edit ignore rules.

Current candidate remains unfinished: D42 startup/GPIO evidence and failed cached telemetry are not final release proof. New STEP45/2NTC A0..5/PWM6/7 pinplan is unimplemented; ESP artifacts are abandoned proposals, not shipped code. STATE must keep those distinctions.

Final first-commit index audit: PASS. Read current STATE, revised ignores and explicit allowlist. The index contains1869 changed paths, exactly matching the allowlist. Git-blob SHA calculation against staged entries: mismatches0; conflicts/symlinks0, standard credential-shape matches0, files above1MiB0. The only newly staged ELF is the deliberately approved small WIP candidate. File deletions0;72 deleted text lines belong to ordinary modified files, not missing paths. Tracked existing build outputs are not silently removed in this snapshot. No toolchain/cache/app executable or giant toolkit probe is newly staged.

STATE clearly distinguishes legacy complete Mega1.2.0, unfinished1.2.1, failed-unclassified cached telemetry, unimplemented future pin/PWM/NTC plan and abandoned ESP branch. First local commit is reviewable and has no blocker within this security/preservation scope. Tycho remains the only staging/commit owner and must restage this final note. Second deletion plan has not yet been reviewed; no deletion approval is implied.
