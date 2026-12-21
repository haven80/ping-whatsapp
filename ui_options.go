package main

import (
	"bytes"
	"fmt"
	"gioui.org/op/paint"
	"image"
	"image/color"
	"os"
	"runtime"
	"strconv"
	"strings"
	"time"

	"gioui.org/font"
	"gioui.org/io/pointer"
	"gioui.org/layout"
	"gioui.org/op"
	"gioui.org/unit"
	"gioui.org/widget"
	"gioui.org/widget/material"
)

type optionsState struct {
	list       widget.List
	themeAuto  widget.Clickable
	themeLight widget.Clickable
	themeDark  widget.Clickable
	themeBlack widget.Clickable
	langAuto   widget.Clickable
	langIt     widget.Clickable
	langEn     widget.Clickable
	noBand     widget.Clickable
	patDoodle  widget.Clickable
	patDots    widget.Clickable
	patNone    widget.Clickable
	hdrPlain   widget.Clickable
	hdrPhoto   widget.Clickable
	wallBtns   map[string]*widget.Clickable
	photos     widget.Clickable
	sound      widget.Clickable
	notify     widget.Clickable
	logout     widget.Clickable
	chatPhotos widget.Clickable
	keyEditor  widget.Editor
	keyInit    bool
	getKey     widget.Clickable
	back       widget.Clickable
	winSep     widget.Clickable
	winOne     widget.Clickable
	unreadTop  widget.Clickable
	noSearch   widget.Clickable
	noGlass    widget.Clickable
	stOpen     widget.Clickable
	stClear    widget.Clickable
	stArmed    time.Time // primo clic su Svuota: si conferma col secondo
	stAsked    time.Time // ultimo calcolo dello spazio chiesto
	titleBar   [5]widget.Clickable
	trModel    [3]widget.Clickable
	trLang     [3]widget.Clickable
	trDl       widget.Clickable
	trCancel   widget.Clickable
	trDel      widget.Clickable
	trAuto     widget.Clickable
	trHide     widget.Clickable
	colorBtns  map[string]*widget.Clickable
	emojiBtns  map[string]*widget.Clickable
	emojiPrev  map[string]paint.ImageOp
	showDel    widget.Clickable
	updates    widget.Clickable
	chatRight  widget.Clickable
	chatLeft   widget.Clickable
}

// applyTheme sceglie la palette in base all'impostazione e la applica a tutte le finestre.
func (u *UI) applyTheme() {
	u.setMu.Lock()
	setLang(u.settings.Lang)
	black := u.settings.Theme == "black"
	dark := black || u.settings.Theme == "dark" || (u.settings.Theme == "auto" || u.settings.Theme == "") && SystemDarkMode()
	sc := schemeByID(u.settings.Color)
	switch {
	case black:
		u.pal = blackPal(sc.Dark)
	case dark:
		u.pal = sc.Dark
	default:
		u.pal = sc.Light
	}
	u.pal.Flat = u.settings.NoBand
	u.setMu.Unlock()
	var hwnds []uintptr
	var wins []interface{ Invalidate() }
	if u.main != nil {
		hwnds = append(hwnds, u.main.hwnd)
		wins = append(wins, u.main.w)
	}
	u.mu.Lock()
	for _, c := range u.chats {
		hwnds = append(hwnds, c.hwnd)
		wins = append(wins, c.w)
	}
	u.mu.Unlock()
	look := u.titleLook()
	if custom := u.Settings().TitleBar == "custom"; custom != u.decoCustom { // solo se cambia
		u.decoCustom = custom
		deco := u.decoratedOption()
		if u.main != nil {
			u.main.w.Option(deco)
		}
		u.mu.Lock()
		for _, c := range u.chats {
			c.w.Option(deco)
		}
		u.mu.Unlock()
	}
	go func() { // fuori dal disegno: sono chiamate verso altre finestre
		for _, h := range hwnds {
			ApplyTitleBar(h, look)
		}
	}()
	for _, w := range wins {
		w.Invalidate()
	}
}

func applyPalette(th *material.Theme, p Pal) {
	th.Palette.Fg = p.Text
	th.Palette.Bg = p.Bg
	th.Palette.ContrastBg = p.Accent
	th.Palette.ContrastFg = p.AccentTxt
}

func (m *mainWin) optionsView(gtx C) D {
	th, p, u, o := m.th, m.pal, m.u, &m.opt
	setTheme := func(t string) {
		u.setMu.Lock()
		u.settings.Theme = t
		u.setMu.Unlock()
		u.saveSettings()
		u.applyTheme()
	}
	if o.themeAuto.Clicked(gtx) {
		setTheme("auto")
	}
	if o.themeLight.Clicked(gtx) {
		setTheme("light")
	}
	if o.themeDark.Clicked(gtx) {
		setTheme("dark")
	}
	if o.themeBlack.Clicked(gtx) {
		setTheme("black")
	}
	setL := func(l string) {
		u.Update(func(s *Settings) { s.Lang = l })
		u.applyTheme()
		u.invalidateAll()
	}
	if o.langAuto.Clicked(gtx) {
		setL("")
	}
	if o.langIt.Clicked(gtx) {
		setL("it")
	}
	if o.langEn.Clicked(gtx) {
		setL("en")
	}
	if o.noBand.Clicked(gtx) {
		u.Update(func(s *Settings) { s.NoBand = !s.NoBand })
		u.applyTheme()
	}
	setPat := func(k string) {
		u.Update(func(s *Settings) { s.Pattern, s.PlainChat = k, false })
		u.invalidateAll()
	}
	if o.patDoodle.Clicked(gtx) {
		setPat("")
	}
	if o.patDots.Clicked(gtx) {
		setPat("dots")
	}
	if o.patNone.Clicked(gtx) {
		setPat("none")
	}
	if o.hdrPlain.Clicked(gtx) {
		u.Update(func(s *Settings) { s.ChatHeader = "" })
		u.invalidateAll()
	}
	if o.hdrPhoto.Clicked(gtx) {
		u.Update(func(s *Settings) { s.ChatHeader = "photo" })
		u.invalidateAll()
	}
	if o.wallBtns == nil {
		o.wallBtns = map[string]*widget.Clickable{}
		for _, w := range wallpapers {
			o.wallBtns[w.ID] = new(widget.Clickable)
		}
	}
	for id, cl := range o.wallBtns {
		if cl.Clicked(gtx) {
			id := id
			u.Update(func(s *Settings) { s.Wallpaper = id })
			u.invalidateAll()
		}
	}
	if o.photos.Clicked(gtx) {
		u.setMu.Lock()
		u.settings.ShowPhotos = !u.settings.ShowPhotos
		u.setMu.Unlock()
		u.saveSettings()
	}
	if o.sound.Clicked(gtx) {
		u.setMu.Lock()
		u.settings.Sound = !u.settings.Sound
		u.setMu.Unlock()
		u.saveSettings()
		if u.settings.Sound {
			PlayChime()
		}
	}
	if o.chatPhotos.Clicked(gtx) {
		u.setMu.Lock()
		u.settings.ChatPhotos = !u.settings.ChatPhotos
		u.setMu.Unlock()
		u.saveSettings()
		u.invalidateAll()
	}
	if !o.keyInit {
		o.keyEditor.SingleLine = true
		o.keyEditor.SetText(u.settings.KlipyKey)
		o.keyInit = true
	}
	for {
		ev, ok := o.keyEditor.Update(gtx)
		if !ok {
			break
		}
		if _, ok := ev.(widget.ChangeEvent); ok {
			u.setMu.Lock()
			u.settings.KlipyKey = strings.TrimSpace(o.keyEditor.Text())
			u.setMu.Unlock()
			u.saveSettings()
		}
	}
	if o.getKey.Clicked(gtx) {
		go openPath("https://partner.klipy.com")
	}
	if o.winSep.Clicked(gtx) {
		m.setSingle(false)
		gtx.Execute(op.InvalidateCmd{})
	}
	if o.winOne.Clicked(gtx) {
		m.setSingle(true)
		gtx.Execute(op.InvalidateCmd{})
	}
	if o.colorBtns == nil {
		o.colorBtns = map[string]*widget.Clickable{}
		for _, sc := range colorSchemes {
			o.colorBtns[sc.ID] = new(widget.Clickable)
		}
	}
	for id, cl := range o.colorBtns {
		if cl.Clicked(gtx) {
			id := id
			u.Update(func(s *Settings) { s.Color = id })
			u.applyTheme()
			gtx.Execute(op.InvalidateCmd{})
		}
	}
	if o.emojiBtns == nil {
		o.emojiBtns, o.emojiPrev = map[string]*widget.Clickable{}, map[string]paint.ImageOp{}
		for _, s := range emojiSets {
			o.emojiBtns[s.ID] = new(widget.Clickable)
			if img, _, err := image.Decode(bytes.NewReader(s.Preview)); err == nil {
				op := paint.NewImageOp(img)
				op.Filter = paint.FilterLinear
				o.emojiPrev[s.ID] = op
			}
		}
	}
	for id, cl := range o.emojiBtns {
		if cl.Clicked(gtx) {
			id := id
			u.Update(func(s *Settings) { s.EmojiSet = id })
			u.loadEmojiSet(id)
			gtx.Execute(op.InvalidateCmd{})
		}
	}
	if o.showDel.Clicked(gtx) {
		u.Update(func(s *Settings) { s.ShowDeleted = !s.ShowDeleted })
		u.invalidateAll() // le chat aperte si ricaricano
	}
	if o.updates.Clicked(gtx) {
		on := !u.Settings().CheckUpdates
		u.Update(func(s *Settings) { s.CheckUpdates = on })
		if on {
			go u.checkUpdate()
		}
	}
	for i := range o.trModel {
		if o.trModel[i].Clicked(gtx) {
			id := whisperModels[i].ID
			u.Update(func(s *Settings) { s.TrModel = id })
			u.invalidateAll()
		}
	}
	for i, l := range []string{"", "it", "en"} {
		if o.trLang[i].Clicked(gtx) {
			l := l
			u.Update(func(s *Settings) { s.TrLang = l })
		}
	}
	if o.trDl.Clicked(gtx) {
		StartModelDownload(u.Settings().TrModel, nil)
	}
	if o.trCancel.Clicked(gtx) {
		CancelModelDownload()
	}
	if o.trDel.Clicked(gtx) {
		DeleteModel(u.Settings().TrModel)
	}
	if o.trAuto.Clicked(gtx) {
		u.Update(func(s *Settings) { s.TrAuto = !s.TrAuto })
		u.invalidateAll()
	}
	if o.trHide.Clicked(gtx) {
		u.Update(func(s *Settings) { s.TrHide = !s.TrHide })
		u.invalidateAll()
	}
	for i, st := range []string{"", "mica", "acrylic", "color", "custom"} {
		if o.titleBar[i].Clicked(gtx) {
			st := st
			u.Update(func(s *Settings) { s.TitleBar = st })
			u.applyTheme() // riapplica la barra a tutte le finestre aperte
		}
	}
	if o.noGlass.Clicked(gtx) {
		u.Update(func(s *Settings) { s.NoGlass = !s.NoGlass })
		u.invalidateAll()
	}
	if o.noSearch.Clicked(gtx) {
		u.Update(func(s *Settings) { s.NoSearch = !s.NoSearch })
		m.search.SetText("") // nascondendola, la ricerca in corso si annulla
		gtx.Execute(op.InvalidateCmd{})
	}
	if o.unreadTop.Clicked(gtx) {
		u.Update(func(s *Settings) { s.UnreadTop = !s.UnreadTop })
		gtx.Execute(op.InvalidateCmd{})
	}
	if o.chatRight.Clicked(gtx) {
		u.Update(func(s *Settings) { s.ChatLeft = false })
		gtx.Execute(op.InvalidateCmd{})
	}
	if o.chatLeft.Clicked(gtx) {
		u.Update(func(s *Settings) { s.ChatLeft = true })
		gtx.Execute(op.InvalidateCmd{})
	}
	if o.notify.Clicked(gtx) {
		u.setMu.Lock()
		u.settings.Notify = !u.settings.Notify
		u.setMu.Unlock()
		u.saveSettings()
	}
	if o.back.Clicked(gtx) {
		m.showOptions = false
		gtx.Execute(op.InvalidateCmd{}) // ridisegna subito la lista
	}
	confirming := time.Since(m.logoutAsk) < 4*time.Second
	if o.logout.Clicked(gtx) {
		if confirming {
			m.logoutAsk = time.Time{}
			m.showOptions = false
			gtx.Execute(op.InvalidateCmd{})
			u.be.Logout()
		} else {
			m.logoutAsk = time.Now()
			gtx.Execute(op.InvalidateCmd{At: m.logoutAsk.Add(4 * time.Second)})
		}
		confirming = !confirming
	}

	section := func(title string) layout.FlexChild {
		return layout.Rigid(func(gtx C) D {
			return layout.Inset{Left: 18, Right: 18, Top: 18, Bottom: 8}.Layout(gtx, bold(lbl(th, 11.5, p.Accent, title)).Layout)
		})
	}
	set := u.Settings()
	theme := u.settings.Theme
	if theme == "" {
		theme = "auto"
	}
	seg := func(cl *widget.Clickable, label string, active bool) layout.FlexChild {
		return segButton(gtx, th, p, cl, label, active)
	}
	toggleRow := func(cl *widget.Clickable, title, sub string, on bool) layout.FlexChild {
		return m.toggleRowW(gtx, cl, title, sub, on)
	}

	o.list.Axis = layout.Vertical
	children := []layout.FlexChild{
		layout.Rigid(func(gtx C) D {
			return o.back.Layout(gtx, func(gtx C) D {
				pointer.CursorPointer.Add(gtx.Ops)
				return layout.Inset{Left: 14, Right: 14, Top: 12, Bottom: 4}.Layout(gtx, func(gtx C) D {
					return layout.Flex{Alignment: layout.Middle}.Layout(gtx,
						layout.Rigid(icon(th, 12, p.Muted, "").Layout),
						layout.Rigid(layout.Spacer{Width: 8}.Layout),
						layout.Rigid(bold(lbl(th, 16, p.Text, T("Opzioni"))).Layout),
					)
				})
			})
		}),
		section(T("LINGUA")),
		layout.Rigid(func(gtx C) D {
			lg := set.Lang
			return layout.Inset{Left: 18, Right: 18}.Layout(gtx, func(gtx C) D {
				return rounded(gtx, p.Field, 10, 3, 3, func(gtx C) D {
					return layout.Flex{}.Layout(gtx,
						seg(&o.langAuto, T("Automatica"), lg != "it" && lg != "en"),
						seg(&o.langIt, "Italiano", lg == "it"),
						seg(&o.langEn, "English", lg == "en"),
					)
				})
			})
		}),
		section(T("ASPETTO")),
		layout.Rigid(func(gtx C) D {
			return layout.Inset{Left: 18, Right: 18}.Layout(gtx, func(gtx C) D {
				return rounded(gtx, p.Field, 10, 3, 3, func(gtx C) D {
					return layout.Flex{}.Layout(gtx,
						seg(&o.themeAuto, T("Sistema"), theme == "auto"),
						seg(&o.themeLight, T("Chiaro"), theme == "light"),
						seg(&o.themeDark, T("Scuro"), theme == "dark"),
						seg(&o.themeBlack, T("Nero"), theme == "black"),
					)
				})
			})
		}),
		layout.Rigid(layout.Spacer{Height: 12}.Layout),
		layout.Rigid(func(gtx C) D {
			return layout.Inset{Left: 18, Right: 18}.Layout(gtx, func(gtx C) D { return m.colorGrid(gtx) })
		}),
		layout.Rigid(layout.Spacer{Height: 6}.Layout),
		toggleRow(&o.noBand, T("Fascia sfumata in alto"), T("Testata della lista contatti colorata col tema"), !set.NoBand),
		toggleRow(&o.noGlass, T("Testate in vetro"), T("Chat ed elenco scorrono sotto le testate, sfocati come vetro smerigliato"), !set.NoGlass),
		layout.Rigid(func(gtx C) D {
			if !TitleStylesSupported() && os.Getenv("PING_TEST_TITLE") == "" {
				return D{}
			}
			tb := set.TitleBar
			return layout.Inset{Top: 6, Bottom: 6}.Layout(gtx, func(gtx C) D {
				return layout.Flex{Axis: layout.Vertical}.Layout(gtx,
					layout.Rigid(func(gtx C) D {
						return layout.Inset{Left: 18, Right: 18, Bottom: 4}.Layout(gtx, lbl(th, 11.5, p.Muted, T("Barra del titolo (Windows 11)")).Layout)
					}),
					layout.Rigid(func(gtx C) D {
						return layout.Inset{Left: 18, Right: 18}.Layout(gtx, func(gtx C) D {
							return rounded(gtx, p.Field, 10, 3, 3, func(gtx C) D {
								return layout.Flex{}.Layout(gtx,
									seg(&o.titleBar[0], T("Sistema"), tb == ""),
									seg(&o.titleBar[1], "Mica", tb == "mica"),
									seg(&o.titleBar[2], "Acrylic", tb == "acrylic"),
									seg(&o.titleBar[3], T("Tema"), tb == "color"),
									seg(&o.titleBar[4], T("In Ping"), tb == "custom"),
								)
							})
						})
					}),
					layout.Rigid(func(gtx C) D {
						d := map[string]string{
							"":        T("Come le altre finestre di Windows"),
							"mica":    T("Prende le tinte dello sfondo del desktop"),
							"acrylic": T("Vetro smerigliato, lascia intravedere cosa c'è dietro"),
							"color":   T("Dello stesso colore della testata di Ping"),
							"custom":  T("Niente barra: pulsanti della finestra dentro Ping, si trascina dalle testate"),
						}[tb]
						return layout.Inset{Left: 18, Right: 18, Top: 5}.Layout(gtx, lbl(th, 11.5, p.Faint, d).Layout)
					}),
				)
			})
		}),
		section(T("CHAT")),
		layout.Rigid(func(gtx C) D {
			return layout.Inset{Left: 18, Right: 18, Bottom: 4}.Layout(gtx, lbl(th, 11.5, p.Muted, T("Sfondo")).Layout)
		}),
		layout.Rigid(func(gtx C) D {
			return layout.Inset{Left: 18, Right: 18}.Layout(gtx, func(gtx C) D { return m.wallGrid(gtx) })
		}),
		layout.Rigid(layout.Spacer{Height: 10}.Layout),
		layout.Rigid(func(gtx C) D {
			return layout.Inset{Left: 18, Right: 18, Bottom: 4}.Layout(gtx, lbl(th, 11.5, p.Muted, T("Disegno sullo sfondo")).Layout)
		}),
		layout.Rigid(func(gtx C) D {
			pk := patternKind(set)
			return layout.Inset{Left: 18, Right: 18}.Layout(gtx, func(gtx C) D {
				return rounded(gtx, p.Field, 10, 3, 3, func(gtx C) D {
					return layout.Flex{}.Layout(gtx,
						seg(&o.patDoodle, T("Disegnini"), pk == ""),
						seg(&o.patDots, T("Puntini"), pk == "dots"),
						seg(&o.patNone, T("Nessuno"), pk == "none"),
					)
				})
			})
		}),
		layout.Rigid(layout.Spacer{Height: 10}.Layout),
		layout.Rigid(func(gtx C) D {
			return layout.Inset{Left: 18, Right: 18, Bottom: 4}.Layout(gtx, lbl(th, 11.5, p.Muted, T("Testata della chat")).Layout)
		}),
		layout.Rigid(func(gtx C) D {
			return layout.Inset{Left: 18, Right: 18}.Layout(gtx, func(gtx C) D {
				return rounded(gtx, p.Field, 10, 3, 3, func(gtx C) D {
					return layout.Flex{}.Layout(gtx,
						seg(&o.hdrPlain, T("Semplice"), set.ChatHeader != "photo"),
						seg(&o.hdrPhoto, T("Con la foto"), set.ChatHeader == "photo"),
					)
				})
			})
		}),
		section(T("EMOJI")),
		layout.Rigid(func(gtx C) D {
			return layout.Inset{Left: 12, Right: 12}.Layout(gtx, func(gtx C) D { return m.emojiChooser(gtx) })
		}),
		section(T("FINESTRE")),
		layout.Rigid(func(gtx C) D {
			return layout.Inset{Left: 18, Right: 18}.Layout(gtx, func(gtx C) D {
				return rounded(gtx, p.Field, 10, 3, 3, func(gtx C) D {
					return layout.Flex{}.Layout(gtx,
						seg(&o.winSep, T("Separate"), !m.single),
						seg(&o.winOne, T("Unica"), m.single),
					)
				})
			})
		}),
		layout.Rigid(func(gtx C) D {
			t := T("Ogni chat si apre nella sua finestra, come su MSN")
			if m.single {
				t = T("Elenco e chat affiancati in una sola finestra")
			}
			return layout.Inset{Left: 20, Right: 18, Top: 6}.Layout(gtx, lbl(th, 11.5, p.Faint, t).Layout)
		}),
		layout.Rigid(func(gtx C) D {
			if !m.single {
				return D{}
			}
			left := u.Settings().ChatLeft
			return layout.Inset{Left: 18, Right: 18, Top: 10}.Layout(gtx, func(gtx C) D {
				return rounded(gtx, p.Field, 10, 3, 3, func(gtx C) D {
					return layout.Flex{}.Layout(gtx,
						seg(&o.chatLeft, T("Chat a sinistra"), left),
						seg(&o.chatRight, T("Chat a destra"), !left),
					)
				})
			})
		}),
		section(T("FOTO")),
		toggleRow(&o.photos, T("Foto profilo nella lista"), T("Spento: elenco compatto stile ICQ"), u.settings.ShowPhotos),
		toggleRow(&o.chatPhotos, T("Foto accanto ai messaggi"), T("Mostra chi scrive, come su MSN"), u.settings.ChatPhotos),
		section(T("ELENCO DELLE CHAT")),
		toggleRow(&o.noSearch, T("Barra di ricerca"), T("Per cercare chat e contatti per nome"), !u.Settings().NoSearch),
		toggleRow(&o.unreadTop, T("Chat non lette in alto"), T("Subito sotto quelle fissate"), u.Settings().UnreadTop),
		layout.Rigid(func(gtx C) D {
			return layout.Inset{Left: 18, Right: 18, Top: 2}.Layout(gtx,
				lbl(th, 11.5, p.Faint, T("Per fissare una chat in alto: tasto destro sulla chat › Fissa in alto (al massimo 3, come su WhatsApp).")).Layout)
		}),
		section(T("MESSAGGI")),
		toggleRow(&o.showDel, T("Mostra i messaggi eliminati"), T("Se qualcuno elimina un messaggio, qui resta visibile con l'etichetta Eliminato"), u.Settings().ShowDeleted),
		section(T("VOCALI")),
		layout.Rigid(func(gtx C) D { return m.transcribeOptions(gtx) }),
		section(T("AVVISI")),
		toggleRow(&o.sound, T("Suono per i nuovi messaggi"), "", u.settings.Sound),
		toggleRow(&o.updates, T("Avvisami delle nuove versioni"), T("Versione installata: ")+Version, u.Settings().CheckUpdates),
		toggleRow(&o.notify, notifyLabel(), T("Quando Ping non è in primo piano"), u.settings.Notify),
		section(T("GIF E STICKER ONLINE")),
		layout.Rigid(func(gtx C) D {
			return layout.Inset{Left: 18, Right: 18}.Layout(gtx, func(gtx C) D {
				return layout.Flex{Axis: layout.Vertical}.Layout(gtx,
					layout.Rigid(lbl(th, 12, p.Muted, T("La ricerca usa KLIPY (gratuito). Crea una chiave e incollala qui.")).Layout),
					layout.Rigid(layout.Spacer{Height: 8}.Layout),
					layout.Rigid(func(gtx C) D {
						return rounded(gtx, p.Field, 8, 10, 8, func(gtx C) D {
							gtx.Constraints.Min.X = gtx.Constraints.Max.X
							e := material.Editor(th, &o.keyEditor, T("Chiave KLIPY"))
							e.TextSize = 12.5
							e.Color = p.Text
							e.HintColor = p.Faint
							return e.Layout(gtx)
						})
					}),
					layout.Rigid(func(gtx C) D {
						return o.getKey.Layout(gtx, func(gtx C) D {
							pointer.CursorPointer.Add(gtx.Ops)
							return layout.Inset{Top: 7, Bottom: 4}.Layout(gtx, lbl(th, 12, p.Accent, T("Ottieni una chiave gratuita › partner.klipy.com")).Layout)
						})
					}),
				)
			})
		}),
		section(T("ARCHIVIO")),
		layout.Rigid(func(gtx C) D { return m.storageOptions(gtx) }),
		section(T("ACCOUNT")),
		layout.Rigid(func(gtx C) D {
			return layout.Inset{Left: 18, Right: 18, Top: 2}.Layout(gtx, func(gtx C) D {
				return o.logout.Layout(gtx, func(gtx C) D {
					pointer.CursorPointer.Add(gtx.Ops)
					label := T("Disconnetti questo PC")
					bg := subtleBg(p)
					c := p.Danger
					if confirming {
						label, bg, c = T("Clicca ancora per confermare"), p.Danger, rgb(0xFFFFFF)
					}
					gtx.Constraints.Min.X = gtx.Constraints.Max.X
					return rounded(gtx, bg, 10, 12, 9, func(gtx C) D {
						l := bold(lbl(th, 13, c, label))
						l.Alignment = 2
						return l.Layout(gtx)
					})
				})
			})
		}),
		layout.Rigid(func(gtx C) D {
			return layout.Inset{Left: 18, Right: 18, Top: 8}.Layout(gtx,
				lbl(th, 11.5, p.Faint, T("Il telefono resta collegato a WhatsApp; questo PC dovrà inquadrare di nuovo il QR.")).Layout)
		}),
		layout.Rigid(func(gtx C) D {
			return layout.Inset{Left: 18, Right: 18, Top: 24, Bottom: 16}.Layout(gtx,
				lbl(th, 11, p.Faint, "Ping "+strings.TrimPrefix(Version, "v")+T(" · di HaVeN80")).Layout)
		}),
	}
	ls := material.List(th, &o.list)
	return ls.Layout(gtx, len(children), func(gtx C, i int) D {
		return layout.Flex{Axis: layout.Vertical}.Layout(gtx, children[i])
	})
}

// switchWidget: interruttore acceso/spento.
func switchWidget(gtx C, p Pal, on bool) D {
	w, h := dp(gtx, 36), dp(gtx, 20)
	r := image.Rectangle{Max: image.Pt(w, h)}
	bg := p.Divider
	if on {
		bg = p.Accent
	}
	fillRRect(gtx, bg, r, h/2)
	k := h - dp(gtx, 6)
	x := dp(gtx, 3)
	if on {
		x = w - k - dp(gtx, 3)
	}
	fillCircle(gtx, rgbWhite(), image.Rect(x, dp(gtx, 3), x+k, dp(gtx, 3)+k))
	return D{Size: r.Max}
}

func rgbWhite() color.NRGBA { return rgb(0xFFFFFF) }

func notifyLabel() string {
	if runtime.GOOS == "windows" {
		return T("Notifiche di Windows")
	}
	return T("Notifiche del sistema")
}

// colorGrid: i temi di colore, 5 per riga, con un'anteprima di sfondo, bolle e colore principale.
func (m *mainWin) colorGrid(gtx C) D {
	th, p, o := m.th, m.pal, &m.opt
	cur := schemeByID(m.u.Settings().Color).ID
	const perRow = 5
	gap := dp(gtx, 8)
	w := (gtx.Constraints.Max.X - gap*(perRow-1)) / perRow
	h := dp(gtx, 42)
	var rows []layout.FlexChild
	for start := 0; start < len(colorSchemes); start += perRow {
		end := min(start+perRow, len(colorSchemes))
		var cells []layout.FlexChild
		for i := start; i < end; i++ {
			sc := colorSchemes[i]
			sp := sc.Light
			if p.Dark {
				sp = sc.Dark
			}
			if i > start {
				cells = append(cells, layout.Rigid(layout.Spacer{Width: unit.Dp(float32(gap) / gtx.Metric.PxPerDp)}.Layout))
			}
			cl, sel := o.colorBtns[sc.ID], sc.ID == cur
			cells = append(cells, layout.Rigid(func(gtx C) D {
				return cl.Layout(gtx, func(gtx C) D {
					pointer.CursorPointer.Add(gtx.Ops)
					gtx.Constraints = layout.Exact(image.Pt(w, gtx.Constraints.Max.Y))
					gtx.Constraints.Min.Y = 0
					return layout.Flex{Axis: layout.Vertical, Alignment: layout.Middle}.Layout(gtx,
						layout.Rigid(func(gtx C) D {
							r := image.Rect(0, 0, w, h)
							rad := dp(gtx, 9)
							if sel {
								fillRRect(gtx, p.Accent, r, rad)
								r = r.Inset(dp(gtx, 2))
								fillRRect(gtx, p.Bg, r, rad-dp(gtx, 1))
								r = r.Inset(dp(gtx, 1))
							} else if cl.Hovered() {
								fillRRect(gtx, p.Faint, r, rad)
								r = r.Inset(dp(gtx, 1))
							} else {
								fillRRect(gtx, p.Divider, r, rad)
								r = r.Inset(dp(gtx, 1))
							}
							fillRRect(gtx, sp.Bg, r, rad-dp(gtx, 2))
							// bolla altrui, bolla mia, puntino del colore principale
							bw, bh := r.Dx()*45/100, dp(gtx, 8)
							fillRRect(gtx, sp.Surface, image.Rect(r.Min.X+dp(gtx, 5), r.Min.Y+dp(gtx, 6), r.Min.X+dp(gtx, 5)+bw, r.Min.Y+dp(gtx, 6)+bh), dp(gtx, 4))
							fillRRect(gtx, sp.Mine, image.Rect(r.Max.X-dp(gtx, 5)-bw, r.Min.Y+dp(gtx, 17), r.Max.X-dp(gtx, 5), r.Min.Y+dp(gtx, 17)+bh), dp(gtx, 4))
							d := dp(gtx, 9)
							fillCircle(gtx, sp.Accent, image.Rect(r.Min.X+dp(gtx, 5), r.Max.Y-dp(gtx, 5)-d, r.Min.X+dp(gtx, 5)+d, r.Max.Y-dp(gtx, 5)))
							return D{Size: image.Pt(w, h)}
						}),
						layout.Rigid(layout.Spacer{Height: 3}.Layout),
						layout.Rigid(func(gtx C) D {
							col := p.Muted
							if sel {
								col = p.Text
							}
							l := one(lbl(th, 10.5, col, T(sc.Name)))
							if sel {
								l.Font.Weight = font.SemiBold
							}
							return l.Layout(gtx)
						}),
					)
				})
			}))
		}
		if start > 0 {
			rows = append(rows, layout.Rigid(layout.Spacer{Height: 8}.Layout))
		}
		rows = append(rows, layout.Rigid(func(gtx C) D { return layout.Flex{}.Layout(gtx, cells...) }))
	}
	return layout.Flex{Axis: layout.Vertical}.Layout(gtx, rows...)
}

// emojiChooser: gli stili delle emoji, con anteprima; quelli non ancora sul PC si scaricano alla scelta.
func (m *mainWin) emojiChooser(gtx C) D {
	th, p, o, u := m.th, m.pal, &m.opt, m.u
	cur := emojiSetByID(u.Settings().EmojiSet).ID
	var rows []layout.FlexChild
	for _, s := range emojiSets {
		s := s
		cl, sel := o.emojiBtns[s.ID], s.ID == cur
		prog, busy, errText := EmojiDownload(s.ID)
		ready := u.EmojiReady(s.ID)
		rows = append(rows, layout.Rigid(func(gtx C) D {
			return cl.Layout(gtx, func(gtx C) D {
				pointer.CursorPointer.Add(gtx.Ops)
				mc := op.Record(gtx.Ops)
				d := layout.Inset{Left: 8, Right: 8, Top: 7, Bottom: 7}.Layout(gtx, func(gtx C) D {
					gtx.Constraints.Min.X = gtx.Constraints.Max.X
					return layout.Flex{Axis: layout.Vertical}.Layout(gtx,
						layout.Rigid(func(gtx C) D {
							return layout.Flex{Alignment: layout.Middle}.Layout(gtx,
								layout.Flexed(1, func(gtx C) D {
									l := one(lbl(th, 13, p.Text, T(s.Name)))
									if sel {
										l.Font.Weight = font.SemiBold
									}
									return l.Layout(gtx)
								}),
								layout.Rigid(func(gtx C) D {
									switch {
									case busy:
										return lbl(th, 11.5, p.Accent, T("Download ")+strconv.Itoa(int(prog*100))+"%").Layout(gtx)
									case sel && ready:
										return icon(th, 12, p.Accent, icCheck).Layout(gtx)
									case !ready:
										mb := float64(s.Size) / 1e6
										return lbl(th, 11, p.Faint, T("da scaricare · ")+strconv.FormatFloat(mb, 'f', 0, 64)+T(" MB")).Layout(gtx)
									}
									return D{}
								}),
							)
						}),
						layout.Rigid(layout.Spacer{Height: 5}.Layout),
						layout.Rigid(func(gtx C) D {
							pv, ok := o.emojiPrev[s.ID]
							if !ok {
								return D{}
							}
							sz := pv.Size()
							h := dp(gtx, 22)
							w := sz.X * h / max(1, sz.Y)
							st := op.Affine(f32Scale(float32(h) / float32(sz.Y))).Push(gtx.Ops)
							pv.Add(gtx.Ops)
							paint.PaintOp{}.Add(gtx.Ops)
							st.Pop()
							return D{Size: image.Pt(w, h)}
						}),
						layout.Rigid(layout.Spacer{Height: 4}.Layout),
						layout.Rigid(func(gtx C) D {
							t := T(s.Desc) + " · " + T(s.Credit)
							col := p.Faint
							if errText != "" {
								t, col = T(errText)+T(" (clicca per riprovare)"), p.Danger
							}
							return lbl(th, 11, col, t).Layout(gtx)
						}),
					)
				})
				call := mc.Stop()
				switch {
				case sel:
					fillRRect(gtx, withAlpha(p.Accent, 0x22), image.Rectangle{Max: d.Size}, dp(gtx, 10))
				case cl.Hovered():
					fillRRect(gtx, p.Hover, image.Rectangle{Max: d.Size}, dp(gtx, 10))
				}
				call.Add(gtx.Ops)
				return d
			})
		}))
	}
	return layout.Flex{Axis: layout.Vertical}.Layout(gtx, rows...)
}

// wallGrid: i campioni degli sfondi delle chat.
func (m *mainWin) wallGrid(gtx C) D {
	th, p, o := m.th, m.pal, &m.opt
	set := m.u.Settings()
	const perRow = 6
	gap := dp(gtx, 7)
	w := (gtx.Constraints.Max.X - gap*(perRow-1)) / perRow
	h := dp(gtx, 34)
	var rows []layout.FlexChild
	for start := 0; start < len(wallpapers); start += perRow {
		end := min(start+perRow, len(wallpapers))
		var cells []layout.FlexChild
		for i := start; i < end; i++ {
			wp := wallpapers[i]
			s2 := set
			s2.Wallpaper = wp.ID
			bg := wallColor(p, s2)
			if i > start {
				cells = append(cells, layout.Rigid(layout.Spacer{Width: unit.Dp(float32(gap) / gtx.Metric.PxPerDp)}.Layout))
			}
			cl, sel := o.wallBtns[wp.ID], wp.ID == set.Wallpaper
			cells = append(cells, layout.Rigid(func(gtx C) D {
				return cl.Layout(gtx, func(gtx C) D {
					pointer.CursorPointer.Add(gtx.Ops)
					return layout.Flex{Axis: layout.Vertical, Alignment: layout.Middle}.Layout(gtx,
						layout.Rigid(func(gtx C) D {
							r := image.Rect(0, 0, w, h)
							rad := dp(gtx, 8)
							switch {
							case sel:
								fillRRect(gtx, p.Accent, r, rad)
								r = r.Inset(dp(gtx, 2))
								fillRRect(gtx, p.Bg, r, rad-dp(gtx, 1))
								r = r.Inset(dp(gtx, 1))
							case cl.Hovered():
								fillRRect(gtx, p.Faint, r, rad)
								r = r.Inset(dp(gtx, 1))
							default:
								fillRRect(gtx, p.Divider, r, rad)
								r = r.Inset(dp(gtx, 1))
							}
							fillRRect(gtx, bg, r, rad-dp(gtx, 2))
							// due bollicine per far capire l'effetto
							bw, bh := r.Dx()*42/100, dp(gtx, 6)
							fillRRect(gtx, p.Surface, image.Rect(r.Min.X+dp(gtx, 4), r.Min.Y+dp(gtx, 6), r.Min.X+dp(gtx, 4)+bw, r.Min.Y+dp(gtx, 6)+bh), dp(gtx, 3))
							fillRRect(gtx, p.Mine, image.Rect(r.Max.X-dp(gtx, 4)-bw, r.Max.Y-dp(gtx, 6)-bh, r.Max.X-dp(gtx, 4), r.Max.Y-dp(gtx, 6)), dp(gtx, 3))
							return D{Size: image.Pt(w, h)}
						}),
						layout.Rigid(layout.Spacer{Height: 3}.Layout),
						layout.Rigid(func(gtx C) D {
							col := p.Muted
							if sel {
								col = p.Text
							}
							gtx.Constraints.Max.X = w + gap
							return one(lbl(th, 10, col, T(wp.Name))).Layout(gtx)
						}),
					)
				})
			}))
		}
		if start > 0 {
			rows = append(rows, layout.Rigid(layout.Spacer{Height: 8}.Layout))
		}
		rows = append(rows, layout.Rigid(func(gtx C) D { return layout.Flex{}.Layout(gtx, cells...) }))
	}
	return layout.Flex{Axis: layout.Vertical}.Layout(gtx, rows...)
}

// transcribeOptions: la parte delle Opzioni sulla trascrizione dei vocali.
func (m *mainWin) transcribeOptions(gtx C) D {
	th, p, o := m.th, m.pal, &m.opt
	set := m.u.Settings()
	pad := layout.Inset{Left: 18, Right: 18}
	note := func(s string) layout.FlexChild {
		return layout.Rigid(func(gtx C) D { return pad.Layout(gtx, lbl(th, 11.5, p.Faint, s).Layout) })
	}
	if !TranscribeAvailable() {
		return layout.Flex{Axis: layout.Vertical}.Layout(gtx,
			note(T("Questa versione di Ping non include il motore di trascrizione.")))
	}
	cur := whisperModelByID(set.TrModel)
	installed := ModelInstalled(cur.ID)
	dlModel, dlDone, dlErr := ModelDownload()
	segRow := func(children ...layout.FlexChild) layout.FlexChild {
		return layout.Rigid(func(gtx C) D {
			return pad.Layout(gtx, func(gtx C) D {
				return rounded(gtx, p.Field, 10, 3, 3, func(gtx C) D { return layout.Flex{}.Layout(gtx, children...) })
			})
		})
	}
	small := func(s string) layout.FlexChild {
		return layout.Rigid(func(gtx C) D {
			return layout.Inset{Left: 18, Right: 18, Bottom: 4}.Layout(gtx, lbl(th, 11.5, p.Muted, s).Layout)
		})
	}
	seg := func(cl *widget.Clickable, label string, active bool) layout.FlexChild {
		return segButton(gtx, th, p, cl, label, active)
	}
	var models []layout.FlexChild
	for i, wm := range whisperModels {
		models = append(models, seg(&o.trModel[i], wm.Name, wm.ID == cur.ID))
	}
	status := func(gtx C) D {
		return pad.Layout(gtx, func(gtx C) D {
			gtx.Constraints.Min.X = gtx.Constraints.Max.X
			switch {
			case dlModel != "":
				dm := whisperModelByID(dlModel)
				frac := float32(dlDone) / float32(dm.Size)
				return layout.Flex{Axis: layout.Vertical}.Layout(gtx,
					layout.Rigid(func(gtx C) D {
						return layout.Flex{Alignment: layout.Middle}.Layout(gtx,
							layout.Flexed(1, lbl(th, 12, p.Text, fmt.Sprintf(T("Download di %s · %d%% di %s"), dm.Name, int(frac*100), mbText(dm.Size))).Layout),
							layout.Rigid(func(gtx C) D { return linkButton(gtx, th, p, &o.trCancel, T("Annulla")) }),
						)
					}),
					layout.Rigid(layout.Spacer{Height: 6}.Layout),
					layout.Rigid(func(gtx C) D { gtx.Constraints.Min.X = gtx.Constraints.Max.X; return progressBar(gtx, p, frac) }),
				)
			case installed:
				return layout.Flex{Alignment: layout.Middle}.Layout(gtx,
					layout.Rigid(icon(th, 11, p.Online, icCheck).Layout),
					layout.Rigid(layout.Spacer{Width: 6}.Layout),
					layout.Flexed(1, lbl(th, 12, p.Text, fmt.Sprintf(T("%s installato sul PC · %s"), cur.Name, mbText(cur.Size))).Layout),
					layout.Rigid(func(gtx C) D { return linkButton(gtx, th, p, &o.trDel, T("Elimina")) }),
				)
			}
			return layout.Flex{Axis: layout.Vertical}.Layout(gtx,
				layout.Rigid(func(gtx C) D {
					return o.trDl.Layout(gtx, func(gtx C) D {
						pointer.CursorPointer.Add(gtx.Ops)
						bg := p.Accent
						if o.trDl.Hovered() {
							bg = mixColor(p.Accent, rgb(0x000000), 0.12)
						}
						gtx.Constraints.Min.X = gtx.Constraints.Max.X
						return rounded(gtx, bg, 10, 12, 8, func(gtx C) D {
							l := bold(lbl(th, 13, p.AccentTxt, fmt.Sprintf(T("Scarica il modello · %s"), mbText(cur.Size))))
							l.Alignment = 2
							return l.Layout(gtx)
						})
					})
				}),
				layout.Rigid(func(gtx C) D {
					if dlErr == "" {
						return D{}
					}
					return layout.Inset{Top: 5}.Layout(gtx, lbl(th, 11.5, p.Danger, T(dlErr)).Layout)
				}),
			)
		})
	}
	return layout.Flex{Axis: layout.Vertical}.Layout(gtx,
		note(T("Trascrive i vocali con Whisper, sul tuo PC: l'audio non esce dal computer. Il modello di riconoscimento si scarica solo se lo chiedi.")),
		layout.Rigid(layout.Spacer{Height: 10}.Layout),
		small(T("Modello")),
		segRow(models...),
		layout.Rigid(func(gtx C) D {
			return layout.Inset{Left: 18, Right: 18, Top: 5}.Layout(gtx,
				lbl(th, 11.5, p.Faint, T(cur.Desc)+" · "+mbText(cur.Size)).Layout)
		}),
		layout.Rigid(layout.Spacer{Height: 10}.Layout),
		layout.Rigid(status),
		layout.Rigid(layout.Spacer{Height: 12}.Layout),
		small(T("Lingua dei vocali")),
		segRow(
			seg(&o.trLang[0], T("Automatica"), set.TrLang != "it" && set.TrLang != "en"),
			seg(&o.trLang[1], "Italiano", set.TrLang == "it"),
			seg(&o.trLang[2], "English", set.TrLang == "en"),
		),
		layout.Rigid(layout.Spacer{Height: 4}.Layout),
		m.toggleRowW(gtx, &o.trAuto, T("Trascrivi in automatico"), T("I vocali si trascrivono da soli quando apri la chat"), set.TrAuto),
		m.toggleRowW(gtx, &o.trHide, T("Pulsante Trascrivi sui vocali"), T("Spento, i vocali restano senza pulsante"), !set.TrHide),
	)
}

// segButton: una voce di un selettore a segmenti.
func segButton(gtx C, th *material.Theme, p Pal, cl *widget.Clickable, label string, active bool) layout.FlexChild {
	return layout.Flexed(1, func(gtx C) D {
		return cl.Layout(gtx, func(gtx C) D {
			pointer.CursorPointer.Add(gtx.Ops)
			gtx.Constraints.Min.X = gtx.Constraints.Max.X
			mc := op.Record(gtx.Ops)
			c := p.Muted
			if active {
				c = p.AccentTxt
			}
			l := lbl(th, 12.5, c, label)
			l.Alignment = 2
			if active {
				l.Font.Weight = font.SemiBold
			}
			d := layout.Inset{Top: 7, Bottom: 8}.Layout(gtx, l.Layout)
			call := mc.Stop()
			if active {
				fillRRect(gtx, p.Accent, image.Rectangle{Max: d.Size}, dp(gtx, 8))
			} else if cl.Hovered() {
				fillRRect(gtx, p.Hover, image.Rectangle{Max: d.Size}, dp(gtx, 8))
			}
			call.Add(gtx.Ops)
			return d
		})
	})
}

// toggleRowW: riga con titolo, spiegazione e interruttore.
func (m *mainWin) toggleRowW(gtx C, cl *widget.Clickable, title, sub string, on bool) layout.FlexChild {
	th, p := m.th, m.pal
	return layout.Rigid(func(gtx C) D {
		return cl.Layout(gtx, func(gtx C) D {
			pointer.CursorPointer.Add(gtx.Ops)
			mc := op.Record(gtx.Ops)
			d := layout.Inset{Left: 18, Right: 18, Top: 9, Bottom: 9}.Layout(gtx, func(gtx C) D {
				return layout.Flex{Alignment: layout.Middle}.Layout(gtx,
					layout.Flexed(1, func(gtx C) D {
						return layout.Flex{Axis: layout.Vertical}.Layout(gtx,
							layout.Rigid(lbl(th, 13.5, p.Text, title).Layout),
							layout.Rigid(func(gtx C) D {
								if sub == "" {
									return D{}
								}
								return lbl(th, 11.5, p.Muted, sub).Layout(gtx)
							}),
						)
					}),
					layout.Rigid(func(gtx C) D { return switchWidget(gtx, p, on) }),
				)
			})
			call := mc.Stop()
			if cl.Hovered() {
				fillRect(gtx, p.Hover, image.Rectangle{Max: d.Size})
			}
			call.Add(gtx.Ops)
			return d
		})
	})
}

// titleLook: la barra del titolo che corrisponde a tema e opzioni attuali.
func (u *UI) titleLook() TitleLook {
	p := u.Pal()
	t := TitleLook{Dark: p.Dark, Style: u.Settings().TitleBar}
	if t.Style == "color" {
		top, _ := bandColors(p) // lo stesso colore della cima della testata di Ping
		t.Caption = uint32(top.R)<<16 | uint32(top.G)<<8 | uint32(top.B)
		tx := p.Text
		t.Text = uint32(tx.R)<<16 | uint32(tx.G)<<8 | uint32(tx.B)
	}
	return t
}

// storageOptions: spazio occupato, cartella degli allegati e pulizia.
func (m *mainWin) storageOptions(gtx C) D {
	th, p, o, be := m.th, m.pal, &m.opt, m.u.be
	if o.stOpen.Clicked(gtx) {
		go openPath(be.MediaDir())
	}
	armed := time.Since(o.stArmed) < 5*time.Second
	if o.stClear.Clicked(gtx) {
		if armed {
			o.stArmed = time.Time{}
			be.ClearMedia(func() { m.w.Invalidate() })
		} else {
			o.stArmed = time.Now()
			armed = true
		}
	}
	if armed {
		gtx.Execute(op.InvalidateCmd{At: o.stArmed.Add(5 * time.Second)})
	}
	refresh := time.Since(o.stAsked) > 20*time.Second
	if refresh {
		o.stAsked = time.Now()
	}
	info, busy := be.Storage(refresh, func() { m.w.Invalidate() })
	size := func(n int64) string {
		if !info.Ready {
			return "…"
		}
		if s := humanSize(uint64(n)); s != "" {
			return s
		}
		return "0 MB"
	}
	pad := layout.Inset{Left: 18, Right: 18}
	row := func(label string, n int64) layout.FlexChild {
		return layout.Rigid(func(gtx C) D {
			return layout.Inset{Left: 18, Right: 18, Top: 3, Bottom: 3}.Layout(gtx, func(gtx C) D {
				gtx.Constraints.Min.X = gtx.Constraints.Max.X
				return layout.Flex{Alignment: layout.Middle}.Layout(gtx,
					layout.Flexed(1, one(lbl(th, 12.5, p.Text, label)).Layout),
					layout.Rigid(layout.Spacer{Width: 10}.Layout),
					layout.Rigid(lbl(th, 12.5, p.Muted, size(n)).Layout),
				)
			})
		})
	}
	btn := func(cl *widget.Clickable, glyph, label string, bg, fg color.NRGBA) layout.FlexChild {
		return layout.Flexed(1, func(gtx C) D {
			return cl.Layout(gtx, func(gtx C) D {
				pointer.CursorPointer.Add(gtx.Ops)
				if cl.Hovered() {
					bg = mixColor(bg, p.Text, 0.06)
				}
				gtx.Constraints.Min.X = gtx.Constraints.Max.X
				return rounded(gtx, bg, 10, 10, 8, func(gtx C) D {
					return layout.Center.Layout(gtx, func(gtx C) D {
						return layout.Flex{Alignment: layout.Middle}.Layout(gtx,
							layout.Rigid(icon(th, 11, fg, glyph).Layout),
							layout.Rigid(layout.Spacer{Width: 6}.Layout),
							layout.Rigid(one(bold(lbl(th, 12, fg, label))).Layout),
						)
					})
				})
			})
		})
	}
	clearLabel, clearBg, clearFg := T("Svuota allegati"), p.Field, p.Danger
	if armed {
		clearLabel, clearBg, clearFg = T("Conferma")+" · "+size(info.Media), p.Danger, rgb(0xFFFFFF)
	}
	if busy && info.Ready {
		clearLabel = T("Calcolo…")
	}
	children := []layout.FlexChild{
		layout.Rigid(func(gtx C) D {
			return layout.Inset{Left: 18, Right: 18, Bottom: 6}.Layout(gtx,
				lbl(th, 11.5, p.Faint, T("Quello che Ping tiene sul tuo PC, nella cartella dei dati.")).Layout)
		}),
		row(T("Allegati: foto, video, vocali, file"), info.Media),
		row(T("Foto profilo"), info.Avatars),
		row(T("Messaggi"), info.Messages),
	}
	if info.Whisper > 0 {
		children = append(children, row(T("Trascrizione dei vocali"), info.Whisper))
	}
	children = append(children,
		layout.Rigid(layout.Spacer{Height: 10}.Layout),
		layout.Rigid(func(gtx C) D {
			return pad.Layout(gtx, func(gtx C) D {
				return layout.Flex{}.Layout(gtx,
					btn(&o.stOpen, "\uE838", T("Apri la cartella"), p.Field, p.Text),
					layout.Rigid(layout.Spacer{Width: 8}.Layout),
					btn(&o.stClear, "\uE74D", clearLabel, clearBg, clearFg),
				)
			})
		}),
		layout.Rigid(func(gtx C) D {
			return layout.Inset{Left: 18, Right: 18, Top: 6}.Layout(gtx,
				lbl(th, 11, p.Faint, T("Gli allegati si riscaricano da WhatsApp quando li riapri; quelli molto vecchi potrebbero non essere più disponibili.")).Layout)
		}),
	)
	return layout.Flex{Axis: layout.Vertical}.Layout(gtx, children...)
}
