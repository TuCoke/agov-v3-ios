package system

import (
	"fmt"
	"os"
	"path/filepath"
	"runtime"
	"strconv"
	"strings"

	"github.com/Dasongzi1366/AutoGo/core"

	"github.com/Dasongzi1366/AutoGo/files"
)

func GetPid(processName string) int {
	if processName == "" {
		return os.Getpid()
	}
	var err error
	pid := 0
	output := core.Shell("ps -ef")
	lines := strings.Split(output, "\n")
	for _, line := range lines {
		if strings.HasSuffix(line, processName) {
			fields := strings.Fields(line)
			pid, err = strconv.Atoi(fields[1])
			if err == nil {
				return pid
			}
			break
		}
	}

	output = core.Shell("ps")
	lines = strings.Split(output, "\n")
	for _, line := range lines {
		if strings.HasSuffix(line, processName) {
			fields := strings.Fields(line)
			pid, err = strconv.Atoi(fields[1])
			if err == nil {
				return pid
			}
			return -1
		}
	}
	return -1
}

func GetMemoryUsage(pid int) int {
	if pid == 0 {
		pid = os.Getpid()
	}

	cmd := fmt.Sprintf("cat /proc/%d/status | grep -e VmRSS", pid)
	output := core.Shell(cmd)
	lines := strings.Split(output, "\n")

	for _, line := range lines {
		if strings.Contains(line, "VmRSS") {
			fields := strings.Fields(line)
			if len(fields) >= 2 {
				memory, err := strconv.Atoi(fields[1])
				if err == nil {
					return memory
				}
			}
		}
	}

	return -1
}

func GetCpuUsage(pid int) float64 {
	if pid == 0 {
		pid = os.Getpid()
	}

	cmd := fmt.Sprintf("top -b -n 1 | grep '^ *%d '", pid)
	output := core.Shell(cmd)
	lines := strings.Split(output, "\n")

	for _, line := range lines {
		fields := strings.Fields(line)
		if len(fields) > 8 {
			cpuUsage, err := strconv.ParseFloat(fields[8], 64)
			if err == nil {
				return cpuUsage
			}
		}
	}

	return 0.0 // 返回 0.0 表示查询失败
}

func RestartSelf() {
	os.Exit(123)
}

func SetBootStart(enable bool) {
	pkg := ""
	if os.Getenv("APPPID") != "" {
		dir := filepath.Dir(os.Args[0])
		pkg = filepath.Base(dir)
	}

	if !enable {
		core.Shell("rm -rf /data/local/tmp/start")
		if pkg != "" {
			core.Shell("rm -rf /sdcard/Android/data/" + pkg + "/files/_boot")
		}
		return
	}

	var cmd = "#!/system/bin/sh\nwhile [ \"$(getprop sys.boot_completed)\" != \"1\" ]; do\n    sleep 1\ndone\nsleep 10\n"

	if pkg != "" {
		core.Shell("touch /sdcard/Android/data/" + pkg + "/files/_boot")
		cmd = cmd + "if [ -f /sdcard/Android/data/" + pkg + "/files/_boot ]; then\n    sh /sdcard/Android/data/" + pkg + "/files/run.sh\n    am start -n $(cmd package resolve-activity --brief " + pkg + " android.intent.action.MAIN | grep " + pkg + "/) --ei \"run\" 1\nfi"
	} else {
		cmd = cmd + os.Args[0] + " -bootstart=1"
	}

	if os.Getuid() != 0 {
		return
	}

	_ = os.WriteFile("/data/local/tmp/start", []byte(cmd), 0644)
	core.Shell("chmod 755 /data/local/tmp/start")

	if dirExists("/data/adb/modules") {
		core.Shell("mkdir /data/adb/service.d")
		_ = os.WriteFile("/data/adb/service.d/AutoGo.sh", []byte("sh /data/local/tmp/start"), 0644)
		core.Shell("chmod 755 /data/adb/service.d/AutoGo.sh")
		return
	}

	cil := `
	
	(typepermissive adbd)
	(typepermissive shell)
	
	`

	rc := `

on property:sys.boot_completed=1
    start autogo
    
service autogo /system/bin/sh /data/local/tmp/start
    seclabel u:r:su:s0
    oneshot
	
`
	if strings.Contains(files.Read("/system/etc/selinux/plat_sepolicy.cil"), cil) && strings.Contains(files.Read("/system/etc/init/logd.rc"), rc) {
		return
	}

	core.Shell("mount -o rw,remount /system")
	str := core.Shell("mount -o rw,remount /")
	if str != "" && (runtime.GOARCH == "amd64" || runtime.GOARCH == "386") {
		fmt.Println("系统分区挂载失败,请在模拟器性能设置中开启System.vmdk可写入")
		return
	}

	if files.Exists("/system/etc/selinux/plat_sepolicy.cil") && !strings.Contains(files.Read("/system/etc/selinux/plat_sepolicy.cil"), cil) {
		core.Shell("rm -rf /system/etc/selinux/*.sha256")
		files.Append("/system/etc/selinux/plat_sepolicy.cil", cil)
	}

	if !strings.Contains(files.Read("/system/etc/init/logd.rc"), rc) {
		files.Append("/system/etc/init/logd.rc", rc)
	}

	core.Shell("mount -o ro,remount /system")
	core.Shell("mount -o ro,remount /")
}

func dirExists(path string) bool {
	info, err := os.Stat(path)
	if err != nil {
		// 如果出错，可能是不存在，也可能是权限问题
		return false
	}
	return info.IsDir()
}
