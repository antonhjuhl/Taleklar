# Taleklar

Dictate into a text field and choose how much to keep. Taleklar runs in its own desktop window on **Windows x64** and **CachyOS Linux x64**. Speech recognition, editing and summaries run on your computer. Once you have downloaded your chosen models, you can work offline.

## Download 0.2.0

| Platform | Download | How to start |
| --- | --- | --- |
| Windows 10 or 11 | [Taleklar.exe](https://github.com/antonhjuhl/Taleklar/releases/download/v0.2.0/Taleklar.exe) | Save the file in a permanent folder and open it. No administrator access needed. |
| CachyOS | [taleklar-0.2.0-1-x86_64.pkg.tar.zst](https://github.com/antonhjuhl/Taleklar/releases/download/v0.2.0/taleklar-0.2.0-1-x86_64.pkg.tar.zst) | Run the command below in the download folder, then open Taleklar from the applications menu. |

```sh
sudo pacman -U ./taleklar-0.2.0-1-x86_64.pkg.tar.zst
```

[Release notes and checksums](https://github.com/antonhjuhl/Taleklar/releases/tag/v0.2.0) are public. No GitHub login is needed. The files are unsigned. Windows may show an unknown publisher warning. Taleklar uses the [Microsoft Edge WebView2 Runtime](https://developer.microsoft.com/microsoft-edge/webview2/) on Windows and GTK 3 with WebKitGTK 4.1 on CachyOS. The speech engine requires a modern x86-64-v3 CPU with AVX2, FMA and F16C.

**Upgrading from 0.1.0?** Quit the old app using its power button or Windows tray menu first. Closing the old tab leaves it running. On Windows, replace the old executable in its existing folder. On CachyOS, install the package and update any shortcut that points to the old executable. Your settings, models and saved text stay in the same data folder. If you have enabled autostart and moved the app, switch autostart off and on again.

## Make your first dictation

1. Open Taleklar. Download **Whisper Small** for a good starting point (190 MB).
2. In **Settings → Audio and language**, pick your microphone and click **Test microphone**. Choose **Danish** if you mainly speak Danish. Auto-detect works best with longer speech. The interface stays in English.
3. Choose a format on the Dictate screen. Place your cursor in another app and press **Ctrl+Alt+K**. Speak, then press the shortcut again. On Windows the displayed shortcut may change if another app already uses it. You can also enable hold-to-talk.
4. Use **Latest dictation** or **History** to compare and copy any version. The in-app recording button leaves the text in Taleklar so you can choose before copying.

**CachyOS with Wayland** — Assign a custom shortcut in your desktop settings to `/usr/bin/taleklar --toggle`. Press it once to start and again to stop. Use **Ctrl+V** to paste. On X11 the app uses xbindkeys and can paste automatically. Recording requires PulseAudio or the PipeWire Pulse service.

The global shortcut replaces your clipboard. Auto-paste tries to insert into the original window if it still has focus. Check the target field before dictating. If the text does not appear, use Ctrl+V or copy it from Taleklar. Each recording can last up to ten minutes.

Closing the window keeps the shortcut available and releases the window process. Run Taleklar again to reopen it. The power button quits the app. **Settings → Appearance** offers System, Forest, Midnight and Lavender.

## Four versions every time

| Version | What you get |
| --- | --- |
| Original | The speech model's transcript, including any recognition errors. |
| Clean | Fewer filler sounds and more consistent punctuation. |
| Compact | A shorter message with the main details. |
| Summary | The key tasks, lists, decisions and deadlines. |

Your selection controls what gets inserted. All four versions remain available together, even when some versions have identical wording. Older entries with missing versions are rebuilt from the best surviving text and marked. A missing original cannot be recovered exactly. If Taleklar replaces an empty closing remark with a fuller summary, you can expand **View earlier summary** to see the old one.

## Pick the right models

| Task | Lightweight option | More demanding option |
| --- | --- | --- |
| Speech recognition | Whisper Base (60 MB) or Small (190 MB) | Whisper Turbo (574 MB) |
| Clean and Compact | Local rules or Qwen 3 1.7B (1.11 GB) | Qwen 3 4B Instruct (2.50 GB) |
| Summary | Local rules | Qwen 3 4B Instruct or the smaller 1.7B model |

For richer summaries at a lower cost, leave **Clean and Compact** on **Local rules**, download **Qwen 3 · 4B Instruct** in **Settings → Writing and summaries**, then select it under **Summary**. Downloads are optional. Both writing models share a small CPU runtime downloaded once. Using a writing model adds processing time. Each model process exits when its task is done. You can also add writing instructions, such as “Keep every task, owner and due date.”

The default rules select sentences from the transcript and favor concrete information over microphone checks, greetings and vague endings. They work best in English and Danish. For a simple list, Taleklar keeps the items directly without asking a model to expand them. A model can rephrase more complex text. If a model fails, input is too long or checks catch issues such as missing list items or changed numbers, Taleklar uses local rules for that version. Always check important details against Original. Recognition errors and omissions are possible.

## Privacy and storage

- Audio is processed in memory. Taleklar does not save audio files or send recordings to a server. Optional model and runtime downloads contact Hugging Face and GitHub. Selected downloads are checked against SHA-256 values.
- History is local, unencrypted text. The default is 30 days. Choose **This session only** to keep just the latest result in memory and clear saved history. Writing models use a temporary prompt file that is removed after processing. Your operating system's clipboard history or sync settings may retain copied text.
- The window communicates with the app through a session-protected loopback address on this computer. No account is needed. The system web component may maintain local cache files.
- Data is stored under `%LOCALAPPDATA%\Taleklar` on Windows and `$XDG_CONFIG_HOME/Taleklar` or `~/.config/Taleklar` on CachyOS. Keep this folder private. Remove unneeded models in Settings.

See [BUILD.md](BUILD.md) for source builds and tests. Third-party notices are available under **Licenses** in the app and in [build](build/).
