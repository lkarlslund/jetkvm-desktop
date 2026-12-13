//go:build !windows

package app

import (
	"os/exec"
	"runtime"
	"strings"
)

func detectSystemTheme() Theme {
	if runtime.GOOS == "darwin" {
		return detectMacOSTheme()
	}
	return detectLinuxTheme()
}

func detectLinuxTheme() Theme {
	output, err := exec.Command("gsettings", "get", "org.gnome.desktop.interface", "color-scheme").Output()
	if err == nil {
		value := strings.ToLower(string(output))
		if strings.Contains(value, "dark") {
			return themeDark
		}
		if strings.Contains(value, "light") || strings.Contains(value, "default") {
			return themeLight
		}
	}
	output, err = exec.Command("gsettings", "get", "org.gnome.desktop.interface", "gtk-theme").Output()
	if err == nil && strings.Contains(strings.ToLower(string(output)), "dark") {
		return themeDark
	}
	return themeDark
}

func detectMacOSTheme() Theme {
	output, err := exec.Command("defaults", "read", "-g", "AppleInterfaceStyle").Output()
	if err == nil && strings.Contains(strings.ToLower(string(output)), "dark") {
		return themeDark
	}
	return themeLight
}
