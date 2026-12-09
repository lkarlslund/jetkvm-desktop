package app

import (
	"strings"

	"github.com/hajimehoshi/ebiten/v2"

	"github.com/lkarlslund/jetkvm-desktop/pkg/session"
	"github.com/lkarlslund/jetkvm-desktop/pkg/ui"
)

func (a *App) canSendMacro(snap session.Snapshot) bool {
	return snap.Phase == session.PhaseConnected && !snap.PasteInProgress &&
		!a.settingsActionPending(settingsGroupMacrosSave)
}

func (a *App) macroLibrary() macrosState {
	a.mu.RLock()
	defer a.mu.RUnlock()
	return a.sectionData.Macros
}

func (a *App) openMacroMenu() {
	if a.ctrl == nil || a.ctrl.Snapshot().Phase != session.PhaseConnected {
		return
	}
	a.closeSettingsOverlay()
	a.pasteOpen = false
	a.mediaOpen = false
	a.serialConsoleOpen = false
	a.releaseAllKeys(true)
	a.releasePointerState()
	a.lastButtons = 0
	a.macroMenuOpen = true
	a.macroMenuOffset = 0
	a.macroMenuError = ""
	a.macroMenuRuntime = ui.Runtime{}
	a.applyCursorMode()
	a.refreshSettingsSection(sectionMacros)
}

func (a *App) closeMacroMenu() {
	if !a.macroMenuOpen {
		return
	}
	a.macroMenuOpen = false
	a.macroMenuBounds = rect{}
	a.macroMenuRuntime = ui.Runtime{}
	a.armOverlayDismissSuppression()
	a.applyCursorMode()
}

func (a *App) runQuickMacro(id string) {
	if a.ctrl == nil || !a.canSendMacro(a.ctrl.Snapshot()) {
		return
	}
	state := a.macroLibrary()
	if state.Loading || state.Error != "" {
		return
	}
	if macro, found := a.findMacroByID(id); found {
		if err := a.ctrl.ExecuteMacro(macro.Steps); err != nil {
			a.macroMenuError = err.Error()
			return
		}
		a.closeMacroMenu()
	}
}

func (a *App) drawMacroMenu(screen *ebiten.Image, snap session.Snapshot) {
	if !a.macroMenuOpen {
		return
	}
	var anchor rect
	for _, button := range a.chromeButtons {
		if button.id == "macros" {
			anchor = button.rect
			break
		}
	}
	if !anchor.valid() {
		return
	}

	const margin, gap, rowHeight, padding = 8.0, 6.0, 28.0, 10.0
	screenW, screenH := float64(screen.Bounds().Dx()), float64(screen.Bounds().Dy())
	width := min(310, screenW-2*margin)
	availableHeight := screenH - 2*margin
	vertical := a.prefs.ChromeLayout == chromeLayoutVertical
	below := screenH - anchor.y - anchor.h - gap - margin
	above := anchor.y - gap - margin
	if !vertical {
		availableHeight = max(above, below)
	}

	state := a.macroLibrary()
	canSend := a.canSendMacro(snap)
	var rows []ui.Button
	switch {
	case state.Loading:
		rows = append(rows, ui.Button{Label: "Loading macros…"})
	case state.Error != "":
		rows = append(rows, ui.Button{Label: "Retry loading macros", Enabled: true, OnClick: func() {
			a.refreshSettingsSection(sectionMacros)
		}})
	case len(state.Macros) == 0:
		rows = append(rows, ui.Button{Label: "No saved macros"})
	}

	message := a.macroMenuError
	if message == "" {
		message = state.Error
	}
	if message != "" {
		rows = append(rows, ui.Button{Label: message})
	}
	if !state.Loading && state.Error == "" {
		pageSize := maxInt(1, minInt(7, int((availableHeight-2*padding)/(rowHeight+gap))-len(rows)-3))
		start := minInt(a.macroMenuOffset, maxInt(0, len(state.Macros)-1))
		end := minInt(start+pageSize, len(state.Macros))
		if start > 0 {
			rows = append(rows, ui.Button{Label: "Previous macros", Enabled: true, OnClick: func() {
				a.macroMenuOffset = maxInt(0, start-pageSize)
			}})
		}
		for _, macro := range state.Macros[start:end] {
			rows = append(rows, ui.Button{
				ID: "quick_macro:" + macro.ID, Label: macro.Name, Enabled: canSend && len(macro.Steps) > 0,
				OnClick: func() { a.runQuickMacro(macro.ID) },
			})
		}
		if end < len(state.Macros) {
			rows = append(rows, ui.Button{Label: "More macros", Enabled: true, OnClick: func() {
				a.macroMenuOffset = end
			}})
		}
	}
	rows = append(rows, ui.Button{ID: "manage_macros", Label: "Manage Macros…", Enabled: true, OnClick: func() {
		a.closeMacroMenu()
		a.settingsSection = sectionMacros
		a.settingsOpen = true
		a.applyCursorMode()
		a.refreshSettingsSection(sectionMacros)
	}})

	height := float64(len(rows))*(rowHeight+gap) - gap + 2*padding
	x, y := anchor.x+anchor.w-width, anchor.y+anchor.h+gap
	if vertical {
		x, y = anchor.x+anchor.w+gap, anchor.y
		if x+width > screenW-margin {
			x = anchor.x - width - gap
		}
	} else if height > below && above > below {
		y = anchor.y - height - gap
	}
	x = max(margin, min(x, screenW-width-margin))
	y = max(margin, min(y, screenH-height-margin))
	a.macroMenuBounds = rect{x: x, y: y, w: width, h: height}
	ctx := a.newUIContext(screen, &a.macroMenuRuntime, func(chromeButton) {})
	panel := ui.Rect{X: x, Y: y, W: width, H: height}
	ctx.FillRect(panel, ctx.Theme.ModalFill)
	ctx.StrokeRect(panel, 1, ctx.Theme.ModalStroke)
	for i, row := range rows {
		label := strings.TrimSpace(row.Label)
		runes := []rune(label)
		for len(runes) > 0 {
			if measured, _ := ctx.MeasureText(label, 13); measured <= width-2*padding-12 {
				break
			}
			runes = runes[:len(runes)-1]
			label = string(runes) + "…"
		}
		row.Label = label
		row.Draw(ctx, ui.Rect{X: x + padding, Y: y + padding + float64(i)*(rowHeight+gap), W: width - 2*padding, H: rowHeight})
	}
}
