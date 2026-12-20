package main

import (
	"fmt"
	"strconv"
	"strings"
	"time"
)

// Names are shared by the recorder, Win32 virtual keys and X11 keysyms.
type shortcutKey struct {
	vk  uintptr
	x11 string
}

var modifierBits = map[string]uintptr{"Ctrl": 2, "Shift": 4, "Alt": 1, "Win": 8}

// Standalone modifiers and extra mouse buttons remain available to other
// applications on Windows. The desktop only checks the chosen button.
var buttonKeys = map[string]shortcutKey{
	"LeftCtrl": {162, "Control_L"}, "RightCtrl": {163, "Control_R"},
	"LeftShift": {160, "Shift_L"}, "RightShift": {161, "Shift_R"},
	"LeftAlt": {164, "Alt_L"}, "RightAlt": {165, "Alt_R"},
	"LeftWin": {91, "Super_L"}, "RightWin": {92, "Super_R"},
	"Ctrl": {17, "Control_L"}, "Alt": {18, "Alt_L"}, "Shift": {16, "Shift_L"}, "Win": {91, "Super_L"},
	"Mouse4": {5, "b:8"}, "Mouse5": {6, "b:9"}, "MiddleMouse": {4, "b:2"},
}
var specialKeys = map[string]shortcutKey{
	"Escape": {27, "Escape"}, "NumLock": {144, "Num_Lock"}, "PrintScreen": {44, "Print"}, "ContextMenu": {93, "Menu"},
	"IntlBackslash": {226, "less"}, "Æ": {186, "ae"}, "Ø": {192, "oslash"}, "Å": {221, "aring"},
	"AudioVolumeMute": {173, "XF86AudioMute"}, "AudioVolumeDown": {174, "XF86AudioLowerVolume"}, "AudioVolumeUp": {175, "XF86AudioRaiseVolume"},
	"MediaTrackNext": {176, "XF86AudioNext"}, "MediaTrackPrevious": {177, "XF86AudioPrev"}, "MediaStop": {178, "XF86AudioStop"}, "MediaPlayPause": {179, "XF86AudioPlay"},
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
	if spec, ok := buttonKeys[key]; ok {
		if mods != 0 && spec.vk > 6 {
			return 0, 0, ""
		}
		return mods, spec.vk, x11 + spec.x11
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

// Pause the old global binding while assigning a key. The timeout and the
// window close handler restore it even if the webview is interrupted.
func (a *App) captureShortcut(on bool) {
	if a.keyTimer != nil {
		a.keyTimer.Stop()
		a.keyTimer = nil
	} else if !on {
		return
	}
	if on {
		seq := a.keyEpoch + 1
		a.keyEpoch = seq
		a.keyTimer = time.AfterFunc(time.Minute, func() {
			a.Lock()
			defer a.Unlock()
			if seq == a.keyEpoch && !a.closing {
				a.captureShortcut(false)
			}
		})
	}
	refreshKeys(a)
}

func pollingKey(k string) bool {
	parts := strings.Split(k, "+")
	_, ok := buttonKeys[parts[len(parts)-1]]
	return ok
}

// Edge-triggered to avoid repeating when a key is held. A modifier or mouse
// button that was already down on registration must be released first.
type buttonState struct{ down, active bool }

func (p *buttonState) tick(down, match, hold bool) (trigger, stop bool) {
	trigger = down && !p.down && match
	stop = !down && p.active && hold
	if !down {
		p.active = false
	} else if trigger {
		p.active = true
	}
	p.down = down
	return
}

func sameBinding(first, second string) bool {
	if first == "" || second == "" {
		return false
	}
	m, k, _ := shortcut(first)
	n, l, _ := shortcut(second)
	if m == n && k == l {
		return true
	}
	// Generic modifiers trigger on either side.
	for _, group := range []struct{ key, left, right uintptr }{{16, 160, 161}, {17, 162, 163}, {18, 164, 165}} {
		if k == group.key && (l == group.left || l == group.right) || l == group.key && (k == group.left || k == group.right) {
			return true
		}
	}
	// Avoid starting the modifier binding when the other chord is used.
	bit := func(k uintptr) uintptr {
		switch k {
		case 16, 160, 161:
			return 4
		case 17, 162, 163:
			return 2
		case 18, 164, 165:
			return 1
		case 91, 92:
			return 8
		}
		return 0
	}
	return bit(k)&n != 0 || bit(l)&m != 0
}
