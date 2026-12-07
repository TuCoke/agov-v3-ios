# TrollSpeed reference

Upstream: https://github.com/Lessica/TrollSpeed (MIT, Copyright (c) 2023 Lessica).

`LICENSE` and `pac_helper.h` were copied from the upstream archive examined on
2026-12-07. The archive did not include a Git commit ID; a revision is not claimed.

Our `ios/runtime/app/system_overlay.m` follows the independent window registration
in `sources/HUDMainApplicationDelegate.mm` and system window overrides in
`sources/HUDMainWindow.mm`. `overlay_runner.m` adapts the plugin initialization
sequence from `sources/HUDApp.mm` and event-loop compatibility logic in
`sources/HUDMainApplication.mm`, including the ARM64 call-site fallback. It adds
our own Go runtime, SDK display host, startup acknowledgement, scoped shutdown,
and app-container paths. It does not patch system code.

This reference does not establish that AutoGo copied TrollSpeed. Our native
AutoGo evidence is separately versioned in the repository reference document.
