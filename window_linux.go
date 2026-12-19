package main

import (
	"context"
	"errors"
	"github.com/ebitengine/purego"
	"os"
	"os/exec"
	"os/signal"
	"runtime"
	"strings"
	"sync/atomic"
	"syscall"
)

const windowHelp = "Taleklar needs GTK 3 and WebKitGTK 4.1. Install gtk3 and webkit2gtk-4.1."

func init()               { runtime.LockOSThread() }
func focusWindow(pid int) { syscall.Kill(pid, syscall.SIGUSR1) }
func showWindow(address string) error {
	lib, err := purego.Dlopen("libwebkit2gtk-4.1.so.0", purego.RTLD_NOW|purego.RTLD_GLOBAL)
	if err != nil {
		return errors.New(windowHelp)
	}
	fn := func(dst any, name string) { purego.RegisterLibFunc(dst, lib, name) }
	var initGTK func(uintptr, uintptr) int32
	var newWindow func(int32) uintptr
	var setTitle, setIcon, load func(uintptr, string)
	var setSize func(uintptr, int32, int32)
	var add func(uintptr, uintptr)
	var show, present func(uintptr)
	var connect func(uintptr, string, uintptr, uintptr, uintptr, int32) uint64
	var makeView func() uintptr
	var loop, quit func()
	var onIdle func(uintptr, uintptr) uint32
	fn(&initGTK, "gtk_init_check")
	fn(&newWindow, "gtk_window_new")
	fn(&setTitle, "gtk_window_set_title")
	fn(&setIcon, "gtk_window_set_icon_name")
	fn(&setSize, "gtk_window_set_default_size")
	fn(&add, "gtk_container_add")
	fn(&show, "gtk_widget_show_all")
	fn(&present, "gtk_window_present")
	fn(&makeView, "webkit_web_view_new")
	fn(&load, "webkit_web_view_load_uri")
	fn(&loop, "gtk_main")
	fn(&quit, "gtk_main_quit")
	fn(&connect, "g_signal_connect_data")
	fn(&onIdle, "g_idle_add")
	if initGTK(0, 0) == 0 {
		return errors.New("Could not connect to your desktop.")
	}
	bubble := len(os.Args) == 2 && os.Args[1] == "--bubble"
	window := newWindow(0)
	setTitle(window, "Taleklar")
	setIcon(window, "taleklar")
	setSize(window, 1080, 795)
	if bubble {
		for name, on := range map[string]int32{"gtk_window_set_decorated": 0, "gtk_window_set_accept_focus": 0, "gtk_window_set_resizable": 0, "gtk_window_set_skip_taskbar_hint": 1, "gtk_window_set_keep_above": 1, "gtk_window_set_focus_on_map": 0} {
			var apply func(uintptr, int32)
			fn(&apply, name)
			apply(window, on)
		}
		var move func(uintptr, int32, int32)
		fn(&move, "gtk_window_move")
		var screen func() uintptr
		fn(&screen, "gdk_screen_get_default")
		var width, height func(uintptr) int32
		fn(&width, "gdk_screen_get_width")
		fn(&height, "gdk_screen_get_height")
		sc := screen()
		move(window, (width(sc)-276)/2, height(sc)-134)
		setSize(window, 276, 60)
		address = strings.Replace(address, "/#", "/bubble.html#", 1)
	}
	view := makeView()
	add(window, view)
	var closed atomic.Bool
	connect(window, "destroy", purego.NewCallback(func(_ uintptr, _ uintptr) uintptr { closed.Store(true); quit(); return 0 }), 0, 0, 0)
	wake := make(chan os.Signal, 1)
	signal.Notify(wake, syscall.SIGUSR1)
	defer signal.Stop(wake)
	raise := purego.NewCallback(func(_ uintptr) uintptr {
		if !closed.Load() {
			present(window)
		}
		return 0
	})
	go func() {
		for range wake {
			onIdle(raise, 0)
		}
	}()
	load(view, address)
	show(window)
	loop()
	return nil
}

func (a *App) startBubble(ctx context.Context) {
	exe, e := os.Executable()
	if e != nil {
		return
	}
	cmd := exec.CommandContext(ctx, exe, "--bubble")
	cmd.Dir = a.dir
	cmd.Stdin = strings.NewReader("http://" + a.url + "/#" + a.token)
	go func() { _ = cmd.Run() }()
}
