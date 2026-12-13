package app

import (
	"time"

	"github.com/lkarlslund/jetkvm-desktop/pkg/ui"
)

const systemThemeCacheTTL = time.Minute

func (a *App) currentTheme() ui.Theme {
	switch a.prefs.Theme {
	case themeLight:
		return ui.LightTheme()
	case themeDark:
		return ui.DarkTheme()
	case themeSystem:
		if a.systemThemeStale() {
			a.refreshSystemTheme()
		}
		if a.systemTheme == themeLight {
			return ui.LightTheme()
		}
		return ui.DarkTheme()
	default:
		return ui.DarkTheme()
	}
}

func (a *App) systemThemeStale() bool {
	a.mu.RLock()
	checkedAt := a.systemThemeCheckedAt
	a.mu.RUnlock()
	return checkedAt.IsZero() || time.Since(checkedAt) > systemThemeCacheTTL
}

func (a *App) refreshSystemTheme() {
	theme := detectSystemTheme()
	a.mu.Lock()
	a.systemTheme = theme
	a.systemThemeCheckedAt = time.Now()
	a.mu.Unlock()
}
