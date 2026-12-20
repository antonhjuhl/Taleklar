# Taleklar

Dictate into a text field and choose how much to keep. Taleklar runs in its own desktop window on **Windows x64** and **CachyOS Linux x64**. Speech recognition, editing, summaries and Ask AI run on your computer. Web search is optional. Once you have downloaded your chosen models, you can work offline.

## Download 0.4.0

| Platform | Download | How to start |
| --- | --- | --- |
| Windows 10 or 11 | [Taleklar.exe](https://github.com/antonhjuhl/Taleklar/releases/download/v0.4.0/Taleklar.exe) | Save the file in a permanent folder and open it. No administrator access needed. |
| CachyOS | [taleklar-0.4.0-1-x86_64.pkg.tar.zst](https://github.com/antonhjuhl/Taleklar/releases/download/v0.4.0/taleklar-0.4.0-1-x86_64.pkg.tar.zst) | Run the command below in the download folder, then open Taleklar from the applications menu. |

```sh
sudo pacman -U ./taleklar-0.4.0-1-x86_64.pkg.tar.zst
```

[Release notes and checksums](https://github.com/antonhjuhl/Taleklar/releases/tag/v0.4.0) are public. No GitHub login is needed. The files are unsigned. Windows may show an unknown publisher warning. Taleklar uses the [Microsoft Edge WebView2 Runtime](https://developer.microsoft.com/microsoft-edge/webview2/) on Windows and GTK 3 with WebKitGTK 4.1 on CachyOS. The speech engine requires a modern x86-64-v3 CPU with AVX2, FMA and F16C.

**Upgrading from an earlier version?** Quit the old app using its power button or Windows tray menu first. Closing the old tab leaves it running. On Windows, replace the old executable in its existing folder. On CachyOS, install the package and update any shortcut that points to the old executable. Your settings, models and saved text stay in the same data folder. If you have enabled autostart and moved the app, switch autostart off and on again.

## Make your first dictation

1. Open Taleklar. Download **Whisper Small** for a good starting point (190 MB).
2. In **Settings → Audio and language**, pick your microphone and click **Test microphone**. Choose **Danish** if you mainly speak Danish. Auto-detect works best with longer speech. The interface stays in English.
3. Choose a format on the Dictate screen. Place your cursor in another app and press **Ctrl+Alt+K**. Speak, then press the shortcut again. While recording, click **Original**, **Clean**, **Compact** or **Summary** in the floating bar to override your choice for just this recording.
4. Use **Latest dictation** or **History** to compare and copy any version. The in-app recording button leaves the text in Taleklar so you can choose before copying.

## Ask AI

Use **Ctrl+Alt+J** to ask a question by voice. Press it again to stop. Taleklar opens **Ask AI** with the response. Ask another question to continue the conversation. The dictation shortcut still inserts text in your active app. Ask AI answers stay in the app until you choose **Copy**.

1. Choose **Danish** in **Settings → Audio and language** for Danish voice questions and answers. Download one speech model for voice input and one Qwen model under **Writing and summaries**. If you already have both, no additional model download is needed.
2. **Ask AI** also accepts typed questions. Press Enter to send, Shift+Enter for a new line. **Edit question** puts an earlier question in the composer so you can correct it before sending again.
3. **Auto** prefers Qwen 3.5 4B and can reuse other installed Qwen models. Choose a specific model under **Settings → Writing and summaries → Ask AI**. The app can switch from 9B to 4B if NVIDIA memory is low. It releases the model after each answer.
4. To change the shortcut, click **Change** on the Ask AI page or select **Ask AI** in **Settings → Shortcut and paste → Global shortcut**. Choose a separate key from Dictate. On Wayland, assign a desktop shortcut to `/usr/bin/taleklar --ask`.

### Optional web search

Select **Search web once** before asking by voice or text. This sends keywords from the next question to Bing web and news search over HTTPS. The search provider receives the query and standard connection information. Only enable this for questions you want to share. Include the subject in a web follow-up, as previous messages are kept local. The switch resets after one question or when the window closes.

Taleklar uses search snippets and titles, with links to open in your default browser. It does not retrieve the full articles. Results depend on availability and may be outdated, incomplete or incorrect. Check the original sources for important claims. Without relevant results the app offers a retry instead of presenting an offline answer as verified.

### Conversation memory

**New chat** clears the current conversation. Taleklar keeps up to 12 questions and answers in memory and uses up to four recent exchanges, shortened to fit the model. Closing the window keeps the background app running. Quitting the app clears the conversation. Questions and answers are excluded from dictation history. The same temporary prompt file handling as local writing applies.

## Use one button or a combination

Under **Settings → Shortcut and paste**, select **Dictate** or **Ask AI** and click the current shortcut. Press one key such as **F8**, or a combination such as **Ctrl+Shift+9**. Review the choice and click **Use shortcut**. Choose **Reset** to restore the default for the selected action.

- A single letter, digit, arrow, Space or numpad key can work. A global shortcut may take that key away from other apps, including text editors. Pick an unused key. Windows checks for registration conflicts before saving.
- On Windows you can also release a single modifier such as **RightCtrl** or choose **Mouse4**, **Mouse5** or **MiddleMouse**. The original action still works. A modifier may start dictation during other shortcuts. Try **Hold the shortcut to talk** for push-to-talk.
- To enter a key by name, expand **Type a shortcut instead**, type the name and select **Review**. This also works for Escape, which cancels interactive capture. The operating system or keyboard firmware may reserve some keys.

**CachyOS with Wayland** — Assign a custom shortcut in your desktop settings to `/usr/bin/taleklar --toggle`. Press it once to start and again to stop. Use **Ctrl+V** to paste. On X11 the app uses xbindkeys and can paste automatically. Recording requires PulseAudio or the PipeWire Pulse service.

The global shortcut replaces your clipboard. Auto-paste tries to insert into the original window if it still has focus. Check the target field before dictating. If the text does not appear, use Ctrl+V or copy it from Taleklar. Each recording can last up to ten minutes.

Closing the window keeps the shortcut available and releases the window process. Run Taleklar again to reopen it. The power button quits the app. **Settings → Appearance** offers System, Forest, Midnight and Lavender.

## While gaming

Choose a shortcut that the game leaves free. Turn off **Paste automatically** to keep the result on your clipboard and paste in chat when ready. Borderless windowed mode can help if full screen hides the recording bar. Taleklar processes longer recordings as you speak and inserts text after you stop.

If performance drops, try Whisper Small with **Local rules**, then edit the saved transcript later. See **Settings → Model storage** for the disk space taken by installed model files and shared engines. GPU memory is separate and is used during processing.

## Four versions every time

| Version | What you get |
| --- | --- |
| Original | The speech model's transcript, including any recognition errors. |
| Clean | Fewer filler words, with grammar and punctuation corrections when using AI. |
| Compact | A shorter message with related details grouped together. Multiple requests can become bullet points. |
| Summary | The key tasks, lists, decisions and deadlines. |

Your selection controls what gets inserted. All four versions remain available together, even when some versions have identical wording. Older entries with missing versions are rebuilt from the best surviving text and marked. A missing original cannot be recovered exactly. If Taleklar replaces an empty closing remark with a fuller summary, you can expand **View earlier summary** to see the old one.

## Writing and summaries

**Whisper** turns audio into words. Taleklar starts processing longer recordings while you speak and looks for pauses to split the audio. **Settings → Writing and summaries** controls a separate local editing step. Choose a model for **Clean and Compact** and another for **Summary**, or use the same one for both. **Original** always skips editing.

- **Local rules** use punctuation, phrases and sentence selection. They are fast and work best in English and Danish.
- **Qwen** reads the transcript as a whole and can use context to correct recognition errors, remove false starts and group requests. Set **Writing instructions** to guide the tone. Add short spelling hints in **Speech recognition → Names and vocabulary**.
- Only the selected format waits for AI. The other versions start with local rules. Select one to refine it, or use **Edit with** on a saved result. Very short messages and simple lists can skip automatic editing.
- If the editor fails, the input is too long or checks catch issues such as changed numbers, Taleklar keeps the local version. Always check important details against Original. Both recognition and editing can make mistakes.

## Pick the right models

| Task | Lightweight option | Larger option |
| --- | --- | --- |
| Speech recognition | Whisper Base (60 MB) or Small (190 MB) | Whisper Turbo (574 MB) |
| Editing and summaries | Local rules or Qwen 3 1.7B (1.11 GB) | Qwen 3 4B Instruct (2.50 GB), Qwen 3.5 4B (2.74 GB) or Qwen 3.5 9B (5.68 GB) |

For a lightweight setup, start with Small and Local rules. For complex dictation on a machine with enough memory, try Turbo with Qwen 3.5 9B and select **Compact**. Choose **Danish** for Danish speech. All writing models share a CPU runtime and release their memory after editing.

**Settings → Hardware acceleration** offers optional downloads. On compatible NVIDIA systems running Windows, install **NVIDIA speech** first and then **NVIDIA writing**. With both Qwen 3.5 models installed, Taleklar can switch from 9B to 4B when graphics memory is limited. **Vulkan writing** is available on Windows and CachyOS. CPU processing can take considerably longer, especially while other apps are using the GPU.

## Privacy and storage

- Audio is processed in memory. Taleklar does not save audio files or send recordings to a server. Optional model and runtime downloads contact Hugging Face and GitHub. Selected downloads are checked against SHA-256 values.
- History is local, unencrypted text. The default is 30 days. Choose **This session only** to keep just the latest result in memory and clear saved history. Writing models use a temporary prompt file that is removed after processing. Your operating system's clipboard history or sync settings may retain copied text.
- The window communicates with the app through a session-protected loopback address on this computer. No account is needed. The system web component may maintain local cache files.
- Data is stored under `%LOCALAPPDATA%\Taleklar` on Windows and `$XDG_CONFIG_HOME/Taleklar` or `~/.config/Taleklar` on CachyOS. Keep this folder private. Remove unneeded models in Settings.

See [BUILD.md](BUILD.md) for source builds and tests. Third-party notices are available under **Licenses** in the app and in [build](build/).
