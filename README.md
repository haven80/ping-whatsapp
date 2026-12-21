<div align="center">

<img src="winres/icon256.png" width="96" alt="Ping logo">

# Ping

**A lightweight, native WhatsApp client for Windows and Linux, in the style of MSN Messenger.**

A compact contact list, one window per conversation, no hidden browser inside.

[![Build](https://github.com/haven80/ping-whatsapp/actions/workflows/build.yml/badge.svg)](https://github.com/haven80/ping-whatsapp/actions/workflows/build.yml)
[![Latest version](https://img.shields.io/github/v/release/haven80/ping-whatsapp?include_prereleases&label=version&color=1f9d7a)](https://github.com/haven80/ping-whatsapp/releases)
![Windows 10 and 11](https://img.shields.io/badge/Windows-10%20%7C%2011-0078D4?logo=windows&logoColor=white)
![Linux](https://img.shields.io/badge/Linux-Wayland%20%7C%20X11-FCC624?logo=linux&logoColor=black)
![Go](https://img.shields.io/badge/Go-1.27-00ADD8?logo=go&logoColor=white)
[![License GPL-3.0](https://img.shields.io/badge/license-GPL--3.0-blue)](LICENSE)

[**Download**](https://github.com/haven80/ping-whatsapp/releases) · [Features](#features) · [Getting started](#getting-started) · [Privacy](#privacy-and-security) · [Building](#building-from-source) · [🇮🇹 Italiano](README.it.md)

<a href="https://www.paypal.com/paypalme/MassimilianoCassaro"><img src="https://img.shields.io/badge/Buy%20me%20a%20coffee-PayPal-00457C?logo=paypal&logoColor=white&style=for-the-badge" alt="Buy me a coffee with PayPal"></a>

<br>

<img src="docs/screenshots/hero.png" alt="Ping: the chat list and a conversation open in its own window" width="820">

</div>

---

## Why

Since late 2025, WhatsApp for Windows has been a wrapper around the web version: in practice, a hidden browser. Ping does the same job in a single native ~45 MB `.exe`, with an interface that recalls the messengers of the old days:

- **a narrow main window** with your contact list, always at hand;
- **one window per chat**, to place side by side and move around as you like;
- **an icon in the notification area**: closing the window doesn't quit Ping.

Prefer everything in one place? Under **Options › Windows** choose **Single**: the list and the chat side by side in one window, with the chat on the right or on the left. Every window reopens where you left it, even on a second screen.

The interface is in **English and Italian**: Ping follows your system language, and you can change it under *Options › Language*.

<div align="center">
<img src="docs/screenshots/finestra-unica.png" alt="Ping in single-window mode: list on the left and chat on the right" width="820">
<br><sub>Single-window mode.</sub>
</div>

<div align="center">
<img src="docs/screenshots/dark.png" alt="Ping with the dark theme" width="820">

<br><sub>Light and dark theme, automatic or your choice.</sub>
<br><br>
<img src="docs/screenshots/sfondi.png" alt="Chat header with the contact's photo, coloured backgrounds and the Black theme" width="820">
<br><sub>Chat header with the contact's photo, the Sky background, and the Black theme with dots.</sub>
</div>

## Features

<table>
<tr>
<td width="50%" valign="top">

### 💬 Messages
- Text, colour emoji and the classic emoticons `:)` `;)` `<3` `(y)`
- **Reply** quoting a message
- Quick **reactions** or any emoji; hover to see who reacted
- **Edit** and **delete** (for everyone or just for you)
- **Forward** to up to 5 chats at once
- **Polls:** create them from the paperclip, vote with one click, see who voted for what
- **Spoilers:** text between `||…||` stays hidden under a grey bar until you click it (the same syntax WhatsApp is introducing). Select text and choose *Spoiler* from the right-click menu, or press Ctrl+Shift+S
- **Copy** a message's text
- **Message info** on your messages: who read it, who played a voice message, who only received it and, in groups, who hasn't yet
- Delivery and read ticks, "typing…" with animated dots in the chat, online and last seen
- A button to jump back to the latest message when you scroll up

</td>
<td width="50%" valign="top">

### 🖼️ Content
- Full-quality photos and **stickers** in the chat
- **Animated GIFs** right inside the conversation
- **Voice notes and audio play inside Ping**, with a waveform, pause and click-to-seek (no external player)
- **Voice message transcription**, as on the phone, done on your PC with Whisper (see below)
- Videos and documents (type, pages, size); **right-click › Save as…** on photos, videos, audio, documents and stickers
- Locations with a map, contacts, polls, events
- **Clickable links** with a preview (title, description and image), also when you send them, YouTube included
- Forwarded and "view once" messages

</td>
</tr>
<tr>
<td valign="top">

### 📎 Sending
- Photos and files with the paperclip
- **Drag** files from File Explorer into the chat
- **Ctrl+V** to paste screenshots and images
- The text you type becomes the caption
- Stickers made on the fly from an image or a GIF
- Search for **GIFs and stickers online** (KLIPY)

</td>
<td valign="top">

### 👥 Groups
- **Mentions** with `@`: the list of participants pops up
- Mentions you receive show the name, not the number
- Coloured names for each sender
- Click a photo or a name: a **card** with a large photo, info, number and participants
- Sender's photo next to their messages (optional)

</td>
</tr>
</table>

<div align="center">
<img src="docs/screenshots/gruppi-emoji.png" alt="An @mention in a group and the emoji panel" width="900">
<br><sub>Mentions in groups, with photos next to the messages, and the emoji panel.</sub>
<br><br>
<img src="docs/screenshots/menu-inoltra.png" alt="Right-click menu on a message and picking chats to forward to" width="900">
<br><sub>Actions on hover and on right-click; forwarding to several chats.</sub>
<br><br>
<img src="docs/screenshots/sticker-opzioni-compatta.png" alt="Sticker panel, options and the compact list view" width="100%">
<br><sub>Stickers, options, and the compact ICQ-style view (names and status dot only).</sub>
</div>

<sub>The screenshots come from the built-in demo, which has Italian conversations.</sub>

### And also
Search chats and contacts by name · **pinned chats** (right-click a chat, synced with your phone) · an option to keep **unread chats on top** · an option to **see messages deleted** by their sender · **a notice when a new version is out** · archived chats · unread counters · Windows notifications with sound and a flashing taskbar button · incoming calls shown in the chat · one instance at a time.

## Getting started

1. **Download** `Ping.exe` from the [releases page](https://github.com/haven80/ping-whatsapp/releases) (`Ping-arm64.exe` for PCs with an ARM processor). No installation needed.
2. **Run it.** Windows may show *"Windows protected your PC"*: the executable isn't signed. Choose *More info › Run anyway*.
3. **Link your phone:** in WhatsApp open *Settings › Linked devices › Link a device* and scan the QR code.
4. After syncing, the chat list appears. **One click opens a conversation** in its own window.

### On Linux

It works on Fedora, Bazzite, Ubuntu, Arch and similar, with Wayland or X11 (KDE, GNOME…).

1. Download `ping-linux-x86_64.tar.gz` from the [releases page](https://github.com/haven80/ping-whatsapp/releases) and extract it.
2. In the `ping-whatsapp` folder run `./install.sh`. It installs for your user only, without `sudo`: it's fine on immutable systems like Bazzite and Silverblue too.
3. Open **Ping** from the applications menu and link your phone as above.

To uninstall: `./install.sh --remove`.

Optional, usually already there:
- **ffmpeg**: animated GIFs in the chat and sending GIFs;
- **wl-clipboard** (Wayland) or **xclip** (X11): pasting images and files with Ctrl+V;
- a **notification area**: KDE has one; on GNOME you need the *AppIndicator* extension (already enabled on Bazzite). Without it, closing the window quits Ping.

> [!TIP]
> Want to see what it looks like without linking your number? Run `Ping.exe -demo` (on Linux `ping-whatsapp -demo`): it shows the interface with sample conversations. All the pictures on this page come from there.

### Shortcuts and gestures

| Where | Action | What it does |
|---|---|---|
| Text field | `Enter` / `Shift+Enter` | Send / new line |
| Text field | `Ctrl+V` | Paste copied text, images or files |
| Text field | Right-click | Cut · Copy · Paste · Select all · Spoiler |
| Text field | `Ctrl+Shift+S` | Turn the selected text into a spoiler |
| Text field | `@` (in groups) | List of participants · `↑` `↓` to choose, `Enter` or `Tab` to insert |
| Text field | `Esc` | Close panels and menus, cancel a reply or an edit |
| Message | Hover › **⋯** | Menu with quick reactions, Reply, Forward, Copy, Save as…, Edit, Message info, Delete |
| Message | Right-click | The same menu, where you clicked |
| Voice note | Click on the waveform | Jump to that point |
| Quote | Click | Jump to the original message |
| Name in a group | Click | Open a private chat with that person |
| Chat window | Drag files | Add them as attachments |
| Notification area icon | Right-click › *Quit* | Really quit Ping |

### Options

From the gear at the top of the main window:

- **Language:** English or Italian; on *Automatic* it follows the system language
- **Theme:** System, Light, Dark or **Black** (pure black, ideal for OLED screens)
- **Emoji:** Google style (included), Fluent 3D or flat (Microsoft, as in Windows 11) and Twemoji; the ones not included are downloaded once, about 10 MB
- **Chat background:** 11 tints (Cream, Sand, Peach, Pink, Lavender, Sky, Mint, Sage, Slate, Night, Black) besides the theme's own, with doodles, dots or plain
- **Chat header:** plain, or with the contact's or group's photo, blurred (or their colour, if there's no photo)
- **Gradient band on top** of the contact list, on or off
- **Glass headers:** chats and the contact list scroll under the headers, blurred like frosted glass (Acrylic style); can be turned off
- **Title bar** (Windows 11): system, **Mica**, **Acrylic**, the same colour as Ping's header, or **built into Ping** (no title bar: the window buttons sit in Ping's headers, and you drag the window by them, with Snap and double-click to maximize)
- **Colours:** 10 schemes (Ping, Azure, Ocean, Violet, Orange, Cherry, Graphite and the pastel Pink, Sky, Mint), each in a light and a dark version
- **Windows:** separate as in MSN, or a single one with list and chat side by side
- **Profile photos in the list:** turned off, the list becomes compact, ICQ style
- **Photos next to messages:** shows who's writing, as in MSN
- **Search bar** shown or hidden
- **Unread chats on top** and **show deleted messages**
- **Sounds, notifications** and new-version notices
- **KLIPY key** to search GIFs and stickers online
- **Storage:** how much space attachments, profile photos and messages take, a button to open the attachments folder and one to clear it (attachments are downloaded again when you reopen them)
- **Log out this PC**

### Voice message transcription

Under every voice message there's a **Transcribe** button: the text appears below the waveform and stays saved. It's done by [Whisper](https://github.com/ggml-org/whisper.cpp) **on your PC**: the audio never leaves your computer.

Nothing is downloaded until you ask: the first time, Ping explains that it needs the speech recognition model and how big it is, and downloads it only when you agree (or from *Options › Voice messages*). You can choose:

| Model | Download | When to pick it |
|---|---|---|
| Base | 60 MB | the lightest, fine for clear voice messages |
| **Small** (default) | 190 MB | accurate and fast |
| Medium | 540 MB | the most accurate, even with noise and accents, but slower |

The transcription engine (a few MB) is built into Ping and only starts when it's needed. In Options you can also set the language (automatic, Italian, English), transcribe voice messages automatically when you open a chat, or hide the button. Right-click a transcribed voice message › *Copy transcript*.

### Online GIFs and stickers

Tenor, Google's service, shut down its API on 30 June 2026. Ping uses **[KLIPY](https://klipy.com)**, the same service WhatsApp adopted: it's free, but you need a personal key. Create one at [partner.klipy.com](https://partner.klipy.com) and paste it under *Options › Online GIFs and stickers*. Without a key you can still resend the ones you received or make new ones from files on your PC.

## Privacy and security

- **End-to-end encryption, like official WhatsApp.** Ping is an ordinary *linked device*: messages are encrypted on your PC with the Signal protocol, and files with a random key before they're uploaded. The servers only see encrypted data.
- **No server in between.** Ping talks directly to WhatsApp. To show a link preview it opens the linked page itself, as the phone does (for YouTube, Vimeo, TikTok, Spotify, SoundCloud, Reddit and X it asks the site's own oEmbed service). If you turn on voice message transcription, the model is downloaded once from Hugging Face (the official whisper.cpp repository), and transcription then happens offline. The only other service is KLIPY, and only if you enter a key: it receives what you search for and an anonymous identifier, never the content of your chats.
- **Data stays local.** Session, messages and downloaded files live in `%APPDATA%\Ping` (on Linux `~/.config/Ping`) and **are not encrypted on disk**: anyone with access to your account can read them. To unlink Ping at any time: *WhatsApp on your phone › Linked devices*.

| File in `%APPDATA%\Ping` | Contents |
|---|---|
| `session.db` | Linked device keys |
| `ping.db` | Chats and messages |
| `media\`, `avatars\` | Downloaded files and profile photos |
| `whisper\` | Transcription engine and model (only if you turned it on) |
| `settings.json` | Options |
| `crash.log` | Any errors (Ping tries to keep going instead of closing) |

Deleting the folder starts from scratch.

## Limitations

- **Voice and video calls:** they show up in the chat, but you answer them on your phone.
- **Not supported yet:** recording voice notes, status updates.
- **Polls that arrived before Ping was linked:** you see them with their votes, but you need your phone to vote (only the phone has the key to encrypt the vote).
- **Regular videos:** they open in the system player. GIFs, on the other hand, play in the chat.
- **M4A/AAC audio:** on Windows the system decodes it; on Linux you need ffmpeg (WhatsApp voice notes, in Opus, always work).
- **On Linux:** no dragging files into the chat (use the paperclip or Ctrl+V), and windows don't remember their position: on Wayland the desktop decides it.

> [!WARNING]
> **Ping is not a WhatsApp or Meta product, and is not affiliated with them.** Using an unofficial client goes against WhatsApp's terms of service. For normal personal use bans are rare, but the risk isn't zero and it concerns your real number. If you want to try it carefully, start with a secondary number.

## FAQ

<details>
<summary><b>The QR code expired, what do I do?</b></summary>

Press *New code* in Ping's window and scan the new one.
</details>

<details>
<summary><b>Where did my old messages go?</b></summary>

On the first connection your phone only sends Ping the recent history, as with WhatsApp Web, and Ping keeps the last 60 messages per chat. From then on, every new message arrives and stays saved.
</details>

<details>
<summary><b>I closed the window but Ping is still running</b></summary>

That's on purpose: it stays in the notification area so your messages keep arriving. To really quit: right-click the icon › *Quit*.
</details>

<details>
<summary><b>Something doesn't work</b></summary>

Open an [issue](https://github.com/haven80/ping-whatsapp/issues) and attach the `%APPDATA%\Ping\crash.log` file, if there is one. Before posting it, check that it doesn't contain personal information.
</details>

## Building from source

Ping is written in **Go**. The Windows build needs no cgo: you can build it from any system.

```bash
git clone https://github.com/haven80/ping-whatsapp.git
cd ping-whatsapp
go run github.com/tc-hib/go-winres@latest make --arch amd64      # icon and file information
GOOS=windows GOARCH=amd64 go build -trimpath -ldflags "-s -w -H windowsgui" -o Ping.exe .
```

On Linux you need gcc and the Wayland, X11 and EGL development libraries. On Fedora:

```bash
sudo dnf install gcc pkg-config wayland-devel libX11-devel libxkbcommon-x11-devel mesa-libGLES-devel mesa-libEGL-devel libXcursor-devel vulkan-headers
go build -trimpath -ldflags "-s -w" -o ping-whatsapp .
```

On Bazzite it's easiest to build inside a Fedora container (`distrobox create -i fedora`, then `distrobox enter fedora`).

**With GitHub Actions** ([`.github/workflows/build.yml`](.github/workflows/build.yml)):

1. every push runs checks and tests on Windows and Linux;
2. if they pass, Ping is built for Windows (x64 and ARM64) and Linux (x86_64);
3. the files can be downloaded from *Actions › Artifacts*.

A `v*` tag (for example `git tag v1.0.0 && git push --tags`) publishes a Release with the executables attached.

<details>
<summary><b>How it's made</b></summary>

| Part | Technology |
|---|---|
| WhatsApp protocol | [whatsmeow](https://github.com/tulir/whatsmeow), the same library used by the mautrix bridges for Matrix |
| Interface | [Gio](https://gioui.org), a native GPU-drawn interface |
| Local storage | Pure-Go SQLite ([modernc.org/sqlite](https://gitlab.com/cznic/sqlite)) |
| Video and GIFs | Media Foundation on Windows (no ffmpeg), ffmpeg on Linux |
| Transcription | [whisper.cpp](https://github.com/ggml-org/whisper.cpp) 1.9.6, built by the CI and embedded with `-tags whisper` |
| Audio | [gopus](https://github.com/thesyncim/gopus) for Opus voice notes, [go-mp3](https://github.com/hajimehoshi/go-mp3), output through [oto](https://github.com/ebitengine/oto): all in Go |
| WebP stickers | [nativewebp](https://github.com/HugoSmits86/nativewebp) |
| Windows integration | Win32 APIs: notification area, clipboard, drag and drop, notifications |
| Linux integration | D-Bus: notifications, notification area ([systray](https://github.com/fyne-io/systray)), file chooser portal, light/dark theme |

</details>

## Support the project

Ping is free and open source, and I build it in my spare time. If it's useful to you and you'd like to say thanks, you can [buy me a coffee with PayPal](https://www.paypal.com/paypalme/MassimilianoCassaro). It's never required: a star on the repository or a bug report help just as much.

<p align="center">
<a href="https://www.paypal.com/paypalme/MassimilianoCassaro"><img src="https://img.shields.io/badge/Buy%20me%20a%20coffee-PayPal-00457C?logo=paypal&logoColor=white&style=for-the-badge" alt="Buy me a coffee with PayPal"></a>
</p>

## Credits and licenses

Ping is free software, released under the **GNU GPL v3** license (see [LICENSE](LICENSE)). It uses these libraries, which keep their own licenses:

| Library | License |
|---|---|
| [whatsmeow](https://github.com/tulir/whatsmeow) | Mozilla Public License 2.0 |
| [Gio](https://gioui.org) | MIT / Unlicense |
| [modernc.org/sqlite](https://gitlab.com/cznic/sqlite) | BSD |
| [nativewebp](https://github.com/HugoSmits86/nativewebp), [go-qrcode](https://github.com/skip2/go-qrcode) | MIT |
| [Noto Color Emoji](https://github.com/googlefonts/noto-emoji) | SIL Open Font License (see `fonts/`) |
| [Fluent UI System Icons](https://github.com/microsoft/fluentui-system-icons) (icons on Linux) | MIT (see `fonts/`) |
| [Fluent Emoji](https://github.com/microsoft/fluentui-emoji) (optional emoji style) | MIT |
| [Twemoji](https://github.com/jdecked/twemoji) (optional emoji style), © Twitter and contributors | CC-BY 4.0 |
| [systray](https://github.com/fyne-io/systray), [godbus](https://github.com/godbus/dbus) | Apache 2.0 / BSD |
| [gopus](https://github.com/thesyncim/gopus), [go-mp3](https://github.com/hajimehoshi/go-mp3), [oto](https://github.com/ebitengine/oto) | BSD-3 / Apache 2.0 |
| [whisper.cpp](https://github.com/ggml-org/whisper.cpp) (transcription engine) and the [Whisper](https://github.com/openai/whisper) models by OpenAI | MIT |

WhatsApp is a trademark of WhatsApp LLC. Ping is an independent project and is not affiliated with, endorsed or sponsored by WhatsApp or Meta.

<div align="center">
<sub>Made by <a href="https://github.com/haven80">HaVeN80</a></sub>
</div>
