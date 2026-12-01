; app/internal/project.(*Project).prepareAndroidSDK
; CLI 2.0.3 SHA256 cf4d9f03d9f3959505b87d7be2f3f3f39c97e6a7848a538368e8f9c6b0d098ad
  00000001403E5200: 4C 8D A4 24 C0 FE  lea         r12,[rsp+FFFFFFFFFFFFFEC0h]
                    FF FF
  00000001403E5208: 4D 3B 66 10        cmp         r12,qword ptr [r14+10h]
  00000001403E520C: 0F 86 C5 04 00 00  jbe         00000001403E56D7
  00000001403E5212: 55                 push        rbp
  00000001403E5213: 48 89 E5           mov         rbp,rsp
  00000001403E5216: 48 81 EC B8 01 00  sub         rsp,1B8h
                    00
  00000001403E521D: 48 89 84 24 C8 01  mov         qword ptr [rsp+00000000000001C8h],rax
                    00 00
  00000001403E5225: 48 8D 05 71 C8 2E  lea         rax,[00000001406D1A9Dh]
                    00
  00000001403E522C: BB 0A 00 00 00     mov         ebx,0Ah
  00000001403E5231: E8 CA FC CF FF     call        00000001400E4F00  ; os.Getenv
  00000001403E5236: 48 85 DB           test        rbx,rbx
  00000001403E5239: 0F 84 42 02 00 00  je          00000001403E5481
  00000001403E523F: 48 89 5C 24 50     mov         qword ptr [rsp+50h],rbx
  00000001403E5244: 48 89 84 24 88 00  mov         qword ptr [rsp+0000000000000088h],rax
                    00 00
  00000001403E524C: 48 8D 84 24 68 01  lea         rax,[rsp+0000000000000168h]
                    00 00
  00000001403E5254: 44 0F 11 38        movups      xmmword ptr [rax],xmm15
  00000001403E5258: 44 0F 11 78 10     movups      xmmword ptr [rax+10h],xmm15
  00000001403E525D: 48 8B 94 24 C8 01  mov         rdx,qword ptr [rsp+00000000000001C8h]
                    00 00
  00000001403E5265: 48 8B 72 28        mov         rsi,qword ptr [rdx+28h]
  00000001403E5269: 48 8B 52 20        mov         rdx,qword ptr [rdx+20h]
  00000001403E526D: 48 89 B4 24 70 01  mov         qword ptr [rsp+0000000000000170h],rsi
                    00 00
  00000001403E5275: 48 89 94 24 68 01  mov         qword ptr [rsp+0000000000000168h],rdx
                    00 00
  00000001403E527D: 48 C7 84 24 80 01  mov         qword ptr [rsp+0000000000000180h],6
                    00 00 06 00 00 00
  00000001403E5289: 48 8D 15 A0 9B 2E  lea         rdx,[00000001406CEE30h]
                    00
  00000001403E5290: 48 89 94 24 78 01  mov         qword ptr [rsp+0000000000000178h],rdx
                    00 00
  00000001403E5298: BB 02 00 00 00     mov         ebx,2
  00000001403E529D: 89 D9              mov         ecx,ebx
  00000001403E529F: 90                 nop
  00000001403E52A0: E8 5B E9 D8 FF     call        0000000140173C00  ; path/filepath.join
  00000001403E52A5: 48 8D 15 74 A0 02  lea         rdx,[000000014040F320h]
                    00
  00000001403E52AC: 48 89 94 24 88 01  mov         qword ptr [rsp+0000000000000188h],rdx
                    00 00
  00000001403E52B4: 48 8B 54 24 50     mov         rdx,qword ptr [rsp+50h]
  00000001403E52B9: 48 89 94 24 98 01  mov         qword ptr [rsp+0000000000000198h],rdx
                    00 00
  00000001403E52C1: 48 8B B4 24 88 00  mov         rsi,qword ptr [rsp+0000000000000088h]
                    00 00
  00000001403E52C9: 48 89 B4 24 90 01  mov         qword ptr [rsp+0000000000000190h],rsi
                    00 00
  00000001403E52D1: 48 89 9C 24 A8 01  mov         qword ptr [rsp+00000000000001A8h],rbx
                    00 00
  00000001403E52D9: 48 89 84 24 A0 01  mov         qword ptr [rsp+00000000000001A0h],rax
                    00 00
  00000001403E52E1: 48 89 F0           mov         rax,rsi
  00000001403E52E4: 48 89 D3           mov         rbx,rdx
  00000001403E52E7: 48 8D 8C 24 88 01  lea         rcx,[rsp+0000000000000188h]
                    00 00
  00000001403E52EF: E8 2C E3 D8 FF     call        0000000140173620  ; path/filepath.Walk
  00000001403E52F4: 48 85 C0           test        rax,rax
  00000001403E52F7: 0F 85 7B 01 00 00  jne         00000001403E5478
  00000001403E52FD: 90                 nop
  00000001403E52FE: 48 8B 84 24 88 00  mov         rax,qword ptr [rsp+0000000000000088h]
                    00 00
  00000001403E5306: 48 8B 5C 24 50     mov         rbx,qword ptr [rsp+50h]
  00000001403E530B: E8 B0 CD CE FF     call        00000001400D20C0  ; internal/filepathlite.Dir
  00000001403E5310: 48 89 84 24 80 00  mov         qword ptr [rsp+0000000000000080h],rax
                    00 00
  00000001403E5318: 48 89 5C 24 48     mov         qword ptr [rsp+48h],rbx
  00000001403E531D: 48 89 9C 24 50 01  mov         qword ptr [rsp+0000000000000150h],rbx
                    00 00
  00000001403E5325: 48 89 84 24 48 01  mov         qword ptr [rsp+0000000000000148h],rax
                    00 00
  00000001403E532D: 48 C7 84 24 60 01  mov         qword ptr [rsp+0000000000000160h],7
                    00 00 07 00 00 00
  00000001403E5339: 48 8D 0D E6 A4 2E  lea         rcx,[00000001406CF826h]
                    00
  00000001403E5340: 48 89 8C 24 58 01  mov         qword ptr [rsp+0000000000000158h],rcx
                    00 00
  00000001403E5348: 48 8D 84 24 48 01  lea         rax,[rsp+0000000000000148h]
                    00 00
  00000001403E5350: BB 02 00 00 00     mov         ebx,2
  00000001403E5355: 89 D9              mov         ecx,ebx
  00000001403E5357: E8 A4 E8 D8 FF     call        0000000140173C00  ; path/filepath.join
  00000001403E535C: 48 89 44 24 78     mov         qword ptr [rsp+78h],rax
  00000001403E5361: 48 89 5C 24 40     mov         qword ptr [rsp+40h],rbx
  00000001403E5366: 48 8D 84 24 28 01  lea         rax,[rsp+0000000000000128h]
                    00 00
  00000001403E536E: 44 0F 11 38        movups      xmmword ptr [rax],xmm15
  00000001403E5372: 44 0F 11 78 10     movups      xmmword ptr [rax+10h],xmm15
  00000001403E5377: 48 8B 8C 24 C8 01  mov         rcx,qword ptr [rsp+00000000000001C8h]
                    00 00
  00000001403E537F: 48 8B 51 28        mov         rdx,qword ptr [rcx+28h]
  00000001403E5383: 48 8B 49 20        mov         rcx,qword ptr [rcx+20h]
  00000001403E5387: 48 89 94 24 30 01  mov         qword ptr [rsp+0000000000000130h],rdx
                    00 00
  00000001403E538F: 48 89 8C 24 28 01  mov         qword ptr [rsp+0000000000000128h],rcx
                    00 00
  00000001403E5397: 48 C7 84 24 40 01  mov         qword ptr [rsp+0000000000000140h],7
                    00 00 07 00 00 00
  00000001403E53A3: 48 8D 0D 7C A4 2E  lea         rcx,[00000001406CF826h]
                    00
  00000001403E53AA: 48 89 8C 24 38 01  mov         qword ptr [rsp+0000000000000138h],rcx
                    00 00
  00000001403E53B2: BB 02 00 00 00     mov         ebx,2
  00000001403E53B7: 89 D9              mov         ecx,ebx
  00000001403E53B9: E8 42 E8 D8 FF     call        0000000140173C00  ; path/filepath.join
  00000001403E53BE: 48 8D 0D 5B 9F 02  lea         rcx,[000000014040F320h]
                    00
  00000001403E53C5: 48 89 8C 24 88 01  mov         qword ptr [rsp+0000000000000188h],rcx
                    00 00
  00000001403E53CD: 48 8B 4C 24 40     mov         rcx,qword ptr [rsp+40h]
  00000001403E53D2: 48 89 8C 24 98 01  mov         qword ptr [rsp+0000000000000198h],rcx
                    00 00
  00000001403E53DA: 48 8B 54 24 78     mov         rdx,qword ptr [rsp+78h]
  00000001403E53DF: 48 89 94 24 90 01  mov         qword ptr [rsp+0000000000000190h],rdx
                    00 00
  00000001403E53E7: 48 89 9C 24 A8 01  mov         qword ptr [rsp+00000000000001A8h],rbx
                    00 00
  00000001403E53EF: 48 89 84 24 A0 01  mov         qword ptr [rsp+00000000000001A0h],rax
                    00 00
  00000001403E53F7: 48 89 D0           mov         rax,rdx
  00000001403E53FA: 48 89 CB           mov         rbx,rcx
  00000001403E53FD: 48 8D 8C 24 88 01  lea         rcx,[rsp+0000000000000188h]
                    00 00
  00000001403E5405: E8 16 E2 D8 FF     call        0000000140173620  ; path/filepath.Walk
  00000001403E540A: 48 85 C0           test        rax,rax
  00000001403E540D: 75 60              jne         00000001403E546F
  00000001403E540F: 48 C7 84 24 00 01  mov         qword ptr [rsp+0000000000000100h],0Ah
                    00 00 0A 00 00 00
  00000001403E541B: 48 8D 15 85 C6 2E  lea         rdx,[00000001406D1AA7h]
                    00
  00000001403E5422: 48 89 94 24 F8 00  mov         qword ptr [rsp+00000000000000F8h],rdx
                    00 00
  00000001403E542A: 48 C7 84 24 10 01  mov         qword ptr [rsp+0000000000000110h],6
                    00 00 06 00 00 00
  00000001403E5436: 48 8D 15 05 9A 2E  lea         rdx,[00000001406CEE42h]
                    00
  00000001403E543D: 48 89 94 24 08 01  mov         qword ptr [rsp+0000000000000108h],rdx
                    00 00
  00000001403E5445: 48 C7 84 24 20 01  mov         qword ptr [rsp+0000000000000120h],0Ah
                    00 00 0A 00 00 00
  00000001403E5451: 48 8D 15 59 C6 2E  lea         rdx,[00000001406D1AB1h]
                    00
  00000001403E5458: 48 89 94 24 18 01  mov         qword ptr [rsp+0000000000000118h],rdx
                    00 00
  00000001403E5460: 48 8D 94 24 F8 00  lea         rdx,[rsp+00000000000000F8h]
                    00 00
  00000001403E5468: 31 C0              xor         eax,eax
  00000001403E546A: E9 71 01 00 00     jmp         00000001403E55E0
  00000001403E546F: 48 81 C4 B8 01 00  add         rsp,1B8h
                    00
  00000001403E5476: 5D                 pop         rbp
  00000001403E5477: C3                 ret
  00000001403E5478: 48 81 C4 B8 01 00  add         rsp,1B8h
                    00
  00000001403E547F: 5D                 pop         rbp
  00000001403E5480: C3                 ret
  00000001403E5481: 48 8B 05 B8 A6 D9  mov         rax,qword ptr [000000014D17FB40h]
                    0C
  00000001403E5488: 48 8B 1D B9 A6 D9  mov         rbx,qword ptr [000000014D17FB48h]
                    0C
  00000001403E548F: 48 8B 0D BA A6 D9  mov         rcx,qword ptr [000000014D17FB50h]
                    0C
  00000001403E5496: 48 8B 94 24 C8 01  mov         rdx,qword ptr [rsp+00000000000001C8h]
                    00 00
  00000001403E549E: 48 8B 7A 20        mov         rdi,qword ptr [rdx+20h]
  00000001403E54A2: 48 8B 72 28        mov         rsi,qword ptr [rdx+28h]
  00000001403E54A6: E8 F5 22 00 00     call        00000001403E77A0  ; app/internal/project.unzipEmbeddedZip
  00000001403E54AB: 48 85 C0           test        rax,rax
  00000001403E54AE: 74 09              je          00000001403E54B9
  00000001403E54B0: 48 81 C4 B8 01 00  add         rsp,1B8h
                    00
  00000001403E54B7: 5D                 pop         rbp
  00000001403E54B8: C3                 ret
  00000001403E54B9: 48 8B 84 24 C8 01  mov         rax,qword ptr [rsp+00000000000001C8h]
                    00 00
  00000001403E54C1: E8 BA 58 02 00     call        000000014040AD80  ; app/internal/project.(*Project).prepareResourceArchive
  00000001403E54C6: 48 85 C0           test        rax,rax
  00000001403E54C9: 0F 85 F2 00 00 00  jne         00000001403E55C1
  00000001403E54CF: 48 8B 8C 24 C8 01  mov         rcx,qword ptr [rsp+00000000000001C8h]
                    00 00
  00000001403E54D7: 48 8B 01           mov         rax,qword ptr [rcx]
  00000001403E54DA: 48 8B 59 08        mov         rbx,qword ptr [rcx+8]
  00000001403E54DE: 66 90              nop
  00000001403E54E0: E8 3B 8F 02 00     call        000000014040E420  ; app/internal/project.hasWebUI
  00000001403E54E5: 84 C0              test        al,al
  00000001403E54E7: 74 1E              je          00000001403E5507
  00000001403E54E9: 48 8B 8C 24 C8 01  mov         rcx,qword ptr [rsp+00000000000001C8h]
                    00 00
  00000001403E54F1: 48 8B 41 20        mov         rax,qword ptr [rcx+20h]
  00000001403E54F5: 48 8B 59 28        mov         rbx,qword ptr [rcx+28h]
  00000001403E54F9: E8 E2 8F 02 00     call        000000014040E4E0  ; app/internal/project.prepareWebUI
  00000001403E54FE: 48 81 C4 B8 01 00  add         rsp,1B8h
                    00
  00000001403E5505: 5D                 pop         rbp
  00000001403E5506: C3                 ret
  00000001403E5507: 48 8D 84 24 98 00  lea         rax,[rsp+0000000000000098h]
                    00 00
  00000001403E550F: 44 0F 11 38        movups      xmmword ptr [rax],xmm15
  00000001403E5513: 44 0F 11 78 10     movups      xmmword ptr [rax+10h],xmm15
  00000001403E5518: 48 8B 94 24 C8 01  mov         rdx,qword ptr [rsp+00000000000001C8h]
                    00 00
  00000001403E5520: 48 8B 72 20        mov         rsi,qword ptr [rdx+20h]
  00000001403E5524: 48 8B 52 28        mov         rdx,qword ptr [rdx+28h]
  00000001403E5528: 48 89 94 24 A0 00  mov         qword ptr [rsp+00000000000000A0h],rdx
                    00 00
  00000001403E5530: 48 89 B4 24 98 00  mov         qword ptr [rsp+0000000000000098h],rsi
                    00 00
  00000001403E5538: 48 C7 84 24 B0 00  mov         qword ptr [rsp+00000000000000B0h],0Ah
                    00 00 0A 00 00 00
  00000001403E5544: 48 8D 15 66 C5 2E  lea         rdx,[00000001406D1AB1h]
                    00
  00000001403E554B: 48 89 94 24 A8 00  mov         qword ptr [rsp+00000000000000A8h],rdx
                    00 00
  00000001403E5553: BB 02 00 00 00     mov         ebx,2
  00000001403E5558: 89 D9              mov         ecx,ebx
  00000001403E555A: E8 A1 E6 D8 FF     call        0000000140173C00  ; path/filepath.join
  00000001403E555F: 48 89 44 24 68     mov         qword ptr [rsp+68h],rax
  00000001403E5564: 48 89 5C 24 30     mov         qword ptr [rsp+30h],rbx
  00000001403E5569: B8 1F 00 00 00     mov         eax,1Fh
  00000001403E556E: 48 8D 1D 53 E0 89  lea         rbx,[0000000140C835C8h]
                    00
  00000001403E5575: B9 01 00 00 00     mov         ecx,1
  00000001403E557A: E8 01 F2 C3 FF     call        0000000140024780  ; runtime.mallocgcSmallNoScanSC4
  00000001403E557F: 48 8D 15 BD 36 30  lea         rdx,[00000001406E8C43h]
                    00
  00000001403E5586: 44 0F 10 32        movups      xmm14,xmmword ptr [rdx]
  00000001403E558A: 44 0F 11 30        movups      xmmword ptr [rax],xmm14
  00000001403E558E: 44 0F 10 72 0F     movups      xmm14,xmmword ptr [rdx+0Fh]
  00000001403E5593: 44 0F 11 70 0F     movups      xmmword ptr [rax+0Fh],xmm14
  00000001403E5598: 48 8B 5C 24 30     mov         rbx,qword ptr [rsp+30h]
  00000001403E559D: 48 89 C1           mov         rcx,rax
  00000001403E55A0: BF 1F 00 00 00     mov         edi,1Fh
  00000001403E55A5: 89 FE              mov         esi,edi
  00000001403E55A7: 41 B8 A4 01 00 00  mov         r8d,1A4h
  00000001403E55AD: 48 8B 44 24 68     mov         rax,qword ptr [rsp+68h]
  00000001403E55B2: E8 69 33 D0 FF     call        00000001400E8920  ; os.WriteFile
  00000001403E55B7: 48 81 C4 B8 01 00  add         rsp,1B8h
                    00
  00000001403E55BE: 5D                 pop         rbp
  00000001403E55BF: 90                 nop
  00000001403E55C0: C3                 ret
  00000001403E55C1: 48 81 C4 B8 01 00  add         rsp,1B8h
                    00
  00000001403E55C8: 5D                 pop         rbp
  00000001403E55C9: C3                 ret
  00000001403E55CA: 48 8B 94 24 B0 01  mov         rdx,qword ptr [rsp+00000000000001B0h]
                    00 00
  00000001403E55D2: 48 83 C2 10        add         rdx,10h
  00000001403E55D6: 48 8B 44 24 60     mov         rax,qword ptr [rsp+60h]
  00000001403E55DB: 48 FF C0           inc         rax
  00000001403E55DE: 66 90              nop
  00000001403E55E0: 48 83 F8 03        cmp         rax,3
  00000001403E55E4: 0F 8D CF FE FF FF  jge         00000001403E54B9
  00000001403E55EA: 48 89 44 24 60     mov         qword ptr [rsp+60h],rax
  00000001403E55EF: 48 89 94 24 B0 01  mov         qword ptr [rsp+00000000000001B0h],rdx
                    00 00
  00000001403E55F7: 48 8B 32           mov         rsi,qword ptr [rdx]
  00000001403E55FA: 48 89 B4 24 90 00  mov         qword ptr [rsp+0000000000000090h],rsi
                    00 00
  00000001403E5602: 48 8B 52 08        mov         rdx,qword ptr [rdx+8]
  00000001403E5606: 48 89 54 24 58     mov         qword ptr [rsp+58h],rdx
  00000001403E560B: 48 8B 7C 24 48     mov         rdi,qword ptr [rsp+48h]
  00000001403E5610: 48 89 BC 24 E0 00  mov         qword ptr [rsp+00000000000000E0h],rdi
                    00 00
  00000001403E5618: 48 8B BC 24 80 00  mov         rdi,qword ptr [rsp+0000000000000080h]
                    00 00
  00000001403E5620: 48 89 BC 24 D8 00  mov         qword ptr [rsp+00000000000000D8h],rdi
                    00 00
  00000001403E5628: 48 89 94 24 F0 00  mov         qword ptr [rsp+00000000000000F0h],rdx
                    00 00
  00000001403E5630: 48 89 B4 24 E8 00  mov         qword ptr [rsp+00000000000000E8h],rsi
                    00 00
  00000001403E5638: 48 8D 84 24 D8 00  lea         rax,[rsp+00000000000000D8h]
                    00 00
  00000001403E5640: BB 02 00 00 00     mov         ebx,2
  00000001403E5645: 89 D9              mov         ecx,ebx
  00000001403E5647: E8 B4 E5 D8 FF     call        0000000140173C00  ; path/filepath.join
  00000001403E564C: 48 89 44 24 70     mov         qword ptr [rsp+70h],rax
  00000001403E5651: 48 89 5C 24 38     mov         qword ptr [rsp+38h],rbx
  00000001403E5656: 48 8D 84 24 B8 00  lea         rax,[rsp+00000000000000B8h]
                    00 00
  00000001403E565E: 44 0F 11 38        movups      xmmword ptr [rax],xmm15
  00000001403E5662: 44 0F 11 78 10     movups      xmmword ptr [rax+10h],xmm15
  00000001403E5667: 48 8B 94 24 C8 01  mov         rdx,qword ptr [rsp+00000000000001C8h]
                    00 00
  00000001403E566F: 48 8B 72 20        mov         rsi,qword ptr [rdx+20h]
  00000001403E5673: 48 8B 52 28        mov         rdx,qword ptr [rdx+28h]
  00000001403E5677: 48 89 94 24 C0 00  mov         qword ptr [rsp+00000000000000C0h],rdx
                    00 00
  00000001403E567F: 48 89 B4 24 B8 00  mov         qword ptr [rsp+00000000000000B8h],rsi
                    00 00
  00000001403E5687: 48 8B 54 24 58     mov         rdx,qword ptr [rsp+58h]
  00000001403E568C: 48 89 94 24 D0 00  mov         qword ptr [rsp+00000000000000D0h],rdx
                    00 00
  00000001403E5694: 48 8B 94 24 90 00  mov         rdx,qword ptr [rsp+0000000000000090h]
                    00 00
  00000001403E569C: 48 89 94 24 C8 00  mov         qword ptr [rsp+00000000000000C8h],rdx
                    00 00
  00000001403E56A4: BB 02 00 00 00     mov         ebx,2
  00000001403E56A9: 89 D9              mov         ecx,ebx
  00000001403E56AB: E8 50 E5 D8 FF     call        0000000140173C00  ; path/filepath.join
  00000001403E56B0: 48 89 C1           mov         rcx,rax
  00000001403E56B3: 48 89 DF           mov         rdi,rbx
  00000001403E56B6: 48 8B 44 24 70     mov         rax,qword ptr [rsp+70h]
  00000001403E56BB: 48 8B 5C 24 38     mov         rbx,qword ptr [rsp+38h]
  00000001403E56C0: E8 BB 88 01 00     call        00000001403FDF80  ; app/internal/project.copyFile
  00000001403E56C5: 48 85 C0           test        rax,rax
  00000001403E56C8: 0F 84 FC FE FF FF  je          00000001403E55CA
  00000001403E56CE: 48 81 C4 B8 01 00  add         rsp,1B8h
                    00
  00000001403E56D5: 5D                 pop         rbp
  00000001403E56D6: C3                 ret
  00000001403E56D7: 48 89 44 24 08     mov         qword ptr [rsp+8],rax
  00000001403E56DC: 0F 1F 40 00        nop         dword ptr [rax]
  00000001403E56E0: E8 FB 70 CA FF     call        000000014008C7E0  ; runtime.morestack_noctxt
  00000001403E56E5: 48 8B 44 24 08     mov         rax,qword ptr [rsp+8]
  00000001403E56EA: E9 11 FB FF FF     jmp         00000001403E5200
  00000001403E56EF: CC                 int         3
  00000001403E56F0: CC                 int         3
  00000001403E56F1: CC                 int         3
  00000001403E56F2: CC                 int         3
  00000001403E56F3: CC                 int         3
  00000001403E56F4: CC                 int         3
  00000001403E56F5: CC                 int         3
  00000001403E56F6: CC                 int         3
  00000001403E56F7: CC                 int         3
  00000001403E56F8: CC                 int         3
  00000001403E56F9: CC                 int         3
  00000001403E56FA: CC                 int         3
  00000001403E56FB: CC                 int         3
  00000001403E56FC: CC                 int         3
  00000001403E56FD: CC                 int         3
  00000001403E56FE: CC                 int         3
  00000001403E56FF: CC                 int         3
