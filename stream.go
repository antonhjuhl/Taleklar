package main

import (
	"context"
	"errors"
	"slices"
	"strings"
)

// The microphone callback only queues PCM. A single worker handles complete
// phrases during capture so only the last portion normally remains at stop.
type audioStream struct {
	ctx     context.Context
	send    chan []byte
	done    chan struct{}
	pending []byte
	text    []string
	err     error
	closed  bool
}

func (a *App) startStream(ctx context.Context, c Config) *audioStream {
	s := &audioStream{ctx: ctx, send: make(chan []byte, 48), done: make(chan struct{})}
	go func() {
		defer close(s.done)
		for b := range s.send {
			if ctx.Err() != nil {
				return
			}
			if len(b) < 1600 || meter(b) < 18 {
				continue
			}
			t, e := a.transcribe(ctx, b, c)
			if e != nil {
				if strings.HasPrefix(e.Error(), "No speech") {
					continue
				}
				s.err = e
				return
			}
			s.text = append(s.text, t)
		}
	}()
	return s
}
func (s *audioStream) queue(b []byte) {
	select {
	case s.send <- b:
	case <-s.done:
	case <-s.ctx.Done():
	}
}
func (s *audioStream) feed(b []byte) {
	s.pending = append(s.pending, b...)
	const rate = 32000
	for len(s.pending) >= rate*26 {
		// Search for a pause in the previous eight seconds. If none is
		// obvious, split at the quietest 100 ms and retain both sides.
		stop, best := 25*rate, 101
		for i := 25 * rate; i >= 17*rate; i -= 320 {
			level := meter(s.pending[i-1600 : i+1600])
			if level < best {
				best = level
				stop = i
			}
			if level < 14 {
				break
			}
		}
		s.queue(s.pending[:stop:stop])
		s.pending = s.pending[stop:]
	}
}
func (s *audioStream) close() {
	if !s.closed {
		s.closed = true
		close(s.send)
	}
}
func (s *audioStream) finish() (string, error) {
	if len(s.pending) > 0 {
		s.queue(s.pending)
	}
	s.close()
	<-s.done
	if s.ctx.Err() != nil {
		return "", s.ctx.Err()
	}
	if s.err != nil {
		return "", s.err
	}
	if len(s.text) == 0 {
		return "", errors.New("No speech detected. Check your microphone and try again.")
	}
	return strings.Join(s.text, " "), nil
}
func (a *App) pickMode(mode string) error {
	if a.s.AskActive || !slices.Contains(modes, mode) || a.s.State != "recording" {
		return errors.New("Choose a format during recording.")
	}
	a.s.CurrentMode = mode
	return nil
}
