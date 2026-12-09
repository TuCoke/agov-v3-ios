# iOS unified performance regression

Run from this directory with the repository's Go CLI: `agov ios run`.
Set `AGOV_V3_ROOT` to this checkout and configure the existing iOS toolchain/device connection first.
This compiles the current SDK and native runtime sources. It does not use an extracted prebuilt STKit.

The default short run creates its own UIKit fixtures, checks three H.264 recordings,
pixel orientation/alpha/stride/ROI, mixed OCR and known-output YOLO, immutable screenshots,
surface budgets, 50 display lifecycles, preview scheduling, writer timeout, VT abort,
raw callback lifecycle, main immutable-frame reuse and template content mutation.
Fixtures are destroyed on normal completion. Device errors and assertion failures must be
checked in the log; a successful compiler exit alone is insufficient.

`runLongSoak` is false by default. Setting it true adds a 15-minute test with five own
720x1280 previews, one encoder, and five small ROI requests every five seconds.
It samples allocation, RSS, CPU, thermal state and actual preview frame counts.
The test-only wake helper is for the owner's explicitly authorized no-passcode phone;
it performs one normal wake/swipe and stops if unlocking fails. It does not change
system Auto-Lock preferences. Keep `runLongSoak=false` in the maintained example.

These fixtures do not establish performance for five third-party video Apps.
Use `calculator-vdisplay-regression` separately for cross-App input and native ROI checks;
its restart switch is off by default and requires prior authorization.

Raw log lines `[PIPELINE-STREAM]` contain H.264 payloads. Decode them with the opt-in
`TestIOSEncoderEvidenceDecode` in `tools/agov`, using `AGOV_ENCODER_LOG` and
`AGOV_ENCODER_DECODE_OUT`. Keep logs, screenshots and videos under ignored `out/`.
See `ios/PERFORMANCE-integrated-20261209.md` for measured results and limitations.
