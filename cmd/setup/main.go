// Bộ cài đặt một file duy nhất cho QuangDev Ôn Thi 10 (Windows, không cần admin).
package main

import (
	"bufio"
	_ "embed"
	"fmt"
	"os"
	"os/exec"
	"path/filepath"
	"runtime"
	"strings"
)

//go:embed payload/QuangDevOnThi10.exe
var appExe []byte

//go:embed payload/Huong-dan-QuangDevOnThi10.md
var guideMD []byte

//go:embed payload/icon.ico
var iconICO []byte

const appName = "QuangDev Ôn Thi 10"

func installDir() string {
	if d := os.Getenv("QUANGDEV_ON_THI_10_INSTALL_DIR"); d != "" {
		return d
	}
	base := os.Getenv("LOCALAPPDATA")
	if base == "" {
		home, _ := os.UserHomeDir()
		base = filepath.Join(home, ".local", "share")
	}
	return filepath.Join(base, "QuangDevOnThi10")
}

func logLine(dir, msg string) {
	f, err := os.OpenFile(filepath.Join(dir, "install.log"), os.O_CREATE|os.O_APPEND|os.O_WRONLY, 0o644)
	if err == nil {
		fmt.Fprintln(f, msg)
		f.Close()
	}
	fmt.Println(msg)
}

func install() error {
	dir := installDir()
	if err := os.MkdirAll(filepath.Join(dir, "data"), 0o755); err != nil {
		return err
	}
	files := map[string][]byte{
		"QuangDevOnThi10.exe":          appExe,
		"Huong-dan-QuangDevOnThi10.md": guideMD,
		"icon.ico":                     iconICO,
	}
	for name, raw := range files {
		if len(raw) == 0 {
			return fmt.Errorf("thiếu thành phần %s trong bộ cài", name)
		}
		if err := os.WriteFile(filepath.Join(dir, name), raw, 0o755); err != nil {
			return err
		}
	}
	// Uninstaller = chính file Setup này.
	self, err := os.Executable()
	if err == nil {
		if raw, err := os.ReadFile(self); err == nil {
			os.WriteFile(filepath.Join(dir, "Uninstall-QuangDevOnThi10.exe"), raw, 0o755)
		}
	}
	logLine(dir, "Đã cài QuangDev Ôn Thi 10 vào "+dir+" (dữ liệu cũ được giữ nguyên)")
	if runtime.GOOS == "windows" {
		if err := createShortcuts(dir); err != nil {
			logLine(dir, "CẢNH BÁO tạo shortcut: "+err.Error()+" — chạy lại Setup chọn mục 3 để tạo lại.")
		} else {
			logLine(dir, "Đã tạo shortcut Desktop + Start Menu (icon Thơm AI)")
		}
		registerUninstall(dir)
	}
	return nil
}

func uninstall() error {
	dir := installDir()
	for _, name := range []string{"QuangDevOnThi10.exe", "Huong-dan-QuangDevOnThi10.md", "icon.ico"} {
		os.Remove(filepath.Join(dir, name))
	}
	if runtime.GOOS == "windows" {
		removeShortcuts()
		exec.Command("reg", "delete", `HKCU\Software\Microsoft\Windows\CurrentVersion\Uninstall\QuangDevOnThi10`, "/f").Run()
	}
	fmt.Println("Đã gỡ QuangDev Ôn Thi 10. Dữ liệu trong", filepath.Join(dir, "data"), "được giữ lại.")
	return nil
}

func registerUninstall(dir string) {
	key := `HKCU\Software\Microsoft\Windows\CurrentVersion\Uninstall\QuangDevOnThi10`
	vals := map[string]string{
		"DisplayName":     appName,
		"DisplayVersion":  "0.4.0",
		"Publisher":       "QuangDev",
		"InstallLocation": dir,
		"DisplayIcon":     filepath.Join(dir, "icon.ico"),
		"UninstallString": `"` + filepath.Join(dir, "Uninstall-QuangDevOnThi10.exe") + `" /uninstall`,
	}
	for name, val := range vals {
		exec.Command("reg", "add", key, "/v", name, "/t", "REG_SZ", "/d", val, "/f").Run()
	}
}

func main() {
	args := strings.Join(os.Args[1:], " ")
	switch {
	case strings.Contains(args, "/uninstall"):
		if err := uninstall(); err != nil {
			fmt.Println("Lỗi gỡ cài đặt:", err)
			os.Exit(1)
		}
		return
	case strings.Contains(args, "/shortcut"):
		if err := createShortcuts(installDir()); err != nil {
			fmt.Println("Lỗi tạo shortcut:", err)
			os.Exit(1)
		}
		fmt.Println("Đã tạo lại shortcut.")
		return
	case strings.Contains(args, "/install"):
		if err := install(); err != nil {
			fmt.Println("Lỗi cài đặt:", err)
			os.Exit(1)
		}
		return
	}
	fmt.Println("=== QuangDev Ôn Thi 10 — Bộ cài đặt ===")
	fmt.Println("1. Cài đặt / nâng cấp (giữ dữ liệu cũ)")
	fmt.Println("2. Gỡ cài đặt (giữ dữ liệu)")
	fmt.Println("3. Tạo lại shortcut Desktop + Start Menu")
	fmt.Print("Chọn (1-3): ")
	sc := bufio.NewScanner(os.Stdin)
	choice := ""
	if sc.Scan() {
		choice = strings.TrimSpace(sc.Text())
	}
	var err error
	switch choice {
	case "1", "":
		err = install()
		if err == nil {
			fmt.Println("Cài xong! Bấm shortcut QuangDev Ôn Thi 10 trên Desktop để mở.")
		}
	case "2":
		err = uninstall()
	case "3":
		err = createShortcuts(installDir())
	default:
		fmt.Println("Lựa chọn không đúng.")
	}
	if err != nil {
		fmt.Println("Lỗi:", err)
		os.Exit(1)
	}
}
