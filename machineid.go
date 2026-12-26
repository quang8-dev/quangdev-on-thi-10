package main

import (
	"crypto/sha256"
	"encoding/hex"
	"net"
	"os"
	"os/exec"
	"runtime"
	"sort"
	"strings"
)

// machineID trả về mã máy ổn định, ví dụ QDOT-1A2B-3C4D-5E6F-7A8B.
// Trên Windows ưu tiên MachineGuid trong registry; máy khác dùng
// hostname + địa chỉ MAC. Hạt giống có tiền tố riêng "quangdev-on-thi-10"
// nên mã máy khác QuangDev Lab/Sớ trên cùng một máy. Key bản quyền
// gắn với mã máy này (một key một máy).
func machineID() string {
	seed := ""
	if runtime.GOOS == "windows" {
		out, err := exec.Command("reg", "query", `HKLM\SOFTWARE\Microsoft\Cryptography`, "/v", "MachineGuid").Output()
		if err == nil {
			for _, line := range strings.Split(string(out), "\n") {
				if strings.Contains(line, "MachineGuid") {
					fields := strings.Fields(line)
					if len(fields) > 0 {
						seed = fields[len(fields)-1]
					}
				}
			}
		}
	}
	if seed == "" {
		host, _ := os.Hostname()
		var macs []string
		if ifaces, err := net.Interfaces(); err == nil {
			for _, ifc := range ifaces {
				if ifc.HardwareAddr != nil && len(ifc.HardwareAddr) > 0 {
					macs = append(macs, ifc.HardwareAddr.String())
				}
			}
		}
		sort.Strings(macs)
		seed = host + "|" + strings.Join(macs, ",")
	}
	sum := sha256.Sum256([]byte("quangdev-on-thi-10|" + seed))
	h := strings.ToUpper(hex.EncodeToString(sum[:8]))
	return "QDOT-" + h[0:4] + "-" + h[4:8] + "-" + h[8:12] + "-" + h[12:16]
}
