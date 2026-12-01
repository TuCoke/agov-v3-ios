; app/internal/cli.app.initProject (AutoGo 2.0.3)
  0000000140658E80: 4C 8D 64 24 E0     lea         r12,[rsp-20h]
  0000000140658E85: 4D 3B 66 10        cmp         r12,qword ptr [r14+10h]
  0000000140658E89: 0F 86 E4 02 00 00  jbe         0000000140659173
  0000000140658E8F: 55                 push        rbp
  0000000140658E90: 48 89 E5           mov         rbp,rsp
  0000000140658E93: 48 81 EC 98 00 00  sub         rsp,98h
                    00
  0000000140658E9A: 48 89 84 24 A8 00  mov         qword ptr [rsp+00000000000000A8h],rax
                    00 00
  0000000140658EA2: 48 89 9C 24 B0 00  mov         qword ptr [rsp+00000000000000B0h],rbx
                    00 00
  0000000140658EAA: 48 89 8C 24 B8 00  mov         qword ptr [rsp+00000000000000B8h],rcx
                    00 00
  0000000140658EB2: 48 89 BC 24 C0 00  mov         qword ptr [rsp+00000000000000C0h],rdi
                    00 00
  0000000140658EBA: 4C 89 84 24 D0 00  mov         qword ptr [rsp+00000000000000D0h],r8
                    00 00
  0000000140658EC2: 48 89 B4 24 C8 00  mov         qword ptr [rsp+00000000000000C8h],rsi
                    00 00
  0000000140658ECA: 48 89 7C 24 70     mov         qword ptr [rsp+70h],rdi
  0000000140658ECF: 48 89 4C 24 48     mov         qword ptr [rsp+48h],rcx
  0000000140658ED4: 48 89 5C 24 68     mov         qword ptr [rsp+68h],rbx
  0000000140658ED9: 48 89 44 24 40     mov         qword ptr [rsp+40h],rax
  0000000140658EDE: 4C 89 8C 24 D8 00  mov         qword ptr [rsp+00000000000000D8h],r9
                    00 00
  0000000140658EE6: 90                 nop
  0000000140658EE7: 90                 nop
  0000000140658EE8: 48 8D 05 09 C3 75  lea         rax,[0000000140DB51F8h]
                    00
  0000000140658EEF: E8 6C 91 9C FF     call        0000000140022060  ; runtime.newobject
  0000000140658EF4: 48 89 44 24 60     mov         qword ptr [rsp+60h],rax
  0000000140658EF9: 48 C7 40 10 04 00  mov         qword ptr [rax+10h],4
                    00 00
  0000000140658F01: 48 8D 0D 66 49 07  lea         rcx,[00000001406CD86Eh]
                    00
  0000000140658F08: 48 89 48 08        mov         qword ptr [rax+8],rcx
  0000000140658F0C: 48 C7 40 48 00 00  mov         qword ptr [rax+48h],0
                    00 00
  0000000140658F14: B8 10 00 00 00     mov         eax,10h
  0000000140658F19: 48 8D 1D 40 46 6E  lea         rbx,[0000000140D3D560h]
                    00
  0000000140658F20: B9 01 00 00 00     mov         ecx,1
  0000000140658F25: E8 36 9A 9C FF     call        0000000140022960  ; runtime.mallocgcSmallScanNoHeaderSC2
  0000000140658F2A: 48 8D 0D 4F C7 DB  lea         rcx,[0000000140415680h]
                    FF
  0000000140658F31: 48 89 08           mov         qword ptr [rax],rcx
  0000000140658F34: 83 3D C5 CB B8 0C  cmp         dword ptr [000000014D1E5B00h],0
                    00
  0000000140658F3B: 75 07              jne         0000000140658F44
  0000000140658F3D: 48 8B 54 24 60     mov         rdx,qword ptr [rsp+60h]
  0000000140658F42: EB 18              jmp         0000000140658F5C
  0000000140658F44: 48 8B 54 24 60     mov         rdx,qword ptr [rsp+60h]
  0000000140658F49: 4C 8B 12           mov         r10,qword ptr [rdx]
  0000000140658F4C: E8 4F 53 A3 FF     call        000000014008E2A0  ; runtime.gcWriteBarrier3
  0000000140658F51: 49 89 13           mov         qword ptr [r11],rdx
  0000000140658F54: 49 89 43 08        mov         qword ptr [r11+8],rax
  0000000140658F58: 4D 89 53 10        mov         qword ptr [r11+10h],r10
  0000000140658F5C: 48 89 50 08        mov         qword ptr [rax+8],rdx
  0000000140658F60: 48 89 02           mov         qword ptr [rdx],rax
  0000000140658F63: 90                 nop
  0000000140658F64: 4C 8B 54 24 48     mov         r10,qword ptr [rsp+48h]
  0000000140658F69: 4C 89 52 50        mov         qword ptr [rdx+50h],r10
  0000000140658F6D: 83 3D 8C CB B8 0C  cmp         dword ptr [000000014D1E5B00h],0
                    00
  0000000140658F74: 75 07              jne         0000000140658F7D
  0000000140658F76: 4C 8B 64 24 70     mov         r12,qword ptr [rsp+70h]
  0000000140658F7B: EB 15              jmp         0000000140658F92
  0000000140658F7D: 4C 8B 52 58        mov         r10,qword ptr [rdx+58h]
  0000000140658F81: E8 FA 52 A3 FF     call        000000014008E280  ; runtime.gcWriteBarrier2
  0000000140658F86: 4C 8B 64 24 70     mov         r12,qword ptr [rsp+70h]
  0000000140658F8B: 4D 89 23           mov         qword ptr [r11],r12
  0000000140658F8E: 4D 89 53 08        mov         qword ptr [r11+8],r10
  0000000140658F92: 4C 89 62 58        mov         qword ptr [rdx+58h],r12
  0000000140658F96: 48 89 D0           mov         rax,rdx
  0000000140658F99: 48 8D 1D 70 49 0B  lea         rbx,[000000014070D910h]
                    00
  0000000140658FA0: B9 01 00 00 00     mov         ecx,1
  0000000140658FA5: 48 8D 3D 82 66 07  lea         rdi,[00000001406CF62Eh]
                    00
  0000000140658FAC: BE 07 00 00 00     mov         esi,7
  0000000140658FB1: 4C 8D 05 E5 6F 08  lea         r8,[00000001406DFF9Dh]
                    00
  0000000140658FB8: 41 B9 18 00 00 00  mov         r9d,18h
  0000000140658FBE: 66 90              nop
  0000000140658FC0: E8 9B A7 DB FF     call        0000000140413760  ; flag.(*FlagSet).String
  0000000140658FC5: 48 89 44 24 58     mov         qword ptr [rsp+58h],rax
  0000000140658FCA: 48 8B 44 24 60     mov         rax,qword ptr [rsp+60h]
  0000000140658FCF: 48 8B 9C 24 C8 00  mov         rbx,qword ptr [rsp+00000000000000C8h]
                    00 00
  0000000140658FD7: 48 8B 8C 24 D0 00  mov         rcx,qword ptr [rsp+00000000000000D0h]
                    00 00
  0000000140658FDF: 48 8B BC 24 D8 00  mov         rdi,qword ptr [rsp+00000000000000D8h]
                    00 00
  0000000140658FE7: E8 54 B8 DB FF     call        0000000140414840  ; flag.(*FlagSet).Parse
  0000000140658FEC: 48 85 C0           test        rax,rax
  0000000140658FEF: 0F 85 75 01 00 00  jne         000000014065916A
  0000000140658FF5: 48 8B 54 24 60     mov         rdx,qword ptr [rsp+60h]
  0000000140658FFA: 48 8B 5A 38        mov         rbx,qword ptr [rdx+38h]
  0000000140658FFE: 48 8B 4A 40        mov         rcx,qword ptr [rdx+40h]
  0000000140659002: 48 8B 42 30        mov         rax,qword ptr [rdx+30h]
  0000000140659006: E8 15 20 00 00     call        000000014065B020  ; app/internal/cli.noArgs
  000000014065900B: 48 85 C0           test        rax,rax
  000000014065900E: 0F 85 4D 01 00 00  jne         0000000140659161
  0000000140659014: 48 8B 4C 24 58     mov         rcx,qword ptr [rsp+58h]
  0000000140659019: 48 8B 01           mov         rax,qword ptr [rcx]
  000000014065901C: 48 8B 59 08        mov         rbx,qword ptr [rcx+8]
  0000000140659020: E8 3B D2 AA FF     call        0000000140106260  ; strings.ToLower
  0000000140659025: 48 89 5C 24 38     mov         qword ptr [rsp+38h],rbx
  000000014065902A: 48 89 44 24 50     mov         qword ptr [rsp+50h],rax
  000000014065902F: 48 83 FB 07        cmp         rbx,7
  0000000140659033: 75 1A              jne         000000014065904F
  0000000140659035: 81 38 61 6E 64 72  cmp         dword ptr [rax],72646E61h
  000000014065903B: 75 12              jne         000000014065904F
  000000014065903D: 66 81 78 04 6F 69  cmp         word ptr [rax+4],696Fh
  0000000140659043: 75 0A              jne         000000014065904F
  0000000140659045: 80 78 06 64        cmp         byte ptr [rax+6],64h
  0000000140659049: 0F 84 92 00 00 00  je          00000001406590E1
  000000014065904F: 48 83 FB 03        cmp         rbx,3
  0000000140659053: 75 0D              jne         0000000140659062
  0000000140659055: 66 81 38 69 6F     cmp         word ptr [rax],6F69h
  000000014065905A: 75 06              jne         0000000140659062
  000000014065905C: 80 78 02 73        cmp         byte ptr [rax+2],73h
  0000000140659060: 74 7F              je          00000001406590E1
  0000000140659062: 44 0F 11 7C 24 78  movups      xmmword ptr [rsp+78h],xmm15
  0000000140659068: E8 53 B9 A2 FF     call        00000001400849C0  ; runtime.convTstring
  000000014065906D: 48 8D 0D 34 63 6B  lea         rcx,[0000000140D0F3A8h]
                    00
  0000000140659074: 48 89 4C 24 78     mov         qword ptr [rsp+78h],rcx
  0000000140659079: 48 89 84 24 80 00  mov         qword ptr [rsp+0000000000000080h],rax
                    00 00
  0000000140659081: 48 8D 05 59 EB 07  lea         rax,[00000001406D7BE1h]
                    00
  0000000140659088: BB 11 00 00 00     mov         ebx,11h
  000000014065908D: 48 8D 4C 24 78     lea         rcx,[rsp+78h]
  0000000140659092: BF 01 00 00 00     mov         edi,1
  0000000140659097: 89 FE              mov         esi,edi
  0000000140659099: E8 A2 BB AD FF     call        0000000140134C40  ; fmt.errorf
  000000014065909E: 66 90              nop
  00000001406590A0: 48 85 C0           test        rax,rax
  00000001406590A3: 75 33              jne         00000001406590D8
  00000001406590A5: 90                 nop
  00000001406590A6: B8 10 00 00 00     mov         eax,10h
  00000001406590AB: 48 8D 1D F6 62 6D  lea         rbx,[0000000140D2F3A8h]
                    00
  00000001406590B2: B9 01 00 00 00     mov         ecx,1
  00000001406590B7: E8 A4 98 9C FF     call        0000000140022960  ; runtime.mallocgcSmallScanNoHeaderSC2
  00000001406590BC: 48 C7 40 08 11 00  mov         qword ptr [rax+8],11h
                    00 00
  00000001406590C4: 48 8D 15 16 EB 07  lea         rdx,[00000001406D7BE1h]
                    00
  00000001406590CB: 48 89 10           mov         qword ptr [rax],rdx
  00000001406590CE: 48 89 C3           mov         rbx,rax
  00000001406590D1: 48 8D 05 50 35 78  lea         rax,[0000000140DDC628h]
                    00
  00000001406590D8: 48 81 C4 98 00 00  add         rsp,98h
                    00
  00000001406590DF: 5D                 pop         rbp
  00000001406590E0: C3                 ret
  00000001406590E1: E8 3A 18 A9 FF     call        00000001400EA920  ; os.Getwd
  00000001406590E6: 48 85 C9           test        rcx,rcx
  00000001406590E9: 75 67              jne         0000000140659152
  00000001406590EB: 48 8B 4C 24 50     mov         rcx,qword ptr [rsp+50h]
  00000001406590F0: 48 8B 7C 24 38     mov         rdi,qword ptr [rsp+38h]
  00000001406590F5: E8 C6 77 DA FF     call        00000001404008C0  ; app/internal/project.Initialize
  00000001406590FA: 48 85 C0           test        rax,rax
  00000001406590FD: 74 09              je          0000000140659108
  00000001406590FF: 48 81 C4 98 00 00  add         rsp,98h
                    00
  0000000140659106: 5D                 pop         rbp
  0000000140659107: C3                 ret
  0000000140659108: 48 8D 15 99 62 6B  lea         rdx,[0000000140D0F3A8h]
                    00
  000000014065910F: 48 89 94 24 88 00  mov         qword ptr [rsp+0000000000000088h],rdx
                    00 00
  0000000140659117: 48 8D 15 B2 6D 0B  lea         rdx,[000000014070FED0h]
                    00
  000000014065911E: 48 89 94 24 90 00  mov         qword ptr [rsp+0000000000000090h],rdx
                    00 00
  0000000140659126: 48 8B 44 24 40     mov         rax,qword ptr [rsp+40h]
  000000014065912B: 48 8B 5C 24 68     mov         rbx,qword ptr [rsp+68h]
  0000000140659130: 48 8D 8C 24 88 00  lea         rcx,[rsp+0000000000000088h]
                    00 00
  0000000140659138: BF 01 00 00 00     mov         edi,1
  000000014065913D: 89 FE              mov         esi,edi
  000000014065913F: 90                 nop
  0000000140659140: E8 7B EF AD FF     call        00000001401380C0  ; fmt.Fprintln
  0000000140659145: 31 C0              xor         eax,eax
  0000000140659147: 31 DB              xor         ebx,ebx
  0000000140659149: 48 81 C4 98 00 00  add         rsp,98h
                    00
  0000000140659150: 5D                 pop         rbp
  0000000140659151: C3                 ret
  0000000140659152: 48 89 C8           mov         rax,rcx
  0000000140659155: 48 89 FB           mov         rbx,rdi
  0000000140659158: 48 81 C4 98 00 00  add         rsp,98h
                    00
  000000014065915F: 5D                 pop         rbp
  0000000140659160: C3                 ret
  0000000140659161: 48 81 C4 98 00 00  add         rsp,98h
                    00
  0000000140659168: 5D                 pop         rbp
  0000000140659169: C3                 ret
  000000014065916A: 48 81 C4 98 00 00  add         rsp,98h
                    00
  0000000140659171: 5D                 pop         rbp
  0000000140659172: C3                 ret
  0000000140659173: 48 89 44 24 08     mov         qword ptr [rsp+8],rax
  0000000140659178: 48 89 5C 24 10     mov         qword ptr [rsp+10h],rbx
  000000014065917D: 48 89 4C 24 18     mov         qword ptr [rsp+18h],rcx
  0000000140659182: 48 89 7C 24 20     mov         qword ptr [rsp+20h],rdi
  0000000140659187: 48 89 74 24 28     mov         qword ptr [rsp+28h],rsi
  000000014065918C: 4C 89 44 24 30     mov         qword ptr [rsp+30h],r8
  0000000140659191: 4C 89 4C 24 38     mov         qword ptr [rsp+38h],r9
  0000000140659196: E8 45 36 A3 FF     call        000000014008C7E0  ; runtime.morestack_noctxt
  000000014065919B: 48 8B 44 24 08     mov         rax,qword ptr [rsp+8]
  00000001406591A0: 48 8B 5C 24 10     mov         rbx,qword ptr [rsp+10h]
  00000001406591A5: 48 8B 4C 24 18     mov         rcx,qword ptr [rsp+18h]
  00000001406591AA: 48 8B 7C 24 20     mov         rdi,qword ptr [rsp+20h]
  00000001406591AF: 48 8B 74 24 28     mov         rsi,qword ptr [rsp+28h]
  00000001406591B4: 4C 8B 44 24 30     mov         r8,qword ptr [rsp+30h]
  00000001406591B9: 4C 8B 4C 24 38     mov         r9,qword ptr [rsp+38h]
  00000001406591BE: 66 90              nop
  00000001406591C0: E9 BB FC FF FF     jmp         0000000140658E80
  00000001406591C5: CC                 int         3
  00000001406591C6: CC                 int         3
  00000001406591C7: CC                 int         3
  00000001406591C8: CC                 int         3
  00000001406591C9: CC                 int         3
  00000001406591CA: CC                 int         3
  00000001406591CB: CC                 int         3
  00000001406591CC: CC                 int         3
  00000001406591CD: CC                 int         3
  00000001406591CE: CC                 int         3
  00000001406591CF: CC                 int         3
  00000001406591D0: CC                 int         3
  00000001406591D1: CC                 int         3
  00000001406591D2: CC                 int         3
  00000001406591D3: CC                 int         3
  00000001406591D4: CC                 int         3
  00000001406591D5: CC                 int         3
  00000001406591D6: CC                 int         3
  00000001406591D7: CC                 int         3
  00000001406591D8: CC                 int         3
  00000001406591D9: CC                 int         3
  00000001406591DA: CC                 int         3
  00000001406591DB: CC                 int         3
  00000001406591DC: CC                 int         3
  00000001406591DD: CC                 int         3
  00000001406591DE: CC                 int         3
  00000001406591DF: CC                 int         3
