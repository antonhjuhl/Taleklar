package main

import (
	webview "github.com/jchv/go-webview2"
	"os"
	"path/filepath"
	"runtime"
	"syscall"
	"unsafe"
)

const windowHelp = "Taleklar could not open its window. Check that Microsoft Edge WebView2 Runtime is installed."

func init() { runtime.LockOSThread() }
func showWindow(address string) error {
	u("SetProcessDPIAware")
	dir, _ := os.Getwd()
	width, height := uint(1130), uint(880)
	if w := uint(u("GetSystemMetrics", 0)); w > 0 && w < width+60 {
		width = w - 40
	}
	if h := uint(u("GetSystemMetrics", 1)); h > 0 && h < height+100 {
		height = h - 90
	}
	w := webview.NewWithOptions(webview.WebViewOptions{DataPath: filepath.Join(dir, "WindowData"), AutoFocus: true, WindowOptions: webview.WindowOptions{Title: "Taleklar", Width: width, Height: height, Center: true, IconId: 1}})
	if w == nil {
		showError(windowHelp)
		return nil
	}
	defer w.Destroy()
	w.SetSize(540, 480, webview.HintMin)
	theme := func(name string) {
		bg, fg, edge, night := uint32(0xffffff), uint32(0x292e17), uint32(0xdde4df), uint32(0)
		switch name {
		case "midnight":
			bg, fg, edge, night = 0x372419, 0xfcf4ee, 0x5e4735, 1
		case "lavender":
			bg, fg, edge = 0xfcf5f7, 0x47222f, 0xedd8de
		}
		set := syscall.NewLazyDLL("dwmapi.dll").NewProc("DwmSetWindowAttribute")
		if set.Find() == nil {
			for _, attr := range []struct {
				id    uintptr
				value uint32
			}{{20, night}, {35, bg}, {36, fg}, {34, edge}} {
				set.Call(uintptr(w.Window()), attr.id, uintptr(unsafe.Pointer(&attr.value)), 4)
			}
		}
	}
	_ = w.Bind("taleklarTheme", func(name string) { w.Dispatch(func() { theme(name) }) })
	w.Navigate(address)
	w.Run()
	return nil
}

var findWindow = syscall.NewCallback(func(hwnd, pid uintptr) uintptr {
	var owner uint32
	u("GetWindowThreadProcessId", hwnd, uintptr(unsafe.Pointer(&owner)))
	if uint32(pid) == owner && u("IsWindowVisible", hwnd) != 0 {
		if u("IsIconic", hwnd) != 0 {
			u("ShowWindow", hwnd, 9)
		}
		u("SetForegroundWindow", hwnd)
		return 0
	}
	return 1
})

func focusWindow(pid int) { u("EnumWindows", findWindow, uintptr(pid)) }
