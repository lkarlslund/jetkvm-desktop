package app

import "golang.org/x/sys/windows/registry"

func detectSystemTheme() Theme {
	key, err := registry.OpenKey(registry.CURRENT_USER, `Software\Microsoft\Windows\CurrentVersion\Themes\Personalize`, registry.QUERY_VALUE)
	if err != nil {
		return themeDark
	}
	defer key.Close()

	value, valueType, err := key.GetIntegerValue("AppsUseLightTheme")
	if err == nil && valueType == registry.DWORD && value == 1 {
		return themeLight
	}
	return themeDark
}
