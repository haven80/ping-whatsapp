package main

import (
	"fmt"
	"image"
	"math"
	"time"

	"gioui.org/font"
	"gioui.org/io/pointer"
	"gioui.org/layout"
	"gioui.org/op"
	"gioui.org/widget/material"
)

// mbText: dimensione leggibile ("190 MB", in MB decimali come i browser e Windows).
func mbText(b int64) string {
	return fmt.Sprintf("%d MB", (b+500_000)/1_000_000)
}

// transcriptRow: sotto la forma d'onda di un vocale, il testo trascritto o il pulsante per ottenerlo.
func (cw *chatWin) transcriptRow(gtx C, m *Message) D {
	if !TranscribeAvailable() || m.Deleted {
		return D{}
	}
	th, p, set := cw.th, cw.pal, cw.set
	chat, id, be := m.Chat, m.ID, cw.u.be
	file := func() (string, error) { return be.MediaFile(chat, id) }
	text, state, errText := Transcript(chat, id)
	model := whisperModelByID(set.TrModel)
	installed := ModelInstalled(model.ID)
	dlModel, dlDone, dlErr := ModelDownload()

	if state == trNone && installed && set.TrAuto {
		QueueTranscript(chat, id, file) // trascrizione automatica dei vocali che si vedono
		state = trQueued
	}
	switch state {
	case trDone:
		return cw.transcriptText(gtx, text)
	case trQueued, trRunning:
		label := T("Trascrizione…")
		if el := TranscribeElapsed(chat, id); el >= 2*time.Second {
			label += " " + fmt.Sprint(int(el.Seconds())) + " s" // si vede che sta lavorando
		}
		if state == trQueued {
			label = T("In coda per la trascrizione…")
		}
		return cw.trStatus(gtx, label, true)
	case trFailed:
		retry := cw.click("tr-retry:"+id, func() { QueueTranscript(chat, id, file) })
		return cw.trStatusAction(gtx, T(errText), T("Riprova"), retry)
	}
	if set.TrHide {
		return D{}
	}
	// download del modello in corso (partito da questo vocale o dalle Opzioni)
	if dlModel != "" {
		dm := whisperModelByID(dlModel)
		cancel := cw.click("tr-cancel", CancelModelDownload)
		return cw.trProgress(gtx, dm, dlDone, cancel)
	}
	if cw.trAsk[id] && !installed {
		return cw.trConsent(gtx, m, model, dlErr, file)
	}
	btn := cw.click("tr:"+id, func() {
		if ModelInstalled(model.ID) {
			QueueTranscript(chat, id, file)
		} else {
			cw.trAsk[id] = true
		}
	})
	return layout.Inset{Top: 6}.Layout(gtx, func(gtx C) D {
		return btn.Layout(gtx, func(gtx C) D {
			pointer.CursorPointer.Add(gtx.Ops)
			bg := withAlpha(p.Accent, 0x18)
			if btn.Hovered() {
				bg = withAlpha(p.Accent, 0x2C)
			}
			return rounded(gtx, bg, 9, 9, 4, func(gtx C) D {
				return layout.Flex{Alignment: layout.Middle}.Layout(gtx,
					layout.Rigid(icon(th, 11, p.Accent, icCC).Layout),
					layout.Rigid(layout.Spacer{Width: 5}.Layout),
					layout.Rigid(bold(lbl(th, 11.5, p.Accent, T("Trascrivi"))).Layout),
				)
			})
		})
	})
}

// transcriptText: il testo, con una barretta colorata a sinistra come una citazione.
func (cw *chatWin) transcriptText(gtx C, text string) D {
	th, p := cw.th, cw.pal
	return layout.Inset{Top: 7}.Layout(gtx, func(gtx C) D {
		mc := op.Record(gtx.Ops)
		d := layout.Inset{Left: 10}.Layout(gtx, func(gtx C) D {
			return layout.Flex{Axis: layout.Vertical}.Layout(gtx,
				layout.Rigid(func(gtx C) D {
					return layout.Flex{Alignment: layout.Middle}.Layout(gtx,
						layout.Rigid(icon(th, 9.5, p.Faint, icCC).Layout),
						layout.Rigid(layout.Spacer{Width: 4}.Layout),
						layout.Rigid(lbl(th, 10.5, p.Faint, T("Trascrizione")).Layout),
					)
				}),
				layout.Rigid(layout.Spacer{Height: 2}.Layout),
				layout.Rigid(func(gtx C) D {
					l := lbl(th, 13, p.Text, text)
					l.Font.Style = font.Italic
					return l.Layout(gtx)
				}),
			)
		})
		call := mc.Stop()
		fillRRect(gtx, withAlpha(p.Accent, 0x99), image.Rect(0, dp(gtx, 2), dp(gtx, 3), d.Size.Y-dp(gtx, 2)), dp(gtx, 2))
		call.Add(gtx.Ops)
		return d
	})
}

// trStatus: riga di stato (con i puntini che si muovono, se è in corso).
func (cw *chatWin) trStatus(gtx C, label string, busy bool) D {
	th, p := cw.th, cw.pal
	return layout.Inset{Top: 7}.Layout(gtx, func(gtx C) D {
		return layout.Flex{Alignment: layout.Middle}.Layout(gtx,
			layout.Rigid(icon(th, 10.5, p.Accent, icCC).Layout),
			layout.Rigid(layout.Spacer{Width: 6}.Layout),
			layout.Rigid(lbl(th, 12, p.Muted, label).Layout),
			layout.Rigid(func(gtx C) D {
				if !busy {
					return D{}
				}
				return layout.Inset{Left: 6}.Layout(gtx, func(gtx C) D { return busyDots(gtx, p) })
			}),
		)
	})
}

func (cw *chatWin) trStatusAction(gtx C, label, action string, cl clickableT) D {
	th, p := cw.th, cw.pal
	return layout.Inset{Top: 7}.Layout(gtx, func(gtx C) D {
		return layout.Flex{Alignment: layout.Middle}.Layout(gtx,
			layout.Rigid(icon(th, 10.5, p.Danger, icCC).Layout),
			layout.Rigid(layout.Spacer{Width: 6}.Layout),
			layout.Rigid(lbl(th, 12, p.Muted, label).Layout),
			layout.Rigid(layout.Spacer{Width: 8}.Layout),
			layout.Rigid(func(gtx C) D { return linkButton(gtx, th, p, cl, action) }),
		)
	})
}

// trProgress: barra del download del modello, con Annulla.
func (cw *chatWin) trProgress(gtx C, m WhisperModel, done int64, cancel clickableT) D {
	th, p := cw.th, cw.pal
	frac := float32(done) / float32(m.Size)
	return layout.Inset{Top: 8}.Layout(gtx, func(gtx C) D {
		gtx.Constraints.Min.X = min(gtx.Constraints.Max.X, dp(gtx, 240))
		return layout.Flex{Axis: layout.Vertical}.Layout(gtx,
			layout.Rigid(func(gtx C) D {
				return layout.Flex{Alignment: layout.Middle}.Layout(gtx,
					layout.Flexed(1, lbl(th, 11.5, p.Muted, fmt.Sprintf(T("Download del modello · %d%% di %s"), int(frac*100), mbText(m.Size))).Layout),
					layout.Rigid(func(gtx C) D { return linkButton(gtx, th, p, cancel, T("Annulla")) }),
				)
			}),
			layout.Rigid(layout.Spacer{Height: 5}.Layout),
			layout.Rigid(func(gtx C) D { return progressBar(gtx, p, frac) }),
		)
	})
}

// trConsent: la prima volta, spiega cosa serve e chiede il permesso di scaricare il modello.
func (cw *chatWin) trConsent(gtx C, msg *Message, m WhisperModel, dlErr string, file func() (string, error)) D {
	th, p := cw.th, cw.pal
	chat, id := msg.Chat, msg.ID
	dl := cw.click("tr-dl:"+id, func() {
		StartModelDownload(m.ID, func() { QueueTranscript(chat, id, file) })
	})
	no := cw.click("tr-no:"+id, func() { delete(cw.trAsk, id) })
	return layout.Inset{Top: 8}.Layout(gtx, func(gtx C) D {
		gtx.Constraints.Max.X = min(gtx.Constraints.Max.X, dp(gtx, 300))
		gtx.Constraints.Min.X = gtx.Constraints.Max.X
		return rounded(gtx, withAlpha(p.Accent, 0x14), 10, 11, 10, func(gtx C) D {
			return layout.Flex{Axis: layout.Vertical}.Layout(gtx,
				layout.Rigid(func(gtx C) D {
					return layout.Flex{Alignment: layout.Middle}.Layout(gtx,
						layout.Rigid(icon(th, 12, p.Accent, icCC).Layout),
						layout.Rigid(layout.Spacer{Width: 6}.Layout),
						layout.Rigid(bold(lbl(th, 13, p.Text, T("Trascrivere i vocali sul tuo PC"))).Layout),
					)
				}),
				layout.Rigid(layout.Spacer{Height: 5}.Layout),
				layout.Rigid(lbl(th, 12, p.Muted, fmt.Sprintf(T("Ping usa Whisper e l'audio non esce dal computer. Prima serve scaricare il modello di riconoscimento (%s, %s), una volta sola."), m.Name, mbText(m.Size))).Layout),
				layout.Rigid(func(gtx C) D {
					if dlErr == "" {
						return D{}
					}
					return layout.Inset{Top: 5}.Layout(gtx, lbl(th, 11.5, p.Danger, T(dlErr)).Layout)
				}),
				layout.Rigid(layout.Spacer{Height: 9}.Layout),
				layout.Rigid(func(gtx C) D {
					return layout.Flex{Alignment: layout.Middle}.Layout(gtx,
						layout.Rigid(func(gtx C) D {
							return dl.Layout(gtx, func(gtx C) D {
								pointer.CursorPointer.Add(gtx.Ops)
								bg := p.Accent
								if dl.Hovered() {
									bg = mixColor(p.Accent, rgb(0x000000), 0.12)
								}
								return rounded(gtx, bg, 8, 12, 6, bold(lbl(th, 12, p.AccentTxt, fmt.Sprintf(T("Scarica · %s"), mbText(m.Size)))).Layout)
							})
						}),
						layout.Rigid(layout.Spacer{Width: 12}.Layout),
						layout.Rigid(func(gtx C) D { return linkButton(gtx, th, p, no, T("Non ora")) }),
					)
				}),
				layout.Rigid(layout.Spacer{Height: 7}.Layout),
				layout.Rigid(lbl(th, 10.5, p.Faint, T("Il modello e la lingua si cambiano in Opzioni › Vocali.")).Layout),
			)
		})
	})
}

// ---- piccoli elementi riusabili ----

type clickableT = interface {
	Layout(gtx C, w layout.Widget) D
	Hovered() bool
}

// linkButton: testo cliccabile nel colore del tema.
func linkButton(gtx C, th *material.Theme, p Pal, cl clickableT, label string) D {
	return cl.Layout(gtx, func(gtx C) D {
		pointer.CursorPointer.Add(gtx.Ops)
		l := bold(lbl(th, 12, p.Accent, label))
		if cl.Hovered() {
			l.Color = mixColor(p.Accent, p.Text, 0.35)
		}
		return l.Layout(gtx)
	})
}

// progressBar: barra arrotondata riempita per frac (0..1).
func progressBar(gtx C, p Pal, frac float32) D {
	w, h := gtx.Constraints.Min.X, dp(gtx, 5)
	if w == 0 {
		w = gtx.Constraints.Max.X
	}
	fillRRect(gtx, p.Divider, image.Rect(0, 0, w, h), h/2)
	if f := int(float32(w) * max(0, min(1, frac))); f > 0 {
		fillRRect(gtx, p.Accent, image.Rect(0, 0, max(f, h), h), h/2)
	}
	return D{Size: image.Pt(w, h)}
}

// busyDots: tre puntini che pulsano, per dire "sto lavorando".
func busyDots(gtx C, p Pal) D {
	t := float64(time.Now().UnixMilli()%1200) / 1200
	sz := dp(gtx, 4)
	for i := 0; i < 3; i++ {
		ph := t - float64(i)*0.2
		ph -= math.Floor(ph)
		a := 0.3 + 0.7*math.Max(0, math.Sin(ph*math.Pi))
		c := withAlpha(p.Accent, uint8(255*a))
		x := i * dp(gtx, 7)
		fillCircle(gtx, c, image.Rect(x, 0, x+sz, sz))
	}
	gtx.Execute(op.InvalidateCmd{At: time.Now().Add(60 * time.Millisecond)})
	return D{Size: image.Pt(dp(gtx, 18), sz)}
}
