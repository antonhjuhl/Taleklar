package main

import (
	"archive/tar"
	"archive/zip"
	"bytes"
	"compress/gzip"
	"context"
	"crypto/sha256"
	"errors"
	"fmt"
	"io"
	"net/http"
	"os"
	"path/filepath"
	"runtime"
	"runtime/debug"
	"strings"
	"time"
)

const hf = "https://huggingface.co/ggerganov/whisper.cpp/resolve/5359861c739e955e79d9a303bcbc70fb988958b1/"

type Artifact struct {
	Name      string
	Size      int64
	Hash, URL string
}

var speech = map[string]Artifact{
	"base":  {"ggml-base-q5_1.bin", 59707625, "422f1ae452ade6f30a004d7e5c6a43195e4433bc370bf23fac9cc591f01a8898", hf + "ggml-base-q5_1.bin"},
	"small": {"ggml-small-q5_1.bin", 190085487, "ae85e4a935d7a567bd102fe55afc16bb595bdb618e11b2fc7591bc08120411bb", hf + "ggml-small-q5_1.bin"},
	"turbo": {"ggml-large-v3-turbo-q5_0.bin", 574041195, "394221709cd5ad1f40c46e6031ca61bce88931e6e088c188294c6d5a55ffa7e2", hf + "ggml-large-v3-turbo-q5_0.bin"},
}
var qwen = Artifact{"qwen.gguf", 1107409472, "b139949c5bd74937ad8ed8c8cf3d9ffb1e99c866c823204dc42c0d91fa181897", "https://huggingface.co/unsloth/Qwen3-1.7B-GGUF/resolve/d7f544eead698dbd1f15126ef60b45a1e1933222/Qwen3-1.7B-Q4_K_M.gguf"}

var qwen4 = Artifact{"qwen4.gguf", 2497281120, "3605803b982cb64aead44f6c1b2ae36e3acdb41d8e46c8a94c6533bc4c67e597", "https://huggingface.co/unsloth/Qwen3-4B-Instruct-2507-GGUF/resolve/a06e946bb6b655725eafa393f4a9745d460374c9/Qwen3-4B-Instruct-2507-Q4_K_M.gguf"}
var qwen35 = Artifact{"qwen35.gguf", 2740937888, "00fe7986ff5f6b463e62455821146049db6f9313603938a70800d1fb69ef11a4", "https://huggingface.co/unsloth/Qwen3.5-4B-GGUF/resolve/e87f176479d0855a907a41277aca2f8ee7a09523/Qwen3.5-4B-Q4_K_M.gguf"}
var writers = map[string]Artifact{"ai": qwen, "deep": qwen4, "editor": qwen35, "pro": {"qwen9.gguf", 5680522464, "03b74727a860a56338e042c4420bb3f04b2fec5734175f4cb9fa853daf52b7e8", "https://huggingface.co/unsloth/Qwen3.5-9B-GGUF/resolve/3885219b6810b007914f3a7950a8d1b469d598a5/Qwen3.5-9B-Q4_K_M.gguf"}}

func (a *App) restoreSettings() {
	c := &a.s.Config
	if c.AI && a.s.Ready["ai"] {
		c.Editing = "ai"
		c.Summary = "ai"
	}
	c.AI = false
	if c.AskModel != "" && !a.s.Ready[c.AskModel] {
		c.AskModel = ""
	}
	for _, m := range []*string{&c.Editing, &c.Summary} {
		if *m != "local" && !a.s.Ready[*m] {
			*m = "local"
		}
	}
}

const llamaURL = "https://github.com/ggml-org/llama.cpp/releases/download/b13518/llama-b13518-bin-"

var packages = map[string]Artifact{
	"windows": {"llama.zip", 27719278, "32e38bf936d154fe41e0fa20dda9d217209f7a0b3dadb80bcf312c3d3094fe36", llamaURL + "win-cpu-x64.zip"},
	"linux":   {"llama.tar.gz", 24790350, "cc261d615740c36dc03a00e4c08d5ce3db5d93413ec09eab71bfd616dbf90385", llamaURL + "ubuntu-x64.tar.gz"},
}

const llamaDir = "llama-b13518"

func present(path string, n int64) bool {
	f, e := os.Stat(path)
	return e == nil && f.Mode().IsRegular() && f.Size() == n
}

// Count installed files once on startup or after a download/removal.
// Shared libraries live outside the model files and are counted separately.
func directoryBytes(dir string) int64 {
	var total int64
	files, _ := os.ReadDir(dir)
	for _, f := range files {
		if f.Type().IsRegular() && !strings.HasPrefix(f.Name(), "tekst-") {
			if info, err := f.Info(); err == nil {
				total += info.Size()
			}
		}
	}
	return total
}
func (a *App) checkModels() {
	a.s.Storage = map[string]int64{"runtime": directoryBytes(a.path(llamaDir))}
	for k, p := range processors {
		a.s.Ready[k] = a.processorReady(p)
		if a.s.Ready[k] {
			a.s.Storage[k] = directoryBytes(a.path(p.Dir))
		}
	}
	for k, v := range speech {
		a.s.Ready[k] = present(a.path(v.Name), v.Size)
		if a.s.Ready[k] {
			a.s.Storage[k] = v.Size
		}
	}
	_, e := os.Stat(a.path(llamaDir + "/llama-completion" + suffix))
	for k, x := range writers {
		installed := present(a.path(x.Name), x.Size)
		a.s.Ready[k] = e == nil && installed
		if installed {
			a.s.Storage[k] = x.Size
		}
	}
}
func (a *App) setupEngine() error {
	path := a.path("listen-" + version + suffix)
	r, e := gzip.NewReader(bytes.NewReader(engine))
	if e != nil {
		return e
	}
	defer r.Close()
	blob, e := io.ReadAll(r)
	if e != nil {
		return e
	}
	if old, _ := os.ReadFile(path); bytes.Equal(old, blob) {
		return nil
	}
	return atomicWrite(path, blob, 0700)
}
func (a *App) fetch(ctx context.Context, x Artifact, base, total int64) error {
	path := a.path(x.Name)
	if present(path, x.Size) {
		return nil
	}
	req, e := http.NewRequestWithContext(ctx, "GET", x.URL, nil)
	if e != nil {
		return e
	}
	client := http.Client{Timeout: 45 * time.Minute, CheckRedirect: func(r *http.Request, via []*http.Request) error {
		if r.URL.Scheme != "https" || len(via) > 7 {
			return errors.New("invalid redirect")
		}
		return nil
	}}
	res, e := client.Do(req)
	if e != nil {
		return errors.New("Could not connect. Check your connection and retry.")
	}
	defer res.Body.Close()
	if res.StatusCode != 200 {
		return fmt.Errorf("Download failed (HTTP %d). Try again later.", res.StatusCode)
	}
	f, e := os.CreateTemp(a.dir, ".model-*")
	if e != nil {
		return e
	}
	defer os.Remove(f.Name())
	defer f.Close()
	h := sha256.New()
	dst := io.MultiWriter(h, f)
	var n int64
	buf := make([]byte, 128*1024)
	for {
		got, er := res.Body.Read(buf)
		if got > 0 {
			n += int64(got)
			if n > x.Size {
				return errors.New("File is larger than expected.")
			}
			if _, e = dst.Write(buf[:got]); e != nil {
				return e
			}
			a.Lock()
			a.s.Progress = int(99 * (base + n) / total)
			a.Unlock()
		}
		if er == io.EOF {
			break
		}
		if er != nil {
			return errors.New("Download interrupted.")
		}
	}
	if n != x.Size || fmt.Sprintf("%x", h.Sum(nil)) != x.Hash {
		return errors.New("Checksum mismatch. The download was discarded.")
	}
	if e = f.Close(); e != nil {
		return e
	}
	return os.Rename(f.Name(), path)
}
func unpack(path, dir string, win bool) error {
	return unpackTool(path, dir, win, "llama-completion"+suffix)
}
func unpackTool(path, dir string, win bool, exe string) error {
	if err := os.MkdirAll(dir, 0700); err != nil {
		return err
	}
	put := func(name string, r io.Reader) error {
		name = filepath.Base(name)
		if !strings.HasPrefix(name, "LICENSE") && name != exe && !strings.HasSuffix(name, ".dll") && !strings.Contains(name, ".so") {
			return nil
		}
		limit := int64(800 << 20)
		if win && strings.HasSuffix(name, ".dll") {
			f, e := os.OpenFile(filepath.Join(dir, name), os.O_CREATE|os.O_EXCL|os.O_WRONLY, 0600)
			if e != nil {
				return e
			}
			n, e := io.Copy(f, io.LimitReader(r, limit))
			closeErr := f.Close()
			if e != nil {
				return e
			}
			if n == limit {
				return errors.New("Runtime file too large")
			}
			return closeErr
		}
		data, e := io.ReadAll(io.LimitReader(r, 128<<20))
		if e != nil {
			return e
		}
		return atomicWrite(filepath.Join(dir, name), data, 0700)
	}
	if win {
		z, e := zip.OpenReader(path)
		if e != nil {
			return e
		}
		defer z.Close()
		for _, f := range z.File {
			if !f.Mode().IsRegular() {
				continue
			}
			r, e := f.Open()
			if e != nil {
				return e
			}
			e = put(f.Name, r)
			r.Close()
			if e != nil {
				return e
			}
		}
	} else {
		f, e := os.Open(path)
		if e != nil {
			return e
		}
		defer f.Close()
		g, e := gzip.NewReader(f)
		if e != nil {
			return e
		}
		defer g.Close()
		t := tar.NewReader(g)
		links := map[string]string{}
		for {
			h, e := t.Next()
			if e == io.EOF {
				break
			}
			if e != nil {
				return e
			}
			if h.Typeflag == tar.TypeReg {
				if e = put(h.Name, t); e != nil {
					return e
				}
			}
			if h.Typeflag == tar.TypeSymlink && strings.Contains(h.Name, ".so") && h.Linkname == filepath.Base(h.Linkname) && strings.Contains(h.Linkname, ".so") {
				links[filepath.Base(h.Name)] = h.Linkname
			}
		}
		for n, d := range links {
			if e = os.Symlink(d, filepath.Join(dir, n)); e != nil {
				return e
			}
		}
	}
	_, err := os.Stat(filepath.Join(dir, exe))
	return err
}
func (a *App) installAI(ctx context.Context, key string) error {
	qwen := writers[key]
	pkg := packages[runtime.GOOS]
	if e := a.fetch(ctx, qwen, 0, qwen.Size+pkg.Size); e != nil {
		return e
	}
	if _, err := os.Stat(a.path(llamaDir + "/llama-completion" + suffix)); err == nil {
		return nil
	}
	if e := a.fetch(ctx, pkg, qwen.Size, qwen.Size+pkg.Size); e != nil {
		return e
	}
	defer os.Remove(a.path(pkg.Name))
	file, e := os.Open(a.path(pkg.Name))
	if e != nil {
		return e
	}
	h := sha256.New()
	_, e = io.Copy(h, file)
	file.Close()
	if e != nil || fmt.Sprintf("%x", h.Sum(nil)) != pkg.Hash {
		return errors.New("The writing engine failed verification.")
	}
	tmp, e := os.MkdirTemp(a.dir, ".llama-*")
	if e != nil {
		return e
	}
	defer os.RemoveAll(tmp)
	if e = unpack(a.path(pkg.Name), tmp, runtime.GOOS == "windows"); e != nil {
		return e
	}
	if e = os.RemoveAll(a.path(llamaDir)); e != nil {
		return e
	}
	return os.Rename(tmp, a.path(llamaDir))
}
func (a *App) download(k string) error {
	if a.closing {
		return errors.New("Taleklar is closing.")
	}
	if a.s.Download != "" {
		return errors.New("Another download is running.")
	}
	x, ok := speech[k]
	_, writer := writers[k]
	processor, tool := processors[k]
	if !ok && !writer && !tool {
		return errors.New("Unknown model.")
	}
	ctx, cancel := context.WithCancel(context.Background())
	a.cancelDL = cancel
	a.s.Download = k
	a.s.Progress = 0
	a.s.Message = ""
	a.workers.Add(1)
	go func() {
		defer a.workers.Done()
		defer debug.FreeOSMemory()
		defer cancel()
		var e error
		if tool {
			e = a.installProcessor(ctx, processor)
		} else if writer {
			e = a.installAI(ctx, k)
		} else {
			e = a.fetch(ctx, x, 0, x.Size)
		}
		a.Lock()
		defer a.Unlock()
		a.s.Download = ""
		a.cancelDL = nil
		a.checkModels()
		switch {
		case ctx.Err() != nil:
			a.s.Message = "Download cancelled."
		case e != nil:
			a.s.Message = e.Error()
		case tool:
			a.s.Message = "Acceleration installed. Taleklar will use it automatically."
		case writer:
			a.s.Message = "Writing model ready. Choose where to use it in Settings."
		default:
			a.s.Message = "Speech model ready."
		}
	}()
	return nil
}
func (a *App) forget(k string) error {
	if a.s.Download != "" || a.s.State != "idle" || a.s.Refining != "" {
		return errors.New("Wait for processing to finish.")
	}
	defer a.checkModels()
	if k == "cuda" && a.s.Ready["cudawrite"] {
		return errors.New("Remove NVIDIA writing first. It shares the speech runtime.")
	}
	if p, ok := processors[k]; ok {
		return os.RemoveAll(a.path(p.Dir))
	}
	if x, ok := writers[k]; ok {
		c := a.s.Config
		if c.AskModel == k {
			c.AskModel = ""
		}
		if c.Editing == k {
			c.Editing = "local"
		}
		if c.Summary == k {
			c.Summary = "local"
		}
		if e := a.configure(c); e != nil {
			return e
		}
		if e := os.Remove(a.path(x.Name)); e != nil {
			return e
		}
		for _, f := range writers {
			if present(a.path(f.Name), f.Size) {
				return nil
			}
		}
		return os.RemoveAll(a.path(llamaDir))
	}
	if x, ok := speech[k]; ok {
		return os.Remove(a.path(x.Name))
	}
	return errors.New("Unknown model.")
}
