# Build Taleklar 0.4.0

The two release targets are Windows x64 and CachyOS x64. Use Go 1.24 or newer and Node.js 24 for packaging. The app builds without CGo. Go downloads the pinned modules listed in go.mod. The repository includes compressed CPU speech engines and Windows resources. Model weights and optional hardware acceleration packages are downloaded separately. The pinned versions, download locations and checksums are in `models.go` and `accelerate.go`.

## Build from a Linux shell

```sh
mkdir -p dist
go mod verify
CGO_ENABLED=0 go test ./...
node build/shortcuts.test.mjs
CGO_ENABLED=0 GOOS=windows GOARCH=amd64 go build -trimpath -ldflags="-s -w -H=windowsgui" -o dist/Taleklar.exe .
CGO_ENABLED=0 GOOS=linux GOARCH=amd64 go build -trimpath -ldflags="-s -w" -o taleklar .
node build/cachyos.mjs taleklar dist/taleklar-0.4.0-1-x86_64.pkg.tar.zst
```

On Windows use PowerShell and set environment variables separately, for example `$env:GOOS="windows"`. Run tests for the host system before cross-compiling.

## Rebuild the speech engine

The files `bundle/windows.gz` and `bundle/linux.gz` are static builds of `engine/listen.cpp` with [whisper.cpp b5907](https://github.com/ggml-org/whisper.cpp/tree/b5907). Extract the [source archive](https://codeload.github.com/ggml-org/whisper.cpp/tar.gz/refs/tags/b5907) next to this project. The archive SHA-256 is `6896da37782405144d9c26160d51bac9eca265dfe6b15c744b25342aa46fd56b`. Use Zig 0.14.1 and Node.js.

```sh
node build/engine.mjs windows ../whisper.cpp-b5907 zig
node build/engine.mjs linux ../whisper.cpp-b5907 zig
```

Use a fresh build directory after changing compiler versions or flags. The executable consumes signed 16-bit mono PCM at 16 kHz via stdin and emits UTF-8. It opens the model relative to its working directory.

## Rebuild Windows resources

Use a Developer PowerShell with the Windows SDK, rc.exe and .NET Framework cvtres.exe.

```powershell
node build/icons.mjs
rc.exe /nologo /fo app.res build/app.rc
& "$env:SystemRoot\Microsoft.NET\Framework64\v4.0.30319\cvtres.exe" /nologo /machine:x64 /out:app_windows_amd64.syso app.res
node build/coff.mjs
```

## Testing

Run `go test ./...` for chat context limits, separate shortcut routing, one-shot search, offline RSS fixtures, configurable shortcuts, audio segmentation, per-recording format changes, bullet lists, cleanup, summary selection, history migration, retention, audio levels, local API authorization and checks on generated text. Run `node build/shortcuts.test.mjs` to test the shortcut editor without taking over any keys. Point `TALEKLAR_HOME` at a dedicated test directory to isolate a manual run. Use `--background` to skip opening the window or `--toggle` from a desktop shortcut.

The optional integration test writes to a separate directory. Set `TALEKLAR_FIXTURES` to an absolute path containing `sample.pcm` and `ggml-small-q5_1.bin`. The test expects Danish speech about moving a meeting to Friday at 10. On Windows, set `TALEKLAR_TEST_AI=yes` with the matching `llama.zip`, `qwen.gguf` and optional `qwen4.gguf` from models.go. Never point tests at a personal history folder.

The manual GitHub Actions workflow builds both files, inspects the CachyOS package and tests opening a Linux window on a virtual display. It only creates a workflow artifact. Public releases are published separately.
