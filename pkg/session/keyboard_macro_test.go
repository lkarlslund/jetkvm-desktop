package session

import (
	"reflect"
	"testing"

	"github.com/lkarlslund/jetkvm-desktop/pkg/protocol/hidrpc"
)

func TestKeyboardMacroReports(t *testing.T) {
	reports, err := keyboardMacroReports([]KeyboardMacroStep{
		{Modifiers: []string{"ControlLeft", "AltLeft"}, Keys: []string{"Delete"}, Delay: 75},
		{Modifiers: []string{"MetaRight"}, Keys: []string{"KeyR"}},
	})
	if err != nil {
		t.Fatal(err)
	}
	want := []hidrpc.KeyboardMacroStep{
		{Modifier: 0x05, Keys: [hidrpc.HidKeyBufferSize]byte{0x4c}, Delay: 50},
		{Delay: 75},
		{Modifier: 0x80, Keys: [hidrpc.HidKeyBufferSize]byte{0x15}, Delay: 50},
		{},
	}
	if !reflect.DeepEqual(reports, want) {
		t.Fatalf("reports = %+v, want %+v", reports, want)
	}
}

func TestKeyboardMacroReportsRejectsInvalidSequence(t *testing.T) {
	for _, step := range []KeyboardMacroStep{
		{Keys: []string{"Unknown"}},
		{Modifiers: []string{"Delete"}},
		{Keys: []string{"KeyA", "KeyB", "KeyC", "KeyD", "KeyE", "KeyF", "KeyG"}},
		{Keys: []string{"Tab"}, Delay: 65536},
	} {
		reports, err := keyboardMacroReports([]KeyboardMacroStep{{Keys: []string{"Tab"}}, step})
		if err == nil || reports != nil {
			t.Fatalf("step %+v: got reports %+v, error %v", step, reports, err)
		}
	}
}
