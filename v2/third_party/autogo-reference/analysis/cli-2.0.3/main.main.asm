; AutoGo CLI 2.0.3 / windows-amd64 / main.main
; SHA-256 cf4d9f03d9f3959505b87d7be2f3f3f39c97e6a7848a538368e8f9c6b0d098ad
; dumpbin disassembly; target labels from Go function table
  0000000140660260: 49 3B 66 10        cmp         rsp,qword ptr [r14+10h]
  0000000140660264: 76 6B              jbe         00000001406602D1
  0000000140660266: 55                 push        rbp
  0000000140660267: 48 89 E5           mov         rbp,rsp
  000000014066026A: 48 83 EC 38        sub         rsp,38h
  000000014066026E: 48 8B 1D B3 C7 B3  mov         rbx,qword ptr [000000014D19CA28h]
                    0C
  0000000140660275: 48 83 FB 01        cmp         rbx,1
  0000000140660279: 72 50              jb          00000001406602CB
  000000014066027B: 48 FF CB           dec         rbx
  000000014066027E: 48 8B 15 9B C7 B3  mov         rdx,qword ptr [000000014D19CA20h]
                    0C
  0000000140660285: 48 8B 0D A4 C7 B3  mov         rcx,qword ptr [000000014D19CA30h]
                    0C
  000000014066028C: 48 FF C9           dec         rcx
  000000014066028F: 49 89 CA           mov         r10,rcx
  0000000140660292: 49 F7 DA           neg         r10
  0000000140660295: 49 C1 FA 3F        sar         r10,3Fh
  0000000140660299: 41 83 E2 10        and         r10d,10h
  000000014066029D: 4A 8D 04 12        lea         rax,[rdx+r10]
  00000001406602A1: 48 8B 35 C0 B6 B3  mov         rsi,qword ptr [000000014D19B968h]
                    0C
  00000001406602A8: 4C 8B 0D C1 B6 B3  mov         r9,qword ptr [000000014D19B970h]
                    0C
  00000001406602AF: 48 8D 3D 52 C2 77  lea         rdi,[0000000140DDC508h]
                    00
  00000001406602B6: 49 89 F8           mov         r8,rdi
  00000001406602B9: E8 22 A3 FF FF     call        000000014065A5E0  ; app/internal/cli.Run
  00000001406602BE: 66 90              nop
  00000001406602C0: E8 3B AF A8 FF     call        00000001400EB200  ; os.Exit
  00000001406602C5: 48 83 C4 38        add         rsp,38h
  00000001406602C9: 5D                 pop         rbp
  00000001406602CA: C3                 ret
  00000001406602CB: E8 50 E3 A2 FF     call        000000014008E620  ; runtime.panicBounds
  00000001406602D0: 90                 nop
  00000001406602D1: E8 0A C5 A2 FF     call        000000014008C7E0  ; runtime.morestack_noctxt
  00000001406602D6: EB 88              jmp         0000000140660260
  00000001406602D8: CC                 int         3
  00000001406602D9: CC                 int         3
  00000001406602DA: CC                 int         3
  00000001406602DB: CC                 int         3
  00000001406602DC: CC                 int         3
  00000001406602DD: CC                 int         3
  00000001406602DE: CC                 int         3
  00000001406602DF: CC                 int         3
