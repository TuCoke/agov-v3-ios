package main

import (
	"debug/macho"
	"encoding/binary"
	"fmt"
	"golang.org/x/arch/arm64/arm64asm"
	"os"
	"strconv"
	"strings"
)

func main() {
	if len(os.Args) < 2 {
		fmt.Fprintln(os.Stderr, "usage: reference-arm64 <arm64-mach-o> [strings|imports|start end]")
		os.Exit(2)
	}
	m, e := macho.Open(os.Args[1])
	if e != nil {
		panic(e)
	}
	defer m.Close()
	if m.Cpu != macho.CpuArm64 || m.Symtab == nil || m.Dysymtab == nil {
		fmt.Fprintln(os.Stderr, "ARM64 Mach-O with symbol tables required")
		os.Exit(2)
	}
	if len(os.Args) > 2 && os.Args[2] == "strings" {
		dumpStrings(m)
		return
	}
	names := map[uint64]string{}
	for _, s := range m.Symtab.Syms {
		if s.Value > 0 {
			names[s.Value] = s.Name
		}
	}
	for _, load := range m.Loads {
		b := load.Raw()
		if len(b) < 72 || binary.LittleEndian.Uint32(b) != 0x19 {
			continue
		}
		n := int(binary.LittleEndian.Uint32(b[64:]))
		for i := 0; i < n; i++ {
			o := 72 + i*80
			if o+80 > len(b) {
				break
			}
			sec := b[o : o+80]
			name := strings.TrimRight(string(sec[:16]), "\x00")
			flags := binary.LittleEndian.Uint32(sec[64:]) & 255
			if name != "__stubs" && flags != 6 && flags != 7 {
				continue
			}
			addr := binary.LittleEndian.Uint64(sec[32:])
			size := binary.LittleEndian.Uint64(sec[40:])
			base := binary.LittleEndian.Uint32(sec[68:])
			stride := binary.LittleEndian.Uint32(sec[72:])
			if name != "__stubs" {
				stride = 8
			}
			if stride == 0 {
				continue
			}
			for j := uint64(0); j < size/uint64(stride); j++ {
				k := uint64(base) + j
				if k >= uint64(len(m.Dysymtab.IndirectSyms)) {
					break
				}
				idx := m.Dysymtab.IndirectSyms[k]
				if idx < uint32(len(m.Symtab.Syms)) {
					names[addr+j*uint64(stride)] = m.Symtab.Syms[idx].Name
				}
			}
		}
	}
	if len(os.Args) > 2 && os.Args[2] == "imports" {
		for addr, n := range names {
			if strings.Contains(n, "Boolean") || addr == 0x100038060 {
				fmt.Printf("%#x %s\n", addr, n)
			}
		}
		return
	}
	s := m.Section("__text")
	if s == nil {
		fmt.Fprintln(os.Stderr, "missing __text section")
		os.Exit(2)
	}
	b, e := s.Data()
	if e != nil {
		panic(e)
	}
	start, end := uint64(0x10001ddd8), uint64(0x100023920)
	if len(os.Args) > 3 {
		start, e = strconv.ParseUint(os.Args[2], 0, 64)
		if e != nil {
			panic(e)
		}
		end, e = strconv.ParseUint(os.Args[3], 0, 64)
		if e != nil {
			panic(e)
		}
	}
	if start < s.Addr || end > s.Addr+s.Size || end < start || start%4 != 0 || end%4 != 0 {
		fmt.Fprintln(os.Stderr, "instruction range must be aligned and inside __text")
		os.Exit(2)
	}
	for pc := start; pc < end; pc += 4 {
		if n := names[pc]; n != "" {
			fmt.Println("\n" + n + ":")
		}
		off := pc - s.Addr
		if off+4 > uint64(len(b)) {
			break
		}
		ins, e := arm64asm.Decode(b[off : off+4])
		if e != nil {
			continue
		}
		label := ""
		for _, arg := range ins.Args {
			if r, ok := arg.(arm64asm.PCRel); ok {
				dest := uint64(int64(pc) + int64(r))
				if ins.Op == arm64asm.ADRP {
					dest = uint64(int64(pc&^4095) + int64(r))
				}
				label = fmt.Sprintf(" -> %#x %s", dest, names[dest])
			}
		}
		fmt.Printf("%#x  %08x  %s%s\n", pc, binary.LittleEndian.Uint32(b[off:off+4]), ins.String(), strings.TrimRight(label, " \t"))
	}
}

func dumpStrings(m *macho.File) {
	for _, s := range m.Sections {
		if s.Name != "__cfstring" {
			continue
		}
		b, _ := s.Data()
		for i := 0; i+32 <= len(b); i += 32 {
			ptr := binary.LittleEndian.Uint64(b[i+16:])
			n := binary.LittleEndian.Uint64(b[i+24:])
			if n > 4096 {
				continue
			}
			for _, t := range m.Sections {
				if ptr >= t.Addr && ptr+n <= t.Addr+t.Size {
					v, _ := t.Data()
					fmt.Printf("%#x %q\n", s.Addr+uint64(i), string(v[ptr-t.Addr:ptr-t.Addr+n]))
					break
				}
			}
		}
	}
}
