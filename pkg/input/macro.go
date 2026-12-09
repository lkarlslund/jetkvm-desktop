package input

import (
	"fmt"
	"strings"

	"github.com/lkarlslund/jetkvm-desktop/pkg/protocol/hidrpc"
)

// MacroKeyReport translates JetKVM's key tokens into a USB keyboard report.
func MacroKeyReport(modifiers, keys []string) (hidrpc.KeyboardMacroStep, error) {
	var report hidrpc.KeyboardMacroStep
	for _, token := range modifiers {
		hid := macroKeyCodes[strings.ToLower(token)]
		if hid < 224 || hid > 231 {
			return hidrpc.KeyboardMacroStep{}, fmt.Errorf("unknown modifier %q", token)
		}
		report.Modifier |= 1 << (hid - 224)
	}
	keyCount := 0
	var seen [256]bool
	for _, token := range keys {
		hid := macroKeyCodes[strings.ToLower(token)]
		switch {
		case hid == 0:
			return hidrpc.KeyboardMacroStep{}, fmt.Errorf("unknown key %q", token)
		case hid >= 224 && hid <= 231:
			report.Modifier |= 1 << (hid - 224)
		case seen[hid]:
			continue
		case keyCount == len(report.Keys):
			return hidrpc.KeyboardMacroStep{}, fmt.Errorf("at most %d non-modifier keys can be pressed together", len(report.Keys))
		default:
			report.Keys[keyCount] = hid
			keyCount++
			seen[hid] = true
		}
	}
	return report, nil
}

var macroKeyCodes = func() map[string]byte {
	tokens := map[Key]string{
		KeyEscape: "Escape", KeyMinus: "Minus", KeyEqual: "Equal",
		KeyLeftBracket: "BracketLeft", KeyRightBracket: "BracketRight",
		KeyBackslash: "Backslash", KeyIntlBackslash: "IntlBackslash",
		KeySemicolon: "Semicolon", KeyApostrophe: "Quote", KeyGraveAccent: "Backquote",
		KeyComma: "Comma", KeyPeriod: "Period", KeySlash: "Slash",
		KeyContextMenu: "ContextMenu",
		KeyRight:       "ArrowRight", KeyLeft: "ArrowLeft", KeyDown: "ArrowDown", KeyUp: "ArrowUp",
		KeyNumpadDivide: "NumpadDivide", KeyNumpadMultiply: "NumpadMultiply",
		KeyNumpadSubtract: "NumpadSubtract", KeyNumpadAdd: "NumpadAdd",
		KeyNumpadEnter: "NumpadEnter", KeyNumpadDecimal: "NumpadDecimal", KeyNumpadEqual: "NumpadEqual",
		KeyControlLeft: "ControlLeft", KeyShiftLeft: "ShiftLeft", KeyAltLeft: "AltLeft", KeyMetaLeft: "MetaLeft",
		KeyControlRight: "ControlRight", KeyShiftRight: "ShiftRight", KeyAltRight: "AltRight", KeyMetaRight: "MetaRight",
	}
	codes := make(map[string]byte)
	for key := KeyA; key <= KeyMetaRight; key++ {
		hid, ok := KeyToHID(key)
		if !ok {
			continue
		}
		name := key.String()
		codes[strings.ToLower(name)] = hid
		switch {
		case key >= KeyA && key <= KeyZ:
			name = "Key" + name
		case key >= Key1 && key <= Key0:
			name = "Digit" + name
		case key >= KeyNumpad1 && key <= KeyNumpad0:
			name = "Numpad" + strings.TrimPrefix(name, "Num ")
		case tokens[key] != "":
			name = tokens[key]
		default:
			name = strings.ReplaceAll(name, " ", "")
		}
		codes[strings.ToLower(name)] = hid
	}
	return codes
}()
