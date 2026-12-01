; app/internal/project.(*Project).newCompileCommand
; CLI 2.0.3 SHA256 cf4d9f03d9f3959505b87d7be2f3f3f39c97e6a7848a538368e8f9c6b0d098ad
  00000001403ED540: 4C 8D A4 24 20 FE  lea         r12,[rsp+FFFFFFFFFFFFFE20h]
                    FF FF
  00000001403ED548: 4D 3B 66 10        cmp         r12,qword ptr [r14+10h]
  00000001403ED54C: 0F 86 11 05 00 00  jbe         00000001403EDA63
  00000001403ED552: 55                 push        rbp
  00000001403ED553: 48 89 E5           mov         rbp,rsp
  00000001403ED556: 48 81 EC 58 02 00  sub         rsp,258h
                    00
  00000001403ED55D: 48 89 84 24 D8 02  mov         qword ptr [rsp+00000000000002D8h],rax
                    00 00
  00000001403ED565: 4C 89 84 24 00 03  mov         qword ptr [rsp+0000000000000300h],r8
                    00 00
  00000001403ED56D: 48 89 BC 24 F0 02  mov         qword ptr [rsp+00000000000002F0h],rdi
                    00 00
  00000001403ED575: 48 89 8C 24 E8 02  mov         qword ptr [rsp+00000000000002E8h],rcx
                    00 00
  00000001403ED57D: 4C 89 94 24 10 03  mov         qword ptr [rsp+0000000000000310h],r10
                    00 00
  00000001403ED585: 48 89 9C 24 E0 02  mov         qword ptr [rsp+00000000000002E0h],rbx
                    00 00
  00000001403ED58D: 4C 89 8C 24 08 03  mov         qword ptr [rsp+0000000000000308h],r9
                    00 00
  00000001403ED595: 48 89 B4 24 F8 02  mov         qword ptr [rsp+00000000000002F8h],rsi
                    00 00
  00000001403ED59D: 48 8B 94 24 C8 02  mov         rdx,qword ptr [rsp+00000000000002C8h]
                    00 00
  00000001403ED5A5: 4C 8D 5A 02        lea         r11,[rdx+2]
  00000001403ED5A9: 48 C7 84 24 40 02  mov         qword ptr [rsp+0000000000000240h],2
                    00 00 02 00 00 00
  00000001403ED5B5: 4C 8D 25 5A FA 2D  lea         r12,[00000001406CD016h]
                    00
  00000001403ED5BC: 4C 89 A4 24 38 02  mov         qword ptr [rsp+0000000000000238h],r12
                    00 00
  00000001403ED5C4: 48 C7 84 24 50 02  mov         qword ptr [rsp+0000000000000250h],2
                    00 00 02 00 00 00
  00000001403ED5D0: 4C 8D 25 B9 FA 2D  lea         r12,[00000001406CD090h]
                    00
  00000001403ED5D7: 4C 89 A4 24 48 02  mov         qword ptr [rsp+0000000000000248h],r12
                    00 00
  00000001403ED5DF: 90                 nop
  00000001403ED5E0: 49 83 FB 02        cmp         r11,2
  00000001403ED5E4: 77 16              ja          00000001403ED5FC
  00000001403ED5E6: 41 BB 02 00 00 00  mov         r11d,2
  00000001403ED5EC: 41 BC 02 00 00 00  mov         r12d,2
  00000001403ED5F2: 4C 8D AC 24 38 02  lea         r13,[rsp+0000000000000238h]
                    00 00
  00000001403ED5FA: EB 30              jmp         00000001403ED62C
  00000001403ED5FC: 48 8D 84 24 38 02  lea         rax,[rsp+0000000000000238h]
                    00 00
  00000001403ED604: 4C 89 DB           mov         rbx,r11
  00000001403ED607: B9 02 00 00 00     mov         ecx,2
  00000001403ED60C: 48 89 D7           mov         rdi,rdx
  00000001403ED60F: 48 8D 35 92 1D 92  lea         rsi,[0000000140D0F3A8h]
                    00
  00000001403ED616: E8 85 BB C9 FF     call        00000001400891A0  ; runtime.growslice
  00000001403ED61B: 48 8B 94 24 C8 02  mov         rdx,qword ptr [rsp+00000000000002C8h]
                    00 00
  00000001403ED623: 49 89 DB           mov         r11,rbx
  00000001403ED626: 49 89 CC           mov         r12,rcx
  00000001403ED629: 49 89 C5           mov         r13,rax
  00000001403ED62C: 4C 89 6C 24 58     mov         qword ptr [rsp+58h],r13
  00000001403ED631: 4C 89 5C 24 40     mov         qword ptr [rsp+40h],r11
  00000001403ED636: 4C 89 64 24 38     mov         qword ptr [rsp+38h],r12
  00000001403ED63B: 49 8D 4B FE        lea         rcx,[r11-2]
  00000001403ED63F: 4D 8D 44 24 FE     lea         r8,[r12-2]
  00000001403ED644: 49 F7 D8           neg         r8
  00000001403ED647: 49 C1 F8 3F        sar         r8,3Fh
  00000001403ED64B: 41 83 E0 20        and         r8d,20h
  00000001403ED64F: 4B 8D 5C 05 00     lea         rbx,[r13+r8]
  00000001403ED654: 48 8D 05 4D 1D 92  lea         rax,[0000000140D0F3A8h]
                    00
  00000001403ED65B: 48 8B BC 24 C0 02  mov         rdi,qword ptr [rsp+00000000000002C0h]
                    00 00
  00000001403ED663: 48 89 D6           mov         rsi,rdx
  00000001403ED666: E8 D5 80 C9 FF     call        0000000140085740  ; runtime.typedslicecopy
  00000001403ED66B: 48 8B 44 24 58     mov         rax,qword ptr [rsp+58h]
  00000001403ED670: 48 8B 5C 24 40     mov         rbx,qword ptr [rsp+40h]
  00000001403ED675: 48 8B 4C 24 38     mov         rcx,qword ptr [rsp+38h]
  00000001403ED67A: E8 A1 59 E1 FF     call        0000000140203020  ; app/internal/toolchain.JoinArgs
  00000001403ED67F: 90                 nop
  00000001403ED680: 48 85 C9           test        rcx,rcx
  00000001403ED683: 0F 85 C9 03 00 00  jne         00000001403EDA52
  00000001403ED689: 48 8D 94 24 B8 01  lea         rdx,[rsp+00000000000001B8h]
                    00 00
  00000001403ED691: 44 0F 11 3A        movups      xmmword ptr [rdx],xmm15
  00000001403ED695: 44 0F 11 7A 10     movups      xmmword ptr [rdx+10h],xmm15
  00000001403ED69A: 44 0F 11 7A 20     movups      xmmword ptr [rdx+20h],xmm15
  00000001403ED69F: 44 0F 11 7A 30     movups      xmmword ptr [rdx+30h],xmm15
  00000001403ED6A4: 44 0F 11 7A 40     movups      xmmword ptr [rdx+40h],xmm15
  00000001403ED6A9: 44 0F 11 7A 50     movups      xmmword ptr [rdx+50h],xmm15
  00000001403ED6AE: 44 0F 11 7A 60     movups      xmmword ptr [rdx+60h],xmm15
  00000001403ED6B3: 44 0F 11 7A 70     movups      xmmword ptr [rdx+70h],xmm15
  00000001403ED6B8: 48 C7 84 24 C0 01  mov         qword ptr [rsp+00000000000001C0h],5
                    00 00 05 00 00 00
  00000001403ED6C4: 48 8D 15 A6 0D 2E  lea         rdx,[00000001406CE471h]
                    00
  00000001403ED6CB: 48 89 94 24 B8 01  mov         qword ptr [rsp+00000000000001B8h],rdx
                    00 00
  00000001403ED6D3: 48 C7 84 24 D0 01  mov         qword ptr [rsp+00000000000001D0h],0Fh
                    00 00 0F 00 00 00
  00000001403ED6DF: 48 8D 15 74 89 2E  lea         rdx,[00000001406D605Ah]
                    00
  00000001403ED6E6: 48 89 94 24 C8 01  mov         qword ptr [rsp+00000000000001C8h],rdx
                    00 00
  00000001403ED6EE: 48 C7 84 24 E0 01  mov         qword ptr [rsp+00000000000001E0h],8
                    00 00 08 00 00 00
  00000001403ED6FA: 48 8D 15 84 2B 2E  lea         rdx,[00000001406D0285h]
                    00
  00000001403ED701: 48 89 94 24 D8 01  mov         qword ptr [rsp+00000000000001D8h],rdx
                    00 00
  00000001403ED709: 48 89 9C 24 F0 01  mov         qword ptr [rsp+00000000000001F0h],rbx
                    00 00
  00000001403ED711: 48 89 84 24 E8 01  mov         qword ptr [rsp+00000000000001E8h],rax
                    00 00
  00000001403ED719: 48 C7 84 24 00 02  mov         qword ptr [rsp+0000000000000200h],9
                    00 00 09 00 00 00
  00000001403ED725: 48 8D 15 56 36 2E  lea         rdx,[00000001406D0D82h]
                    00
  00000001403ED72C: 48 89 94 24 F8 01  mov         qword ptr [rsp+00000000000001F8h],rdx
                    00 00
  00000001403ED734: 31 C0              xor         eax,eax
  00000001403ED736: 48 8D 1D CB 52 2E  lea         rbx,[00000001406D2A08h]
                    00
  00000001403ED73D: B9 0B 00 00 00     mov         ecx,0Bh
  00000001403ED742: 48 8B BC 24 F0 02  mov         rdi,qword ptr [rsp+00000000000002F0h]
                    00 00
  00000001403ED74A: 48 8B B4 24 F8 02  mov         rsi,qword ptr [rsp+00000000000002F8h]
                    00 00
  00000001403ED752: E8 69 D1 C7 FF     call        000000014006A8C0  ; runtime.concatstring2
  00000001403ED757: 48 89 9C 24 10 02  mov         qword ptr [rsp+0000000000000210h],rbx
                    00 00
  00000001403ED75F: 48 89 84 24 08 02  mov         qword ptr [rsp+0000000000000208h],rax
                    00 00
  00000001403ED767: 48 C7 84 24 20 02  mov         qword ptr [rsp+0000000000000220h],2
                    00 00 02 00 00 00
  00000001403ED773: 48 8D 15 10 F9 2D  lea         rdx,[00000001406CD08Ah]
                    00
  00000001403ED77A: 48 89 94 24 18 02  mov         qword ptr [rsp+0000000000000218h],rdx
                    00 00
  00000001403ED782: 48 8B 94 24 E8 02  mov         rdx,qword ptr [rsp+00000000000002E8h]
                    00 00
  00000001403ED78A: 48 89 94 24 30 02  mov         qword ptr [rsp+0000000000000230h],rdx
                    00 00
  00000001403ED792: 48 8B 94 24 E0 02  mov         rdx,qword ptr [rsp+00000000000002E0h]
                    00 00
  00000001403ED79A: 48 89 94 24 28 02  mov         qword ptr [rsp+0000000000000228h],rdx
                    00 00
  00000001403ED7A2: 80 BC 24 A1 02 00  cmp         byte ptr [rsp+00000000000002A1h],0
                    00 00
  00000001403ED7AA: 75 3B              jne         00000001403ED7E7
  00000001403ED7AC: BA 08 00 00 00     mov         edx,8
  00000001403ED7B1: 48 8B 9C 24 08 03  mov         rbx,qword ptr [rsp+0000000000000308h]
                    00 00
  00000001403ED7B9: 48 8B 8C 24 10 03  mov         rcx,qword ptr [rsp+0000000000000310h]
                    00 00
  00000001403ED7C1: BE 08 00 00 00     mov         esi,8
  00000001403ED7C6: BF 02 00 00 00     mov         edi,2
  00000001403ED7CB: 4C 8D 05 BC F8 2D  lea         r8,[00000001406CD08Eh]
                    00
  00000001403ED7D2: 4C 8D 8C 24 B8 01  lea         r9,[rsp+00000000000001B8h]
                    00 00
  00000001403ED7DA: 48 8B 84 24 00 03  mov         rax,qword ptr [rsp+0000000000000300h]
                    00 00
  00000001403ED7E2: E9 BC 01 00 00     jmp         00000001403ED9A3
  00000001403ED7E7: 48 8B 84 24 D8 02  mov         rax,qword ptr [rsp+00000000000002D8h]
                    00 00
  00000001403ED7EF: 48 8B 9C 24 00 03  mov         rbx,qword ptr [rsp+0000000000000300h]
                    00 00
  00000001403ED7F7: 48 8B 8C 24 08 03  mov         rcx,qword ptr [rsp+0000000000000308h]
                    00 00
  00000001403ED7FF: 48 8B BC 24 10 03  mov         rdi,qword ptr [rsp+0000000000000310h]
                    00 00
  00000001403ED807: E8 34 F3 FF FF     call        00000001403ECB40  ; app/internal/project.(*Project).computeGOGARBLE
  00000001403ED80C: 48 85 C9           test        rcx,rcx
  00000001403ED80F: 0F 85 2C 02 00 00  jne         00000001403EDA41
  00000001403ED815: 48 89 5C 24 28     mov         qword ptr [rsp+28h],rbx
  00000001403ED81A: 48 89 44 24 48     mov         qword ptr [rsp+48h],rax
  00000001403ED81F: 48 C7 84 24 A0 01  mov         qword ptr [rsp+00000000000001A0h],9
                    00 00 09 00 00 00
  00000001403ED82B: 48 8D 15 59 35 2E  lea         rdx,[00000001406D0D8Bh]
                    00
  00000001403ED832: 48 89 94 24 98 01  mov         qword ptr [rsp+0000000000000198h],rdx
                    00 00
  00000001403ED83A: 48 C7 84 24 B0 01  mov         qword ptr [rsp+00000000000001B0h],5
                    00 00 05 00 00 00
  00000001403ED846: 48 8D 15 7D 0D 2E  lea         rdx,[00000001406CE5CAh]
                    00
  00000001403ED84D: 48 89 94 24 A8 01  mov         qword ptr [rsp+00000000000001A8h],rdx
                    00 00
  00000001403ED855: 48 8D 84 24 98 01  lea         rax,[rsp+0000000000000198h]
                    00 00
  00000001403ED85D: BB 0A 00 00 00     mov         ebx,0Ah
  00000001403ED862: B9 02 00 00 00     mov         ecx,2
  00000001403ED867: BF 08 00 00 00     mov         edi,8
  00000001403ED86C: 48 8D 35 35 1B 92  lea         rsi,[0000000140D0F3A8h]
                    00
  00000001403ED873: E8 28 B9 C9 FF     call        00000001400891A0  ; runtime.growslice
  00000001403ED878: 48 89 44 24 50     mov         qword ptr [rsp+50h],rax
  00000001403ED87D: 48 89 4C 24 30     mov         qword ptr [rsp+30h],rcx
  00000001403ED882: 48 8D 58 20        lea         rbx,[rax+20h]
  00000001403ED886: 48 8D 05 1B 1B 92  lea         rax,[0000000140D0F3A8h]
                    00
  00000001403ED88D: B9 08 00 00 00     mov         ecx,8
  00000001403ED892: 48 8D BC 24 B8 01  lea         rdi,[rsp+00000000000001B8h]
                    00 00
  00000001403ED89A: 89 CE              mov         esi,ecx
  00000001403ED89C: 0F 1F 40 00        nop         dword ptr [rax]
  00000001403ED8A0: E8 9B 7E C9 FF     call        0000000140085740  ; runtime.typedslicecopy
  00000001403ED8A5: 48 8D 94 24 68 01  lea         rdx,[rsp+0000000000000168h]
                    00 00
  00000001403ED8AD: 44 0F 11 3A        movups      xmmword ptr [rdx],xmm15
  00000001403ED8B1: 44 0F 11 7A 10     movups      xmmword ptr [rdx+10h],xmm15
  00000001403ED8B6: 44 0F 11 7A 20     movups      xmmword ptr [rdx+20h],xmm15
  00000001403ED8BB: 48 8D 54 24 60     lea         rdx,[rsp+60h]
  00000001403ED8C0: 41 B8 04 00 00 00  mov         r8d,4
  00000001403ED8C6: 44 0F 11 3A        movups      xmmword ptr [rdx],xmm15
  00000001403ED8CA: 44 0F 11 7A 10     movups      xmmword ptr [rdx+10h],xmm15
  00000001403ED8CF: 44 0F 11 7A 20     movups      xmmword ptr [rdx+20h],xmm15
  00000001403ED8D4: 44 0F 11 7A 30     movups      xmmword ptr [rdx+30h],xmm15
  00000001403ED8D9: 48 83 C2 40        add         rdx,40h
  00000001403ED8DD: 0F 1F 00           nop         dword ptr [rax]
  00000001403ED8E0: 41 FF C8           dec         r8d
  00000001403ED8E3: 75 E1              jne         00000001403ED8C6
  00000001403ED8E5: 44 0F 11 7A F8     movups      xmmword ptr [rdx-8],xmm15
  00000001403ED8EA: 48 BA 80 80 80 80  mov         rdx,8080808080808080h
                    80 80 80 80
  00000001403ED8F4: 48 89 54 24 60     mov         qword ptr [rsp+60h],rdx
  00000001403ED8F9: 48 8D 54 24 60     lea         rdx,[rsp+60h]
  00000001403ED8FE: 48 89 94 24 78 01  mov         qword ptr [rsp+0000000000000178h],rdx
                    00 00
  00000001403ED906: E8 15 A3 C9 FF     call        0000000140087C20  ; runtime.rand
  00000001403ED90B: 48 89 84 24 70 01  mov         qword ptr [rsp+0000000000000170h],rax
                    00 00
  00000001403ED913: 48 8D 05 96 5E 8C  lea         rax,[0000000140CB37B0h]
                    00
  00000001403ED91A: 48 8D 9C 24 68 01  lea         rbx,[rsp+0000000000000168h]
                    00 00
  00000001403ED922: 48 8D 0D 64 29 2E  lea         rcx,[00000001406D028Dh]
                    00
  00000001403ED929: BF 08 00 00 00     mov         edi,8
  00000001403ED92E: E8 0D 00 C2 FF     call        000000014000D940  ; runtime.mapassign_faststr
  00000001403ED933: 48 8B 54 24 28     mov         rdx,qword ptr [rsp+28h]
  00000001403ED938: 48 89 50 08        mov         qword ptr [rax+8],rdx
  00000001403ED93C: 83 3D BD 81 DF 0C  cmp         dword ptr [000000014D1E5B00h],0
                    00
  00000001403ED943: 75 07              jne         00000001403ED94C
  00000001403ED945: 48 8B 74 24 48     mov         rsi,qword ptr [rsp+48h]
  00000001403ED94A: EB 14              jmp         00000001403ED960
  00000001403ED94C: 48 8B 10           mov         rdx,qword ptr [rax]
  00000001403ED94F: E8 2C 09 CA FF     call        000000014008E280  ; runtime.gcWriteBarrier2
  00000001403ED954: 48 8B 74 24 48     mov         rsi,qword ptr [rsp+48h]
  00000001403ED959: 49 89 33           mov         qword ptr [r11],rsi
  00000001403ED95C: 49 89 53 08        mov         qword ptr [r11+8],rdx
  00000001403ED960: 48 89 30           mov         qword ptr [rax],rsi
  00000001403ED963: 48 8B 84 24 00 03  mov         rax,qword ptr [rsp+0000000000000300h]
                    00 00
  00000001403ED96B: 48 8B 9C 24 08 03  mov         rbx,qword ptr [rsp+0000000000000308h]
                    00 00
  00000001403ED973: 48 8B 8C 24 10 03  mov         rcx,qword ptr [rsp+0000000000000310h]
                    00 00
  00000001403ED97B: 48 8D BC 24 68 01  lea         rdi,[rsp+0000000000000168h]
                    00 00
  00000001403ED983: E8 78 86 E1 FF     call        0000000140206000  ; app/internal/toolchain.MergeEnv
  00000001403ED988: 48 8B 54 24 30     mov         rdx,qword ptr [rsp+30h]
  00000001403ED98D: BE 0A 00 00 00     mov         esi,0Ah
  00000001403ED992: BF 06 00 00 00     mov         edi,6
  00000001403ED997: 4C 8D 05 AA 14 2E  lea         r8,[00000001406CEE48h]
                    00
  00000001403ED99E: 4C 8B 4C 24 50     mov         r9,qword ptr [rsp+50h]
  00000001403ED9A3: 48 89 5C 24 40     mov         qword ptr [rsp+40h],rbx
  00000001403ED9A8: 48 89 4C 24 38     mov         qword ptr [rsp+38h],rcx
  00000001403ED9AD: 48 89 44 24 58     mov         qword ptr [rsp+58h],rax
  00000001403ED9B2: 4C 89 C0           mov         rax,r8
  00000001403ED9B5: 89 FB              mov         ebx,edi
  00000001403ED9B7: 4C 89 C9           mov         rcx,r9
  00000001403ED9BA: 89 F7              mov         edi,esi
  00000001403ED9BC: 48 89 D6           mov         rsi,rdx
  00000001403ED9BF: 90                 nop
  00000001403ED9C0: E8 BB 9C E1 FF     call        0000000140207680  ; app/internal/toolchain.Command
  00000001403ED9C5: 48 8B 54 24 40     mov         rdx,qword ptr [rsp+40h]
  00000001403ED9CA: 48 89 50 30        mov         qword ptr [rax+30h],rdx
  00000001403ED9CE: 48 8B 54 24 38     mov         rdx,qword ptr [rsp+38h]
  00000001403ED9D3: 48 89 50 38        mov         qword ptr [rax+38h],rdx
  00000001403ED9D7: 83 3D 22 81 DF 0C  cmp         dword ptr [000000014D1E5B00h],0
                    00
  00000001403ED9DE: 66 90              nop
  00000001403ED9E0: 75 07              jne         00000001403ED9E9
  00000001403ED9E2: 48 8B 74 24 58     mov         rsi,qword ptr [rsp+58h]
  00000001403ED9E7: EB 15              jmp         00000001403ED9FE
  00000001403ED9E9: 48 8B 50 28        mov         rdx,qword ptr [rax+28h]
  00000001403ED9ED: E8 8E 08 CA FF     call        000000014008E280  ; runtime.gcWriteBarrier2
  00000001403ED9F2: 48 8B 74 24 58     mov         rsi,qword ptr [rsp+58h]
  00000001403ED9F7: 49 89 33           mov         qword ptr [r11],rsi
  00000001403ED9FA: 49 89 53 08        mov         qword ptr [r11+8],rdx
  00000001403ED9FE: 48 89 70 28        mov         qword ptr [rax+28h],rsi
  00000001403EDA02: 48 8B 94 24 D8 02  mov         rdx,qword ptr [rsp+00000000000002D8h]
                    00 00
  00000001403EDA0A: 48 8B 72 28        mov         rsi,qword ptr [rdx+28h]
  00000001403EDA0E: 48 8B 52 20        mov         rdx,qword ptr [rdx+20h]
  00000001403EDA12: 48 89 70 48        mov         qword ptr [rax+48h],rsi
  00000001403EDA16: 83 3D E3 80 DF 0C  cmp         dword ptr [000000014D1E5B00h],0
                    00
  00000001403EDA1D: 74 10              je          00000001403EDA2F
  00000001403EDA1F: 48 8B 70 40        mov         rsi,qword ptr [rax+40h]
  00000001403EDA23: E8 58 08 CA FF     call        000000014008E280  ; runtime.gcWriteBarrier2
  00000001403EDA28: 49 89 13           mov         qword ptr [r11],rdx
  00000001403EDA2B: 49 89 73 08        mov         qword ptr [r11+8],rsi
  00000001403EDA2F: 48 89 50 40        mov         qword ptr [rax+40h],rdx
  00000001403EDA33: 31 DB              xor         ebx,ebx
  00000001403EDA35: 31 C9              xor         ecx,ecx
  00000001403EDA37: 48 81 C4 58 02 00  add         rsp,258h
                    00
  00000001403EDA3E: 5D                 pop         rbp
  00000001403EDA3F: 90                 nop
  00000001403EDA40: C3                 ret
  00000001403EDA41: 31 C0              xor         eax,eax
  00000001403EDA43: 48 89 CB           mov         rbx,rcx
  00000001403EDA46: 48 89 F9           mov         rcx,rdi
  00000001403EDA49: 48 81 C4 58 02 00  add         rsp,258h
                    00
  00000001403EDA50: 5D                 pop         rbp
  00000001403EDA51: C3                 ret
  00000001403EDA52: 31 C0              xor         eax,eax
  00000001403EDA54: 48 89 CB           mov         rbx,rcx
  00000001403EDA57: 48 89 F9           mov         rcx,rdi
  00000001403EDA5A: 48 81 C4 58 02 00  add         rsp,258h
                    00
  00000001403EDA61: 5D                 pop         rbp
  00000001403EDA62: C3                 ret
  00000001403EDA63: 48 89 44 24 78     mov         qword ptr [rsp+78h],rax
  00000001403EDA68: 48 89 9C 24 80 00  mov         qword ptr [rsp+0000000000000080h],rbx
                    00 00
  00000001403EDA70: 48 89 8C 24 88 00  mov         qword ptr [rsp+0000000000000088h],rcx
                    00 00
  00000001403EDA78: 48 89 BC 24 90 00  mov         qword ptr [rsp+0000000000000090h],rdi
                    00 00
  00000001403EDA80: 48 89 B4 24 98 00  mov         qword ptr [rsp+0000000000000098h],rsi
                    00 00
  00000001403EDA88: 4C 89 84 24 A0 00  mov         qword ptr [rsp+00000000000000A0h],r8
                    00 00
  00000001403EDA90: 4C 89 8C 24 A8 00  mov         qword ptr [rsp+00000000000000A8h],r9
                    00 00
  00000001403EDA98: 4C 89 94 24 B0 00  mov         qword ptr [rsp+00000000000000B0h],r10
                    00 00
  00000001403EDAA0: E8 3B ED C9 FF     call        000000014008C7E0  ; runtime.morestack_noctxt
  00000001403EDAA5: 48 8B 44 24 78     mov         rax,qword ptr [rsp+78h]
  00000001403EDAAA: 48 8B 9C 24 80 00  mov         rbx,qword ptr [rsp+0000000000000080h]
                    00 00
  00000001403EDAB2: 48 8B 8C 24 88 00  mov         rcx,qword ptr [rsp+0000000000000088h]
                    00 00
  00000001403EDABA: 48 8B BC 24 90 00  mov         rdi,qword ptr [rsp+0000000000000090h]
                    00 00
  00000001403EDAC2: 48 8B B4 24 98 00  mov         rsi,qword ptr [rsp+0000000000000098h]
                    00 00
  00000001403EDACA: 4C 8B 84 24 A0 00  mov         r8,qword ptr [rsp+00000000000000A0h]
                    00 00
  00000001403EDAD2: 4C 8B 8C 24 A8 00  mov         r9,qword ptr [rsp+00000000000000A8h]
                    00 00
  00000001403EDADA: 4C 8B 94 24 B0 00  mov         r10,qword ptr [rsp+00000000000000B0h]
                    00 00
  00000001403EDAE2: E9 59 FA FF FF     jmp         00000001403ED540
  00000001403EDAE7: CC                 int         3
  00000001403EDAE8: CC                 int         3
  00000001403EDAE9: CC                 int         3
  00000001403EDAEA: CC                 int         3
  00000001403EDAEB: CC                 int         3
  00000001403EDAEC: CC                 int         3
  00000001403EDAED: CC                 int         3
  00000001403EDAEE: CC                 int         3
  00000001403EDAEF: CC                 int         3
  00000001403EDAF0: CC                 int         3
  00000001403EDAF1: CC                 int         3
  00000001403EDAF2: CC                 int         3
  00000001403EDAF3: CC                 int         3
  00000001403EDAF4: CC                 int         3
  00000001403EDAF5: CC                 int         3
  00000001403EDAF6: CC                 int         3
  00000001403EDAF7: CC                 int         3
  00000001403EDAF8: CC                 int         3
  00000001403EDAF9: CC                 int         3
  00000001403EDAFA: CC                 int         3
  00000001403EDAFB: CC                 int         3
  00000001403EDAFC: CC                 int         3
  00000001403EDAFD: CC                 int         3
  00000001403EDAFE: CC                 int         3
  00000001403EDAFF: CC                 int         3
