# AutoGo 2.0.9 binary reference samples

These are compiled release samples for static reverse engineering. They are
not source code and are not automatically linked into our production SDK.

See inventory.json for the original autogo.exe identity and every sample's
archive-relative path, byte count and SHA256. The source EXE is 213,469,696 bytes
and SHA256 7254e13f61f41035be735263aa6c554e7776f200f6b0c7d3140fd7c176ac8ed7.
It is not duplicated in Git. Further analysis of the CLI executable itself
requires that same original update package; this snapshot covers its selected
embedded mobile components, not the complete CLI.

Included: iOS libSTKit.a, AutoGoRunner/agoverlayd/floatball, Android bridge/Rhino
and App DEX files, SDK ARM64 .so libraries. Original relative folder names are
preserved beneath archive-NN. Other architectures, full installers, signing
helpers, certificates, profiles, sessions and models are outside this snapshot.

Readable extracted/decompiled code is separate in ../20261209-readable.
Existing upstream copyright/license files remain there; binary availability
does not establish availability of all original source.

The repository's tools/reference-arm64 contains a Go static reader with a
vendored ARM64 decoder. Its README gives reproducible command ranges for
agoverlayd launch, initialization and remote-context lookup. Android DEX can
be reopened in jadx; ELF or Mach-O archives can be analyzed in appropriate
LLVM/Ghidra tools. Nothing needs to be installed or run on a phone for analysis.

Generated assembly/constant-string evidence is in analysis/. It is derived
from the hashed sample and is not original source. tools/reference-binaries
re-extracts these sample paths from a matching local EXE.
