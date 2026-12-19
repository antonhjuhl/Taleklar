package main

import (
	"fmt"
	"strconv"
	"strings"
)

// Names are shared by the recorder, Win32 virtual keys and X11 keysyms.
type shortcutKey struct {
	vk  uintptr
	x11 string
}

var modifierBits = map[string]uintptr{"Ctrl": 2, "Shift": 4, "Alt": 1, "Win": 8}
var specialKeys = map[string]shortcutKey{
	"Space": {32, "space"}, "Enter": {13, "Return"}, "Tab": {9, "Tab"}, "Backspace": {8, "BackSpace"}, "Delete": {46, "Delete"}, "Insert": {45, "Insert"}, "Home": {36, "Home"}, "End": {35, "End"}, "PageUp": {33, "Prior"}, "PageDown": {34, "Next"}, "ArrowLeft": {37, "Left"}, "ArrowUp": {38, "Up"}, "ArrowRight": {39, "Right"}, "ArrowDown": {40, "Down"}, "Pause": {19, "Pause"}, "CapsLock": {20, "Caps_Lock"}, "ScrollLock": {145, "Scroll_Lock"},
	"Comma": {188, "comma"}, "Period": {190, "period"}, "Minus": {189, "minus"}, "Equal": {187, "equal"}, "Slash": {191, "slash"}, "Backslash": {220, "backslash"}, "Semicolon": {186, "semicolon"}, "Quote": {222, "apostrophe"}, "BracketLeft": {219, "bracketleft"}, "BracketRight": {221, "bracketright"}, "Backquote": {192, "grave"}, "NumpadAdd": {107, "KP_Add"}, "NumpadSubtract": {109, "KP_Subtract"}, "NumpadMultiply": {106, "KP_Multiply"}, "NumpadDivide": {111, "KP_Divide"}, "NumpadDecimal": {110, "KP_Decimal"},
}

func shortcut(hotkey string) (mods, code uintptr, x11 string) {
	parts := strings.Split(hotkey, "+")
	if len(parts) > 5 {
		return 0, 0, ""
	}
	for _, m := range parts[:len(parts)-1] {
		bit := modifierBits[m]
		if bit == 0 || mods&bit != 0 {
			return 0, 0, ""
		}
		mods |= bit
		x11 += map[string]string{"Ctrl": "Control", "Win": "Mod4", "Alt": "Alt", "Shift": "Shift"}[m] + " + "
	}
	key := parts[len(parts)-1]
	if strings.HasPrefix(key, "F") && len(key) > 1 {
		if n, e := strconv.Atoi(key[1:]); e == nil && n > 0 && n <= 24 && key == fmt.Sprintf("F%d", n) {
			return mods, uintptr(n + 111), x11 + key
		}
	}
	if mods == 0 && key != "Pause" && key != "ScrollLock" && key != "CapsLock" {
		return 0, 0, ""
	}
	if len(key) == 1 && strings.Contains("ABCDEFGHIJKLMNOPQRSTUVWXYZ0123456789", key) {
		return mods, uintptr(key[0]), x11 + strings.ToLower(key)
	}
	if len(key) == 7 && strings.HasPrefix(key, "Numpad") && key[6] >= '0' && key[6] <= '9' {
		return mods, uintptr(key[6] - '0' + 96), x11 + "KP_" + key[6:]
	}
	if spec, ok := specialKeys[key]; ok {
		return mods, spec.vk, x11 + spec.x11
	}
	return 0, 0, ""
}
func validShortcut(h string) bool { _, k, _ := shortcut(h); return k != 0 }
