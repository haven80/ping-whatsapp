package main

// Testate in vetro smerigliato (effetto Acrylic): la chat scorre sotto la testata, che la
// mostra sfocata e velata. Windows non può sfocare i contenuti disegnati da Ping, quindi la
// sfocatura la fa Ping: ridisegna la striscia sotto la testata più volte, spostata di poco,
// e ne fa la media; sopra mette una velatura semitrasparente e una grana leggera.

import (
	"image"
	"image/color"
	"math"
	"math/rand"
	"sync"

	"gioui.org/f32"
	"gioui.org/io/event"
	"gioui.org/io/pointer"
	"gioui.org/layout"
	"gioui.org/op"
	"gioui.org/op/clip"
	"gioui.org/op/paint"
)

func (cw *chatWin) glassOn() bool { return !cw.set.NoGlass }

// glassArea: elenco dei messaggi a tutta altezza, con la testata in vetro sopra.
func (cw *chatWin) glassArea(gtx C) D {
	size := gtx.Constraints.Max
	// rotellina sopra la testata: la chat sta sotto, quindi scorre lei
	for {
		ev, ok := gtx.Event(pointer.Filter{Target: &cw.hdrH, Kinds: pointer.Scroll,
			ScrollY: pointer.ScrollRange{Min: -1 << 20, Max: 1 << 20}})
		if !ok {
			break
		}
		if e, ok := ev.(pointer.Event); ok && e.Kind == pointer.Scroll {
			cw.list.Position.Offset += int(e.Scroll.Y)
			cw.list.Position.BeforeEnd = true
		}
	}
	cw.messages(gtx)
	g := gtx
	g.Constraints = layout.Constraints{Min: image.Pt(size.X, 0), Max: size}
	cw.inGlass = true
	d := cw.header(g)
	cw.inGlass = false
	// area trasparente ai clic (vanno alla testata) che raccoglie solo la rotellina
	st := clip.Rect{Max: d.Size}.Push(gtx.Ops)
	ps := pointer.PassOp{}.Push(gtx.Ops)
	event.Op(gtx.Ops, &cw.hdrH)
	ps.Pop()
	st.Pop()
	if d.Size.Y != cw.hdrH { // la prima volta (o se cambia) lo spazio in cima va ricalcolato
		cw.hdrH = d.Size.Y
		gtx.Execute(op.InvalidateCmd{})
	}
	return D{Size: size}
}

// blurOffsets: i punti di campionamento della sfocatura, sparsi in modo uniforme su un disco
// (spirale di Vogel: angolo aureo e raggio che cresce con la radice), dal centro verso fuori.
func blurOffsets(r float32) []f32.Point {
	const n = 28
	golden := math.Pi * (3 - math.Sqrt(5))
	pts := make([]f32.Point, n)
	for i := range pts {
		rad := r * float32(math.Sqrt((float64(i)+0.5)/n))
		a := float64(i) * golden
		pts[i] = f32.Pt(rad*float32(math.Cos(a)), rad*float32(math.Sin(a)))
	}
	return pts
}

// glassBg disegna lo sfondo in vetro della testata (dimensione size, in cima all'elenco).
func (cw *chatWin) glassBg(gtx C, size image.Point, photo bool) {
	p := cw.pal
	defer clip.Rect{Max: size}.Push(gtx.Ops).Pop()

	// 1) quello che c'è sotto: sfondo della chat e gli elementi dell'elenco che passano lì
	bg := wallColor(p, cw.set)
	gm := op.Record(gtx.Ops)
	ext := image.Rect(-dp(gtx, 16), -dp(gtx, 16), size.X+dp(gtx, 16), size.Y+dp(gtx, 16))
	fillRect(gtx, bg, ext)
	if kind := patternKind(cw.set); kind != "none" {
		fillPattern(gtx, p, bg, kind, image.Rectangle{Max: ext.Max})
	}
	pres := cw.u.be.PresenceOf(cw.jid)
	typing := isTyping(pres)
	cw.ghost = true
	y := -cw.list.Position.Offset
	for i := cw.list.Position.First; y < size.Y+dp(gtx, 16); i++ {
		h, ok := cw.elemH[i]
		if !ok {
			break
		}
		if i > 0 && y+h > -dp(gtx, 16) {
			st := op.Offset(image.Pt(0, y)).Push(gtx.Ops)
			g := gtx
			g.Constraints = cw.elemCs
			cw.guardedElem(g, i-1, typing, pres)
			st.Pop()
		}
		y += h
	}
	cw.ghost = false
	ghost := gm.Stop()

	// 2-4) sfocatura, velatura, grana e bordi
	if photo {
		paintGlass(gtx, p, size, bg, ghost, color.NRGBA{}, color.NRGBA{})
		ost := paint.PushOpacity(gtx.Ops, 0.80)
		photoHeaderBg(gtx, cw.u.be, cw.jid, size)
		ost.Pop()
		glassEdges(gtx, p, size)
		return
	}
	top, bot := withAlpha(mixColor(p.Surface, p.Accent, 0.12), 0xA4), withAlpha(p.Surface, 0x8C)
	if p.Dark {
		top, bot = withAlpha(mixColor(p.Surface, p.Accent, 0.10), 0xAC), withAlpha(p.Surface, 0x96)
	}
	if p.Flat {
		top = withAlpha(p.Surface, top.A)
	}
	paintGlass(gtx, p, size, bg, ghost, top, bot)
	glassEdges(gtx, p, size)
}

// paintGlass: sfoca ghost (quello che sta sotto) dentro size e ci mette sopra la velatura
// top→bot (trasparente = niente velatura) e la grana.
func paintGlass(gtx C, p Pal, size image.Point, bg color.NRGBA, ghost op.CallOp, top, bot color.NRGBA) {
	defer clip.Rect{Max: size}.Push(gtx.Ops).Pop()
	// media dei campioni: ciascuno con opacità 1/n sopra i precedenti
	fillRect(gtx, bg, image.Rectangle{Max: size})
	for i, o := range blurOffsets(float32(dp(gtx, 12))) {
		ost := paint.PushOpacity(gtx.Ops, 1/float32(i+1))
		st := op.Affine(f32.Affine2D{}.Offset(o)).Push(gtx.Ops)
		ghost.Add(gtx.Ops)
		st.Pop()
		ost.Pop()
	}
	if top.A > 0 || bot.A > 0 {
		paint.LinearGradientOp{Stop1: f32.Pt(0, 0), Color1: top, Stop2: f32.Pt(0, float32(size.Y)), Color2: bot}.Add(gtx.Ops)
		paint.PaintOp{}.Add(gtx.Ops)
	}
	fillNoise(gtx, p, size)
}

// glassEdges: luce sottile in alto e filo in basso, come il bordo di una lastra.
func glassEdges(gtx C, p Pal, size image.Point) {
	fillRect(gtx, argb(0xFFFFFF, 0x26), image.Rect(0, 0, size.X, max(1, dp(gtx, 1)/2)))
	line := argb(0x000000, 0x18)
	if p.Dark {
		line = argb(0xFFFFFF, 0x14)
	}
	fillRect(gtx, line, image.Rect(0, size.Y-max(1, dp(gtx, 1)/2), size.X, size.Y))
}

// ---- grana dell'acrilico ----

var noiseTile = struct {
	sync.Once
	op   paint.ImageOp
	size int
}{}

func fillNoise(gtx C, p Pal, size image.Point) {
	noiseTile.Do(func() {
		const n = 96
		img := image.NewNRGBA(image.Rect(0, 0, n, n))
		r := rand.New(rand.NewSource(7))
		for i := 0; i < n*n; i++ {
			v := uint8(r.Intn(256))
			img.Pix[i*4], img.Pix[i*4+1], img.Pix[i*4+2], img.Pix[i*4+3] = v, v, v, uint8(r.Intn(11))
		}
		noiseTile.op, noiseTile.size = paint.NewImageOp(img), n
	})
	n := noiseTile.size
	for y := 0; y < size.Y; y += n {
		for x := 0; x < size.X; x += n {
			st := op.Offset(image.Pt(x, y)).Push(gtx.Ops)
			noiseTile.op.Add(gtx.Ops)
			paint.PaintOp{}.Add(gtx.Ops)
			st.Pop()
		}
	}
}

// ---- finestra principale: testata, ricerca e linguette in vetro sopra l'elenco ----

func (m *mainWin) glassOn() bool { return !m.u.Settings().NoGlass }

// glassTop disegna l'elenco a tutta altezza e sopra il blocco top (testata, ricerca, linguette).
func (m *mainWin) glassTop(gtx C, top layout.Widget, list layout.Widget) D {
	size := gtx.Constraints.Max
	for {
		ev, ok := gtx.Event(pointer.Filter{Target: &m.hdrH, Kinds: pointer.Scroll,
			ScrollY: pointer.ScrollRange{Min: -1 << 20, Max: 1 << 20}})
		if !ok {
			break
		}
		if e, ok := ev.(pointer.Event); ok && e.Kind == pointer.Scroll {
			m.list.Position.Offset += int(e.Scroll.Y)
			m.list.Position.BeforeEnd = true
		}
	}
	list(gtx)
	// il blocco in cima si misura prima, poi ci si disegna sotto il vetro
	rec := op.Record(gtx.Ops)
	g := gtx
	g.Constraints = layout.Constraints{Min: image.Pt(size.X, 0), Max: size}
	m.inGlass = true
	d := top(g)
	m.inGlass = false
	call := rec.Stop()

	p := m.pal
	gm := op.Record(gtx.Ops)
	ext := image.Rect(-dp(gtx, 16), -dp(gtx, 16), size.X+dp(gtx, 16), d.Size.Y+dp(gtx, 16))
	fillRect(gtx, p.Bg, ext)
	m.ghost = true
	y := -m.list.Position.Offset
	for i := m.list.Position.First; y < d.Size.Y+dp(gtx, 16); i++ {
		h, ok := m.elemH[i]
		if !ok {
			break
		}
		if i > 0 && y+h > -dp(gtx, 16) {
			st := op.Offset(image.Pt(0, y)).Push(gtx.Ops)
			gg := gtx
			gg.Constraints = m.elemCs
			m.listElem(gg, i-1)
			st.Pop()
		}
		y += h
	}
	m.ghost = false
	ghost := gm.Stop()
	// stessa sfumatura della fascia colorata (colore del tema in alto, superficie in basso), velata
	t, _ := bandColors(p)
	t, b := withAlpha(t, 0xAC), withAlpha(p.Surface, 0x9A)
	if p.Dark {
		t, b = withAlpha(t, 0xB4), withAlpha(p.Surface, 0xA4)
	}
	paintGlass(gtx, p, d.Size, p.Bg, ghost, t, b)
	glassEdges(gtx, p, d.Size)
	titleArea(gtx, d.Size, false) // i clic sul vetro non arrivano all'elenco sotto
	call.Add(gtx.Ops)
	st := clip.Rect{Max: d.Size}.Push(gtx.Ops)
	ps := pointer.PassOp{}.Push(gtx.Ops)
	event.Op(gtx.Ops, &m.hdrH)
	ps.Pop()
	st.Pop()
	if d.Size.Y != m.hdrH {
		m.hdrH = d.Size.Y
		gtx.Execute(op.InvalidateCmd{})
	}
	return D{Size: size}
}
