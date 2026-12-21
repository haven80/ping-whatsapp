<div align="center">

<img src="winres/icon256.png" width="96" alt="Logo di Ping">

# Ping

**Un client WhatsApp per Windows e Linux leggero, nativo, in stile MSN Messenger.**

Lista contatti compatta, una finestra per ogni conversazione, nessun browser nascosto dentro.

[![Build](https://github.com/haven80/ping-whatsapp/actions/workflows/build.yml/badge.svg)](https://github.com/haven80/ping-whatsapp/actions/workflows/build.yml)
[![Ultima versione](https://img.shields.io/github/v/release/haven80/ping-whatsapp?include_prereleases&label=versione&color=1f9d7a)](https://github.com/haven80/ping-whatsapp/releases)
![Windows 10 e 11](https://img.shields.io/badge/Windows-10%20%7C%2011-0078D4?logo=windows&logoColor=white)
![Linux](https://img.shields.io/badge/Linux-Wayland%20%7C%20X11-FCC624?logo=linux&logoColor=black)
![Go](https://img.shields.io/badge/Go-1.27-00ADD8?logo=go&logoColor=white)
[![Licenza GPL-3.0](https://img.shields.io/badge/licenza-GPL--3.0-blue)](LICENSE)

[**Scarica**](https://github.com/haven80/ping-whatsapp/releases) · [Funzioni](#funzioni) · [Come si usa](#come-si-usa) · [Privacy](#privacy-e-sicurezza) · [Compilare](#compilare-dai-sorgenti) · [🇬🇧 English](README.md)

<a href="https://www.paypal.com/paypalme/MassimilianoCassaro"><img src="https://img.shields.io/badge/Offrimi%20un%20caff%C3%A8-PayPal-00457C?logo=paypal&logoColor=white&style=for-the-badge" alt="Offrimi un caffè con PayPal"></a>

<br>

<img src="docs/screenshots/hero.png" alt="Ping: lista delle chat e una conversazione aperta in una finestra separata" width="820">

</div>

---

## Perché

Da fine 2025 WhatsApp per Windows è un involucro della versione web: in pratica un browser nascosto. Ping fa la stessa cosa in un unico `.exe` nativo da ~45 MB, con un'interfaccia che ricorda i messenger di una volta:

- **una finestra principale stretta** con la lista dei contatti, sempre a portata di mano;
- **una finestra per ogni chat**, da affiancare e spostare come vuoi;
- **un'icona nell'area di notifica**: chiudere la finestra non chiude Ping.

Preferisci tutto insieme? In **Opzioni › Finestre** scegli **Unica**: lista e chat affiancate in una sola finestra, con la chat a destra o a sinistra. Ogni finestra si riapre dove l'avevi lasciata, anche su un secondo schermo.

<div align="center">
<img src="docs/screenshots/finestra-unica.png" alt="Ping in modalità finestra unica: lista a sinistra e chat a destra" width="820">
<br><sub>Modalità finestra unica.</sub>
</div>

<div align="center">
<img src="docs/screenshots/dark.png" alt="Ping con il tema scuro" width="820">

<br><sub>Tema chiaro e scuro, automatico o a scelta.</sub>
<br><br>
<img src="docs/screenshots/sfondi.png" alt="Testata con la foto del contatto, sfondi colorati e tema Nero" width="820">
<br><sub>Testata con la foto del contatto, sfondo Cielo e tema Nero con i puntini.</sub>
</div>

## Funzioni

<table>
<tr>
<td width="50%" valign="top">

### 💬 Messaggi
- Testo, emoji a colori e le vecchie emoticon `:)` `;)` `<3` `(y)`
- **Rispondi** citando un messaggio
- **Reazioni** rapide o con qualsiasi emoji; passandoci sopra vedi chi le ha messe
- **Modifica** ed **elimina** (per tutti o solo per te)
- **Inoltra** fino a 5 chat in un colpo
- **Sondaggi:** creali dalla graffetta, vota con un clic, guarda chi ha votato cosa
- **Spoiler:** il testo tra `||…||` resta nascosto sotto una barra grigia finché non lo clicchi (la stessa sintassi che sta introducendo WhatsApp). Seleziona il testo e scegli *Spoiler* dal tasto destro, oppure premi Ctrl+Shift+S
- **Copia** il testo di un messaggio
- **Info messaggio** sui tuoi messaggi: chi l'ha letto, chi ha ascoltato il vocale, chi l'ha solo ricevuto e, nei gruppi, chi ancora no
- Spunte di consegna e lettura, "sta scrivendo…" con i puntini animati nella chat, online e ultimo accesso
- Pulsante per tornare all'ultimo messaggio quando si risale nella chat

</td>
<td width="50%" valign="top">

### 🖼️ Contenuti
- Foto e **sticker** a piena qualità nella chat
- **GIF animate** direttamente nella conversazione
- **Vocali e audio si ascoltano dentro Ping**, con forma d'onda, pausa e salto con un clic (niente lettore esterno)
- **Trascrizione dei vocali** come sul telefono, fatta sul tuo PC con Whisper (vedi sotto)
- Video e documenti (tipo, pagine, dimensione); **tasto destro › Salva con nome…** su foto, video, audio, documenti e sticker
- Posizioni con mappa, contatti, sondaggi, eventi
- **Link cliccabili** con anteprima (titolo, descrizione e immagine), anche quando li invii tu, YouTube compreso
- Messaggi inoltrati e "visualizza una volta"

</td>
</tr>
<tr>
<td valign="top">

### 📎 Inviare
- Foto e file con la graffetta
- **Trascina** file da Esplora risorse nella chat
- **Ctrl+V** per incollare screenshot e immagini
- Il testo scritto diventa la didascalia
- Sticker creati al volo da un'immagine o una GIF
- Ricerca di **GIF e sticker online** (KLIPY)

</td>
<td valign="top">

### 👥 Gruppi
- **Menzioni** con `@`: compare l'elenco dei partecipanti
- Le menzioni ricevute mostrano il nome, non il numero
- Nome colorato di chi scrive
- Clic su foto o nome: **scheda** con foto grande, info, numero e partecipanti
- Foto di chi scrive accanto ai messaggi (opzionale)

</td>
</tr>
</table>

<div align="center">
<img src="docs/screenshots/gruppi-emoji.png" alt="Menzione con @ in un gruppo e pannello delle emoji" width="900">
<br><sub>Menzioni nei gruppi, con le foto accanto ai messaggi, e il pannello delle emoji.</sub>
<br><br>
<img src="docs/screenshots/menu-inoltra.png" alt="Menu del tasto destro su un messaggio e scelta delle chat per l'inoltro" width="900">
<br><sub>Azioni al passaggio del mouse e col tasto destro; inoltro a più chat.</sub>
<br><br>
<img src="docs/screenshots/sticker-opzioni-compatta.png" alt="Pannello sticker, opzioni e vista compatta della lista" width="100%">
<br><sub>Sticker, opzioni, e la vista compatta in stile ICQ (solo nomi e pallino di stato).</sub>
</div>

### E inoltre
Ricerca di chat e contatti per nome · **chat fissate in alto** (tasto destro sulla chat, sincronizzate con il telefono) · opzione per avere **le non lette in cima** · opzione per **vedere i messaggi eliminati** da chi li ha scritti · **avviso quando esce una nuova versione** · chat archiviate · conteggio dei non letti · notifiche di Windows con suono e lampeggio sulla barra · chiamate in arrivo segnalate nella chat · una sola istanza alla volta.

## Come si usa

1. **Scarica** `Ping.exe` dalla [pagina delle versioni](https://github.com/haven80/ping-whatsapp/releases) (`Ping-arm64.exe` per i PC con processore ARM). Non serve installarlo.
2. **Avvialo.** Windows potrebbe mostrare *"Windows ha protetto il PC"*: l'eseguibile non è firmato. Scegli *Ulteriori informazioni › Esegui comunque*.
3. **Collega il telefono:** su WhatsApp apri *Impostazioni › Dispositivi collegati › Collega un dispositivo* e inquadra il codice QR.
4. Dopo la sincronizzazione compare la lista delle chat. **Un clic apre la conversazione** in una finestra a sé.

### Su Linux

Funziona su Fedora, Bazzite, Ubuntu, Arch e simili, con Wayland o X11 (KDE, GNOME…).

1. Scarica `ping-linux-x86_64.tar.gz` dalla [pagina delle versioni](https://github.com/haven80/ping-whatsapp/releases) ed estrailo.
2. Nella cartella `ping-whatsapp` esegui `./install.sh`. Installa solo per il tuo utente, senza `sudo`: va bene anche sui sistemi immutabili come Bazzite e Silverblue.
3. Apri **Ping** dal menu delle applicazioni e collega il telefono come sopra.

Per disinstallarlo: `./install.sh --remove`.

Facoltativi, di solito già presenti:
- **ffmpeg**: GIF animate nella chat e invio di GIF;
- **wl-clipboard** (Wayland) o **xclip** (X11): incollare immagini e file con Ctrl+V;
- un'**area di notifica**: KDE ce l'ha; su GNOME serve l'estensione *AppIndicator* (su Bazzite è già attiva). Senza, chiudere la finestra chiude Ping.

> [!TIP]
> Vuoi vedere com'è senza collegare il tuo numero? Avvia `Ping.exe -demo` (su Linux `ping-whatsapp -demo`): mostra l'interfaccia con conversazioni di prova. Tutte le immagini di questa pagina vengono da lì.

### Scorciatoie e gesti

| Dove | Azione | Cosa fa |
|---|---|---|
| Campo di testo | `Invio` / `Maiusc+Invio` | Invia / va a capo |
| Campo di testo | `Ctrl+V` | Incolla testo, immagini o file copiati |
| Campo di testo | Tasto destro | Taglia · Copia · Incolla · Seleziona tutto · Spoiler |
| Campo di testo | `Ctrl+Shift+S` | Trasforma il testo selezionato in spoiler |
| Campo di testo | `@` (nei gruppi) | Elenco dei partecipanti · `↑` `↓` per scegliere, `Invio` o `Tab` per inserire |
| Campo di testo | `Esc` | Chiude pannelli e menu, annulla risposta o modifica |
| Messaggio | Passaggio del mouse › **⋯** | Menu con reazioni rapide, Rispondi, Inoltra, Copia, Salva con nome…, Modifica, Info messaggio, Elimina |
| Messaggio | Tasto destro | Lo stesso menu, dove hai cliccato |
| Vocale | Clic sulla forma d'onda | Salta a quel punto |
| Citazione | Clic | Salta al messaggio originale |
| Nome in un gruppo | Clic | Apre la chat privata con quella persona |
| Finestra della chat | Trascina file | Li aggiunge come allegati |
| Icona nell'area di notifica | Clic destro › *Esci* | Chiude Ping davvero |

### Opzioni

Dall'ingranaggio in alto nella finestra principale:

- **Lingua:** italiano o inglese; in automatico segue la lingua del sistema
- **Tema:** Sistema, Chiaro, Scuro o **Nero** (nero puro, ideale per gli schermi OLED)
- **Emoji:** stile Google (incluso), Fluent 3D o piatte (Microsoft, come Windows 11) e Twemoji; quelli non inclusi si scaricano una volta, circa 10 MB
- **Sfondo delle chat:** 11 tinte (Crema, Sabbia, Pesca, Rosa, Lavanda, Cielo, Menta, Salvia, Ardesia, Notte, Nero) oltre a quella del tema, con disegnini, puntini o in tinta unita
- **Testata della chat:** semplice oppure con la foto del contatto o del gruppo, sfocata (o il suo colore, se non ha foto)
- **Fascia sfumata in alto** nella lista contatti, attivabile o no
- **Testate in vetro:** chat ed elenco scorrono sotto le testate, sfocati come vetro smerigliato (stile Acrylic); si possono disattivare
- **Barra del titolo** (Windows 11): di sistema, **Mica**, **Acrylic**, dello stesso colore della testata di Ping o **integrata in Ping** (niente barra: i pulsanti della finestra stanno nelle testate di Ping e la finestra si trascina da lì, con Snap e doppio clic per ingrandire)
- **Colori:** 10 temi (Ping, Azzurro, Oceano, Viola, Arancio, Ciliegia, Grafite e i pastello Rosa, Cielo, Menta), ognuno in versione chiara e scura
- **Finestre:** separate come su MSN, oppure una sola con lista e chat affiancate
- **Foto profilo nella lista:** spente, la lista diventa compatta in stile ICQ
- **Foto accanto ai messaggi:** mostra chi scrive, come su MSN
- **Barra di ricerca** visibile o nascosta
- **Chat non lette in alto** e **messaggi eliminati visibili**
- **Suoni, notifiche** e avviso delle nuove versioni
- **Chiave KLIPY** per cercare GIF e sticker online
- **Archivio:** quanto spazio occupano allegati, foto profilo e messaggi, un pulsante per aprire la cartella degli allegati e uno per svuotarla (gli allegati si riscaricano quando li riapri)
- **Disconnetti questo PC**

### Trascrizione dei vocali

Sotto ogni vocale c'è il pulsante **Trascrivi**: il testo compare sotto la forma d'onda e resta salvato. La fa [Whisper](https://github.com/ggml-org/whisper.cpp) **sul tuo PC**: l'audio non esce dal computer.

Non si scarica niente finché non lo chiedi: la prima volta Ping spiega che serve il modello di riconoscimento e quanto pesa, e lo scarica solo se sei d'accordo (oppure da *Opzioni › Vocali*). Puoi scegliere:

| Modello | Download | Quando sceglierlo |
|---|---|---|
| Base | 60 MB | il più leggero, va bene per i vocali chiari |
| **Small** (predefinito) | 190 MB | preciso e veloce |
| Medium | 540 MB | il più preciso, anche con rumore e accenti, ma più lento |

Il motore di trascrizione (pochi MB) è incluso in Ping e parte solo quando serve. Nelle Opzioni puoi anche scegliere la lingua (automatica, italiano, inglese), far trascrivere i vocali in automatico quando apri una chat, o nascondere il pulsante. Tasto destro su un vocale trascritto › *Copia la trascrizione*.

### GIF e sticker online

Tenor, il servizio di Google, ha chiuso la sua API il 30 giugno 2026. Ping usa **[KLIPY](https://klipy.com)**, lo stesso servizio adottato da WhatsApp: è gratuito ma serve una chiave personale. Creala su [partner.klipy.com](https://partner.klipy.com) e incollala in *Opzioni › GIF e sticker online*. Senza chiave puoi comunque reinviare quelli ricevuti o crearne di nuovi dai file del PC.

## Privacy e sicurezza

- **Cifratura end-to-end come WhatsApp ufficiale.** Ping è un normale *dispositivo collegato*: i messaggi vengono cifrati sul PC con il protocollo Signal, e i file con una chiave casuale prima di essere caricati. I server vedono solo dati cifrati.
- **Nessun server intermedio.** Ping parla direttamente con WhatsApp. Per l'anteprima di un link apre lui stesso la pagina, come fa il telefono (per YouTube, Vimeo, TikTok, Spotify, SoundCloud, Reddit e X lo chiede al servizio oEmbed del sito). Se attivi la trascrizione dei vocali, il modello si scarica una volta da Hugging Face (il repository ufficiale di whisper.cpp), poi la trascrizione avviene senza rete. L'unico altro servizio è KLIPY, e solo se inserisci una chiave: riceve il testo che cerchi e un identificativo anonimo, mai il contenuto delle chat.
- **Dati in locale.** Sessione, messaggi e file scaricati stanno in `%APPDATA%\Ping` e **non sono cifrati sul disco**: chi accede al tuo account Windows può leggerli. Per scollegare Ping in qualsiasi momento: *WhatsApp sul telefono › Dispositivi collegati*.

| File in `%APPDATA%\Ping` | Contenuto |
|---|---|
| `session.db` | Chiavi del dispositivo collegato |
| `ping.db` | Chat e messaggi |
| `media\`, `avatars\` | File scaricati e foto profilo |
| `whisper\` | Motore e modello della trascrizione (solo se l'hai attivata) |
| `settings.json` | Opzioni |
| `crash.log` | Eventuali errori (Ping prova a proseguire invece di chiudersi) |

Cancellando la cartella si riparte da zero.

## Limiti

- **Chiamate vocali e video:** compaiono nella chat, ma si rispondono dal telefono.
- **Non ancora supportati:** registrazione di vocali, stati.
- **Sondaggi arrivati prima di collegare Ping:** si vedono con i voti, ma per votare serve il telefono (la chiave per cifrare il voto ce l'ha solo lui).
- **Video normali:** si aprono nel lettore del sistema. Le GIF invece si animano nella chat.
- **Audio M4A/AAC:** su Windows li decodifica il sistema, su Linux serve ffmpeg (i vocali di WhatsApp, in Opus, funzionano sempre).
- **Su Linux:** niente trascinamento di file nella chat (usa la graffetta o Ctrl+V) e le finestre non ricordano la posizione: su Wayland la decide il desktop.

> [!WARNING]
> **Ping non è un prodotto WhatsApp né Meta, e non è affiliato a loro.** Usare un client non ufficiale va contro i termini di servizio di WhatsApp. Per un uso personale normale i blocchi sono rari, ma il rischio non è zero e riguarda il tuo numero vero. Se vuoi provarlo con prudenza, inizia con un numero secondario.

## Domande frequenti

<details>
<summary><b>Il QR è scaduto, cosa faccio?</b></summary>

Premi *Nuovo codice* nella finestra di Ping e inquadra quello nuovo.
</details>

<details>
<summary><b>Dove sono finiti i messaggi vecchi?</b></summary>

Alla prima connessione il telefono invia a Ping solo la cronologia recente, come succede con WhatsApp Web, e Ping ne conserva gli ultimi 60 messaggi per chat. Da quel momento in poi i messaggi nuovi arrivano tutti e restano salvati.
</details>

<details>
<summary><b>Ho chiuso la finestra ma Ping è ancora attivo</b></summary>

È voluto: resta nell'area di notifica per farti arrivare i messaggi. Per chiuderlo davvero: clic destro sull'icona › *Esci*.
</details>

<details>
<summary><b>Qualcosa non funziona</b></summary>

Apri una [segnalazione](https://github.com/haven80/ping-whatsapp/issues) allegando, se c'è, il file `%APPDATA%\Ping\crash.log`. Prima di pubblicarlo, controlla che non contenga informazioni personali.
</details>

## Compilare dai sorgenti

Ping è scritto in **Go**. Per Windows non serve cgo: si compila da qualsiasi sistema.

```bash
git clone https://github.com/haven80/ping-whatsapp.git
cd ping-whatsapp
go run github.com/tc-hib/go-winres@latest make --arch amd64      # icona e informazioni sul file
GOOS=windows GOARCH=amd64 go build -trimpath -ldflags "-s -w -H windowsgui" -o Ping.exe .
```

Per Linux servono gcc e le librerie di sviluppo di Wayland, X11 ed EGL. Su Fedora:

```bash
sudo dnf install gcc pkg-config wayland-devel libX11-devel libxkbcommon-x11-devel mesa-libGLES-devel mesa-libEGL-devel libXcursor-devel vulkan-headers
go build -trimpath -ldflags "-s -w" -o ping-whatsapp .
```

Su Bazzite conviene compilare dentro un contenitore Fedora (`distrobox create -i fedora` e poi `distrobox enter fedora`).

**Con GitHub Actions** ([`.github/workflows/build.yml`](.github/workflows/build.yml)):

1. a ogni push vengono eseguiti controlli e test su Windows e su Linux;
2. se passano, Ping viene compilato per Windows (x64 e ARM64) e per Linux (x86_64);
3. i file si scaricano da *Actions › Artifacts*.

Un tag `v*` (per esempio `git tag v1.0.0 && git push --tags`) pubblica una Release con gli eseguibili già allegati.

<details>
<summary><b>Com'è fatto</b></summary>

| Parte | Tecnologia |
|---|---|
| Protocollo WhatsApp | [whatsmeow](https://github.com/tulir/whatsmeow), lo stesso usato dai bridge mautrix per Matrix |
| Interfaccia | [Gio](https://gioui.org), interfaccia nativa disegnata sulla GPU |
| Archivio locale | SQLite in Go puro ([modernc.org/sqlite](https://gitlab.com/cznic/sqlite)) |
| Video e GIF | Media Foundation su Windows (niente ffmpeg), ffmpeg su Linux |
| Trascrizione | [whisper.cpp](https://github.com/ggml-org/whisper.cpp) 1.9.6, compilato dalla CI e incorporato con `-tags whisper` |
| Audio | [gopus](https://github.com/thesyncim/gopus) per i vocali Opus, [go-mp3](https://github.com/hajimehoshi/go-mp3), uscita con [oto](https://github.com/ebitengine/oto): tutto in Go |
| Sticker WebP | [nativewebp](https://github.com/HugoSmits86/nativewebp) |
| Integrazione con Windows | API Win32: area di notifica, appunti, trascinamento, notifiche |
| Integrazione con Linux | D-Bus: notifiche, area di notifica ([systray](https://github.com/fyne-io/systray)), portale per scegliere i file, tema chiaro/scuro |

</details>

## Sostieni il progetto

Ping è gratuito e open source, e ci lavoro nel mio tempo libero. Se ti è utile e vuoi dire grazie, puoi [offrirmi un caffè con PayPal](https://www.paypal.com/paypalme/MassimilianoCassaro). Non è mai obbligatorio: una stella al repository o una segnalazione di un problema aiutano altrettanto.

<p align="center">
<a href="https://www.paypal.com/paypalme/MassimilianoCassaro"><img src="https://img.shields.io/badge/Offrimi%20un%20caff%C3%A8-PayPal-00457C?logo=paypal&logoColor=white&style=for-the-badge" alt="Offrimi un caffè con PayPal"></a>
</p>

## Crediti e licenze

Ping è software libero, distribuito con licenza **GNU GPL v3** (vedi [LICENSE](LICENSE)). Usa queste librerie, che mantengono le proprie licenze:

| Libreria | Licenza |
|---|---|
| [whatsmeow](https://github.com/tulir/whatsmeow) | Mozilla Public License 2.0 |
| [Gio](https://gioui.org) | MIT / Unlicense |
| [modernc.org/sqlite](https://gitlab.com/cznic/sqlite) | BSD |
| [nativewebp](https://github.com/HugoSmits86/nativewebp), [go-qrcode](https://github.com/skip2/go-qrcode) | MIT |
| [Noto Color Emoji](https://github.com/googlefonts/noto-emoji) | SIL Open Font License (vedi `fonts/`) |
| [Fluent UI System Icons](https://github.com/microsoft/fluentui-system-icons) (icone su Linux) | MIT (vedi `fonts/`) |
| [Fluent Emoji](https://github.com/microsoft/fluentui-emoji) (stile emoji facoltativo) | MIT |
| [Twemoji](https://github.com/jdecked/twemoji) (stile emoji facoltativo), © Twitter e collaboratori | CC-BY 4.0 |
| [systray](https://github.com/fyne-io/systray), [godbus](https://github.com/godbus/dbus) | Apache 2.0 / BSD |
| [gopus](https://github.com/thesyncim/gopus), [go-mp3](https://github.com/hajimehoshi/go-mp3), [oto](https://github.com/ebitengine/oto) | BSD-3 / Apache 2.0 |
| [whisper.cpp](https://github.com/ggml-org/whisper.cpp) (motore di trascrizione) e i modelli [Whisper](https://github.com/openai/whisper) di OpenAI | MIT |

WhatsApp è un marchio di WhatsApp LLC. Ping è un progetto indipendente e non è collegato, approvato o sponsorizzato da WhatsApp o Meta.

<div align="center">
<sub>Fatto da <a href="https://github.com/haven80">HaVeN80</a></sub>
</div>
