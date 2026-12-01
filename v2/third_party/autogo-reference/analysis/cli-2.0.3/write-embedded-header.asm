; app/internal/project.writeEmbeddedHeader
; CLI 2.0.3 SHA256 cf4d9f03d9f3959505b87d7be2f3f3f39c97e6a7848a538368e8f9c6b0d098ad
  00000001403E6400: 4C 8D A4 24 A8 FE  lea         r12,[rsp+FFFFFFFFFFFFFEA8h]
                    FF FF
  00000001403E6408: 4D 3B 66 10        cmp         r12,qword ptr [r14+10h]
  00000001403E640C: 0F 86 9A 09 00 00  jbe         00000001403E6DAC
  00000001403E6412: 55                 push        rbp
  00000001403E6413: 48 89 E5           mov         rbp,rsp
  00000001403E6416: 48 81 EC D0 01 00  sub         rsp,1D0h
                    00
  00000001403E641D: 44 88 84 24 08 02  mov         byte ptr [rsp+0000000000000208h],r8b
                    00 00
  00000001403E6425: 48 89 B4 24 00 02  mov         qword ptr [rsp+0000000000000200h],rsi
                    00 00
  00000001403E642D: 48 89 9C 24 E8 01  mov         qword ptr [rsp+00000000000001E8h],rbx
                    00 00
  00000001403E6435: 48 89 84 24 E0 01  mov         qword ptr [rsp+00000000000001E0h],rax
                    00 00
  00000001403E643D: 48 89 BC 24 F8 01  mov         qword ptr [rsp+00000000000001F8h],rdi
                    00 00
  00000001403E6445: B8 28 00 00 00     mov         eax,28h
  00000001403E644A: 48 8D 1D 7F 56 98  lea         rbx,[0000000140D6BAD0h]
                    00
  00000001403E6451: B9 01 00 00 00     mov         ecx,1
  00000001403E6456: E8 C5 CF C3 FF     call        0000000140023420  ; runtime.mallocgcSmallScanNoHeaderSC5
  00000001403E645B: 48 89 84 24 B0 00  mov         qword ptr [rsp+00000000000000B0h],rax
                    00 00
  00000001403E6463: 90                 nop
  00000001403E6464: 48 8D 05 BD 8F 92  lea         rax,[0000000140D0F428h]
                    00
  00000001403E646B: BB 00 10 00 00     mov         ebx,1000h
  00000001403E6470: 89 D9              mov         ecx,ebx
  00000001403E6472: E8 49 2C CA FF     call        00000001400890C0  ; runtime.makeslice
  00000001403E6477: 48 89 84 24 80 01  mov         qword ptr [rsp+0000000000000180h],rax
                    00 00
  00000001403E647F: B8 40 00 00 00     mov         eax,40h
  00000001403E6484: 48 8D 1D 05 C6 99  lea         rbx,[0000000140D82A90h]
                    00
  00000001403E648B: B9 01 00 00 00     mov         ecx,1
  00000001403E6490: E8 AB D3 C3 FF     call        0000000140023840  ; runtime.mallocgcSmallScanNoHeaderSC6
  00000001403E6495: 48 C7 40 18 00 10  mov         qword ptr [rax+18h],1000h
                    00 00
  00000001403E649D: 48 C7 40 20 00 10  mov         qword ptr [rax+20h],1000h
                    00 00
  00000001403E64A5: 83 3D 54 F6 DF 0C  cmp         dword ptr [000000014D1E5B00h],0
                    00
  00000001403E64AC: 75 14              jne         00000001403E64C2
  00000001403E64AE: 48 8B 94 24 80 01  mov         rdx,qword ptr [rsp+0000000000000180h]
                    00 00
  00000001403E64B6: 48 8B B4 24 B0 00  mov         rsi,qword ptr [rsp+00000000000000B0h]
                    00 00
  00000001403E64BE: 66 90              nop
  00000001403E64C0: EB 1C              jmp         00000001403E64DE
  00000001403E64C2: E8 B9 7D CA FF     call        000000014008E280  ; runtime.gcWriteBarrier2
  00000001403E64C7: 48 8B 94 24 80 01  mov         rdx,qword ptr [rsp+0000000000000180h]
                    00 00
  00000001403E64CF: 49 89 13           mov         qword ptr [r11],rdx
  00000001403E64D2: 48 8B B4 24 B0 00  mov         rsi,qword ptr [rsp+00000000000000B0h]
                    00 00
  00000001403E64DA: 49 89 73 08        mov         qword ptr [r11+8],rsi
  00000001403E64DE: 48 89 84 24 98 00  mov         qword ptr [rsp+0000000000000098h],rax
                    00 00
  00000001403E64E6: 48 89 50 10        mov         qword ptr [rax+10h],rdx
  00000001403E64EA: 48 8D 15 37 65 9F  lea         rdx,[0000000140DDCA28h]
                    00
  00000001403E64F1: 48 89 50 30        mov         qword ptr [rax+30h],rdx
  00000001403E64F5: 48 89 70 38        mov         qword ptr [rax+38h],rsi
  00000001403E64F9: 48 8D 94 24 08 01  lea         rdx,[rsp+0000000000000108h]
                    00 00
  00000001403E6501: 44 0F 11 3A        movups      xmmword ptr [rdx],xmm15
  00000001403E6505: 44 0F 11 7A 10     movups      xmmword ptr [rdx+10h],xmm15
  00000001403E650A: 44 0F 11 7A 20     movups      xmmword ptr [rdx+20h],xmm15
  00000001403E650F: 44 0F 11 7A 30     movups      xmmword ptr [rdx+30h],xmm15
  00000001403E6514: 44 0F 11 7A 40     movups      xmmword ptr [rdx+40h],xmm15
  00000001403E6519: B8 18 00 00 00     mov         eax,18h
  00000001403E651E: 48 8D 1D A3 C3 96  lea         rbx,[0000000140D528C8h]
                    00
  00000001403E6525: B9 01 00 00 00     mov         ecx,1
  00000001403E652A: E8 91 C7 C3 FF     call        0000000140022CC0  ; runtime.mallocgcSmallScanNoHeaderSC3
  00000001403E652F: 48 8D 15 72 65 9F  lea         rdx,[0000000140DDCAA8h]
                    00
  00000001403E6536: 48 89 10           mov         qword ptr [rax],rdx
  00000001403E6539: 83 3D C0 F5 DF 0C  cmp         dword ptr [000000014D1E5B00h],0
                    00
  00000001403E6540: 75 0A              jne         00000001403E654C
  00000001403E6542: 48 8B 94 24 98 00  mov         rdx,qword ptr [rsp+0000000000000098h]
                    00 00
  00000001403E654A: EB 10              jmp         00000001403E655C
  00000001403E654C: E8 0F 7D CA FF     call        000000014008E260  ; runtime.gcWriteBarrier1
  00000001403E6551: 48 8B 94 24 98 00  mov         rdx,qword ptr [rsp+0000000000000098h]
                    00 00
  00000001403E6559: 49 89 13           mov         qword ptr [r11],rdx
  00000001403E655C: 48 89 50 08        mov         qword ptr [rax+8],rdx
  00000001403E6560: 48 89 84 24 08 01  mov         qword ptr [rsp+0000000000000108h],rax
                    00 00
  00000001403E6568: 48 8B 94 24 E0 01  mov         rdx,qword ptr [rsp+00000000000001E0h]
                    00 00
  00000001403E6570: 48 8B 84 24 E8 01  mov         rax,qword ptr [rsp+00000000000001E8h]
                    00 00
  00000001403E6578: EB 17              jmp         00000001403E6591
  00000001403E657A: 48 8B 94 24 80 01  mov         rdx,qword ptr [rsp+0000000000000180h]
                    00 00
  00000001403E6582: 48 83 C2 10        add         rdx,10h
  00000001403E6586: 48 8B 84 24 90 00  mov         rax,qword ptr [rsp+0000000000000090h]
                    00 00
  00000001403E658E: 48 FF C8           dec         rax
  00000001403E6591: 48 85 C0           test        rax,rax
  00000001403E6594: 0F 8E 11 01 00 00  jle         00000001403E66AB
  00000001403E659A: 48 89 84 24 90 00  mov         qword ptr [rsp+0000000000000090h],rax
                    00 00
  00000001403E65A2: 48 89 94 24 80 01  mov         qword ptr [rsp+0000000000000180h],rdx
                    00 00
  00000001403E65AA: 48 8B 1A           mov         rbx,qword ptr [rdx]
  00000001403E65AD: 48 89 9C 24 B8 00  mov         qword ptr [rsp+00000000000000B8h],rbx
                    00 00
  00000001403E65B5: 48 8B 4A 08        mov         rcx,qword ptr [rdx+8]
  00000001403E65B9: 48 89 4C 24 58     mov         qword ptr [rsp+58h],rcx
  00000001403E65BE: 48 8D 84 24 08 01  lea         rax,[rsp+0000000000000108h]
                    00 00
  00000001403E65C6: 0F B6 BC 24 08 02  movzx       edi,byte ptr [rsp+0000000000000208h]
                    00 00
  00000001403E65CE: E8 2D 08 00 00     call        00000001403E6E00  ; app/internal/project.addFileToZip
  00000001403E65D3: 48 85 C0           test        rax,rax
  00000001403E65D6: 74 A2              je          00000001403E657A
  00000001403E65D8: 48 89 44 24 70     mov         qword ptr [rsp+70h],rax
  00000001403E65DD: 48 89 9C 24 D0 00  mov         qword ptr [rsp+00000000000000D0h],rbx
                    00 00
  00000001403E65E5: 48 8D 8C 24 E8 00  lea         rcx,[rsp+00000000000000E8h]
                    00 00
  00000001403E65ED: 44 0F 11 39        movups      xmmword ptr [rcx],xmm15
  00000001403E65F1: 44 0F 11 79 10     movups      xmmword ptr [rcx+10h],xmm15
  00000001403E65F6: 48 8B 84 24 B8 00  mov         rax,qword ptr [rsp+00000000000000B8h]
                    00 00
  00000001403E65FE: 48 8B 5C 24 58     mov         rbx,qword ptr [rsp+58h]
  00000001403E6603: E8 B8 E3 C9 FF     call        00000001400849C0  ; runtime.convTstring
  00000001403E6608: 48 8D 0D 99 8D 92  lea         rcx,[0000000140D0F3A8h]
                    00
  00000001403E660F: 48 89 8C 24 E8 00  mov         qword ptr [rsp+00000000000000E8h],rcx
                    00 00
  00000001403E6617: 48 89 84 24 F0 00  mov         qword ptr [rsp+00000000000000F0h],rax
                    00 00
  00000001403E661F: 48 8B 4C 24 70     mov         rcx,qword ptr [rsp+70h]
  00000001403E6624: 48 85 C9           test        rcx,rcx
  00000001403E6627: 74 06              je          00000001403E662F
  00000001403E6629: 48 8B 41 08        mov         rax,qword ptr [rcx+8]
  00000001403E662D: EB 03              jmp         00000001403E6632
  00000001403E662F: 48 89 C8           mov         rax,rcx
  00000001403E6632: 48 89 84 24 F8 00  mov         qword ptr [rsp+00000000000000F8h],rax
                    00 00
  00000001403E663A: 48 8B 94 24 D0 00  mov         rdx,qword ptr [rsp+00000000000000D0h]
                    00 00
  00000001403E6642: 48 89 94 24 00 01  mov         qword ptr [rsp+0000000000000100h],rdx
                    00 00
  00000001403E664A: 48 8D 05 FF 4E 2F  lea         rax,[00000001406DB550h]
                    00
  00000001403E6651: BB 14 00 00 00     mov         ebx,14h
  00000001403E6656: 48 8D 8C 24 E8 00  lea         rcx,[rsp+00000000000000E8h]
                    00 00
  00000001403E665E: BF 02 00 00 00     mov         edi,2
  00000001403E6663: 89 FE              mov         esi,edi
  00000001403E6665: E8 D6 E5 D4 FF     call        0000000140134C40  ; fmt.errorf
  00000001403E666A: 48 85 C0           test        rax,rax
  00000001403E666D: 75 33              jne         00000001403E66A2
  00000001403E666F: 90                 nop
  00000001403E6670: B8 10 00 00 00     mov         eax,10h
  00000001403E6675: 48 8D 1D 2C 8D 94  lea         rbx,[0000000140D2F3A8h]
                    00
  00000001403E667C: B9 01 00 00 00     mov         ecx,1
  00000001403E6681: E8 DA C2 C3 FF     call        0000000140022960  ; runtime.mallocgcSmallScanNoHeaderSC2
  00000001403E6686: 48 C7 40 08 14 00  mov         qword ptr [rax+8],14h
                    00 00
  00000001403E668E: 48 8D 15 BB 4E 2F  lea         rdx,[00000001406DB550h]
                    00
  00000001403E6695: 48 89 10           mov         qword ptr [rax],rdx
  00000001403E6698: 48 89 C3           mov         rbx,rax
  00000001403E669B: 48 8D 05 86 5F 9F  lea         rax,[0000000140DDC628h]
                    00
  00000001403E66A2: 48 81 C4 D0 01 00  add         rsp,1D0h
                    00
  00000001403E66A9: 5D                 pop         rbp
  00000001403E66AA: C3                 ret
  00000001403E66AB: 48 8D 84 24 08 01  lea         rax,[rsp+0000000000000108h]
                    00 00
  00000001403E66B3: E8 88 94 E8 FF     call        000000014026FB40  ; archive/zip.(*Writer).Close
  00000001403E66B8: 0F 1F 84 00 00 00  nop         dword ptr [rax+rax+0000000000000000h]
                    00 00
  00000001403E66C0: 48 85 C0           test        rax,rax
  00000001403E66C3: 0F 84 81 00 00 00  je          00000001403E674A
  00000001403E66C9: 44 0F 11 BC 24 B8  movups      xmmword ptr [rsp+00000000000001B8h],xmm15
                    01 00 00
  00000001403E66D2: 74 04              je          00000001403E66D8
  00000001403E66D4: 48 8B 40 08        mov         rax,qword ptr [rax+8]
  00000001403E66D8: 48 89 84 24 B8 01  mov         qword ptr [rsp+00000000000001B8h],rax
                    00 00
  00000001403E66E0: 48 89 9C 24 C0 01  mov         qword ptr [rsp+00000000000001C0h],rbx
                    00 00
  00000001403E66E8: 48 8D 05 4A 74 2F  lea         rax,[00000001406DDB39h]
                    00
  00000001403E66EF: BB 16 00 00 00     mov         ebx,16h
  00000001403E66F4: 48 8D 8C 24 B8 01  lea         rcx,[rsp+00000000000001B8h]
                    00 00
  00000001403E66FC: BF 01 00 00 00     mov         edi,1
  00000001403E6701: 89 FE              mov         esi,edi
  00000001403E6703: E8 38 E5 D4 FF     call        0000000140134C40  ; fmt.errorf
  00000001403E6708: 48 85 C0           test        rax,rax
  00000001403E670B: 75 34              jne         00000001403E6741
  00000001403E670D: 90                 nop
  00000001403E670E: B8 10 00 00 00     mov         eax,10h
  00000001403E6713: 48 8D 1D 8E 8C 94  lea         rbx,[0000000140D2F3A8h]
                    00
  00000001403E671A: B9 01 00 00 00     mov         ecx,1
  00000001403E671F: 90                 nop
  00000001403E6720: E8 3B C2 C3 FF     call        0000000140022960  ; runtime.mallocgcSmallScanNoHeaderSC2
  00000001403E6725: 48 C7 40 08 16 00  mov         qword ptr [rax+8],16h
                    00 00
  00000001403E672D: 48 8D 15 05 74 2F  lea         rdx,[00000001406DDB39h]
                    00
  00000001403E6734: 48 89 10           mov         qword ptr [rax],rdx
  00000001403E6737: 48 89 C3           mov         rbx,rax
  00000001403E673A: 48 8D 05 E7 5E 9F  lea         rax,[0000000140DDC628h]
                    00
  00000001403E6741: 48 81 C4 D0 01 00  add         rsp,1D0h
                    00
  00000001403E6748: 5D                 pop         rbp
  00000001403E6749: C3                 ret
  00000001403E674A: 90                 nop
  00000001403E674B: 48 8B 84 24 F8 01  mov         rax,qword ptr [rsp+00000000000001F8h]
                    00 00
  00000001403E6753: 48 8B 9C 24 00 02  mov         rbx,qword ptr [rsp+0000000000000200h]
                    00 00
  00000001403E675B: B9 42 02 00 00     mov         ecx,242h
  00000001403E6760: BF B6 01 00 00     mov         edi,1B6h
  00000001403E6765: E8 56 17 D0 FF     call        00000001400E7EC0  ; os.OpenFile
  00000001403E676A: 48 85 DB           test        rbx,rbx
  00000001403E676D: 0F 85 AF 01 00 00  jne         00000001403E6922
  00000001403E6773: 48 89 84 24 A8 00  mov         qword ptr [rsp+00000000000000A8h],rax
                    00 00
  00000001403E677B: 90                 nop
  00000001403E677C: 48 8D 05 A5 8C 92  lea         rax,[0000000140D0F428h]
                    00
  00000001403E6783: BB 00 10 00 00     mov         ebx,1000h
  00000001403E6788: 89 D9              mov         ecx,ebx
  00000001403E678A: E8 31 29 CA FF     call        00000001400890C0  ; runtime.makeslice
  00000001403E678F: 48 89 84 24 80 01  mov         qword ptr [rsp+0000000000000180h],rax
                    00 00
  00000001403E6797: B8 40 00 00 00     mov         eax,40h
  00000001403E679C: 48 8D 1D ED C2 99  lea         rbx,[0000000140D82A90h]
                    00
  00000001403E67A3: B9 01 00 00 00     mov         ecx,1
  00000001403E67A8: E8 93 D0 C3 FF     call        0000000140023840  ; runtime.mallocgcSmallScanNoHeaderSC6
  00000001403E67AD: 48 C7 40 18 00 10  mov         qword ptr [rax+18h],1000h
                    00 00
  00000001403E67B5: 48 C7 40 20 00 10  mov         qword ptr [rax+20h],1000h
                    00 00
  00000001403E67BD: 83 3D 3C F3 DF 0C  cmp         dword ptr [000000014D1E5B00h],0
                    00
  00000001403E67C4: 75 12              jne         00000001403E67D8
  00000001403E67C6: 48 8B 8C 24 80 01  mov         rcx,qword ptr [rsp+0000000000000180h]
                    00 00
  00000001403E67CE: 48 8B 94 24 A8 00  mov         rdx,qword ptr [rsp+00000000000000A8h]
                    00 00
  00000001403E67D6: EB 1C              jmp         00000001403E67F4
  00000001403E67D8: E8 A3 7A CA FF     call        000000014008E280  ; runtime.gcWriteBarrier2
  00000001403E67DD: 48 8B 8C 24 80 01  mov         rcx,qword ptr [rsp+0000000000000180h]
                    00 00
  00000001403E67E5: 49 89 0B           mov         qword ptr [r11],rcx
  00000001403E67E8: 48 8B 94 24 A8 00  mov         rdx,qword ptr [rsp+00000000000000A8h]
                    00 00
  00000001403E67F0: 49 89 53 08        mov         qword ptr [r11+8],rdx
  00000001403E67F4: 48 89 48 10        mov         qword ptr [rax+10h],rcx
  00000001403E67F8: 48 8D 0D 09 5D 9F  lea         rcx,[0000000140DDC508h]
                    00
  00000001403E67FF: 48 89 48 30        mov         qword ptr [rax+30h],rcx
  00000001403E6803: 48 89 50 38        mov         qword ptr [rax+38h],rdx
  00000001403E6807: 48 8B 8C 24 B0 00  mov         rcx,qword ptr [rsp+00000000000000B0h]
                    00 00
  00000001403E680F: 48 8B 59 08        mov         rbx,qword ptr [rcx+8]
  00000001403E6813: 48 8B 71 18        mov         rsi,qword ptr [rcx+18h]
  00000001403E6817: 90                 nop
  00000001403E6818: 0F 1F 84 00 00 00  nop         dword ptr [rax+rax+0000000000000000h]
                    00 00
  00000001403E6820: 48 39 F3           cmp         rbx,rsi
  00000001403E6823: 0F 82 7D 05 00 00  jb          00000001403E6DA6
  00000001403E6829: 48 89 84 24 A0 00  mov         qword ptr [rsp+00000000000000A0h],rax
                    00 00
  00000001403E6831: 48 89 B4 24 90 00  mov         qword ptr [rsp+0000000000000090h],rsi
                    00 00
  00000001403E6839: 48 8B 11           mov         rdx,qword ptr [rcx]
  00000001403E683C: 48 89 94 24 78 01  mov         qword ptr [rsp+0000000000000178h],rdx
                    00 00
  00000001403E6844: 48 8B 49 10        mov         rcx,qword ptr [rcx+10h]
  00000001403E6848: 48 89 8C 24 88 00  mov         qword ptr [rsp+0000000000000088h],rcx
                    00 00
  00000001403E6850: 48 8D 8C 24 58 01  lea         rcx,[rsp+0000000000000158h]
                    00 00
  00000001403E6858: 44 0F 11 39        movups      xmmword ptr [rcx],xmm15
  00000001403E685C: 44 0F 11 79 10     movups      xmmword ptr [rcx+10h],xmm15
  00000001403E6861: 48 29 F3           sub         rbx,rsi
  00000001403E6864: 48 89 5C 24 40     mov         qword ptr [rsp+40h],rbx
  00000001403E6869: 48 89 D8           mov         rax,rbx
  00000001403E686C: E8 EF E0 C9 FF     call        0000000140084960  ; runtime.convT64
  00000001403E6871: 48 8D 0D 70 8D 92  lea         rcx,[0000000140D0F5E8h]
                    00
  00000001403E6878: 48 89 8C 24 58 01  mov         qword ptr [rsp+0000000000000158h],rcx
                    00 00
  00000001403E6880: 48 89 84 24 60 01  mov         qword ptr [rsp+0000000000000160h],rax
                    00 00
  00000001403E6888: 48 8B 44 24 40     mov         rax,qword ptr [rsp+40h]
  00000001403E688D: E8 CE E0 C9 FF     call        0000000140084960  ; runtime.convT64
  00000001403E6892: 48 8D 0D 4F 8D 92  lea         rcx,[0000000140D0F5E8h]
                    00
  00000001403E6899: 48 89 8C 24 68 01  mov         qword ptr [rsp+0000000000000168h],rcx
                    00 00
  00000001403E68A1: 48 89 84 24 70 01  mov         qword ptr [rsp+0000000000000170h],rax
                    00 00
  00000001403E68A9: 48 8D 05 F8 61 9F  lea         rax,[0000000140DDCAA8h]
                    00
  00000001403E68B0: 48 8B 9C 24 A0 00  mov         rbx,qword ptr [rsp+00000000000000A0h]
                    00 00
  00000001403E68B8: 48 8D 0D 4E EE 31  lea         rcx,[000000014070570Dh]
                    00
  00000001403E68BF: BF 6A 00 00 00     mov         edi,6Ah
  00000001403E68C4: 48 8D B4 24 58 01  lea         rsi,[rsp+0000000000000158h]
                    00 00
  00000001403E68CC: 41 B8 02 00 00 00  mov         r8d,2
  00000001403E68D2: 45 89 C1           mov         r9d,r8d
  00000001403E68D5: E8 A6 11 D5 FF     call        0000000140137A80  ; fmt.Fprintf
  00000001403E68DA: 48 8D 05 07 C5 89  lea         rax,[0000000140C82DE8h]
                    00
  00000001403E68E1: E8 7A B7 C3 FF     call        0000000140022060  ; runtime.newobject
  00000001403E68E6: 48 89 84 24 C8 01  mov         qword ptr [rsp+00000000000001C8h],rax
                    00 00
  00000001403E68EE: 48 8B 8C 24 88 00  mov         rcx,qword ptr [rsp+0000000000000088h]
                    00 00
  00000001403E68F6: 48 8B 94 24 90 00  mov         rdx,qword ptr [rsp+0000000000000090h]
                    00 00
  00000001403E68FE: 48 29 D1           sub         rcx,rdx
  00000001403E6901: 48 89 CB           mov         rbx,rcx
  00000001403E6904: 48 F7 D9           neg         rcx
  00000001403E6907: 48 C1 F9 3F        sar         rcx,3Fh
  00000001403E690B: 48 21 CA           and         rdx,rcx
  00000001403E690E: 48 8B 8C 24 78 01  mov         rcx,qword ptr [rsp+0000000000000178h]
                    00 00
  00000001403E6916: 48 01 D1           add         rcx,rdx
  00000001403E6919: 48 8B 54 24 40     mov         rdx,qword ptr [rsp+40h]
  00000001403E691E: 66 90              nop
  00000001403E6920: EB 48              jmp         00000001403E696A
  00000001403E6922: 48 89 D8           mov         rax,rbx
  00000001403E6925: 48 89 CB           mov         rbx,rcx
  00000001403E6928: 48 81 C4 D0 01 00  add         rsp,1D0h
                    00
  00000001403E692F: 5D                 pop         rbp
  00000001403E6930: C3                 ret
  00000001403E6931: 48 8B 5C 24 78     mov         rbx,qword ptr [rsp+78h]
  00000001403E6936: 48 8B 74 24 50     mov         rsi,qword ptr [rsp+50h]
  00000001403E693B: 48 29 F3           sub         rbx,rsi
  00000001403E693E: 49 89 D8           mov         r8,rbx
  00000001403E6941: 49 F7 D8           neg         r8
  00000001403E6944: 49 C1 F8 3F        sar         r8,3Fh
  00000001403E6948: 49 21 F0           and         r8,rsi
  00000001403E694B: 4C 8B 8C 24 E0 00  mov         r9,qword ptr [rsp+00000000000000E0h]
                    00 00
  00000001403E6953: 4B 8D 0C 01        lea         rcx,[r9+r8]
  00000001403E6957: 48 8B 94 24 90 00  mov         rdx,qword ptr [rsp+0000000000000090h]
                    00 00
  00000001403E695F: 48 29 F2           sub         rdx,rsi
  00000001403E6962: 48 8B 84 24 C8 01  mov         rax,qword ptr [rsp+00000000000001C8h]
                    00 00
  00000001403E696A: 48 85 D2           test        rdx,rdx
  00000001403E696D: 0F 84 29 01 00 00  je          00000001403E6A9C
  00000001403E6973: 48 83 FA 40        cmp         rdx,40h
  00000001403E6977: 7D 05              jge         00000001403E697E
  00000001403E6979: 48 89 D6           mov         rsi,rdx
  00000001403E697C: EB 08              jmp         00000001403E6986
  00000001403E697E: 48 89 D6           mov         rsi,rdx
  00000001403E6981: BA 40 00 00 00     mov         edx,40h
  00000001403E6986: C6 00 22           mov         byte ptr [rax],22h
  00000001403E6989: 41 B8 01 00 00 00  mov         r8d,1
  00000001403E698F: 45 31 C9           xor         r9d,r9d
  00000001403E6992: EB 0C              jmp         00000001403E69A0
  00000001403E6994: 45 88 5C 00 03     mov         byte ptr [r8+rax+3],r11b
  00000001403E6999: 49 FF C1           inc         r9
  00000001403E699C: 49 83 C0 04        add         r8,4
  00000001403E69A0: 49 39 D1           cmp         r9,rdx
  00000001403E69A3: 0F 8D 89 00 00 00  jge         00000001403E6A32
  00000001403E69A9: 46 0F B6 14 09     movzx       r10d,byte ptr [rcx+r9]
  00000001403E69AE: 45 89 D3           mov         r11d,r10d
  00000001403E69B1: 41 C0 EA 04        shr         r10b,4
  00000001403E69B5: 45 0F B6 D2        movzx       r10d,r10b
  00000001403E69B9: 41 83 E3 0F        and         r11d,0Fh
  00000001403E69BD: 4C 8D 25 9B 01 2F  lea         r12,[00000001406D6B5Fh]
                    00
  00000001403E69C4: 47 0F B6 14 14     movzx       r10d,byte ptr [r12+r10]
  00000001403E69C9: 47 0F B6 1C 23     movzx       r11d,byte ptr [r11+r12]
  00000001403E69CE: 49 81 F8 03 01 00  cmp         r8,103h
                    00
  00000001403E69D5: 0F 83 C1 03 00 00  jae         00000001403E6D9C
  00000001403E69DB: 42 C6 04 00 5C     mov         byte ptr [rax+r8],5Ch
  00000001403E69E0: 4D 8D 60 01        lea         r12,[r8+1]
  00000001403E69E4: 49 81 FC 03 01 00  cmp         r12,103h
                    00
  00000001403E69EB: 0F 83 9C 03 00 00  jae         00000001403E6D8D
  00000001403E69F1: 41 C6 44 00 01 78  mov         byte ptr [r8+rax+1],78h
  00000001403E69F7: 4D 8D 60 02        lea         r12,[r8+2]
  00000001403E69FB: 0F 1F 44 00 00     nop         dword ptr [rax+rax]
  00000001403E6A00: 49 81 FC 03 01 00  cmp         r12,103h
                    00
  00000001403E6A07: 0F 83 71 03 00 00  jae         00000001403E6D7E
  00000001403E6A0D: 45 88 54 00 02     mov         byte ptr [r8+rax+2],r10b
  00000001403E6A12: 4D 8D 50 03        lea         r10,[r8+3]
  00000001403E6A16: 66 0F 1F 84 00 00  nop         word ptr [rax+rax+0000000000000000h]
                    00 00 00
  00000001403E6A1F: 90                 nop
  00000001403E6A20: 49 81 FA 03 01 00  cmp         r10,103h
                    00
  00000001403E6A27: 0F 82 67 FF FF FF  jb          00000001403E6994
  00000001403E6A2D: E9 42 03 00 00     jmp         00000001403E6D74
  00000001403E6A32: 49 81 F8 03 01 00  cmp         r8,103h
                    00
  00000001403E6A39: 0F 83 2B 03 00 00  jae         00000001403E6D6A
  00000001403E6A3F: 42 C6 04 00 22     mov         byte ptr [rax+r8],22h
  00000001403E6A44: 4D 8D 48 01        lea         r9,[r8+1]
  00000001403E6A48: 49 81 F9 03 01 00  cmp         r9,103h
                    00
  00000001403E6A4F: 0F 83 06 03 00 00  jae         00000001403E6D5B
  00000001403E6A55: 48 89 54 24 50     mov         qword ptr [rsp+50h],rdx
  00000001403E6A5A: 48 89 8C 24 E0 00  mov         qword ptr [rsp+00000000000000E0h],rcx
                    00 00
  00000001403E6A62: 48 89 B4 24 90 00  mov         qword ptr [rsp+0000000000000090h],rsi
                    00 00
  00000001403E6A6A: 48 89 5C 24 78     mov         qword ptr [rsp+78h],rbx
  00000001403E6A6F: 41 C6 44 00 01 0A  mov         byte ptr [r8+rax+1],0Ah
  00000001403E6A75: 49 8D 48 02        lea         rcx,[r8+2]
  00000001403E6A79: 48 89 C3           mov         rbx,rax
  00000001403E6A7C: BF 03 01 00 00     mov         edi,103h
  00000001403E6A81: 48 8B 84 24 A0 00  mov         rax,qword ptr [rsp+00000000000000A0h]
                    00 00
  00000001403E6A89: E8 F2 B3 D9 FF     call        0000000140181E80  ; bufio.(*Writer).Write
  00000001403E6A8E: 48 85 DB           test        rbx,rbx
  00000001403E6A91: 0F 84 9A FE FF FF  je          00000001403E6931
  00000001403E6A97: E9 80 02 00 00     jmp         00000001403E6D1C
  00000001403E6A9C: 48 8B 84 24 A0 00  mov         rax,qword ptr [rsp+00000000000000A0h]
                    00 00
  00000001403E6AA4: 48 8D 1D BC A2 2E  lea         rbx,[00000001406D0D67h]
                    00
  00000001403E6AAB: B9 09 00 00 00     mov         ecx,9
  00000001403E6AB0: E8 CB B7 D9 FF     call        0000000140182280  ; bufio.(*Writer).WriteString
  00000001403E6AB5: 48 89 5C 24 68     mov         qword ptr [rsp+68h],rbx
  00000001403E6ABA: 48 89 8C 24 C8 00  mov         qword ptr [rsp+00000000000000C8h],rcx
                    00 00
  00000001403E6AC2: 48 8B 84 24 A0 00  mov         rax,qword ptr [rsp+00000000000000A0h]
                    00 00
  00000001403E6ACA: E8 B1 B1 D9 FF     call        0000000140181C80  ; bufio.(*Writer).Flush
  00000001403E6ACF: 48 8B 94 24 A8 00  mov         rdx,qword ptr [rsp+00000000000000A8h]
                    00 00
  00000001403E6AD7: 48 85 D2           test        rdx,rdx
  00000001403E6ADA: 75 10              jne         00000001403E6AEC
  00000001403E6ADC: 48 8B 15 3D 58 DB  mov         rdx,qword ptr [000000014D19C320h]
                    0C
  00000001403E6AE3: 48 8B 35 3E 58 DB  mov         rsi,qword ptr [000000014D19C328h]
                    0C
  00000001403E6AEA: EB 2F              jmp         00000001403E6B1B
  00000001403E6AEC: 48 89 84 24 80 00  mov         qword ptr [rsp+0000000000000080h],rax
                    00 00
  00000001403E6AF4: 48 89 9C 24 78 01  mov         qword ptr [rsp+0000000000000178h],rbx
                    00 00
  00000001403E6AFC: 48 8B 02           mov         rax,qword ptr [rdx]
  00000001403E6AFF: 90                 nop
  00000001403E6B00: E8 7B 2B D0 FF     call        00000001400E9680  ; os.(*file).close
  00000001403E6B05: 48 89 C2           mov         rdx,rax
  00000001403E6B08: 48 89 DE           mov         rsi,rbx
  00000001403E6B0B: 48 8B 84 24 80 00  mov         rax,qword ptr [rsp+0000000000000080h]
                    00 00
  00000001403E6B13: 48 8B 9C 24 78 01  mov         rbx,qword ptr [rsp+0000000000000178h]
                    00 00
  00000001403E6B1B: 48 8B 7C 24 68     mov         rdi,qword ptr [rsp+68h]
  00000001403E6B20: 48 89 BC 24 88 01  mov         qword ptr [rsp+0000000000000188h],rdi
                    00 00
  00000001403E6B28: 48 8B BC 24 C8 00  mov         rdi,qword ptr [rsp+00000000000000C8h]
                    00 00
  00000001403E6B30: 48 89 BC 24 90 01  mov         qword ptr [rsp+0000000000000190h],rdi
                    00 00
  00000001403E6B38: 48 89 84 24 98 01  mov         qword ptr [rsp+0000000000000198h],rax
                    00 00
  00000001403E6B40: 48 89 9C 24 A0 01  mov         qword ptr [rsp+00000000000001A0h],rbx
                    00 00
  00000001403E6B48: 48 89 94 24 A8 01  mov         qword ptr [rsp+00000000000001A8h],rdx
                    00 00
  00000001403E6B50: 48 89 B4 24 B0 01  mov         qword ptr [rsp+00000000000001B0h],rsi
                    00 00
  00000001403E6B58: 48 8D 94 24 88 01  lea         rdx,[rsp+0000000000000188h]
                    00 00
  00000001403E6B60: 31 F6              xor         esi,esi
  00000001403E6B62: 31 FF              xor         edi,edi
  00000001403E6B64: EB 1A              jmp         00000001403E6B80
  00000001403E6B66: 48 89 D1           mov         rcx,rdx
  00000001403E6B69: 48 83 39 00        cmp         qword ptr [rcx],0
  00000001403E6B6D: 0F 95 C1           setne       cl
  00000001403E6B70: 0F B6 C9           movzx       ecx,cl
  00000001403E6B73: 48 01 CE           add         rsi,rcx
  00000001403E6B76: 48 83 C2 10        add         rdx,10h
  00000001403E6B7A: 48 FF C7           inc         rdi
  00000001403E6B7D: 0F 1F 00           nop         dword ptr [rax]
  00000001403E6B80: 48 83 FF 03        cmp         rdi,3
  00000001403E6B84: 7C E0              jl          00000001403E6B66
  00000001403E6B86: 48 85 F6           test        rsi,rsi
  00000001403E6B89: 74 7F              je          00000001403E6C0A
  00000001403E6B8B: 48 89 74 24 48     mov         qword ptr [rsp+48h],rsi
  00000001403E6B90: 48 8D 05 D1 F0 93  lea         rax,[0000000140D25C68h]
                    00
  00000001403E6B97: 31 DB              xor         ebx,ebx
  00000001403E6B99: 48 89 F1           mov         rcx,rsi
  00000001403E6B9C: 0F 1F 40 00        nop         dword ptr [rax]
  00000001403E6BA0: E8 1B 25 CA FF     call        00000001400890C0  ; runtime.makeslice
  00000001403E6BA5: 48 89 84 24 80 01  mov         qword ptr [rsp+0000000000000180h],rax
                    00 00
  00000001403E6BAD: B8 18 00 00 00     mov         eax,18h
  00000001403E6BB2: 48 8D 1D 77 87 94  lea         rbx,[0000000140D2F330h]
                    00
  00000001403E6BB9: B9 01 00 00 00     mov         ecx,1
  00000001403E6BBE: 66 90              nop
  00000001403E6BC0: E8 FB C0 C3 FF     call        0000000140022CC0  ; runtime.mallocgcSmallScanNoHeaderSC3
  00000001403E6BC5: 48 8B 54 24 48     mov         rdx,qword ptr [rsp+48h]
  00000001403E6BCA: 48 89 50 10        mov         qword ptr [rax+10h],rdx
  00000001403E6BCE: 83 3D 2B EF DF 0C  cmp         dword ptr [000000014D1E5B00h],0
                    00
  00000001403E6BD5: 75 0B              jne         00000001403E6BE2
  00000001403E6BD7: 48 8B 94 24 80 01  mov         rdx,qword ptr [rsp+0000000000000180h]
                    00 00
  00000001403E6BDF: 90                 nop
  00000001403E6BE0: EB 10              jmp         00000001403E6BF2
  00000001403E6BE2: E8 79 76 CA FF     call        000000014008E260  ; runtime.gcWriteBarrier1
  00000001403E6BE7: 48 8B 94 24 80 01  mov         rdx,qword ptr [rsp+0000000000000180h]
                    00 00
  00000001403E6BEF: 49 89 13           mov         qword ptr [r11],rdx
  00000001403E6BF2: 48 89 84 24 D8 00  mov         qword ptr [rsp+00000000000000D8h],rax
                    00 00
  00000001403E6BFA: 48 89 10           mov         qword ptr [rax],rdx
  00000001403E6BFD: 48 8D 94 24 88 01  lea         rdx,[rsp+0000000000000188h]
                    00 00
  00000001403E6C05: 45 31 C0           xor         r8d,r8d
  00000001403E6C08: EB 17              jmp         00000001403E6C21
  00000001403E6C0A: 31 C0              xor         eax,eax
  00000001403E6C0C: 31 C9              xor         ecx,ecx
  00000001403E6C0E: 48 89 CB           mov         rbx,rcx
  00000001403E6C11: 48 81 C4 D0 01 00  add         rsp,1D0h
                    00
  00000001403E6C18: 5D                 pop         rbp
  00000001403E6C19: C3                 ret
  00000001403E6C1A: 48 83 C2 10        add         rdx,10h
  00000001403E6C1E: 49 FF C0           inc         r8
  00000001403E6C21: 49 83 F8 03        cmp         r8,3
  00000001403E6C25: 0F 8D DD 00 00 00  jge         00000001403E6D08
  00000001403E6C2B: 4C 8B 0A           mov         r9,qword ptr [rdx]
  00000001403E6C2E: 4C 8B 52 08        mov         r10,qword ptr [rdx+8]
  00000001403E6C32: 4D 85 C9           test        r9,r9
  00000001403E6C35: 74 E3              je          00000001403E6C1A
  00000001403E6C37: 48 8B 48 10        mov         rcx,qword ptr [rax+10h]
  00000001403E6C3B: 48 8B 58 08        mov         rbx,qword ptr [rax+8]
  00000001403E6C3F: 48 FF C3           inc         rbx
  00000001403E6C42: 4C 8B 18           mov         r11,qword ptr [rax]
  00000001403E6C45: 48 39 D9           cmp         rcx,rbx
  00000001403E6C48: 0F 83 80 00 00 00  jae         00000001403E6CCE
  00000001403E6C4E: 4C 89 94 24 C0 00  mov         qword ptr [rsp+00000000000000C0h],r10
                    00 00
  00000001403E6C56: 4C 89 4C 24 60     mov         qword ptr [rsp+60h],r9
  00000001403E6C5B: 4C 89 84 24 90 00  mov         qword ptr [rsp+0000000000000090h],r8
                    00 00
  00000001403E6C63: 48 89 94 24 80 01  mov         qword ptr [rsp+0000000000000180h],rdx
                    00 00
  00000001403E6C6B: 4C 89 D8           mov         rax,r11
  00000001403E6C6E: BF 01 00 00 00     mov         edi,1
  00000001403E6C73: 48 8D 35 EE EF 93  lea         rsi,[0000000140D25C68h]
                    00
  00000001403E6C7A: E8 21 25 CA FF     call        00000001400891A0  ; runtime.growslice
  00000001403E6C7F: 48 8B 94 24 D8 00  mov         rdx,qword ptr [rsp+00000000000000D8h]
                    00 00
  00000001403E6C87: 48 89 4A 10        mov         qword ptr [rdx+10h],rcx
  00000001403E6C8B: 83 3D 6E EE DF 0C  cmp         dword ptr [000000014D1E5B00h],0
                    00
  00000001403E6C92: 74 0F              je          00000001403E6CA3
  00000001403E6C94: 4C 8B 02           mov         r8,qword ptr [rdx]
  00000001403E6C97: E8 E4 75 CA FF     call        000000014008E280  ; runtime.gcWriteBarrier2
  00000001403E6C9C: 49 89 03           mov         qword ptr [r11],rax
  00000001403E6C9F: 4D 89 43 08        mov         qword ptr [r11+8],r8
  00000001403E6CA3: 48 89 02           mov         qword ptr [rdx],rax
  00000001403E6CA6: 48 8B 94 24 80 01  mov         rdx,qword ptr [rsp+0000000000000180h]
                    00 00
  00000001403E6CAE: 4C 8B 84 24 90 00  mov         r8,qword ptr [rsp+0000000000000090h]
                    00 00
  00000001403E6CB6: 4C 8B 4C 24 60     mov         r9,qword ptr [rsp+60h]
  00000001403E6CBB: 4C 8B 94 24 C0 00  mov         r10,qword ptr [rsp+00000000000000C0h]
                    00 00
  00000001403E6CC3: 49 89 C3           mov         r11,rax
  00000001403E6CC6: 48 8B 84 24 D8 00  mov         rax,qword ptr [rsp+00000000000000D8h]
                    00 00
  00000001403E6CCE: 48 89 58 08        mov         qword ptr [rax+8],rbx
  00000001403E6CD2: 4C 8D 63 FF        lea         r12,[rbx-1]
  00000001403E6CD6: 49 C1 E4 04        shl         r12,4
  00000001403E6CDA: 4F 89 0C 23        mov         qword ptr [r11+r12],r9
  00000001403E6CDE: 83 3D 1B EE DF 0C  cmp         dword ptr [000000014D1E5B00h],0
                    00
  00000001403E6CE5: 74 17              je          00000001403E6CFE
  00000001403E6CE7: 4F 8B 4C 23 08     mov         r9,qword ptr [r11+r12+8]
  00000001403E6CEC: 4C 89 D9           mov         rcx,r11
  00000001403E6CEF: E8 8C 75 CA FF     call        000000014008E280  ; runtime.gcWriteBarrier2
  00000001403E6CF4: 4D 89 13           mov         qword ptr [r11],r10
  00000001403E6CF7: 4D 89 4B 08        mov         qword ptr [r11+8],r9
  00000001403E6CFB: 49 89 CB           mov         r11,rcx
  00000001403E6CFE: 4F 89 54 23 08     mov         qword ptr [r11+r12+8],r10
  00000001403E6D03: E9 12 FF FF FF     jmp         00000001403E6C1A
  00000001403E6D08: 48 8D 05 39 5B 9F  lea         rax,[0000000140DDC848h]
                    00
  00000001403E6D0F: 48 8B 8C 24 D8 00  mov         rcx,qword ptr [rsp+00000000000000D8h]
                    00 00
  00000001403E6D17: E9 F2 FE FF FF     jmp         00000001403E6C0E
  00000001403E6D1C: 90                 nop
  00000001403E6D1D: 48 8B 94 24 A8 00  mov         rdx,qword ptr [rsp+00000000000000A8h]
                    00 00
  00000001403E6D25: 48 85 D2           test        rdx,rdx
  00000001403E6D28: 74 22              je          00000001403E6D4C
  00000001403E6D2A: 48 89 5C 24 68     mov         qword ptr [rsp+68h],rbx
  00000001403E6D2F: 48 89 8C 24 C8 00  mov         qword ptr [rsp+00000000000000C8h],rcx
                    00 00
  00000001403E6D37: 48 8B 02           mov         rax,qword ptr [rdx]
  00000001403E6D3A: E8 41 29 D0 FF     call        00000001400E9680  ; os.(*file).close
  00000001403E6D3F: 48 8B 8C 24 C8 00  mov         rcx,qword ptr [rsp+00000000000000C8h]
                    00 00
  00000001403E6D47: 48 8B 5C 24 68     mov         rbx,qword ptr [rsp+68h]
  00000001403E6D4C: 48 89 D8           mov         rax,rbx
  00000001403E6D4F: 48 89 CB           mov         rbx,rcx
  00000001403E6D52: 48 81 C4 D0 01 00  add         rsp,1D0h
                    00
  00000001403E6D59: 5D                 pop         rbp
  00000001403E6D5A: C3                 ret
  00000001403E6D5B: B8 03 01 00 00     mov         eax,103h
  00000001403E6D60: B9 03 01 00 00     mov         ecx,103h
  00000001403E6D65: E8 B6 78 CA FF     call        000000014008E620  ; runtime.panicBounds
  00000001403E6D6A: B8 03 01 00 00     mov         eax,103h
  00000001403E6D6F: E8 AC 78 CA FF     call        000000014008E620  ; runtime.panicBounds
  00000001403E6D74: B8 03 01 00 00     mov         eax,103h
  00000001403E6D79: E8 A2 78 CA FF     call        000000014008E620  ; runtime.panicBounds
  00000001403E6D7E: B8 03 01 00 00     mov         eax,103h
  00000001403E6D83: B9 03 01 00 00     mov         ecx,103h
  00000001403E6D88: E8 93 78 CA FF     call        000000014008E620  ; runtime.panicBounds
  00000001403E6D8D: B8 03 01 00 00     mov         eax,103h
  00000001403E6D92: B9 03 01 00 00     mov         ecx,103h
  00000001403E6D97: E8 84 78 CA FF     call        000000014008E620  ; runtime.panicBounds
  00000001403E6D9C: B8 03 01 00 00     mov         eax,103h
  00000001403E6DA1: E8 7A 78 CA FF     call        000000014008E620  ; runtime.panicBounds
  00000001403E6DA6: E8 75 78 CA FF     call        000000014008E620  ; runtime.panicBounds
  00000001403E6DAB: 90                 nop
  00000001403E6DAC: 48 89 44 24 08     mov         qword ptr [rsp+8],rax
  00000001403E6DB1: 48 89 5C 24 10     mov         qword ptr [rsp+10h],rbx
  00000001403E6DB6: 48 89 4C 24 18     mov         qword ptr [rsp+18h],rcx
  00000001403E6DBB: 48 89 7C 24 20     mov         qword ptr [rsp+20h],rdi
  00000001403E6DC0: 48 89 74 24 28     mov         qword ptr [rsp+28h],rsi
  00000001403E6DC5: 44 88 44 24 30     mov         byte ptr [rsp+30h],r8b
  00000001403E6DCA: E8 11 5A CA FF     call        000000014008C7E0  ; runtime.morestack_noctxt
  00000001403E6DCF: 48 8B 44 24 08     mov         rax,qword ptr [rsp+8]
  00000001403E6DD4: 48 8B 5C 24 10     mov         rbx,qword ptr [rsp+10h]
  00000001403E6DD9: 48 8B 4C 24 18     mov         rcx,qword ptr [rsp+18h]
  00000001403E6DDE: 48 8B 7C 24 20     mov         rdi,qword ptr [rsp+20h]
  00000001403E6DE3: 48 8B 74 24 28     mov         rsi,qword ptr [rsp+28h]
  00000001403E6DE8: 44 0F B6 44 24 30  movzx       r8d,byte ptr [rsp+30h]
  00000001403E6DEE: E9 0D F6 FF FF     jmp         00000001403E6400
  00000001403E6DF3: CC                 int         3
  00000001403E6DF4: CC                 int         3
  00000001403E6DF5: CC                 int         3
  00000001403E6DF6: CC                 int         3
  00000001403E6DF7: CC                 int         3
  00000001403E6DF8: CC                 int         3
  00000001403E6DF9: CC                 int         3
  00000001403E6DFA: CC                 int         3
  00000001403E6DFB: CC                 int         3
  00000001403E6DFC: CC                 int         3
  00000001403E6DFD: CC                 int         3
  00000001403E6DFE: CC                 int         3
  00000001403E6DFF: CC                 int         3
