; app/internal/cli.app.build
; CLI 2.0.3 SHA256 cf4d9f03d9f3959505b87d7be2f3f3f39c97e6a7848a538368e8f9c6b0d098ad
  00000001406591E0: 4C 8D A4 24 00 FB  lea         r12,[rsp+FFFFFFFFFFFFFB00h]
                    FF FF
  00000001406591E8: 4D 3B 66 10        cmp         r12,qword ptr [r14+10h]
  00000001406591EC: 0F 86 9F 0F 00 00  jbe         000000014065A191
  00000001406591F2: 55                 push        rbp
  00000001406591F3: 48 89 E5           mov         rbp,rsp
  00000001406591F6: 48 81 EC 78 05 00  sub         rsp,578h
                    00
  00000001406591FD: 48 89 84 24 88 05  mov         qword ptr [rsp+0000000000000588h],rax
                    00 00
  0000000140659205: 48 89 9C 24 90 05  mov         qword ptr [rsp+0000000000000590h],rbx
                    00 00
  000000014065920D: 48 89 8C 24 98 05  mov         qword ptr [rsp+0000000000000598h],rcx
                    00 00
  0000000140659215: 48 89 BC 24 A0 05  mov         qword ptr [rsp+00000000000005A0h],rdi
                    00 00
  000000014065921D: 66 44 0F D6 BC 24  movq        mmword ptr [rsp+0000000000000570h],xmm15
                    70 05 00 00
  0000000140659227: 4C 89 8C 24 B8 05  mov         qword ptr [rsp+00000000000005B8h],r9
                    00 00
  000000014065922F: 4C 89 84 24 B0 05  mov         qword ptr [rsp+00000000000005B0h],r8
                    00 00
  0000000140659237: 48 89 B4 24 A8 05  mov         qword ptr [rsp+00000000000005A8h],rsi
                    00 00
  000000014065923F: 48 89 BC 24 A0 02  mov         qword ptr [rsp+00000000000002A0h],rdi
                    00 00
  0000000140659247: 48 89 8C 24 38 01  mov         qword ptr [rsp+0000000000000138h],rcx
                    00 00
  000000014065924F: 48 89 9C 24 98 02  mov         qword ptr [rsp+0000000000000298h],rbx
                    00 00
  0000000140659257: 48 89 84 24 30 01  mov         qword ptr [rsp+0000000000000130h],rax
                    00 00
  000000014065925F: C6 84 24 1F 01 00  mov         byte ptr [rsp+000000000000011Fh],0
                    00 00
  0000000140659267: 44 0F 11 BC 24 48  movups      xmmword ptr [rsp+0000000000000148h],xmm15
                    01 00 00
  0000000140659270: 90                 nop
  0000000140659271: 90                 nop
  0000000140659272: 48 8D 05 7F BF 75  lea         rax,[0000000140DB51F8h]
                    00
  0000000140659279: E8 E2 8D 9C FF     call        0000000140022060  ; runtime.newobject
  000000014065927E: 48 89 84 24 70 01  mov         qword ptr [rsp+0000000000000170h],rax
                    00 00
  0000000140659286: 48 C7 40 10 05 00  mov         qword ptr [rax+10h],5
                    00 00
  000000014065928E: 48 8D 0D DC 51 07  lea         rcx,[00000001406CE471h]
                    00
  0000000140659295: 48 89 48 08        mov         qword ptr [rax+8],rcx
  0000000140659299: 48 C7 40 48 00 00  mov         qword ptr [rax+48h],0
                    00 00
  00000001406592A1: B8 10 00 00 00     mov         eax,10h
  00000001406592A6: 48 8D 1D B3 42 6E  lea         rbx,[0000000140D3D560h]
                    00
  00000001406592AD: B9 01 00 00 00     mov         ecx,1
  00000001406592B2: E8 A9 96 9C FF     call        0000000140022960  ; runtime.mallocgcSmallScanNoHeaderSC2
  00000001406592B7: 48 8D 0D C2 C3 DB  lea         rcx,[0000000140415680h]
                    FF
  00000001406592BE: 48 89 08           mov         qword ptr [rax],rcx
  00000001406592C1: 83 3D 38 C8 B8 0C  cmp         dword ptr [000000014D1E5B00h],0
                    00
  00000001406592C8: 75 0A              jne         00000001406592D4
  00000001406592CA: 48 8B 94 24 70 01  mov         rdx,qword ptr [rsp+0000000000000170h]
                    00 00
  00000001406592D2: EB 1C              jmp         00000001406592F0
  00000001406592D4: 48 8B 94 24 70 01  mov         rdx,qword ptr [rsp+0000000000000170h]
                    00 00
  00000001406592DC: 4C 8B 12           mov         r10,qword ptr [rdx]
  00000001406592DF: 90                 nop
  00000001406592E0: E8 BB 4F A3 FF     call        000000014008E2A0  ; runtime.gcWriteBarrier3
  00000001406592E5: 49 89 13           mov         qword ptr [r11],rdx
  00000001406592E8: 49 89 43 08        mov         qword ptr [r11+8],rax
  00000001406592EC: 4D 89 53 10        mov         qword ptr [r11+10h],r10
  00000001406592F0: 48 89 50 08        mov         qword ptr [rax+8],rdx
  00000001406592F4: 48 89 02           mov         qword ptr [rdx],rax
  00000001406592F7: 90                 nop
  00000001406592F8: 4C 8B 94 24 38 01  mov         r10,qword ptr [rsp+0000000000000138h]
                    00 00
  0000000140659300: 4C 89 52 50        mov         qword ptr [rdx+50h],r10
  0000000140659304: 83 3D F5 C7 B8 0C  cmp         dword ptr [000000014D1E5B00h],0
                    00
  000000014065930B: 75 0A              jne         0000000140659317
  000000014065930D: 4C 8B A4 24 A0 02  mov         r12,qword ptr [rsp+00000000000002A0h]
                    00 00
  0000000140659315: EB 1D              jmp         0000000140659334
  0000000140659317: 4C 8B 52 58        mov         r10,qword ptr [rdx+58h]
  000000014065931B: 0F 1F 44 00 00     nop         dword ptr [rax+rax]
  0000000140659320: E8 5B 4F A3 FF     call        000000014008E280  ; runtime.gcWriteBarrier2
  0000000140659325: 4C 8B A4 24 A0 02  mov         r12,qword ptr [rsp+00000000000002A0h]
                    00 00
  000000014065932D: 4D 89 23           mov         qword ptr [r11],r12
  0000000140659330: 4D 89 53 08        mov         qword ptr [r11+8],r10
  0000000140659334: 4C 89 62 58        mov         qword ptr [rdx+58h],r12
  0000000140659338: 48 89 D0           mov         rax,rdx
  000000014065933B: 48 8D 1D CE 45 0B  lea         rbx,[000000014070D910h]
                    00
  0000000140659342: B9 01 00 00 00     mov         ecx,1
  0000000140659347: 31 FF              xor         edi,edi
  0000000140659349: 31 F6              xor         esi,esi
  000000014065934B: 4C 8D 05 D1 79 0A  lea         r8,[0000000140700D23h]
                    00
  0000000140659352: 41 B9 42 00 00 00  mov         r9d,42h
  0000000140659358: E8 03 A4 DB FF     call        0000000140413760  ; flag.(*FlagSet).String
  000000014065935D: 48 89 84 24 58 01  mov         qword ptr [rsp+0000000000000158h],rax
                    00 00
  0000000140659365: 48 8B 84 24 70 01  mov         rax,qword ptr [rsp+0000000000000170h]
                    00 00
  000000014065936D: 48 8D 1D A4 45 0B  lea         rbx,[000000014070D918h]
                    00
  0000000140659374: B9 01 00 00 00     mov         ecx,1
  0000000140659379: 31 FF              xor         edi,edi
  000000014065937B: 48 8D 35 E6 16 0A  lea         rsi,[00000001406FAA68h]
                    00
  0000000140659382: 41 B8 34 00 00 00  mov         r8d,34h
  0000000140659388: E8 F3 A2 DB FF     call        0000000140413680  ; flag.(*FlagSet).Bool
  000000014065938D: 48 89 84 24 78 01  mov         qword ptr [rsp+0000000000000178h],rax
                    00 00
  0000000140659395: 48 8B 84 24 70 01  mov         rax,qword ptr [rsp+0000000000000170h]
                    00 00
  000000014065939D: 48 8D 1D 7C 45 0B  lea         rbx,[000000014070D920h]
                    00
  00000001406593A4: B9 01 00 00 00     mov         ecx,1
  00000001406593A9: 31 FF              xor         edi,edi
  00000001406593AB: 48 8D 35 50 4D 09  lea         rsi,[00000001406EE102h]
                    00
  00000001406593B2: 41 B8 24 00 00 00  mov         r8d,24h
  00000001406593B8: E8 C3 A2 DB FF     call        0000000140413680  ; flag.(*FlagSet).Bool
  00000001406593BD: 48 89 84 24 68 01  mov         qword ptr [rsp+0000000000000168h],rax
                    00 00
  00000001406593C5: 48 8B 84 24 70 01  mov         rax,qword ptr [rsp+0000000000000170h]
                    00 00
  00000001406593CD: 48 8D 1D D5 76 07  lea         rbx,[00000001406D0AA9h]
                    00
  00000001406593D4: B9 09 00 00 00     mov         ecx,9
  00000001406593D9: 31 FF              xor         edi,edi
  00000001406593DB: 31 F6              xor         esi,esi
  00000001406593DD: 4C 8D 05 47 07 09  lea         r8,[00000001406E9B2Bh]
                    00
  00000001406593E4: 41 B9 20 00 00 00  mov         r9d,20h
  00000001406593EA: E8 71 A3 DB FF     call        0000000140413760  ; flag.(*FlagSet).String
  00000001406593EF: 48 89 84 24 40 01  mov         qword ptr [rsp+0000000000000140h],rax
                    00 00
  00000001406593F7: 48 8B 84 24 70 01  mov         rax,qword ptr [rsp+0000000000000170h]
                    00 00
  00000001406593FF: 48 8D 1D C8 9F 07  lea         rbx,[00000001406D33CEh]
                    00
  0000000140659406: B9 0C 00 00 00     mov         ecx,0Ch
  000000014065940B: 31 FF              xor         edi,edi
  000000014065940D: 48 8D 35 FA B3 09  lea         rsi,[00000001406F480Eh]
                    00
  0000000140659414: 41 B8 2B 00 00 00  mov         r8d,2Bh
  000000014065941A: E8 61 A2 DB FF     call        0000000140413680  ; flag.(*FlagSet).Bool
  000000014065941F: 48 89 84 24 60 01  mov         qword ptr [rsp+0000000000000160h],rax
                    00 00
  0000000140659427: 48 8B 84 24 70 01  mov         rax,qword ptr [rsp+0000000000000170h]
                    00 00
  000000014065942F: 48 8B 9C 24 A8 05  mov         rbx,qword ptr [rsp+00000000000005A8h]
                    00 00
  0000000140659437: 48 8B 8C 24 B0 05  mov         rcx,qword ptr [rsp+00000000000005B0h]
                    00 00
  000000014065943F: 48 8B BC 24 B8 05  mov         rdi,qword ptr [rsp+00000000000005B8h]
                    00 00
  0000000140659447: E8 F4 B3 DB FF     call        0000000140414840  ; flag.(*FlagSet).Parse
  000000014065944C: 48 85 C0           test        rax,rax
  000000014065944F: 0F 85 05 0D 00 00  jne         000000014065A15A
  0000000140659455: 48 8B 94 24 70 01  mov         rdx,qword ptr [rsp+0000000000000170h]
                    00 00
  000000014065945D: 48 8B 5A 38        mov         rbx,qword ptr [rdx+38h]
  0000000140659461: 48 8B 4A 40        mov         rcx,qword ptr [rdx+40h]
  0000000140659465: 48 8B 42 30        mov         rax,qword ptr [rdx+30h]
  0000000140659469: E8 B2 1B 00 00     call        000000014065B020  ; app/internal/cli.noArgs
  000000014065946E: 48 85 C0           test        rax,rax
  0000000140659471: 0F 85 CA 0C 00 00  jne         000000014065A141
  0000000140659477: E8 A4 14 A9 FF     call        00000001400EA920  ; os.Getwd
  000000014065947C: 0F 1F 40 00        nop         dword ptr [rax]
  0000000140659480: 48 85 C9           test        rcx,rcx
  0000000140659483: 0F 85 99 0C 00 00  jne         000000014065A122
  0000000140659489: 48 89 9C 24 28 01  mov         qword ptr [rsp+0000000000000128h],rbx
                    00 00
  0000000140659491: 48 89 84 24 88 01  mov         qword ptr [rsp+0000000000000188h],rax
                    00 00
  0000000140659499: 48 8D 8C 24 68 04  lea         rcx,[rsp+0000000000000468h]
                    00 00
  00000001406594A1: BA 04 00 00 00     mov         edx,4
  00000001406594A6: 44 0F 11 39        movups      xmmword ptr [rcx],xmm15
  00000001406594AA: 44 0F 11 79 10     movups      xmmword ptr [rcx+10h],xmm15
  00000001406594AF: 44 0F 11 79 20     movups      xmmword ptr [rcx+20h],xmm15
  00000001406594B4: 44 0F 11 79 30     movups      xmmword ptr [rcx+30h],xmm15
  00000001406594B9: 48 83 C1 40        add         rcx,40h
  00000001406594BD: 0F 1F 00           nop         dword ptr [rax]
  00000001406594C0: FF CA              dec         edx
  00000001406594C2: 75 E2              jne         00000001406594A6
  00000001406594C4: 44 0F 11 79 F8     movups      xmmword ptr [rcx-8],xmm15
  00000001406594C9: E8 D2 F0 D9 FF     call        00000001403F85A0  ; app/internal/project.ReadEditorConfig
  00000001406594CE: 48 8D 8C 24 68 04  lea         rcx,[rsp+0000000000000468h]
                    00 00
  00000001406594D6: 48 89 E2           mov         rdx,rsp
  00000001406594D9: BE 04 00 00 00     mov         esi,4
  00000001406594DE: 44 0F 10 32        movups      xmm14,xmmword ptr [rdx]
  00000001406594E2: 44 0F 11 31        movups      xmmword ptr [rcx],xmm14
  00000001406594E6: 44 0F 10 72 10     movups      xmm14,xmmword ptr [rdx+10h]
  00000001406594EB: 44 0F 11 71 10     movups      xmmword ptr [rcx+10h],xmm14
  00000001406594F0: 44 0F 10 72 20     movups      xmm14,xmmword ptr [rdx+20h]
  00000001406594F5: 44 0F 11 71 20     movups      xmmword ptr [rcx+20h],xmm14
  00000001406594FA: 44 0F 10 72 30     movups      xmm14,xmmword ptr [rdx+30h]
  00000001406594FF: 44 0F 11 71 30     movups      xmmword ptr [rcx+30h],xmm14
  0000000140659504: 48 83 C2 40        add         rdx,40h
  0000000140659508: 48 83 C1 40        add         rcx,40h
  000000014065950C: FF CE              dec         esi
  000000014065950E: 75 CE              jne         00000001406594DE
  0000000140659510: 44 0F 10 72 F8     movups      xmm14,xmmword ptr [rdx-8]
  0000000140659515: 44 0F 11 71 F8     movups      xmmword ptr [rcx-8],xmm14
  000000014065951A: 48 8D 8C 24 90 01  lea         rcx,[rsp+0000000000000190h]
                    00 00
  0000000140659522: 48 8D 94 24 68 04  lea         rdx,[rsp+0000000000000468h]
                    00 00
  000000014065952A: BE 04 00 00 00     mov         esi,4
  000000014065952F: 44 0F 10 32        movups      xmm14,xmmword ptr [rdx]
  0000000140659533: 44 0F 11 31        movups      xmmword ptr [rcx],xmm14
  0000000140659537: 44 0F 10 72 10     movups      xmm14,xmmword ptr [rdx+10h]
  000000014065953C: 44 0F 11 71 10     movups      xmmword ptr [rcx+10h],xmm14
  0000000140659541: 44 0F 10 72 20     movups      xmm14,xmmword ptr [rdx+20h]
  0000000140659546: 44 0F 11 71 20     movups      xmmword ptr [rcx+20h],xmm14
  000000014065954B: 44 0F 10 72 30     movups      xmm14,xmmword ptr [rdx+30h]
  0000000140659550: 44 0F 11 71 30     movups      xmmword ptr [rcx+30h],xmm14
  0000000140659555: 48 83 C2 40        add         rdx,40h
  0000000140659559: 48 83 C1 40        add         rcx,40h
  000000014065955D: 0F 1F 00           nop         dword ptr [rax]
  0000000140659560: FF CE              dec         esi
  0000000140659562: 75 CB              jne         000000014065952F
  0000000140659564: 44 0F 10 72 F8     movups      xmm14,xmmword ptr [rdx-8]
  0000000140659569: 44 0F 11 71 F8     movups      xmmword ptr [rcx-8],xmm14
  000000014065956E: 48 85 C0           test        rax,rax
  0000000140659571: 0F 84 F7 00 00 00  je          000000014065966E
  0000000140659577: 48 89 84 24 20 01  mov         qword ptr [rsp+0000000000000120h],rax
                    00 00
  000000014065957F: 48 89 9C 24 80 01  mov         qword ptr [rsp+0000000000000180h],rbx
                    00 00
  0000000140659587: 48 8B 94 24 28 01  mov         rdx,qword ptr [rsp+0000000000000128h]
                    00 00
  000000014065958F: 48 89 94 24 28 03  mov         qword ptr [rsp+0000000000000328h],rdx
                    00 00
  0000000140659597: 48 8B 94 24 88 01  mov         rdx,qword ptr [rsp+0000000000000188h]
                    00 00
  000000014065959F: 48 89 94 24 20 03  mov         qword ptr [rsp+0000000000000320h],rdx
                    00 00
  00000001406595A7: 48 C7 84 24 38 03  mov         qword ptr [rsp+0000000000000338h],1Fh
                    00 00 1F 00 00 00
  00000001406595B3: 48 8D 15 D0 F1 08  lea         rdx,[00000001406E878Ah]
                    00
  00000001406595BA: 48 89 94 24 30 03  mov         qword ptr [rsp+0000000000000330h],rdx
                    00 00
  00000001406595C2: 48 8D 84 24 20 03  lea         rax,[rsp+0000000000000320h]
                    00 00
  00000001406595CA: BB 02 00 00 00     mov         ebx,2
  00000001406595CF: 89 D9              mov         ecx,ebx
  00000001406595D1: E8 2A A6 B1 FF     call        0000000140173C00  ; path/filepath.join
  00000001406595D6: E8 05 23 00 00     call        000000014065B8E0  ; app/internal/cli.fileExists
  00000001406595DB: 84 C0              test        al,al
  00000001406595DD: 75 58              jne         0000000140659637
  00000001406595DF: 48 8B 94 24 28 01  mov         rdx,qword ptr [rsp+0000000000000128h]
                    00 00
  00000001406595E7: 48 89 94 24 08 03  mov         qword ptr [rsp+0000000000000308h],rdx
                    00 00
  00000001406595EF: 48 8B 94 24 88 01  mov         rdx,qword ptr [rsp+0000000000000188h]
                    00 00
  00000001406595F7: 48 89 94 24 00 03  mov         qword ptr [rsp+0000000000000300h],rdx
                    00 00
  00000001406595FF: 48 C7 84 24 18 03  mov         qword ptr [rsp+0000000000000318h],1Bh
                    00 00 1B 00 00 00
  000000014065960B: 48 8D 15 85 A5 08  lea         rdx,[00000001406E3B97h]
                    00
  0000000140659612: 48 89 94 24 10 03  mov         qword ptr [rsp+0000000000000310h],rdx
                    00 00
  000000014065961A: 48 8D 84 24 00 03  lea         rax,[rsp+0000000000000300h]
                    00 00
  0000000140659622: BB 02 00 00 00     mov         ebx,2
  0000000140659627: 89 D9              mov         ecx,ebx
  0000000140659629: E8 D2 A5 B1 FF     call        0000000140173C00  ; path/filepath.join
  000000014065962E: E8 AD 22 00 00     call        000000014065B8E0  ; app/internal/cli.fileExists
  0000000140659633: 84 C0              test        al,al
  0000000140659635: 74 2A              je          0000000140659661
  0000000140659637: 48 8B 84 24 20 01  mov         rax,qword ptr [rsp+0000000000000120h]
                    00 00
  000000014065963F: 48 89 84 24 48 01  mov         qword ptr [rsp+0000000000000148h],rax
                    00 00
  0000000140659647: 48 8B 9C 24 80 01  mov         rbx,qword ptr [rsp+0000000000000180h]
                    00 00
  000000014065964F: 48 89 9C 24 50 01  mov         qword ptr [rsp+0000000000000150h],rbx
                    00 00
  0000000140659657: 48 81 C4 78 05 00  add         rsp,578h
                    00
  000000014065965E: 5D                 pop         rbp
  000000014065965F: 90                 nop
  0000000140659660: C3                 ret
  0000000140659661: 48 8B 94 24 58 01  mov         rdx,qword ptr [rsp+0000000000000158h]
                    00 00
  0000000140659669: E9 61 03 00 00     jmp         00000001406599CF
  000000014065966E: 48 8D 84 24 08 04  lea         rax,[rsp+0000000000000408h]
                    00 00
  0000000140659676: 44 0F 11 38        movups      xmmword ptr [rax],xmm15
  000000014065967A: 44 0F 11 78 10     movups      xmmword ptr [rax+10h],xmm15
  000000014065967F: 44 0F 11 78 20     movups      xmmword ptr [rax+20h],xmm15
  0000000140659684: 48 8D 84 24 40 03  lea         rax,[rsp+0000000000000340h]
                    00 00
  000000014065968C: B9 03 00 00 00     mov         ecx,3
  0000000140659691: 44 0F 11 38        movups      xmmword ptr [rax],xmm15
  0000000140659695: 44 0F 11 78 10     movups      xmmword ptr [rax+10h],xmm15
  000000014065969A: 44 0F 11 78 20     movups      xmmword ptr [rax+20h],xmm15
  000000014065969F: 44 0F 11 78 30     movups      xmmword ptr [rax+30h],xmm15
  00000001406596A4: 48 83 C0 40        add         rax,40h
  00000001406596A8: FF C9              dec         ecx
  00000001406596AA: 75 E5              jne         0000000140659691
  00000001406596AC: 44 0F 11 78 F8     movups      xmmword ptr [rax-8],xmm15
  00000001406596B1: 48 B8 80 80 80 80  mov         rax,8080808080808080h
                    80 80 80 80
  00000001406596BB: 48 89 84 24 40 03  mov         qword ptr [rsp+0000000000000340h],rax
                    00 00
  00000001406596C3: 48 8D 84 24 40 03  lea         rax,[rsp+0000000000000340h]
                    00 00
  00000001406596CB: 48 89 84 24 18 04  mov         qword ptr [rsp+0000000000000418h],rax
                    00 00
  00000001406596D3: E8 48 E5 A2 FF     call        0000000140087C20  ; runtime.rand
  00000001406596D8: 48 89 84 24 10 04  mov         qword ptr [rsp+0000000000000410h],rax
                    00 00
  00000001406596E0: 48 8D 05 79 59 00  lea         rax,[000000014065F060h]
                    00
  00000001406596E7: 48 89 84 24 58 04  mov         qword ptr [rsp+0000000000000458h],rax
                    00 00
  00000001406596EF: 48 8D 84 24 08 04  lea         rax,[rsp+0000000000000408h]
                    00 00
  00000001406596F7: 48 89 84 24 60 04  mov         qword ptr [rsp+0000000000000460h],rax
                    00 00
  00000001406596FF: 48 8B 84 24 70 01  mov         rax,qword ptr [rsp+0000000000000170h]
                    00 00
  0000000140659707: 48 8D 9C 24 58 04  lea         rbx,[rsp+0000000000000458h]
                    00 00
  000000014065970F: E8 EC 96 DB FF     call        0000000140412E00  ; flag.(*FlagSet).Visit
  0000000140659714: 48 8D 05 D5 93 65  lea         rax,[0000000140CB2AF0h]
                    00
  000000014065971B: 48 8D 9C 24 08 04  lea         rbx,[rsp+0000000000000408h]
                    00 00
  0000000140659723: 48 8D 0D E6 41 0B  lea         rcx,[000000014070D910h]
                    00
  000000014065972A: BF 01 00 00 00     mov         edi,1
  000000014065972F: E8 0C 3F 9B FF     call        000000014000D640  ; runtime.mapaccess1_faststr
  0000000140659734: 80 38 00           cmp         byte ptr [rax],0
  0000000140659737: 0F 85 E2 00 00 00  jne         000000014065981F
  000000014065973D: 48 8B 94 24 F0 01  mov         rdx,qword ptr [rsp+00000000000001F0h]
                    00 00
  0000000140659745: 4C 8B 84 24 E8 01  mov         r8,qword ptr [rsp+00000000000001E8h]
                    00 00
  000000014065974D: 4C 8B 8C 24 58 01  mov         r9,qword ptr [rsp+0000000000000158h]
                    00 00
  0000000140659755: 49 89 51 08        mov         qword ptr [r9+8],rdx
  0000000140659759: 83 3D A0 C3 B8 0C  cmp         dword ptr [000000014D1E5B00h],0
                    00
  0000000140659760: 74 0F              je          0000000140659771
  0000000140659762: 4D 8B 11           mov         r10,qword ptr [r9]
  0000000140659765: E8 16 4B A3 FF     call        000000014008E280  ; runtime.gcWriteBarrier2
  000000014065976A: 4D 89 03           mov         qword ptr [r11],r8
  000000014065976D: 4D 89 53 08        mov         qword ptr [r11+8],r10
  0000000140659771: 4D 89 01           mov         qword ptr [r9],r8
  0000000140659774: 48 83 FA 03        cmp         rdx,3
  0000000140659778: 0F 85 9E 00 00 00  jne         000000014065981C
  000000014065977E: 66 41 81 38 61 70  cmp         word ptr [r8],7061h
  0000000140659784: 0F 85 92 00 00 00  jne         000000014065981C
  000000014065978A: 41 80 78 02 6B     cmp         byte ptr [r8+2],6Bh
  000000014065978F: 0F 85 87 00 00 00  jne         000000014065981C
  0000000140659795: 48 8B 84 24 F8 01  mov         rax,qword ptr [rsp+00000000000001F8h]
                    00 00
  000000014065979D: 48 8B 9C 24 00 02  mov         rbx,qword ptr [rsp+0000000000000200h]
                    00 00
  00000001406597A5: 48 8B 8C 24 08 02  mov         rcx,qword ptr [rsp+0000000000000208h]
                    00 00
  00000001406597AD: 48 8D 3D 74 41 0B  lea         rdi,[000000014070D928h]
                    00
  00000001406597B4: BE 01 00 00 00     mov         esi,1
  00000001406597B9: E8 82 B7 AA FF     call        0000000140104F40  ; strings.Join
  00000001406597BE: 48 8B 94 24 58 01  mov         rdx,qword ptr [rsp+0000000000000158h]
                    00 00
  00000001406597C6: 48 8B 4A 08        mov         rcx,qword ptr [rdx+8]
  00000001406597CA: 48 8B 12           mov         rdx,qword ptr [rdx]
  00000001406597CD: 48 8D 3D 5C 41 0B  lea         rdi,[000000014070D930h]
                    00
  00000001406597D4: BE 01 00 00 00     mov         esi,1
  00000001406597D9: 49 89 C0           mov         r8,rax
  00000001406597DC: 49 89 D9           mov         r9,rbx
  00000001406597DF: 4C 8D 15 52 41 0B  lea         r10,[000000014070D938h]
                    00
  00000001406597E6: 41 89 F3           mov         r11d,esi
  00000001406597E9: 31 C0              xor         eax,eax
  00000001406597EB: 48 89 D3           mov         rbx,rdx
  00000001406597EE: E8 2D 12 A1 FF     call        000000014006AA20  ; runtime.concatstring4
  00000001406597F3: 48 8B 94 24 58 01  mov         rdx,qword ptr [rsp+0000000000000158h]
                    00 00
  00000001406597FB: 48 89 5A 08        mov         qword ptr [rdx+8],rbx
  00000001406597FF: 83 3D FA C2 B8 0C  cmp         dword ptr [000000014D1E5B00h],0
                    00
  0000000140659806: 74 0F              je          0000000140659817
  0000000140659808: 48 8B 32           mov         rsi,qword ptr [rdx]
  000000014065980B: E8 70 4A A3 FF     call        000000014008E280  ; runtime.gcWriteBarrier2
  0000000140659810: 49 89 03           mov         qword ptr [r11],rax
  0000000140659813: 49 89 73 08        mov         qword ptr [r11+8],rsi
  0000000140659817: 48 89 02           mov         qword ptr [rdx],rax
  000000014065981A: EB 03              jmp         000000014065981F
  000000014065981C: 4C 89 CA           mov         rdx,r9
  000000014065981F: 48 8D 05 CA 92 65  lea         rax,[0000000140CB2AF0h]
                    00
  0000000140659826: 48 8D 9C 24 08 04  lea         rbx,[rsp+0000000000000408h]
                    00 00
  000000014065982E: 48 8D 0D EB 40 0B  lea         rcx,[000000014070D920h]
                    00
  0000000140659835: BF 01 00 00 00     mov         edi,1
  000000014065983A: E8 01 3E 9B FF     call        000000014000D640  ; runtime.mapaccess1_faststr
  000000014065983F: 80 38 00           cmp         byte ptr [rax],0
  0000000140659842: 75 12              jne         0000000140659856
  0000000140659844: 0F B6 94 24 10 02  movzx       edx,byte ptr [rsp+0000000000000210h]
                    00 00
  000000014065984C: 48 8B B4 24 68 01  mov         rsi,qword ptr [rsp+0000000000000168h]
                    00 00
  0000000140659854: 88 16              mov         byte ptr [rsi],dl
  0000000140659856: 48 8D 05 93 92 65  lea         rax,[0000000140CB2AF0h]
                    00
  000000014065985D: 48 8D 9C 24 08 04  lea         rbx,[rsp+0000000000000408h]
                    00 00
  0000000140659865: 48 8D 0D AC 40 0B  lea         rcx,[000000014070D918h]
                    00
  000000014065986C: BF 01 00 00 00     mov         edi,1
  0000000140659871: E8 CA 3D 9B FF     call        000000014000D640  ; runtime.mapaccess1_faststr
  0000000140659876: 80 38 00           cmp         byte ptr [rax],0
  0000000140659879: 75 3B              jne         00000001406598B6
  000000014065987B: 48 8B 94 24 58 01  mov         rdx,qword ptr [rsp+0000000000000158h]
                    00 00
  0000000140659883: 48 8B 0A           mov         rcx,qword ptr [rdx]
  0000000140659886: 48 8B 7A 08        mov         rdi,qword ptr [rdx+8]
  000000014065988A: 48 8B 1D FF 22 B4  mov         rbx,qword ptr [000000014D19BB90h]
                    0C
  0000000140659891: 48 8D 05 48 A2 65  lea         rax,[0000000140CB3AE0h]
                    00
  0000000140659898: E8 03 3E 9B FF     call        000000014000D6A0  ; runtime.mapaccess2_faststr
  000000014065989D: 0F 1F 00           nop         dword ptr [rax]
  00000001406598A0: 84 DB              test        bl,bl
  00000001406598A2: 74 12              je          00000001406598B6
  00000001406598A4: 0F B6 94 24 11 02  movzx       edx,byte ptr [rsp+0000000000000211h]
                    00 00
  00000001406598AC: 48 8B B4 24 78 01  mov         rsi,qword ptr [rsp+0000000000000178h]
                    00 00
  00000001406598B4: 88 16              mov         byte ptr [rsi],dl
  00000001406598B6: 48 8D 05 33 92 65  lea         rax,[0000000140CB2AF0h]
                    00
  00000001406598BD: 48 8D 9C 24 08 04  lea         rbx,[rsp+0000000000000408h]
                    00 00
  00000001406598C5: 48 8D 0D DD 71 07  lea         rcx,[00000001406D0AA9h]
                    00
  00000001406598CC: BF 09 00 00 00     mov         edi,9
  00000001406598D1: E8 6A 3D 9B FF     call        000000014000D640  ; runtime.mapaccess1_faststr
  00000001406598D6: 80 38 00           cmp         byte ptr [rax],0
  00000001406598D9: 74 0A              je          00000001406598E5
  00000001406598DB: 48 8B 94 24 58 01  mov         rdx,qword ptr [rsp+0000000000000158h]
                    00 00
  00000001406598E3: EB 6A              jmp         000000014065994F
  00000001406598E5: 48 8B 94 24 58 01  mov         rdx,qword ptr [rsp+0000000000000158h]
                    00 00
  00000001406598ED: 48 83 7A 08 03     cmp         qword ptr [rdx+8],3
  00000001406598F2: 7C 1D              jl          0000000140659911
  00000001406598F4: 48 8B 32           mov         rsi,qword ptr [rdx]
  00000001406598F7: 44 0F B7 06        movzx       r8d,word ptr [rsi]
  00000001406598FB: 0F B6 76 02        movzx       esi,byte ptr [rsi+2]
  00000001406598FF: C1 E6 10           shl         esi,10h
  0000000140659902: 44 09 C6           or          esi,r8d
  0000000140659905: 81 FE 61 70 6B 00  cmp         esi,6B7061h
  000000014065990B: 40 0F 94 C6        sete        sil
  000000014065990F: EB 02              jmp         0000000140659913
  0000000140659911: 31 F6              xor         esi,esi
  0000000140659913: 40 84 F6           test        sil,sil
  0000000140659916: 74 37              je          000000014065994F
  0000000140659918: 48 8B B4 24 20 02  mov         rsi,qword ptr [rsp+0000000000000220h]
                    00 00
  0000000140659920: 4C 8B 84 24 18 02  mov         r8,qword ptr [rsp+0000000000000218h]
                    00 00
  0000000140659928: 4C 8B 8C 24 40 01  mov         r9,qword ptr [rsp+0000000000000140h]
                    00 00
  0000000140659930: 49 89 71 08        mov         qword ptr [r9+8],rsi
  0000000140659934: 83 3D C5 C1 B8 0C  cmp         dword ptr [000000014D1E5B00h],0
                    00
  000000014065993B: 74 0F              je          000000014065994C
  000000014065993D: 49 8B 31           mov         rsi,qword ptr [r9]
  0000000140659940: E8 3B 49 A3 FF     call        000000014008E280  ; runtime.gcWriteBarrier2
  0000000140659945: 4D 89 03           mov         qword ptr [r11],r8
  0000000140659948: 49 89 73 08        mov         qword ptr [r11+8],rsi
  000000014065994C: 4D 89 01           mov         qword ptr [r9],r8
  000000014065994F: 48 8D 05 9A 91 65  lea         rax,[0000000140CB2AF0h]
                    00
  0000000140659956: 48 8D 9C 24 08 04  lea         rbx,[rsp+0000000000000408h]
                    00 00
  000000014065995E: 48 8D 0D 69 9A 07  lea         rcx,[00000001406D33CEh]
                    00
  0000000140659965: BF 0C 00 00 00     mov         edi,0Ch
  000000014065996A: E8 D1 3C 9B FF     call        000000014000D640  ; runtime.mapaccess1_faststr
  000000014065996F: 80 38 00           cmp         byte ptr [rax],0
  0000000140659972: 74 0A              je          000000014065997E
  0000000140659974: 48 8B 94 24 58 01  mov         rdx,qword ptr [rsp+0000000000000158h]
                    00 00
  000000014065997C: EB 49              jmp         00000001406599C7
  000000014065997E: 48 8B 94 24 58 01  mov         rdx,qword ptr [rsp+0000000000000158h]
                    00 00
  0000000140659986: 48 83 7A 08 03     cmp         qword ptr [rdx+8],3
  000000014065998B: 7C 1E              jl          00000001406599AB
  000000014065998D: 48 8B 32           mov         rsi,qword ptr [rdx]
  0000000140659990: 44 0F B7 06        movzx       r8d,word ptr [rsi]
  0000000140659994: 0F B6 76 02        movzx       esi,byte ptr [rsi+2]
  0000000140659998: C1 E6 10           shl         esi,10h
  000000014065999B: 41 09 F0           or          r8d,esi
  000000014065999E: 41 81 F8 61 70 6B  cmp         r8d,6B7061h
                    00
  00000001406599A5: 40 0F 94 C6        sete        sil
  00000001406599A9: EB 02              jmp         00000001406599AD
  00000001406599AB: 31 F6              xor         esi,esi
  00000001406599AD: 40 84 F6           test        sil,sil
  00000001406599B0: 74 15              je          00000001406599C7
  00000001406599B2: 0F B6 B4 24 12 02  movzx       esi,byte ptr [rsp+0000000000000212h]
                    00 00
  00000001406599BA: 4C 8B 84 24 60 01  mov         r8,qword ptr [rsp+0000000000000160h]
                    00 00
  00000001406599C2: 41 88 30           mov         byte ptr [r8],sil
  00000001406599C5: EB 08              jmp         00000001406599CF
  00000001406599C7: 4C 8B 84 24 60 01  mov         r8,qword ptr [rsp+0000000000000160h]
                    00 00
  00000001406599CF: 48 8B 02           mov         rax,qword ptr [rdx]
  00000001406599D2: 48 8B 5A 08        mov         rbx,qword ptr [rdx+8]
  00000001406599D6: 48 8D 0D 58 5C 07  lea         rcx,[00000001406CF635h]
                    00
  00000001406599DD: BF 07 00 00 00     mov         edi,7
  00000001406599E2: E8 F9 37 DB FF     call        000000014040D1E0  ; app/internal/project.ParseTarget
  00000001406599E7: 48 89 84 24 68 04  mov         qword ptr [rsp+0000000000000468h],rax
                    00 00
  00000001406599EF: 48 89 9C 24 70 04  mov         qword ptr [rsp+0000000000000470h],rbx
                    00 00
  00000001406599F7: 48 89 8C 24 78 04  mov         qword ptr [rsp+0000000000000478h],rcx
                    00 00
  00000001406599FF: 48 89 BC 24 80 04  mov         qword ptr [rsp+0000000000000480h],rdi
                    00 00
  0000000140659A07: 48 89 B4 24 88 04  mov         qword ptr [rsp+0000000000000488h],rsi
                    00 00
  0000000140659A0F: 48 8B 94 24 68 04  mov         rdx,qword ptr [rsp+0000000000000468h]
                    00 00
  0000000140659A17: 48 8B B4 24 70 04  mov         rsi,qword ptr [rsp+0000000000000470h]
                    00 00
  0000000140659A1F: 4C 8D 94 24 90 01  lea         r10,[rsp+0000000000000190h]
                    00 00
  0000000140659A27: 4C 8D 9C 24 68 04  lea         r11,[rsp+0000000000000468h]
                    00 00
  0000000140659A2F: 45 0F 10 33        movups      xmm14,xmmword ptr [r11]
  0000000140659A33: 45 0F 11 32        movups      xmmword ptr [r10],xmm14
  0000000140659A37: 45 0F 10 73 10     movups      xmm14,xmmword ptr [r11+10h]
  0000000140659A3C: 45 0F 11 72 10     movups      xmmword ptr [r10+10h],xmm14
  0000000140659A41: 45 0F 10 73 18     movups      xmm14,xmmword ptr [r11+18h]
  0000000140659A46: 45 0F 11 72 18     movups      xmmword ptr [r10+18h],xmm14
  0000000140659A4B: 4D 85 C0           test        r8,r8
  0000000140659A4E: 0F 85 AF 06 00 00  jne         000000014065A103
  0000000140659A54: 4C 8B 84 24 40 01  mov         r8,qword ptr [rsp+0000000000000140h]
                    00 00
  0000000140659A5C: 49 8B 58 08        mov         rbx,qword ptr [r8+8]
  0000000140659A60: 48 85 DB           test        rbx,rbx
  0000000140659A63: 0F 84 A7 01 00 00  je          0000000140659C10
  0000000140659A69: 48 83 FE 03        cmp         rsi,3
  0000000140659A6D: 75 0D              jne         0000000140659A7C
  0000000140659A6F: 66 81 3A 61 70     cmp         word ptr [rdx],7061h
  0000000140659A74: 75 06              jne         0000000140659A7C
  0000000140659A76: 80 7A 02 6B        cmp         byte ptr [rdx+2],6Bh
  0000000140659A7A: 74 68              je          0000000140659AE4
  0000000140659A7C: 48 8D 05 32 65 08  lea         rax,[00000001406DFFB5h]
                    00
  0000000140659A83: BB 18 00 00 00     mov         ebx,18h
  0000000140659A88: 31 C9              xor         ecx,ecx
  0000000140659A8A: 31 FF              xor         edi,edi
  0000000140659A8C: 89 FE              mov         esi,edi
  0000000140659A8E: E8 AD B1 AD FF     call        0000000140134C40  ; fmt.errorf
  0000000140659A93: 48 85 C0           test        rax,rax
  0000000140659A96: 75 33              jne         0000000140659ACB
  0000000140659A98: 90                 nop
  0000000140659A99: B8 10 00 00 00     mov         eax,10h
  0000000140659A9E: 48 8D 1D 03 59 6D  lea         rbx,[0000000140D2F3A8h]
                    00
  0000000140659AA5: B9 01 00 00 00     mov         ecx,1
  0000000140659AAA: E8 B1 8E 9C FF     call        0000000140022960  ; runtime.mallocgcSmallScanNoHeaderSC2
  0000000140659AAF: 48 C7 40 08 18 00  mov         qword ptr [rax+8],18h
                    00 00
  0000000140659AB7: 48 8D 15 F7 64 08  lea         rdx,[00000001406DFFB5h]
                    00
  0000000140659ABE: 48 89 10           mov         qword ptr [rax],rdx
  0000000140659AC1: 48 89 C3           mov         rbx,rax
  0000000140659AC4: 48 8D 05 5D 2B 78  lea         rax,[0000000140DDC628h]
                    00
  0000000140659ACB: 48 89 84 24 48 01  mov         qword ptr [rsp+0000000000000148h],rax
                    00 00
  0000000140659AD3: 48 89 9C 24 50 01  mov         qword ptr [rsp+0000000000000150h],rbx
                    00 00
  0000000140659ADB: 48 81 C4 78 05 00  add         rsp,578h
                    00
  0000000140659AE2: 5D                 pop         rbp
  0000000140659AE3: C3                 ret
  0000000140659AE4: 49 8B 00           mov         rax,qword ptr [r8]
  0000000140659AE7: E8 94 A0 B1 FF     call        0000000140173B80  ; path/filepath.abs
  0000000140659AEC: 48 8B 94 24 40 01  mov         rdx,qword ptr [rsp+0000000000000140h]
                    00 00
  0000000140659AF4: 48 89 5A 08        mov         qword ptr [rdx+8],rbx
  0000000140659AF8: 83 3D 01 C0 B8 0C  cmp         dword ptr [000000014D1E5B00h],0
                    00
  0000000140659AFF: 90                 nop
  0000000140659B00: 74 0F              je          0000000140659B11
  0000000140659B02: 48 8B 32           mov         rsi,qword ptr [rdx]
  0000000140659B05: E8 76 47 A3 FF     call        000000014008E280  ; runtime.gcWriteBarrier2
  0000000140659B0A: 49 89 03           mov         qword ptr [r11],rax
  0000000140659B0D: 49 89 73 08        mov         qword ptr [r11+8],rsi
  0000000140659B11: 48 89 02           mov         qword ptr [rdx],rax
  0000000140659B14: 48 85 C9           test        rcx,rcx
  0000000140659B17: 0F 85 D4 00 00 00  jne         0000000140659BF1
  0000000140659B1D: 0F 1F 00           nop         dword ptr [rax]
  0000000140659B20: E8 DB 3F A9 FF     call        00000001400EDB00  ; os.Stat
  0000000140659B25: 48 85 C9           test        rcx,rcx
  0000000140659B28: 74 07              je          0000000140659B31
  0000000140659B2A: B8 01 00 00 00     mov         eax,1
  0000000140659B2F: EB 09              jmp         0000000140659B3A
  0000000140659B31: 48 8B 48 18        mov         rcx,qword ptr [rax+18h]
  0000000140659B35: 48 89 D8           mov         rax,rbx
  0000000140659B38: FF D1              call        rcx
  0000000140659B3A: 84 C0              test        al,al
  0000000140659B3C: 75 0D              jne         0000000140659B4B
  0000000140659B3E: 4C 8B 84 24 40 01  mov         r8,qword ptr [rsp+0000000000000140h]
                    00 00
  0000000140659B46: E9 C5 00 00 00     jmp         0000000140659C10
  0000000140659B4B: 44 0F 11 BC 24 F0  movups      xmmword ptr [rsp+00000000000002F0h],xmm15
                    02 00 00
  0000000140659B54: 48 8B 8C 24 40 01  mov         rcx,qword ptr [rsp+0000000000000140h]
                    00 00
  0000000140659B5C: 48 8B 01           mov         rax,qword ptr [rcx]
  0000000140659B5F: 48 8B 59 08        mov         rbx,qword ptr [rcx+8]
  0000000140659B63: E8 58 AE A2 FF     call        00000001400849C0  ; runtime.convTstring
  0000000140659B68: 48 8D 0D 39 58 6B  lea         rcx,[0000000140D0F3A8h]
                    00
  0000000140659B6F: 48 89 8C 24 F0 02  mov         qword ptr [rsp+00000000000002F0h],rcx
                    00 00
  0000000140659B77: 48 89 84 24 F8 02  mov         qword ptr [rsp+00000000000002F8h],rax
                    00 00
  0000000140659B7F: 48 8D 05 71 78 08  lea         rax,[00000001406E13F7h]
                    00
  0000000140659B86: BB 19 00 00 00     mov         ebx,19h
  0000000140659B8B: 48 8D 8C 24 F0 02  lea         rcx,[rsp+00000000000002F0h]
                    00 00
  0000000140659B93: BF 01 00 00 00     mov         edi,1
  0000000140659B98: 89 FE              mov         esi,edi
  0000000140659B9A: E8 A1 B0 AD FF     call        0000000140134C40  ; fmt.errorf
  0000000140659B9F: 90                 nop
  0000000140659BA0: 48 85 C0           test        rax,rax
  0000000140659BA3: 75 33              jne         0000000140659BD8
  0000000140659BA5: 90                 nop
  0000000140659BA6: B8 10 00 00 00     mov         eax,10h
  0000000140659BAB: 48 8D 1D F6 57 6D  lea         rbx,[0000000140D2F3A8h]
                    00
  0000000140659BB2: B9 01 00 00 00     mov         ecx,1
  0000000140659BB7: E8 A4 8D 9C FF     call        0000000140022960  ; runtime.mallocgcSmallScanNoHeaderSC2
  0000000140659BBC: 48 C7 40 08 19 00  mov         qword ptr [rax+8],19h
                    00 00
  0000000140659BC4: 48 8D 15 2C 78 08  lea         rdx,[00000001406E13F7h]
                    00
  0000000140659BCB: 48 89 10           mov         qword ptr [rax],rdx
  0000000140659BCE: 48 89 C3           mov         rbx,rax
  0000000140659BD1: 48 8D 05 50 2A 78  lea         rax,[0000000140DDC628h]
                    00
  0000000140659BD8: 48 89 84 24 48 01  mov         qword ptr [rsp+0000000000000148h],rax
                    00 00
  0000000140659BE0: 48 89 9C 24 50 01  mov         qword ptr [rsp+0000000000000150h],rbx
                    00 00
  0000000140659BE8: 48 81 C4 78 05 00  add         rsp,578h
                    00
  0000000140659BEF: 5D                 pop         rbp
  0000000140659BF0: C3                 ret
  0000000140659BF1: 48 89 8C 24 48 01  mov         qword ptr [rsp+0000000000000148h],rcx
                    00 00
  0000000140659BF9: 48 89 BC 24 50 01  mov         qword ptr [rsp+0000000000000150h],rdi
                    00 00
  0000000140659C01: 48 89 C8           mov         rax,rcx
  0000000140659C04: 48 89 FB           mov         rbx,rdi
  0000000140659C07: 48 81 C4 78 05 00  add         rsp,578h
                    00
  0000000140659C0E: 5D                 pop         rbp
  0000000140659C0F: C3                 ret
  0000000140659C10: 48 8B 94 24 78 01  mov         rdx,qword ptr [rsp+0000000000000178h]
                    00 00
  0000000140659C18: 80 3A 00           cmp         byte ptr [rdx],0
  0000000140659C1B: 75 05              jne         0000000140659C22
  0000000140659C1D: 31 DB              xor         ebx,ebx
  0000000140659C1F: 90                 nop
  0000000140659C20: EB 3E              jmp         0000000140659C60
  0000000140659C22: 48 8B 8C 24 90 01  mov         rcx,qword ptr [rsp+0000000000000190h]
                    00 00
  0000000140659C2A: 48 8B BC 24 98 01  mov         rdi,qword ptr [rsp+0000000000000198h]
                    00 00
  0000000140659C32: 48 8B 1D 57 1F B4  mov         rbx,qword ptr [000000014D19BB90h]
                    0C
  0000000140659C39: 48 8D 05 A0 9E 65  lea         rax,[0000000140CB3AE0h]
                    00
  0000000140659C40: E8 5B 3A 9B FF     call        000000014000D6A0  ; runtime.mapaccess2_faststr
  0000000140659C45: 83 F3 01           xor         ebx,1
  0000000140659C48: 48 8B 94 24 78 01  mov         rdx,qword ptr [rsp+0000000000000178h]
                    00 00
  0000000140659C50: 4C 8B 84 24 40 01  mov         r8,qword ptr [rsp+0000000000000140h]
                    00 00
  0000000140659C58: 0F 1F 84 00 00 00  nop         dword ptr [rax+rax+0000000000000000h]
                    00 00
  0000000140659C60: 84 DB              test        bl,bl
  0000000140659C62: 0F 85 33 04 00 00  jne         000000014065A09B
  0000000140659C68: 4C 8B 8C 24 60 01  mov         r9,qword ptr [rsp+0000000000000160h]
                    00 00
  0000000140659C70: 41 80 39 00        cmp         byte ptr [r9],0
  0000000140659C74: 0F 84 8A 00 00 00  je          0000000140659D04
  0000000140659C7A: 48 83 BC 24 98 01  cmp         qword ptr [rsp+0000000000000198h],3
                    00 00 03
  0000000140659C83: 75 17              jne         0000000140659C9C
  0000000140659C85: 4C 8B 94 24 90 01  mov         r10,qword ptr [rsp+0000000000000190h]
                    00 00
  0000000140659C8D: 66 41 81 3A 61 70  cmp         word ptr [r10],7061h
  0000000140659C93: 75 07              jne         0000000140659C9C
  0000000140659C95: 41 80 7A 02 6B     cmp         byte ptr [r10+2],6Bh
  0000000140659C9A: 74 68              je          0000000140659D04
  0000000140659C9C: 48 8D 05 0F 9F 08  lea         rax,[00000001406E3BB2h]
                    00
  0000000140659CA3: BB 1B 00 00 00     mov         ebx,1Bh
  0000000140659CA8: 31 C9              xor         ecx,ecx
  0000000140659CAA: 31 FF              xor         edi,edi
  0000000140659CAC: 89 FE              mov         esi,edi
  0000000140659CAE: E8 8D AF AD FF     call        0000000140134C40  ; fmt.errorf
  0000000140659CB3: 48 85 C0           test        rax,rax
  0000000140659CB6: 75 33              jne         0000000140659CEB
  0000000140659CB8: 90                 nop
  0000000140659CB9: B8 10 00 00 00     mov         eax,10h
  0000000140659CBE: 48 8D 1D E3 56 6D  lea         rbx,[0000000140D2F3A8h]
                    00
  0000000140659CC5: B9 01 00 00 00     mov         ecx,1
  0000000140659CCA: E8 91 8C 9C FF     call        0000000140022960  ; runtime.mallocgcSmallScanNoHeaderSC2
  0000000140659CCF: 48 C7 40 08 1B 00  mov         qword ptr [rax+8],1Bh
                    00 00
  0000000140659CD7: 48 8D 15 D4 9E 08  lea         rdx,[00000001406E3BB2h]
                    00
  0000000140659CDE: 48 89 10           mov         qword ptr [rax],rdx
  0000000140659CE1: 48 89 C3           mov         rbx,rax
  0000000140659CE4: 48 8D 05 3D 29 78  lea         rax,[0000000140DDC628h]
                    00
  0000000140659CEB: 48 89 84 24 48 01  mov         qword ptr [rsp+0000000000000148h],rax
                    00 00
  0000000140659CF3: 48 89 9C 24 50 01  mov         qword ptr [rsp+0000000000000150h],rbx
                    00 00
  0000000140659CFB: 48 81 C4 78 05 00  add         rsp,578h
                    00
  0000000140659D02: 5D                 pop         rbp
  0000000140659D03: C3                 ret
  0000000140659D04: 48 8B 94 24 28 01  mov         rdx,qword ptr [rsp+0000000000000128h]
                    00 00
  0000000140659D0C: 48 89 94 24 D8 02  mov         qword ptr [rsp+00000000000002D8h],rdx
                    00 00
  0000000140659D14: 48 8B 94 24 88 01  mov         rdx,qword ptr [rsp+0000000000000188h]
                    00 00
  0000000140659D1C: 48 89 94 24 D0 02  mov         qword ptr [rsp+00000000000002D0h],rdx
                    00 00
  0000000140659D24: 48 C7 84 24 E8 02  mov         qword ptr [rsp+00000000000002E8h],6
                    00 00 06 00 00 00
  0000000140659D30: 48 8D 15 61 4F 07  lea         rdx,[00000001406CEC98h]
                    00
  0000000140659D37: 48 89 94 24 E0 02  mov         qword ptr [rsp+00000000000002E0h],rdx
                    00 00
  0000000140659D3F: 48 8D 84 24 D0 02  lea         rax,[rsp+00000000000002D0h]
                    00 00
  0000000140659D47: BB 02 00 00 00     mov         ebx,2
  0000000140659D4C: 89 D9              mov         ecx,ebx
  0000000140659D4E: E8 AD 9E B1 FF     call        0000000140173C00  ; path/filepath.join
  0000000140659D53: E8 A8 3D A9 FF     call        00000001400EDB00  ; os.Stat
  0000000140659D58: 0F 1F 84 00 00 00  nop         dword ptr [rax+rax+0000000000000000h]
                    00 00
  0000000140659D60: 48 85 C9           test        rcx,rcx
  0000000140659D63: 0F 84 91 00 00 00  je          0000000140659DFA
  0000000140659D69: 44 0F 11 BC 24 C0  movups      xmmword ptr [rsp+00000000000002C0h],xmm15
                    02 00 00
  0000000140659D72: 74 04              je          0000000140659D78
  0000000140659D74: 48 8B 49 08        mov         rcx,qword ptr [rcx+8]
  0000000140659D78: 48 89 8C 24 C0 02  mov         qword ptr [rsp+00000000000002C0h],rcx
                    00 00
  0000000140659D80: 48 89 BC 24 C8 02  mov         qword ptr [rsp+00000000000002C8h],rdi
                    00 00
  0000000140659D88: 48 8D 05 83 81 09  lea         rax,[00000001406F1F12h]
                    00
  0000000140659D8F: BB 28 00 00 00     mov         ebx,28h
  0000000140659D94: 48 8D 8C 24 C0 02  lea         rcx,[rsp+00000000000002C0h]
                    00 00
  0000000140659D9C: BF 01 00 00 00     mov         edi,1
  0000000140659DA1: 89 FE              mov         esi,edi
  0000000140659DA3: E8 98 AE AD FF     call        0000000140134C40  ; fmt.errorf
  0000000140659DA8: 48 85 C0           test        rax,rax
  0000000140659DAB: 75 34              jne         0000000140659DE1
  0000000140659DAD: 90                 nop
  0000000140659DAE: B8 10 00 00 00     mov         eax,10h
  0000000140659DB3: 48 8D 1D EE 55 6D  lea         rbx,[0000000140D2F3A8h]
                    00
  0000000140659DBA: B9 01 00 00 00     mov         ecx,1
  0000000140659DBF: 90                 nop
  0000000140659DC0: E8 9B 8B 9C FF     call        0000000140022960  ; runtime.mallocgcSmallScanNoHeaderSC2
  0000000140659DC5: 48 C7 40 08 28 00  mov         qword ptr [rax+8],28h
                    00 00
  0000000140659DCD: 48 8D 15 3E 81 09  lea         rdx,[00000001406F1F12h]
                    00
  0000000140659DD4: 48 89 10           mov         qword ptr [rax],rdx
  0000000140659DD7: 48 89 C3           mov         rbx,rax
  0000000140659DDA: 48 8D 05 47 28 78  lea         rax,[0000000140DDC628h]
                    00
  0000000140659DE1: 48 89 84 24 48 01  mov         qword ptr [rsp+0000000000000148h],rax
                    00 00
  0000000140659DE9: 48 89 9C 24 50 01  mov         qword ptr [rsp+0000000000000150h],rbx
                    00 00
  0000000140659DF1: 48 81 C4 78 05 00  add         rsp,578h
                    00
  0000000140659DF8: 5D                 pop         rbp
  0000000140659DF9: C3                 ret
  0000000140659DFA: 48 8B 84 24 88 01  mov         rax,qword ptr [rsp+0000000000000188h]
                    00 00
  0000000140659E02: 48 8B 9C 24 28 01  mov         rbx,qword ptr [rsp+0000000000000128h]
                    00 00
  0000000140659E0A: E8 91 03 DB FF     call        000000014040A1A0  ; app/internal/project.Open
  0000000140659E0F: 48 85 DB           test        rbx,rbx
  0000000140659E12: 0F 85 64 02 00 00  jne         000000014065A07C
  0000000140659E18: 48 8D 15 01 52 00  lea         rdx,[000000014065F020h]
                    00
  0000000140659E1F: 48 89 94 24 A8 02  mov         qword ptr [rsp+00000000000002A8h],rdx
                    00 00
  0000000140659E27: 48 89 84 24 B0 02  mov         qword ptr [rsp+00000000000002B0h],rax
                    00 00
  0000000140659E2F: 48 8D 94 24 48 01  lea         rdx,[rsp+0000000000000148h]
                    00 00
  0000000140659E37: 48 89 94 24 B8 02  mov         qword ptr [rsp+00000000000002B8h],rdx
                    00 00
  0000000140659E3F: 48 8D 94 24 A8 02  lea         rdx,[rsp+00000000000002A8h]
                    00 00
  0000000140659E47: 48 89 94 24 70 05  mov         qword ptr [rsp+0000000000000570h],rdx
                    00 00
  0000000140659E4F: C6 84 24 1F 01 00  mov         byte ptr [rsp+000000000000011Fh],1
                    00 01
  0000000140659E57: 90                 nop
  0000000140659E58: 48 8B 94 24 30 01  mov         rdx,qword ptr [rsp+0000000000000130h]
                    00 00
  0000000140659E60: 48 89 50 48        mov         qword ptr [rax+48h],rdx
  0000000140659E64: 83 3D 95 BC B8 0C  cmp         dword ptr [000000014D1E5B00h],0
                    00
  0000000140659E6B: 75 0A              jne         0000000140659E77
  0000000140659E6D: 4C 8B 94 24 98 02  mov         r10,qword ptr [rsp+0000000000000298h]
                    00 00
  0000000140659E75: EB 1D              jmp         0000000140659E94
  0000000140659E77: 4C 8B 48 50        mov         r9,qword ptr [rax+50h]
  0000000140659E7B: 0F 1F 44 00 00     nop         dword ptr [rax+rax]
  0000000140659E80: E8 FB 43 A3 FF     call        000000014008E280  ; runtime.gcWriteBarrier2
  0000000140659E85: 4C 8B 94 24 98 02  mov         r10,qword ptr [rsp+0000000000000298h]
                    00 00
  0000000140659E8D: 4D 89 13           mov         qword ptr [r11],r10
  0000000140659E90: 4D 89 4B 08        mov         qword ptr [r11+8],r9
  0000000140659E94: 4C 89 50 50        mov         qword ptr [rax+50h],r10
  0000000140659E98: 48 8D 94 24 68 04  lea         rdx,[rsp+0000000000000468h]
                    00 00
  0000000140659EA0: 44 0F 11 3A        movups      xmmword ptr [rdx],xmm15
  0000000140659EA4: 44 0F 11 7A 10     movups      xmmword ptr [rdx+10h],xmm15
  0000000140659EA9: 44 0F 11 7A 20     movups      xmmword ptr [rdx+20h],xmm15
  0000000140659EAE: 44 0F 11 7A 30     movups      xmmword ptr [rdx+30h],xmm15
  0000000140659EB3: 44 0F 11 7A 40     movups      xmmword ptr [rdx+40h],xmm15
  0000000140659EB8: 44 0F 11 7A 48     movups      xmmword ptr [rdx+48h],xmm15
  0000000140659EBD: 4C 8B 8C 24 78 01  mov         r9,qword ptr [rsp+0000000000000178h]
                    00 00
  0000000140659EC5: 45 0F B6 09        movzx       r9d,byte ptr [r9]
  0000000140659EC9: 44 88 8C 24 A0 04  mov         byte ptr [rsp+00000000000004A0h],r9b
                    00 00
  0000000140659ED1: 4C 8B 8C 24 68 01  mov         r9,qword ptr [rsp+0000000000000168h]
                    00 00
  0000000140659ED9: 45 0F B6 09        movzx       r9d,byte ptr [r9]
  0000000140659EDD: 44 88 8C 24 A1 04  mov         byte ptr [rsp+00000000000004A1h],r9b
                    00 00
  0000000140659EE5: 4C 8B 8C 24 40 01  mov         r9,qword ptr [rsp+0000000000000140h]
                    00 00
  0000000140659EED: 4D 8B 11           mov         r10,qword ptr [r9]
  0000000140659EF0: 4D 8B 49 08        mov         r9,qword ptr [r9+8]
  0000000140659EF4: 4C 89 94 24 A8 04  mov         qword ptr [rsp+00000000000004A8h],r10
                    00 00
  0000000140659EFC: 4C 89 8C 24 B0 04  mov         qword ptr [rsp+00000000000004B0h],r9
                    00 00
  0000000140659F04: 4C 8B 8C 24 60 01  mov         r9,qword ptr [rsp+0000000000000160h]
                    00 00
  0000000140659F0C: 45 0F B6 09        movzx       r9d,byte ptr [r9]
  0000000140659F10: 44 88 8C 24 B8 04  mov         byte ptr [rsp+00000000000004B8h],r9b
                    00 00
  0000000140659F18: 48 8B 9C 24 90 01  mov         rbx,qword ptr [rsp+0000000000000190h]
                    00 00
  0000000140659F20: 48 8B 8C 24 98 01  mov         rcx,qword ptr [rsp+0000000000000198h]
                    00 00
  0000000140659F28: 48 8B BC 24 A0 01  mov         rdi,qword ptr [rsp+00000000000001A0h]
                    00 00
  0000000140659F30: 48 8B B4 24 A8 01  mov         rsi,qword ptr [rsp+00000000000001A8h]
                    00 00
  0000000140659F38: 4C 8B 84 24 B0 01  mov         r8,qword ptr [rsp+00000000000001B0h]
                    00 00
  0000000140659F40: 49 89 E1           mov         r9,rsp
  0000000140659F43: 44 0F 10 32        movups      xmm14,xmmword ptr [rdx]
  0000000140659F47: 45 0F 11 31        movups      xmmword ptr [r9],xmm14
  0000000140659F4B: 44 0F 10 72 10     movups      xmm14,xmmword ptr [rdx+10h]
  0000000140659F50: 45 0F 11 71 10     movups      xmmword ptr [r9+10h],xmm14
  0000000140659F55: 44 0F 10 72 20     movups      xmm14,xmmword ptr [rdx+20h]
  0000000140659F5A: 45 0F 11 71 20     movups      xmmword ptr [r9+20h],xmm14
  0000000140659F5F: 44 0F 10 72 30     movups      xmm14,xmmword ptr [rdx+30h]
  0000000140659F64: 45 0F 11 71 30     movups      xmmword ptr [r9+30h],xmm14
  0000000140659F69: 44 0F 10 72 40     movups      xmm14,xmmword ptr [rdx+40h]
  0000000140659F6E: 45 0F 11 71 40     movups      xmmword ptr [r9+40h],xmm14
  0000000140659F73: 44 0F 10 72 48     movups      xmm14,xmmword ptr [rdx+48h]
  0000000140659F78: 45 0F 11 71 48     movups      xmmword ptr [r9+48h],xmm14
  0000000140659F7D: 0F 1F 00           nop         dword ptr [rax]
  0000000140659F80: E8 9B 39 DB FF     call        000000014040D920  ; app/internal/project.(*Project).Release
  0000000140659F85: 48 85 C9           test        rcx,rcx
  0000000140659F88: 74 3E              je          0000000140659FC8
  0000000140659F8A: 48 89 8C 24 48 01  mov         qword ptr [rsp+0000000000000148h],rcx
                    00 00
  0000000140659F92: 48 89 BC 24 50 01  mov         qword ptr [rsp+0000000000000150h],rdi
                    00 00
  0000000140659F9A: C6 84 24 1F 01 00  mov         byte ptr [rsp+000000000000011Fh],0
                    00 00
  0000000140659FA2: 48 8B 94 24 70 05  mov         rdx,qword ptr [rsp+0000000000000570h]
                    00 00
  0000000140659FAA: 48 8B 02           mov         rax,qword ptr [rdx]
  0000000140659FAD: FF D0              call        rax
  0000000140659FAF: 48 8B 84 24 48 01  mov         rax,qword ptr [rsp+0000000000000148h]
                    00 00
  0000000140659FB7: 48 8B 9C 24 50 01  mov         rbx,qword ptr [rsp+0000000000000150h]
                    00 00
  0000000140659FBF: 48 81 C4 78 05 00  add         rsp,578h
                    00
  0000000140659FC6: 5D                 pop         rbp
  0000000140659FC7: C3                 ret
  0000000140659FC8: E8 B3 E1 D9 FF     call        00000001403F8180  ; app/internal/project.DisplayPath
  0000000140659FCD: 48 8D 8C 24 38 04  lea         rcx,[rsp+0000000000000438h]
                    00 00
  0000000140659FD5: 44 0F 11 39        movups      xmmword ptr [rcx],xmm15
  0000000140659FD9: 44 0F 11 79 10     movups      xmmword ptr [rcx+10h],xmm15
  0000000140659FDE: 48 8D 0D C3 53 6B  lea         rcx,[0000000140D0F3A8h]
                    00
  0000000140659FE5: 48 89 8C 24 38 04  mov         qword ptr [rsp+0000000000000438h],rcx
                    00 00
  0000000140659FED: 48 8D 0D EC 5E 0B  lea         rcx,[000000014070FEE0h]
                    00
  0000000140659FF4: 48 89 8C 24 40 04  mov         qword ptr [rsp+0000000000000440h],rcx
                    00 00
  0000000140659FFC: 0F 1F 40 00        nop         dword ptr [rax]
  000000014065A000: E8 BB A9 A2 FF     call        00000001400849C0  ; runtime.convTstring
  000000014065A005: 48 8D 0D 9C 53 6B  lea         rcx,[0000000140D0F3A8h]
                    00
  000000014065A00C: 48 89 8C 24 48 04  mov         qword ptr [rsp+0000000000000448h],rcx
                    00 00
  000000014065A014: 48 89 84 24 50 04  mov         qword ptr [rsp+0000000000000450h],rax
                    00 00
  000000014065A01C: 48 8B 84 24 30 01  mov         rax,qword ptr [rsp+0000000000000130h]
                    00 00
  000000014065A024: 48 8B 9C 24 98 02  mov         rbx,qword ptr [rsp+0000000000000298h]
                    00 00
  000000014065A02C: 48 8D 8C 24 38 04  lea         rcx,[rsp+0000000000000438h]
                    00 00
  000000014065A034: BF 02 00 00 00     mov         edi,2
  000000014065A039: 89 FE              mov         esi,edi
  000000014065A03B: 0F 1F 44 00 00     nop         dword ptr [rax+rax]
  000000014065A040: E8 7B E0 AD FF     call        00000001401380C0  ; fmt.Fprintln
  000000014065A045: 44 0F 11 BC 24 48  movups      xmmword ptr [rsp+0000000000000148h],xmm15
                    01 00 00
  000000014065A04E: C6 84 24 1F 01 00  mov         byte ptr [rsp+000000000000011Fh],0
                    00 00
  000000014065A056: 48 8B 94 24 70 05  mov         rdx,qword ptr [rsp+0000000000000570h]
                    00 00
  000000014065A05E: 48 8B 0A           mov         rcx,qword ptr [rdx]
  000000014065A061: FF D1              call        rcx
  000000014065A063: 48 8B 9C 24 50 01  mov         rbx,qword ptr [rsp+0000000000000150h]
                    00 00
  000000014065A06B: 48 8B 84 24 48 01  mov         rax,qword ptr [rsp+0000000000000148h]
                    00 00
  000000014065A073: 48 81 C4 78 05 00  add         rsp,578h
                    00
  000000014065A07A: 5D                 pop         rbp
  000000014065A07B: C3                 ret
  000000014065A07C: 48 89 9C 24 48 01  mov         qword ptr [rsp+0000000000000148h],rbx
                    00 00
  000000014065A084: 48 89 8C 24 50 01  mov         qword ptr [rsp+0000000000000150h],rcx
                    00 00
  000000014065A08C: 48 89 D8           mov         rax,rbx
  000000014065A08F: 48 89 CB           mov         rbx,rcx
  000000014065A092: 48 81 C4 78 05 00  add         rsp,578h
                    00
  000000014065A099: 5D                 pop         rbp
  000000014065A09A: C3                 ret
  000000014065A09B: 48 8D 05 0D 81 0A  lea         rax,[00000001407021AFh]
                    00
  000000014065A0A2: BB 46 00 00 00     mov         ebx,46h
  000000014065A0A7: 31 C9              xor         ecx,ecx
  000000014065A0A9: 31 FF              xor         edi,edi
  000000014065A0AB: 89 FE              mov         esi,edi
  000000014065A0AD: E8 8E AB AD FF     call        0000000140134C40  ; fmt.errorf
  000000014065A0B2: 48 85 C0           test        rax,rax
  000000014065A0B5: 75 33              jne         000000014065A0EA
  000000014065A0B7: 90                 nop
  000000014065A0B8: B8 10 00 00 00     mov         eax,10h
  000000014065A0BD: 48 8D 1D E4 52 6D  lea         rbx,[0000000140D2F3A8h]
                    00
  000000014065A0C4: B9 01 00 00 00     mov         ecx,1
  000000014065A0C9: E8 92 88 9C FF     call        0000000140022960  ; runtime.mallocgcSmallScanNoHeaderSC2
  000000014065A0CE: 48 C7 40 08 46 00  mov         qword ptr [rax+8],46h
                    00 00
  000000014065A0D6: 48 8D 15 D2 80 0A  lea         rdx,[00000001407021AFh]
                    00
  000000014065A0DD: 48 89 10           mov         qword ptr [rax],rdx
  000000014065A0E0: 48 89 C3           mov         rbx,rax
  000000014065A0E3: 48 8D 05 3E 25 78  lea         rax,[0000000140DDC628h]
                    00
  000000014065A0EA: 48 89 84 24 48 01  mov         qword ptr [rsp+0000000000000148h],rax
                    00 00
  000000014065A0F2: 48 89 9C 24 50 01  mov         qword ptr [rsp+0000000000000150h],rbx
                    00 00
  000000014065A0FA: 48 81 C4 78 05 00  add         rsp,578h
                    00
  000000014065A101: 5D                 pop         rbp
  000000014065A102: C3                 ret
  000000014065A103: 4C 89 84 24 48 01  mov         qword ptr [rsp+0000000000000148h],r8
                    00 00
  000000014065A10B: 4C 89 8C 24 50 01  mov         qword ptr [rsp+0000000000000150h],r9
                    00 00
  000000014065A113: 4C 89 C0           mov         rax,r8
  000000014065A116: 4C 89 CB           mov         rbx,r9
  000000014065A119: 48 81 C4 78 05 00  add         rsp,578h
                    00
  000000014065A120: 5D                 pop         rbp
  000000014065A121: C3                 ret
  000000014065A122: 48 89 8C 24 48 01  mov         qword ptr [rsp+0000000000000148h],rcx
                    00 00
  000000014065A12A: 48 89 BC 24 50 01  mov         qword ptr [rsp+0000000000000150h],rdi
                    00 00
  000000014065A132: 48 89 C8           mov         rax,rcx
  000000014065A135: 48 89 FB           mov         rbx,rdi
  000000014065A138: 48 81 C4 78 05 00  add         rsp,578h
                    00
  000000014065A13F: 5D                 pop         rbp
  000000014065A140: C3                 ret
  000000014065A141: 48 89 84 24 48 01  mov         qword ptr [rsp+0000000000000148h],rax
                    00 00
  000000014065A149: 48 89 9C 24 50 01  mov         qword ptr [rsp+0000000000000150h],rbx
                    00 00
  000000014065A151: 48 81 C4 78 05 00  add         rsp,578h
                    00
  000000014065A158: 5D                 pop         rbp
  000000014065A159: C3                 ret
  000000014065A15A: 48 89 84 24 48 01  mov         qword ptr [rsp+0000000000000148h],rax
                    00 00
  000000014065A162: 48 89 9C 24 50 01  mov         qword ptr [rsp+0000000000000150h],rbx
                    00 00
  000000014065A16A: 48 81 C4 78 05 00  add         rsp,578h
                    00
  000000014065A171: 5D                 pop         rbp
  000000014065A172: C3                 ret
  000000014065A173: E8 28 46 9F FF     call        000000014004E7A0  ; runtime.deferreturn
  000000014065A178: 48 8B 84 24 48 01  mov         rax,qword ptr [rsp+0000000000000148h]
                    00 00
  000000014065A180: 48 8B 9C 24 50 01  mov         rbx,qword ptr [rsp+0000000000000150h]
                    00 00
  000000014065A188: 48 81 C4 78 05 00  add         rsp,578h
                    00
  000000014065A18F: 5D                 pop         rbp
  000000014065A190: C3                 ret
  000000014065A191: 48 89 44 24 08     mov         qword ptr [rsp+8],rax
  000000014065A196: 48 89 5C 24 10     mov         qword ptr [rsp+10h],rbx
  000000014065A19B: 48 89 4C 24 18     mov         qword ptr [rsp+18h],rcx
  000000014065A1A0: 48 89 7C 24 20     mov         qword ptr [rsp+20h],rdi
  000000014065A1A5: 48 89 74 24 28     mov         qword ptr [rsp+28h],rsi
  000000014065A1AA: 4C 89 44 24 30     mov         qword ptr [rsp+30h],r8
  000000014065A1AF: 4C 89 4C 24 38     mov         qword ptr [rsp+38h],r9
  000000014065A1B4: E8 27 26 A3 FF     call        000000014008C7E0  ; runtime.morestack_noctxt
  000000014065A1B9: 48 8B 44 24 08     mov         rax,qword ptr [rsp+8]
  000000014065A1BE: 48 8B 5C 24 10     mov         rbx,qword ptr [rsp+10h]
  000000014065A1C3: 48 8B 4C 24 18     mov         rcx,qword ptr [rsp+18h]
  000000014065A1C8: 48 8B 7C 24 20     mov         rdi,qword ptr [rsp+20h]
  000000014065A1CD: 48 8B 74 24 28     mov         rsi,qword ptr [rsp+28h]
  000000014065A1D2: 4C 8B 44 24 30     mov         r8,qword ptr [rsp+30h]
  000000014065A1D7: 4C 8B 4C 24 38     mov         r9,qword ptr [rsp+38h]
  000000014065A1DC: 0F 1F 40 00        nop         dword ptr [rax]
  000000014065A1E0: E9 FB EF FF FF     jmp         00000001406591E0
  000000014065A1E5: CC                 int         3
  000000014065A1E6: CC                 int         3
  000000014065A1E7: CC                 int         3
  000000014065A1E8: CC                 int         3
  000000014065A1E9: CC                 int         3
  000000014065A1EA: CC                 int         3
  000000014065A1EB: CC                 int         3
  000000014065A1EC: CC                 int         3
  000000014065A1ED: CC                 int         3
  000000014065A1EE: CC                 int         3
  000000014065A1EF: CC                 int         3
  000000014065A1F0: CC                 int         3
  000000014065A1F1: CC                 int         3
  000000014065A1F2: CC                 int         3
  000000014065A1F3: CC                 int         3
  000000014065A1F4: CC                 int         3
  000000014065A1F5: CC                 int         3
  000000014065A1F6: CC                 int         3
  000000014065A1F7: CC                 int         3
  000000014065A1F8: CC                 int         3
  000000014065A1F9: CC                 int         3
  000000014065A1FA: CC                 int         3
  000000014065A1FB: CC                 int         3
  000000014065A1FC: CC                 int         3
  000000014065A1FD: CC                 int         3
  000000014065A1FE: CC                 int         3
  000000014065A1FF: CC                 int         3
