package main

import (
	"image"
	"image/color"
	"image/png"
	"io"
	"math"
	"os"
	"path/filepath"
	"strings"
	"sync"
	"time"
	"wamsn/internal/richtext"

	"gioui.org/app"
	"gioui.org/font"
	"gioui.org/io/clipboard"
	"gioui.org/io/key"
	"gioui.org/io/pointer"
	"gioui.org/layout"
	"gioui.org/op"
	"gioui.org/op/clip"
	"gioui.org/op/paint"
	"gioui.org/unit"
	"gioui.org/widget"
	"gioui.org/widget/material"
)

const (
	icCheck = ""
	icClock = ""
	icError = ""
)

type chatRow struct {
	day   string
	msg   *Message
	first bool // primo di una serie dello stesso mittente
}

type chatWin struct {
	u       *UI
	th      *material.Theme // ogni finestra ha il suo motore del testo: niente blocchi tra finestre
	pal     Pal
	set     Settings // copia delle impostazioni, presa a ogni fotogramma
	jid     string
	w       *app.Window // nil quando la chat è dentro la finestra principale
	hwnd    uintptr
	focused bool
	host    *mainWin                             // finestra unica: la finestra principale che ospita la chat
	rich    map[string]*richtext.InteractiveText // testi con link cliccabili
	lp      linkDraft                            // anteprima del link mentre si scrive

	profiles    []*profileView  // schede aperte (l'ultima è quella visibile)
	wantProfile bool            // chiesta da un'altra finestra (protetta da noticeMu)
	gioPaste    bool            // incollare il testo con il meccanismo di Gio
	showDel     bool            // con che impostazione sono stati caricati i messaggi eliminati
	emojiVer    int             // versione del font emoji usata dal motore del testo
	pollOpen    map[string]bool // sondaggi con l'elenco dei voti aperto
	attachMenu  bool            // menu della graffetta aperto
	attFile     widget.Clickable
	attPoll     widget.Clickable
	pollNew     *pollDraft // sondaggio in preparazione
	rxOpen      string     // messaggio con l'elenco delle reazioni aperto (clic)
	editMenu    editMenu   // tasto destro sul campo di testo
	audioTags   map[string]*rowTagT
	audioW      map[string]int  // larghezza della forma d'onda di ogni vocale (per i salti)
	trAsk       map[string]bool // vocali su cui si è chiesto di trascrivere senza modello

	// testata in vetro: l'elenco scorre sotto e la testata lo mostra sfocato
	revealed   map[string]bool // messaggi con gli spoiler svelati
	rowOps     map[int]*op.Ops // fogli separati per disegnare i messaggi al riparo dagli errori
	ghostOps   map[int]*op.Ops
	mm         *msgMenuState      // menu del messaggio aperto
	curElem    int                // elemento dell\'elenco che si sta disegnando
	info       *msgInfoState      // Info messaggio aperto
	cap        captionBtns        // pulsanti della finestra (barra del titolo integrata)
	capReserve bool               // la testata lascia spazio a destra ai pulsanti
	ghost      bool               // si sta ridisegnando l'elenco per la sfocatura
	inGlass    bool               // la testata si sta disegnando sopra l'elenco
	hdrH       int                // altezza della testata (fotogramma precedente)
	elemH      map[int]int        // altezze degli elementi dell'elenco disegnati in questo fotogramma
	elemCs     layout.Constraints // vincoli degli elementi dell'elenco

	list      widget.List
	editor    widget.Editor
	btnSend   widget.Clickable
	btnDown   widget.Clickable
	btnAttach widget.Clickable
	btnEmoji  widget.Clickable
	media     map[string]*widget.Clickable
	actions   map[string]func()
	sel       map[string]*widget.Selectable
	emoji     emojiPanel

	reply       *Message       // messaggio a cui si sta rispondendo
	editing     *Message       // messaggio che si sta modificando
	deleteFor   string         // id del messaggio con la conferma di cancellazione aperta
	menuFor     string         // id del messaggio con il menu (tasto destro) aperto
	fwd         *forwardPicker // scelta dei destinatari per l'inoltro
	mention     mentionState   // tendina "@" nei gruppi
	copyText    string         // testo da copiare negli appunti al prossimo fotogramma
	rowTags     map[string]*rowTagT
	reactFor    string   // id del messaggio con la barra delle reazioni aperta
	reactPick   *Message // il pannello emoji sceglie una reazione per questo messaggio
	hover       map[string]*widget.Clickable
	btnNoReply  widget.Clickable
	pending     []*pendingAtt // allegati incollati in attesa di invio
	dropMu      sync.Mutex
	dropped     []string // file trascinati, da aggiungere agli allegati
	noticeMu    sync.Mutex
	notice      string
	noticeOK    bool
	noticeUntil time.Time

	ver         uint64
	loaded      bool
	msgs        []Message
	rows        []chatRow
	focusSet    bool
	focusEditor bool
	title       string
}

func newChatWin(u *UI, jid string) *chatWin {
	cw := &chatWin{u: u, jid: jid, w: new(app.Window), th: newTheme()}
	cw.initState()
	cw.list.Axis = layout.Vertical
	cw.list.ScrollToEnd = true
	cw.mention.dismissed = -1
	cw.editor.Submit = true
	c, _ := u.be.ChatByJID(jid)
	cw.title = c.Name
	if cw.title == "" {
		cw.title = jid
	}
	cw.w.Option(app.Title(cw.title), app.Size(unit.Dp(430), unit.Dp(580)), app.MinSize(unit.Dp(320), unit.Dp(360)), u.decoratedOption())
	return cw
}

func (cw *chatWin) run() {
	var ops op.Ops
	for {
		switch e := cw.w.Event().(type) {
		case *app.ClosingEvent:
			cw.u.rememberPlace("chat:"+cw.jid, cw.hwnd) // alla prossima apertura torna qui
		case app.DestroyEvent:
			if e.Err != nil {
				logHandled("chiusura finestra chat", e.Err)
			}
			AudioStopIf(cw.audioTags) // se suonava un vocale di questa chat, si ferma
			cw.u.mu.Lock()
			delete(cw.u.chats, cw.jid)
			cw.u.mu.Unlock()
			cw.u.focusChanged()
			return
		case app.ConfigEvent:
			cw.cap.maximized = e.Config.Mode == app.Maximized
			was := cw.focused
			cw.u.mu.Lock()
			cw.focused = e.Config.Focused
			cw.u.mu.Unlock()
			if cw.focused && !was {
				cw.u.be.MarkRead(cw.jid)
			}
			cw.u.focusChanged()
		case app.FrameEvent:
			gtx := app.NewContext(&ops, e)
			cw.pal, cw.set = cw.u.Pal(), cw.u.Settings()
			applyPalette(cw.th, cw.pal)
			refreshEmoji(cw.th, &cw.emojiVer)
			guardFrame("chat", func() {
				cw.capReserve = cw.u.customTitle()
				cw.layout(gtx)
				if cw.capReserve {
					layoutCaption(gtx, cw.th, cw.pal, cw.w, &cw.cap, gtx.Constraints.Max)
				}
			})
			e.Frame(gtx.Ops)
		default:
			if h, ok := hwndOf(e); ok && h != cw.hwnd {
				cw.hwnd = h
				look := cw.u.titleLook()
				key := "chat:" + cw.jid
				go func() { // fuori dal giro di eventi della finestra, che sta aspettando noi
					WatchPlace(h, func(p WinPlace) { cw.u.storePlace(key, p) })
					EnableFileDrop(h, cw.onDrop)
					ApplyTitleBar(h, look)
					cw.u.restorePlace(key, h)
				}()
			}
		}
	}
}

func (cw *chatWin) reload() {
	v := cw.u.be.ChatVersion(cw.jid)
	if cw.loaded && v == cw.ver && cw.showDel == cw.set.ShowDeleted {
		return
	}
	cw.ver, cw.loaded, cw.showDel = v, true, cw.set.ShowDeleted
	cw.msgs = cw.u.be.db.Messages(cw.jid, 400)
	for i := range cw.msgs {
		if m := &cw.msgs[i]; m.Deleted && !cw.showDel {
			// opzione spenta: come su WhatsApp, del messaggio resta solo l'avviso
			m.Kind, m.Text, m.Thumb, m.Media, m.Deleted = KDeleted, "", nil, nil, false
			m.Extra = MsgExtra{}
		}
	}
	cw.rows = cw.rows[:0]
	lastDay, lastSender := "", ""
	for i := range cw.msgs {
		m := &cw.msgs[i]
		d := dayLabel(m.Time)
		if d != lastDay {
			cw.rows = append(cw.rows, chatRow{day: d})
			lastDay, lastSender = d, ""
		}
		who := m.Sender
		if m.FromMe {
			who = "me"
		}
		cw.rows = append(cw.rows, chatRow{msg: m, first: who != lastSender})
		lastSender = who
	}
	if c, ok := cw.u.be.ChatByJID(cw.jid); ok && c.Name != "" && c.Name != cw.title {
		cw.title = c.Name
		if cw.w != nil {
			cw.w.Option(app.Title(c.Name))
		}
	}
	if cw.focused {
		go cw.u.be.MarkRead(cw.jid)
	}
}

func (cw *chatWin) layout(gtx C) D {
	p := cw.pal
	cw.reload()
	bg := wallColor(p, cw.set)
	fillRect(gtx, bg, image.Rectangle{Max: gtx.Constraints.Max})
	if kind := patternKind(cw.set); kind != "none" {
		fillPattern(gtx, p, bg, kind, image.Rectangle{Max: gtx.Constraints.Max})
	}

	// Azioni dei pulsanti (messaggi, pannello sticker/GIF, menu): vanno lette PRIMA di disegnare
	// qualunque cosa, perché un pulsante consuma i propri clic quando viene disegnato e il
	// pannello (a dimensione fissa) viene disegnato prima dell'elenco dei messaggi.
	for k, cl := range cw.media {
		if cl.Clicked(gtx) {
			if act := cw.actions[k]; act != nil {
				act() // le azioni lente avviano da sole un goroutine
			}
		}
	}

	// file trascinati da Esplora risorse
	cw.dropMu.Lock()
	dropped := cw.dropped
	cw.dropped = nil
	cw.dropMu.Unlock()
	for _, f := range dropped {
		cw.addPending(f)
	}
	if len(dropped) > 0 {
		gtx.Execute(key.FocusCmd{Tag: &cw.editor})
	}

	// Ctrl+V: va letto prima dell'editor, che altrimenti incollerebbe solo testo
	for {
		ev, ok := gtx.Event(key.Filter{Focus: &cw.editor, Name: "V", Required: key.ModShortcut})
		if !ok {
			break
		}
		if ke, ok := ev.(key.Event); ok && ke.State == key.Press {
			cw.paste()
		}
	}
	// Ctrl+Shift+S: spoiler sul testo selezionato
	for {
		ev, ok := gtx.Event(key.Filter{Focus: &cw.editor, Name: "S", Required: key.ModShortcut | key.ModShift})
		if !ok {
			break
		}
		if ke, ok := ev.(key.Event); ok && ke.State == key.Press {
			wrapSpoiler(&cw.editor)
		}
	}
	cw.editMenu.withSpoiler = true
	if cw.gioPaste {
		cw.gioPaste = false
		gtx.Execute(clipboard.ReadCmd{Tag: &cw.editor})
	}
	for i := range cw.pending {
		if cw.pending[i].remove.Clicked(gtx) {
			cw.pending = append(cw.pending[:i], cw.pending[i+1:]...)
			break
		}
	}

	// tendina delle menzioni: frecce/Invio/Tab/Esc prima che li veda il campo di testo
	cw.mentionKeys(gtx)

	// eventi dell'editor
	for {
		ev, ok := cw.editor.Update(gtx)
		if !ok {
			break
		}
		switch ev.(type) {
		case widget.SubmitEvent:
			cw.send()
		case widget.ChangeEvent:
			if cw.editor.Len() > 0 {
				cw.u.be.Typing(cw.jid)
			}
		}
	}
	cw.updateMention()
	if cw.btnSend.Clicked(gtx) {
		cw.send()
		gtx.Execute(key.FocusCmd{Tag: &cw.editor})
	}
	if cw.btnEmoji.Clicked(gtx) {
		cw.toggleEmoji()
		gtx.Execute(key.FocusCmd{Tag: &cw.editor})
	}
	if cw.btnAttach.Clicked(gtx) {
		cw.attachMenu = !cw.attachMenu
		gtx.Execute(op.InvalidateCmd{})
	}
	if cw.attFile.Clicked(gtx) {
		cw.attachMenu = false
		cw.pickAndSend()
	}
	if cw.attPoll.Clicked(gtx) {
		cw.attachMenu = false
		cw.startPoll()
		gtx.Execute(op.InvalidateCmd{})
	}
	if cw.btnNoReply.Clicked(gtx) {
		if cw.editing != nil {
			cw.editing = nil
			cw.editor.SetText("")
		}
		cw.reply = nil
	}
	// Esc: chiude la barra reazioni, il pannello o annulla la risposta
	for {
		ev, ok := gtx.Event(key.Filter{Focus: &cw.editor, Name: key.NameEscape})
		if !ok {
			break
		}
		if ke, ok := ev.(key.Event); ok && ke.State == key.Press {
			switch {
			case cw.editMenu.shown:
				cw.editMenu.shown = false
			case cw.pollNew != nil:
				cw.pollNew = nil
			case cw.attachMenu:
				cw.attachMenu = false
			case len(cw.profiles) > 0:
				cw.closeProfile()
			case cw.fwd != nil:
				cw.fwd = nil
			case cw.info != nil:
				cw.info = nil
			case cw.menuFor != "":
				cw.closeMsgMenu()
			case cw.reactFor != "":
				cw.reactFor = ""
			case cw.deleteFor != "":
				cw.deleteFor = ""
			case cw.editing != nil:
				cw.editing = nil
				cw.editor.SetText("")
			case cw.emoji.open:
				cw.emoji.open, cw.reactPick = false, nil
			case cw.reply != nil:
				cw.reply = nil
			}
		}
	}
	if cw.copyText != "" {
		gtx.Execute(clipboard.WriteCmd{Type: "application/text", Data: io.NopCloser(strings.NewReader(cw.copyText))})
		cw.copyText = ""
		cw.notify(T("Testo copiato"), true)
	}
	if cw.focusEditor {
		gtx.Execute(key.FocusCmd{Tag: &cw.editor})
		cw.focusEditor = false
	}
	if !cw.focusSet {
		gtx.Execute(key.FocusCmd{Tag: &cw.editor})
		cw.focusSet = true
		if cw.isGroup() {
			cw.u.be.GroupMembers(cw.jid) // carica subito i partecipanti, per la tendina "@"
		}
		go cw.u.be.MarkRead(cw.jid)
	}

	cw.noticeMu.Lock()
	want := cw.wantProfile
	cw.wantProfile = false
	cw.noticeMu.Unlock()
	if want {
		cw.showProfile(cw.jid, cw.title)
	}
	if len(cw.profiles) > 0 {
		return cw.profileView(gtx)
	}
	if cw.pollNew != nil {
		return layout.Flex{Axis: layout.Vertical}.Layout(gtx,
			layout.Rigid(cw.header),
			layout.Flexed(1, cw.pollView),
		)
	}
	if cw.fwd != nil {
		return layout.Flex{Axis: layout.Vertical}.Layout(gtx,
			layout.Rigid(cw.header),
			layout.Flexed(1, cw.forwardView),
		)
	}
	if cw.info != nil {
		return layout.Flex{Axis: layout.Vertical}.Layout(gtx,
			layout.Rigid(cw.header),
			layout.Flexed(1, cw.msgInfoView),
		)
	}
	if cw.glassOn() {
		return layout.Flex{Axis: layout.Vertical}.Layout(gtx,
			layout.Flexed(1, cw.glassArea),
			layout.Rigid(cw.emojiPanel),
			layout.Rigid(cw.replyStrip),
			layout.Rigid(cw.pendingStrip),
			layout.Rigid(cw.linkStrip),
			layout.Rigid(cw.attachStrip),
			layout.Rigid(cw.mentionPopup),
			layout.Rigid(cw.composer),
		)
	}
	return layout.Flex{Axis: layout.Vertical}.Layout(gtx,
		layout.Rigid(cw.header),
		layout.Flexed(1, cw.messages),
		layout.Rigid(cw.emojiPanel),
		layout.Rigid(cw.replyStrip),
		layout.Rigid(cw.pendingStrip),
		layout.Rigid(cw.linkStrip),
		layout.Rigid(cw.attachStrip),
		layout.Rigid(cw.mentionPopup),
		layout.Rigid(cw.composer),
	)
}

func (cw *chatWin) send() {
	if cw.editing != nil {
		m := cw.editing
		cw.editing = nil
		t := cw.editor.Text()
		cw.editor.SetText("")
		cw.u.be.EditMessage(m, convertSmileys(t))
		return
	}
	t := cw.editor.Text()
	if strings.TrimSpace(t) == "" && len(cw.pending) == 0 {
		return
	}
	cw.editor.SetText("")
	cw.list.Position.BeforeEnd = false // torna in fondo
	text, reply, pending, jid, be := convertSmileys(t), cw.reply, cw.pending, cw.jid, cw.u.be
	names := cw.mention.names
	withPreview := cw.sendPreview(text)
	cw.reply, cw.pending, cw.mention.names = nil, nil, nil
	if len(pending) == 0 && withPreview != nil {
		safeGo("invio con anteprima", func() { be.SendTextFull(jid, text, names, reply, withPreview()) })
		return
	}
	if len(pending) == 0 {
		if len(names) > 0 {
			be.SendTextMentions(jid, text, names, reply)
		} else {
			be.SendText(jid, text, reply)
		}
		return
	}
	// allegati incollati: il testo diventa la didascalia della prima foto
	safeGo("invio allegati", func() {
		captionUsed := false
		for i, a := range pending {
			r := reply
			if i > 0 {
				r = nil
			}
			switch a.kind {
			case "image":
				caption := ""
				if !captionUsed {
					caption, captionUsed = text, true
				}
				if err := be.SendImage(jid, a.path, caption, r); err != nil {
					cw.showNotice(T("Foto non inviata: ") + T(err.Error()))
				}
			case "gif":
				if err := be.SendGIFFile(jid, a.path, r); err != nil {
					cw.showNotice(T("GIF non inviata: ") + T(err.Error()))
				}
			default:
				be.SendFile(jid, a.path, r)
			}
		}
		if !captionUsed && strings.TrimSpace(text) != "" {
			be.SendText(jid, text, nil)
		}
	})
}

type pendingAtt struct {
	path   string
	name   string
	kind   string // image, gif, file
	op     paint.ImageOp
	size   image.Point
	remove widget.Clickable
}

// paste gestisce Ctrl+V: immagini e file diventano allegati, il testo va nel campo.
func (cw *chatWin) paste() {
	c, err := ReadClipboard(cw.owner())
	if err != nil {
		cw.showNotice(T("Impossibile leggere gli appunti"))
		return
	}
	switch {
	case len(c.Files) > 0:
		for _, f := range c.Files {
			cw.addPending(f)
		}
	case c.Image != nil:
		dir := filepath.Join(cw.u.be.dir, "media")
		os.MkdirAll(dir, 0o755)
		p := filepath.Join(dir, "incollata_"+time.Now().Format("20060102_150405.000")+".png")
		if f, err := os.Create(p); err == nil {
			png.Encode(f, c.Image)
			f.Close()
			cw.addPendingImage(p, c.Image)
		}
	case c.Text != "":
		cw.editor.Insert(strings.ReplaceAll(c.Text, "\r\n", "\n"))
	default:
		cw.gioPaste = true // niente immagini né file: incolla il testo come fa di solito il campo
	}
}

func (cw *chatWin) addPending(path string) {
	if st, err := os.Stat(path); err != nil || st.IsDir() {
		return
	}
	lower := strings.ToLower(path)
	switch {
	case strings.HasSuffix(lower, ".gif"):
		a := &pendingAtt{path: path, name: filepath.Base(path), kind: "gif"}
		if img := loadImage(path); img != nil {
			t := fitThumb(img, 160)
			a.op, a.size = paint.NewImageOp(t), t.Bounds().Size()
		}
		cw.pending = append(cw.pending, a)
	case strings.HasSuffix(lower, ".jpg") || strings.HasSuffix(lower, ".jpeg") || strings.HasSuffix(lower, ".png") ||
		strings.HasSuffix(lower, ".webp") || strings.HasSuffix(lower, ".bmp"):
		if img := loadImage(path); img != nil {
			cw.addPendingImage(path, img)
			return
		}
		fallthrough
	default:
		cw.pending = append(cw.pending, &pendingAtt{path: path, name: filepath.Base(path), kind: "file"})
	}
}

func (cw *chatWin) addPendingImage(path string, img image.Image) {
	t := fitThumb(img, 160)
	a := &pendingAtt{path: path, name: filepath.Base(path), kind: "image", size: t.Bounds().Size()}
	a.op = paint.NewImageOp(t)
	a.op.Filter = paint.FilterLinear
	cw.pending = append(cw.pending, a)
}

// pendingStrip mostra gli allegati incollati in attesa di invio.
func (cw *chatWin) pendingStrip(gtx C) D {
	if len(cw.pending) == 0 {
		return D{}
	}
	th, p := cw.th, cw.pal
	mc := op.Record(gtx.Ops)
	d := layout.Inset{Left: 12, Right: 12, Top: 8, Bottom: 4}.Layout(gtx, func(gtx C) D {
		var items []layout.FlexChild
		for _, a := range cw.pending {
			a := a
			items = append(items, layout.Rigid(func(gtx C) D {
				s := dp(gtx, 64)
				box := image.Pt(s, s)
				r := image.Rectangle{Max: box}
				st := clip.UniformRRect(r, dp(gtx, 8)).Push(gtx.Ops)
				paint.Fill(gtx.Ops, subtleBg(p))
				if a.size.X > 0 {
					drawImage(gtx, a.op, a.size, box)
				} else {
					g := gtx
					g.Constraints = layout.Exact(box)
					layout.Center.Layout(g, func(gtx C) D {
						return layout.Flex{Axis: layout.Vertical, Alignment: layout.Middle}.Layout(gtx,
							layout.Rigid(icon(th, 18, p.Accent, icDoc).Layout),
							layout.Rigid(func(gtx C) D {
								gtx.Constraints.Max.X = s - dp(gtx, 8)
								return one(lbl(th, 9.5, p.Muted, a.name)).Layout(gtx)
							}),
						)
					})
				}
				st.Pop()
				// pulsante per togliere l'allegato
				bs := dp(gtx, 20)
				o := op.Offset(image.Pt(s-bs-dp(gtx, 3), dp(gtx, 3))).Push(gtx.Ops)
				a.remove.Layout(gtx, func(gtx C) D {
					pointer.CursorPointer.Add(gtx.Ops)
					rr := image.Rectangle{Max: image.Pt(bs, bs)}
					fillCircle(gtx, argb(0x000000, 0xA0), rr)
					g := gtx
					g.Constraints = layout.Exact(rr.Max)
					layout.Center.Layout(g, bold(lbl(th, 11, rgb(0xFFFFFF), "✕")).Layout)
					return D{Size: rr.Max}
				})
				o.Pop()
				return layout.Inset{Right: 8}.Layout(gtx, func(gtx C) D { return D{Size: box} })
			}))
		}
		items = append(items, layout.Flexed(1, func(gtx C) D {
			return layout.Inset{Left: 4, Top: 4}.Layout(gtx, lbl(th, 11.5, p.Faint, T("Invio per mandare · il testo diventa la didascalia")).Layout)
		}))
		return layout.Flex{}.Layout(gtx, items...)
	})
	call := mc.Stop()
	fillRect(gtx, p.Surface, image.Rectangle{Max: d.Size})
	fillRect(gtx, p.Divider, image.Rect(0, 0, d.Size.X, 1))
	call.Add(gtx.Ops)
	return d
}

func (cw *chatWin) header(gtx C) D {
	p, be := cw.pal, cw.u.be
	photo := cw.set.ChatHeader == "photo"
	if photo {
		p = photoTextPal(p) // testo bianco sopra la foto sfocata
	}
	c, _ := be.ChatByJID(cw.jid)
	if c.Name == "" {
		c.Name = cw.title
	}
	pres := be.PresenceOf(cw.jid)
	sub, subCol := "", p.Muted
	switch {
	case isTyping(pres):
		sub, subCol = T("sta scrivendo…"), p.Accent
		if c.IsGroup && pres.TypingBy != "" {
			sub = pres.TypingBy + T(" sta scrivendo…")
		}
	case c.IsGroup:
		sub = T("Gruppo")
	default:
		sub = lastSeenText(pres)
		if pres.Online {
			subCol = p.Online
		}
		if sub == "" && strings.HasSuffix(cw.jid, "@s.whatsapp.net") {
			sub = "+" + strings.TrimSuffix(cw.jid, "@s.whatsapp.net")
		}
	}
	m := op.Record(gtx.Ops)
	name := c.Name
	hg := gtx
	if cw.capReserve { // il nome non deve finire sotto i pulsanti della finestra
		hg.Constraints.Max.X = max(0, hg.Constraints.Max.X-captionW(gtx)-dp(gtx, 8))
	}
	if cw.u.customTitle() {
		hg.Constraints.Min.X = 0 // cliccabile solo foto e nome: il resto trascina la finestra
	}
	d := cw.click("hdr", func() { cw.showProfile(cw.jid, name) }).Layout(hg, func(gtx C) D {
		pointer.CursorPointer.Add(gtx.Ops)
		return cw.headerContent(gtx, p, photo, c, pres, sub, subCol)
	})
	call := m.Stop()
	custom := cw.u.customTitle()
	if custom { // il clic apre la scheda solo su foto e nome; il resto trascina la finestra
		d.Size.X = gtx.Constraints.Max.X
	}
	if cw.inGlass { // lo sfondo lo disegna glassArea, sopra la chat sfocata
		cw.glassBg(gtx, d.Size, photo)
		titleArea(gtx, d.Size, custom)
		call.Add(gtx.Ops)
		return d
	}
	if photo {
		photoHeaderBg(gtx, be, cw.jid, d.Size)
	} else {
		headerBg(gtx, cw.pal, d.Size, 0.10)
	}
	titleArea(gtx, d.Size, custom)
	call.Add(gtx.Ops)
	shadowBelow(gtx, cw.pal, d.Size)
	return d
}

func (cw *chatWin) headerContent(gtx C, p Pal, photo bool, c Chat, pres Presence, sub string, subCol color.NRGBA) D {
	th, be := cw.th, cw.u.be
	pad, av := unit.Dp(10), float32(38)
	if photo {
		pad, av = 14, 44 // più alta: la foto si vede meglio
	}
	right := unit.Dp(14)
	custom := cw.u.customTitle()
	if custom {
		right = 4 // l'area cliccabile finisce col nome: il resto della testata trascina
	}
	nameCol := layout.Flexed
	if custom { // larga quanto il nome: il resto della testata trascina la finestra
		nameCol = func(_ float32, w layout.Widget) layout.FlexChild { return layout.Rigid(w) }
	}
	return layout.Inset{Left: 14, Right: right, Top: pad, Bottom: pad}.Layout(gtx, func(gtx C) D {
		if !custom {
			gtx.Constraints.Min.X = gtx.Constraints.Max.X
		}
		return layout.Flex{Alignment: layout.Middle}.Layout(gtx,
			layout.Rigid(func(gtx C) D {
				if photo { // cornice chiara intorno alla foto
					s := dp(gtx, av+4)
					fillRRect(gtx, argb(0xFFFFFF, 0xCC), image.Rectangle{Max: image.Pt(s, s)}, s*30/100)
					defer op.Offset(image.Pt(dp(gtx, 2), dp(gtx, 2))).Push(gtx.Ops).Pop()
					d := avatar(gtx, th, p, be, cw.jid, c.Name, av, c.IsGroup, pres.Online && !c.IsGroup, p.Surface)
					return D{Size: d.Size.Add(image.Pt(dp(gtx, 4), dp(gtx, 4)))}
				}
				return avatar(gtx, th, p, be, cw.jid, c.Name, av, c.IsGroup, pres.Online && !c.IsGroup, p.Surface)
			}),
			layout.Rigid(layout.Spacer{Width: 11}.Layout),
			nameCol(1, func(gtx C) D {
				return layout.Flex{Axis: layout.Vertical}.Layout(gtx,
					layout.Rigid(func(gtx C) D {
						size := float32(14.5)
						if photo {
							size = 16
						}
						return one(bold(lbl(th, size, p.Text, c.Name))).Layout(gtx)
					}),
					layout.Rigid(func(gtx C) D {
						if sub == "" {
							return D{}
						}
						l := one(lbl(th, 11.5, subCol, sub))
						if isTyping(pres) {
							l.Font.Style = font.Italic
						}
						return layout.Inset{Top: 1}.Layout(gtx, l.Layout)
					}),
				)
			}),
		)
	})
}

func (cw *chatWin) messages(gtx C) D {
	th, p := cw.th, cw.pal
	if len(cw.rows) == 0 {
		return layout.Center.Layout(gtx, lbl(th, 12.5, p.Faint, T("Nessun messaggio qui. Scrivi qualcosa!")).Layout)
	}
	ls := material.List(th, &cw.list)
	ls.AnchorStrategy = material.Overlay
	ls.Indicator.Color = argb(0x888888, 0x50)
	pres := cw.u.be.PresenceOf(cw.jid)
	typing := isTyping(pres)
	if cw.btnDown.Clicked(gtx) {
		cw.list.Position.BeforeEnd = false
		cw.list.ScrollToEnd = true
	}
	// con la testata in vetro il primo elemento è uno spazio alto quanto la testata,
	// così all'inizio della chat nessun messaggio resta nascosto sotto
	top := 0
	if cw.glassOn() {
		top = 1
	}
	cw.elemH = map[int]int{}
	if cw.mm != nil {
		cw.mm.seen = false
	}
	d := ls.Layout(gtx, len(cw.rows)+1+top, func(gtx C, i int) D {
		cw.elemCs = gtx.Constraints
		cw.curElem = i
		d := cw.guardedElem(gtx, i-top, typing, pres)
		cw.elemH[i] = d.Size.Y
		return d
	})
	cw.drawMsgMenu(gtx, d.Size)
	if cw.list.Position.BeforeEnd && len(cw.rows) > 0 {
		cw.downButton(gtx, d.Size)
	}
	return d
}

// typingBubble: la bolla con i tre puntini che saltellano mentre l'altro scrive.
func (cw *chatWin) typingBubble(gtx C, pres Presence) D {
	th, p := cw.th, cw.pal
	return layout.Inset{Left: 14, Top: 4, Bottom: 12}.Layout(gtx, func(gtx C) D {
		return layout.Flex{Alignment: layout.Middle}.Layout(gtx,
			layout.Rigid(func(gtx C) D {
				w, h := dp(gtx, 54), dp(gtx, 30)
				rr := clip.RRect{Rect: image.Rect(0, 0, w, h), NW: dp(gtx, 4), NE: h / 2, SE: h / 2, SW: h / 2}
				sh := rr
				sh.Rect = sh.Rect.Add(image.Pt(0, dp(gtx, 1)))
				shA := uint8(0x16)
				if p.Dark {
					shA = 0x50
				}
				paint.FillShape(gtx.Ops, argb(0x000000, shA), sh.Op(gtx.Ops))
				paint.FillShape(gtx.Ops, p.Surface, rr.Op(gtx.Ops))
				t := float64(time.Now().UnixMilli()%1200) / 1200
				for i := 0; i < 3; i++ {
					ph := t - float64(i)*0.18
					ph -= math.Floor(ph)
					lift := 0.0
					if ph < 0.4 {
						lift = math.Sin(ph / 0.4 * math.Pi)
					}
					c := mixColor(p.Faint, p.Accent, float32(lift)*0.8)
					sz := dp(gtx, 7)
					x := dp(gtx, 11) + i*dp(gtx, 12)
					y := (h-sz)/2 - int(lift*float64(dp(gtx, 4))) + dp(gtx, 1)
					fillCircle(gtx, c, image.Rect(x, y, x+sz, y+sz))
				}
				gtx.Execute(op.InvalidateCmd{At: time.Now().Add(50 * time.Millisecond)})
				return D{Size: image.Pt(w, h+dp(gtx, 1))}
			}),
			layout.Rigid(func(gtx C) D {
				if pres.TypingBy == "" {
					return D{}
				}
				l := one(lbl(th, 11, p.Faint, pres.TypingBy))
				l.Font.Style = font.Italic
				return layout.Inset{Left: 8}.Layout(gtx, l.Layout)
			}),
		)
	})
}

// downButton: il pulsante tondo per tornare all'ultimo messaggio quando si è risaliti.
func (cw *chatWin) downButton(gtx C, area image.Point) {
	th, p := cw.th, cw.pal
	sz := dp(gtx, 38)
	pos := image.Pt(area.X-sz-dp(gtx, 16), area.Y-sz-dp(gtx, 14))
	defer op.Offset(pos).Push(gtx.Ops).Pop()
	cw.btnDown.Layout(gtx, func(gtx C) D {
		pointer.CursorPointer.Add(gtx.Ops)
		r := image.Rect(0, 0, sz, sz)
		fillCircle(gtx, argb(0x000000, 0x22), r.Add(image.Pt(0, dp(gtx, 2))))
		bg := p.Surface
		if cw.btnDown.Hovered() {
			bg = mixColor(p.Surface, p.Accent, 0.12)
		}
		fillCircle(gtx, bg, r)
		g := gtx
		g.Constraints = layout.Exact(r.Max)
		layout.Center.Layout(g, func(gtx C) D {
			return layout.Inset{Top: 2}.Layout(gtx, icon(th, 13, p.Accent, icChevron).Layout)
		})
		return D{Size: r.Max}
	})
}

func ticks(gtx C, th *material.Theme, p Pal, st int) D {
	switch st {
	case StPending:
		return icon(th, 9.5, p.Faint, icClock).Layout(gtx)
	case StFailed:
		return icon(th, 10, p.Danger, icError).Layout(gtx)
	case StSent:
		return icon(th, 10, p.Faint, icCheck).Layout(gtx)
	}
	c := p.Faint
	if st == StRead {
		c = p.Read
	}
	// doppia spunta: due segni sovrapposti
	d := icon(th, 10, c, icCheck).Layout(gtx)
	st2 := op.Offset(image.Pt(dp(gtx, 4), 0)).Push(gtx.Ops)
	icon(th, 10, c, icCheck).Layout(gtx)
	st2.Pop()
	d.Size.X += dp(gtx, 4)
	return d
}

func (cw *chatWin) composer(gtx C) D {
	th, p := cw.th, cw.pal
	m := op.Record(gtx.Ops)
	d := layout.Inset{Left: 8, Right: 10, Top: 9, Bottom: 10}.Layout(gtx, func(gtx C) D {
		return layout.Flex{Alignment: layout.End}.Layout(gtx,
			layout.Rigid(func(gtx C) D {
				return layout.Inset{Bottom: 2}.Layout(gtx, func(gtx C) D {
					return iconButton(gtx, th, p, &cw.btnAttach, icAttach, false, p.Muted)
				})
			}),
			layout.Rigid(func(gtx C) D {
				return layout.Inset{Bottom: 2}.Layout(gtx, func(gtx C) D {
					return cw.btnEmoji.Layout(gtx, func(gtx C) D {
						pointer.CursorPointer.Add(gtx.Ops)
						sz := dp(gtx, 32)
						r := image.Rectangle{Max: image.Pt(sz, sz)}
						if cw.btnEmoji.Hovered() || cw.emoji.open {
							fillRRect(gtx, p.Hover, r, dp(gtx, 8))
						}
						g := gtx
						g.Constraints = layout.Exact(r.Max)
						layout.Center.Layout(g, lbl(th, 16, p.Text, "🙂").Layout)
						return D{Size: r.Max}
					})
				})
			}),
			layout.Rigid(layout.Spacer{Width: 4}.Layout),
			layout.Flexed(1, func(gtx C) D {
				paste := func(gtx C) { cw.paste() } // anche immagini e file, come Ctrl+V
				return layoutEditMenu(gtx, th, p, &cw.editMenu, &cw.editor, paste, func(gtx C) D {
					return fieldBox(gtx, p, gtx.Focused(&cw.editor), 12, 12, 9, func(gtx C) D {
						gtx.Constraints.Max.Y = dp(gtx, 120)
						gtx.Constraints.Min.X = gtx.Constraints.Max.X
						e := material.Editor(th, &cw.editor, T("Scrivi un messaggio"))
						e.TextSize = unit.Sp(13.5)
						e.Color = p.Text
						e.HintColor = p.Faint
						e.SelectionColor = selColor(p)
						return e.Layout(gtx)
					})
				})
			}),
			layout.Rigid(layout.Spacer{Width: 8}.Layout),
			layout.Rigid(func(gtx C) D {
				return cw.btnSend.Layout(gtx, func(gtx C) D {
					pointer.CursorPointer.Add(gtx.Ops)
					sz := dp(gtx, 36)
					r := image.Rectangle{Max: image.Pt(sz, sz)}
					col := p.Accent
					if cw.editor.Len() == 0 {
						col = p.Field
					}
					fillCircle(gtx, col, r)
					g := gtx
					g.Constraints = layout.Exact(r.Max)
					tc := p.AccentTxt
					if cw.editor.Len() == 0 {
						tc = p.Faint
					}
					layout.Center.Layout(g, icon(th, 14, tc, icSend).Layout)
					return D{Size: r.Max}
				})
			}),
		)
	})
	call := m.Stop()
	fillRect(gtx, p.Surface, image.Rectangle{Max: d.Size})
	shadowAbove(gtx, p, d.Size)
	call.Add(gtx.Ops)
	return d
}

func (cw *chatWin) showNotice(s string) { cw.notify(s, false) }

// notify mostra un avviso sopra il campo di scrittura (rosso se è un errore, verde se no).
func (cw *chatWin) notify(s string, ok bool) {
	cw.noticeMu.Lock()
	cw.noticeOK = ok
	cw.notice, cw.noticeUntil = s, time.Now().Add(5*time.Second)
	cw.noticeMu.Unlock()
	cw.invalidate()
}

// startReply prepara la risposta a un messaggio.
func (cw *chatWin) startReply(m *Message) {
	c := *m
	cw.reply, cw.editing = &c, nil
	cw.reactFor, cw.deleteFor = "", ""
}

// startEdit mette il testo del messaggio nel campo di scrittura per modificarlo.
func (cw *chatWin) startEdit(m *Message) {
	c := *m
	cw.editing, cw.reply = &c, nil
	cw.reactFor, cw.deleteFor = "", ""
	t := cleanEdited(m.Text)
	cw.editor.SetText(t)
	n := len([]rune(t))
	cw.editor.SetCaret(n, n)
	cw.focusEditor = true
}

// replyStrip: "Rispondi a …" sopra il campo di scrittura (o un avviso temporaneo).
func (cw *chatWin) replyStrip(gtx C) D {
	th, p := cw.th, cw.pal
	cw.noticeMu.Lock()
	notice, until, okNotice := cw.notice, cw.noticeUntil, cw.noticeOK
	cw.noticeMu.Unlock()
	if notice != "" && time.Now().Before(until) {
		gtx.Execute(op.InvalidateCmd{At: until})
		col, glyph := p.Danger, "\uE783"
		if okNotice {
			col, glyph = p.Accent, icCheck
		}
		// avviso a forma di pillola, centrato sopra il campo di scrittura
		return layout.Inset{Top: 6, Bottom: 8}.Layout(gtx, func(gtx C) D {
			gtx.Constraints.Min.X = gtx.Constraints.Max.X
			return layout.Center.Layout(gtx, func(gtx C) D {
				gtx.Constraints.Max.X -= dp(gtx, 24)
				return pill(gtx, p, func(gtx C) D {
					return layout.Inset{Top: 3, Bottom: 3, Left: 2, Right: 2}.Layout(gtx, func(gtx C) D {
						return layout.Flex{Alignment: layout.Middle}.Layout(gtx,
							layout.Rigid(icon(th, 11, col, glyph).Layout),
							layout.Rigid(layout.Spacer{Width: 7}.Layout),
							layout.Rigid(lbl(th, 12, p.Text, notice).Layout),
						)
					})
				})
			})
		})
	}
	r := cw.reply
	editing := cw.editing != nil
	if editing {
		r = cw.editing
	}
	if r == nil {
		return D{}
	}
	who := T("Tu")
	if !r.FromMe {
		who = r.SenderName
		if who == "" {
			c, _ := cw.u.be.ChatByJID(cw.jid)
			who = c.Name
		}
	}
	text := r.Text
	if r.Kind != KText {
		text = previewMsg(r)
	}
	m := op.Record(gtx.Ops)
	d := layout.Inset{Left: 12, Right: 10, Top: 8, Bottom: 2}.Layout(gtx, func(gtx C) D {
		return layout.Flex{Alignment: layout.Middle}.Layout(gtx,
			layout.Flexed(1, func(gtx C) D {
				mc := op.Record(gtx.Ops)
				dd := layout.Inset{Left: 10, Top: 4, Bottom: 4, Right: 6}.Layout(gtx, func(gtx C) D {
					gtx.Constraints.Min.X = gtx.Constraints.Max.X
					return layout.Flex{Axis: layout.Vertical}.Layout(gtx,
						layout.Rigid(func(gtx C) D {
							title := T("Rispondi a ") + who
							if editing {
								title = T("Modifica messaggio · Esc per annullare")
							}
							return one(bold(lbl(th, 11.5, p.Accent, title))).Layout(gtx)
						}),
						layout.Rigid(one(lbl(th, 12, p.Muted, strings.Join(strings.Fields(text), " "))).Layout),
					)
				})
				call := mc.Stop()
				st := clip.UniformRRect(image.Rectangle{Max: dd.Size}, dp(gtx, 6)).Push(gtx.Ops)
				paint.Fill(gtx.Ops, subtleBg(p))
				fillRect(gtx, p.Accent, image.Rect(0, 0, dp(gtx, 3), dd.Size.Y))
				st.Pop()
				call.Add(gtx.Ops)
				return dd
			}),
			layout.Rigid(layout.Spacer{Width: 6}.Layout),
			layout.Rigid(func(gtx C) D { return iconButton(gtx, th, p, &cw.btnNoReply, "\uE711", false, p.Muted) }),
		)
	})
	call := m.Stop()
	fillRect(gtx, p.Surface, image.Rectangle{Max: d.Size})
	fillRect(gtx, p.Divider, image.Rect(0, 0, d.Size.X, 1))
	call.Add(gtx.Ops)
	return d
}

// onDrop riceve i file trascinati (sul thread della finestra): li accoda e chiede un ridisegno.
func (cw *chatWin) onDrop(paths []string) {
	cw.dropMu.Lock()
	cw.dropped = append(cw.dropped, paths...)
	cw.dropMu.Unlock()
	cw.invalidate()
}

// newEmbeddedChat crea una chat da mostrare dentro la finestra principale (modalità finestra unica).
func newEmbeddedChat(u *UI, host *mainWin, jid string) *chatWin {
	cw := &chatWin{u: u, jid: jid, host: host, th: host.th}
	cw.initState()
	cw.list.Axis = layout.Vertical
	cw.list.ScrollToEnd = true
	cw.mention.dismissed = -1
	cw.editor.Submit = true
	c, _ := u.be.ChatByJID(jid)
	cw.title = c.Name
	if cw.title == "" {
		cw.title = jid
	}
	return cw
}

// invalidate chiede di ridisegnare la finestra che mostra la chat.
func (cw *chatWin) invalidate() {
	if cw.host != nil {
		cw.host.w.Invalidate()
	} else if cw.w != nil {
		cw.w.Invalidate()
	}
}

// owner: la finestra di sistema a cui agganciare dialoghi e appunti.
func (cw *chatWin) owner() uintptr {
	if cw.host != nil {
		return cw.host.hwnd
	}
	return cw.hwnd
}

// pickAndSend: scelta di un file da inviare (graffetta › File o foto).
func (cw *chatWin) pickAndSend() {
	owner, jid, reply := cw.owner(), cw.jid, cw.reply
	cw.reply = nil
	go func() {
		path := PickFile(owner, T("Invia un file"),
			T("Foto e documenti|*.jpg;*.jpeg;*.png;*.pdf;*.doc;*.docx;*.xls;*.xlsx;*.ppt;*.pptx;*.zip;*.txt|Tutti i file|*.*"))
		if path == "" {
			return
		}
		lower := strings.ToLower(path)
		switch {
		case strings.HasSuffix(lower, ".gif"):
			if err := cw.u.be.SendGIFFile(jid, path, reply); err != nil {
				cw.showNotice(T("GIF non inviata: ") + T(err.Error()))
			}
		case strings.HasSuffix(lower, ".mp4"):
			cw.u.be.SendGIFFile(jid, path, reply) // breve video: inviato come GIF
		default:
			cw.u.be.SendFile(jid, path, reply)
		}
	}()
}

// listElem: un elemento dell'elenco dei messaggi (-1 = spazio sotto la testata in vetro).
func (cw *chatWin) listElem(gtx C, i int, typing bool, pres Presence) D {
	th, p := cw.th, cw.pal
	if i < 0 {
		return layout.Spacer{Height: unit.Dp(float32(cw.hdrH)/gtx.Metric.PxPerDp + 4)}.Layout(gtx)
	}
	if i == len(cw.rows) {
		if typing {
			return cw.typingBubble(gtx, pres)
		}
		return layout.Spacer{Height: 10}.Layout(gtx)
	}
	r := cw.rows[i]
	if r.day != "" {
		return layout.Inset{Top: 12, Bottom: 6}.Layout(gtx, func(gtx C) D {
			gtx.Constraints.Min.X = gtx.Constraints.Max.X
			return layout.Center.Layout(gtx, func(gtx C) D {
				return pill(gtx, p, lbl(th, 11, p.Muted, r.day).Layout)
			})
		})
	}
	return cw.bubbleRow(gtx, r)
}

// initState prepara gli elenchi della chat. Lo usano sia le finestre separate sia la chat
// dentro la finestra unica: un solo posto, così non se ne dimentica nessuno.
func (cw *chatWin) initState() {
	cw.media = map[string]*widget.Clickable{}
	cw.actions = map[string]func(){}
	cw.sel = map[string]*widget.Selectable{}
	cw.trAsk = map[string]bool{}
	cw.revealed = map[string]bool{}
	cw.hover = map[string]*widget.Clickable{}
	cw.rowTags = map[string]*rowTagT{}
}
