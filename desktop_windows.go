package main

import (
	"context"
	_ "embed"
	"fmt"
	"os"
	"os/exec"
	"path/filepath"
	"runtime"

	"sync/atomic"
	"syscall"
	"time"
	"unsafe"
)

//go:embed bundle/windows.gz
var engine []byte

const suffix = ".exe"

func platform() string { return "Windows" }
func quiet(cmd *exec.Cmd) {
	cmd.SysProcAttr = &syscall.SysProcAttr{HideWindow: true, CreationFlags: 0x08000000}
}

var user = syscall.NewLazyDLL("user32.dll")
var kernel = syscall.NewLazyDLL("kernel32.dll")
var shell = syscall.NewLazyDLL("shell32.dll")
var gdi = syscall.NewLazyDLL("gdi32.dll")

func wide(s string) *uint16 { v, _ := syscall.UTF16PtrFromString(s); return v }

//go:uintptrescapes
func u(n string, args ...uintptr) uintptr { r, _, _ := user.NewProc(n).Call(args...); return r }

//go:uintptrescapes
func gd(n string, args ...uintptr) uintptr { r, _, _ := gdi.NewProc(n).Call(args...); return r }
func takeLock(path string) (*os.File, error) {
	h, e := syscall.CreateFile(wide(path), syscall.GENERIC_READ|syscall.GENERIC_WRITE, 0, nil, syscall.OPEN_ALWAYS, syscall.FILE_ATTRIBUTE_NORMAL, 0)
	if e != nil {
		return nil, e
	}
	return os.NewFile(uintptr(h), path), nil
}

func showError(s string) {
	u("MessageBoxW", 0, uintptr(unsafe.Pointer(wide(s))), uintptr(unsafe.Pointer(wide("Taleklar"))), 16)
}
func autostart(on bool) error {
	exe, e := os.Executable()
	if e != nil {
		return e
	}
	key := "HKCU\\Software\\Microsoft\\Windows\\CurrentVersion\\Run"
	args := []string{"delete", key, "/v", "Taleklar", "/f"}
	if on {
		args = []string{"add", key, "/v", "Taleklar", "/t", "REG_SZ", "/d", "\"" + exe + "\" --background", "/f"}
	}
	cmd := exec.Command(filepath.Join(os.Getenv("SystemRoot"), "System32", "reg.exe"), args...)
	quiet(cmd)
	return cmd.Run()
}
func activeTarget() string { return fmt.Sprint(u("GetForegroundWindow")) }
func copyClipboard(s string) bool {
	runtime.LockOSThread()
	defer runtime.UnlockOSThread()
	w, e := syscall.UTF16FromString(s)
	if e != nil {
		return false
	}
	for i := 0; i < 15; i++ {
		if u("OpenClipboard", handle.Load()) == 0 {
			time.Sleep(20 * time.Millisecond)
			continue
		}
		defer u("CloseClipboard")
		mem, _, _ := kernel.NewProc("GlobalAlloc").Call(2, uintptr(2*len(w)))
		if mem == 0 {
			return false
		}
		p, _, _ := kernel.NewProc("GlobalLock").Call(mem)
		if p != 0 {
			kernel.NewProc("RtlMoveMemory").Call(p, uintptr(unsafe.Pointer(&w[0])), uintptr(len(w)*2))
			kernel.NewProc("GlobalUnlock").Call(mem)
			if u("EmptyClipboard") != 0 && u("SetClipboardData", 13, mem) != 0 {
				return true
			}
		}
		kernel.NewProc("GlobalFree").Call(mem)
		return false
	}
	return false
}
func deliver(text, target string, paste bool) string {
	if !copyClipboard(text) {
		return "Open Taleklar to copy your text."
	}
	if !paste {
		return "Copied to clipboard."
	}
	held := func() bool {
		return (u("GetAsyncKeyState", 17)|u("GetAsyncKeyState", 18)|u("GetAsyncKeyState", 16)|u("GetAsyncKeyState", 91)|u("GetAsyncKeyState", 92))&0x8000 != 0
	}
	for i := 0; i < 40 && held(); i++ {
		time.Sleep(25 * time.Millisecond)
	}
	if target == "0" || activeTarget() != target {
		return "Window changed. Press Ctrl+V."
	}
	if held() {
		return "Copied. Press Ctrl+V."
	}
	type input struct {
		Kind, Pad uint32
		Key, Scan uint16
		Flags     uint32
		Rest      [24]byte
	}
	seq := [4]input{{Kind: 1, Key: 17}, {Kind: 1, Key: 86}, {Kind: 1, Key: 86, Flags: 2}, {Kind: 1, Key: 17, Flags: 2}}
	if u("SendInput", 4, uintptr(unsafe.Pointer(&seq[0])), unsafe.Sizeof(seq[0])) != 4 {
		return "Copied. Press Ctrl+V."
	}
	return "Pasted and copied"
}

type point struct{ X, Y int32 }
type rect struct{ L, T, R, B int32 }
type message struct {
	Wnd     uintptr
	Msg     uint32
	W, L    uintptr
	Time    uint32
	Pt      point
	Private uint32
}
type winclass struct {
	Style                         uint32
	Proc                          uintptr
	ClassExtra, WndExtra          int32
	Instance, Icon, Cursor, Brush uintptr
	Menu, Name                    *uint16
}
type trayIcon struct {
	Size                uint32
	Wnd                 uintptr
	ID, Flags, Callback uint32
	Icon                uintptr
	Tip                 [128]uint16
	State, Mask         uint32
	Info                [256]uint16
	Timeout             uint32
	Title               [64]uint16
	InfoFlags           uint32
	GUID                [16]byte
	Balloon             uintptr
}

var handle atomic.Uintptr
var notice atomic.Value

const trayMsg = 0x8001
const keyMsg = 0x8002
const infoMsg = 0x8003

func refreshKeys(a *App)                       { u("PostMessageW", handle.Load(), keyMsg, 0, 0) }
func notify(text string)                       { notice.Store(text); u("PostMessageW", handle.Load(), infoMsg, 0, 0) }
func (a *App) startBubble(ctx context.Context) {}
func hotcode(k string) (uintptr, uintptr) {
	m, v, _ := shortcut(k)
	// Resolve Danish characters with the active layout, including OEM keys.
	r := []rune(k)
	if len(r) > 0 && (r[len(r)-1] == 'Æ' || r[len(r)-1] == 'Ø' || r[len(r)-1] == 'Å') {
		vk := u("VkKeyScanW", uintptr(r[len(r)-1]+32))
		if vk&0xffff == 0xffff || vk&0x0700 != 0 {
			return 0, 0
		}
		v = vk & 255
	}
	return m, v
}

func shortcutAvailable(next, old string) bool {
	if pollingKey(next) {
		return true
	}
	m, k := hotcode(next)
	if k == 0 {
		return false
	}
	prevMod, prevKey := hotcode(old)
	if m == prevMod && k == prevKey {
		return true
	}
	// Probe a new binding on this thread before replacing a working shortcut.
	runtime.LockOSThread()
	defer runtime.UnlockOSThread()
	const probe = 0x5a5
	if u("RegisterHotKey", 0, probe, m|0x4000, k) == 0 {
		return false
	}
	u("UnregisterHotKey", 0, probe)
	return true
}

func keyDown(code uintptr) bool { return u("GetAsyncKeyState", code)&0x8000 != 0 }
func mouseModifiers() uintptr {
	var m uintptr
	if keyDown(18) {
		m |= 1
	}
	if keyDown(17) {
		m |= 2
	}
	if keyDown(16) {
		m |= 4
	}
	if keyDown(91) || keyDown(92) {
		m |= 8
	}
	return m
}
func desktop(a *App) {
	runtime.LockOSThread()
	defer runtime.UnlockOSThread()
	u("SetProcessDPIAware")
	inst, _, _ := kernel.NewProc("GetModuleHandleW").Call(0)
	name := wide("TaleklarFloatingStatus")
	var icon trayIcon
	type binding struct {
		key, mods     uintptr
		button        buttonState
		poll, pressed bool
	}
	var keys [2]binding
	var asking, online bool
	var until time.Time
	var caption string
	var font, small uintptr
	var status, state, mode, theme, stamp string
	var level, frame int
	var smooth int
	const width, height = 268, 56
	taskbar := u("RegisterWindowMessageW", uintptr(unsafe.Pointer(wide("TaskbarCreated"))))
	tray := func(op uintptr) { shell.NewProc("Shell_NotifyIconW").Call(op, uintptr(unsafe.Pointer(&icon))) }
	proc := syscall.NewCallback(func(hwnd, msg, wp, lp uintptr) uintptr {
		switch msg {
		case taskbar:
			tray(0)
		case keyMsg:
			a.Lock()
			defer a.Unlock()
			u("KillTimer", hwnd, 2)
			u("KillTimer", hwnd, 3)
			for i := range keys {
				u("UnregisterHotKey", hwnd, uintptr(i+1))
				keys[i] = binding{}
			}
			if a.keyTimer != nil {
				return 0
			}
			a.s.Warning = ""
			for i, combo := range []string{a.s.Config.Hotkey, a.s.Config.AskKey} {
				if combo == "" {
					continue
				}
				b := &keys[i]
				b.mods, b.key = hotcode(combo)
				b.poll = pollingKey(combo)
				if b.poll {
					b.button = buttonState{down: keyDown(b.key)}
					u("SetTimer", hwnd, 3, 16, 0)
				} else if b.key == 0 || u("RegisterHotKey", hwnd, uintptr(i+1), b.mods|0x4000, b.key) == 0 {
					if i == 0 {
						if _, err := os.Stat(a.path("valg.json")); os.IsNotExist(err) {
							for _, alt := range []string{"Ctrl+Alt+F9", "Ctrl+Shift+F8", "Ctrl+Alt+F10"} {
								m, k := hotcode(alt)
								if !sameBinding(alt, a.s.Config.AskKey) && u("RegisterHotKey", hwnd, 1, m|0x4000, k) != 0 {
									b.key, b.mods = k, m
									a.s.Config.Hotkey = alt
									writeJSON(a.path("valg.json"), a.s.Config)
									break
								}
							}
							if a.s.Config.Hotkey != combo {
								continue
							}
						}
					}
					b.key = 0
					a.s.Warning += []string{"Dictate", "Ask AI"}[i] + " shortcut unavailable. Choose another in Settings. "
				}
			}
		case 0x312:
			if wp < 1 || wp > 2 {
				return 0
			}
			b := &keys[wp-1]
			ask := wp == 2
			a.Lock()
			hold := a.s.Config.Hold
			idle := a.s.State == "idle"
			allowed := a.keyTimer == nil && !b.poll && lp>>16 == b.key && (idle || !hold && a.s.State == "recording" && ask == a.s.AskActive)
			a.Unlock()
			if allowed {
				a.hotkey(ask)
				if hold && idle {
					b.pressed = true
					u("SetTimer", hwnd, 2, 30, 0)
				}
			}
		case trayMsg:
			switch lp & 0xffff {
			case 0x202:
				go a.launch()
			case 0x205:
				menu := u("CreatePopupMenu")
				var p point
				u("GetCursorPos", uintptr(unsafe.Pointer(&p)))
				u("AppendMenuW", menu, 0, 1, uintptr(unsafe.Pointer(wide("Open Taleklar"))))
				u("AppendMenuW", menu, 0, 2, uintptr(unsafe.Pointer(wide("Quit"))))
				u("SetForegroundWindow", hwnd)
				n := u("TrackPopupMenu", menu, 0x102, uintptr(p.X), uintptr(p.Y), 0, hwnd, 0)
				u("DestroyMenu", menu)
				if n == 1 {
					go a.launch()
				} else if n == 2 {
					a.shutdown()
				}
			}
		case 0x21: // MA_NOACTIVATE keeps the insertion target focused
			return 3
		case 0x201:
			x, y := int(lp&65535), int((lp>>16)&65535)
			if !asking && x >= 6 && x < 262 && y >= 26 && y < 54 {
				a.Lock()
				k := modes[(x-6)/64]
				if a.pickMode(k) == nil {
					mode = k
				}
				a.Unlock()
				u("InvalidateRect", hwnd, 0, 0)
			}
			return 0
		case 0x20:
			if state == "recording" {
				u("SetCursor", u("LoadCursorW", 0, 32649))
				return 1
			}
			return u("DefWindowProcW", hwnd, msg, wp, lp)
		case 0x14:
			return 1
		case 0xf:
			var ps [96]byte
			front := u("BeginPaint", hwnd, uintptr(unsafe.Pointer(&ps[0])))
			dc := gd("CreateCompatibleDC", front)
			bmp := gd("CreateCompatibleBitmap", front, width, height)
			prevBmp := gd("SelectObject", dc, bmp)
			prevPen := gd("SelectObject", dc, gd("GetStockObject", 8))
			gd("SetBkMode", dc, 1)
			fill := func(x, y, w, h, r int, bg uintptr) {
				brush := gd("CreateSolidBrush", bg)
				old := gd("SelectObject", dc, brush)
				gd("RoundRect", dc, uintptr(x), uintptr(y), uintptr(x+w+1), uintptr(y+h+1), uintptr(r), uintptr(r))
				gd("SelectObject", dc, old)
				gd("DeleteObject", brush)
			}
			printAt := func(txt string, x, y, w, h int, fg, face uintptr, center bool) {
				r := rect{int32(x), int32(y), int32(x + w), int32(y + h)}
				old := gd("SelectObject", dc, face)
				gd("SetTextColor", dc, fg)
				flags := uintptr(0x8824)
				if center {
					flags++
				}
				u("DrawTextW", dc, uintptr(unsafe.Pointer(wide(txt))), 0xffffffff, uintptr(unsafe.Pointer(&r)), flags)
				gd("SelectObject", dc, old)
			}
			bg, fg, muted, highlight, edge := uintptr(0x302115), uintptr(0xfcf5ed), uintptr(0xdfcbbb), uintptr(0xfde683), uintptr(0x594431)
			switch theme {
			case "forest":
				bg, fg, muted, highlight, edge = 0x342819, 0xfcfff7, 0xd4e7d4, 0x92feda, 0x5c5140
			case "lavender":
				bg, fg, muted, highlight, edge = 0x472934, 0xfffaff, 0xedd9e6, 0xffc7e4, 0x765264
			}
			fill(0, 0, width, height, 1, edge)
			fill(1, 1, width-2, height-2, 24, bg)
			if state == "recording" || state == "working" {
				dot := highlight
				if state == "recording" {
					dot = 0x8580ff
				}
				fill(14, 10, 7, 7, 7, dot)
				printAt(status, 29, 2, 91, 23, fg, font, false)
				printAt(stamp, 116, 2, 45, 23, muted, small, true)
				for i := 0; i < 15; i++ {
					h := 4 + i/2
					bar := edge
					if state == "recording" && i*100 < smooth*15 || state == "working" && ((i+18-frame%18)%18) < 4 {
						bar = highlight
					}
					fill(176+i*5, 14-h/2, 3, h, 2, bar)
				}
				if asking {
					label := "Ask AI   ·   Local conversation"
					if online {
						label = "Ask AI   ·   Web search"
					}
					printAt(label, 6, 26, width-12, 24, highlight, small, true)
				} else {
					for i, title := range []string{"Original", "Clean", "Compact", "Summary"} {
						x := 6 + i*64
						col := muted
						if modes[i] == mode {
							fill(x, 27, 62, 23, 13, highlight)
							col = bg
						}
						printAt(title, x, 26, 62, 24, col, small, true)
					}
				}
			} else {
				fill(14, 24, 7, 7, 7, highlight)
				printAt(caption, 30, 1, width-42, height-2, fg, font, false)
			}
			gd("BitBlt", front, 0, 0, width, height, dc, 0, 0, 0x00cc0020)
			gd("SelectObject", dc, prevPen)
			gd("SelectObject", dc, prevBmp)
			gd("DeleteObject", bmp)
			gd("DeleteDC", dc)
			u("EndPaint", hwnd, uintptr(unsafe.Pointer(&ps[0])))
		case infoMsg:
			caption, _ = notice.Load().(string)
			until = time.Now().Add(1550 * time.Millisecond)
			u("SetTimer", hwnd, 1, 80, 0)
			u("PostMessageW", hwnd, 0x113, 1, 0)
		case 0x113:
			if wp == 2 || wp == 3 {
				anyHeld := false
				for i := range keys {
					b := &keys[i]
					if wp == 2 && !b.pressed || wp == 3 && !b.poll {
						continue
					}
					down := keyDown(b.key)
					if b.poll && down == b.button.down {
						continue
					}
					ask := i == 1
					a.Lock()
					hold := a.s.Config.Hold
					recording := a.s.State == "recording" && a.s.AskActive == ask
					match := a.keyTimer == nil && !a.closing && (a.s.State == "idle" || !hold && recording) && (b.key > 6 || !down || b.mods == mouseModifiers())
					trigger, stop := false, false
					if b.poll {
						trigger, stop = b.button.tick(down, match, hold)
					} else {
						b.pressed = down
						anyHeld = anyHeld || down
						stop = !down
					}
					if stop && recording {
						a.beginRecording(true, false, ask)
					}
					a.Unlock()
					if trigger {
						a.hotkey(ask)
					}
				}
				if wp == 2 && !anyHeld {
					u("KillTimer", hwnd, 2)
				}
				return 0
			}
			a.Lock()
			state, level, mode, theme = a.s.State, a.s.Level, a.s.CurrentMode, a.s.Config.Theme
			asking, online = a.s.AskActive, a.s.AskWeb
			since, stage := a.s.Since, a.s.Stage
			a.Unlock()
			smooth = max(level, smooth-8)
			frame++
			if state == "recording" {
				sec := max(0, (time.Now().UnixMilli()-since)/1000)
				stamp = fmt.Sprintf("%02d:%02d", sec/60, sec%60)
				status = "Recording"
				if asking {
					status = "Listening"
				}
			} else if state == "working" {
				status = stage
			} else if time.Now().After(until) {
				u("KillTimer", hwnd, 1)
				u("ShowWindow", hwnd, 0)
				return 0
			}
			var area rect
			u("SystemParametersInfoW", 48, 0, uintptr(unsafe.Pointer(&area)), 0)
			u("SetWindowPos", hwnd, ^uintptr(0), uintptr((area.L+area.R-width)/2), uintptr(area.B-height-18), width, height, 0x50)
			u("InvalidateRect", hwnd, 0, 0)
		case 0x10:
			a.shutdown()
		case 0x8004:
			u("PostQuitMessage", 0)
		default:
			return u("DefWindowProcW", hwnd, msg, wp, lp)
		}
		return 0
	})
	wc := winclass{Proc: proc, Instance: inst, Name: name, Cursor: u("LoadCursorW", 0, 32512)}
	u("RegisterClassW", uintptr(unsafe.Pointer(&wc)))
	hwnd := u("CreateWindowExW", 0x08000088, uintptr(unsafe.Pointer(name)), uintptr(unsafe.Pointer(wide("Taleklar"))), 0x80000000, 0, 0, width, height, 0, 0, inst, 0)
	if hwnd == 0 {
		showError("Could not open the recording indicator.")
		return
	}
	handle.Store(hwnd)
	u("SetWindowRgn", hwnd, gd("CreateRoundRectRgn", 0, 0, width+1, height+1, 26, 26), 0)
	small = gd("CreateFontW", 14, 0, 0, 0, 550, 0, 0, 0, 1, 0, 0, 5, 0, uintptr(unsafe.Pointer(wide("Segoe UI"))))
	font = gd("CreateFontW", 16, 0, 0, 0, 550, 0, 0, 0, 1, 0, 0, 5, 0, uintptr(unsafe.Pointer(wide("Segoe UI"))))
	icon.Size = uint32(unsafe.Sizeof(icon))
	icon.Wnd = hwnd
	icon.ID = 1
	icon.Flags = 7
	icon.Callback = trayMsg
	icon.Icon = u("LoadIconW", inst, 1)
	if icon.Icon == 0 {
		icon.Icon = u("LoadIconW", 0, 32512)
	}
	copy(icon.Tip[:], syscall.StringToUTF16("Taleklar · Click to open"))
	tray(0)
	refreshKeys(a)
	go func() { <-a.quit; u("PostMessageW", hwnd, 0x8004, 0, 0) }()
	var m message
	for {
		r := u("GetMessageW", uintptr(unsafe.Pointer(&m)), 0, 0, 0)
		if int32(r) <= 0 {
			break
		}
		u("TranslateMessage", uintptr(unsafe.Pointer(&m)))
		u("DispatchMessageW", uintptr(unsafe.Pointer(&m)))
	}
	tray(2)
	u("UnregisterHotKey", hwnd, 1)
	u("UnregisterHotKey", hwnd, 2)
	u("DestroyWindow", hwnd)
	gd("DeleteObject", font)
	gd("DeleteObject", small)
}

func launchSource(link string) {
	op, path := wide("open"), wide(link)
	shell.NewProc("ShellExecuteW").Call(0, uintptr(unsafe.Pointer(op)), uintptr(unsafe.Pointer(path)), 0, 0, 1)
	runtime.KeepAlive(op)
	runtime.KeepAlive(path)
}
