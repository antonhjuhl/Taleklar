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
