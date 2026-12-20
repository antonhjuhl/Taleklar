package main

import (
	"bytes"
	"context"
	"encoding/binary"
	"errors"
	"fmt"
	"io"
	"math"

	"os/exec"
	"runtime"
	"runtime/debug"
	"strconv"
	"strings"
	"time"
)

func threads() string { return strconv.Itoa(max(1, min(6, (runtime.NumCPU()+1)/2))) }
func (a *App) transcribeCPU(ctx context.Context, pcm []byte, c Config) (string, error) {
	exe := a.path("listen-" + version + suffix)
	cmd := exec.CommandContext(ctx, exe, speech[c.Model].Name, c.Language, threads())
	pad := make([]byte, 6400)
	cmd.Dir = a.dir
	quiet(cmd)
	cmd.Stdin = io.MultiReader(bytes.NewReader(pad), bytes.NewReader(pcm), bytes.NewReader(pad))
	b, e := cmd.Output()
	if e != nil {
		return "", errors.New("Could not start speech recognition. Check AVX2 support and your model.")
	}
	text := strings.Join(strings.Fields(string(b)), " ")
	if text == "" {
		return "", errors.New("No speech detected. Check your microphone and try again.")
	}
	return text, nil
}
func meter(b []byte) int {
	var sum float64
	for i := 0; i+1 < len(b); i += 2 {
		v := float64(int16(binary.LittleEndian.Uint16(b[i:])))
		sum += v * v
	}
	rms := math.Sqrt(sum / float64(max(1, len(b)/2)))
	return max(0, min(100, int(25*math.Log10(1+rms/2))))
}
func (a *App) toggle(external, test bool) error {
	return a.beginRecording(external, test, false)
}
func (a *App) toggleAsk(external bool) error {
	if a.s.State == "idle" {
		if err := a.checkAsk(); err != nil {
			return err
		}
	}
	return a.beginRecording(external, false, true)
}
func (a *App) beginRecording(external, test, ask bool) error {
	if a.closing {
		return errors.New("Taleklar is closing.")
	}
	if a.s.State == "recording" || a.s.State == "test" {
		if ask != a.s.AskActive {
			return errors.New("Use the shortcut that started this recording.")
		}
		if a.stop != nil {
			close(a.stop)
			a.stop = nil
		}
		return nil
	}
	if a.s.State != "idle" {
		return errors.New("Taleklar is still processing.")
	}
	c := a.s.Config
	if !test && !a.s.Ready[c.Model] {
		a.s.Message = "Download a speech model first."
		return errors.New(a.s.Message)
	}
	a.stopRefinement()
	if ask {
		a.startAsk()
		c.Mode = "ask"
	}
	a.s.CurrentMode = c.Mode
	a.s.Engine = ""
	a.s.Stage = ""
	a.s.State = "recording"
	if test {
		a.s.State = "test"
	}
	a.s.Since = time.Now().UnixMilli()
	a.s.Message = ""
	a.s.Level = 0
	a.s.Delivery = ""
	ctx, cancel := context.WithCancel(context.Background())
	a.cancel = cancel
	a.stop = make(chan struct{})
	target := ""
	if external && !ask {
		target = activeTarget()
	}
	a.workers.Add(1)
	go a.capture(ctx, c, a.stop, test, external, target, record)
	return nil
}
func (a *App) capture(ctx context.Context, c Config, stop <-chan struct{}, test, external bool, target string, source func(string, <-chan struct{}, func([]byte)) error) {
	defer a.workers.Done()
	defer debug.FreeOSMemory()
	var msg string
	ask := c.Mode == "ask"
	shown := false
	defer func() {
		a.Lock()
		if ctx.Err() != nil {
			msg = "Cancelled."
		}
		a.cancel()
		a.cancel = nil
		a.stop = nil
		a.s.State = "idle"
		a.s.CurrentMode = ""
		a.s.Stage = ""
		if ask {
			a.finishAsk(msg)
			if external && !shown && !a.closing && msg != "Cancelled." {
				a.s.AskPage++
				go a.launch()
			}
		} else {
			a.s.Message = msg
		}
		a.s.Level = 0
		a.s.Since = 0
		a.Unlock()
		if !test && msg != "" {
			notify(msg)
		}
	}()
	var total int
	stream := a.startStream(ctx, c)
	defer stream.close()
	limit := 10 * time.Minute
	if test {
		limit = 12 * time.Second
	}
	timer := time.NewTimer(limit)
	defer timer.Stop()
	done := make(chan struct{})
	go func() {
		select {
		case <-timer.C:
		case <-stop:
		case <-ctx.Done():
		}
		close(done)
	}()
	peak := 0
	if !test {
		notify("Recording…")
		a.startBubble(ctx)
	}
	e := source(c.Mic, done, func(buf []byte) {
		level := meter(buf)
		peak = max(peak, level)
		a.Lock()
		a.s.Level = level
		a.Unlock()
		if !test && total < 32000*600 {
			total += len(buf)
			stream.feed(buf)
		}
	})
	if ctx.Err() != nil {
		return
	}
	if e != nil {
		msg = e.Error()
		return
	}
	if test {
		msg = "Microphone is receiving audio."
		if peak < 30 {
			msg = "No clear signal. Try another microphone."
		}
		return
	}
	if total < 8000 || peak < 30 {
		msg = "No clear audio. Check your microphone and try again."
		return
	}
	a.Lock()
	start := time.Now()
	a.s.State = "working"
	a.s.Stage = "Transcribing"
	if ask && external {
		a.s.AskPage++
		shown = true
		go a.launch()
	}
	if a.s.CurrentMode != "" {
		c.Mode = a.s.CurrentMode
	}
	a.s.Level = 0
	a.Unlock()
	if external {
		notify("Transcribing…")
	}
	text, e := stream.finish()
	if e != nil {
		msg = e.Error()
		return
	}
	if ask {
		msg = a.answer(ctx, text)
		if msg == "" {
			msg = "Answer ready."
		}
		return
	}
	ent := Entry{ID: id(), When: time.Now().UnixMilli(), Seconds: max(1, total/32000), Mode: c.Mode, Texts: versions(text, c), Edition: 3, Engines: map[string]string{}}
	if list := summaryInput(text); bareList(list) {
		ent.Texts["short"] = list
	}
	fallback := false
	if len(strings.Fields(text)) >= 5 && shouldWrite(c, c.Mode, text) {
		c = a.chooseWriter(ctx, c, c.Mode)
		a.Lock()
		a.s.Stage = "Writing"
		a.Unlock()
		if t, err := a.rewrite(ctx, text, c.Mode, c); err == nil {
			ent.Texts[c.Mode] = t
			ent.Engines[c.Mode] = writerKey(c, c.Mode)
			ent.AI = true
		} else {
			fallback = true
		}
	}
	if ctx.Err() != nil {
		return
	}
	a.Lock()
	a.last = &ent
	a.s.Revision++
	a.s.Elapsed = time.Since(start).Milliseconds()
	saved := true
	if c.Days != 0 {
		saved = a.saveHistory(append([]Entry{ent}, a.history...)) == nil
	}
	a.Unlock()
	delivery := "Your text is ready."
	if external {
		delivery = deliver(ent.Texts[c.Mode], target, c.AutoPaste)
	}
	a.Lock()
	a.s.Delivery = delivery
	a.Unlock()
	msg = delivery
	if fallback {
		msg += " Used local rules for this version. Review the text or retry the edit."
	}
	if !saved {
		msg = fmt.Sprintf("%s Could not save history.", msg)
	}
}
func (a *App) hotkey(ask bool) {
	a.Lock()
	var e error
	if ask {
		e = a.toggleAsk(true)
	} else {
		e = a.toggle(true, false)
	}
	if e != nil {
		notify(e.Error())
		if ask && a.s.State == "idle" {
			a.s.AskPage++
			a.s.AskNote = e.Error()
			go a.launch()
		} else if !a.s.Ready[a.s.Config.Model] {
			go a.launch()
		}
	}
	a.Unlock()
}
