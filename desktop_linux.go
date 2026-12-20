package main

import (
	"context"
	_ "embed"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"os"
	"os/exec"
	"path/filepath"
	"strings"
	"syscall"
	"time"
)

//go:embed bundle/linux.gz
var engine []byte

const suffix = ""

func wayland() bool {
	return os.Getenv("XDG_SESSION_TYPE") == "wayland" || os.Getenv("WAYLAND_DISPLAY") != ""
}
func platform() string {
	if wayland() {
		return "Wayland"
	}
	return "X11"
}
func quiet(cmd *exec.Cmd) {}
func showError(s string)  { fmt.Fprintln(os.Stderr, s); notify(s) }
func takeLock(path string) (*os.File, error) {
	f, e := os.OpenFile(path, os.O_CREATE|os.O_RDWR, 0600)
	if e != nil {
		return nil, e
	}
	if e = syscall.Flock(int(f.Fd()), syscall.LOCK_EX|syscall.LOCK_NB); e != nil {
		f.Close()
		return nil, e
	}
	return f, nil
}
func notify(s string) { go exec.Command("notify-send", "-t", "3000", "Taleklar", s).Run() }
func autostart(on bool) error {
	exe, e := os.Executable()
	if e != nil {
		return e
	}
	dir, e := os.UserConfigDir()
	if e != nil {
		return e
	}
	path := filepath.Join(dir, "autostart", "taleklar.desktop")
	if !on {
		e = os.Remove(path)
		if os.IsNotExist(e) {
			return nil
		}
		return e
	}
	if strings.ContainsAny(exe, "\n\r\"%$`\\") {
		return errors.New("Move Taleklar to a path without special characters.")
	}
	if e = os.MkdirAll(filepath.Dir(path), 0700); e != nil {
		return e
	}
	return atomicWrite(path, []byte("[Desktop Entry]\nType=Application\nName=Taleklar\nExec=\""+exe+"\" --background\n"), 0600)
}
func devices() []Device {
	out := []Device{{"default", "System default"}}
	ctx, cancel := context.WithTimeout(context.Background(), 3*time.Second)
	defer cancel()
	b, e := exec.CommandContext(ctx, "pactl", "-f", "json", "list", "sources").Output()
	var ds []struct{ Name, Description string }
	if e == nil && json.Unmarshal(b, &ds) == nil {
		for _, d := range ds {
			if !strings.HasSuffix(d.Name, ".monitor") {
				out = append(out, Device{d.Name, d.Description})
			}
		}
		return out
	}
	b, _ = exec.CommandContext(ctx, "pactl", "list", "short", "sources").Output()
	for _, line := range strings.Split(string(b), "\n") {
		fields := strings.Fields(line)
		if len(fields) > 1 && !strings.HasSuffix(fields[1], ".monitor") {
			out = append(out, Device{fields[1], fields[1]})
		}
	}
	return out
}
func record(mic string, stop <-chan struct{}, feed func([]byte)) error {
	args := []string{"--raw", "--format=s16le", "--rate=16000", "--channels=1", "--latency-msec=70", "--client-name=Taleklar"}
	if mic != "default" {
		args = append(args, "--device="+mic)
	}
	cmd := exec.Command("parec", args...)
	r, e := cmd.StdoutPipe()
	if e != nil {
		return e
	}
	if e = cmd.Start(); e != nil {
		return errors.New("Install libpulse to use your microphone.")
	}
	finished := make(chan struct{})
	defer close(finished)
	go func() {
		select {
		case <-stop:
			cmd.Process.Kill()
		case <-finished:
		}
	}()
	b := make([]byte, 1600)
	for {
		n, e := io.ReadFull(r, b)
		if n >= 2 {
			feed(b[:n-n%2])
		}
		if e != nil {
			break
		}
	}
	cmd.Wait()
	select {
	case <-stop:
		return nil
	default:
		return errors.New("Check your microphone and PulseAudio or PipeWire Pulse service.")
	}
}
func activeTarget() string {
	if wayland() {
		return ""
	}
	ctx, cancel := context.WithTimeout(context.Background(), time.Second)
	defer cancel()
	b, _ := exec.CommandContext(ctx, "xdotool", "getactivewindow").Output()
	return strings.TrimSpace(string(b))
}
func deliver(text, target string, paste bool) string {
	cmd := exec.Command("xclip", "-selection", "clipboard", "-in")
	if wayland() {
		cmd = exec.Command("wl-copy")
	}
	cmd.Stdin = strings.NewReader(text)
	if cmd.Run() != nil {
		return "Open Taleklar to copy your text."
	}
	if paste && target != "" && !wayland() && activeTarget() == target {
		if exec.Command("xdotool", "key", "--clearmodifiers", "ctrl+v").Run() == nil {
			return "Pasted and copied"
		}
	}
	return "Copied. Press Ctrl+V."
}

// The compositor owns shortcuts on Wayland. On X11 xbindkeys reports failures.
func shortcutAvailable(string, string) bool { return true }

var renew = make(chan struct{}, 1)

func refreshKeys(a *App) {
	select {
	case renew <- struct{}{}:
	default:
	}
}
func desktop(a *App) {
	exe, _ := os.Executable()
	if wayland() {
		a.Lock()
		a.s.Warning = "Wayland · Assign a desktop shortcut to " + exe + " --toggle for Dictate and " + exe + " --ask for Ask AI. Paste with Ctrl+V."
		a.Unlock()
		<-a.quit
		return
	}
	for {
		a.Lock()
		key := a.s.Config.Hotkey
		askKey := a.s.Config.AskKey
		if a.keyTimer != nil {
			a.Unlock()
			select {
			case <-a.quit:
				return
			case <-renew:
				continue
			}
		}
		a.s.Warning = ""
		a.Unlock()
		_, _, key = shortcut(key)
		path := a.path("xbindkeys.conf")
		binding := fmt.Sprintf("\"%s --toggle\"\n  %s\n", exe, key)
		if askKey != "" {
			_, _, name := shortcut(askKey)
			binding += fmt.Sprintf("\n\"%s --ask\"\n  %s\n", exe, name)
		}
		ctx, cancel := context.WithCancel(context.Background())
		cmd := exec.CommandContext(ctx, "xbindkeys", "-n", "-f", path)
		exited := make(chan struct{})
		if strings.ContainsAny(exe, " ;&|<>$()\n\r\\`\"'") || atomicWrite(path, []byte(binding), 0600) != nil || cmd.Start() != nil {
			close(exited)
		} else {
			go func() { cmd.Wait(); close(exited) }()
		}
		select {
		case <-a.quit:
			cancel()
			return
		case <-renew:
			cancel()
			<-exited
			continue
		case <-exited:
			a.Lock()
			a.s.Warning = "Shortcut unavailable. Install xbindkeys or assign a shortcut to " + exe + " --toggle."
			a.Unlock()
		}
		cancel()
		select {
		case <-a.quit:
			return
		case <-renew:
		}
	}
}

func launchSource(link string) { _ = exec.Command("xdg-open", link).Run() }
