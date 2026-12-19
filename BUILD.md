# Byg Taleklar

Kildepakken indeholder brugerflade, Go-kode, test, C++-kilde til det lokale lydprogram, komprimerede CPU-programmer til Windows og Linux og Windows-ikonet som en Go-ressource. Tale- og tekstmodeller medfølger ikke. Programmet kan bygges med Go 1.24 eller nyere uden CGo og eksterne Go-moduler. Denne version er bygget med Go 1.27.5. Node bruges kun til pakning og genbygning af ressourcer.

## Fra kildemappen på Linux

```sh
mkdir -p dist
go test ./...
CGO_ENABLED=0 GOOS=windows GOARCH=amd64 go build -trimpath -ldflags="-s -w -H=windowsgui" -o dist/Taleklar.exe .
CGO_ENABLED=0 GOOS=linux GOARCH=amd64 go build -trimpath -ldflags="-s -w" -o dist/taleklar .
node build/deb.mjs dist/taleklar dist/taleklar_0.1.0_amd64.deb dist/Taleklar-linux-x64.tar.gz
```

På Windows i PowerShell skal miljøvariabler sættes med f.eks. `$env:GOOS="windows"` før hver kommando. Fjern de tilsvarende præfikser fra kommandolinjerne. Kør test på den aktuelle værtsplatform.

## Talemotor

`bundle/windows.gz` og `bundle/linux.gz` er komprimerede, statisk byggede versioner af `engine/listen.cpp` og [whisper.cpp b5907](https://github.com/ggml-org/whisper.cpp/tree/b5907). Hent [kildearkivet](https://codeload.github.com/ggml-org/whisper.cpp/tar.gz/refs/tags/b5907) med SHA-256 `6896da37782405144d9c26160d51bac9eca265dfe6b15c744b25342aa46fd56b`. Brug Zig 0.14.1 og Node. Fra kildemappen, med en frisk udpakket kilde i nabomappen, køres følgende.

```sh
node build/engine.mjs windows ../whisper.cpp-b5907 zig
node build/engine.mjs linux ../whisper.cpp-b5907 zig
```

Brug en ren byggemappe ved skift af compiler eller flag. Processen læser 16 kHz 16-bit mono-PCM direkte fra stdin og skriver UTF-8 til stdout. Modellen åbnes via et relativt filnavn fra programmets datamappe.

Windows-ikonet kan genbygges i en Visual Studio Developer PowerShell med Windows SDK's rc.exe og .NET Frameworks cvtres.exe.

```powershell
node build/icons.mjs
rc.exe /nologo /fo app.res build/app.rc
& "$env:SystemRoot\Microsoft.NET\Framework64\v4.0.30319\cvtres.exe" /nologo /machine:x64 /out:app_windows_amd64.syso app.res
node build/coff.mjs
```

## Test

`go test ./...` tester tekstrensning, versionsvalg, udløb, lydniveau, adgang til lokal API og filtrering af modelresultater. Den valgfrie integrationstest bruger kun en særskilt testmappe. Miljøvariablen `TALEKLAR_FIXTURES` skal pege på en absolut sti med `sample.pcm` og `ggml-small-q5_1.bin`. Optagelsen skal indeholde en dansk besked om at flytte et møde til fredag kl. 10. På Windows testes AI med `TALEKLAR_TEST_AI=yes` og filerne `llama.zip` og `qwen.gguf` fra de versioner, der er angivet i models.go. Testen opretter historik og pakker filer ud i testmappen.

Ved manuel test kan `TALEKLAR_HOME` pege på en dedikeret datamappe. Start med `--background` uden at åbne fanen eller med `--toggle` fra en systemgenvej. Brug en normal opstart til opsætning.

## Distribution

GitHub Actions-filen i .github/workflows kan startes manuelt fra et repository. Den bygger programmerne og samler et installationsarkiv som workflow-artefakt. Den opretter ingen offentlig release. Brug kun kildepakkens indhold til en eventuel udgivelse. Modeller og personlige data hører ikke hjemme i Git.

