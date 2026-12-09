# Selected release binary reference importer

Reads embedded ZIP archives from a local release EXE. With no `-out`, lists
selected sample paths/sizes. With `-out`, writes a new snapshot and records
the EXE SHA256, sample source path, byte count and SHA256. It verifies persisted
sample bytes and refuses to overwrite an existing snapshot.

```powershell
go run . -input 'D:/path/to/autogo.exe'
go run . -input 'D:/path/to/autogo.exe' -out '../../third_party/autogo-reference/releases/2.0.9/a-new-native-snapshot'
```

Scope is intentionally explicit: selected iOS STKit/host programs, Android DEX
and SDK ARM64 libraries. Other architectures, complete installers, models,
signing/installation helpers and session material are not included. No archive
entry or imported executable is run. This is separate from `reference-import`,
which continues to archive readable source only.

Limits are 64 MiB per sample and 256 MiB selected total. The parser targets
the embedded ZIP layout of this release family, not encrypted/ZIP64 installers.
