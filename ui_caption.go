package main

// Barra del titolo integrata: senza la cornice di Windows, Ping disegna i pulsanti
// riduci/ingrandisci/chiudi e rende trascinabili le parti vuote delle testate.
// Il trascinamento è quello vero di Windows (Aero Snap, doppio clic per ingrandire).

import (
	"image"
	"os"

	"gioui.org/app"
	"gioui.org/io/pointer"
	"gioui.org/io/system"
	"gioui.org/layout"
	"gioui.org/op"
	"gioui.org/op/clip"
	"gioui.org/widget"
	"gioui.org/widget/material"
)

// customTitle: barra del titolo integrata in Ping?
func (u *UI) customTitle() bool {
	return u.Settings().TitleBar == "custom" && (TitleStylesSupported() || os.Getenv("PING_TEST_TITLE") != "")
}

// decoratedOption: cornice di sistema sì o no, per le finestre di Ping.
func (u *UI) decoratedOption() app.Option {
	return app.Decorated(!(u.Settings().TitleBar == "custom" && TitleStylesSupported()))
}

// captionW: larghezza dei tre pulsanti, da lasciare libera nelle testate.
func captionW(gtx C) int { return 3 * dp(gtx, 46) }

// titleArea: lo spazio vuoto di una testata. Con la barra integrata trascina la finestra;
// altrimenti ferma i clic, che non devono arrivare a quello che scorre sotto il vetro.
func titleArea(gtx C, size image.Point, drag bool) {
	st := clip.Rect{Max: size}.Push(gtx.Ops)
	if drag {
		system.ActionInputOp(system.ActionMove).Add(gtx.Ops)
	}
	st.Pop()
}

type captionBtns struct {
	min, max, close widget.Clickable
	maximized       bool
}

// layoutCaption disegna i pulsanti della finestra in alto a destra (dimensione della finestra: size).
func layoutCaption(gtx C, th *material.Theme, p Pal, w *app.Window, cb *captionBtns, size image.Point) {
	if cb.min.Clicked(gtx) {
		w.Perform(system.ActionMinimize)
	}
	if cb.max.Clicked(gtx) {
		if cb.maximized {
			w.Perform(system.ActionUnmaximize)
		} else {
			w.Perform(system.ActionMaximize)
		}
	}
	if cb.close.Clicked(gtx) {
		w.Perform(system.ActionClose)
	}
	bw, bh := dp(gtx, 46), dp(gtx, 32)
	defer op.Offset(image.Pt(size.X-3*bw, 0)).Push(gtx.Ops).Pop()
	maxGlyph := "\uE922"
	if cb.maximized {
		maxGlyph = "\uE923"
	}
	btn := func(cl *widget.Clickable, glyph string, danger bool) layout.FlexChild {
		return layout.Rigid(func(gtx C) D {
			return cl.Layout(gtx, func(gtx C) D {
				r := image.Rect(0, 0, bw, bh)
				fg := p.Text
				switch {
				case danger && cl.Pressed():
					fillRect(gtx, rgb(0xC42B1C), r)
					fg = rgb(0xFFFFFF)
				case danger && cl.Hovered():
					fillRect(gtx, rgb(0xC42B1C), r)
					fg = rgb(0xFFFFFF)
				case cl.Pressed():
					fillRect(gtx, withAlpha(p.Text, 0x22), r)
				case cl.Hovered():
					fillRect(gtx, withAlpha(p.Text, 0x14), r)
				}
				g := gtx
				g.Constraints = layout.Exact(r.Max)
				layout.Center.Layout(g, icon(th, 10, fg, glyph).Layout)
				pointer.CursorDefault.Add(gtx.Ops)
				return D{Size: r.Max}
			})
		})
	}
	layout.Flex{}.Layout(gtx,
		btn(&cb.min, "\uE921", false),
		btn(&cb.max, maxGlyph, false),
		btn(&cb.close, "\uE8BB", true),
	)
}
