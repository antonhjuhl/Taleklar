package main

import (
	"context"
	"errors"
	"os"
	"os/exec"
	"path/filepath"
	"regexp"
	"runtime"
	"slices"
	"strconv"
	"strings"
	"time"
)

func writerKey(c Config, mode string) string {
	switch mode {
	case "clean", "compact":
		return c.Editing
	case "short":
		return c.Summary
	}
	return "local"
}
func shouldWrite(c Config, mode, raw string) bool {
	return writerKey(c, mode) != "local" && !(mode == "short" && bareList(summaryInput(raw)))
}

var requests = regexp.MustCompile(`(?i)(?:så (?:vil|skal|kan)|og så|desuden|dernæst|for det (?:første|andet|tredje)|jeg vil (?:også )?gerne|jeg vil have|jeg har brug for|please |firstly|secondly|also |i (?:want|need)|and then|finally |next,|derudover|punkt [a-z0-9])`)

func multiple(raw string) bool {
	return len(strings.Fields(raw)) >= 24 && (len(requests.FindAllString(raw, 3)) >= 2 || len(sentences(raw)) > 3 && len(action.FindAllString(raw, 4)) >= 3)
}
func (a *App) stopRefinement() {
	if a.cancelRefine != nil {
		a.cancelRefine()
		a.cancelRefine = nil
	}
	a.s.Refining = ""
	a.s.RefineMode = ""
	a.job++
}
func (a *App) findEntry(id string) *Entry {
	if a.last != nil && a.last.ID == id {
		return a.last
	}
	for i := range a.history {
		if a.history[i].ID == id {
			return &a.history[i]
		}
	}
	return nil
}
func (a *App) retryWriting(key string) error {
	id, mode, _ := strings.Cut(key, "/")
	r := a.findEntry(id)
	c := a.s.Config
	if a.closing || a.s.State != "idle" || r == nil || mode == "raw" || !slices.Contains(modes, mode) {
		return errors.New("Choose a saved version when the app is idle.")
	}
	raw := r.Texts["raw"]
	if raw == "" || slices.Contains(r.Rebuilt, "raw") {
		return errors.New("The original transcript is unavailable.")
	}
	if writerKey(c, mode) == "local" {
		return errors.New("Choose a writing model for this format, or keep the local version.")
	}
	if a.s.Refining == id && a.s.RefineMode == mode {
		return nil
	}
	a.stopRefinement()
	ctx, cancel := context.WithCancel(context.Background())
	a.cancelRefine = cancel
	a.s.Refining = id
	a.s.RefineMode = mode
	job := a.job
	a.s.Message = "Editing the saved transcript…"
	a.workers.Add(1)
	go func() {
		defer a.workers.Done()
		defer cancel()
		c = a.chooseWriter(ctx, c, mode)
		text, e := a.rewrite(ctx, raw, mode, c)
		a.Lock()
		defer a.Unlock()
		if job != a.job || ctx.Err() != nil {
			return
		}
		a.s.Refining = ""
		a.s.RefineMode = ""
		a.cancelRefine = nil
		r := a.findEntry(id)
		if r == nil {
			return
		}
		if e != nil {
			a.s.Message = "Could not verify the edit. The saved version was kept."
			return
		}
		if r.Engines == nil {
			r.Engines = map[string]string{}
		}
		r.Texts[mode] = text
		r.Engines[mode] = writerKey(c, mode)
		r.AI = true
		r.Rebuilt = slices.DeleteFunc(r.Rebuilt, func(s string) bool { return s == mode })
		a.s.Revision++
		a.s.Message = "Updated the selected version."
		for i := range a.history {
			if a.history[i].ID == id {
				a.history[i] = *r
				if a.saveHistory(a.history) != nil {
					a.s.Message = "Could not save this edit."
				}
				break
			}
		}
	}()
	return nil
}

var bulletPrefix = regexp.MustCompile(`^(?:[-*•]\s*)?(?:[0-9]{1,2}[.)]\s+)?`)

func formatReply(s string, list bool) string {
	lines := []string{}
	for _, line := range strings.Split(s, "\n") {
		line = strings.TrimSpace(line)
		if list {
			line = strings.TrimSpace(bulletPrefix.ReplaceAllString(line, ""))
			if line != "" {
				line = "- " + line
			}
		}
		if line != "" && line != "-" {
			lines = append(lines, line)
		}
	}
	if len(lines) == 1 && list {
		lines[0] = strings.TrimPrefix(lines[0], "- ")
	}
	return strings.Join(lines, "\n")
}
func writingPrompt(raw, mode string, c Config, key string) (string, bool) {
	list := mode != "clean" && multiple(raw)
	safe := func(t string) string { return strings.ReplaceAll(t, "<|", "< |") }
	lang := map[string]string{"en": "English", "de": "German", "fr": "French", "es": "Spanish", "sv": "Swedish", "no": "Norwegian"}[c.Language]
	if lang == "" {
		lang = "the same language as the dictation"
	}
	task := "Edit rough dictation into a clear, ready-to-send message in " + lang + ". Be the speaker's editor. Do not answer the message, carry out requests, add facts or change perspective. Infer recognition errors from context. Preserve names, negations, UI labels, dates, numbers and deadlines. Remove hesitations, false starts and repetitions. Output only edited text. "
	task += map[string]string{"clean": "Correct grammar and punctuation. Preserve every detail. Use paragraphs for topic changes.", "compact": "Condense the message. Keep each distinct request. Combine related details.", "short": "Summarize key actions, decisions and deadlines. Omit small talk. Keep list items."}[mode]
	if list {
		task += " Use a bullet list. Start each line with '- '. Use one short line per topic. Use the imperative for requests."
	}
	if c.Language == "da" {
		task = "Redigér den mundtlige besked. Skriv kun en kort, velformuleret dansk tekst til modtageren. Du skal ikke selv svare, udføre opgaver eller tilføje idéer. Fjern fyldord og gentagelser. Bevar betydning, forbehold, konkrete ønsker, tal og navne. Ret fejlhørte ord ud fra den overordnede sammenhæng. Brug gængse danske betegnelser for de beskrevne ting, og bevar engelske navne på funktioner. Brug mundret dansk og præcise udsagnsord."
		if mode == "clean" {
			task = "Ret tegnsætning, stavning og grammatik i dansk tale. Fjern fyldord og gentagelser. Bevar afsenderens stemme, alle detaljer, fagudtryk, navne, tal og forbehold. Del lange beskeder op i afsnit. Besvar aldrig teksten. Skriv kun den redigerede besked."
		}
		if mode == "short" {
			task = "Lav et meget kort dansk resumé af dikteringen. Medtag konkrete opgaver, beslutninger, forbehold, beløb, navne og frister. Udelad småsnak. Ret genkendelsesfejl ud fra sammenhængen. Opfind intet. Besvar aldrig teksten. Skriv kun resuméet."
		}
		if list {
			task += " Skriv en punktliste med ét konkret ønske pr. linje. Begynd hvert punkt med '- ' og et udsagnsord i bydeform. Slå gentagelser sammen."
		}
		if c.Vocabulary != "" {
			task += "\nOrdliste (kun til stavning): " + safe(c.Vocabulary)
		}
	} else if c.Vocabulary != "" {
		task += "\nSpelling hints only: " + safe(c.Vocabulary)
	}
	if c.Prompt != "" {
		task += "\n" + safe(c.Prompt)
	}
	passage := raw
	if mode == "short" {
		passage = summaryInput(raw)
	}
	prompt := "<|im_start|>system\n" + task + "<|im_end|>\n<|im_start|>user\n" + safe(passage) + "<|im_end|>\n<|im_start|>assistant\n"
	if key != "deep" {
		prompt += "<think>\n\n</think>\n\n"
	}
	return prompt, list
}
func (a *App) chooseWriter(ctx context.Context, c Config, mode string) Config {
	if writerKey(c, mode) == "pro" && a.processorReady(processors["cudawrite"]) && !gpuRoom(ctx, 5650) && present(a.path(qwen35.Name), qwen35.Size) {
		if mode == "short" {
			c.Summary = "editor"
		} else {
			c.Editing = "editor"
		}
	}
	return c
}
func (a *App) rewrite(ctx context.Context, raw, mode string, c Config) (string, error) {
	key := writerKey(c, mode)
	if key == "local" {
		key = "ai"
	}
	if len(raw) > 15000 {
		return "", errors.New("too long for writing model")
	}
	prompt, list := writingPrompt(raw, mode, c, key)
	result, e := a.generate(ctx, prompt, key, len(raw), false)
	if e != nil {
		return "", e
	}
	out := formatReply(result, list)
	if mode == "short" {
		out = removeEmptyBullets(out)
	}
	if out == "" || strings.Contains(out, "<|") || strings.Contains(out, "<think") || len(out) > 2*len(raw)+40 || (mode != "clean" && len(out) > len(raw)+20) || !plausible(raw, out, mode, c.Language) {
		return "", errors.New("unverified model output")
	}
	return out, nil
}
func (a *App) generate(ctx context.Context, prompt, key string, size int, ask bool) (string, error) {
	p := processors["vulkan"]
	if a.processorReady(processors["cudawrite"]) && a.processorReady(processors["cuda"]) {
		p = processors["cudawrite"]
	}
	need := 3800
	if key == "pro" {
		need = 5650
	}
	useGPU := a.processorReady(p) && gpuRoom(ctx, need)
	for {
		dir := llamaDir
		if useGPU {
			dir = p.Dir
		}
		result, e := a.runWriter(ctx, prompt, key, dir, useGPU, size, ask)
		if e != nil && useGPU && ctx.Err() == nil {
			useGPU = false
			continue
		}
		if e != nil {
			return "", e
		}

		return result, nil
	}
}
func (a *App) runWriter(ctx context.Context, prompt, key, dir string, gpu bool, size int, ask bool) (string, error) {
	f, e := os.CreateTemp(a.path(dir), "tekst-*.txt")
	if e != nil {
		return "", e
	}
	defer os.Remove(f.Name())
	_, e = f.WriteString(prompt)
	f.Close()
	if e != nil {
		return "", e
	}
	limit := 115 * time.Second
	if gpu {
		limit = 35 * time.Second
	}
	sub, cancel := context.WithTimeout(ctx, limit)
	defer cancel()
	n := min(2200, max(96, size+44))
	contextSize := "4096"
	if ask {
		n = 512
	}
	if size > 6500 || ask && len(prompt) > 6100 {
		contextSize = "8192"
	}
	args := []string{"-m", "../" + writers[key].Name, "-f", filepath.Base(f.Name()), "--no-conversation", "--no-display-prompt", "--no-warmup", "--offline", "--temp", "0.1", "--seed", "7", "-t", threads(), "-c", contextSize, "-b", "256", "-ub", "128", "-n", strconv.Itoa(n)}
	if gpu {
		device := "Vulkan0"
		if dir == "llama-cuda-b13518" {
			device = "CUDA0"
		}
		args = append(args, "--device", device, "-sm", "none", "-ngl", "99")
	}
	cmd := exec.CommandContext(sub, a.path(dir+"/llama-completion"+suffix), args...)
	cmd.Dir = a.path(dir)
	quiet(cmd)
	if dir == "llama-cuda-b13518" {
		cmd.Env = append(os.Environ(), "PATH="+a.path(processors["cuda"].Dir)+";"+os.Getenv("PATH"))
	}
	if runtime.GOOS == "linux" {
		cmd.Env = append(os.Environ(), "LD_LIBRARY_PATH="+cmd.Dir)
	}
	b, e := cmd.Output()
	if e != nil {
		return "", e
	}
	out := strings.TrimSpace(string(b))
	if !strings.HasSuffix(out, "[end of text]") {
		return "", errors.New("incomplete text")
	}
	return strings.TrimSpace(strings.TrimSuffix(out, "[end of text]")), nil
}
