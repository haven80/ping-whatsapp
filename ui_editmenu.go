package main

import (
	"image"
	"image/color"
	"io"
	"strings"

	"gioui.org/io/clipboard"
	"gioui.org/io/event"
	"gioui.org/io/key"
	"gioui.org/io/pointer"
	"gioui.org/layout"
	"gioui.org/op"
	"gioui.org/op/clip"
	"gioui.org/widget"
	"gioui.org/widget/material"
)

// editMenu: il menu del tasto destro sui campi di testo (Taglia, Copia, Incolla, Seleziona tutto).
type editMenu struct {
	shown                bool
	at                   image.Point // dove è stato fatto clic, rispetto al campo
	cut, cpy, paste, all widget.Clickable
	area, outside        int  // solo per avere indirizzi da usare come destinatari degli eventi
	below                bool // apre il menu sotto il punto cliccato (campi in cima alla finestra)
	withSpoiler          bool // aggiunge la voce Spoiler (campo dei messaggi)
	spoiler              widget.Clickable
}

// wrapSpoiler mette il testo selezionato tra ||…|| (spoiler, come su WhatsApp).
// Senza selezione inserisce ||…|| e lascia il cursore in mezzo, pronto per scrivere.
func wrapSpoiler(ed *widget.Editor) {
	sel := ed.SelectedText()
	if strings.TrimSpace(sel) != "" {
		start, end := ed.Selection()
		ed.Insert("||" + sel + "||")
		s := min(start, end) + 2
		ed.SetCaret(s+len([]rune(sel)), s) // il testo resta selezionato, ora dentro i segni
		return
	}
	ed.Insert("||||")
	c, _ := ed.Selection()
	ed.SetCaret(c-2, c-2)
}

// layoutEditMenu disegna il campo w e, sopra, il menu quando è aperto. onPaste, se c'è,
// sostituisce l'incolla normale (nelle chat incolla anche immagini e file).
func layoutEditMenu(gtx C, th *material.Theme, p Pal, m *editMenu, ed *widget.Editor, onPaste func(gtx C), w layout.Widget) D {
	// clic destro sul campo: apre il menu dove si è cliccato
	for {
		ev, ok := gtx.Event(pointer.Filter{Target: &m.area, Kinds: pointer.Press})
		if !ok {
			break
		}
		if pe, ok := ev.(pointer.Event); ok {
			if pe.Buttons.Contain(pointer.ButtonSecondary) {
				m.shown, m.at = true, pe.Position.Round()
				gtx.Execute(key.FocusCmd{Tag: ed})
				gtx.Execute(op.InvalidateCmd{})
			} else if m.shown {
				m.shown = false
			}
		}
	}
	// clic fuori dal menu: si chiude
	for {
		ev, ok := gtx.Event(pointer.Filter{Target: &m.outside, Kinds: pointer.Press})
		if !ok {
			break
		}
		if _, ok := ev.(pointer.Event); ok {
			m.shown = false
			gtx.Execute(op.InvalidateCmd{})
		}
	}
	sel := ed.SelectedText()
	if m.cut.Clicked(gtx) && sel != "" {
		writeClipboard(gtx, sel)
		ed.Insert("")
		m.shown = false
	}
	if m.cpy.Clicked(gtx) && sel != "" {
		writeClipboard(gtx, sel)
		m.shown = false
	}
	if m.paste.Clicked(gtx) {
		m.shown = false
		if onPaste != nil {
			onPaste(gtx)
		} else {
			gtx.Execute(clipboard.ReadCmd{Tag: ed})
		}
		gtx.Execute(key.FocusCmd{Tag: ed})
	}
	if m.spoiler.Clicked(gtx) {
		wrapSpoiler(ed)
		m.shown = false
		gtx.Execute(key.FocusCmd{Tag: ed})
	}
	if m.all.Clicked(gtx) {
		ed.SetCaret(ed.Len(), 0)
		m.shown = false
		gtx.Execute(key.FocusCmd{Tag: ed})
	}

	d := w(gtx)
	// l'area ascolta solo il clic destro: PassOp lascia arrivare gli altri clic al campo
	st := clip.Rect{Max: d.Size}.Push(gtx.Ops)
	ps := pointer.PassOp{}.Push(gtx.Ops)
	event.Op(gtx.Ops, &m.area)
	ps.Pop()
	st.Pop()
	if !m.shown {
		return d
	}

	// il menu, disegnato sopra a tutto
	mc := op.Record(gtx.Ops)
	g := gtx
	g.Constraints.Min = image.Point{}
	g.Constraints.Max.X = dp(gtx, 200)
	item := func(cl *widget.Clickable, glyph, label, keys string, enabled bool) layout.FlexChild {
		return layout.Rigid(func(gtx C) D {
			return cl.Layout(gtx, func(gtx C) D {
				gtx.Constraints.Min.X = dp(gtx, 168)
				col, kc := p.Text, p.Faint
				if !enabled {
					col, kc = p.Faint, withAlpha(p.Faint, 0x80)
				} else {
					pointer.CursorPointer.Add(gtx.Ops)
				}
				mi := op.Record(gtx.Ops)
				dd := layout.Inset{Left: 10, Right: 12, Top: 7, Bottom: 7}.Layout(gtx, func(gtx C) D {
					return layout.Flex{Alignment: layout.Middle}.Layout(gtx,
						layout.Rigid(func(gtx C) D {
							gtx.Constraints.Min.X = dp(gtx, 22)
							return icon(th, 12, map[bool]color.NRGBA{true: p.Accent, false: p.Faint}[enabled], glyph).Layout(gtx)
						}),
						layout.Rigid(layout.Spacer{Width: 6}.Layout),
						layout.Flexed(1, lbl(th, 13, col, label).Layout),
						layout.Rigid(lbl(th, 11.5, kc, keys).Layout),
					)
				})
				call := mi.Stop()
				if enabled && cl.Hovered() {
					fillRRect(gtx, p.Hover, image.Rectangle{Max: dd.Size}, dp(gtx, 6))
				}
				call.Add(gtx.Ops)
				return dd
			})
		})
	}
	dm := layout.UniformInset(4).Layout(g, func(gtx C) D {
		return layout.Flex{Axis: layout.Vertical}.Layout(gtx,
			item(&m.cut, icCut, T("Taglia"), "Ctrl+X", sel != ""),
			item(&m.cpy, icCopy, T("Copia"), "Ctrl+C", sel != ""),
			item(&m.paste, icPaste, T("Incolla"), "Ctrl+V", true),
			layout.Rigid(func(gtx C) D {
				r := image.Rect(dp(gtx, 8), dp(gtx, 4), gtx.Constraints.Min.X-dp(gtx, 8), dp(gtx, 5))
				fillRect(gtx, p.Divider, r)
				return D{Size: image.Pt(gtx.Constraints.Min.X, dp(gtx, 9))}
			}),
			item(&m.all, icSelectAll, T("Seleziona tutto"), "Ctrl+A", ed.Len() > 0),
			layout.Rigid(func(gtx C) D {
				if !m.withSpoiler {
					return D{}
				}
				return layout.Flex{Axis: layout.Vertical}.Layout(gtx,
					layout.Rigid(func(gtx C) D {
						r := image.Rect(dp(gtx, 8), dp(gtx, 4), gtx.Constraints.Min.X-dp(gtx, 8), dp(gtx, 5))
						fillRect(gtx, p.Divider, r)
						return D{Size: image.Pt(gtx.Constraints.Min.X, dp(gtx, 9))}
					}),
					item(&m.spoiler, "\uED1A", T("Spoiler"), "Ctrl+Shift+S", true),
				)
			}),
		)
	})
	menu := mc.Stop()
	// sopra il punto cliccato (i campi stanno in basso) o sotto per quelli in cima,
	// senza uscire dal campo a destra o a sinistra
	x := min(max(0, m.at.X-dp(gtx, 10)), max(0, d.Size.X-dm.Size.X))
	y := m.at.Y - dm.Size.Y - dp(gtx, 4)
	if m.below {
		y = m.at.Y + dp(gtx, 6)
	}
	mo := op.Record(gtx.Ops)
	big := clip.Rect{Min: image.Pt(-1<<14, -1<<14), Max: image.Pt(1<<14, 1<<14)}.Push(gtx.Ops)
	event.Op(gtx.Ops, &m.outside)
	big.Pop()
	so := op.Offset(image.Pt(x, y)).Push(gtx.Ops)
	r := image.Rectangle{Max: dm.Size}
	fillRRect(gtx, withAlpha(rgb(0x000000), 0x26), r.Add(image.Pt(0, dp(gtx, 3))).Inset(-dp(gtx, 2)), dp(gtx, 12))
	fillRRect(gtx, p.Divider, r.Inset(-dp(gtx, 1)), dp(gtx, 11))
	fillRRect(gtx, p.Surface, r, dp(gtx, 10))
	menu.Add(gtx.Ops)
	so.Pop()
	op.Defer(gtx.Ops, mo.Stop())
	return d
}

func writeClipboard(gtx C, s string) {
	gtx.Execute(clipboard.WriteCmd{Type: "application/text", Data: io.NopCloser(strings.NewReader(s))})
}
