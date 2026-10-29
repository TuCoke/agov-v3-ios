package selfupdate

import (
	"debug/elf"
	"fmt"
)

// validateExecutable 在替换前检查 ELF 架构，SHA 正确也不能把其他架构的程序装到设备上。
func validateExecutable(path, arch string) error {
	binary, err := elf.Open(path)
	if err != nil {
		return fmt.Errorf("更新包不是可执行的 ELF 内核")
	}
	defer binary.Close()
	expected := map[string]elf.Machine{"arm64": elf.EM_AARCH64, "arm": elf.EM_ARM, "amd64": elf.EM_X86_64, "386": elf.EM_386, "riscv64": elf.EM_RISCV}
	machine, known := expected[arch]
	if !known || binary.Machine != machine || (binary.Type != elf.ET_EXEC && binary.Type != elf.ET_DYN) {
		return fmt.Errorf("更新包架构与当前运行时不匹配")
	}
	return nil
}
