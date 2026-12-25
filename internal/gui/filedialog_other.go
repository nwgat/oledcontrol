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
	return pickSaveJSONPath("Export LG OLED Settings Profile", defaultName)
}

func pickOpenProfilePath() (string, bool, error) {
	return pickOpenJSONPath("Import LG OLED Settings Profile")
}

func pickSaveJSONPath(title, defaultName string) (string, bool, error) {
	if defaultName == "" {
		defaultName = "oledcontrol.json"
	}
	if title == "" {
		title = "Save JSON File"
	}
	if runtime.GOOS == "darwin" {
		out, err := exec.Command("osascript", "-e", `POSIX path of (choose file name with prompt "`+title+`" default name "`+defaultName+`")`).Output()
		if err == nil {
			p := strings.TrimSpace(string(out))
			if p != "" {
				return p, true, nil
			}
			return "", false, nil
		}
	}
	if _, err := exec.LookPath("zenity"); err == nil {
		out, err := exec.Command("zenity", "--file-selection", "--save", "--confirm-overwrite", "--title="+title, "--filename="+defaultName, "--file-filter=JSON files (*.json) | *.json").Output()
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

func pickOpenJSONPath(title string) (string, bool, error) {
	if title == "" {
		title = "Open JSON File"
	}
	if runtime.GOOS == "darwin" {
		out, err := exec.Command("osascript", "-e", `POSIX path of (choose file with prompt "`+title+`" of type {"json"})`).Output()
		if err == nil {
			p := strings.TrimSpace(string(out))
			if p != "" {
				return p, true, nil
			}
			return "", false, nil
		}
	}
	if _, err := exec.LookPath("zenity"); err == nil {
		out, err := exec.Command("zenity", "--file-selection", "--title="+title, "--file-filter=JSON files (*.json) | *.json").Output()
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
