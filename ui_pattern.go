package main

import (
	"image"
	"image/color"
	"image/draw"
	"math"
	"sync"

	"gioui.org/op"
	"gioui.org/op/clip"
	"gioui.org/op/paint"
	"golang.org/x/image/vector"
)

// Sfondo decorato delle chat: una piastrella con piccole forme molto tenui (fumetti, cuori,
// puntini), generata una volta per tema e scala e ripetuta. Leggera da disegnare.

const tileDp = 180

type patternKey struct {
	bg, ink color.NRGBA
	scale   float32
}

var patternCache struct {
	mu  sync.Mutex
	key patternKey
	op  paint.ImageOp
	px  int
}

func patternTile(p Pal, scale float32) (paint.ImageOp, int) {
	ink := p.Text
	ink.A = 0x0A
	if p.Dark {
		ink.A = 0x0F
	}
	k := patternKey{bg: p.Bg, ink: ink, scale: scale}
	patternCache.mu.Lock()
	defer patternCache.mu.Unlock()
	if patternCache.px > 0 && patternCache.key == k {
		return patternCache.op, patternCache.px
	}
	px := int(math.Round(tileDp * float64(scale)))
	img := image.NewRGBA(image.Rect(0, 0, px, px))
	draw.Draw(img, img.Bounds(), image.NewUniform(p.Bg), image.Point{}, draw.Src)
	drawDoodles(img, float32(scale), ink)
	o := paint.NewImageOp(img)
	o.Filter = paint.FilterNearest
	patternCache.key, patternCache.op, patternCache.px = k, o, px
	return o, px
}

// drawDoodles disegna le forme della piastrella (coordinate in dp, da 0 a tileDp).
func drawDoodles(img *image.RGBA, s float32, ink color.NRGBA) {
	w := img.Bounds().Dx()
	r := vector.NewRasterizer(w, w)
	src := image.NewUniform(ink)
	fill := func(shape func()) {
		r.Reset(w, w)
		r.DrawOp = draw.Over
		shape()
		r.Draw(img, img.Bounds(), src, image.Point{})
	}
	pt := func(x, y float32) (float32, float32) { return x * s, y * s }
	moveTo := func(x, y float32) { r.MoveTo(pt(x, y)) }
	lineTo := func(x, y float32) { r.LineTo(pt(x, y)) }
	cubeTo := func(a, b, c, d, e, f float32) {
		ax, ay := pt(a, b)
		cx, cy := pt(c, d)
		ex, ey := pt(e, f)
		r.CubeTo(ax, ay, cx, cy, ex, ey)
	}
	circle := func(cx, cy, rad float32) {
		const k = 0.5523
		moveTo(cx+rad, cy)
		cubeTo(cx+rad, cy+rad*k, cx+rad*k, cy+rad, cx, cy+rad)
		cubeTo(cx-rad*k, cy+rad, cx-rad, cy+rad*k, cx-rad, cy)
		cubeTo(cx-rad, cy-rad*k, cx-rad*k, cy-rad, cx, cy-rad)
		cubeTo(cx+rad*k, cy-rad, cx+rad, cy-rad*k, cx+rad, cy)
		r.ClosePath()
	}
	rrect := func(x, y, rw, rh, rad float32) {
		const k = 0.5523
		moveTo(x+rad, y)
		lineTo(x+rw-rad, y)
		cubeTo(x+rw-rad+rad*k, y, x+rw, y+rad-rad*k, x+rw, y+rad)
		lineTo(x+rw, y+rh-rad)
		cubeTo(x+rw, y+rh-rad+rad*k, x+rw-rad+rad*k, y+rh, x+rw-rad, y+rh)
		lineTo(x+rad, y+rh)
		cubeTo(x+rad-rad*k, y+rh, x, y+rh-rad+rad*k, x, y+rh-rad)
		lineTo(x, y+rad)
		cubeTo(x, y+rad-rad*k, x+rad-rad*k, y, x+rad, y)
		r.ClosePath()
	}
	// fumetto con la codina in basso (a sinistra o a destra)
	bubble := func(x, y, bw, bh float32, right bool) {
		rrect(x, y, bw, bh, bh*0.42)
		tx := x + bw*0.22
		if right {
			tx = x + bw*0.78
		}
		moveTo(tx-3, y+bh-1)
		lineTo(tx+4, y+bh-1)
		if right {
			lineTo(tx+6, y+bh+6)
		} else {
			lineTo(tx-5, y+bh+6)
		}
		r.ClosePath()
	}
	heart := func(cx, cy, size float32) {
		h := size / 2
		moveTo(cx, cy+h)
		cubeTo(cx-h*1.6, cy-h*0.1, cx-h*0.9, cy-h*1.4, cx, cy-h*0.55)
		cubeTo(cx+h*0.9, cy-h*1.4, cx+h*1.6, cy-h*0.1, cx, cy+h)
		r.ClosePath()
	}
	plus := func(cx, cy, size float32) {
		t := size / 4
		rrect(cx-size/2, cy-t/2, size, t, t/2)
		rrect(cx-t/2, cy-size/2, t, size, t/2)
	}

	fill(func() { bubble(14, 16, 30, 19, false) })
	fill(func() { circle(70, 26, 4) })
	fill(func() { heart(122, 22, 14) })
	fill(func() { circle(163, 50, 2.6) })
	fill(func() { plus(38, 82, 11) })
	fill(func() { bubble(104, 70, 26, 16, true) })
	fill(func() { circle(156, 96, 5) })
	fill(func() { circle(74, 108, 2.4) })
	fill(func() { heart(28, 140, 11) })
	fill(func() { bubble(124, 132, 32, 20, false) })
	fill(func() { circle(84, 156, 4.5) })
	fill(func() { plus(168, 168, 8) })
	fill(func() { circle(10, 176, 2.2) })
}

// fillPattern copre l'area con lo sfondo decorato.
func fillPattern(gtx C, p Pal, area image.Rectangle) {
	tile, px := patternTile(p, gtx.Metric.PxPerDp)
	if px <= 0 {
		return
	}
	defer clip.Rect(area).Push(gtx.Ops).Pop()
	for y := area.Min.Y; y < area.Max.Y; y += px {
		for x := area.Min.X; x < area.Max.X; x += px {
			st := op.Offset(image.Pt(x, y)).Push(gtx.Ops)
			tile.Add(gtx.Ops)
			paint.PaintOp{}.Add(gtx.Ops)
			st.Pop()
		}
	}
}
