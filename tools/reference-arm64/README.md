# ARM64 Mach-O static reference reader

This Go tool reads ARM64 Mach-O instructions, symbols and constant strings.
It never launches the analyzed executable. The output is assembly evidence,
not recovered original C/Objective-C source and not a buildable upstream project.

`golang.org/x/arch/arm64/arm64asm` v0.20.0 is vendored with its license so the
tool works without downloading modules (a local Go 1.25+ compiler is required).
No absolute local module replacement is used.

From this directory, using the archived 2.0.9 sample:

```powershell
$sample='../../third_party/autogo-reference/releases/2.0.9/20261209-native-samples/archive-03/platforms/ios/shell/AutoGoRunner.app/agoverlayd'
go run -mod=vendor . $sample 0x10001ddd8 0x100023920 > launch-arm64.txt
go run -mod=vendor . $sample 0x100009584 0x100009f00 > init-server-arm64.txt
go run -mod=vendor . $sample 0x100015394 0x1000154f8 > context-find-arm64.txt
go run -mod=vendor . $sample strings > native-cfstrings.txt
```

Default instruction addresses apply only to the archived 2.0.9 agoverlayd.
For another sample, obtain its function addresses before supplying a range.
An address label names that exact address, including pointer slots; it does not
by itself prove the instruction dereferences the named object.
`imports` prints the few pointer slots needed to review the initialization
dictionary finding; it is not a general listing of all imports.

STKit archives need an archive-aware reader or LLVM/Ghidra before disassembling
an individual Mach-O object. Android DEX can be reopened with jadx; ARM64 ELF
libraries need an ELF-capable disassembler such as Ghidra/LLVM.
