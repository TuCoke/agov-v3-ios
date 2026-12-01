; app/internal/cli.commands (AutoGo 2.0.3)
  000000014065A200: 49 3B 66 10        cmp         rsp,qword ptr [r14+10h]
  000000014065A204: 0F 86 C8 03 00 00  jbe         000000014065A5D2
  000000014065A20A: 55                 push        rbp
  000000014065A20B: 48 89 E5           mov         rbp,rsp
  000000014065A20E: 48 83 EC 60        sub         rsp,60h
  000000014065A212: B8 18 00 00 00     mov         eax,18h
  000000014065A217: 48 8D 1D C2 33 6E  lea         rbx,[0000000140D3D5E0h]
                    00
  000000014065A21E: B9 01 00 00 00     mov         ecx,1
  000000014065A223: E8 98 8A 9C FF     call        0000000140022CC0  ; runtime.mallocgcSmallScanNoHeaderSC3
  000000014065A228: 48 89 44 24 58     mov         qword ptr [rsp+58h],rax
  000000014065A22D: 48 8D 15 6C 4E 00  lea         rdx,[000000014065F0A0h]
                    00
  000000014065A234: 48 89 10           mov         qword ptr [rax],rdx
  000000014065A237: 48 C7 40 10 03 00  mov         qword ptr [rax+10h],3
                    00 00
  000000014065A23F: 48 8D 15 F9 30 07  lea         rdx,[00000001406CD33Fh]
                    00
  000000014065A246: 48 89 50 08        mov         qword ptr [rax+8],rdx
  000000014065A24A: B8 18 00 00 00     mov         eax,18h
  000000014065A24F: 48 8D 1D 8A 33 6E  lea         rbx,[0000000140D3D5E0h]
                    00
  000000014065A256: B9 01 00 00 00     mov         ecx,1
  000000014065A25B: 0F 1F 44 00 00     nop         dword ptr [rax+rax]
  000000014065A260: E8 5B 8A 9C FF     call        0000000140022CC0  ; runtime.mallocgcSmallScanNoHeaderSC3
  000000014065A265: 48 89 44 24 50     mov         qword ptr [rsp+50h],rax
  000000014065A26A: 48 8D 15 2F 4E 00  lea         rdx,[000000014065F0A0h]
                    00
  000000014065A271: 48 89 10           mov         qword ptr [rax],rdx
  000000014065A274: 48 C7 40 10 0B 00  mov         qword ptr [rax+10h],0Bh
                    00 00
  000000014065A27C: 48 8D 15 A7 83 07  lea         rdx,[00000001406D262Ah]
                    00
  000000014065A283: 48 89 50 08        mov         qword ptr [rax+8],rdx
  000000014065A287: B8 18 00 00 00     mov         eax,18h
  000000014065A28C: 48 8D 1D 4D 33 6E  lea         rbx,[0000000140D3D5E0h]
                    00
  000000014065A293: B9 01 00 00 00     mov         ecx,1
  000000014065A298: E8 23 8A 9C FF     call        0000000140022CC0  ; runtime.mallocgcSmallScanNoHeaderSC3
  000000014065A29D: 48 89 44 24 48     mov         qword ptr [rsp+48h],rax
  000000014065A2A2: 48 8D 15 F7 4D 00  lea         rdx,[000000014065F0A0h]
                    00
  000000014065A2A9: 48 89 10           mov         qword ptr [rax],rdx
  000000014065A2AC: 48 C7 40 10 05 00  mov         qword ptr [rax+10h],5
                    00 00
  000000014065A2B4: 48 8D 15 BB 41 07  lea         rdx,[00000001406CE476h]
                    00
  000000014065A2BB: 48 89 50 08        mov         qword ptr [rax+8],rdx
  000000014065A2BF: B8 18 00 00 00     mov         eax,18h
  000000014065A2C4: 48 8D 1D 15 33 6E  lea         rbx,[0000000140D3D5E0h]
                    00
  000000014065A2CB: B9 01 00 00 00     mov         ecx,1
  000000014065A2D0: E8 EB 89 9C FF     call        0000000140022CC0  ; runtime.mallocgcSmallScanNoHeaderSC3
  000000014065A2D5: 48 89 44 24 40     mov         qword ptr [rsp+40h],rax
  000000014065A2DA: 48 8D 15 BF 4D 00  lea         rdx,[000000014065F0A0h]
                    00
  000000014065A2E1: 48 89 10           mov         qword ptr [rax],rdx
  000000014065A2E4: 48 C7 40 10 04 00  mov         qword ptr [rax+10h],4
                    00 00
  000000014065A2EC: 48 8D 15 7F 35 07  lea         rdx,[00000001406CD872h]
                    00
  000000014065A2F3: 48 89 50 08        mov         qword ptr [rax+8],rdx
  000000014065A2F7: B8 18 00 00 00     mov         eax,18h
  000000014065A2FC: 48 8D 1D DD 32 6E  lea         rbx,[0000000140D3D5E0h]
                    00
  000000014065A303: B9 01 00 00 00     mov         ecx,1
  000000014065A308: E8 B3 89 9C FF     call        0000000140022CC0  ; runtime.mallocgcSmallScanNoHeaderSC3
  000000014065A30D: 48 89 44 24 38     mov         qword ptr [rsp+38h],rax
  000000014065A312: 48 8D 15 87 4D 00  lea         rdx,[000000014065F0A0h]
                    00
  000000014065A319: 48 89 10           mov         qword ptr [rax],rdx
  000000014065A31C: 48 C7 40 10 06 00  mov         qword ptr [rax+10h],6
                    00 00
  000000014065A324: 48 8D 15 73 49 07  lea         rdx,[00000001406CEC9Eh]
                    00
  000000014065A32B: 48 89 50 08        mov         qword ptr [rax+8],rdx
  000000014065A32F: B8 18 00 00 00     mov         eax,18h
  000000014065A334: 48 8D 1D A5 32 6E  lea         rbx,[0000000140D3D5E0h]
                    00
  000000014065A33B: B9 01 00 00 00     mov         ecx,1
  000000014065A340: E8 7B 89 9C FF     call        0000000140022CC0  ; runtime.mallocgcSmallScanNoHeaderSC3
  000000014065A345: 48 89 44 24 30     mov         qword ptr [rsp+30h],rax
  000000014065A34A: 48 8D 15 4F 4D 00  lea         rdx,[000000014065F0A0h]
                    00
  000000014065A351: 48 89 10           mov         qword ptr [rax],rdx
  000000014065A354: 48 C7 40 10 04 00  mov         qword ptr [rax+10h],4
                    00 00
  000000014065A35C: 48 8D 15 13 35 07  lea         rdx,[00000001406CD876h]
                    00
  000000014065A363: 48 89 50 08        mov         qword ptr [rax+8],rdx
  000000014065A367: B8 18 00 00 00     mov         eax,18h
  000000014065A36C: 48 8D 1D 6D 32 6E  lea         rbx,[0000000140D3D5E0h]
                    00
  000000014065A373: B9 01 00 00 00     mov         ecx,1
  000000014065A378: E8 43 89 9C FF     call        0000000140022CC0  ; runtime.mallocgcSmallScanNoHeaderSC3
  000000014065A37D: 48 89 44 24 28     mov         qword ptr [rsp+28h],rax
  000000014065A382: 48 8D 15 17 4D 00  lea         rdx,[000000014065F0A0h]
                    00
  000000014065A389: 48 89 10           mov         qword ptr [rax],rdx
  000000014065A38C: 48 C7 40 10 07 00  mov         qword ptr [rax+10h],7
                    00 00
  000000014065A394: 48 8D 15 A1 52 07  lea         rdx,[00000001406CF63Ch]
                    00
  000000014065A39B: 48 89 50 08        mov         qword ptr [rax+8],rdx
  000000014065A39F: 48 8D 05 12 72 62  lea         rax,[0000000140C815B8h]
                    00
  000000014065A3A6: E8 B5 7C 9C FF     call        0000000140022060  ; runtime.newobject
  000000014065A3AB: 83 3D 4E B7 B8 0C  cmp         dword ptr [000000014D1E5B00h],0
                    00
  000000014065A3B2: 0F 84 00 01 00 00  je          000000014065A4B8
  000000014065A3B8: 48 89 44 24 20     mov         qword ptr [rsp+20h],rax
  000000014065A3BD: 48 8B 50 20        mov         rdx,qword ptr [rax+20h]
  000000014065A3C1: 48 8B 70 48        mov         rsi,qword ptr [rax+48h]
  000000014065A3C5: 48 8B 78 70        mov         rdi,qword ptr [rax+70h]
  000000014065A3C9: 4C 8B 80 98 00 00  mov         r8,qword ptr [rax+0000000000000098h]
                    00
  000000014065A3D0: 4C 8B 88 C0 00 00  mov         r9,qword ptr [rax+00000000000000C0h]
                    00
  000000014065A3D7: 4C 8B 90 E8 00 00  mov         r10,qword ptr [rax+00000000000000E8h]
                    00
  000000014065A3DE: 66 90              nop
  000000014065A3E0: E8 5B 3F A3 FF     call        000000014008E340  ; runtime.gcWriteBarrier8
  000000014065A3E5: 49 89 13           mov         qword ptr [r11],rdx
  000000014065A3E8: 49 89 73 08        mov         qword ptr [r11+8],rsi
  000000014065A3EC: 49 89 7B 10        mov         qword ptr [r11+10h],rdi
  000000014065A3F0: 4D 89 43 18        mov         qword ptr [r11+18h],r8
  000000014065A3F4: 48 8B 54 24 58     mov         rdx,qword ptr [rsp+58h]
  000000014065A3F9: 49 89 53 20        mov         qword ptr [r11+20h],rdx
  000000014065A3FD: 4D 89 4B 28        mov         qword ptr [r11+28h],r9
  000000014065A401: 48 8B 54 24 50     mov         rdx,qword ptr [rsp+50h]
  000000014065A406: 49 89 53 30        mov         qword ptr [r11+30h],rdx
  000000014065A40A: 4D 89 53 38        mov         qword ptr [r11+38h],r10
  000000014065A40E: 48 8B 90 10 01 00  mov         rdx,qword ptr [rax+0000000000000110h]
                    00
  000000014065A415: 48 8B B0 38 01 00  mov         rsi,qword ptr [rax+0000000000000138h]
                    00
  000000014065A41C: 48 8B B8 60 01 00  mov         rdi,qword ptr [rax+0000000000000160h]
                    00
  000000014065A423: 4C 8B 80 88 01 00  mov         r8,qword ptr [rax+0000000000000188h]
                    00
  000000014065A42A: E8 11 3F A3 FF     call        000000014008E340  ; runtime.gcWriteBarrier8
  000000014065A42F: 49 89 13           mov         qword ptr [r11],rdx
  000000014065A432: 48 8B 54 24 48     mov         rdx,qword ptr [rsp+48h]
  000000014065A437: 49 89 53 08        mov         qword ptr [r11+8],rdx
  000000014065A43B: 49 89 73 10        mov         qword ptr [r11+10h],rsi
  000000014065A43F: 48 8B 54 24 40     mov         rdx,qword ptr [rsp+40h]
  000000014065A444: 49 89 53 18        mov         qword ptr [r11+18h],rdx
  000000014065A448: 49 89 7B 20        mov         qword ptr [r11+20h],rdi
  000000014065A44C: 48 8B 54 24 38     mov         rdx,qword ptr [rsp+38h]
  000000014065A451: 49 89 53 28        mov         qword ptr [r11+28h],rdx
  000000014065A455: 4D 89 43 30        mov         qword ptr [r11+30h],r8
  000000014065A459: 48 8B 54 24 30     mov         rdx,qword ptr [rsp+30h]
  000000014065A45E: 49 89 53 38        mov         qword ptr [r11+38h],rdx
  000000014065A462: 48 8B 90 B0 01 00  mov         rdx,qword ptr [rax+00000000000001B0h]
                    00
  000000014065A469: 48 8B B0 D8 01 00  mov         rsi,qword ptr [rax+00000000000001D8h]
                    00
  000000014065A470: 48 8B B8 00 02 00  mov         rdi,qword ptr [rax+0000000000000200h]
                    00
  000000014065A477: 4C 8B 80 28 02 00  mov         r8,qword ptr [rax+0000000000000228h]
                    00
  000000014065A47E: 66 90              nop
  000000014065A480: E8 5B 3E A3 FF     call        000000014008E2E0  ; runtime.gcWriteBarrier5
  000000014065A485: 49 89 13           mov         qword ptr [r11],rdx
  000000014065A488: 48 8B 54 24 28     mov         rdx,qword ptr [rsp+28h]
  000000014065A48D: 49 89 53 08        mov         qword ptr [r11+8],rdx
  000000014065A491: 49 89 73 10        mov         qword ptr [r11+10h],rsi
  000000014065A495: 49 89 7B 18        mov         qword ptr [r11+18h],rdi
  000000014065A499: 4D 89 43 20        mov         qword ptr [r11+20h],r8
  000000014065A49D: 48 89 C3           mov         rbx,rax
  000000014065A4A0: 48 8D 0D 99 BA 0C  lea         rcx,[0000000140725F40h]
                    00
  000000014065A4A7: 48 8D 05 0A 71 62  lea         rax,[0000000140C815B8h]
                    00
  000000014065A4AE: E8 CD BA 9C FF     call        0000000140025F80  ; runtime.wbMove
  000000014065A4B3: 48 8B 44 24 20     mov         rax,qword ptr [rsp+20h]
  000000014065A4B8: 48 8D 15 81 BA 0C  lea         rdx,[0000000140725F40h]
                    00
  000000014065A4BF: 48 89 C1           mov         rcx,rax
  000000014065A4C2: BE 08 00 00 00     mov         esi,8
  000000014065A4C7: 44 0F 10 32        movups      xmm14,xmmword ptr [rdx]
  000000014065A4CB: 44 0F 11 30        movups      xmmword ptr [rax],xmm14
  000000014065A4CF: 44 0F 10 72 10     movups      xmm14,xmmword ptr [rdx+10h]
  000000014065A4D4: 44 0F 11 70 10     movups      xmmword ptr [rax+10h],xmm14
  000000014065A4D9: 44 0F 10 72 20     movups      xmm14,xmmword ptr [rdx+20h]
  000000014065A4DE: 44 0F 11 70 20     movups      xmmword ptr [rax+20h],xmm14
  000000014065A4E3: 44 0F 10 72 30     movups      xmm14,xmmword ptr [rdx+30h]
  000000014065A4E8: 44 0F 11 70 30     movups      xmmword ptr [rax+30h],xmm14
  000000014065A4ED: 48 83 C2 40        add         rdx,40h
  000000014065A4F1: 48 83 C0 40        add         rax,40h
  000000014065A4F5: FF CE              dec         esi
  000000014065A4F7: 75 CE              jne         000000014065A4C7
  000000014065A4F9: 44 0F 10 32        movups      xmm14,xmmword ptr [rdx]
  000000014065A4FD: 44 0F 11 30        movups      xmmword ptr [rax],xmm14
  000000014065A501: 44 0F 10 72 10     movups      xmm14,xmmword ptr [rdx+10h]
  000000014065A506: 44 0F 11 70 10     movups      xmmword ptr [rax+10h],xmm14
  000000014065A50B: 44 0F 10 72 20     movups      xmm14,xmmword ptr [rdx+20h]
  000000014065A510: 44 0F 11 70 20     movups      xmmword ptr [rax+20h],xmm14
  000000014065A515: 48 8D 15 34 AB 78  lea         rdx,[0000000140DE5050h]
                    00
  000000014065A51C: 48 89 51 20        mov         qword ptr [rcx+20h],rdx
  000000014065A520: 48 8D 15 11 AB 78  lea         rdx,[0000000140DE5038h]
                    00
  000000014065A527: 48 89 51 48        mov         qword ptr [rcx+48h],rdx
  000000014065A52B: 48 8D 15 FE AA 78  lea         rdx,[0000000140DE5030h]
                    00
  000000014065A532: 48 89 51 70        mov         qword ptr [rcx+70h],rdx
  000000014065A536: 48 8D 15 0B AB 78  lea         rdx,[0000000140DE5048h]
                    00
  000000014065A53D: 48 89 91 98 00 00  mov         qword ptr [rcx+0000000000000098h],rdx
                    00
  000000014065A544: 48 8B 54 24 58     mov         rdx,qword ptr [rsp+58h]
  000000014065A549: 48 89 91 C0 00 00  mov         qword ptr [rcx+00000000000000C0h],rdx
                    00
  000000014065A550: 48 8B 54 24 50     mov         rdx,qword ptr [rsp+50h]
  000000014065A555: 48 89 91 E8 00 00  mov         qword ptr [rcx+00000000000000E8h],rdx
                    00
  000000014065A55C: 48 8D 15 C5 AA 78  lea         rdx,[0000000140DE5028h]
                    00
  000000014065A563: 48 89 91 10 01 00  mov         qword ptr [rcx+0000000000000110h],rdx
                    00
  000000014065A56A: 48 8B 54 24 48     mov         rdx,qword ptr [rsp+48h]
  000000014065A56F: 48 89 91 38 01 00  mov         qword ptr [rcx+0000000000000138h],rdx
                    00
  000000014065A576: 48 8B 54 24 40     mov         rdx,qword ptr [rsp+40h]
  000000014065A57B: 48 89 91 60 01 00  mov         qword ptr [rcx+0000000000000160h],rdx
                    00
  000000014065A582: 48 8B 54 24 38     mov         rdx,qword ptr [rsp+38h]
  000000014065A587: 48 89 91 88 01 00  mov         qword ptr [rcx+0000000000000188h],rdx
                    00
  000000014065A58E: 48 8B 54 24 30     mov         rdx,qword ptr [rsp+30h]
  000000014065A593: 48 89 91 B0 01 00  mov         qword ptr [rcx+00000000000001B0h],rdx
                    00
  000000014065A59A: 48 8B 54 24 28     mov         rdx,qword ptr [rsp+28h]
  000000014065A59F: 48 89 91 D8 01 00  mov         qword ptr [rcx+00000000000001D8h],rdx
                    00
  000000014065A5A6: 48 8D 15 93 AA 78  lea         rdx,[0000000140DE5040h]
                    00
  000000014065A5AD: 48 89 91 00 02 00  mov         qword ptr [rcx+0000000000000200h],rdx
                    00
  000000014065A5B4: 48 8D 15 9D AA 78  lea         rdx,[0000000140DE5058h]
                    00
  000000014065A5BB: 48 89 91 28 02 00  mov         qword ptr [rcx+0000000000000228h],rdx
                    00
  000000014065A5C2: 48 89 C8           mov         rax,rcx
  000000014065A5C5: BB 0E 00 00 00     mov         ebx,0Eh
  000000014065A5CA: 89 D9              mov         ecx,ebx
  000000014065A5CC: 48 83 C4 60        add         rsp,60h
  000000014065A5D0: 5D                 pop         rbp
  000000014065A5D1: C3                 ret
  000000014065A5D2: E8 09 22 A3 FF     call        000000014008C7E0  ; runtime.morestack_noctxt
  000000014065A5D7: E9 24 FC FF FF     jmp         000000014065A200
  000000014065A5DC: CC                 int         3
  000000014065A5DD: CC                 int         3
  000000014065A5DE: CC                 int         3
  000000014065A5DF: CC                 int         3
