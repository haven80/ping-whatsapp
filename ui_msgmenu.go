package main

// Menu di un messaggio: al passaggio del mouse compare solo un pulsante "⋯" accanto alla bolla
// (mai sopra il testo); cliccandolo, o col tasto destro sul messaggio, si apre un menu con le
// reazioni rapide in cima e le azioni in colonna. Il menu si disegna sopra tutto (anche sopra
// la testata) e si gira verso l'alto se in basso non c'è spazio.

import (
	"image"
	"image/color"
	"strings"

	"gioui.org/io/event"
	"gioui.org/io/pointer"
	"gioui.org/layout"
	"gioui.org/op"
	"gioui.org/op/clip"
)

const icMore = "\uE712"

type msgMenuState struct {
	msg     *Message
	byPtr   bool        // aperto col tasto destro: si apre dove si è cliccato
	pt      image.Point // punto del clic, nelle coordinate della riga
	anchor  image.Point // punto d'aggancio nella riga (aggiornato a ogni fotogramma)
	elem    int         // elemento dell'elenco che contiene il messaggio
	seen    bool        // il messaggio è stato disegnato in questo fotogramma
	catcher int         // destinatario dei clic fuori dal menu
}

// openMsgMenu apre il menu per m (byPtr: col tasto destro, nel punto pt della riga).
func (cw *chatWin) openMsgMenu(m *Message, byPtr bool, pt image.Point) {
	cw.reactFor, cw.deleteFor = "", ""
	if cw.menuFor == m.ID && !byPtr {
		cw.closeMsgMenu()
		return
	}
	cw.menuFor = m.ID
	cw.mm = &msgMenuState{msg: m, byPtr: byPtr, pt: pt}
}

func (cw *chatWin) closeMsgMenu() {
	cw.menuFor, cw.mm = "", nil
}

// moreButton: il pulsante "⋯" accanto alla bolla.
func (cw *chatWin) moreButton(gtx C, m *Message, open bool) D {
	th, p := cw.th, cw.pal
	msg := m
	cl := cw.click("more:"+m.ID, func() { cw.openMsgMenu(msg, false, image.Point{}) })
	return cl.Layout(gtx, func(gtx C) D {
		pointer.CursorPointer.Add(gtx.Ops)
		s := dp(gtx, 26)
		r := image.Rectangle{Max: image.Pt(s, s)}
		a := uint8(0x1C)
		if p.Dark {
			a = 0x60
		}
		fillCircle(gtx, argb(0x000000, a), r.Add(image.Pt(0, dp(gtx, 1))))
		bg := p.Surface
		fg := p.Muted
		if cl.Hovered() || open {
			bg = mixColor(p.Surface, p.Accent, 0.14)
			fg = p.Accent
		}
		fillCircle(gtx, bg, r)
		g := gtx
		g.Constraints = layout.Exact(r.Max)
		layout.Center.Layout(g, icon(th, 12, fg, icMore).Layout)
		return D{Size: r.Max}
	})
}

// drawMsgMenu disegna il menu aperto sopra la chat (area: dimensione dell'elenco dei messaggi).
func (cw *chatWin) drawMsgMenu(gtx C, area image.Point) {
	mm := cw.mm
	if mm == nil {
		return
	}
	// clic fuori dal menu: si chiude
	for {
		ev, ok := gtx.Event(pointer.Filter{Target: &mm.catcher, Kinds: pointer.Press})
		if !ok {
			break
		}
		if _, ok := ev.(pointer.Event); ok {
			cw.closeMsgMenu()
			gtx.Execute(op.InvalidateCmd{})
			return
		}
	}
	if !mm.seen { // il messaggio non si vede più (chat scorsa o cambiata)
		cw.closeMsgMenu()
		return
	}
	// dove sta la riga del messaggio nell'elenco
	y := -cw.list.Position.Offset
	found := false
	for i := cw.list.Position.First; ; i++ {
		h, ok := cw.elemH[i]
		if !ok {
			break
		}
		if i == mm.elem {
			found = true
			break
		}
		y += h
	}
	if !found {
		cw.closeMsgMenu()
		return
	}
	ax, ay := mm.anchor.X, y+mm.anchor.Y

	rec := op.Record(gtx.Ops)
	g := gtx
	g.Constraints = layout.Constraints{Max: area}
	d := cw.msgMenuBody(g, mm.msg)
	body := rec.Stop()

	x := ax
	if mm.msg.FromMe {
		x = ax - d.Size.X // i miei messaggi stanno a destra: il menu si apre verso sinistra
	}
	pad := dp(gtx, 8)
	x = max(pad, min(x, area.X-d.Size.X-pad))
	top := ay + dp(gtx, 4)
	if top+d.Size.Y > area.Y-pad { // in basso non c'è spazio: sopra il punto
		top = ay - d.Size.Y - dp(gtx, 4)
		if !mm.byPtr {
			top -= dp(gtx, 26) // sopra il pulsante, non sopra il punto sotto di esso
		}
	}
	top = max(pad, min(top, area.Y-d.Size.Y-pad))

	m := op.Record(gtx.Ops)
	// cattura dei clic fuori (prima del menu, quindi sotto)
	st := clip.Rect{Min: image.Pt(-4000, -4000), Max: image.Pt(area.X+4000, area.Y+4000)}.Push(gtx.Ops)
	event.Op(gtx.Ops, &mm.catcher)
	st.Pop()
	o := op.Offset(image.Pt(x, top)).Push(gtx.Ops)
	body.Add(gtx.Ops)
	o.Pop()
	op.Defer(gtx.Ops, m.Stop())
}

// msgMenuBody: reazioni rapide e azioni, in una scheda con ombra.
func (cw *chatWin) msgMenuBody(gtx C, m *Message) D {
	th, p := cw.th, cw.pal
	msg := m
	mine := ""
	for _, r := range m.Reactions {
		if r.Sender == "me" {
			mine = r.Emoji
		}
	}
	type item struct {
		key, glyph, label string
		col               color.NRGBA
		action            func()
		sep               bool // linea sopra
	}
	var items []item
	add := func(key, glyph, label string, col color.NRGBA, action func()) {
		items = append(items, item{key: key, glyph: glyph, label: label, col: col, action: action})
	}
	add("mm-reply:", "\uE97A", T("Rispondi"), p.Text, func() { cw.startReply(msg) })
	if cw.u.be.CanForward(m) {
		add("mm-fwd:", icForward, T("Inoltra"), p.Text, func() { cw.startForward(msg) })
	}
	if text := cleanEdited(msg.Text); strings.TrimSpace(text) != "" && m.Kind != KAudio && m.Kind != KSticker {
		add("mm-copy:", icCopy, T("Copia"), p.Text, func() { cw.copyText = text })
	}
	if m.Kind == KAudio {
		if text, st, _ := Transcript(m.Chat, m.ID); st == trDone && text != "…" {
			add("mm-copy:", icCopy, T("Copia la trascrizione"), p.Text, func() { cw.copyText = text })
		}
	}
	if canSave(m) {
		add("mm-save:", "\uE74E", T("Salva con nome…"), p.Text, func() { cw.saveAttachment(msg) })
	}
	if CanEdit(m) {
		add("mm-edit:", "\uE70F", T("Modifica"), p.Text, func() { cw.startEdit(msg) })
	}
	if m.FromMe && !m.Deleted {
		add("mm-info:", icInfo, T("Info messaggio"), p.Text, func() { cw.openMsgInfo(msg) })
	}
	add("mm-del:", "\uE74D", T("Elimina"), p.Danger, func() { cw.deleteFor = msg.ID })
	items[len(items)-1].sep = true

	w := dp(gtx, 232)
	var rows []layout.FlexChild
	// reazioni rapide
	rows = append(rows, layout.Rigid(func(gtx C) D {
		return layout.Inset{Left: 6, Right: 6, Top: 6, Bottom: 4}.Layout(gtx, func(gtx C) D {
			var em []layout.FlexChild
			for _, e := range quickReactions {
				e := e
				cl := cw.click("mm-r:"+m.ID+e, func() {
					cw.closeMsgMenu()
					cw.u.be.React(msg, e)
				})
				sel := e == mine
				em = append(em, layout.Rigid(func(gtx C) D {
					return cl.Layout(gtx, func(gtx C) D {
						pointer.CursorPointer.Add(gtx.Ops)
						s := dp(gtx, 30)
						r := image.Rectangle{Max: image.Pt(s, s)}
						if sel {
							fillCircle(gtx, withAlpha(p.Accent, 0x40), r)
						} else if cl.Hovered() {
							fillCircle(gtx, p.Hover, r)
						}
						g := gtx
						g.Constraints = layout.Exact(r.Max)
						size := float32(18)
						if cl.Hovered() {
							size = 21 // si ingrandisce un po' sotto il mouse
						}
						layout.Center.Layout(g, lbl(th, size, p.Text, e).Layout)
						return D{Size: r.Max}
					})
				}))
			}
			more := cw.click("mm-r+:"+m.ID, func() {
				cw.closeMsgMenu()
				cw.reactPick = msg
				if !cw.emoji.open {
					cw.emoji.open = true
				}
			})
			em = append(em, layout.Rigid(func(gtx C) D {
				return more.Layout(gtx, func(gtx C) D {
					pointer.CursorPointer.Add(gtx.Ops)
					s := dp(gtx, 30)
					r := image.Rectangle{Max: image.Pt(s, s)}
					bg := p.Field
					if more.Hovered() {
						bg = p.Hover
					}
					fillCircle(gtx, bg, r)
					g := gtx
					g.Constraints = layout.Exact(r.Max)
					layout.Center.Layout(g, lbl(th, 16, p.Muted, "+").Layout)
					return D{Size: r.Max}
				})
			}))
			return layout.Flex{Spacing: layout.SpaceBetween}.Layout(gtx, em...)
		})
	}))
	rows = append(rows, layout.Rigid(func(gtx C) D {
		fillRect(gtx, p.Divider, image.Rect(0, 0, gtx.Constraints.Min.X, max(1, dp(gtx, 1)/2)))
		return D{Size: image.Pt(gtx.Constraints.Min.X, max(1, dp(gtx, 1)/2))}
	}))
	for _, it := range items {
		it := it
		cl := cw.click(it.key+m.ID, func() {
			cw.closeMsgMenu()
			it.action()
		})
		if it.sep {
			rows = append(rows, layout.Rigid(func(gtx C) D {
				return layout.Inset{Top: 3, Bottom: 3}.Layout(gtx, func(gtx C) D {
					fillRect(gtx, p.Divider, image.Rect(0, 0, gtx.Constraints.Min.X, max(1, dp(gtx, 1)/2)))
					return D{Size: image.Pt(gtx.Constraints.Min.X, max(1, dp(gtx, 1)/2))}
				})
			}))
		}
		rows = append(rows, layout.Rigid(func(gtx C) D {
			return layout.Inset{Left: 4, Right: 4}.Layout(gtx, func(gtx C) D {
				return cl.Layout(gtx, func(gtx C) D {
					pointer.CursorPointer.Add(gtx.Ops)
					mc := op.Record(gtx.Ops)
					d := layout.Inset{Left: 10, Right: 10, Top: 7, Bottom: 7}.Layout(gtx, func(gtx C) D {
						gtx.Constraints.Min.X = gtx.Constraints.Max.X
						ic := it.col
						if ic == p.Text {
							ic = p.Accent
						}
						return layout.Flex{Alignment: layout.Middle}.Layout(gtx,
							layout.Rigid(func(gtx C) D {
								gtx.Constraints.Min.X = dp(gtx, 18)
								return icon(th, 12, ic, it.glyph).Layout(gtx)
							}),
							layout.Rigid(layout.Spacer{Width: 10}.Layout),
							layout.Flexed(1, one(lbl(th, 13, it.col, it.label)).Layout),
						)
					})
					call := mc.Stop()
					if cl.Hovered() {
						hc := p.Hover
						if it.col == p.Danger {
							hc = withAlpha(p.Danger, 0x1C)
						}
						fillRRect(gtx, hc, image.Rectangle{Max: d.Size}, dp(gtx, 7))
					}
					call.Add(gtx.Ops)
					return d
				})
			})
		}))
	}
	rows = append(rows, layout.Rigid(layout.Spacer{Height: 4}.Layout))

	mc := op.Record(gtx.Ops)
	g := gtx
	g.Constraints = layout.Constraints{Min: image.Pt(w, 0), Max: image.Pt(w, gtx.Constraints.Max.Y)}
	d := layout.Flex{Axis: layout.Vertical}.Layout(g, rows...)
	call := mc.Stop()
	r := image.Rectangle{Max: d.Size}
	rad := dp(gtx, 12)
	// ombra morbida a strati
	for i, a := range []uint8{0x10, 0x0C, 0x08} {
		o := dp(gtx, float32(2+i*3))
		sa := a
		if p.Dark {
			sa = a * 3
		}
		fillRRect(gtx, argb(0x000000, sa), image.Rect(-o/2, o/2, r.Max.X+o/2, r.Max.Y+o), rad+o/2)
	}
	fillRRect(gtx, p.Divider, r.Inset(-1), rad+1)
	fillRRect(gtx, p.Surface, r, rad)
	// sotto le voci: i clic sugli spazi vuoti della scheda non la chiudono e non passano sotto
	st := clip.Rect(r).Push(gtx.Ops)
	event.Op(gtx.Ops, cw.mm)
	st.Pop()
	call.Add(gtx.Ops)
	return d
}
