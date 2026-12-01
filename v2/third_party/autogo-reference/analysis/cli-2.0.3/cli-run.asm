; app/internal/cli.Run (AutoGo 2.0.3)
  000000014065A5E0: 4C 8D 64 24 B0     lea         r12,[rsp-50h]
  000000014065A5E5: 4D 3B 66 10        cmp         r12,qword ptr [r14+10h]
  000000014065A5E9: 0F 86 57 06 00 00  jbe         000000014065AC46
  000000014065A5EF: 55                 push        rbp
  000000014065A5F0: 48 89 E5           mov         rbp,rsp
  000000014065A5F3: 48 81 EC C8 00 00  sub         rsp,0C8h
                    00
  000000014065A5FA: 48 89 84 24 D8 00  mov         qword ptr [rsp+00000000000000D8h],rax
                    00 00
  000000014065A602: 48 89 BC 24 F0 00  mov         qword ptr [rsp+00000000000000F0h],rdi
                    00 00
  000000014065A60A: 48 89 B4 24 F8 00  mov         qword ptr [rsp+00000000000000F8h],rsi
                    00 00
  000000014065A612: 4C 89 84 24 00 01  mov         qword ptr [rsp+0000000000000100h],r8
                    00 00
  000000014065A61A: 4C 89 8C 24 08 01  mov         qword ptr [rsp+0000000000000108h],r9
                    00 00
  000000014065A622: 48 85 DB           test        rbx,rbx
  000000014065A625: 0F 84 6B 02 00 00  je          000000014065A896
  000000014065A62B: 4C 89 8C 24 08 01  mov         qword ptr [rsp+0000000000000108h],r9
                    00 00
  000000014065A633: 4C 89 84 24 00 01  mov         qword ptr [rsp+0000000000000100h],r8
                    00 00
  000000014065A63B: 48 89 BC 24 F0 00  mov         qword ptr [rsp+00000000000000F0h],rdi
                    00 00
  000000014065A643: 48 89 B4 24 F8 00  mov         qword ptr [rsp+00000000000000F8h],rsi
                    00 00
  000000014065A64B: 48 8B 50 08        mov         rdx,qword ptr [rax+8]
  000000014065A64F: 4C 8B 10           mov         r10,qword ptr [rax]
  000000014065A652: 48 83 FA 04        cmp         rdx,4
  000000014065A656: 75 0A              jne         000000014065A662
  000000014065A658: 41 81 3A 68 65 6C  cmp         dword ptr [r10],706C6568h
                    70
  000000014065A65F: 90                 nop
  000000014065A660: 74 3E              je          000000014065A6A0
  000000014065A662: 48 83 FA 06        cmp         rdx,6
  000000014065A666: 75 18              jne         000000014065A680
  000000014065A668: 41 81 3A 2D 2D 68  cmp         dword ptr [r10],65682D2Dh
                    65
  000000014065A66F: 75 0F              jne         000000014065A680
  000000014065A671: 66 41 81 7A 04 6C  cmp         word ptr [r10+4],706Ch
                    70
  000000014065A678: 74 26              je          000000014065A6A0
  000000014065A67A: 66 0F 1F 44 00 00  nop         word ptr [rax+rax]
  000000014065A680: 48 83 FA 02        cmp         rdx,2
  000000014065A684: 0F 85 C0 00 00 00  jne         000000014065A74A
  000000014065A68A: 66 41 81 3A 2D 68  cmp         word ptr [r10],682Dh
  000000014065A690: 0F 85 B4 00 00 00  jne         000000014065A74A
  000000014065A696: 66 0F 1F 84 00 00  nop         word ptr [rax+rax+0000000000000000h]
                    00 00 00
  000000014065A69F: 90                 nop
  000000014065A6A0: 48 83 FB 01        cmp         rbx,1
  000000014065A6A4: 0F 8E EC 01 00 00  jle         000000014065A896
  000000014065A6AA: 48 83 78 08 04     cmp         qword ptr [rax+8],4
  000000014065A6AF: 0F 85 E1 01 00 00  jne         000000014065A896
  000000014065A6B5: 41 81 3A 68 65 6C  cmp         dword ptr [r10],706C6568h
                    70
  000000014065A6BC: 0F 1F 40 00        nop         dword ptr [rax]
  000000014065A6C0: 0F 85 D0 01 00 00  jne         000000014065A896
  000000014065A6C6: 48 89 84 24 D8 00  mov         qword ptr [rsp+00000000000000D8h],rax
                    00 00
  000000014065A6CE: B8 20 00 00 00     mov         eax,20h
  000000014065A6D3: 48 8D 1D 66 8C 62  lea         rbx,[0000000140C83340h]
                    00
  000000014065A6DA: B9 01 00 00 00     mov         ecx,1
  000000014065A6DF: 90                 nop
  000000014065A6E0: E8 DB 89 9C FF     call        00000001400230C0  ; runtime.mallocgcSmallScanNoHeaderSC4
  000000014065A6E5: 48 8B 94 24 D8 00  mov         rdx,qword ptr [rsp+00000000000000D8h]
                    00 00
  000000014065A6ED: 48 8B 72 18        mov         rsi,qword ptr [rdx+18h]
  000000014065A6F1: 48 8B 52 10        mov         rdx,qword ptr [rdx+10h]
  000000014065A6F5: 48 89 70 08        mov         qword ptr [rax+8],rsi
  000000014065A6F9: 83 3D 00 B4 B8 0C  cmp         dword ptr [000000014D1E5B00h],0
                    00
  000000014065A700: 74 08              je          000000014065A70A
  000000014065A702: E8 59 3B A3 FF     call        000000014008E260  ; runtime.gcWriteBarrier1
  000000014065A707: 49 89 13           mov         qword ptr [r11],rdx
  000000014065A70A: 48 89 10           mov         qword ptr [rax],rdx
  000000014065A70D: 48 C7 40 18 02 00  mov         qword ptr [rax+18h],2
                    00 00
  000000014065A715: 48 8D 15 F4 28 07  lea         rdx,[00000001406CD010h]
                    00
  000000014065A71C: 48 89 50 10        mov         qword ptr [rax+10h],rdx
  000000014065A720: 48 8B B4 24 F8 00  mov         rsi,qword ptr [rsp+00000000000000F8h]
                    00 00
  000000014065A728: 48 8B BC 24 F0 00  mov         rdi,qword ptr [rsp+00000000000000F0h]
                    00 00
  000000014065A730: 4C 8B 84 24 00 01  mov         r8,qword ptr [rsp+0000000000000100h]
                    00 00
  000000014065A738: 4C 8B 8C 24 08 01  mov         r9,qword ptr [rsp+0000000000000108h]
                    00 00
  000000014065A740: BB 02 00 00 00     mov         ebx,2
  000000014065A745: B9 02 00 00 00     mov         ecx,2
  000000014065A74A: 48 85 DB           test        rbx,rbx
  000000014065A74D: 0F 86 EC 04 00 00  jbe         000000014065AC3F
  000000014065A753: 48 83 78 08 09     cmp         qword ptr [rax+8],9
  000000014065A758: 0F 85 12 01 00 00  jne         000000014065A870
  000000014065A75E: 48 8B 10           mov         rdx,qword ptr [rax]
  000000014065A761: 49 BA 2D 2D 76 65  mov         r10,6F69737265762D2Dh
                    72 73 69 6F
  000000014065A76B: 4C 39 12           cmp         qword ptr [rdx],r10
  000000014065A76E: 0F 85 FC 00 00 00  jne         000000014065A870
  000000014065A774: 80 7A 08 6E        cmp         byte ptr [rdx+8],6Eh
  000000014065A778: 0F 85 F2 00 00 00  jne         000000014065A870
  000000014065A77E: 48 89 4C 24 50     mov         qword ptr [rsp+50h],rcx
  000000014065A783: 48 89 84 24 90 00  mov         qword ptr [rsp+0000000000000090h],rax
                    00 00
  000000014065A78B: 48 89 5C 24 48     mov         qword ptr [rsp+48h],rbx
  000000014065A790: B8 10 00 00 00     mov         eax,10h
  000000014065A795: 48 8D 1D 2C 7C 62  lea         rbx,[0000000140C823C8h]
                    00
  000000014065A79C: B9 01 00 00 00     mov         ecx,1
  000000014065A7A1: E8 BA 81 9C FF     call        0000000140022960  ; runtime.mallocgcSmallScanNoHeaderSC2
  000000014065A7A6: 48 C7 40 08 07 00  mov         qword ptr [rax+8],7
                    00 00
  000000014065A7AE: 48 8D 15 8E 4E 07  lea         rdx,[00000001406CF643h]
                    00
  000000014065A7B5: 48 89 10           mov         qword ptr [rax],rdx
  000000014065A7B8: 48 8B 54 24 50     mov         rdx,qword ptr [rsp+50h]
  000000014065A7BD: 48 FF CA           dec         rdx
  000000014065A7C0: 48 F7 DA           neg         rdx
  000000014065A7C3: 48 C1 FA 3F        sar         rdx,3Fh
  000000014065A7C7: 83 E2 10           and         edx,10h
  000000014065A7CA: 48 8B B4 24 90 00  mov         rsi,qword ptr [rsp+0000000000000090h]
                    00 00
  000000014065A7D2: 48 8D 3C 16        lea         rdi,[rsi+rdx]
  000000014065A7D6: 48 8B 74 24 48     mov         rsi,qword ptr [rsp+48h]
  000000014065A7DB: 48 8D 56 FF        lea         rdx,[rsi-1]
  000000014065A7DF: 90                 nop
  000000014065A7E0: 48 83 FE 01        cmp         rsi,1
  000000014065A7E4: 77 0C              ja          000000014065A7F2
  000000014065A7E6: B9 01 00 00 00     mov         ecx,1
  000000014065A7EB: BB 01 00 00 00     mov         ebx,1
  000000014065A7F0: EB 31              jmp         000000014065A823
  000000014065A7F2: 48 89 54 24 50     mov         qword ptr [rsp+50h],rdx
  000000014065A7F7: 48 89 BC 24 90 00  mov         qword ptr [rsp+0000000000000090h],rdi
                    00 00
  000000014065A7FF: 48 89 F3           mov         rbx,rsi
  000000014065A802: B9 01 00 00 00     mov         ecx,1
  000000014065A807: 48 89 D7           mov         rdi,rdx
  000000014065A80A: 48 8D 35 97 4B 6B  lea         rsi,[0000000140D0F3A8h]
                    00
  000000014065A811: E8 8A E9 A2 FF     call        00000001400891A0  ; runtime.growslice
  000000014065A816: 48 8B 54 24 50     mov         rdx,qword ptr [rsp+50h]
  000000014065A81B: 48 8B BC 24 90 00  mov         rdi,qword ptr [rsp+0000000000000090h]
                    00 00
  000000014065A823: 48 89 4C 24 50     mov         qword ptr [rsp+50h],rcx
  000000014065A828: 48 89 5C 24 48     mov         qword ptr [rsp+48h],rbx
  000000014065A82D: 48 89 84 24 90 00  mov         qword ptr [rsp+0000000000000090h],rax
                    00 00
  000000014065A835: 4C 8D 43 FF        lea         r8,[rbx-1]
  000000014065A839: 4C 8D 49 FF        lea         r9,[rcx-1]
  000000014065A83D: 49 F7 D9           neg         r9
  000000014065A840: 49 C1 F9 3F        sar         r9,3Fh
  000000014065A844: 41 83 E1 10        and         r9d,10h
  000000014065A848: 4A 8D 1C 08        lea         rbx,[rax+r9]
  000000014065A84C: 48 8D 05 55 4B 6B  lea         rax,[0000000140D0F3A8h]
                    00
  000000014065A853: 4C 89 C1           mov         rcx,r8
  000000014065A856: 48 89 D6           mov         rsi,rdx
  000000014065A859: E8 E2 AE A2 FF     call        0000000140085740  ; runtime.typedslicecopy
  000000014065A85E: 48 8B 84 24 90 00  mov         rax,qword ptr [rsp+0000000000000090h]
                    00 00
  000000014065A866: 48 8B 5C 24 48     mov         rbx,qword ptr [rsp+48h]
  000000014065A86B: 48 8B 4C 24 50     mov         rcx,qword ptr [rsp+50h]
  000000014065A870: 48 89 4C 24 50     mov         qword ptr [rsp+50h],rcx
  000000014065A875: 48 89 5C 24 48     mov         qword ptr [rsp+48h],rbx
  000000014065A87A: 48 89 84 24 90 00  mov         qword ptr [rsp+0000000000000090h],rax
                    00 00
  000000014065A882: E8 79 F9 FF FF     call        000000014065A200  ; app/internal/cli.commands
  000000014065A887: 48 8B 4C 24 48     mov         rcx,qword ptr [rsp+48h]
  000000014065A88C: 48 8B 94 24 90 00  mov         rdx,qword ptr [rsp+0000000000000090h]
                    00 00
  000000014065A894: EB 2A              jmp         000000014065A8C0
  000000014065A896: 48 89 F8           mov         rax,rdi
  000000014065A899: 48 89 F3           mov         rbx,rsi
  000000014065A89C: 4C 89 C1           mov         rcx,r8
  000000014065A89F: 4C 89 CF           mov         rdi,r9
  000000014065A8A2: E8 F9 03 00 00     call        000000014065ACA0  ; app/internal/cli.app.help
  000000014065A8A7: 31 C0              xor         eax,eax
  000000014065A8A9: 48 81 C4 C8 00 00  add         rsp,0C8h
                    00
  000000014065A8B0: 5D                 pop         rbp
  000000014065A8B1: C3                 ret
  000000014065A8B2: 48 83 C0 28        add         rax,28h
  000000014065A8B6: 48 FF CB           dec         rbx
  000000014065A8B9: 0F 1F 80 00 00 00  nop         dword ptr [rax+0000000000000000h]
                    00
  000000014065A8C0: 48 85 DB           test        rbx,rbx
  000000014065A8C3: 0F 8E FB 02 00 00  jle         000000014065ABC4
  000000014065A8C9: 48 8B 70 08        mov         rsi,qword ptr [rax+8]
  000000014065A8CD: 48 8B 38           mov         rdi,qword ptr [rax]
  000000014065A8D0: 4C 8D 44 24 60     lea         r8,[rsp+60h]
  000000014065A8D5: 44 0F 10 30        movups      xmm14,xmmword ptr [rax]
  000000014065A8D9: 45 0F 11 30        movups      xmmword ptr [r8],xmm14
  000000014065A8DD: 44 0F 10 70 10     movups      xmm14,xmmword ptr [rax+10h]
  000000014065A8E2: 45 0F 11 70 10     movups      xmmword ptr [r8+10h],xmm14
  000000014065A8E7: 44 0F 10 70 18     movups      xmm14,xmmword ptr [rax+18h]
  000000014065A8EC: 45 0F 11 70 18     movups      xmmword ptr [r8+18h],xmm14
  000000014065A8F1: 48 85 C9           test        rcx,rcx
  000000014065A8F4: 0F 86 40 03 00 00  jbe         000000014065AC3A
  000000014065A8FA: 66 0F 1F 44 00 00  nop         word ptr [rax+rax]
  000000014065A900: 48 39 72 08        cmp         qword ptr [rdx+8],rsi
  000000014065A904: 75 AC              jne         000000014065A8B2
  000000014065A906: 48 89 5C 24 40     mov         qword ptr [rsp+40h],rbx
  000000014065A90B: 48 89 84 24 88 00  mov         qword ptr [rsp+0000000000000088h],rax
                    00 00
  000000014065A913: 48 8B 1A           mov         rbx,qword ptr [rdx]
  000000014065A916: 48 89 F8           mov         rax,rdi
  000000014065A919: 48 89 F1           mov         rcx,rsi
  000000014065A91C: 0F 1F 40 00        nop         dword ptr [rax]
  000000014065A920: E8 3B 80 9A FF     call        0000000140002960  ; runtime.memequal
  000000014065A925: 84 C0              test        al,al
  000000014065A927: 75 1F              jne         000000014065A948
  000000014065A929: 48 8B 84 24 88 00  mov         rax,qword ptr [rsp+0000000000000088h]
                    00 00
  000000014065A931: 48 8B 4C 24 48     mov         rcx,qword ptr [rsp+48h]
  000000014065A936: 48 8B 94 24 90 00  mov         rdx,qword ptr [rsp+0000000000000090h]
                    00 00
  000000014065A93E: 48 8B 5C 24 40     mov         rbx,qword ptr [rsp+40h]
  000000014065A943: E9 6A FF FF FF     jmp         000000014065A8B2
  000000014065A948: 4C 8B 44 24 48     mov         r8,qword ptr [rsp+48h]
  000000014065A94D: 49 83 F8 02        cmp         r8,2
  000000014065A951: 0F 85 4A 01 00 00  jne         000000014065AAA1
  000000014065A957: 4C 8B 94 24 90 00  mov         r10,qword ptr [rsp+0000000000000090h]
                    00 00
  000000014065A95F: 4D 8B 5A 18        mov         r11,qword ptr [r10+18h]
  000000014065A963: 4D 8B 62 10        mov         r12,qword ptr [r10+10h]
  000000014065A967: 49 83 FB 02        cmp         r11,2
  000000014065A96B: 75 13              jne         000000014065A980
  000000014065A96D: 66 41 81 3C 24 2D  cmp         word ptr [r12],682Dh
                    68
  000000014065A974: 74 30              je          000000014065A9A6
  000000014065A976: 66 0F 1F 84 00 00  nop         word ptr [rax+rax+0000000000000000h]
                    00 00 00
  000000014065A97F: 90                 nop
  000000014065A980: 49 83 FB 06        cmp         r11,6
  000000014065A984: 0F 85 1F 01 00 00  jne         000000014065AAA9
  000000014065A98A: 41 81 3C 24 2D 2D  cmp         dword ptr [r12],65682D2Dh
                    68 65
  000000014065A992: 0F 85 11 01 00 00  jne         000000014065AAA9
  000000014065A998: 66 41 81 7C 24 04  cmp         word ptr [r12+4],706Ch
                    6C 70
  000000014065A9A0: 0F 85 03 01 00 00  jne         000000014065AAA9
  000000014065A9A6: 4C 8B 5C 24 68     mov         r11,qword ptr [rsp+68h]
  000000014065A9AB: 4C 8B 64 24 60     mov         r12,qword ptr [rsp+60h]
  000000014065A9B0: 49 83 FB 03        cmp         r11,3
  000000014065A9B4: 75 1D              jne         000000014065A9D3
  000000014065A9B6: 66 41 81 3C 24 65  cmp         word ptr [r12],6E65h
                    6E
  000000014065A9BD: 0F 1F 00           nop         dword ptr [rax]
  000000014065A9C0: 0F 85 E3 00 00 00  jne         000000014065AAA9
  000000014065A9C6: 41 80 7C 24 02 76  cmp         byte ptr [r12+2],76h
  000000014065A9CC: 74 38              je          000000014065AA06
  000000014065A9CE: E9 D6 00 00 00     jmp         000000014065AAA9
  000000014065A9D3: 49 83 FB 07        cmp         r11,7
  000000014065A9D7: 0F 85 CC 00 00 00  jne         000000014065AAA9
  000000014065A9DD: 41 81 3C 24 76 65  cmp         dword ptr [r12],73726576h
                    72 73
  000000014065A9E5: 0F 85 BE 00 00 00  jne         000000014065AAA9
  000000014065A9EB: 66 41 81 7C 24 04  cmp         word ptr [r12+4],6F69h
                    69 6F
  000000014065A9F3: 0F 85 B0 00 00 00  jne         000000014065AAA9
  000000014065A9F9: 41 80 7C 24 06 6E  cmp         byte ptr [r12+6],6Eh
  000000014065A9FF: 90                 nop
  000000014065AA00: 0F 85 A3 00 00 00  jne         000000014065AAA9
  000000014065AA06: 48 8D 8C 24 A8 00  lea         rcx,[rsp+00000000000000A8h]
                    00 00
  000000014065AA0E: 44 0F 11 39        movups      xmmword ptr [rcx],xmm15
  000000014065AA12: 44 0F 11 79 10     movups      xmmword ptr [rcx+10h],xmm15
  000000014065AA17: 48 8B 44 24 60     mov         rax,qword ptr [rsp+60h]
  000000014065AA1C: 48 8B 5C 24 68     mov         rbx,qword ptr [rsp+68h]
  000000014065AA21: E8 9A 9F A2 FF     call        00000001400849C0  ; runtime.convTstring
  000000014065AA26: 48 8D 0D 7B 49 6B  lea         rcx,[0000000140D0F3A8h]
                    00
  000000014065AA2D: 48 89 8C 24 A8 00  mov         qword ptr [rsp+00000000000000A8h],rcx
                    00 00
  000000014065AA35: 48 89 84 24 B0 00  mov         qword ptr [rsp+00000000000000B0h],rax
                    00 00
  000000014065AA3D: 48 8B 44 24 70     mov         rax,qword ptr [rsp+70h]
  000000014065AA42: 48 8B 5C 24 78     mov         rbx,qword ptr [rsp+78h]
  000000014065AA47: E8 74 9F A2 FF     call        00000001400849C0  ; runtime.convTstring
  000000014065AA4C: 48 8D 0D 55 49 6B  lea         rcx,[0000000140D0F3A8h]
                    00
  000000014065AA53: 48 89 8C 24 B8 00  mov         qword ptr [rsp+00000000000000B8h],rcx
                    00 00
  000000014065AA5B: 48 89 84 24 C0 00  mov         qword ptr [rsp+00000000000000C0h],rax
                    00 00
  000000014065AA63: 48 8B 84 24 F0 00  mov         rax,qword ptr [rsp+00000000000000F0h]
                    00 00
  000000014065AA6B: 48 8B 9C 24 F8 00  mov         rbx,qword ptr [rsp+00000000000000F8h]
                    00 00
  000000014065AA73: 48 8D 0D 89 D1 07  lea         rcx,[00000001406D7C03h]
                    00
  000000014065AA7A: BF 11 00 00 00     mov         edi,11h
  000000014065AA7F: 48 8D B4 24 A8 00  lea         rsi,[rsp+00000000000000A8h]
                    00 00
  000000014065AA87: 41 B8 02 00 00 00  mov         r8d,2
  000000014065AA8D: 45 89 C1           mov         r9d,r8d
  000000014065AA90: E8 EB CF AD FF     call        0000000140137A80  ; fmt.Fprintf
  000000014065AA95: 31 C0              xor         eax,eax
  000000014065AA97: 48 81 C4 C8 00 00  add         rsp,0C8h
                    00
  000000014065AA9E: 5D                 pop         rbp
  000000014065AA9F: 90                 nop
  000000014065AAA0: C3                 ret
  000000014065AAA1: 4C 8B 94 24 90 00  mov         r10,qword ptr [rsp+0000000000000090h]
                    00 00
  000000014065AAA9: 48 8B 94 24 80 00  mov         rdx,qword ptr [rsp+0000000000000080h]
                    00 00
  000000014065AAB1: 4C 8B 1A           mov         r11,qword ptr [rdx]
  000000014065AAB4: 4C 8B 4C 24 50     mov         r9,qword ptr [rsp+50h]
  000000014065AAB9: 49 FF C9           dec         r9
  000000014065AABC: 4D 89 CC           mov         r12,r9
  000000014065AABF: 49 F7 DC           neg         r12
  000000014065AAC2: 49 C1 FC 3F        sar         r12,3Fh
  000000014065AAC6: 41 83 E4 10        and         r12d,10h
  000000014065AACA: 4B 8D 34 22        lea         rsi,[r10+r12]
  000000014065AACE: 49 FF C8           dec         r8
  000000014065AAD1: 48 8B 84 24 F0 00  mov         rax,qword ptr [rsp+00000000000000F0h]
                    00 00
  000000014065AAD9: 48 8B 9C 24 F8 00  mov         rbx,qword ptr [rsp+00000000000000F8h]
                    00 00
  000000014065AAE1: 48 8B 8C 24 00 01  mov         rcx,qword ptr [rsp+0000000000000100h]
                    00 00
  000000014065AAE9: 48 8B BC 24 08 01  mov         rdi,qword ptr [rsp+0000000000000108h]
                    00 00
  000000014065AAF1: 41 FF D3           call        r11
  000000014065AAF4: 48 85 C0           test        rax,rax
  000000014065AAF7: 74 21              je          000000014065AB1A
  000000014065AAF9: 48 89 5C 24 58     mov         qword ptr [rsp+58h],rbx
  000000014065AAFE: 48 89 44 24 38     mov         qword ptr [rsp+38h],rax
  000000014065AB03: 48 8B 0D 56 1E B2  mov         rcx,qword ptr [000000014D17C960h]
                    0C
  000000014065AB0A: 48 8B 3D 57 1E B2  mov         rdi,qword ptr [000000014D17C968h]
                    0C
  000000014065AB11: E8 EA CD A3 FF     call        0000000140097900  ; errors.Is
  000000014065AB16: 84 C0              test        al,al
  000000014065AB18: 74 0B              je          000000014065AB25
  000000014065AB1A: 31 C0              xor         eax,eax
  000000014065AB1C: 48 81 C4 C8 00 00  add         rsp,0C8h
                    00
  000000014065AB23: 5D                 pop         rbp
  000000014065AB24: C3                 ret
  000000014065AB25: 48 8D 8C 24 A8 00  lea         rcx,[rsp+00000000000000A8h]
                    00 00
  000000014065AB2D: 44 0F 11 39        movups      xmmword ptr [rcx],xmm15
  000000014065AB31: 44 0F 11 79 10     movups      xmmword ptr [rcx+10h],xmm15
  000000014065AB36: 48 8B 44 24 60     mov         rax,qword ptr [rsp+60h]
  000000014065AB3B: 48 8B 5C 24 68     mov         rbx,qword ptr [rsp+68h]
  000000014065AB40: E8 7B 9E A2 FF     call        00000001400849C0  ; runtime.convTstring
  000000014065AB45: 48 8D 0D 5C 48 6B  lea         rcx,[0000000140D0F3A8h]
                    00
  000000014065AB4C: 48 89 8C 24 A8 00  mov         qword ptr [rsp+00000000000000A8h],rcx
                    00 00
  000000014065AB54: 48 89 84 24 B0 00  mov         qword ptr [rsp+00000000000000B0h],rax
                    00 00
  000000014065AB5C: 48 8B 4C 24 38     mov         rcx,qword ptr [rsp+38h]
  000000014065AB61: 48 85 C9           test        rcx,rcx
  000000014065AB64: 74 06              je          000000014065AB6C
  000000014065AB66: 48 8B 41 08        mov         rax,qword ptr [rcx+8]
  000000014065AB6A: EB 03              jmp         000000014065AB6F
  000000014065AB6C: 48 89 C8           mov         rax,rcx
  000000014065AB6F: 48 89 84 24 B8 00  mov         qword ptr [rsp+00000000000000B8h],rax
                    00 00
  000000014065AB77: 48 8B 54 24 58     mov         rdx,qword ptr [rsp+58h]
  000000014065AB7C: 48 89 94 24 C0 00  mov         qword ptr [rsp+00000000000000C0h],rdx
                    00 00
  000000014065AB84: 48 8B 84 24 00 01  mov         rax,qword ptr [rsp+0000000000000100h]
                    00 00
  000000014065AB8C: 48 8B 9C 24 08 01  mov         rbx,qword ptr [rsp+0000000000000108h]
                    00 00
  000000014065AB94: 48 8D 0D 4D A3 07  lea         rcx,[00000001406D4EE8h]
                    00
  000000014065AB9B: BF 0E 00 00 00     mov         edi,0Eh
  000000014065ABA0: 48 8D B4 24 A8 00  lea         rsi,[rsp+00000000000000A8h]
                    00 00
  000000014065ABA8: 41 B8 02 00 00 00  mov         r8d,2
  000000014065ABAE: 45 89 C1           mov         r9d,r8d
  000000014065ABB1: E8 CA CE AD FF     call        0000000140137A80  ; fmt.Fprintf
  000000014065ABB6: B8 01 00 00 00     mov         eax,1
  000000014065ABBB: 48 81 C4 C8 00 00  add         rsp,0C8h
                    00
  000000014065ABC2: 5D                 pop         rbp
  000000014065ABC3: C3                 ret
  000000014065ABC4: 44 0F 11 BC 24 98  movups      xmmword ptr [rsp+0000000000000098h],xmm15
                    00 00 00
  000000014065ABCD: 48 85 C9           test        rcx,rcx
  000000014065ABD0: 76 63              jbe         000000014065AC35
  000000014065ABD2: 48 8B 02           mov         rax,qword ptr [rdx]
  000000014065ABD5: 48 8B 5A 08        mov         rbx,qword ptr [rdx+8]
  000000014065ABD9: E8 E2 9D A2 FF     call        00000001400849C0  ; runtime.convTstring
  000000014065ABDE: 48 8D 0D C3 47 6B  lea         rcx,[0000000140D0F3A8h]
                    00
  000000014065ABE5: 48 89 8C 24 98 00  mov         qword ptr [rsp+0000000000000098h],rcx
                    00 00
  000000014065ABED: 48 89 84 24 A0 00  mov         qword ptr [rsp+00000000000000A0h],rax
                    00 00
  000000014065ABF5: 48 8B 84 24 00 01  mov         rax,qword ptr [rsp+0000000000000100h]
                    00 00
  000000014065ABFD: 48 8B 9C 24 08 01  mov         rbx,qword ptr [rsp+0000000000000108h]
                    00 00
  000000014065AC05: 48 8D 0D AC 05 0A  lea         rcx,[00000001406FB1B8h]
                    00
  000000014065AC0C: BF 35 00 00 00     mov         edi,35h
  000000014065AC11: 48 8D B4 24 98 00  lea         rsi,[rsp+0000000000000098h]
                    00 00
  000000014065AC19: 41 B8 01 00 00 00  mov         r8d,1
  000000014065AC1F: 45 89 C1           mov         r9d,r8d
  000000014065AC22: E8 59 CE AD FF     call        0000000140137A80  ; fmt.Fprintf
  000000014065AC27: B8 02 00 00 00     mov         eax,2
  000000014065AC2C: 48 81 C4 C8 00 00  add         rsp,0C8h
                    00
  000000014065AC33: 5D                 pop         rbp
  000000014065AC34: C3                 ret
  000000014065AC35: E8 E6 39 A3 FF     call        000000014008E620  ; runtime.panicBounds
  000000014065AC3A: E8 E1 39 A3 FF     call        000000014008E620  ; runtime.panicBounds
  000000014065AC3F: 90                 nop
  000000014065AC40: E8 DB 39 A3 FF     call        000000014008E620  ; runtime.panicBounds
  000000014065AC45: 90                 nop
  000000014065AC46: 48 89 44 24 08     mov         qword ptr [rsp+8],rax
  000000014065AC4B: 48 89 5C 24 10     mov         qword ptr [rsp+10h],rbx
  000000014065AC50: 48 89 4C 24 18     mov         qword ptr [rsp+18h],rcx
  000000014065AC55: 48 89 7C 24 20     mov         qword ptr [rsp+20h],rdi
  000000014065AC5A: 48 89 74 24 28     mov         qword ptr [rsp+28h],rsi
  000000014065AC5F: 4C 89 44 24 30     mov         qword ptr [rsp+30h],r8
  000000014065AC64: 4C 89 4C 24 38     mov         qword ptr [rsp+38h],r9
  000000014065AC69: E8 72 1B A3 FF     call        000000014008C7E0  ; runtime.morestack_noctxt
  000000014065AC6E: 48 8B 44 24 08     mov         rax,qword ptr [rsp+8]
  000000014065AC73: 48 8B 5C 24 10     mov         rbx,qword ptr [rsp+10h]
  000000014065AC78: 48 8B 4C 24 18     mov         rcx,qword ptr [rsp+18h]
  000000014065AC7D: 48 8B 7C 24 20     mov         rdi,qword ptr [rsp+20h]
  000000014065AC82: 48 8B 74 24 28     mov         rsi,qword ptr [rsp+28h]
  000000014065AC87: 4C 8B 44 24 30     mov         r8,qword ptr [rsp+30h]
  000000014065AC8C: 4C 8B 4C 24 38     mov         r9,qword ptr [rsp+38h]
  000000014065AC91: E9 4A F9 FF FF     jmp         000000014065A5E0
  000000014065AC96: CC                 int         3
  000000014065AC97: CC                 int         3
  000000014065AC98: CC                 int         3
  000000014065AC99: CC                 int         3
  000000014065AC9A: CC                 int         3
  000000014065AC9B: CC                 int         3
  000000014065AC9C: CC                 int         3
  000000014065AC9D: CC                 int         3
  000000014065AC9E: CC                 int         3
  000000014065AC9F: CC                 int         3
