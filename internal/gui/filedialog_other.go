//go:build !windows

package gui

import (
	"os"
	"os/exec"
	"path/filepath"
	"runtime"
	"strings"
)

func pickSaveProfilePath(defaultName string) (string, bool, error) {
	if defaultName == "" {
		defaultName = "oledcontrol-profile.json"
	}
	if runtime.GOOS == "darwin" {
		out, err := exec.Command("osascript", "-e", `POSIX path of (choose file name with prompt "Export LG OLED C2 Settings Profile" default name "`+defaultName+`")`).Output()
		if err == nil {
			p := strings.TrimSpace(string(out))
			if p != "" {
				return p, true, nil
			}
			return "", false, nil
		}
	}
	if _, err := exec.LookPath("zenity"); err == nil {
		out, err := exec.Command("zenity", "--file-selection", "--save", "--confirm-overwrite", "--filename="+defaultName, "--file-filter=JSON files (*.json) | *.json").Output()
		if err == nil {
			p := strings.TrimSpace(string(out))
			if p != "" {
				return p, true, nil
			}
		}
		return "", false, nil
	}
	home, err := os.UserHomeDir()
	if err != nil {
		return defaultName, true, nil
	}
	return filepath.Join(home, defaultName), true, nil
}

func pickOpenProfilePath() (string, bool, error) {
	if runtime.GOOS == "darwin" {
		out, err := exec.Command("osascript", "-e", `POSIX path of (choose file with prompt "Import LG OLED C2 Settings Profile" of type {"json"})`).Output()
		if err == nil {
			p := strings.TrimSpace(string(out))
			if p != "" {
				return p, true, nil
			}
			return "", false, nil
		}
	}
	if _, err := exec.LookPath("zenity"); err == nil {
		out, err := exec.Command("zenity", "--file-selection", "--file-filter=JSON files (*.json) | *.json").Output()
		if err == nil {
			p := strings.TrimSpace(string(out))
			if p != "" {
				return p, true, nil
			}
		}
		return "", false, nil
	}
	home, err := os.UserHomeDir()
	if err != nil {
		return "oledcontrol-profile.json", true, nil
	}
	return filepath.Join(home, "oledcontrol-profile.json"), true, nil
}
