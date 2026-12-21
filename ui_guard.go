package main

import (
	"fmt"
	"sync"

	"gioui.org/font"
	"gioui.org/layout"
	"gioui.org/op"
)

// Protezione per messaggio: ogni riga si disegna su un foglio a parte e si incolla nel
// fotogramma solo se è andato tutto bene. Se un messaggio manda in errore il disegno, al suo
// posto compare un avviso e il resto della finestra continua a funzionare (prima l'errore
// faceva saltare il fotogramma intero e la finestra restava grigia).

var badRows = struct {
	sync.Mutex
	logged map[string]bool
}{logged: map[string]bool{}}

// guardedElem disegna l'elemento i dell'elenco dei messaggi, al riparo dagli errori.
func (cw *chatWin) guardedElem(gtx C, i int, typing bool, pres Presence) D {
	if cw.rowOps == nil {
		cw.rowOps, cw.ghostOps = map[int]*op.Ops{}, map[int]*op.Ops{}
	}
	pool := cw.rowOps
	if cw.ghost { // la sfocatura della testata ridisegna le stesse righe: fogli suoi
		pool = cw.ghostOps
	}
	o := pool[i]
	if o == nil {
		o = new(op.Ops)
		pool[i] = o
	}
	o.Reset()
	g := gtx
	g.Ops = o
	var d D
	var call op.CallOp
	failed := func() (failed bool) {
		defer func() {
			if r := recover(); r != nil {
				failed = true
				key := fmt.Sprint(cw.jid, "/", i, "/", r)
				badRows.Lock()
				first := !badRows.logged[key]
				badRows.logged[key] = true
				badRows.Unlock()
				if first { // nel registro una volta sola, non a ogni fotogramma
					logHandled("messaggio", r)
				}
			}
		}()
		mc := op.Record(o)
		d = cw.listElem(g, i, typing, pres)
		call = mc.Stop()
		return false
	}()
	if failed {
		return layout.Inset{Left: 16, Right: 16, Top: 6, Bottom: 6}.Layout(gtx, func(gtx C) D {
			l := lbl(cw.th, 12, cw.pal.Faint, T("Questo messaggio non si può mostrare (dettagli nel registro degli errori)"))
			l.Font.Style = font.Italic
			return l.Layout(gtx)
		})
	}
	call.Add(gtx.Ops)
	return d
}
