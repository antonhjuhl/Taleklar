package main

import (
	"context"
	"crypto/rand"
	"crypto/subtle"
	"embed"
	"encoding/hex"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"io/fs"
	"net"
	"net/http"
	"os"
	"os/exec"
	"path/filepath"
	"runtime"
	"runtime/debug"
	"slices"
	"strings"
	"sync"
	"time"
)

//go:embed ui/* build/*-LICENSE.txt
var assets embed.FS

const version = "0.4.0"

var modes = []string{"raw", "clean", "compact", "short"}

type Config struct {
	AskKey, AskModel                           string
	Model, Language, Mic, Hotkey, Mode, Prompt string
	Theme, Editing, Summary, Vocabulary        string
	Days                                       int
	Hold, AutoPaste, Autostart, AI             bool
}

func defaults() Config {
	return Config{AskKey: "Ctrl+Alt+J", Model: "small", Language: "auto", Mic: "default", Hotkey: "Ctrl+Alt+K", Mode: "clean", Theme: "system", Editing: "local", Summary: "local", Days: 30, AutoPaste: true}
}
func (c Config) validate() error {
	if c.AskModel != "" {
		if _, ok := writers[c.AskModel]; !ok {
			return errors.New("Choose an available Ask AI model.")
		}
	}
	if c.AskKey != "" && sameBinding(c.AskKey, c.Hotkey) {
		return errors.New("Choose different shortcuts for Dictate and Ask AI.")
	}
	if !validShortcut(c.Hotkey) || c.AskKey != "" && !validShortcut(c.AskKey) {
		return errors.New("Choose one key or a shortcut such as Ctrl+Shift+9. Try F8, RightCtrl or Mouse4.")
	}
	if _, ok := speech[c.Model]; !ok || !slices.Contains([]string{"auto", "da", "en", "sv", "no", "de", "fr", "es"}, c.Language) || !slices.Contains(modes, c.Mode) || !slices.Contains([]int{0, 1, 7, 30, 90, -1}, c.Days) || len(c.Prompt) > 1200 || len(c.Mic) > 512 || len(c.Vocabulary) > 1000 {
		return errors.New("Check the settings and shortcut.")
	}
	if !slices.Contains([]string{"forest", "midnight", "lavender", "system"}, c.Theme) {
		return errors.New("Choose a theme.")
	}
	for _, m := range []string{c.Editing, c.Summary} {
		if !slices.Contains([]string{"local", "ai", "deep", "editor", "pro"}, m) {
			return errors.New("Choose a supported writing model.")
		}
	}
	return nil
}

type Entry struct {
	ID            string
	When          int64
	Seconds       int
	Mode          string
	Texts         map[string]string
	AI            bool
	Rebuilt       []string
	PreviousShort string
	Engines       map[string]string
	Edition       int
}
type Device struct{ ID, Name string }
type Status struct {
	AskActive, AskWeb, WebNext                                     bool
	ChatRevision, AskPage                                          uint64
	AskNote                                                        string
	CurrentMode, Stage, Refining, RefineMode, Engine               string
	Elapsed                                                        int64
	Config                                                         Config
	Platform, Version, State, Message, Warning, Download, Delivery string
	Since                                                          int64
	Level, Progress, Revision                                      int
	Ready                                                          map[string]bool
	Storage                                                        map[string]int64
}
type App struct {
	chat []Turn
	sync.Mutex
	dir, url, token string
	s               Status
	history         []Entry
	last            *Entry
	stop            chan struct{}
	cancel          context.CancelFunc
	cancelDL        context.CancelFunc
	cancelRefine    context.CancelFunc
	job             uint64
	quit            chan struct{}
	once            sync.Once
	workers         sync.WaitGroup
	closing         bool
	window          *exec.Cmd
	keyTimer        *time.Timer
	keyEpoch        uint64
}

func id() string {
	b := make([]byte, 24)
	if _, e := rand.Read(b); e != nil {
		panic(e)
	}
	return hex.EncodeToString(b)
}
func atomicWrite(path string, b []byte, mode os.FileMode) error {
	f, e := os.CreateTemp(filepath.Dir(path), ".tmp-*")
	if e != nil {
		return e
	}
	defer os.Remove(f.Name())
	if e = f.Chmod(mode); e == nil {
		_, e = f.Write(b)
	}
	if e == nil {
		e = f.Sync()
	}
	ce := f.Close()
	if e != nil {
		return e
	}
	if ce != nil {
		return ce
	}
	return os.Rename(f.Name(), path)
}
func writeJSON(path string, v any) error {
	b, e := json.Marshal(v)
	if e != nil {
		return e
	}
	return atomicWrite(path, b, 0600)
}
func readJSON(path string, v any) error {
	b, e := os.ReadFile(path)
	if os.IsNotExist(e) {
		return nil
	}
	if e != nil {
		return e
	}
	return json.Unmarshal(b, v)
}
func (a *App) path(name string) string { return filepath.Join(a.dir, name) }
func (a *App) saveHistory(h []Entry) error {
	if err := writeJSON(a.path("historik.json"), h); err != nil {
		return err
	}
	a.history = h
	a.s.Revision++
	return nil
}
func (a *App) purge() error {
	days := a.s.Config.Days
	if days < 0 {
		return nil
	}
	cutoff := time.Now().AddDate(0, 0, -days).UnixMilli()
	h := make([]Entry, 0, len(a.history))
	for _, r := range a.history {
		if days > 0 && r.When > cutoff {
			h = append(h, r)
		}
	}
	if days > 0 && a.last != nil && a.last.When <= cutoff {
		a.last = nil
		a.s.Revision++
	}
	if len(h) != len(a.history) {
		return a.saveHistory(h)
	}
	return nil
}
func (a *App) configure(c Config) error {
	if e := c.validate(); e != nil {
		return e
	}
	if a.s.State != "idle" {
		return errors.New("Finish recording or processing before changing settings.")
	}
	for _, m := range []string{c.Editing, c.Summary} {
		if m != "local" && !a.s.Ready[m] {
			return errors.New("Download this model first.")
		}
	}
	c.AI = false
	old := a.s.Config
	if c.AskKey != "" && c.AskKey != old.AskKey && !shortcutAvailable(c.AskKey, old.AskKey) {
		return errors.New("Ask AI shortcut unavailable. Choose a different key.")
	}
	if c.Hotkey != old.Hotkey && !shortcutAvailable(c.Hotkey, old.Hotkey) {
		return errors.New("This shortcut is unavailable. Your previous key is still set.")
	}
	if c.Autostart != old.Autostart {
		if e := autostart(c.Autostart); e != nil {
			return e
		}
	}
	if err := writeJSON(a.path("valg.json"), c); err != nil {
		if c.Autostart != old.Autostart {
			autostart(old.Autostart)
		}
		return err
	}
	a.s.Config = c
	if c.Hotkey != old.Hotkey || c.AskKey != old.AskKey || c.Hold != old.Hold {
		a.s.Warning = ""
		go refreshKeys(a)
	}
	if c.Days == 0 && old.Days != 0 {
		a.last = nil
		a.s.Revision++
	}
	if c.Model != old.Model {
		a.s.Message = ""
	}
	return a.purge()
}
func (a *App) shutdown() { a.once.Do(func() { close(a.quit) }) }
func (a *App) launch() {
	a.Lock()
	if a.closing {
		a.Unlock()
		return
	}
	if a.window != nil {
		pid := a.window.Process.Pid
		a.Unlock()
		focusWindow(pid)
		return
	}
	file, e := os.Executable()
	if e != nil {
		a.Unlock()
		showError(e.Error())
		return
	}
	cmd := exec.Command(file, "--window")
	cmd.Dir = a.dir
	cmd.Stdin = strings.NewReader("http://" + a.url + "/#" + a.token)
	if e = cmd.Start(); e != nil {
		a.Unlock()
		showError(e.Error())
		return
	}
	a.window = cmd
	a.Unlock()
	err := cmd.Wait()
	a.Lock()
	a.window = nil
	a.s.WebNext = false
	a.s.AskPage = 0
	a.captureShortcut(false)
	closing := a.closing
	a.Unlock()
	if err != nil && !closing {
		showError(windowHelp)
	}
}
func (a *App) handler() http.Handler {
	site, _ := fs.Sub(assets, "ui")
	files := http.FileServer(http.FS(site))
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Cache-Control", "no-store")
		w.Header().Set("Content-Security-Policy", "default-src 'self'; connect-src 'self'; style-src 'self' 'unsafe-inline'; frame-ancestors 'none'; form-action 'none'; base-uri 'none'; object-src 'none'")
		w.Header().Set("X-Content-Type-Options", "nosniff")
		w.Header().Set("Referrer-Policy", "no-referrer")
		if r.Host != a.url || (r.Header.Get("Origin") != "" && r.Header.Get("Origin") != "http://"+a.url) {
			http.Error(w, "Denied", 403)
			return
		}
		if r.URL.Path == "/licenses" {
			w.Header().Set("Content-Type", "text/plain; charset=utf-8")
			for _, name := range []string{"whisper", "model", "llama", "qwen", "go", "runtime", "desktop"} {
				b, _ := assets.ReadFile("build/" + name + "-LICENSE.txt")
				fmt.Fprintf(w, "%s\n%s\n\n", name, b)
			}
			return
		}
		if !strings.HasPrefix(r.URL.Path, "/api/") {
			files.ServeHTTP(w, r)
			return
		}
		if r.Method != "POST" || subtle.ConstantTimeCompare([]byte(r.Header.Get("X-Taleklar")), []byte(a.token)) != 1 {
			http.Error(w, "Denied", 403)
			return
		}
		w.Header().Set("Content-Type", "application/json")
		op := strings.TrimPrefix(r.URL.Path, "/api/")
		body := json.NewDecoder(http.MaxBytesReader(w, r.Body, 16384))
		if op == "devices" {
			json.NewEncoder(w).Encode(devices())
			return
		}
		var data any = true
		var err error
		var in struct {
			Key    string
			Config Config
		}
		if r.ContentLength != 0 && body.Decode(&in) != nil {
			http.Error(w, "Invalid request.", 400)
			return
		}
		a.Lock()
		defer a.Unlock()
		switch op {
		case "open":
			go a.launch()
		case "status":
			data = a.s
		case "chat":
			data = a.chat
		case "newChat":
			err = a.clearChat()
		case "webNext":
			if a.s.AskActive || a.s.State != "idle" {
				err = errors.New("Wait for the current question to finish.")
			} else {
				a.s.WebNext = in.Key == "on"
			}
		case "question":
			err = a.typedQuestion(in.Key)
		case "ask", "askVoice":
			err = a.toggleAsk(op == "ask")
		case "source":
			err = a.openSource(in.Key)
		case "history":
			data = map[string]any{"items": a.history, "last": a.last}
		case "keyCapture":
			if in.Key == "start" && a.s.State != "idle" {
				err = errors.New("Finish dictating before setting a shortcut.")
			} else {
				a.captureShortcut(in.Key == "start")
			}
		case "config":
			err = a.configure(in.Config)
			a.captureShortcut(false)
		case "get":
			err = a.download(in.Key)
		case "cancelGet":
			if a.cancelDL != nil {
				a.cancelDL()
			}
		case "forget":
			err = a.forget(in.Key)
		case "delete":
			if in.Key == "all" || in.Key == a.s.Refining {
				a.stopRefinement()
			}
			h := []Entry{}
			for _, r := range a.history {
				if in.Key != "all" && r.ID != in.Key {
					h = append(h, r)
				}
			}
			err = a.saveHistory(h)
			if err == nil && a.last != nil && (in.Key == "all" || a.last.ID == in.Key) {
				a.last = nil
				a.s.Delivery = ""
			}
		case "mode":
			err = a.pickMode(in.Key)
		case "rewrite":
			err = a.retryWriting(in.Key)
		case "record", "test", "toggle":
			err = a.toggle(op == "toggle", op == "test")
		case "cancel":
			if a.cancel != nil {
				a.cancel()
			}
		case "exit":
			go a.shutdown()
		default:
			http.NotFound(w, r)
			return
		}
		if err != nil {
			http.Error(w, err.Error(), 400)
			return
		}
		json.NewEncoder(w).Encode(data)
	})
}

type Instance struct{ URL, Token, Version string }

func run() error {
	if len(os.Args) == 2 && (os.Args[1] == "--window" || runtime.GOOS == "linux" && os.Args[1] == "--bubble") {
		b, err := io.ReadAll(io.LimitReader(os.Stdin, 160))
		addr := string(b)
		if err != nil || !localAddress.MatchString(addr) {
			return errors.New("Start Taleklar without --window.")
		}
		return showWindow(addr)
	}
	dir := os.Getenv("TALEKLAR_HOME")
	if dir == "" {
		d, e := os.UserConfigDir()
		if e != nil {
			return e
		}
		dir = filepath.Join(d, "Taleklar")
		if runtime.GOOS == "windows" && os.Getenv("LOCALAPPDATA") != "" {
			dir = filepath.Join(os.Getenv("LOCALAPPDATA"), "Taleklar")
		}
	}
	dir, _ = filepath.Abs(dir)
	if err := os.MkdirAll(dir, 0700); err != nil {
		return err
	}
	a := &App{dir: dir, token: id(), quit: make(chan struct{}), s: Status{Config: defaults(), Version: version, Platform: platform(), State: "idle", Ready: map[string]bool{}}}
	bg := slices.Contains(os.Args, "--background")
	ask := slices.Contains(os.Args, "--ask")
	toggle := ask || slices.Contains(os.Args, "--toggle")
	lock, e := takeLock(a.path("app.lock"))
	if e != nil {
		var x Instance
		if readJSON(a.path("session.json"), &x) != nil || !strings.HasPrefix(x.URL, "127.0.0.1:") || len(x.Token) != 48 {
			return errors.New("Could not lock the Taleklar data directory.")
		}
		if x.Version != version {
			return errors.New("Another version is running. Quit it from the tray or power button, then reopen Taleklar.")
		}
		host, _, er := net.SplitHostPort(x.URL)
		if er != nil || host != "127.0.0.1" {
			return errors.New("Invalid local address.")
		}
		a.url = x.URL
		a.token = x.Token
		if toggle || !bg {
			op := "open"
			if toggle {
				op = "toggle"
				if ask {
					op = "ask"
				}
			}
			req, _ := http.NewRequest("POST", "http://"+x.URL+"/api/"+op, nil)
			req.Header.Set("X-Taleklar", x.Token)
			c := http.Client{Timeout: time.Second * 3, CheckRedirect: func(*http.Request, []*http.Request) error { return http.ErrUseLastResponse }}
			res, er := c.Do(req)
			if er != nil {
				return er
			}
			defer res.Body.Close()
			if res.StatusCode != 200 {
				info, _ := io.ReadAll(io.LimitReader(res.Body, 512))
				notify(string(info))
			}
		}
		return nil
	}
	defer lock.Close()
	// Remove unfinished downloads and temporary AI inputs left by a crash.
	for _, name := range []string{"", "llama-b13518", "llama-vulkan-b13518", "llama-cuda-b13518"} {
		files, _ := os.ReadDir(a.path(name))
		for _, f := range files {
			n := f.Name()
			if f.Type().IsRegular() && ((name == "" && strings.HasPrefix(n, ".model-")) || (name != "" && strings.HasPrefix(n, "tekst-") && strings.HasSuffix(n, ".txt"))) {
				os.Remove(a.path(filepath.Join(name, n)))
			}
		}
	}
	if e = readJSON(a.path("valg.json"), &a.s.Config); e != nil {
		return e
	}
	if sameBinding(a.s.Config.Hotkey, a.s.Config.AskKey) && a.s.Config.AskKey == defaults().AskKey {
		a.s.Config.AskKey = "F9"
	}
	if e = a.s.Config.validate(); e != nil {
		return e
	}
	if e = readJSON(a.path("historik.json"), &a.history); e != nil {
		return e
	}
	if e = a.purge(); e != nil {
		return e
	}
	if e = a.setupEngine(); e != nil {
		return e
	}
	a.checkModels()
	debug.FreeOSMemory()
	a.restoreSettings()
	for i := range a.history {
		completeEntry(&a.history[i])
	}
	ln, e := net.Listen("tcp4", "127.0.0.1:0")
	if e != nil {
		return e
	}
	a.url = ln.Addr().String()
	if e = writeJSON(a.path("session.json"), Instance{a.url, a.token, version}); e != nil {
		return e
	}
	defer os.Remove(a.path("session.json"))
	server := http.Server{Handler: a.handler(), ReadHeaderTimeout: 4 * time.Second, ReadTimeout: 10 * time.Second, IdleTimeout: 30 * time.Second, MaxHeaderBytes: 8192}
	go func() { server.Serve(ln); a.shutdown() }()
	go func() {
		t := time.NewTicker(15 * time.Minute)
		defer t.Stop()
		for {
			select {
			case <-a.quit:
				return
			case <-t.C:
				a.Lock()
				if a.purge() != nil {
					a.s.Message = "History could not be cleared."
				}
				a.Unlock()
			}
		}
	}()
	if !bg && !toggle {
		go a.launch()
	}
	if toggle {
		a.Lock()
		var err error
		if ask {
			err = a.toggleAsk(true)
		} else {
			err = a.toggle(true, false)
		}
		if err != nil {
			go a.launch()
		}
		a.Unlock()
	}
	desktop(a)
	a.Lock()
	a.closing = true
	if a.keyTimer != nil {
		a.keyTimer.Stop()
	}
	a.stopRefinement()
	if a.window != nil {
		a.window.Process.Kill()
	}
	if a.cancel != nil {
		a.cancel()
	}
	if a.cancelDL != nil {
		a.cancelDL()
	}
	a.Unlock()
	ctx, cancel := context.WithTimeout(context.Background(), time.Second)
	defer cancel()
	err := server.Shutdown(ctx)
	a.workers.Wait()
	return err
}
func main() {
	if e := run(); e != nil && !errors.Is(e, io.EOF) {
		showError(e.Error())
		os.Exit(1)
	}
}
