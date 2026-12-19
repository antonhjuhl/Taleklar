package main

import (
	"bytes"
	"context"
	"crypto/sha256"
	"encoding/binary"
	"errors"
	"fmt"
	"io"
	"os"
	"os/exec"
	"path/filepath"
	"runtime"
	"strconv"
	"strings"
	"time"
)

type processor struct {
	Dir, Exe string
	File     Artifact
}

var processors = func() map[string]processor {
	if runtime.GOOS == "windows" {
		return map[string]processor{
			"cudawrite": {"llama-cuda-b13518", "llama-completion.exe", Artifact{"llama-cuda.zip", 407802121, "e12e22146c0778a35b8237a7330013d11d8207f0a73e5a5870cfa733664eb8d4", llamaURL + "win-cuda-12.4-x64.zip"}},
			"cuda":      {"whisper-cuda-b5907", "whisper-cli.exe", Artifact{"whisper-cuda.zip", 735571214, "34f872ce724ca1ff0a4afca481853e5ee74250f8cb22153e499f953562846039", "https://github.com/ggml-org/whisper.cpp/releases/download/b5907/whisper-bin-win-cuda-12.4.0-x64.zip"}},
			"vulkan":    {"llama-vulkan-b13518", "llama-completion.exe", Artifact{"llama-vulkan.zip", 31044850, "db7f8f98651c43368f80e482c94f58dab7c65ccbfd6474dbc3726a519421f869", llamaURL + "win-vulkan-x64.zip"}},
		}
	}
	return map[string]processor{"vulkan": {"llama-vulkan-b13518", "llama-completion", Artifact{"llama-vulkan.tar.gz", 29361735, "87df00d5bed0337d7548f21d73a4e46b5f35ed806ff3aa60dd9a9bbf6e3ba682", llamaURL + "ubuntu-vulkan-x64.tar.gz"}}}
}()

func (a *App) processorReady(p processor) bool {
	if p.Dir == "" {
		return false
	}
	f, e := os.Stat(a.path(filepath.Join(p.Dir, p.Exe)))
	return e == nil && f.Mode().IsRegular()
}
func (a *App) installProcessor(ctx context.Context, p processor) error {
	if p.Dir == "llama-cuda-b13518" && !a.processorReady(processors["cuda"]) {
		return errors.New("Install NVIDIA speech first. Both engines use its CUDA libraries.")
	}
	if a.processorReady(p) {
		return nil
	}
	if e := a.fetch(ctx, p.File, 0, p.File.Size); e != nil {
		return e
	}
	path := a.path(p.File.Name)
	defer os.Remove(path)
	src, e := os.Open(path)
	if e != nil {
		return e
	}
	h := sha256.New()
	_, e = io.Copy(h, src)
	src.Close()
	if e != nil || fmt.Sprintf("%x", h.Sum(nil)) != p.File.Hash {
		return errors.New("Processor verification failed.")
	}
	tmp, e := os.MkdirTemp(a.dir, ".engine-")
	if e != nil {
		return e
	}
	defer os.RemoveAll(tmp)
	if e = unpackTool(path, tmp, runtime.GOOS == "windows", p.Exe); e != nil {
		return e
	}
	if ctx.Err() != nil {
		return ctx.Err()
	}
	return os.Rename(tmp, a.path(p.Dir))
}

// Windows may spill allocations into system RAM. Leave room for the desktop.
func gpuRoom(ctx context.Context, need int) bool {
	if runtime.GOOS != "windows" {
		return true
	}
	exe := filepath.Join(os.Getenv("SystemRoot"), "System32", "nvidia-smi.exe")
	if _, e := os.Stat(exe); e != nil {
		return true
	}
	c, cancel := context.WithTimeout(ctx, 2*time.Second)
	defer cancel()
	cmd := exec.CommandContext(c, exe, "--query-gpu=memory.free", "--format=csv,noheader,nounits", "-i", "0")
	quiet(cmd)
	b, e := cmd.Output()
	if e != nil {
		return false
	}
	free, e := strconv.Atoi(strings.TrimSpace(string(b)))
	return e == nil && free >= need
}
func wavePCM(pcm []byte) []byte {
	var b bytes.Buffer
	b.Grow(len(pcm) + 44)
	b.WriteString("RIFF")
	binary.Write(&b, binary.LittleEndian, uint32(len(pcm)+36))
	b.WriteString("WAVEfmt ")
	for _, x := range []any{uint32(16), uint16(1), uint16(1), uint32(16000), uint32(32000), uint16(2), uint16(16)} {
		binary.Write(&b, binary.LittleEndian, x)
	}
	b.WriteString("data")
	binary.Write(&b, binary.LittleEndian, uint32(len(pcm)))
	b.Write(pcm)
	return b.Bytes()
}
func (a *App) engineLabel(text string) { a.Lock(); a.s.Engine = text; a.Unlock() }
func (a *App) transcribe(ctx context.Context, pcm []byte, c Config) (string, error) {
	p := processors["cuda"]
	if a.processorReady(p) {
		fast := gpuRoom(ctx, 2350)
		args := []string{"-m", speech[c.Model].Name, "-l", c.Language, "-t", threads(), "-bs", "1", "-bo", "1", "-nt", "-np", "-otxt", "-of", "-", "-nf", "-f", "-"}
		if c.Vocabulary != "" {
			args = append(args, "--prompt", c.Vocabulary)
		}
		if !fast {
			args = append(args, "-ng")
			a.engineLabel("Whisper · CPU")
		} else {
			a.engineLabel("Whisper · CUDA")
		}
		capTime := time.Duration(16+len(pcm)/16000) * time.Second
		if fast {
			capTime = min(capTime, 20*time.Second)
		}
		sub, cancel := context.WithTimeout(ctx, capTime)
		cmd := exec.CommandContext(sub, a.path(filepath.Join(p.Dir, p.Exe)), args...)
		quiet(cmd)
		cmd.Dir = a.dir
		cmd.Stdin = bytes.NewReader(wavePCM(pcm))
		b, e := cmd.Output()
		cancel()
		if e == nil {
			s := strings.Join(strings.Fields(string(b)), " ")
			if s != "" {
				return s, nil
			}
		}
		if ctx.Err() != nil {
			return "", ctx.Err()
		}
	}
	a.engineLabel("Whisper · CPU")
	return a.transcribeCPU(ctx, pcm, c)
}
