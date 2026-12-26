//go:build windows

package main

import (
	"fmt"
	"os"
	"os/exec"
	"path/filepath"
	"strings"
)

func shortcutDirs() []string {
	home, _ := os.UserHomeDir()
	dirs := []string{filepath.Join(home, "Desktop")}
	if appData := os.Getenv("APPDATA"); appData != "" {
		dirs = append(dirs, filepath.Join(appData, "Microsoft", "Windows", "Start Menu", "Programs"))
	}
	return dirs
}

func makeShortcut(link, target, icon string) error {
	// Cách 1: PowerShell WScript.Shell. Cách 2: VBScript dự phòng.
	ps := fmt.Sprintf(`$s=(New-Object -ComObject WScript.Shell).CreateShortcut('%s');$s.TargetPath='%s';$s.IconLocation='%s';$s.WorkingDirectory='%s';$s.Save()`,
		link, target, icon, filepath.Dir(target))
	if err := exec.Command("powershell", "-NoProfile", "-ExecutionPolicy", "Bypass", "-Command", ps).Run(); err == nil {
		if st, err := os.Stat(link); err == nil && st.Size() > 0 {
			return nil
		}
	}
	vbs := fmt.Sprintf("Set s=CreateObject(\"WScript.Shell\").CreateShortcut(\"%s\")\ns.TargetPath=\"%s\"\ns.IconLocation=\"%s\"\ns.WorkingDirectory=\"%s\"\ns.Save\n",
		link, target, icon, filepath.Dir(target))
	tmp := filepath.Join(os.TempDir(), "quangdev-on-thi-10-shortcut.vbs")
	if err := os.WriteFile(tmp, []byte(vbs), 0o644); err != nil {
		return err
	}
	defer os.Remove(tmp)
	if err := exec.Command("cscript", "//Nologo", tmp).Run(); err != nil {
		return err
	}
	if st, err := os.Stat(link); err != nil || st.Size() == 0 {
		return fmt.Errorf("shortcut %s không được tạo", link)
	}
	return nil
}

func createShortcuts(dir string) error {
	target := filepath.Join(dir, "QuangDevOnThi10.exe")
	icon := filepath.Join(dir, "icon.ico")
	var errs []string
	for _, d := range shortcutDirs() {
		os.MkdirAll(d, 0o755)
		if err := makeShortcut(filepath.Join(d, "QuangDev Ôn Thi 10.lnk"), target, icon); err != nil {
			errs = append(errs, err.Error())
		}
	}
	if len(errs) > 0 {
		return fmt.Errorf(strings.Join(errs, "; "))
	}
	return nil
}

func removeShortcuts() {
	for _, d := range shortcutDirs() {
		os.Remove(filepath.Join(d, "QuangDev Ôn Thi 10.lnk"))
	}
}
