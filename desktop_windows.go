package main

import (
	_ "embed"
	"fmt"
	"os"
	"os/exec"
	"path/filepath"
	"runtime"
	"strconv"
	"strings"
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
func openURL(url string) {
	shell.NewProc("ShellExecuteW").Call(0, uintptr(unsafe.Pointer(wide("open"))), uintptr(unsafe.Pointer(wide(url))), 0, 0, 1)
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
		return "Åbn Taleklar for at kopiere teksten."
	}
	if !paste {
		return "Kopieret til udklipsholderen."
	}
	held := func() bool {
		return (u("GetAsyncKeyState", 17)|u("GetAsyncKeyState", 18)|u("GetAsyncKeyState", 16))&0x8000 != 0
	}
	for i := 0; i < 40 && held(); i++ {
		time.Sleep(25 * time.Millisecond)
	}
	if target == "0" || activeTarget() != target {
		return "Vinduet skiftede. Brug Ctrl+V."
	}
	if held() {
		return "Kopieret. Brug Ctrl+V."
	}
	type input struct {
		Kind, Pad uint32
		Key, Scan uint16
		Flags     uint32
		Rest      [24]byte
	}
	seq := [4]input{{Kind: 1, Key: 17}, {Kind: 1, Key: 86}, {Kind: 1, Key: 86, Flags: 2}, {Kind: 1, Key: 17, Flags: 2}}
	if u("SendInput", 4, uintptr(unsafe.Pointer(&seq[0])), unsafe.Sizeof(seq[0])) != 4 {
		return "Kopieret. Brug Ctrl+V."
	}
	return "Indsat · også kopieret"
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

func refreshKeys(a *App) { u("PostMessageW", handle.Load(), keyMsg, 0, 0) }
func notify(text string) { notice.Store(text); u("PostMessageW", handle.Load(), infoMsg, 0, 0) }
func hotcode(k string) (uintptr, uintptr) {
	var mods, code uintptr
	for _, item := range strings.Split(k, "+") {
		switch item {
		case "Ctrl":
			mods |= 2
		case "Alt":
			mods |= 1
		case "Shift":
			mods |= 4
		case "Space":
			code = 32
		default:
			if len(item) > 1 {
				n, _ := strconv.Atoi(item[1:])
				code = uintptr(111 + n)
			} else {
				code = uintptr(item[0])
			}
		}
	}
	return mods, code
}
func desktop(a *App) {
	runtime.LockOSThread()
	defer runtime.UnlockOSThread()
	u("SetProcessDPIAware")
	inst, _, _ := kernel.NewProc("GetModuleHandleW").Call(0)
	name := wide("TaleklarFloatingStatus")
	var icon trayIcon
	var key uintptr
	var pressed bool
	var until time.Time
	var caption string
	var color uintptr = 0xb3f4bb
	var font uintptr
	taskbar := u("RegisterWindowMessageW", uintptr(unsafe.Pointer(wide("TaskbarCreated"))))
	tray := func(op uintptr) { shell.NewProc("Shell_NotifyIconW").Call(op, uintptr(unsafe.Pointer(&icon))) }
	proc := syscall.NewCallback(func(hwnd, msg, wp, lp uintptr) uintptr {
		switch msg {
		case taskbar:
			tray(0)
		case keyMsg:
			u("UnregisterHotKey", hwnd, 1)
			a.Lock()
			mods, k := hotcode(a.s.Config.Hotkey)
			key = k
			if u("RegisterHotKey", hwnd, 1, mods|0x4000, key) == 0 {
				a.s.Warning = "Genvejen er optaget. Vælg en anden under Indstillinger."
				if _, err := os.Stat(a.path("valg.json")); os.IsNotExist(err) {
					for _, alt := range []string{"Ctrl+Alt+F9", "Ctrl+Shift+F8", "Ctrl+Alt+F10"} {
						m, k := hotcode(alt)
						if u("RegisterHotKey", hwnd, 1, m|0x4000, k) != 0 {
							key = k
							a.s.Config.Hotkey = alt
							a.s.Warning = ""
							writeJSON(a.path("valg.json"), a.s.Config)
							break
						}
					}
				}
			} else {
				a.s.Warning = ""
			}
			a.Unlock()
		case 0x312:
			a.Lock()
			hold := a.s.Config.Hold
			idle := a.s.State == "idle"
			a.Unlock()
			if !hold || idle {
				a.hotkey()
			}
			if hold && idle {
				pressed = true
				u("SetTimer", hwnd, 2, 30, 0)
			}
		case trayMsg:
			switch lp & 0xffff {
			case 0x202:
				go a.launch()
			case 0x205:
				menu := u("CreatePopupMenu")
				var p point
				u("GetCursorPos", uintptr(unsafe.Pointer(&p)))
				u("AppendMenuW", menu, 0, 1, uintptr(unsafe.Pointer(wide("Åbn Taleklar"))))
				u("AppendMenuW", menu, 0, 2, uintptr(unsafe.Pointer(wide("Afslut"))))
				u("SetForegroundWindow", hwnd)
				n := u("TrackPopupMenu", menu, 0x102, uintptr(p.X), uintptr(p.Y), 0, hwnd, 0)
				u("DestroyMenu", menu)
				if n == 1 {
					go a.launch()
				} else if n == 2 {
					a.shutdown()
				}
			}
		case 0xf:
			var ps [96]byte
			dc := u("BeginPaint", hwnd, uintptr(unsafe.Pointer(&ps[0])))
			r := rect{0, 0, 340, 48}
			brush := gd("CreateSolidBrush", 0x29251b)
			u("FillRect", dc, uintptr(unsafe.Pointer(&r)), brush)
			gd("DeleteObject", brush)
			gd("SetTextColor", dc, color)
			gd("SetBkMode", dc, 1)
			prev := gd("SelectObject", dc, font)
			r.L = 12
			r.R -= 12
			u("DrawTextW", dc, uintptr(unsafe.Pointer(wide(caption))), 0xffffffff, uintptr(unsafe.Pointer(&r)), 0x8825)
			gd("SelectObject", dc, prev)
			u("EndPaint", hwnd, uintptr(unsafe.Pointer(&ps[0])))
		case infoMsg:
			caption, _ = notice.Load().(string)
			until = time.Now().Add(2600 * time.Millisecond)
			u("SetTimer", hwnd, 1, 120, 0)
			u("PostMessageW", hwnd, 0x113, 1, 0)
		case 0x113:
			if wp == 2 {
				if pressed && u("GetAsyncKeyState", key)&0x8000 == 0 {
					pressed = false
					u("KillTimer", hwnd, 2)
					a.Lock()
					if a.s.State == "recording" {
						a.toggle(true, false)
					}
					a.Unlock()
				}
				return 0
			}
			a.Lock()
			state, since, level := a.s.State, a.s.Since, a.s.Level
			a.Unlock()
			color = 0xb3f4bb
			if state == "recording" {
				sec := (time.Now().UnixMilli() - since) / 1000
				caption = fmt.Sprintf("●   Optager    %02d:%02d    %s", sec/60, sec%60, strings.Repeat("ı", 1+level/8))
				color = 0x8cafff
			} else if state == "working" {
				caption = "Skriver lokalt …"
			} else if time.Now().After(until) {
				u("KillTimer", hwnd, 1)
				u("ShowWindow", hwnd, 0)
				return 0
			}
			var area rect
			u("SystemParametersInfoW", 48, 0, uintptr(unsafe.Pointer(&area)), 0)
			u("SetWindowPos", hwnd, ^uintptr(0), uintptr((area.L+area.R-340)/2), uintptr(area.B-80), 340, 48, 0x50)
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
	hwnd := u("CreateWindowExW", 0x08000088, uintptr(unsafe.Pointer(name)), uintptr(unsafe.Pointer(wide("Taleklar"))), 0x80000000, 0, 0, 340, 48, 0, 0, inst, 0)
	if hwnd == 0 {
		showError("Taleklar kunne ikke oprette statusvinduet.")
		return
	}
	handle.Store(hwnd)
	u("SetWindowRgn", hwnd, gd("CreateRoundRectRgn", 0, 0, 341, 49, 44, 44), 0)
	font = gd("CreateFontW", 18, 0, 0, 0, 550, 0, 0, 0, 1, 0, 0, 5, 0, uintptr(unsafe.Pointer(wide("Segoe UI"))))
	icon.Size = uint32(unsafe.Sizeof(icon))
	icon.Wnd = hwnd
	icon.ID = 1
	icon.Flags = 7
	icon.Callback = trayMsg
	icon.Icon = u("LoadIconW", inst, 1)
	if icon.Icon == 0 {
		icon.Icon = u("LoadIconW", 0, 32512)
	}
	copy(icon.Tip[:], syscall.StringToUTF16("Taleklar · Klik for at åbne"))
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
	u("DestroyWindow", hwnd)
	gd("DeleteObject", font)
}
