; app/internal/project.(*Project).buildAndroid
; CLI 2.0.3 SHA256 cf4d9f03d9f3959505b87d7be2f3f3f39c97e6a7848a538368e8f9c6b0d098ad
  00000001403E3880: 4C 8D A4 24 10 FA  lea         r12,[rsp+FFFFFFFFFFFFFA10h]
                    FF FF
  00000001403E3888: 4D 3B 66 10        cmp         r12,qword ptr [r14+10h]
  00000001403E388C: 0F 86 59 19 00 00  jbe         00000001403E51EB
  00000001403E3892: 55                 push        rbp
  00000001403E3893: 48 89 E5           mov         rbp,rsp
  00000001403E3896: 48 81 EC 68 06 00  sub         rsp,668h
                    00
  00000001403E389D: 48 89 84 24 D0 06  mov         qword ptr [rsp+00000000000006D0h],rax
                    00 00
  00000001403E38A5: B8 28 00 00 00     mov         eax,28h
  00000001403E38AA: 48 8D 1D 1F 82 98  lea         rbx,[0000000140D6BAD0h]
                    00
  00000001403E38B1: B9 01 00 00 00     mov         ecx,1
  00000001403E38B6: E8 65 FB C3 FF     call        0000000140023420  ; runtime.mallocgcSmallScanNoHeaderSC5
  00000001403E38BB: 48 89 84 24 60 06  mov         qword ptr [rsp+0000000000000660h],rax
                    00 00
  00000001403E38C3: 48 8B 94 24 78 06  mov         rdx,qword ptr [rsp+0000000000000678h]
                    00 00
  00000001403E38CB: 48 89 94 24 C0 01  mov         qword ptr [rsp+00000000000001C0h],rdx
                    00 00
  00000001403E38D3: 48 8B 94 24 80 06  mov         rdx,qword ptr [rsp+0000000000000680h]
                    00 00
  00000001403E38DB: 48 89 94 24 28 01  mov         qword ptr [rsp+0000000000000128h],rdx
                    00 00
  00000001403E38E3: 48 8B 94 24 88 06  mov         rdx,qword ptr [rsp+0000000000000688h]
                    00 00
  00000001403E38EB: 48 89 94 24 F8 01  mov         qword ptr [rsp+00000000000001F8h],rdx
                    00 00
  00000001403E38F3: 0F B6 94 24 B0 06  movzx       edx,byte ptr [rsp+00000000000006B0h]
                    00 00
  00000001403E38FB: 88 94 24 B5 00 00  mov         byte ptr [rsp+00000000000000B5h],dl
                    00
  00000001403E3902: 48 8B 94 24 D0 06  mov         rdx,qword ptr [rsp+00000000000006D0h]
                    00 00
  00000001403E390A: 48 8B 52 40        mov         rdx,qword ptr [rdx+40h]
  00000001403E390E: 48 89 94 24 B8 01  mov         qword ptr [rsp+00000000000001B8h],rdx
                    00 00
  00000001403E3916: 48 8B 94 24 90 06  mov         rdx,qword ptr [rsp+0000000000000690h]
                    00 00
  00000001403E391E: 48 89 94 24 80 01  mov         qword ptr [rsp+0000000000000180h],rdx
                    00 00
  00000001403E3926: 48 8D 94 24 80 05  lea         rdx,[rsp+0000000000000580h]
                    00 00
  00000001403E392E: 44 0F 11 3A        movups      xmmword ptr [rdx],xmm15
  00000001403E3932: 44 0F 11 7A 10     movups      xmmword ptr [rdx+10h],xmm15
  00000001403E3937: 44 0F 11 7A 20     movups      xmmword ptr [rdx+20h],xmm15
  00000001403E393C: 48 8D 94 24 B8 04  lea         rdx,[rsp+00000000000004B8h]
                    00 00
  00000001403E3944: BE 03 00 00 00     mov         esi,3
  00000001403E3949: 44 0F 11 3A        movups      xmmword ptr [rdx],xmm15
  00000001403E394D: 44 0F 11 7A 10     movups      xmmword ptr [rdx+10h],xmm15
  00000001403E3952: 44 0F 11 7A 20     movups      xmmword ptr [rdx+20h],xmm15
  00000001403E3957: 44 0F 11 7A 30     movups      xmmword ptr [rdx+30h],xmm15
  00000001403E395C: 48 83 C2 40        add         rdx,40h
  00000001403E3960: FF CE              dec         esi
  00000001403E3962: 75 E5              jne         00000001403E3949
  00000001403E3964: 44 0F 11 7A F8     movups      xmmword ptr [rdx-8],xmm15
  00000001403E3969: 48 BA 80 80 80 80  mov         rdx,8080808080808080h
                    80 80 80 80
  00000001403E3973: 48 89 94 24 B8 04  mov         qword ptr [rsp+00000000000004B8h],rdx
                    00 00
  00000001403E397B: 48 8D 94 24 B8 04  lea         rdx,[rsp+00000000000004B8h]
                    00 00
  00000001403E3983: 48 89 94 24 90 05  mov         qword ptr [rsp+0000000000000590h],rdx
                    00 00
  00000001403E398B: E8 90 42 CA FF     call        0000000140087C20  ; runtime.rand
  00000001403E3990: 48 89 84 24 88 05  mov         qword ptr [rsp+0000000000000588h],rax
                    00 00
  00000001403E3998: 48 8D 84 24 98 04  lea         rax,[rsp+0000000000000498h]
                    00 00
  00000001403E39A0: 44 0F 11 38        movups      xmmword ptr [rax],xmm15
  00000001403E39A4: 44 0F 11 78 10     movups      xmmword ptr [rax+10h],xmm15
  00000001403E39A9: 48 8B 94 24 D0 06  mov         rdx,qword ptr [rsp+00000000000006D0h]
                    00 00
  00000001403E39B1: 48 8B 32           mov         rsi,qword ptr [rdx]
  00000001403E39B4: 48 8B 52 08        mov         rdx,qword ptr [rdx+8]
  00000001403E39B8: 48 89 94 24 A0 04  mov         qword ptr [rsp+00000000000004A0h],rdx
                    00 00
  00000001403E39C0: 48 89 B4 24 98 04  mov         qword ptr [rsp+0000000000000498h],rsi
                    00 00
  00000001403E39C8: 48 C7 84 24 B0 04  mov         qword ptr [rsp+00000000000004B0h],6
                    00 00 06 00 00 00
  00000001403E39D4: 48 8D 15 55 B4 2E  lea         rdx,[00000001406CEE30h]
                    00
  00000001403E39DB: 48 89 94 24 A8 04  mov         qword ptr [rsp+00000000000004A8h],rdx
                    00 00
  00000001403E39E3: BB 02 00 00 00     mov         ebx,2
  00000001403E39E8: 89 D9              mov         ecx,ebx
  00000001403E39EA: E8 11 02 D9 FF     call        0000000140173C00  ; path/filepath.join
  00000001403E39EF: 48 89 C1           mov         rcx,rax
  00000001403E39F2: 48 89 DF           mov         rdi,rbx
  00000001403E39F5: 48 8D 05 F4 F0 8C  lea         rax,[0000000140CB2AF0h]
                    00
  00000001403E39FC: 48 8D 9C 24 80 05  lea         rbx,[rsp+0000000000000580h]
                    00 00
  00000001403E3A04: E8 37 9F C2 FF     call        000000014000D940  ; runtime.mapassign_faststr
  00000001403E3A09: C6 00 01           mov         byte ptr [rax],1
  00000001403E3A0C: 48 8D 84 24 78 04  lea         rax,[rsp+0000000000000478h]
                    00 00
  00000001403E3A14: 44 0F 11 38        movups      xmmword ptr [rax],xmm15
  00000001403E3A18: 44 0F 11 78 10     movups      xmmword ptr [rax+10h],xmm15
  00000001403E3A1D: 48 8B 94 24 D0 06  mov         rdx,qword ptr [rsp+00000000000006D0h]
                    00 00
  00000001403E3A25: 48 8B 32           mov         rsi,qword ptr [rdx]
  00000001403E3A28: 48 8B 52 08        mov         rdx,qword ptr [rdx+8]
  00000001403E3A2C: 48 89 94 24 80 04  mov         qword ptr [rsp+0000000000000480h],rdx
                    00 00
  00000001403E3A34: 48 89 B4 24 78 04  mov         qword ptr [rsp+0000000000000478h],rsi
                    00 00
  00000001403E3A3C: 48 C7 84 24 90 04  mov         qword ptr [rsp+0000000000000490h],5
                    00 00 05 00 00 00
  00000001403E3A48: 48 8D 15 22 AA 2E  lea         rdx,[00000001406CE471h]
                    00
  00000001403E3A4F: 48 89 94 24 88 04  mov         qword ptr [rsp+0000000000000488h],rdx
                    00 00
  00000001403E3A57: BB 02 00 00 00     mov         ebx,2
  00000001403E3A5C: 89 D9              mov         ecx,ebx
  00000001403E3A5E: 66 90              nop
  00000001403E3A60: E8 9B 01 D9 FF     call        0000000140173C00  ; path/filepath.join
  00000001403E3A65: 48 89 C1           mov         rcx,rax
  00000001403E3A68: 48 89 DF           mov         rdi,rbx
  00000001403E3A6B: 48 8D 05 7E F0 8C  lea         rax,[0000000140CB2AF0h]
                    00
  00000001403E3A72: 48 8D 9C 24 80 05  lea         rbx,[rsp+0000000000000580h]
                    00 00
  00000001403E3A7A: E8 C1 9E C2 FF     call        000000014000D940  ; runtime.mapassign_faststr
  00000001403E3A7F: C6 00 01           mov         byte ptr [rax],1
  00000001403E3A82: 48 8D 84 24 58 04  lea         rax,[rsp+0000000000000458h]
                    00 00
  00000001403E3A8A: 44 0F 11 38        movups      xmmword ptr [rax],xmm15
  00000001403E3A8E: 44 0F 11 78 10     movups      xmmword ptr [rax+10h],xmm15
  00000001403E3A93: 48 8B 94 24 D0 06  mov         rdx,qword ptr [rsp+00000000000006D0h]
                    00 00
  00000001403E3A9B: 48 8B 32           mov         rsi,qword ptr [rdx]
  00000001403E3A9E: 48 8B 52 08        mov         rdx,qword ptr [rdx+8]
  00000001403E3AA2: 48 89 94 24 60 04  mov         qword ptr [rsp+0000000000000460h],rdx
                    00 00
  00000001403E3AAA: 48 89 B4 24 58 04  mov         qword ptr [rsp+0000000000000458h],rsi
                    00 00
  00000001403E3AB2: 48 C7 84 24 70 04  mov         qword ptr [rsp+0000000000000470h],5
                    00 00 05 00 00 00
  00000001403E3ABE: 48 8D 15 EC AA 2E  lea         rdx,[00000001406CE5B1h]
                    00
  00000001403E3AC5: 48 89 94 24 68 04  mov         qword ptr [rsp+0000000000000468h],rdx
                    00 00
  00000001403E3ACD: BB 02 00 00 00     mov         ebx,2
  00000001403E3AD2: 89 D9              mov         ecx,ebx
  00000001403E3AD4: E8 27 01 D9 FF     call        0000000140173C00  ; path/filepath.join
  00000001403E3AD9: 48 89 C1           mov         rcx,rax
  00000001403E3ADC: 48 89 DF           mov         rdi,rbx
  00000001403E3ADF: 48 8D 05 0A F0 8C  lea         rax,[0000000140CB2AF0h]
                    00
  00000001403E3AE6: 48 8D 9C 24 80 05  lea         rbx,[rsp+0000000000000580h]
                    00 00
  00000001403E3AEE: E8 4D 9E C2 FF     call        000000014000D940  ; runtime.mapassign_faststr
  00000001403E3AF3: C6 00 01           mov         byte ptr [rax],1
  00000001403E3AF6: 48 8D 84 24 38 04  lea         rax,[rsp+0000000000000438h]
                    00 00
  00000001403E3AFE: 44 0F 11 38        movups      xmmword ptr [rax],xmm15
  00000001403E3B02: 44 0F 11 78 10     movups      xmmword ptr [rax+10h],xmm15
  00000001403E3B07: 48 8B 94 24 D0 06  mov         rdx,qword ptr [rsp+00000000000006D0h]
                    00 00
  00000001403E3B0F: 48 8B 32           mov         rsi,qword ptr [rdx]
  00000001403E3B12: 48 8B 52 08        mov         rdx,qword ptr [rdx+8]
  00000001403E3B16: 48 89 94 24 40 04  mov         qword ptr [rsp+0000000000000440h],rdx
                    00 00
  00000001403E3B1E: 48 89 B4 24 38 04  mov         qword ptr [rsp+0000000000000438h],rsi
                    00 00
  00000001403E3B26: 48 C7 84 24 50 04  mov         qword ptr [rsp+0000000000000450h],4
                    00 00 04 00 00 00
  00000001403E3B32: 48 8D 15 49 9E 2E  lea         rdx,[00000001406CD982h]
                    00
  00000001403E3B39: 48 89 94 24 48 04  mov         qword ptr [rsp+0000000000000448h],rdx
                    00 00
  00000001403E3B41: BB 02 00 00 00     mov         ebx,2
  00000001403E3B46: 89 D9              mov         ecx,ebx
  00000001403E3B48: E8 B3 00 D9 FF     call        0000000140173C00  ; path/filepath.join
  00000001403E3B4D: 48 89 C1           mov         rcx,rax
  00000001403E3B50: 48 89 DF           mov         rdi,rbx
  00000001403E3B53: 48 8D 05 96 EF 8C  lea         rax,[0000000140CB2AF0h]
                    00
  00000001403E3B5A: 48 8D 9C 24 80 05  lea         rbx,[rsp+0000000000000580h]
                    00 00
  00000001403E3B62: E8 D9 9D C2 FF     call        000000014000D940  ; runtime.mapassign_faststr
  00000001403E3B67: C6 00 01           mov         byte ptr [rax],1
  00000001403E3B6A: 48 8D 84 24 18 04  lea         rax,[rsp+0000000000000418h]
                    00 00
  00000001403E3B72: 44 0F 11 38        movups      xmmword ptr [rax],xmm15
  00000001403E3B76: 44 0F 11 78 10     movups      xmmword ptr [rax+10h],xmm15
  00000001403E3B7B: 48 8B 94 24 D0 06  mov         rdx,qword ptr [rsp+00000000000006D0h]
                    00 00
  00000001403E3B83: 48 8B 32           mov         rsi,qword ptr [rdx]
  00000001403E3B86: 48 8B 52 08        mov         rdx,qword ptr [rdx+8]
  00000001403E3B8A: 48 89 94 24 20 04  mov         qword ptr [rsp+0000000000000420h],rdx
                    00 00
  00000001403E3B92: 48 89 B4 24 18 04  mov         qword ptr [rsp+0000000000000418h],rsi
                    00 00
  00000001403E3B9A: 48 C7 84 24 30 04  mov         qword ptr [rsp+0000000000000430h],12h
                    00 00 12 00 00 00
  00000001403E3BA6: 48 8D 15 A9 54 2F  lea         rdx,[00000001406D9056h]
                    00
  00000001403E3BAD: 48 89 94 24 28 04  mov         qword ptr [rsp+0000000000000428h],rdx
                    00 00
  00000001403E3BB5: BB 02 00 00 00     mov         ebx,2
  00000001403E3BBA: 89 D9              mov         ecx,ebx
  00000001403E3BBC: 0F 1F 40 00        nop         dword ptr [rax]
  00000001403E3BC0: E8 3B 00 D9 FF     call        0000000140173C00  ; path/filepath.join
  00000001403E3BC5: 48 89 C1           mov         rcx,rax
  00000001403E3BC8: 48 89 DF           mov         rdi,rbx
  00000001403E3BCB: 48 8D 05 1E EF 8C  lea         rax,[0000000140CB2AF0h]
                    00
  00000001403E3BD2: 48 8D 9C 24 80 05  lea         rbx,[rsp+0000000000000580h]
                    00 00
  00000001403E3BDA: E8 61 9D C2 FF     call        000000014000D940  ; runtime.mapassign_faststr
  00000001403E3BDF: C6 00 01           mov         byte ptr [rax],1
  00000001403E3BE2: 48 8B 15 F7 B2 D9  mov         rdx,qword ptr [000000014D17EEE0h]
                    0C
  00000001403E3BE9: 48 8B 35 F8 B2 D9  mov         rsi,qword ptr [000000014D17EEE8h]
                    0C
  00000001403E3BF0: EB 17              jmp         00000001403E3C09
  00000001403E3BF2: 48 8B 94 24 10 02  mov         rdx,qword ptr [rsp+0000000000000210h]
                    00 00
  00000001403E3BFA: 48 83 C2 10        add         rdx,10h
  00000001403E3BFE: 48 8B B4 24 78 01  mov         rsi,qword ptr [rsp+0000000000000178h]
                    00 00
  00000001403E3C06: 48 FF CE           dec         rsi
  00000001403E3C09: 48 85 F6           test        rsi,rsi
  00000001403E3C0C: 0F 8E EA 00 00 00  jle         00000001403E3CFC
  00000001403E3C12: 48 89 B4 24 78 01  mov         qword ptr [rsp+0000000000000178h],rsi
                    00 00
  00000001403E3C1A: 48 89 94 24 10 02  mov         qword ptr [rsp+0000000000000210h],rdx
                    00 00
  00000001403E3C22: 48 8B 4A 08        mov         rcx,qword ptr [rdx+8]
  00000001403E3C26: 48 8B 02           mov         rax,qword ptr [rdx]
  00000001403E3C29: 4C 8B 84 24 28 01  mov         r8,qword ptr [rsp+0000000000000128h]
                    00 00
  00000001403E3C31: 4C 39 C1           cmp         rcx,r8
  00000001403E3C34: 75 31              jne         00000001403E3C67
  00000001403E3C36: 48 89 8C 24 20 01  mov         qword ptr [rsp+0000000000000120h],rcx
                    00 00
  00000001403E3C3E: 48 89 84 24 B0 01  mov         qword ptr [rsp+00000000000001B0h],rax
                    00 00
  00000001403E3C46: 48 8B 9C 24 C0 01  mov         rbx,qword ptr [rsp+00000000000001C0h]
                    00 00
  00000001403E3C4E: E8 0D ED C1 FF     call        0000000140002960  ; runtime.memequal
  00000001403E3C53: 84 C0              test        al,al
  00000001403E3C55: 75 9B              jne         00000001403E3BF2
  00000001403E3C57: 48 8B 84 24 B0 01  mov         rax,qword ptr [rsp+00000000000001B0h]
                    00 00
  00000001403E3C5F: 48 8B 8C 24 20 01  mov         rcx,qword ptr [rsp+0000000000000120h]
                    00 00
  00000001403E3C67: 48 8D 94 24 F8 03  lea         rdx,[rsp+00000000000003F8h]
                    00 00
  00000001403E3C6F: 44 0F 11 3A        movups      xmmword ptr [rdx],xmm15
  00000001403E3C73: 44 0F 11 7A 10     movups      xmmword ptr [rdx+10h],xmm15
  00000001403E3C78: 48 8B 94 24 D0 06  mov         rdx,qword ptr [rsp+00000000000006D0h]
                    00 00
  00000001403E3C80: 4C 8B 02           mov         r8,qword ptr [rdx]
  00000001403E3C83: 48 8B 52 08        mov         rdx,qword ptr [rdx+8]
  00000001403E3C87: 48 89 94 24 00 04  mov         qword ptr [rsp+0000000000000400h],rdx
                    00 00
  00000001403E3C8F: 4C 89 84 24 F8 03  mov         qword ptr [rsp+00000000000003F8h],r8
                    00 00
  00000001403E3C97: 48 8D 1D 80 23 2F  lea         rbx,[00000001406D601Eh]
                    00
  00000001403E3C9E: 48 89 C7           mov         rdi,rax
  00000001403E3CA1: 48 89 CE           mov         rsi,rcx
  00000001403E3CA4: 48 8D 84 24 D8 00  lea         rax,[rsp+00000000000000D8h]
                    00 00
  00000001403E3CAC: B9 0F 00 00 00     mov         ecx,0Fh
  00000001403E3CB1: E8 0A 6C C8 FF     call        000000014006A8C0  ; runtime.concatstring2
  00000001403E3CB6: 48 89 9C 24 10 04  mov         qword ptr [rsp+0000000000000410h],rbx
                    00 00
  00000001403E3CBE: 48 89 84 24 08 04  mov         qword ptr [rsp+0000000000000408h],rax
                    00 00
  00000001403E3CC6: 48 8D 84 24 F8 03  lea         rax,[rsp+00000000000003F8h]
                    00 00
  00000001403E3CCE: BB 02 00 00 00     mov         ebx,2
  00000001403E3CD3: 89 D9              mov         ecx,ebx
  00000001403E3CD5: E8 26 FF D8 FF     call        0000000140173C00  ; path/filepath.join
  00000001403E3CDA: 48 89 C1           mov         rcx,rax
  00000001403E3CDD: 48 89 DF           mov         rdi,rbx
  00000001403E3CE0: 48 8D 05 09 EE 8C  lea         rax,[0000000140CB2AF0h]
                    00
  00000001403E3CE7: 48 8D 9C 24 80 05  lea         rbx,[rsp+0000000000000580h]
                    00 00
  00000001403E3CEF: E8 4C 9C C2 FF     call        000000014000D940  ; runtime.mapassign_faststr
  00000001403E3CF4: C6 00 01           mov         byte ptr [rax],1
  00000001403E3CF7: E9 F6 FE FF FF     jmp         00000001403E3BF2
  00000001403E3CFC: 48 8D 84 24 D8 03  lea         rax,[rsp+00000000000003D8h]
                    00 00
  00000001403E3D04: 44 0F 11 38        movups      xmmword ptr [rax],xmm15
  00000001403E3D08: 44 0F 11 78 10     movups      xmmword ptr [rax+10h],xmm15
  00000001403E3D0D: 48 8B 94 24 D0 06  mov         rdx,qword ptr [rsp+00000000000006D0h]
                    00 00
  00000001403E3D15: 48 8B 32           mov         rsi,qword ptr [rdx]
  00000001403E3D18: 48 8B 52 08        mov         rdx,qword ptr [rdx+8]
  00000001403E3D1C: 48 89 94 24 E0 03  mov         qword ptr [rsp+00000000000003E0h],rdx
                    00 00
  00000001403E3D24: 48 89 B4 24 D8 03  mov         qword ptr [rsp+00000000000003D8h],rsi
                    00 00
  00000001403E3D2C: 48 C7 84 24 F0 03  mov         qword ptr [rsp+00000000000003F0h],5
                    00 00 05 00 00 00
  00000001403E3D38: 48 8D 15 32 A7 2E  lea         rdx,[00000001406CE471h]
                    00
  00000001403E3D3F: 48 89 94 24 E8 03  mov         qword ptr [rsp+00000000000003E8h],rdx
                    00 00
  00000001403E3D47: BB 02 00 00 00     mov         ebx,2
  00000001403E3D4C: 89 D9              mov         ecx,ebx
  00000001403E3D4E: E8 AD FE D8 FF     call        0000000140173C00  ; path/filepath.join
  00000001403E3D53: B9 ED 01 00 00     mov         ecx,1EDh
  00000001403E3D58: E8 83 6C D0 FF     call        00000001400EA9E0  ; os.MkdirAll
  00000001403E3D5D: 0F 1F 00           nop         dword ptr [rax]
  00000001403E3D60: 48 85 C0           test        rax,rax
  00000001403E3D63: 0F 85 AC 0C 00 00  jne         00000001403E4A15
  00000001403E3D69: 48 8B 94 24 80 01  mov         rdx,qword ptr [rsp+0000000000000180h]
                    00 00
  00000001403E3D71: 48 83 FA 05        cmp         rdx,5
  00000001403E3D75: 0F 85 C6 02 00 00  jne         00000001403E4041
  00000001403E3D7B: 48 8B 94 24 F8 01  mov         rdx,qword ptr [rsp+00000000000001F8h]
                    00 00
  00000001403E3D83: 81 3A 64 65 62 75  cmp         dword ptr [rdx],75626564h
  00000001403E3D89: 0F 85 B2 02 00 00  jne         00000001403E4041
  00000001403E3D8F: 80 7A 04 67        cmp         byte ptr [rdx+4],67h
  00000001403E3D93: 0F 85 A8 02 00 00  jne         00000001403E4041
  00000001403E3D99: 48 8B 8C 24 D0 06  mov         rcx,qword ptr [rsp+00000000000006D0h]
                    00 00
  00000001403E3DA1: 48 8B 01           mov         rax,qword ptr [rcx]
  00000001403E3DA4: 48 8B 59 08        mov         rbx,qword ptr [rcx+8]
  00000001403E3DA8: E8 73 A6 02 00     call        000000014040E420  ; app/internal/project.hasWebUI
  00000001403E3DAD: 84 C0              test        al,al
  00000001403E3DAF: 74 1D              je          00000001403E3DCE
  00000001403E3DB1: 48 8B 8C 24 D0 06  mov         rcx,qword ptr [rsp+00000000000006D0h]
                    00 00
  00000001403E3DB9: 48 8B 01           mov         rax,qword ptr [rcx]
  00000001403E3DBC: 48 8B 59 08        mov         rbx,qword ptr [rcx+8]
  00000001403E3DC0: E8 5B AB 02 00     call        000000014040E920  ; app/internal/project.validateWebUIAssets
  00000001403E3DC5: 48 85 C0           test        rax,rax
  00000001403E3DC8: 0F 85 60 02 00 00  jne         00000001403E402E
  00000001403E3DCE: 48 8D 84 24 B8 03  lea         rax,[rsp+00000000000003B8h]
                    00 00
  00000001403E3DD6: 44 0F 11 38        movups      xmmword ptr [rax],xmm15
  00000001403E3DDA: 44 0F 11 78 10     movups      xmmword ptr [rax+10h],xmm15
  00000001403E3DDF: 48 8B 94 24 D0 06  mov         rdx,qword ptr [rsp+00000000000006D0h]
                    00 00
  00000001403E3DE7: 48 8B 32           mov         rsi,qword ptr [rdx]
  00000001403E3DEA: 48 8B 52 08        mov         rdx,qword ptr [rdx+8]
  00000001403E3DEE: 48 89 94 24 C0 03  mov         qword ptr [rsp+00000000000003C0h],rdx
                    00 00
  00000001403E3DF6: 48 89 B4 24 B8 03  mov         qword ptr [rsp+00000000000003B8h],rsi
                    00 00
  00000001403E3DFE: 48 C7 84 24 D0 03  mov         qword ptr [rsp+00000000000003D0h],0Eh
                    00 00 0E 00 00 00
  00000001403E3E0A: 48 8D 15 F1 14 2F  lea         rdx,[00000001406D5302h]
                    00
  00000001403E3E11: 48 89 94 24 C8 03  mov         qword ptr [rsp+00000000000003C8h],rdx
                    00 00
  00000001403E3E19: BB 02 00 00 00     mov         ebx,2
  00000001403E3E1E: 89 D9              mov         ecx,ebx
  00000001403E3E20: E8 DB FD D8 FF     call        0000000140173C00  ; path/filepath.join
  00000001403E3E25: 48 89 C1           mov         rcx,rax
  00000001403E3E28: 48 89 DF           mov         rdi,rbx
  00000001403E3E2B: 48 8D 05 BE EC 8C  lea         rax,[0000000140CB2AF0h]
                    00
  00000001403E3E32: 48 8D 9C 24 80 05  lea         rbx,[rsp+0000000000000580h]
                    00 00
  00000001403E3E3A: E8 01 9B C2 FF     call        000000014000D940  ; runtime.mapassign_faststr
  00000001403E3E3F: C6 00 01           mov         byte ptr [rax],1
  00000001403E3E42: 48 8B 94 24 D0 06  mov         rdx,qword ptr [rsp+00000000000006D0h]
                    00 00
  00000001403E3E4A: 48 8B 42 20        mov         rax,qword ptr [rdx+20h]
  00000001403E3E4E: 48 8B 5A 28        mov         rbx,qword ptr [rdx+28h]
  00000001403E3E52: B9 FF 01 00 00     mov         ecx,1FFh
  00000001403E3E57: E8 84 6B D0 FF     call        00000001400EA9E0  ; os.MkdirAll
  00000001403E3E5C: 48 8D 94 24 98 03  lea         rdx,[rsp+0000000000000398h]
                    00 00
  00000001403E3E64: 44 0F 11 3A        movups      xmmword ptr [rdx],xmm15
  00000001403E3E68: 44 0F 11 7A 10     movups      xmmword ptr [rdx+10h],xmm15
  00000001403E3E6D: 48 8B 94 24 D0 06  mov         rdx,qword ptr [rsp+00000000000006D0h]
                    00 00
  00000001403E3E75: 48 8B 72 20        mov         rsi,qword ptr [rdx+20h]
  00000001403E3E79: 48 8B 52 28        mov         rdx,qword ptr [rdx+28h]
  00000001403E3E7D: 48 89 94 24 A0 03  mov         qword ptr [rsp+00000000000003A0h],rdx
                    00 00
  00000001403E3E85: 48 89 B4 24 98 03  mov         qword ptr [rsp+0000000000000398h],rsi
                    00 00
  00000001403E3E8D: 48 8D 84 24 B8 00  lea         rax,[rsp+00000000000000B8h]
                    00 00
  00000001403E3E95: 48 8B 9C 24 C0 01  mov         rbx,qword ptr [rsp+00000000000001C0h]
                    00 00
  00000001403E3E9D: 48 8B 8C 24 28 01  mov         rcx,qword ptr [rsp+0000000000000128h]
                    00 00
  00000001403E3EA5: 48 8D 3D E7 DB 2E  lea         rdi,[00000001406D1A93h]
                    00
  00000001403E3EAC: BE 0A 00 00 00     mov         esi,0Ah
  00000001403E3EB1: E8 0A 6A C8 FF     call        000000014006A8C0  ; runtime.concatstring2
  00000001403E3EB6: 48 89 9C 24 B0 03  mov         qword ptr [rsp+00000000000003B0h],rbx
                    00 00
  00000001403E3EBE: 48 89 84 24 A8 03  mov         qword ptr [rsp+00000000000003A8h],rax
                    00 00
  00000001403E3EC6: 48 8D 84 24 98 03  lea         rax,[rsp+0000000000000398h]
                    00 00
  00000001403E3ECE: BB 02 00 00 00     mov         ebx,2
  00000001403E3ED3: 89 D9              mov         ecx,ebx
  00000001403E3ED5: E8 26 FD D8 FF     call        0000000140173C00  ; path/filepath.join
  00000001403E3EDA: 48 89 84 24 A8 01  mov         qword ptr [rsp+00000000000001A8h],rax
                    00 00
  00000001403E3EE2: 48 89 9C 24 18 01  mov         qword ptr [rsp+0000000000000118h],rbx
                    00 00
  00000001403E3EEA: 48 8B 94 24 D0 06  mov         rdx,qword ptr [rsp+00000000000006D0h]
                    00 00
  00000001403E3EF2: 48 8B 02           mov         rax,qword ptr [rdx]
  00000001403E3EF5: 48 8B 5A 08        mov         rbx,qword ptr [rdx+8]
  00000001403E3EF9: E8 42 EE 00 00     call        00000001403F2D40  ; app/internal/project.newDebugImportAnalysis
  00000001403E3EFE: 48 89 84 24 00 02  mov         qword ptr [rsp+0000000000000200h],rax
                    00 00
  00000001403E3F06: 48 8B 94 24 D0 06  mov         rdx,qword ptr [rsp+00000000000006D0h]
                    00 00
  00000001403E3F0E: 48 8B 32           mov         rsi,qword ptr [rdx]
  00000001403E3F11: 48 8B 5A 08        mov         rbx,qword ptr [rdx+8]
  00000001403E3F15: 48 8B 8C 24 A8 01  mov         rcx,qword ptr [rsp+00000000000001A8h]
                    00 00
  00000001403E3F1D: 48 8B BC 24 18 01  mov         rdi,qword ptr [rsp+0000000000000118h]
                    00 00
  00000001403E3F25: 49 89 C0           mov         r8,rax
  00000001403E3F28: 48 89 F0           mov         rax,rsi
  00000001403E3F2B: 48 8D B4 24 80 05  lea         rsi,[rsp+0000000000000580h]
                    00 00
  00000001403E3F33: E8 C8 31 00 00     call        00000001403E7100  ; app/internal/project.zipFilteredWithAnalysis
  00000001403E3F38: 0F 1F 84 00 00 00  nop         dword ptr [rax+rax+0000000000000000h]
                    00 00
  00000001403E3F40: 48 85 C0           test        rax,rax
  00000001403E3F43: 0F 84 8B 00 00 00  je          00000001403E3FD4
  00000001403E3F49: 44 0F 11 BC 24 88  movups      xmmword ptr [rsp+0000000000000388h],xmm15
                    03 00 00
  00000001403E3F52: 74 04              je          00000001403E3F58
  00000001403E3F54: 48 8B 40 08        mov         rax,qword ptr [rax+8]
  00000001403E3F58: 48 89 84 24 88 03  mov         qword ptr [rsp+0000000000000388h],rax
                    00 00
  00000001403E3F60: 48 89 9C 24 90 03  mov         qword ptr [rsp+0000000000000390h],rbx
                    00 00
  00000001403E3F68: 48 8D 05 15 14 30  lea         rax,[00000001406E5384h]
                    00
  00000001403E3F6F: BB 1C 00 00 00     mov         ebx,1Ch
  00000001403E3F74: 48 8D 8C 24 88 03  lea         rcx,[rsp+0000000000000388h]
                    00 00
  00000001403E3F7C: BF 01 00 00 00     mov         edi,1
  00000001403E3F81: 89 FE              mov         esi,edi
  00000001403E3F83: E8 B8 0C D5 FF     call        0000000140134C40  ; fmt.errorf
  00000001403E3F88: 48 85 C0           test        rax,rax
  00000001403E3F8B: 75 34              jne         00000001403E3FC1
  00000001403E3F8D: 90                 nop
  00000001403E3F8E: B8 10 00 00 00     mov         eax,10h
  00000001403E3F93: 48 8D 1D 0E B4 94  lea         rbx,[0000000140D2F3A8h]
                    00
  00000001403E3F9A: B9 01 00 00 00     mov         ecx,1
  00000001403E3F9F: 90                 nop
  00000001403E3FA0: E8 BB E9 C3 FF     call        0000000140022960  ; runtime.mallocgcSmallScanNoHeaderSC2
  00000001403E3FA5: 48 C7 40 08 1C 00  mov         qword ptr [rax+8],1Ch
                    00 00
  00000001403E3FAD: 48 8D 15 D0 13 30  lea         rdx,[00000001406E5384h]
                    00
  00000001403E3FB4: 48 89 10           mov         qword ptr [rax],rdx
  00000001403E3FB7: 48 89 C3           mov         rbx,rax
  00000001403E3FBA: 48 8D 05 67 86 9F  lea         rax,[0000000140DDC628h]
                    00
  00000001403E3FC1: 48 89 C1           mov         rcx,rax
  00000001403E3FC4: 48 89 DF           mov         rdi,rbx
  00000001403E3FC7: 31 C0              xor         eax,eax
  00000001403E3FC9: 31 DB              xor         ebx,ebx
  00000001403E3FCB: 48 81 C4 68 06 00  add         rsp,668h
                    00
  00000001403E3FD2: 5D                 pop         rbp
  00000001403E3FD3: C3                 ret
  00000001403E3FD4: 48 8B 84 24 D0 06  mov         rax,qword ptr [rsp+00000000000006D0h]
                    00 00
  00000001403E3FDC: 48 8B 9C 24 00 02  mov         rbx,qword ptr [rsp+0000000000000200h]
                    00 00
  00000001403E3FE4: 48 8B 8C 24 C0 01  mov         rcx,qword ptr [rsp+00000000000001C0h]
                    00 00
  00000001403E3FEC: 48 8B BC 24 28 01  mov         rdi,qword ptr [rsp+0000000000000128h]
                    00 00
  00000001403E3FF4: E8 47 D4 00 00     call        00000001403F1440  ; app/internal/project.(*Project).prepareDebugInterpreter
  00000001403E3FF9: 48 85 C0           test        rax,rax
  00000001403E3FFC: 74 13              je          00000001403E4011
  00000001403E3FFE: 48 89 C1           mov         rcx,rax
  00000001403E4001: 48 89 DF           mov         rdi,rbx
  00000001403E4004: 31 C0              xor         eax,eax
  00000001403E4006: 31 DB              xor         ebx,ebx
  00000001403E4008: 48 81 C4 68 06 00  add         rsp,668h
                    00
  00000001403E400F: 5D                 pop         rbp
  00000001403E4010: C3                 ret
  00000001403E4011: 48 8B 84 24 A8 01  mov         rax,qword ptr [rsp+00000000000001A8h]
                    00 00
  00000001403E4019: 48 8B 9C 24 18 01  mov         rbx,qword ptr [rsp+0000000000000118h]
                    00 00
  00000001403E4021: 31 C9              xor         ecx,ecx
  00000001403E4023: 31 FF              xor         edi,edi
  00000001403E4025: 48 81 C4 68 06 00  add         rsp,668h
                    00
  00000001403E402C: 5D                 pop         rbp
  00000001403E402D: C3                 ret
  00000001403E402E: 48 89 C1           mov         rcx,rax
  00000001403E4031: 48 89 DF           mov         rdi,rbx
  00000001403E4034: 31 C0              xor         eax,eax
  00000001403E4036: 31 DB              xor         ebx,ebx
  00000001403E4038: 48 81 C4 68 06 00  add         rsp,668h
                    00
  00000001403E403F: 5D                 pop         rbp
  00000001403E4040: C3                 ret
  00000001403E4041: 0F B6 94 24 B1 06  movzx       edx,byte ptr [rsp+00000000000006B1h]
                    00 00
  00000001403E4049: 84 D2              test        dl,dl
  00000001403E404B: 44 0F B6 84 24 B5  movzx       r8d,byte ptr [rsp+00000000000000B5h]
                    00 00 00
  00000001403E4054: 45 84 C0           test        r8b,r8b
  00000001403E4057: 75 14              jne         00000001403E406D
  00000001403E4059: 84 D2              test        dl,dl
  00000001403E405B: 48 8B 9C 24 28 01  mov         rbx,qword ptr [rsp+0000000000000128h]
                    00 00
  00000001403E4063: 48 8B 84 24 C0 01  mov         rax,qword ptr [rsp+00000000000001C0h]
                    00 00
  00000001403E406B: EB 3D              jmp         00000001403E40AA
  00000001403E406D: 88 94 24 B7 00 00  mov         byte ptr [rsp+00000000000000B7h],dl
                    00
  00000001403E4074: 31 C0              xor         eax,eax
  00000001403E4076: 48 8B 9C 24 C0 01  mov         rbx,qword ptr [rsp+00000000000001C0h]
                    00 00
  00000001403E407E: 48 8B 8C 24 28 01  mov         rcx,qword ptr [rsp+0000000000000128h]
                    00 00
  00000001403E4086: 48 8D 3D 76 B7 2E  lea         rdi,[00000001406CF803h]
                    00
  00000001403E408D: BE 07 00 00 00     mov         esi,7
  00000001403E4092: E8 29 68 C8 FF     call        000000014006A8C0  ; runtime.concatstring2
  00000001403E4097: 0F B6 94 24 B7 00  movzx       edx,byte ptr [rsp+00000000000000B7h]
                    00 00
  00000001403E409F: 84 D2              test        dl,dl
  00000001403E40A1: 44 0F B6 84 24 B5  movzx       r8d,byte ptr [rsp+00000000000000B5h]
                    00 00 00
  00000001403E40AA: 74 19              je          00000001403E40C5
  00000001403E40AC: 48 89 D9           mov         rcx,rbx
  00000001403E40AF: 48 8D 3D B0 98 2E  lea         rdi,[00000001406CD966h]
                    00
  00000001403E40B6: BE 04 00 00 00     mov         esi,4
  00000001403E40BB: 48 89 C3           mov         rbx,rax
  00000001403E40BE: 31 C0              xor         eax,eax
  00000001403E40C0: E8 FB 67 C8 FF     call        000000014006A8C0  ; runtime.concatstring2
  00000001403E40C5: 48 8D 94 24 68 03  lea         rdx,[rsp+0000000000000368h]
                    00 00
  00000001403E40CD: 44 0F 11 3A        movups      xmmword ptr [rdx],xmm15
  00000001403E40D1: 44 0F 11 7A 10     movups      xmmword ptr [rdx+10h],xmm15
  00000001403E40D6: 48 8B B4 24 D0 06  mov         rsi,qword ptr [rsp+00000000000006D0h]
                    00 00
  00000001403E40DE: 48 8B 7E 10        mov         rdi,qword ptr [rsi+10h]
  00000001403E40E2: 48 8B 76 18        mov         rsi,qword ptr [rsi+18h]
  00000001403E40E6: 48 89 B4 24 70 03  mov         qword ptr [rsp+0000000000000370h],rsi
                    00 00
  00000001403E40EE: 48 89 BC 24 68 03  mov         qword ptr [rsp+0000000000000368h],rdi
                    00 00
  00000001403E40F6: 48 89 9C 24 80 03  mov         qword ptr [rsp+0000000000000380h],rbx
                    00 00
  00000001403E40FE: 48 89 84 24 78 03  mov         qword ptr [rsp+0000000000000378h],rax
                    00 00
  00000001403E4106: 48 89 D0           mov         rax,rdx
  00000001403E4109: BB 02 00 00 00     mov         ebx,2
  00000001403E410E: 89 D9              mov         ecx,ebx
  00000001403E4110: E8 EB FA D8 FF     call        0000000140173C00  ; path/filepath.join
  00000001403E4115: 48 89 84 24 A0 01  mov         qword ptr [rsp+00000000000001A0h],rax
                    00 00
  00000001403E411D: 48 89 9C 24 10 01  mov         qword ptr [rsp+0000000000000110h],rbx
                    00 00
  00000001403E4125: E8 B6 E2 CD FF     call        00000001400C23E0  ; time.Now
  00000001403E412A: 48 89 84 24 80 01  mov         qword ptr [rsp+0000000000000180h],rax
                    00 00
  00000001403E4132: 48 89 9C 24 70 01  mov         qword ptr [rsp+0000000000000170h],rbx
                    00 00
  00000001403E413A: 48 89 8C 24 08 02  mov         qword ptr [rsp+0000000000000208h],rcx
                    00 00
  00000001403E4142: 48 8B 94 24 D0 06  mov         rdx,qword ptr [rsp+00000000000006D0h]
                    00 00
  00000001403E414A: 48 8B 02           mov         rax,qword ptr [rdx]
  00000001403E414D: 48 8B 5A 08        mov         rbx,qword ptr [rdx+8]
  00000001403E4151: E8 CA A2 02 00     call        000000014040E420  ; app/internal/project.hasWebUI
  00000001403E4156: 84 C0              test        al,al
  00000001403E4158: 74 1D              je          00000001403E4177
  00000001403E415A: 48 8B 8C 24 D0 06  mov         rcx,qword ptr [rsp+00000000000006D0h]
                    00 00
  00000001403E4162: 48 8B 01           mov         rax,qword ptr [rcx]
  00000001403E4165: 48 8B 59 08        mov         rbx,qword ptr [rcx+8]
  00000001403E4169: E8 B2 A7 02 00     call        000000014040E920  ; app/internal/project.validateWebUIAssets
  00000001403E416E: 48 85 C0           test        rax,rax
  00000001403E4171: 0F 85 8B 08 00 00  jne         00000001403E4A02
  00000001403E4177: 48 8B 94 24 D0 06  mov         rdx,qword ptr [rsp+00000000000006D0h]
                    00 00
  00000001403E417F: 48 8B 02           mov         rax,qword ptr [rdx]
  00000001403E4182: 48 8B 5A 08        mov         rbx,qword ptr [rdx+8]
  00000001403E4186: 48 8B 4A 20        mov         rcx,qword ptr [rdx+20h]
  00000001403E418A: 48 8B 7A 28        mov         rdi,qword ptr [rdx+28h]
  00000001403E418E: 48 8D B4 24 80 05  lea         rsi,[rsp+0000000000000580h]
                    00 00
  00000001403E4196: E8 65 9B 01 00     call        00000001403FDD00  ; app/internal/project.copyFiltered
  00000001403E419B: 0F 1F 44 00 00     nop         dword ptr [rax+rax]
  00000001403E41A0: 48 85 C0           test        rax,rax
  00000001403E41A3: 0F 85 46 08 00 00  jne         00000001403E49EF
  00000001403E41A9: 48 8B 84 24 D0 06  mov         rax,qword ptr [rsp+00000000000006D0h]
                    00 00
  00000001403E41B1: E8 4A 10 00 00     call        00000001403E5200  ; app/internal/project.(*Project).prepareAndroidSDK
  00000001403E41B6: 48 85 C0           test        rax,rax
  00000001403E41B9: 0F 84 8C 00 00 00  je          00000001403E424B
  00000001403E41BF: 44 0F 11 BC 24 58  movups      xmmword ptr [rsp+0000000000000358h],xmm15
                    03 00 00
  00000001403E41C8: 74 04              je          00000001403E41CE
  00000001403E41CA: 48 8B 40 08        mov         rax,qword ptr [rax+8]
  00000001403E41CE: 48 89 84 24 58 03  mov         qword ptr [rsp+0000000000000358h],rax
                    00 00
  00000001403E41D6: 48 89 9C 24 60 03  mov         qword ptr [rsp+0000000000000360h],rbx
                    00 00
  00000001403E41DE: 48 8D 05 9A 87 2F  lea         rax,[00000001406DC97Fh]
                    00
  00000001403E41E5: BB 15 00 00 00     mov         ebx,15h
  00000001403E41EA: 48 8D 8C 24 58 03  lea         rcx,[rsp+0000000000000358h]
                    00 00
  00000001403E41F2: BF 01 00 00 00     mov         edi,1
  00000001403E41F7: 89 FE              mov         esi,edi
  00000001403E41F9: E8 42 0A D5 FF     call        0000000140134C40  ; fmt.errorf
  00000001403E41FE: 66 90              nop
  00000001403E4200: 48 85 C0           test        rax,rax
  00000001403E4203: 75 33              jne         00000001403E4238
  00000001403E4205: 90                 nop
  00000001403E4206: B8 10 00 00 00     mov         eax,10h
  00000001403E420B: 48 8D 1D 96 B1 94  lea         rbx,[0000000140D2F3A8h]
                    00
  00000001403E4212: B9 01 00 00 00     mov         ecx,1
  00000001403E4217: E8 44 E7 C3 FF     call        0000000140022960  ; runtime.mallocgcSmallScanNoHeaderSC2
  00000001403E421C: 48 C7 40 08 15 00  mov         qword ptr [rax+8],15h
                    00 00
  00000001403E4224: 48 8D 15 54 87 2F  lea         rdx,[00000001406DC97Fh]
                    00
  00000001403E422B: 48 89 10           mov         qword ptr [rax],rdx
  00000001403E422E: 48 89 C3           mov         rbx,rax
  00000001403E4231: 48 8D 05 F0 83 9F  lea         rax,[0000000140DDC628h]
                    00
  00000001403E4238: 48 89 C1           mov         rcx,rax
  00000001403E423B: 48 89 DF           mov         rdi,rbx
  00000001403E423E: 31 C0              xor         eax,eax
  00000001403E4240: 31 DB              xor         ebx,ebx
  00000001403E4242: 48 81 C4 68 06 00  add         rsp,668h
                    00
  00000001403E4249: 5D                 pop         rbp
  00000001403E424A: C3                 ret
  00000001403E424B: 48 8B 84 24 D0 06  mov         rax,qword ptr [rsp+00000000000006D0h]
                    00 00
  00000001403E4253: 48 8D 1D 13 C3 2F  lea         rbx,[00000001406E056Dh]
                    00
  00000001403E425A: B9 18 00 00 00     mov         ecx,18h
  00000001403E425F: 48 8B BC 24 80 01  mov         rdi,qword ptr [rsp+0000000000000180h]
                    00 00
  00000001403E4267: 48 8B B4 24 70 01  mov         rsi,qword ptr [rsp+0000000000000170h]
                    00 00
  00000001403E426F: 4C 8B 84 24 08 02  mov         r8,qword ptr [rsp+0000000000000208h]
                    00 00
  00000001403E4277: E8 C4 86 00 00     call        00000001403EC940  ; app/internal/project.(*Project).buildStageTime
  00000001403E427C: 48 C7 84 24 48 06  mov         qword ptr [rsp+0000000000000648h],3
                    00 00 03 00 00 00
  00000001403E4288: 48 8D 15 21 92 2E  lea         rdx,[00000001406CD4B0h]
                    00
  00000001403E428F: 48 89 94 24 40 06  mov         qword ptr [rsp+0000000000000640h],rdx
                    00 00
  00000001403E4297: 48 C7 84 24 58 06  mov         qword ptr [rsp+0000000000000658h],4
                    00 00 04 00 00 00
  00000001403E42A3: 48 8D 15 DC 96 2E  lea         rdx,[00000001406CD986h]
                    00
  00000001403E42AA: 48 89 94 24 50 06  mov         qword ptr [rsp+0000000000000650h],rdx
                    00 00
  00000001403E42B2: 48 8D 05 D5 8D 2E  lea         rax,[00000001406CD08Eh]
                    00
  00000001403E42B9: BB 02 00 00 00     mov         ebx,2
  00000001403E42BE: 48 8D 8C 24 40 06  lea         rcx,[rsp+0000000000000640h]
                    00 00
  00000001403E42C6: 89 DF              mov         edi,ebx
  00000001403E42C8: 89 DE              mov         esi,ebx
  00000001403E42CA: E8 B1 33 E2 FF     call        0000000140207680  ; app/internal/toolchain.Command
  00000001403E42CF: 48 8B 94 24 D0 06  mov         rdx,qword ptr [rsp+00000000000006D0h]
                    00 00
  00000001403E42D7: 4C 8B 4A 28        mov         r9,qword ptr [rdx+28h]
  00000001403E42DB: 4C 8B 52 20        mov         r10,qword ptr [rdx+20h]
  00000001403E42DF: 4C 89 48 48        mov         qword ptr [rax+48h],r9
  00000001403E42E3: 83 3D 16 18 E0 0C  cmp         dword ptr [000000014D1E5B00h],0
                    00
  00000001403E42EA: 74 10              je          00000001403E42FC
  00000001403E42EC: 48 8B 48 40        mov         rcx,qword ptr [rax+40h]
  00000001403E42F0: E8 8B 9F CA FF     call        000000014008E280  ; runtime.gcWriteBarrier2
  00000001403E42F5: 4D 89 13           mov         qword ptr [r11],r10
  00000001403E42F8: 49 89 4B 08        mov         qword ptr [r11+8],rcx
  00000001403E42FC: 48 89 84 24 F0 01  mov         qword ptr [rsp+00000000000001F0h],rax
                    00 00
  00000001403E4304: 4C 89 50 40        mov         qword ptr [rax+40h],r10
  00000001403E4308: 48 89 D0           mov         rax,rdx
  00000001403E430B: E8 D0 63 02 00     call        000000014040A6E0  ; app/internal/project.(*Project).commandEnv
  00000001403E4310: 48 8B 94 24 F0 01  mov         rdx,qword ptr [rsp+00000000000001F0h]
                    00 00
  00000001403E4318: 48 89 5A 30        mov         qword ptr [rdx+30h],rbx
  00000001403E431C: 48 89 4A 38        mov         qword ptr [rdx+38h],rcx
  00000001403E4320: 83 3D D9 17 E0 0C  cmp         dword ptr [000000014D1E5B00h],0
                    00
  00000001403E4327: 75 0A              jne         00000001403E4333
  00000001403E4329: 48 8B 8C 24 60 06  mov         rcx,qword ptr [rsp+0000000000000660h]
                    00 00
  00000001403E4331: EB 29              jmp         00000001403E435C
  00000001403E4333: 48 8B 4A 28        mov         rcx,qword ptr [rdx+28h]
  00000001403E4337: 48 8B 5A 78        mov         rbx,qword ptr [rdx+78h]
  00000001403E433B: 0F 1F 44 00 00     nop         dword ptr [rax+rax]
  00000001403E4340: E8 7B 9F CA FF     call        000000014008E2C0  ; runtime.gcWriteBarrier4
  00000001403E4345: 49 89 03           mov         qword ptr [r11],rax
  00000001403E4348: 49 89 4B 08        mov         qword ptr [r11+8],rcx
  00000001403E434C: 48 8B 8C 24 60 06  mov         rcx,qword ptr [rsp+0000000000000660h]
                    00 00
  00000001403E4354: 49 89 4B 10        mov         qword ptr [r11+10h],rcx
  00000001403E4358: 49 89 5B 18        mov         qword ptr [r11+18h],rbx
  00000001403E435C: 48 89 42 28        mov         qword ptr [rdx+28h],rax
  00000001403E4360: 48 8D 05 C1 86 9F  lea         rax,[0000000140DDCA28h]
                    00
  00000001403E4367: 48 89 42 70        mov         qword ptr [rdx+70h],rax
  00000001403E436B: 48 89 4A 78        mov         qword ptr [rdx+78h],rcx
  00000001403E436F: E8 6C E0 CD FF     call        00000001400C23E0  ; time.Now
  00000001403E4374: 48 89 84 24 80 01  mov         qword ptr [rsp+0000000000000180h],rax
                    00 00
  00000001403E437C: 48 89 9C 24 70 01  mov         qword ptr [rsp+0000000000000170h],rbx
                    00 00
  00000001403E4384: 48 89 8C 24 08 02  mov         qword ptr [rsp+0000000000000208h],rcx
                    00 00
  00000001403E438C: 48 8B 84 24 F0 01  mov         rax,qword ptr [rsp+00000000000001F0h]
                    00 00
  00000001403E4394: E8 27 3A D9 FF     call        0000000140177DC0  ; os/exec.(*Cmd).Run
  00000001403E4399: 48 89 84 24 50 01  mov         qword ptr [rsp+0000000000000150h],rax
                    00 00
  00000001403E43A1: 48 89 9C 24 D8 01  mov         qword ptr [rsp+00000000000001D8h],rbx
                    00 00
  00000001403E43A9: 48 8B 84 24 D0 06  mov         rax,qword ptr [rsp+00000000000006D0h]
                    00 00
  00000001403E43B1: 48 8D 1D 0E E6 2E  lea         rbx,[00000001406D29C6h]
                    00
  00000001403E43B8: B9 0B 00 00 00     mov         ecx,0Bh
  00000001403E43BD: 48 8B BC 24 80 01  mov         rdi,qword ptr [rsp+0000000000000180h]
                    00 00
  00000001403E43C5: 48 8B B4 24 70 01  mov         rsi,qword ptr [rsp+0000000000000170h]
                    00 00
  00000001403E43CD: 4C 8B 84 24 08 02  mov         r8,qword ptr [rsp+0000000000000208h]
                    00 00
  00000001403E43D5: E8 66 85 00 00     call        00000001403EC940  ; app/internal/project.(*Project).buildStageTime
  00000001403E43DA: 48 8B 84 24 50 01  mov         rax,qword ptr [rsp+0000000000000150h]
                    00 00
  00000001403E43E2: 48 85 C0           test        rax,rax
  00000001403E43E5: 0F 84 20 01 00 00  je          00000001403E450B
  00000001403E43EB: 48 8B 94 24 60 06  mov         rdx,qword ptr [rsp+0000000000000660h]
                    00 00
  00000001403E43F3: 48 85 D2           test        rdx,rdx
  00000001403E43F6: 74 38              je          00000001403E4430
  00000001403E43F8: 48 8B 4A 08        mov         rcx,qword ptr [rdx+8]
  00000001403E43FC: 48 8B 72 18        mov         rsi,qword ptr [rdx+18h]
  00000001403E4400: 48 39 CE           cmp         rsi,rcx
  00000001403E4403: 0F 87 DC 0D 00 00  ja          00000001403E51E5
  00000001403E4409: 48 8B 3A           mov         rdi,qword ptr [rdx]
  00000001403E440C: 48 8B 52 10        mov         rdx,qword ptr [rdx+10h]
  00000001403E4410: 49 89 F0           mov         r8,rsi
  00000001403E4413: 48 29 D6           sub         rsi,rdx
  00000001403E4416: 4C 29 C1           sub         rcx,r8
  00000001403E4419: 48 C1 FE 3F        sar         rsi,3Fh
  00000001403E441D: 49 21 F0           and         r8,rsi
  00000001403E4420: 49 8D 1C 38        lea         rbx,[r8+rdi]
  00000001403E4424: 31 C0              xor         eax,eax
  00000001403E4426: E8 B5 6B C8 FF     call        000000014006AFE0  ; runtime.slicebytetostring
  00000001403E442B: 48 89 C1           mov         rcx,rax
  00000001403E442E: EB 0C              jmp         00000001403E443C
  00000001403E4430: BB 05 00 00 00     mov         ebx,5
  00000001403E4435: 48 8D 0D 03 A0 2E  lea         rcx,[00000001406CE43Fh]
                    00
  00000001403E443C: 48 89 C8           mov         rax,rcx
  00000001403E443F: 90                 nop
  00000001403E4440: E8 FB 2B D2 FF     call        0000000140107040  ; strings.TrimSpace
  00000001403E4445: 48 8D 8C 24 38 03  lea         rcx,[rsp+0000000000000338h]
                    00 00
  00000001403E444D: 44 0F 11 39        movups      xmmword ptr [rcx],xmm15
  00000001403E4451: 44 0F 11 79 10     movups      xmmword ptr [rcx+10h],xmm15
  00000001403E4456: 48 8B 8C 24 50 01  mov         rcx,qword ptr [rsp+0000000000000150h]
                    00 00
  00000001403E445E: 66 90              nop
  00000001403E4460: 48 85 C9           test        rcx,rcx
  00000001403E4463: 74 04              je          00000001403E4469
  00000001403E4465: 48 8B 49 08        mov         rcx,qword ptr [rcx+8]
  00000001403E4469: 48 89 8C 24 38 03  mov         qword ptr [rsp+0000000000000338h],rcx
                    00 00
  00000001403E4471: 48 8B 8C 24 D8 01  mov         rcx,qword ptr [rsp+00000000000001D8h]
                    00 00
  00000001403E4479: 48 89 8C 24 40 03  mov         qword ptr [rsp+0000000000000340h],rcx
                    00 00
  00000001403E4481: E8 3A 05 CA FF     call        00000001400849C0  ; runtime.convTstring
  00000001403E4486: 48 8D 0D 1B AF 92  lea         rcx,[0000000140D0F3A8h]
                    00
  00000001403E448D: 48 89 8C 24 48 03  mov         qword ptr [rsp+0000000000000348h],rcx
                    00 00
  00000001403E4495: 48 89 84 24 50 03  mov         qword ptr [rsp+0000000000000350h],rax
                    00 00
  00000001403E449D: 48 8D 05 86 E8 2F  lea         rax,[00000001406E2D2Ah]
                    00
  00000001403E44A4: BB 1A 00 00 00     mov         ebx,1Ah
  00000001403E44A9: 48 8D 8C 24 38 03  lea         rcx,[rsp+0000000000000338h]
                    00 00
  00000001403E44B1: BF 02 00 00 00     mov         edi,2
  00000001403E44B6: 89 FE              mov         esi,edi
  00000001403E44B8: E8 83 07 D5 FF     call        0000000140134C40  ; fmt.errorf
  00000001403E44BD: 0F 1F 00           nop         dword ptr [rax]
  00000001403E44C0: 48 85 C0           test        rax,rax
  00000001403E44C3: 75 33              jne         00000001403E44F8
  00000001403E44C5: 90                 nop
  00000001403E44C6: B8 10 00 00 00     mov         eax,10h
  00000001403E44CB: 48 8D 1D D6 AE 94  lea         rbx,[0000000140D2F3A8h]
                    00
  00000001403E44D2: B9 01 00 00 00     mov         ecx,1
  00000001403E44D7: E8 84 E4 C3 FF     call        0000000140022960  ; runtime.mallocgcSmallScanNoHeaderSC2
  00000001403E44DC: 48 C7 40 08 1A 00  mov         qword ptr [rax+8],1Ah
                    00 00
  00000001403E44E4: 48 8D 15 3F E8 2F  lea         rdx,[00000001406E2D2Ah]
                    00
  00000001403E44EB: 48 89 10           mov         qword ptr [rax],rdx
  00000001403E44EE: 48 89 C3           mov         rbx,rax
  00000001403E44F1: 48 8D 05 30 81 9F  lea         rax,[0000000140DDC628h]
                    00
  00000001403E44F8: 48 89 C1           mov         rcx,rax
  00000001403E44FB: 48 89 DF           mov         rdi,rbx
  00000001403E44FE: 31 C0              xor         eax,eax
  00000001403E4500: 31 DB              xor         ebx,ebx
  00000001403E4502: 48 81 C4 68 06 00  add         rsp,668h
                    00
  00000001403E4509: 5D                 pop         rbp
  00000001403E450A: C3                 ret
  00000001403E450B: 48 8B 84 24 D0 06  mov         rax,qword ptr [rsp+00000000000006D0h]
                    00 00
  00000001403E4513: E8 C8 61 02 00     call        000000014040A6E0  ; app/internal/project.(*Project).commandEnv
  00000001403E4518: 48 89 CF           mov         rdi,rcx
  00000001403E451B: 48 8B B4 24 C0 01  mov         rsi,qword ptr [rsp+00000000000001C0h]
                    00 00
  00000001403E4523: 4C 8B 84 24 28 01  mov         r8,qword ptr [rsp+0000000000000128h]
                    00 00
  00000001403E452B: 48 89 D9           mov         rcx,rbx
  00000001403E452E: 48 89 C3           mov         rbx,rax
  00000001403E4531: 48 8B 84 24 B8 01  mov         rax,qword ptr [rsp+00000000000001B8h]
                    00 00
  00000001403E4539: E8 82 37 E2 FF     call        0000000140207CC0  ; app/internal/toolchain.(*Paths).AndroidEnvironment
  00000001403E453E: 66 90              nop
  00000001403E4540: 48 85 FF           test        rdi,rdi
  00000001403E4543: 0F 85 93 04 00 00  jne         00000001403E49DC
  00000001403E4549: 48 89 84 24 E0 01  mov         qword ptr [rsp+00000000000001E0h],rax
                    00 00
  00000001403E4551: 48 89 8C 24 60 01  mov         qword ptr [rsp+0000000000000160h],rcx
                    00 00
  00000001403E4559: 48 89 9C 24 58 01  mov         qword ptr [rsp+0000000000000158h],rbx
                    00 00
  00000001403E4561: 48 89 E2           mov         rdx,rsp
  00000001403E4564: 4C 8D 9C 24 78 06  lea         r11,[rsp+0000000000000678h]
                    00 00
  00000001403E456C: 45 0F 10 33        movups      xmm14,xmmword ptr [r11]
  00000001403E4570: 44 0F 11 32        movups      xmmword ptr [rdx],xmm14
  00000001403E4574: 45 0F 10 73 10     movups      xmm14,xmmword ptr [r11+10h]
  00000001403E4579: 44 0F 11 72 10     movups      xmmword ptr [rdx+10h],xmm14
  00000001403E457E: 45 0F 10 73 20     movups      xmm14,xmmword ptr [r11+20h]
  00000001403E4583: 44 0F 11 72 20     movups      xmmword ptr [rdx+20h],xmm14
  00000001403E4588: 45 0F 10 73 30     movups      xmm14,xmmword ptr [r11+30h]
  00000001403E458D: 44 0F 11 72 30     movups      xmmword ptr [rdx+30h],xmm14
  00000001403E4592: 45 0F 10 73 40     movups      xmm14,xmmword ptr [r11+40h]
  00000001403E4597: 44 0F 11 72 40     movups      xmmword ptr [rdx+40h],xmm14
  00000001403E459C: 45 0F 10 73 48     movups      xmm14,xmmword ptr [r11+48h]
  00000001403E45A1: 44 0F 11 72 48     movups      xmmword ptr [rdx+48h],xmm14
  00000001403E45A6: 44 0F 11 7C 24 58  movups      xmmword ptr [rsp+58h],xmm15
  00000001403E45AC: 48 C7 44 24 68 00  mov         qword ptr [rsp+68h],0
                    00 00 00
  00000001403E45B5: 48 8D 3D B1 BC 2E  lea         rdi,[00000001406D026Dh]
                    00
  00000001403E45BC: BE 08 00 00 00     mov         esi,8
  00000001403E45C1: 49 89 C0           mov         r8,rax
  00000001403E45C4: 49 89 D9           mov         r9,rbx
  00000001403E45C7: 49 89 CA           mov         r10,rcx
  00000001403E45CA: 48 8B 84 24 D0 06  mov         rax,qword ptr [rsp+00000000000006D0h]
                    00 00
  00000001403E45D2: 48 8D 1D 4A 95 2F  lea         rbx,[00000001406DDB23h]
                    00
  00000001403E45D9: B9 16 00 00 00     mov         ecx,16h
  00000001403E45DE: 66 90              nop
  00000001403E45E0: E8 5B 8F 00 00     call        00000001403ED540  ; app/internal/project.(*Project).newCompileCommand
  00000001403E45E5: 48 85 DB           test        rbx,rbx
  00000001403E45E8: 0F 85 DB 03 00 00  jne         00000001403E49C9
  00000001403E45EE: 48 8B 8C 24 D0 06  mov         rcx,qword ptr [rsp+00000000000006D0h]
                    00 00
  00000001403E45F6: 48 8B 51 28        mov         rdx,qword ptr [rcx+28h]
  00000001403E45FA: 48 8B 59 20        mov         rbx,qword ptr [rcx+20h]
  00000001403E45FE: 48 89 50 48        mov         qword ptr [rax+48h],rdx
  00000001403E4602: 83 3D F7 14 E0 0C  cmp         dword ptr [000000014D1E5B00h],0
                    00
  00000001403E4609: 75 0A              jne         00000001403E4615
  00000001403E460B: 48 8B 94 24 60 06  mov         rdx,qword ptr [rsp+0000000000000660h]
                    00 00
  00000001403E4613: EB 27              jmp         00000001403E463C
  00000001403E4615: 48 8B 50 40        mov         rdx,qword ptr [rax+40h]
  00000001403E4619: 48 8B 70 78        mov         rsi,qword ptr [rax+78h]
  00000001403E461D: 0F 1F 00           nop         dword ptr [rax]
  00000001403E4620: E8 9B 9C CA FF     call        000000014008E2C0  ; runtime.gcWriteBarrier4
  00000001403E4625: 49 89 1B           mov         qword ptr [r11],rbx
  00000001403E4628: 49 89 53 08        mov         qword ptr [r11+8],rdx
  00000001403E462C: 48 8B 94 24 60 06  mov         rdx,qword ptr [rsp+0000000000000660h]
                    00 00
  00000001403E4634: 49 89 53 10        mov         qword ptr [r11+10h],rdx
  00000001403E4638: 49 89 73 18        mov         qword ptr [r11+18h],rsi
  00000001403E463C: 48 89 84 24 E8 01  mov         qword ptr [rsp+00000000000001E8h],rax
                    00 00
  00000001403E4644: 48 89 58 40        mov         qword ptr [rax+40h],rbx
  00000001403E4648: 48 8D 0D D9 83 9F  lea         rcx,[0000000140DDCA28h]
                    00
  00000001403E464F: 48 89 48 70        mov         qword ptr [rax+70h],rcx
  00000001403E4653: 48 89 50 78        mov         qword ptr [rax+78h],rdx
  00000001403E4657: E8 84 DD CD FF     call        00000001400C23E0  ; time.Now
  00000001403E465C: 48 89 84 24 80 01  mov         qword ptr [rsp+0000000000000180h],rax
                    00 00
  00000001403E4664: 48 89 9C 24 70 01  mov         qword ptr [rsp+0000000000000170h],rbx
                    00 00
  00000001403E466C: 48 89 8C 24 08 02  mov         qword ptr [rsp+0000000000000208h],rcx
                    00 00
  00000001403E4674: 48 8B 84 24 E8 01  mov         rax,qword ptr [rsp+00000000000001E8h]
                    00 00
  00000001403E467C: 0F 1F 40 00        nop         dword ptr [rax]
  00000001403E4680: E8 3B 37 D9 FF     call        0000000140177DC0  ; os/exec.(*Cmd).Run
  00000001403E4685: 48 89 84 24 50 01  mov         qword ptr [rsp+0000000000000150h],rax
                    00 00
  00000001403E468D: 48 89 9C 24 D8 01  mov         qword ptr [rsp+00000000000001D8h],rbx
                    00 00
  00000001403E4695: 48 8B 84 24 D0 06  mov         rax,qword ptr [rsp+00000000000006D0h]
                    00 00
  00000001403E469D: 48 8D 1D C1 39 2F  lea         rbx,[00000001406D8065h]
                    00
  00000001403E46A4: B9 11 00 00 00     mov         ecx,11h
  00000001403E46A9: 48 8B BC 24 80 01  mov         rdi,qword ptr [rsp+0000000000000180h]
                    00 00
  00000001403E46B1: 48 8B B4 24 70 01  mov         rsi,qword ptr [rsp+0000000000000170h]
                    00 00
  00000001403E46B9: 4C 8B 84 24 08 02  mov         r8,qword ptr [rsp+0000000000000208h]
                    00 00
  00000001403E46C1: E8 7A 82 00 00     call        00000001403EC940  ; app/internal/project.(*Project).buildStageTime
  00000001403E46C6: 48 8B 8C 24 50 01  mov         rcx,qword ptr [rsp+0000000000000150h]
                    00 00
  00000001403E46CE: 48 85 C9           test        rcx,rcx
  00000001403E46D1: 0F 84 95 00 00 00  je          00000001403E476C
  00000001403E46D7: 48 8B 94 24 60 06  mov         rdx,qword ptr [rsp+0000000000000660h]
                    00 00
  00000001403E46DF: 90                 nop
  00000001403E46E0: 48 85 D2           test        rdx,rdx
  00000001403E46E3: 74 40              je          00000001403E4725
  00000001403E46E5: 48 8B 72 08        mov         rsi,qword ptr [rdx+8]
  00000001403E46E9: 48 8B 7A 18        mov         rdi,qword ptr [rdx+18h]
  00000001403E46ED: 48 39 FE           cmp         rsi,rdi
  00000001403E46F0: 0F 82 E8 0A 00 00  jb          00000001403E51DE
  00000001403E46F6: 4C 8B 02           mov         r8,qword ptr [rdx]
  00000001403E46F9: 48 8B 52 10        mov         rdx,qword ptr [rdx+10h]
  00000001403E46FD: 49 89 F9           mov         r9,rdi
  00000001403E4700: 48 29 D7           sub         rdi,rdx
  00000001403E4703: 4C 29 CE           sub         rsi,r9
  00000001403E4706: 48 C1 FF 3F        sar         rdi,3Fh
  00000001403E470A: 49 21 F9           and         r9,rdi
  00000001403E470D: 4B 8D 1C 08        lea         rbx,[r8+r9]
  00000001403E4711: 31 C0              xor         eax,eax
  00000001403E4713: 48 89 F1           mov         rcx,rsi
  00000001403E4716: E8 C5 68 C8 FF     call        000000014006AFE0  ; runtime.slicebytetostring
  00000001403E471B: 48 8B 8C 24 50 01  mov         rcx,qword ptr [rsp+0000000000000150h]
                    00 00
  00000001403E4723: EB 0C              jmp         00000001403E4731
  00000001403E4725: BB 05 00 00 00     mov         ebx,5
  00000001403E472A: 48 8D 05 0E 9D 2E  lea         rax,[00000001406CE43Fh]
                    00
  00000001403E4731: 48 8B 94 24 E8 01  mov         rdx,qword ptr [rsp+00000000000001E8h]
                    00 00
  00000001403E4739: 4C 8B 0A           mov         r9,qword ptr [rdx]
  00000001403E473C: 48 8B 52 08        mov         rdx,qword ptr [rdx+8]
  00000001403E4740: 48 8B BC 24 D8 01  mov         rdi,qword ptr [rsp+00000000000001D8h]
                    00 00
  00000001403E4748: 48 89 C6           mov         rsi,rax
  00000001403E474B: 49 89 D8           mov         r8,rbx
  00000001403E474E: 4C 89 C8           mov         rax,r9
  00000001403E4751: 48 89 D3           mov         rbx,rdx
  00000001403E4754: E8 A7 93 00 00     call        00000001403EDB00  ; app/internal/project.formatCompileFailure
  00000001403E4759: 48 89 C1           mov         rcx,rax
  00000001403E475C: 48 89 DF           mov         rdi,rbx
  00000001403E475F: 31 C0              xor         eax,eax
  00000001403E4761: 31 DB              xor         ebx,ebx
  00000001403E4763: 48 81 C4 68 06 00  add         rsp,668h
                    00
  00000001403E476A: 5D                 pop         rbp
  00000001403E476B: C3                 ret
  00000001403E476C: E8 6F DC CD FF     call        00000001400C23E0  ; time.Now
  00000001403E4771: 48 89 84 24 80 01  mov         qword ptr [rsp+0000000000000180h],rax
                    00 00
  00000001403E4779: 48 89 9C 24 70 01  mov         qword ptr [rsp+0000000000000170h],rbx
                    00 00
  00000001403E4781: 48 89 8C 24 08 02  mov         qword ptr [rsp+0000000000000208h],rcx
                    00 00
  00000001403E4789: 48 8D 84 24 18 03  lea         rax,[rsp+0000000000000318h]
                    00 00
  00000001403E4791: 44 0F 11 38        movups      xmmword ptr [rax],xmm15
  00000001403E4795: 44 0F 11 78 10     movups      xmmword ptr [rax+10h],xmm15
  00000001403E479A: 48 8B 84 24 D0 06  mov         rax,qword ptr [rsp+00000000000006D0h]
                    00 00
  00000001403E47A2: 48 8B 58 20        mov         rbx,qword ptr [rax+20h]
  00000001403E47A6: 48 8B 48 28        mov         rcx,qword ptr [rax+28h]
  00000001403E47AA: 31 C0              xor         eax,eax
  00000001403E47AC: 48 8D 3D E1 81 2F  lea         rdi,[00000001406DC994h]
                    00
  00000001403E47B3: BE 15 00 00 00     mov         esi,15h
  00000001403E47B8: E8 03 61 C8 FF     call        000000014006A8C0  ; runtime.concatstring2
  00000001403E47BD: 48 89 9C 24 20 03  mov         qword ptr [rsp+0000000000000320h],rbx
                    00 00
  00000001403E47C5: 48 89 84 24 18 03  mov         qword ptr [rsp+0000000000000318h],rax
                    00 00
  00000001403E47CD: 48 8B 84 24 D0 06  mov         rax,qword ptr [rsp+00000000000006D0h]
                    00 00
  00000001403E47D5: 48 8B 58 20        mov         rbx,qword ptr [rax+20h]
  00000001403E47D9: 48 8B 48 28        mov         rcx,qword ptr [rax+28h]
  00000001403E47DD: 31 C0              xor         eax,eax
  00000001403E47DF: 48 8D 3D 42 6D 2F  lea         rdi,[00000001406DB528h]
                    00
  00000001403E47E6: BE 14 00 00 00     mov         esi,14h
  00000001403E47EB: E8 D0 60 C8 FF     call        000000014006A8C0  ; runtime.concatstring2
  00000001403E47F0: 48 89 9C 24 30 03  mov         qword ptr [rsp+0000000000000330h],rbx
                    00 00
  00000001403E47F8: 48 89 84 24 28 03  mov         qword ptr [rsp+0000000000000328h],rax
                    00 00
  00000001403E4800: 0F B6 84 24 B5 00  movzx       eax,byte ptr [rsp+00000000000000B5h]
                    00 00
  00000001403E4808: 84 C0              test        al,al
  00000001403E480A: 75 19              jne         00000001403E4825
  00000001403E480C: BA 02 00 00 00     mov         edx,2
  00000001403E4811: BE 02 00 00 00     mov         esi,2
  00000001403E4816: 48 8D BC 24 18 03  lea         rdi,[rsp+0000000000000318h]
                    00 00
  00000001403E481E: 66 90              nop
  00000001403E4820: E9 97 03 00 00     jmp         00000001403E4BBC
  00000001403E4825: 48 8D 84 24 F8 02  lea         rax,[rsp+00000000000002F8h]
                    00 00
  00000001403E482D: 44 0F 11 38        movups      xmmword ptr [rax],xmm15
  00000001403E4831: 44 0F 11 78 10     movups      xmmword ptr [rax+10h],xmm15
  00000001403E4836: 48 8B 94 24 D0 06  mov         rdx,qword ptr [rsp+00000000000006D0h]
                    00 00
  00000001403E483E: 48 8B 72 20        mov         rsi,qword ptr [rdx+20h]
  00000001403E4842: 48 8B 52 28        mov         rdx,qword ptr [rdx+28h]
  00000001403E4846: 48 89 94 24 00 03  mov         qword ptr [rsp+0000000000000300h],rdx
                    00 00
  00000001403E484E: 48 89 B4 24 F8 02  mov         qword ptr [rsp+00000000000002F8h],rsi
                    00 00
  00000001403E4856: 48 C7 84 24 10 03  mov         qword ptr [rsp+0000000000000310h],14h
                    00 00 14 00 00 00
  00000001403E4862: 48 8D 15 D3 6C 2F  lea         rdx,[00000001406DB53Ch]
                    00
  00000001403E4869: 48 89 94 24 08 03  mov         qword ptr [rsp+0000000000000308h],rdx
                    00 00
  00000001403E4871: BB 02 00 00 00     mov         ebx,2
  00000001403E4876: 89 D9              mov         ecx,ebx
  00000001403E4878: E8 83 F3 D8 FF     call        0000000140173C00  ; path/filepath.join
  00000001403E487D: 0F 1F 00           nop         dword ptr [rax]
  00000001403E4880: E8 BB DD FF FF     call        00000001403E2640  ; app/internal/project.importedAndroidLibraries
  00000001403E4885: 48 85 FF           test        rdi,rdi
  00000001403E4888: 0F 85 28 01 00 00  jne         00000001403E49B6
  00000001403E488E: 48 89 84 24 D0 01  mov         qword ptr [rsp+00000000000001D0h],rax
                    00 00
  00000001403E4896: 48 89 9C 24 40 01  mov         qword ptr [rsp+0000000000000140h],rbx
                    00 00
  00000001403E489E: 48 89 8C 24 48 01  mov         qword ptr [rsp+0000000000000148h],rcx
                    00 00
  00000001403E48A6: 48 8D 84 24 C8 02  lea         rax,[rsp+00000000000002C8h]
                    00 00
  00000001403E48AE: 44 0F 11 38        movups      xmmword ptr [rax],xmm15
  00000001403E48B2: 44 0F 11 78 10     movups      xmmword ptr [rax+10h],xmm15
  00000001403E48B7: 44 0F 11 78 20     movups      xmmword ptr [rax+20h],xmm15
  00000001403E48BC: 48 8B 94 24 D0 06  mov         rdx,qword ptr [rsp+00000000000006D0h]
                    00 00
  00000001403E48C4: 48 8B 72 20        mov         rsi,qword ptr [rdx+20h]
  00000001403E48C8: 48 8B 52 28        mov         rdx,qword ptr [rdx+28h]
  00000001403E48CC: 48 89 94 24 D0 02  mov         qword ptr [rsp+00000000000002D0h],rdx
                    00 00
  00000001403E48D4: 48 89 B4 24 C8 02  mov         qword ptr [rsp+00000000000002C8h],rsi
                    00 00
  00000001403E48DC: 48 C7 84 24 E0 02  mov         qword ptr [rsp+00000000000002E0h],0Eh
                    00 00 0E 00 00 00
  00000001403E48E8: 48 8D 15 13 0A 2F  lea         rdx,[00000001406D5302h]
                    00
  00000001403E48EF: 48 89 94 24 D8 02  mov         qword ptr [rsp+00000000000002D8h],rdx
                    00 00
  00000001403E48F7: 48 8B 94 24 28 01  mov         rdx,qword ptr [rsp+0000000000000128h]
                    00 00
  00000001403E48FF: 48 89 94 24 F0 02  mov         qword ptr [rsp+00000000000002F0h],rdx
                    00 00
  00000001403E4907: 48 8B 94 24 C0 01  mov         rdx,qword ptr [rsp+00000000000001C0h]
                    00 00
  00000001403E490F: 48 89 94 24 E8 02  mov         qword ptr [rsp+00000000000002E8h],rdx
                    00 00
  00000001403E4917: BB 03 00 00 00     mov         ebx,3
  00000001403E491C: 89 D9              mov         ecx,ebx
  00000001403E491E: 66 90              nop
  00000001403E4920: E8 DB F2 D8 FF     call        0000000140173C00  ; path/filepath.join
  00000001403E4925: 48 89 84 24 98 01  mov         qword ptr [rsp+0000000000000198h],rax
                    00 00
  00000001403E492D: 48 89 9C 24 08 01  mov         qword ptr [rsp+0000000000000108h],rbx
                    00 00
  00000001403E4935: 48 8B 8C 24 48 01  mov         rcx,qword ptr [rsp+0000000000000148h]
                    00 00
  00000001403E493D: 48 89 C7           mov         rdi,rax
  00000001403E4940: 48 89 DE           mov         rsi,rbx
  00000001403E4943: 48 8B 84 24 D0 01  mov         rax,qword ptr [rsp+00000000000001D0h]
                    00 00
  00000001403E494B: 48 8B 9C 24 40 01  mov         rbx,qword ptr [rsp+0000000000000140h]
                    00 00
  00000001403E4953: E8 E8 E1 FF FF     call        00000001403E2B40  ; app/internal/project.localAndroidLibraries
  00000001403E4958: 48 85 FF           test        rdi,rdi
  00000001403E495B: 75 46              jne         00000001403E49A3
  00000001403E495D: 48 8B BC 24 98 01  mov         rdi,qword ptr [rsp+0000000000000198h]
                    00 00
  00000001403E4965: 48 8B B4 24 08 01  mov         rsi,qword ptr [rsp+0000000000000108h]
                    00 00
  00000001403E496D: E8 2E E5 FF FF     call        00000001403E2EA0  ; app/internal/project.resolveAndroidLibraries
  00000001403E4972: 48 85 FF           test        rdi,rdi
  00000001403E4975: 75 19              jne         00000001403E4990
  00000001403E4977: 31 C9              xor         ecx,ecx
  00000001403E4979: BA 02 00 00 00     mov         edx,2
  00000001403E497E: BE 02 00 00 00     mov         esi,2
  00000001403E4983: 48 8D BC 24 18 03  lea         rdi,[rsp+0000000000000318h]
                    00 00
  00000001403E498B: E9 BB 00 00 00     jmp         00000001403E4A4B
  00000001403E4990: 31 C0              xor         eax,eax
  00000001403E4992: 31 DB              xor         ebx,ebx
  00000001403E4994: 48 89 F9           mov         rcx,rdi
  00000001403E4997: 48 89 F7           mov         rdi,rsi
  00000001403E499A: 48 81 C4 68 06 00  add         rsp,668h
                    00
  00000001403E49A1: 5D                 pop         rbp
  00000001403E49A2: C3                 ret
  00000001403E49A3: 31 C0              xor         eax,eax
  00000001403E49A5: 31 DB              xor         ebx,ebx
  00000001403E49A7: 48 89 F9           mov         rcx,rdi
  00000001403E49AA: 48 89 F7           mov         rdi,rsi
  00000001403E49AD: 48 81 C4 68 06 00  add         rsp,668h
                    00
  00000001403E49B4: 5D                 pop         rbp
  00000001403E49B5: C3                 ret
  00000001403E49B6: 31 C0              xor         eax,eax
  00000001403E49B8: 31 DB              xor         ebx,ebx
  00000001403E49BA: 48 89 F9           mov         rcx,rdi
  00000001403E49BD: 48 89 F7           mov         rdi,rsi
  00000001403E49C0: 48 81 C4 68 06 00  add         rsp,668h
                    00
  00000001403E49C7: 5D                 pop         rbp
  00000001403E49C8: C3                 ret
  00000001403E49C9: 31 C0              xor         eax,eax
  00000001403E49CB: 48 89 CF           mov         rdi,rcx
  00000001403E49CE: 48 89 D9           mov         rcx,rbx
  00000001403E49D1: 31 DB              xor         ebx,ebx
  00000001403E49D3: 48 81 C4 68 06 00  add         rsp,668h
                    00
  00000001403E49DA: 5D                 pop         rbp
  00000001403E49DB: C3                 ret
  00000001403E49DC: 31 C0              xor         eax,eax
  00000001403E49DE: 31 DB              xor         ebx,ebx
  00000001403E49E0: 48 89 F9           mov         rcx,rdi
  00000001403E49E3: 48 89 F7           mov         rdi,rsi
  00000001403E49E6: 48 81 C4 68 06 00  add         rsp,668h
                    00
  00000001403E49ED: 5D                 pop         rbp
  00000001403E49EE: C3                 ret
  00000001403E49EF: 48 89 C1           mov         rcx,rax
  00000001403E49F2: 48 89 DF           mov         rdi,rbx
  00000001403E49F5: 31 C0              xor         eax,eax
  00000001403E49F7: 31 DB              xor         ebx,ebx
  00000001403E49F9: 48 81 C4 68 06 00  add         rsp,668h
                    00
  00000001403E4A00: 5D                 pop         rbp
  00000001403E4A01: C3                 ret
  00000001403E4A02: 48 89 C1           mov         rcx,rax
  00000001403E4A05: 48 89 DF           mov         rdi,rbx
  00000001403E4A08: 31 C0              xor         eax,eax
  00000001403E4A0A: 31 DB              xor         ebx,ebx
  00000001403E4A0C: 48 81 C4 68 06 00  add         rsp,668h
                    00
  00000001403E4A13: 5D                 pop         rbp
  00000001403E4A14: C3                 ret
  00000001403E4A15: 48 89 C1           mov         rcx,rax
  00000001403E4A18: 48 89 DF           mov         rdi,rbx
  00000001403E4A1B: 31 C0              xor         eax,eax
  00000001403E4A1D: 31 DB              xor         ebx,ebx
  00000001403E4A1F: 48 81 C4 68 06 00  add         rsp,668h
                    00
  00000001403E4A26: 5D                 pop         rbp
  00000001403E4A27: C3                 ret
  00000001403E4A28: 4A 89 04 07        mov         qword ptr [rdi+r8],rax
  00000001403E4A2C: 48 8B 84 24 10 02  mov         rax,qword ptr [rsp+0000000000000210h]
                    00 00
  00000001403E4A34: 48 83 C0 10        add         rax,10h
  00000001403E4A38: 48 8B 9C 24 78 01  mov         rbx,qword ptr [rsp+0000000000000178h]
                    00 00
  00000001403E4A40: 48 FF CB           dec         rbx
  00000001403E4A43: 49 89 C8           mov         r8,rcx
  00000001403E4A46: 89 F1              mov         ecx,esi
  00000001403E4A48: 4C 89 C6           mov         rsi,r8
  00000001403E4A4B: 48 85 DB           test        rbx,rbx
  00000001403E4A4E: 0F 8E 68 01 00 00  jle         00000001403E4BBC
  00000001403E4A54: 48 89 9C 24 78 01  mov         qword ptr [rsp+0000000000000178h],rbx
                    00 00
  00000001403E4A5C: 48 89 BC 24 C8 01  mov         qword ptr [rsp+00000000000001C8h],rdi
                    00 00
  00000001403E4A64: 48 89 94 24 30 01  mov         qword ptr [rsp+0000000000000130h],rdx
                    00 00
  00000001403E4A6C: 48 89 B4 24 38 01  mov         qword ptr [rsp+0000000000000138h],rsi
                    00 00
  00000001403E4A74: 88 8C 24 B6 00 00  mov         byte ptr [rsp+00000000000000B6h],cl
                    00
  00000001403E4A7B: 48 89 84 24 10 02  mov         qword ptr [rsp+0000000000000210h],rax
                    00 00
  00000001403E4A83: 48 8B 30           mov         rsi,qword ptr [rax]
  00000001403E4A86: 48 8B 78 08        mov         rdi,qword ptr [rax+8]
  00000001403E4A8A: 48 FF C2           inc         rdx
  00000001403E4A8D: 48 89 94 24 68 01  mov         qword ptr [rsp+0000000000000168h],rdx
                    00 00
  00000001403E4A95: 48 8B 94 24 08 01  mov         rdx,qword ptr [rsp+0000000000000108h]
                    00 00
  00000001403E4A9D: 48 89 94 24 B0 02  mov         qword ptr [rsp+00000000000002B0h],rdx
                    00 00
  00000001403E4AA5: 48 8B 94 24 98 01  mov         rdx,qword ptr [rsp+0000000000000198h]
                    00 00
  00000001403E4AAD: 48 89 94 24 A8 02  mov         qword ptr [rsp+00000000000002A8h],rdx
                    00 00
  00000001403E4AB5: 48 89 BC 24 C0 02  mov         qword ptr [rsp+00000000000002C0h],rdi
                    00 00
  00000001403E4ABD: 48 89 B4 24 B8 02  mov         qword ptr [rsp+00000000000002B8h],rsi
                    00 00
  00000001403E4AC5: 48 8D 84 24 A8 02  lea         rax,[rsp+00000000000002A8h]
                    00 00
  00000001403E4ACD: BB 02 00 00 00     mov         ebx,2
  00000001403E4AD2: 89 D9              mov         ecx,ebx
  00000001403E4AD4: E8 27 F1 D8 FF     call        0000000140173C00  ; path/filepath.join
  00000001403E4AD9: 48 8B 8C 24 38 01  mov         rcx,qword ptr [rsp+0000000000000138h]
                    00 00
  00000001403E4AE1: 48 8B 94 24 68 01  mov         rdx,qword ptr [rsp+0000000000000168h]
                    00 00
  00000001403E4AE9: 48 39 D1           cmp         rcx,rdx
  00000001403E4AEC: 72 17              jb          00000001403E4B05
  00000001403E4AEE: 48 8B BC 24 C8 01  mov         rdi,qword ptr [rsp+00000000000001C8h]
                    00 00
  00000001403E4AF6: 0F B6 B4 24 B6 00  movzx       esi,byte ptr [rsp+00000000000000B6h]
                    00 00
  00000001403E4AFE: 66 90              nop
  00000001403E4B00: E9 88 00 00 00     jmp         00000001403E4B8D
  00000001403E4B05: 48 89 9C 24 00 01  mov         qword ptr [rsp+0000000000000100h],rbx
                    00 00
  00000001403E4B0D: 48 89 84 24 90 01  mov         qword ptr [rsp+0000000000000190h],rax
                    00 00
  00000001403E4B15: 48 83 FA 02        cmp         rdx,2
  00000001403E4B19: 7F 38              jg          00000001403E4B53
  00000001403E4B1B: 44 0F B6 84 24 B6  movzx       r8d,byte ptr [rsp+00000000000000B6h]
                    00 00 00
  00000001403E4B24: 45 84 C0           test        r8b,r8b
  00000001403E4B27: 75 2A              jne         00000001403E4B53
  00000001403E4B29: 4C 8B 8C 24 30 01  mov         r9,qword ptr [rsp+0000000000000130h]
                    00 00
  00000001403E4B31: 4D 85 C9           test        r9,r9
  00000001403E4B34: 75 1D              jne         00000001403E4B53
  00000001403E4B36: 48 8D BC 24 18 02  lea         rdi,[rsp+0000000000000218h]
                    00 00
  00000001403E4B3E: 44 0F 11 3F        movups      xmmword ptr [rdi],xmm15
  00000001403E4B42: 44 0F 11 7F 10     movups      xmmword ptr [rdi+10h],xmm15
  00000001403E4B47: B9 02 00 00 00     mov         ecx,2
  00000001403E4B4C: BE 01 00 00 00     mov         esi,1
  00000001403E4B51: EB 3A              jmp         00000001403E4B8D
  00000001403E4B53: 48 8B 84 24 C8 01  mov         rax,qword ptr [rsp+00000000000001C8h]
                    00 00
  00000001403E4B5B: 48 89 D3           mov         rbx,rdx
  00000001403E4B5E: BF 01 00 00 00     mov         edi,1
  00000001403E4B63: 48 8D 35 3E A8 92  lea         rsi,[0000000140D0F3A8h]
                    00
  00000001403E4B6A: E8 31 46 CA FF     call        00000001400891A0  ; runtime.growslice
  00000001403E4B6F: 48 89 C7           mov         rdi,rax
  00000001403E4B72: 48 89 DA           mov         rdx,rbx
  00000001403E4B75: 0F B6 B4 24 B6 00  movzx       esi,byte ptr [rsp+00000000000000B6h]
                    00 00
  00000001403E4B7D: 48 8B 84 24 90 01  mov         rax,qword ptr [rsp+0000000000000190h]
                    00 00
  00000001403E4B85: 48 8B 9C 24 00 01  mov         rbx,qword ptr [rsp+0000000000000100h]
                    00 00
  00000001403E4B8D: 4C 8D 42 FF        lea         r8,[rdx-1]
  00000001403E4B91: 49 C1 E0 04        shl         r8,4
  00000001403E4B95: 4A 89 5C 07 08     mov         qword ptr [rdi+r8+8],rbx
  00000001403E4B9A: 83 3D 5F 0F E0 0C  cmp         dword ptr [000000014D1E5B00h],0
                    00
  00000001403E4BA1: 0F 84 81 FE FF FF  je          00000001403E4A28
  00000001403E4BA7: 4E 8B 0C 07        mov         r9,qword ptr [rdi+r8]
  00000001403E4BAB: E8 D0 96 CA FF     call        000000014008E280  ; runtime.gcWriteBarrier2
  00000001403E4BB0: 49 89 03           mov         qword ptr [r11],rax
  00000001403E4BB3: 4D 89 4B 08        mov         qword ptr [r11+8],r9
  00000001403E4BB7: E9 6C FE FF FF     jmp         00000001403E4A28
  00000001403E4BBC: 48 89 BC 24 C8 01  mov         qword ptr [rsp+00000000000001C8h],rdi
                    00 00
  00000001403E4BC4: 48 89 94 24 30 01  mov         qword ptr [rsp+0000000000000130h],rdx
                    00 00
  00000001403E4BCC: 48 89 B4 24 38 01  mov         qword ptr [rsp+0000000000000138h],rsi
                    00 00
  00000001403E4BD4: 48 8B 94 24 D0 06  mov         rdx,qword ptr [rsp+00000000000006D0h]
                    00 00
  00000001403E4BDC: 48 8B 5A 20        mov         rbx,qword ptr [rdx+20h]
  00000001403E4BE0: 48 8B 4A 28        mov         rcx,qword ptr [rdx+28h]
  00000001403E4BE4: 31 C0              xor         eax,eax
  00000001403E4BE6: 48 8D 3D 40 14 2F  lea         rdi,[00000001406D602Dh]
                    00
  00000001403E4BED: BE 0F 00 00 00     mov         esi,0Fh
  00000001403E4BF2: E8 C9 5C C8 FF     call        000000014006A8C0  ; runtime.concatstring2
  00000001403E4BF7: 48 8B 94 24 D0 06  mov         rdx,qword ptr [rsp+00000000000006D0h]
                    00 00
  00000001403E4BFF: 44 0F B6 42 59     movzx       r8d,byte ptr [rdx+59h]
  00000001403E4C04: 48 8B 8C 24 38 01  mov         rcx,qword ptr [rsp+0000000000000138h]
                    00 00
  00000001403E4C0C: 48 89 C7           mov         rdi,rax
  00000001403E4C0F: 48 89 DE           mov         rsi,rbx
  00000001403E4C12: 48 8B 84 24 C8 01  mov         rax,qword ptr [rsp+00000000000001C8h]
                    00 00
  00000001403E4C1A: 48 8B 9C 24 30 01  mov         rbx,qword ptr [rsp+0000000000000130h]
                    00 00
  00000001403E4C22: E8 D9 17 00 00     call        00000001403E6400  ; app/internal/project.writeEmbeddedHeader
  00000001403E4C27: 48 85 C0           test        rax,rax
  00000001403E4C2A: 0F 84 8A 00 00 00  je          00000001403E4CBA
  00000001403E4C30: 44 0F 11 BC 24 98  movups      xmmword ptr [rsp+0000000000000298h],xmm15
                    02 00 00
  00000001403E4C39: 74 04              je          00000001403E4C3F
  00000001403E4C3B: 48 8B 40 08        mov         rax,qword ptr [rax+8]
  00000001403E4C3F: 48 89 84 24 98 02  mov         qword ptr [rsp+0000000000000298h],rax
                    00 00
  00000001403E4C47: 48 89 9C 24 A0 02  mov         qword ptr [rsp+00000000000002A0h],rbx
                    00 00
  00000001403E4C4F: 48 8D 05 CE 3F 30  lea         rax,[00000001406E8C24h]
                    00
  00000001403E4C56: BB 1F 00 00 00     mov         ebx,1Fh
  00000001403E4C5B: 48 8D 8C 24 98 02  lea         rcx,[rsp+0000000000000298h]
                    00 00
  00000001403E4C63: BF 01 00 00 00     mov         edi,1
  00000001403E4C68: 89 FE              mov         esi,edi
  00000001403E4C6A: E8 D1 FF D4 FF     call        0000000140134C40  ; fmt.errorf
  00000001403E4C6F: 48 85 C0           test        rax,rax
  00000001403E4C72: 75 33              jne         00000001403E4CA7
  00000001403E4C74: 90                 nop
  00000001403E4C75: B8 10 00 00 00     mov         eax,10h
  00000001403E4C7A: 48 8D 1D 27 A7 94  lea         rbx,[0000000140D2F3A8h]
                    00
  00000001403E4C81: B9 01 00 00 00     mov         ecx,1
  00000001403E4C86: E8 D5 DC C3 FF     call        0000000140022960  ; runtime.mallocgcSmallScanNoHeaderSC2
  00000001403E4C8B: 48 C7 40 08 1F 00  mov         qword ptr [rax+8],1Fh
                    00 00
  00000001403E4C93: 48 8D 15 8A 3F 30  lea         rdx,[00000001406E8C24h]
                    00
  00000001403E4C9A: 48 89 10           mov         qword ptr [rax],rdx
  00000001403E4C9D: 48 89 C3           mov         rbx,rax
  00000001403E4CA0: 48 8D 05 81 79 9F  lea         rax,[0000000140DDC628h]
                    00
  00000001403E4CA7: 48 89 C1           mov         rcx,rax
  00000001403E4CAA: 48 89 DF           mov         rdi,rbx
  00000001403E4CAD: 31 C0              xor         eax,eax
  00000001403E4CAF: 31 DB              xor         ebx,ebx
  00000001403E4CB1: 48 81 C4 68 06 00  add         rsp,668h
                    00
  00000001403E4CB8: 5D                 pop         rbp
  00000001403E4CB9: C3                 ret
  00000001403E4CBA: 48 8B 84 24 D0 06  mov         rax,qword ptr [rsp+00000000000006D0h]
                    00 00
  00000001403E4CC2: 48 8D 1D 72 F3 2F  lea         rbx,[00000001406E403Bh]
                    00
  00000001403E4CC9: B9 1B 00 00 00     mov         ecx,1Bh
  00000001403E4CCE: 48 8B BC 24 80 01  mov         rdi,qword ptr [rsp+0000000000000180h]
                    00 00
  00000001403E4CD6: 48 8B B4 24 70 01  mov         rsi,qword ptr [rsp+0000000000000170h]
                    00 00
  00000001403E4CDE: 4C 8B 84 24 08 02  mov         r8,qword ptr [rsp+0000000000000208h]
                    00 00
  00000001403E4CE6: E8 55 7C 00 00     call        00000001403EC940  ; app/internal/project.(*Project).buildStageTime
  00000001403E4CEB: 48 8D 84 24 78 02  lea         rax,[rsp+0000000000000278h]
                    00 00
  00000001403E4CF3: 44 0F 11 38        movups      xmmword ptr [rax],xmm15
  00000001403E4CF7: 44 0F 11 78 10     movups      xmmword ptr [rax+10h],xmm15
  00000001403E4CFC: 48 8B 94 24 D0 06  mov         rdx,qword ptr [rsp+00000000000006D0h]
                    00 00
  00000001403E4D04: 4C 8B 4A 20        mov         r9,qword ptr [rdx+20h]
  00000001403E4D08: 48 8B 52 28        mov         rdx,qword ptr [rdx+28h]
  00000001403E4D0C: 48 89 94 24 80 02  mov         qword ptr [rsp+0000000000000280h],rdx
                    00 00
  00000001403E4D14: 4C 89 8C 24 78 02  mov         qword ptr [rsp+0000000000000278h],r9
                    00 00
  00000001403E4D1C: 48 C7 84 24 90 02  mov         qword ptr [rsp+0000000000000290h],0Dh
                    00 00 0D 00 00 00
  00000001403E4D28: 48 8D 15 F6 F7 2E  lea         rdx,[00000001406D4525h]
                    00
  00000001403E4D2F: 48 89 94 24 88 02  mov         qword ptr [rsp+0000000000000288h],rdx
                    00 00
  00000001403E4D37: BB 02 00 00 00     mov         ebx,2
  00000001403E4D3C: 89 D9              mov         ecx,ebx
  00000001403E4D3E: 66 90              nop
  00000001403E4D40: E8 BB EE D8 FF     call        0000000140173C00  ; path/filepath.join
  00000001403E4D45: 48 89 84 24 88 01  mov         qword ptr [rsp+0000000000000188h],rax
                    00 00
  00000001403E4D4D: 48 89 9C 24 F8 00  mov         qword ptr [rsp+00000000000000F8h],rbx
                    00 00
  00000001403E4D55: 48 8D 94 24 B0 05  lea         rdx,[rsp+00000000000005B0h]
                    00 00
  00000001403E4D5D: 44 0F 11 3A        movups      xmmword ptr [rdx],xmm15
  00000001403E4D61: 44 0F 11 7A 10     movups      xmmword ptr [rdx+10h],xmm15
  00000001403E4D66: 44 0F 11 7A 20     movups      xmmword ptr [rdx+20h],xmm15
  00000001403E4D6B: 44 0F 11 7A 30     movups      xmmword ptr [rdx+30h],xmm15
  00000001403E4D70: 44 0F 11 7A 40     movups      xmmword ptr [rdx+40h],xmm15
  00000001403E4D75: 44 0F 11 7A 50     movups      xmmword ptr [rdx+50h],xmm15
  00000001403E4D7A: 44 0F 11 7A 60     movups      xmmword ptr [rdx+60h],xmm15
  00000001403E4D7F: 44 0F 11 7A 70     movups      xmmword ptr [rdx+70h],xmm15
  00000001403E4D84: 44 0F 11 BA 80 00  movups      xmmword ptr [rdx+0000000000000080h],xmm15
                    00 00
  00000001403E4D8C: 48 8B 1D FD 6D DB  mov         rbx,qword ptr [000000014D19BB90h]
                    0C
  00000001403E4D93: 48 8D 05 46 ED 8C  lea         rax,[0000000140CB3AE0h]
                    00
  00000001403E4D9A: 48 8B 8C 24 C0 01  mov         rcx,qword ptr [rsp+00000000000001C0h]
                    00 00
  00000001403E4DA2: 48 8B BC 24 28 01  mov         rdi,qword ptr [rsp+0000000000000128h]
                    00 00
  00000001403E4DAA: E8 91 88 C2 FF     call        000000014000D640  ; runtime.mapaccess1_faststr
  00000001403E4DAF: 48 8B 78 10        mov         rdi,qword ptr [rax+10h]
  00000001403E4DB3: 48 8B 70 18        mov         rsi,qword ptr [rax+18h]
  00000001403E4DB7: 31 C0              xor         eax,eax
  00000001403E4DB9: 48 8D 1D 9E BF 2E  lea         rbx,[00000001406D0D5Eh]
                    00
  00000001403E4DC0: B9 09 00 00 00     mov         ecx,9
  00000001403E4DC5: E8 F6 5A C8 FF     call        000000014006A8C0  ; runtime.concatstring2
  00000001403E4DCA: 48 89 9C 24 B8 05  mov         qword ptr [rsp+00000000000005B8h],rbx
                    00 00
  00000001403E4DD2: 48 89 84 24 B0 05  mov         qword ptr [rsp+00000000000005B0h],rax
                    00 00
  00000001403E4DDA: 48 C7 84 24 C8 05  mov         qword ptr [rsp+00000000000005C8h],1Ah
                    00 00 1A 00 00 00
  00000001403E4DE6: 48 8D 15 57 DF 2F  lea         rdx,[00000001406E2D44h]
                    00
  00000001403E4DED: 48 89 94 24 C0 05  mov         qword ptr [rsp+00000000000005C0h],rdx
                    00 00
  00000001403E4DF5: 48 C7 84 24 D8 05  mov         qword ptr [rsp+00000000000005D8h],1Dh
                    00 00 1D 00 00 00
  00000001403E4E01: 48 8D 15 62 18 30  lea         rdx,[00000001406E666Ah]
                    00
  00000001403E4E08: 48 89 94 24 D0 05  mov         qword ptr [rsp+00000000000005D0h],rdx
                    00 00
  00000001403E4E10: 48 C7 84 24 E8 05  mov         qword ptr [rsp+00000000000005E8h],3
                    00 00 03 00 00 00
  00000001403E4E1C: 48 8D 15 90 86 2E  lea         rdx,[00000001406CD4B3h]
                    00
  00000001403E4E23: 48 89 94 24 E0 05  mov         qword ptr [rsp+00000000000005E0h],rdx
                    00 00
  00000001403E4E2B: 48 C7 84 24 F8 05  mov         qword ptr [rsp+00000000000005F8h],2
                    00 00 02 00 00 00
  00000001403E4E37: 48 8D 15 D8 81 2E  lea         rdx,[00000001406CD016h]
                    00
  00000001403E4E3E: 48 89 94 24 F0 05  mov         qword ptr [rsp+00000000000005F0h],rdx
                    00 00
  00000001403E4E46: 48 C7 84 24 08 06  mov         qword ptr [rsp+0000000000000608h],13h
                    00 00 13 00 00 00
  00000001403E4E52: 48 8D 15 AF 54 2F  lea         rdx,[00000001406DA308h]
                    00
  00000001403E4E59: 48 89 94 24 00 06  mov         qword ptr [rsp+0000000000000600h],rdx
                    00 00
  00000001403E4E61: 48 C7 84 24 18 06  mov         qword ptr [rsp+0000000000000618h],6
                    00 00 06 00 00 00
  00000001403E4E6D: 48 8D 15 C8 9F 2E  lea         rdx,[00000001406CEE3Ch]
                    00
  00000001403E4E74: 48 89 94 24 10 06  mov         qword ptr [rsp+0000000000000610h],rdx
                    00 00
  00000001403E4E7C: 48 C7 84 24 28 06  mov         qword ptr [rsp+0000000000000628h],2
                    00 00 02 00 00 00
  00000001403E4E88: 48 8D 15 FB 81 2E  lea         rdx,[00000001406CD08Ah]
                    00
  00000001403E4E8F: 48 89 94 24 20 06  mov         qword ptr [rsp+0000000000000620h],rdx
                    00 00
  00000001403E4E97: 48 8B 94 24 F8 00  mov         rdx,qword ptr [rsp+00000000000000F8h]
                    00 00
  00000001403E4E9F: 48 89 94 24 38 06  mov         qword ptr [rsp+0000000000000638h],rdx
                    00 00
  00000001403E4EA7: 48 8B 94 24 88 01  mov         rdx,qword ptr [rsp+0000000000000188h]
                    00 00
  00000001403E4EAF: 48 89 94 24 30 06  mov         qword ptr [rsp+0000000000000630h],rdx
                    00 00
  00000001403E4EB7: 48 8B 94 24 B8 01  mov         rdx,qword ptr [rsp+00000000000001B8h]
                    00 00
  00000001403E4EBF: 48 8B 82 80 00 00  mov         rax,qword ptr [rdx+0000000000000080h]
                    00
  00000001403E4EC6: 48 8B 9A 88 00 00  mov         rbx,qword ptr [rdx+0000000000000088h]
                    00
  00000001403E4ECD: 48 8D 8C 24 B0 05  lea         rcx,[rsp+00000000000005B0h]
                    00 00
  00000001403E4ED5: BF 09 00 00 00     mov         edi,9
  00000001403E4EDA: 89 FE              mov         esi,edi
  00000001403E4EDC: 0F 1F 40 00        nop         dword ptr [rax]
  00000001403E4EE0: E8 5B 1D D9 FF     call        0000000140176C40  ; os/exec.Command
  00000001403E4EE5: 48 8B 94 24 58 01  mov         rdx,qword ptr [rsp+0000000000000158h]
                    00 00
  00000001403E4EED: 48 89 50 30        mov         qword ptr [rax+30h],rdx
  00000001403E4EF1: 48 8B 94 24 60 01  mov         rdx,qword ptr [rsp+0000000000000160h]
                    00 00
  00000001403E4EF9: 48 89 50 38        mov         qword ptr [rax+38h],rdx
  00000001403E4EFD: 83 3D FC 0B E0 0C  cmp         dword ptr [000000014D1E5B00h],0
                    00
  00000001403E4F04: 75 0A              jne         00000001403E4F10
  00000001403E4F06: 4C 8B 84 24 E0 01  mov         r8,qword ptr [rsp+00000000000001E0h]
                    00 00
  00000001403E4F0E: EB 18              jmp         00000001403E4F28
  00000001403E4F10: 48 8B 50 28        mov         rdx,qword ptr [rax+28h]
  00000001403E4F14: E8 67 93 CA FF     call        000000014008E280  ; runtime.gcWriteBarrier2
  00000001403E4F19: 4C 8B 84 24 E0 01  mov         r8,qword ptr [rsp+00000000000001E0h]
                    00 00
  00000001403E4F21: 4D 89 03           mov         qword ptr [r11],r8
  00000001403E4F24: 49 89 53 08        mov         qword ptr [r11+8],rdx
  00000001403E4F28: 48 89 84 24 F0 01  mov         qword ptr [rsp+00000000000001F0h],rax
                    00 00
  00000001403E4F30: 4C 89 40 28        mov         qword ptr [rax+28h],r8
  00000001403E4F34: 48 8B 94 24 D0 06  mov         rdx,qword ptr [rsp+00000000000006D0h]
                    00 00
  00000001403E4F3C: 48 8B 5A 20        mov         rbx,qword ptr [rdx+20h]
  00000001403E4F40: 48 8B 4A 28        mov         rcx,qword ptr [rdx+28h]
  00000001403E4F44: 31 C0              xor         eax,eax
  00000001403E4F46: 48 8D 3D 28 B3 2E  lea         rdi,[00000001406D0275h]
                    00
  00000001403E4F4D: BE 08 00 00 00     mov         esi,8
  00000001403E4F52: E8 69 59 C8 FF     call        000000014006A8C0  ; runtime.concatstring2
  00000001403E4F57: 48 8B 94 24 F0 01  mov         rdx,qword ptr [rsp+00000000000001F0h]
                    00 00
  00000001403E4F5F: 48 89 5A 48        mov         qword ptr [rdx+48h],rbx
  00000001403E4F63: 83 3D 96 0B E0 0C  cmp         dword ptr [000000014D1E5B00h],0
                    00
  00000001403E4F6A: 75 0A              jne         00000001403E4F76
  00000001403E4F6C: 48 8B 8C 24 60 06  mov         rcx,qword ptr [rsp+0000000000000660h]
                    00 00
  00000001403E4F74: EB 26              jmp         00000001403E4F9C
  00000001403E4F76: 48 8B 4A 40        mov         rcx,qword ptr [rdx+40h]
  00000001403E4F7A: 48 8B 5A 78        mov         rbx,qword ptr [rdx+78h]
  00000001403E4F7E: 66 90              nop
  00000001403E4F80: E8 3B 93 CA FF     call        000000014008E2C0  ; runtime.gcWriteBarrier4
  00000001403E4F85: 49 89 03           mov         qword ptr [r11],rax
  00000001403E4F88: 49 89 4B 08        mov         qword ptr [r11+8],rcx
  00000001403E4F8C: 48 8B 8C 24 60 06  mov         rcx,qword ptr [rsp+0000000000000660h]
                    00 00
  00000001403E4F94: 49 89 4B 10        mov         qword ptr [r11+10h],rcx
  00000001403E4F98: 49 89 5B 18        mov         qword ptr [r11+18h],rbx
  00000001403E4F9C: 48 89 42 40        mov         qword ptr [rdx+40h],rax
  00000001403E4FA0: 48 8D 05 81 7A 9F  lea         rax,[0000000140DDCA28h]
                    00
  00000001403E4FA7: 48 89 42 70        mov         qword ptr [rdx+70h],rax
  00000001403E4FAB: 48 89 4A 78        mov         qword ptr [rdx+78h],rcx
  00000001403E4FAF: E8 2C D4 CD FF     call        00000001400C23E0  ; time.Now
  00000001403E4FB4: 48 89 84 24 80 01  mov         qword ptr [rsp+0000000000000180h],rax
                    00 00
  00000001403E4FBC: 48 89 9C 24 70 01  mov         qword ptr [rsp+0000000000000170h],rbx
                    00 00
  00000001403E4FC4: 48 89 8C 24 08 02  mov         qword ptr [rsp+0000000000000208h],rcx
                    00 00
  00000001403E4FCC: 48 8B 84 24 F0 01  mov         rax,qword ptr [rsp+00000000000001F0h]
                    00 00
  00000001403E4FD4: E8 E7 2D D9 FF     call        0000000140177DC0  ; os/exec.(*Cmd).Run
  00000001403E4FD9: 48 89 84 24 50 01  mov         qword ptr [rsp+0000000000000150h],rax
                    00 00
  00000001403E4FE1: 48 89 9C 24 D8 01  mov         qword ptr [rsp+00000000000001D8h],rbx
                    00 00
  00000001403E4FE9: 48 8B 84 24 D0 06  mov         rax,qword ptr [rsp+00000000000006D0h]
                    00 00
  00000001403E4FF1: 48 8D 1D 70 40 2F  lea         rbx,[00000001406D9068h]
                    00
  00000001403E4FF8: B9 12 00 00 00     mov         ecx,12h
  00000001403E4FFD: 48 8B BC 24 80 01  mov         rdi,qword ptr [rsp+0000000000000180h]
                    00 00
  00000001403E5005: 48 8B B4 24 70 01  mov         rsi,qword ptr [rsp+0000000000000170h]
                    00 00
  00000001403E500D: 4C 8B 84 24 08 02  mov         r8,qword ptr [rsp+0000000000000208h]
                    00 00
  00000001403E5015: E8 26 79 00 00     call        00000001403EC940  ; app/internal/project.(*Project).buildStageTime
  00000001403E501A: 48 8B 84 24 50 01  mov         rax,qword ptr [rsp+0000000000000150h]
                    00 00
  00000001403E5022: 48 85 C0           test        rax,rax
  00000001403E5025: 0F 84 20 01 00 00  je          00000001403E514B
  00000001403E502B: 48 8B 94 24 60 06  mov         rdx,qword ptr [rsp+0000000000000660h]
                    00 00
  00000001403E5033: 48 85 D2           test        rdx,rdx
  00000001403E5036: 74 38              je          00000001403E5070
  00000001403E5038: 48 8B 4A 08        mov         rcx,qword ptr [rdx+8]
  00000001403E503C: 48 8B 72 18        mov         rsi,qword ptr [rdx+18h]
  00000001403E5040: 48 39 CE           cmp         rsi,rcx
  00000001403E5043: 0F 87 90 01 00 00  ja          00000001403E51D9
  00000001403E5049: 48 8B 3A           mov         rdi,qword ptr [rdx]
  00000001403E504C: 48 8B 52 10        mov         rdx,qword ptr [rdx+10h]
  00000001403E5050: 49 89 F0           mov         r8,rsi
  00000001403E5053: 48 29 D6           sub         rsi,rdx
  00000001403E5056: 4C 29 C1           sub         rcx,r8
  00000001403E5059: 48 C1 FE 3F        sar         rsi,3Fh
  00000001403E505D: 49 21 F0           and         r8,rsi
  00000001403E5060: 4A 8D 1C 07        lea         rbx,[rdi+r8]
  00000001403E5064: 31 C0              xor         eax,eax
  00000001403E5066: E8 75 5F C8 FF     call        000000014006AFE0  ; runtime.slicebytetostring
  00000001403E506B: 48 89 C1           mov         rcx,rax
  00000001403E506E: EB 0C              jmp         00000001403E507C
  00000001403E5070: BB 05 00 00 00     mov         ebx,5
  00000001403E5075: 48 8D 0D C3 93 2E  lea         rcx,[00000001406CE43Fh]
                    00
  00000001403E507C: 48 89 C8           mov         rax,rcx
  00000001403E507F: 90                 nop
  00000001403E5080: E8 BB 1F D2 FF     call        0000000140107040  ; strings.TrimSpace
  00000001403E5085: 48 8D 8C 24 58 02  lea         rcx,[rsp+0000000000000258h]
                    00 00
  00000001403E508D: 44 0F 11 39        movups      xmmword ptr [rcx],xmm15
  00000001403E5091: 44 0F 11 79 10     movups      xmmword ptr [rcx+10h],xmm15
  00000001403E5096: 48 8B 8C 24 50 01  mov         rcx,qword ptr [rsp+0000000000000150h]
                    00 00
  00000001403E509E: 66 90              nop
  00000001403E50A0: 48 85 C9           test        rcx,rcx
  00000001403E50A3: 74 04              je          00000001403E50A9
  00000001403E50A5: 48 8B 49 08        mov         rcx,qword ptr [rcx+8]
  00000001403E50A9: 48 89 8C 24 58 02  mov         qword ptr [rsp+0000000000000258h],rcx
                    00 00
  00000001403E50B1: 48 8B 8C 24 D8 01  mov         rcx,qword ptr [rsp+00000000000001D8h]
                    00 00
  00000001403E50B9: 48 89 8C 24 60 02  mov         qword ptr [rsp+0000000000000260h],rcx
                    00 00
  00000001403E50C1: E8 FA F8 C9 FF     call        00000001400849C0  ; runtime.convTstring
  00000001403E50C6: 48 8D 0D DB A2 92  lea         rcx,[0000000140D0F3A8h]
                    00
  00000001403E50CD: 48 89 8C 24 68 02  mov         qword ptr [rsp+0000000000000268h],rcx
                    00 00
  00000001403E50D5: 48 89 84 24 70 02  mov         qword ptr [rsp+0000000000000270h],rax
                    00 00
  00000001403E50DD: 48 8D 05 A1 B4 2F  lea         rax,[00000001406E0585h]
                    00
  00000001403E50E4: BB 18 00 00 00     mov         ebx,18h
  00000001403E50E9: 48 8D 8C 24 58 02  lea         rcx,[rsp+0000000000000258h]
                    00 00
  00000001403E50F1: BF 02 00 00 00     mov         edi,2
  00000001403E50F6: 89 FE              mov         esi,edi
  00000001403E50F8: E8 43 FB D4 FF     call        0000000140134C40  ; fmt.errorf
  00000001403E50FD: 0F 1F 00           nop         dword ptr [rax]
  00000001403E5100: 48 85 C0           test        rax,rax
  00000001403E5103: 75 33              jne         00000001403E5138
  00000001403E5105: 90                 nop
  00000001403E5106: B8 10 00 00 00     mov         eax,10h
  00000001403E510B: 48 8D 1D 96 A2 94  lea         rbx,[0000000140D2F3A8h]
                    00
  00000001403E5112: B9 01 00 00 00     mov         ecx,1
  00000001403E5117: E8 44 D8 C3 FF     call        0000000140022960  ; runtime.mallocgcSmallScanNoHeaderSC2
  00000001403E511C: 48 C7 40 08 18 00  mov         qword ptr [rax+8],18h
                    00 00
  00000001403E5124: 48 8D 15 5A B4 2F  lea         rdx,[00000001406E0585h]
                    00
  00000001403E512B: 48 89 10           mov         qword ptr [rax],rdx
  00000001403E512E: 48 89 C3           mov         rbx,rax
  00000001403E5131: 48 8D 05 F0 74 9F  lea         rax,[0000000140DDC628h]
                    00
  00000001403E5138: 48 89 C1           mov         rcx,rax
  00000001403E513B: 48 89 DF           mov         rdi,rbx
  00000001403E513E: 31 C0              xor         eax,eax
  00000001403E5140: 31 DB              xor         ebx,ebx
  00000001403E5142: 48 81 C4 68 06 00  add         rsp,668h
                    00
  00000001403E5149: 5D                 pop         rbp
  00000001403E514A: C3                 ret
  00000001403E514B: 48 8D 84 24 38 02  lea         rax,[rsp+0000000000000238h]
                    00 00
  00000001403E5153: 44 0F 11 38        movups      xmmword ptr [rax],xmm15
  00000001403E5157: 44 0F 11 78 10     movups      xmmword ptr [rax+10h],xmm15
  00000001403E515C: 48 8B 94 24 D0 06  mov         rdx,qword ptr [rsp+00000000000006D0h]
                    00 00
  00000001403E5164: 48 8B 72 20        mov         rsi,qword ptr [rdx+20h]
  00000001403E5168: 48 8B 52 28        mov         rdx,qword ptr [rdx+28h]
  00000001403E516C: 48 89 94 24 40 02  mov         qword ptr [rsp+0000000000000240h],rdx
                    00 00
  00000001403E5174: 48 89 B4 24 38 02  mov         qword ptr [rsp+0000000000000238h],rsi
                    00 00
  00000001403E517C: 48 C7 84 24 50 02  mov         qword ptr [rsp+0000000000000250h],0Dh
                    00 00 0D 00 00 00
  00000001403E5188: 48 8D 15 96 F3 2E  lea         rdx,[00000001406D4525h]
                    00
  00000001403E518F: 48 89 94 24 48 02  mov         qword ptr [rsp+0000000000000248h],rdx
                    00 00
  00000001403E5197: BB 02 00 00 00     mov         ebx,2
  00000001403E519C: 89 D9              mov         ecx,ebx
  00000001403E519E: 66 90              nop
  00000001403E51A0: E8 5B EA D8 FF     call        0000000140173C00  ; path/filepath.join
  00000001403E51A5: 48 8B 8C 24 A0 01  mov         rcx,qword ptr [rsp+00000000000001A0h]
                    00 00
  00000001403E51AD: 48 8B BC 24 10 01  mov         rdi,qword ptr [rsp+0000000000000110h]
                    00 00
  00000001403E51B5: E8 46 93 01 00     call        00000001403FE500  ; app/internal/project.publishFile
  00000001403E51BA: 48 89 C1           mov         rcx,rax
  00000001403E51BD: 48 89 DF           mov         rdi,rbx
  00000001403E51C0: 48 8B 84 24 A0 01  mov         rax,qword ptr [rsp+00000000000001A0h]
                    00 00
  00000001403E51C8: 48 8B 9C 24 10 01  mov         rbx,qword ptr [rsp+0000000000000110h]
                    00 00
  00000001403E51D0: 48 81 C4 68 06 00  add         rsp,668h
                    00
  00000001403E51D7: 5D                 pop         rbp
  00000001403E51D8: C3                 ret
  00000001403E51D9: E8 42 94 CA FF     call        000000014008E620  ; runtime.panicBounds
  00000001403E51DE: 66 90              nop
  00000001403E51E0: E8 3B 94 CA FF     call        000000014008E620  ; runtime.panicBounds
  00000001403E51E5: E8 36 94 CA FF     call        000000014008E620  ; runtime.panicBounds
  00000001403E51EA: 90                 nop
  00000001403E51EB: 48 89 44 24 60     mov         qword ptr [rsp+60h],rax
  00000001403E51F0: E8 EB 75 CA FF     call        000000014008C7E0  ; runtime.morestack_noctxt
  00000001403E51F5: 48 8B 44 24 60     mov         rax,qword ptr [rsp+60h]
  00000001403E51FA: E9 81 E6 FF FF     jmp         00000001403E3880
  00000001403E51FF: CC                 int         3
