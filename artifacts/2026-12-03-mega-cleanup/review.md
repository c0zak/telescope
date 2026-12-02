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

## Second-step review criteria (before the deletion proposal)

First snapshot now exists as `d4396d2393add0c80ca8fbec93664a14697a6580`; repository was clean on handoff. No second-step deletion approval yet.

- Exact path allowlist only; every tracked historical deletion recoverable from the first snapshot. No implicit glob expansion into current inputs, outside-repository paths or shared toolchains.
- Preserve all three apps/source/tests/configs/protobuf/generated gRPC, firmware source/protocol/compatibility, tools and AGENTS ownership instructions.
- Preserve current Mega candidate bytes/descriptor, current pinmap and incomplete/failed validation raw, current pinplan, camera-fixes/hardware evidence. Preserve honest pending/unimplemented/failed-unclassified state.
- Ignored generated caches/binaries can be deleted only under agreed roots after a dependency/path check. Current candidate recovery copies are not ordinary disposable caches.
- Retained live Markdown links must resolve after relinking. Archived evidence may instead be documented by baseline commit/path; no stale claim of current release/physical PASS or invented hardware address.
- Inspect actual deletions against the approved plan, retained source unchanged where no source patch was requested, and required files/candidate SHA still present. No tests/hardware needed for this static check; Tycho remains sole deletion/staging/commit owner.

## Second core proposal: static path/dependency assessment

Read SECOND-CLEANUP-PLAN.md and22-entry raw/second-delete-proposed.json. All deletion roots resolve inside the workspace, with no absolute/parent-traversal/root-symlink entry. No overlap with current firmware source, apps/internal source, current candidate/pinmap/failure/pinplan evidence. The sole overlap with the protected camera-fixes directory is its explicitly approved generated integration executable; textual logs/manifests/hardware proof remain protected.

ESP SDK/renderer env and wheel cache are isolated ESP/document-only roots; Arduino/protobuf tools are outside this list. Current run-mega.sh depends on retained mega_pinmap_acceptance.cpp, not the removed old acceptance/focus/old-Mega harness. Existing firmware README/avr README references to deleted run.sh are assigned to documentation owner for relinking. No runtime source change is required; the separately approved test.sh wrapper repair must remain test-only. Actual execution inventory and post-delete links/source/candidate preservation still await readiness.

## Final second-step audit: PASS

After the approved historical deletion, bounded local-path scan of62 retained/non-raw Markdown files found0 new and0 pre-existing broken links relative to FIRST. Code fences/protocol literals and historical raw log text were excluded. Current candidate ELF/HEX hashes still match descriptor; the cached-telemetry FAIL raw remains present and unchanged. All protected apps/firmware/protocol/tools/current evidence roots remain. No retained raw file was modified; modified runtime source paths0, apart from the separately authorized firmware/test.sh test-only wrapper repair. No tests/hardware or Git mutations performed by reviewer. No blocker to the second local commit; Tycho remains sole stage/commit owner.
