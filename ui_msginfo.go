package main

import (
	"image"
	"image/color"
	"strconv"
	"strings"
	"time"

	"gioui.org/io/pointer"
	"gioui.org/layout"
	"gioui.org/op"
	"gioui.org/widget"
	"gioui.org/widget/material"
)

// Info messaggio: chi ha letto, riprodotto o ricevuto un messaggio inviato (soprattutto nei gruppi).

type msgInfoState struct {
	msg  *Message
	back widget.Clickable
	list widget.List
}

func (cw *chatWin) openMsgInfo(m *Message) {
	cw.info = &msgInfoState{msg: m}
	cw.info.list.Axis = layout.Vertical
	cw.menuFor = ""
}

// infoTime: "15:04", "ieri 15:04" o "02/01 15:04".
func infoTime(t time.Time) string {
	now := time.Now()
	y1, m1, d1 := t.Date()
	y2, m2, d2 := now.Date()
	switch {
	case y1 == y2 && m1 == m2 && d1 == d2:
		return t.Format("15:04")
	case t.After(now.AddDate(0, 0, -2)) && now.AddDate(0, 0, -1).Day() == d1:
		return T("ieri") + " " + t.Format("15:04")
	case lang() == "en":
		return t.Format("Jan 2 15:04")
	}
	return t.Format("02/01 15:04")
}

func (cw *chatWin) msgInfoView(gtx C) D {
	th, p, be, st := cw.th, cw.pal, cw.u.be, cw.info
	if st.back.Clicked(gtx) {
		cw.info = nil
		gtx.Execute(op.InvalidateCmd{})
		return D{}
	}
	m := st.msg
	info := be.MessageInfo(m.Chat, m.ID, m.Kind == KAudio)
	group := strings.HasSuffix(m.Chat, "@g.us")

	type section struct {
		title, glyph string
		color        color.NRGBA
		rows         []MsgInfoEntry
		times        bool
	}
	var secs []section
	secs = append(secs, section{T("Letto da"), "\uE73E", p.Accent, info.Read, true})
	if m.Kind == KAudio {
		secs = append(secs, section{T("Riprodotto da"), "\uE768", p.Accent, info.Played, true})
	}
	secs = append(secs, section{T("Consegnato a"), "\uE73E", p.Muted, info.Delivered, true})
	if group {
		secs = append(secs, section{T("In attesa"), "\uE823", p.Faint, info.Pending, false})
	}

	// elementi dell'elenco: titolo di sezione e righe
	var items []func(gtx C) D
	for _, s := range secs {
		if len(s.rows) == 0 && s.title != T("Letto da") {
			continue
		}
		s := s
		items = append(items, func(gtx C) D {
			return layout.Inset{Left: 16, Right: 16, Top: 14, Bottom: 6}.Layout(gtx, func(gtx C) D {
				return layout.Flex{Alignment: layout.Middle}.Layout(gtx,
					layout.Rigid(icon(th, 11, s.color, s.glyph).Layout),
					layout.Rigid(layout.Spacer{Width: 7}.Layout),
					layout.Rigid(bold(lbl(th, 11.5, p.Muted, strings.ToUpper(s.title))).Layout),
					layout.Rigid(layout.Spacer{Width: 6}.Layout),
					layout.Rigid(lbl(th, 11.5, p.Faint, strconv.Itoa(len(s.rows))).Layout),
				)
			})
		})
		if len(s.rows) == 0 {
			items = append(items, func(gtx C) D {
				return layout.Inset{Left: 16, Right: 16, Bottom: 4}.Layout(gtx, lbl(th, 12, p.Faint, T("Ancora nessuno")).Layout)
			})
		}
		for _, r := range s.rows {
			r := r
			items = append(items, func(gtx C) D {
				return layout.Inset{Left: 14, Right: 16, Top: 5, Bottom: 5}.Layout(gtx, func(gtx C) D {
					return layout.Flex{Alignment: layout.Middle}.Layout(gtx,
						layout.Rigid(func(gtx C) D {
							return avatar(gtx, th, p, be, r.JID, r.Name, 32, false, false, p.Bg)
						}),
						layout.Rigid(layout.Spacer{Width: 10}.Layout),
						layout.Flexed(1, one(lbl(th, 13.5, p.Text, r.Name)).Layout),
						layout.Rigid(func(gtx C) D {
							if !s.times || r.Time.IsZero() {
								return D{}
							}
							return lbl(th, 11.5, p.Muted, infoTime(r.Time)).Layout(gtx)
						}),
					)
				})
			})
		}
	}
	items = append(items, func(gtx C) D {
		return layout.Inset{Left: 16, Right: 16, Top: 16, Bottom: 16}.Layout(gtx,
			lbl(th, 11, p.Faint, T("Chi ha disattivato le conferme di lettura compare solo tra i consegnati. Ping conosce le conferme arrivate da quando è collegato.")).Layout)
	})

	fillRect(gtx, p.Bg, image.Rectangle{Max: gtx.Constraints.Max})
	return layout.Flex{Axis: layout.Vertical}.Layout(gtx,
		// testata: indietro + titolo
		layout.Rigid(func(gtx C) D {
			mc := op.Record(gtx.Ops)
			d := layout.Inset{Left: 8, Right: 14, Top: 8, Bottom: 8}.Layout(gtx, func(gtx C) D {
				gtx.Constraints.Min.X = gtx.Constraints.Max.X
				return layout.Flex{Alignment: layout.Middle}.Layout(gtx,
					layout.Rigid(func(gtx C) D {
						return st.back.Layout(gtx, func(gtx C) D {
							pointer.CursorPointer.Add(gtx.Ops)
							bg := p.Surface
							if st.back.Hovered() {
								bg = p.Hover
							}
							return rounded(gtx, bg, 8, 8, 6, icon(th, 13, p.Text, "\uE72B").Layout)
						})
					}),
					layout.Rigid(layout.Spacer{Width: 8}.Layout),
					layout.Rigid(bold(lbl(th, 15, p.Text, T("Info messaggio"))).Layout),
				)
			})
			call := mc.Stop()
			headerBg(gtx, p, d.Size, 0.10)
			call.Add(gtx.Ops)
			shadowBelow(gtx, p, d.Size)
			return d
		}),
		// il messaggio, in una bolla come nella chat
		layout.Rigid(func(gtx C) D {
			return layout.Inset{Left: 16, Right: 16, Top: 14, Bottom: 4}.Layout(gtx, func(gtx C) D {
				return layout.E.Layout(gtx, func(gtx C) D {
					gtx.Constraints.Max.X = gtx.Constraints.Max.X * 4 / 5
					return rounded(gtx, p.Mine, 12, 12, 8, func(gtx C) D {
						return layout.Flex{Axis: layout.Vertical, Alignment: layout.End}.Layout(gtx,
							layout.Rigid(lbl(th, 13.5, p.Text, strings.Join(strings.Fields(previewMsg(m)), " ")).Layout),
							layout.Rigid(layout.Spacer{Height: 3}.Layout),
							layout.Rigid(lbl(th, 10.5, p.Muted, infoTime(m.Time)).Layout),
						)
					})
				})
			})
		}),
		layout.Flexed(1, func(gtx C) D {
			ls := material.List(th, &st.list)
			ls.AnchorStrategy = material.Overlay
			return ls.Layout(gtx, len(items), func(gtx C, i int) D { return items[i](gtx) })
		}),
	)
}
