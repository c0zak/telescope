# Focused retry after conservative abort

Attempt 1 (22:50:47–22:50:48+03) was stopped before the engine opened capture because the kernel recorded a reset on OTHER camera branch `usb 3-3.4.3` (Logitech). There were no USB error/disconnect/over-current events. No cause was established; the same unrelated branch had older reset events before this test.

The discovery probe was reduced from `v4l2-ctl --all` to `--info` (QUERYCAP only). Selected-camera modes/controls queries and negotiated-format validation remain explicit. A fixture test asserts discovery uses `--info`. Scoped standard and race tests must pass before retry.

Coordinator approved one focused retry. Its monitor aborts on USB/UVC/xHCI error, disconnect, over-current, or failed events on ANY branch; it also aborts on reset on target camera/upstream branch `usb 3-5...`. Other-branch resets remain recorded in the complete final journal and are reported separately. No reset/unbind/power command is sent. No additional attempt follows a target reset or USB failure.

The original attempt artifacts (`hardware-run.jsonl`, `hardware-test.stdout.log`, `run-hardware-remote.py`) remain unchanged. The retry writes separate `attempt-2-*` artifacts.
