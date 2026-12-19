# Taleklar 0.1.0

Taleklar skriver dansk tale ind i tekstfelter. Du vælger, hvilken version der skal indsættes, og hvilke andre versioner du vil gemme. Optagelse, talegenkendelse og tekstbehandling foregår på computeren. Første gang henter du en talemodel via internettet.

## Hent Taleklar

| Platform | Download |
| --- | --- |
| Windows 10 og 11 | [Taleklar.exe](https://github.com/antonhjuhl/Taleklar/releases/latest/download/Taleklar.exe) |
| Debian og Ubuntu | [Installationspakke (.deb)](https://github.com/antonhjuhl/Taleklar/releases/latest/download/taleklar_0.1.0_amd64.deb) |
| Andre Linux-distributioner | [Portabel udgave (.tar.gz)](https://github.com/antonhjuhl/Taleklar/releases/latest/download/Taleklar-linux-x64.tar.gz) |

Alle udgaver kræver en 64-bit x86-64-v3-processor. Find kildekode, kontrolsummer og versionsnoter under [seneste udgivelse](https://github.com/antonhjuhl/Taleklar/releases/latest). Du kan hente filerne uden en GitHub-konto.

## Kom i gang på Windows

1. Gem **Taleklar.exe** i en fast mappe, og åbn filen. Du behøver hverken administratoradgang eller en separat installation. Det er en usigneret prøveversion til 64-bit Windows. Windows kan derfor vise en advarsel om en ukendt udgiver.
2. Klik på **Hent Small · 190 MB** i browserfanen. Du kan vælge den mindre Base-model under Indstillinger, hvis du vil spare plads.
3. Vælg **Indstillinger → Mikrofon → Test mikrofon**. Tale skal give udslag på måleren. Hvis du ikke får lyd, så kontrollér Windows' mikrofonadgang for skrivebordsapps. Taleklar bruger den valgte systemmikrofon direkte.
4. Åbn f.eks. Notesblok og sæt markøren i et tekstfelt. Tryk **Ctrl+Alt+K**, tal og tryk igen. Brug genvejen vist i Taleklar, hvis Windows allerede bruger standardgenvejen. Den lille indikator viser optagelse og behandling.
5. Se den indsatte tekst. Åbn **Historik** for at finde andre versioner og kopiere dem. Du kan også klikke **Start diktering** i fanen. Så vises teksten i Taleklar, hvor du selv kan kopiere den.

Du kan lukke fanen. Programmet bliver ved med at køre i baggrunden. Klik på det grønne ikon i meddelelsesområdet, eller åbn programfilen igen for at se fanen. Højreklik på ikonet, eller brug tænd/sluk-knappen i fanen for at afslutte. Aktivér eventuelt start ved login under Indstillinger. Kun på Windows kan du vælge at holde genvejen nede.

**Vær opmærksom på udklipsholderen.** Ved diktering med genvej overskriver Taleklar den med dit resultat og forsøger som standard Ctrl+V i det oprindelige vindue. Bliv i samme felt, indtil teksten er indsat. Appen kan opdage et vinduesskift, men ikke et nyt felt i samme vindue. I visse apps, terminaler eller vinduer med administratorrettigheder skal du selv indsætte teksten. Systemets udklipsholderhistorik og eventuelle synkronisering gælder stadig.

## Linux

Programmet er bygget til x86-64-v3 på Linux. Den færdige Linux-udgave er krydskompileret og har ikke været kørt på en Linux-maskine i denne testrunde. Begge platforme kræver en moderne 64-bit Intel- eller AMD-processor med bl.a. AVX2, FMA og F16C. ARM er ikke understøttet.

**Debian eller Ubuntu**. Brug softwarecentret til at åbne .deb-filen, eller kør disse kommandoer i mappen med filen.

```sh
sudo apt install ./taleklar_0.1.0_amd64.deb
taleklar
```

**Andre distributioner**. Pak arkivet ud og kør programmet fra en mappe med skriverettigheder til din brugers indstillinger. Systemet skal have `parec` og `pactl` fra PulseAudio-værktøjerne, en PulseAudio-server eller PipeWire med Pulse-understøttelse, `xdg-open` og gerne `notify-send`.

```sh
tar -xzf Taleklar-linux-x64.tar.gz
./taleklar/taleklar
```

- **X11** bruger `xbindkeys`, `xdotool` og `xclip`. Tryk Ctrl+Alt+K for at starte og igen for at stoppe. Vælg en anden genvej, hvis den er optaget. Placér den portable fil i en sti uden mellemrum eller specialtegn.
- **Wayland** bruger `wl-copy` fra wl-clipboard. Opret én brugerdefineret tastaturgenvej i skrivebordets indstillinger til `/usr/bin/taleklar --toggle` eller tilsvarende absolut sti til den portable fil. Tryk én gang for at starte, igen for at stoppe, og indsæt med Ctrl+V. Der er ingen automatisk indsættelse i denne tilstand.
- På Linux kan du genåbne appen fra programmenuen eller starte den samme fil igen. Brug tænd/sluk-knappen i fanen for at afslutte. Optagelsesstatus vises via skrivebordets notifikationer og fanen.

## Tekstversioner

På forsiden vælger du det, som genvejen indsætter. Under **Indstillinger → Historik og privatliv** vælger du yderligere versioner. Den valgte tekst følger altid med. Standardindstillingen er Renskrevet med Ordret og Resumé som alternativer.

| Version | Enkel behandling | Med valgfri AI |
| --- | --- | --- |
| Ordret | Talemotorens egen udskrift. Whisper kan selv udelade fyldord og normalisere tal. | Uændret udskrift. |
| Renskrevet | Fjerner almindelige fyldlyde og justerer mellemrum, stort begyndelsesbogstav og sluttegn. | Forsøger også at rette grammatik og gentagelser. |
| Kompakt | Vælger cirka to tredjedele af sætningerne. | Omskriver beskeden til en kortere tekst. |
| Resumé | Vælger de højest prioriterede sætninger ud fra bl.a. aftaler, frister og tal. | Formulerer en kort opsummering. |

Ved korte indtalinger kan versioner være ens. Kontrollér navne, tal, negationer og aftaler i vigtige tekster. Hvis den valgfrie model giver et ugyldigt resultat, falder den pågældende version tilbage til enkel behandling. Kontrollen fanger ikke alle fejl. Allerede slettede eller fravalgte versioner kan ikke genskabes fra lyd.

## Størrelse, ydeevne og data

- **Small** fylder 190 MB. **Base** fylder 60 MB og **Turbo** 574 MB. Du behøver kun én. Du kan fjerne en model igen i Indstillinger. Størrelserne angiver diskplads i decimale MB.
- **Lokal AI** er slået fra som standard. Hent Qwen 3 og llama.cpp i Indstillinger, slå tilvalget til, og tilføj eventuelt din egen instruktion. Hentningen er cirka 1,14 GB. En større indtaling eller flere versioner tager længere tid. Ved meget lange tekster bruger appen den enkle behandling.
- En indtaling stopper efter højst 10 minutter. Mikrofontest stopper efter 12 sekunder. Appen holder lyd i hukommelsen og sender den til en kortlivet separat proces gennem et rør. Den skriver ingen optagelsesfil. Når de lokale motorer er færdige, lukker de.
- Din historik indeholder tekst i **ukrypteret JSON** og gemmes som standard i 30 dage. Udløb kontrolleres ved start og hvert kvarter under drift. Du kan vælge *Kun seneste i hukommelsen*, slette enkelte indtalinger eller rydde historikken. Ved AI-behandling bruges en midlertidig tekstfil, der fjernes efter brug. En afbrudt proces kan efterlade filen indtil næste start.
- Windows gemmer data i `%LOCALAPPDATA%\Taleklar`. Linux bruger `$XDG_CONFIG_HOME/Taleklar` eller `~/.config/Taleklar`. Her ligger også modeller, indstillinger og en midlertidig lokal sessionsnøgle. Del ikke denne mappe. Appens brugerflade kører kun på 127.0.0.1. Programmet har ingen konto, telemetri eller ekstern dikteringstjeneste.
- Til modelhentning kontakter appen [Whisper-modellerne](https://huggingface.co/ggerganov/whisper.cpp) og, ved tilvalg, [Qwen3-1.7B-GGUF](https://huggingface.co/unsloth/Qwen3-1.7B-GGUF) og [llama.cpp](https://github.com/ggml-org/llama.cpp/releases/tag/b13518). Filer kontrolleres med SHA-256 ved download. Licenstekster findes i appens sidefod.

## Fjern eller opdatér

Slå først start ved login fra. Afslut Taleklar. Udskift den portable fil eller installér en nyere .deb for at opdatere. Programmet søger ikke efter opdateringer. For at afinstallere fjernes programfilen eller Debian-pakken med `sudo apt remove taleklar`. Datamappen bevares, indtil du selv fjerner den. Gem først de tekster, du vil beholde.

## Om denne prøveversion

Windows-udgaven er afprøvet med modelhentning, mikrofonliste, syntetisk dansk tale indlæst direkte i behandlingen, tekstversioner og historik. Fysisk mikrofonoptagelse og indsættelse i andre programmer er endnu ikke kontrolleret. Ingen udgivelse på GitHub sker automatisk.

