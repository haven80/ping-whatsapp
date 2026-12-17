package main

import (
	"image"
	"image/color"
	"sync"

	"gioui.org/f32"
	"gioui.org/op"
	"gioui.org/op/clip"
	"gioui.org/op/paint"
	xdraw "golang.org/x/image/draw"
)

// ---- nero puro (schermi OLED) ----

// blackPal: la versione scura del tema con sfondi neri.
func blackPal(p Pal) Pal {
	p.Dark = true
	p.Bg = rgb(0x000000)
	p.Surface = rgb(0x0C0C0D)
	p.Field = rgb(0x18191C)
	p.Hover = rgb(0x151619)
	p.Divider = rgb(0x1E1F23)
	p.Mine = mixColor(p.Mine, rgb(0x000000), 0.30)
	p.Black = true
	return p
}

// ---- sfondi delle chat ----

type Wallpaper struct {
	ID, Name    string
	Light, Dark uint32
}

// wallpapers: "" usa lo sfondo del tema; gli altri hanno una tinta chiara e una scura.
var wallpapers = []Wallpaper{
	{ID: "", Name: "Tema"},
	{ID: "crema", Name: "Crema", Light: 0xF6F0E4, Dark: 0x1D1A15},
	{ID: "sabbia", Name: "Sabbia", Light: 0xECE2D2, Dark: 0x231E17},
	{ID: "pesca", Name: "Pesca", Light: 0xFBE6DA, Dark: 0x261A14},
	{ID: "rosa", Name: "Rosa", Light: 0xF8E4EB, Dark: 0x25171D},
	{ID: "lavanda", Name: "Lavanda", Light: 0xEBE5F6, Dark: 0x1B1727},
	{ID: "cielo", Name: "Cielo", Light: 0xE1EDF9, Dark: 0x121B26},
	{ID: "menta", Name: "Menta", Light: 0xE0F2E9, Dark: 0x13201A},
	{ID: "salvia", Name: "Salvia", Light: 0xE4EADB, Dark: 0x191D14},
	{ID: "ardesia", Name: "Ardesia", Light: 0xE0E5EC, Dark: 0x171B21},
	{ID: "notte", Name: "Notte", Light: 0xD9E1F0, Dark: 0x0C1220},
	{ID: "nero", Name: "Nero", Light: 0xE6E6E6, Dark: 0x000000},
}

// wallColor: il colore di fondo delle chat con le impostazioni attuali.
func wallColor(p Pal, s Settings) color.NRGBA {
	for _, w := range wallpapers {
		if w.ID == s.Wallpaper && w.ID != "" {
			if p.Dark {
				return rgb(w.Dark)
			}
			return rgb(w.Light)
		}
	}
	return p.Bg
}

// patternKind: disegno sullo sfondo delle chat ("" = disegnini, "dots" = puntini, "none" = niente).
func patternKind(s Settings) string {
	if s.PlainChat && s.Pattern == "" {
		return "none" // impostazione delle versioni precedenti
	}
	return s.Pattern
}

// ---- testata della chat con la foto (o il colore) della persona o del gruppo ----

var headerBgCache = struct {
	sync.Mutex
	src map[string]image.Image
	op  map[string]paint.ImageOp
}{src: map[string]image.Image{}, op: map[string]paint.ImageOp{}}

// blurredAvatar: la foto rimpicciolita e sfocata, da stendere su tutta la testata.
func blurredAvatar(jid string, img image.Image) paint.ImageOp {
	headerBgCache.Lock()
	defer headerBgCache.Unlock()
	if headerBgCache.src[jid] == img {
		if o, ok := headerBgCache.op[jid]; ok {
			return o
		}
	}
	const w, h = 48, 18 // la testata è larga e bassa
	small := image.NewRGBA(image.Rect(0, 0, w, h))
	b := img.Bounds()
	// ritaglio centrale con le proporzioni della testata
	ch := b.Dx() * h / w
	src := image.Rect(b.Min.X, b.Min.Y+(b.Dy()-ch)/2, b.Max.X, b.Min.Y+(b.Dy()-ch)/2+ch)
	xdraw.ApproxBiLinear.Scale(small, small.Bounds(), img, src, xdraw.Src, nil)
	for i := 0; i < 3; i++ {
		boxBlur(small)
	}
	o := paint.NewImageOp(small)
	o.Filter = paint.FilterLinear
	headerBgCache.src[jid], headerBgCache.op[jid] = img, o
	return o
}

func boxBlur(img *image.RGBA) {
	w, h := img.Bounds().Dx(), img.Bounds().Dy()
	out := make([]uint8, len(img.Pix))
	for y := 0; y < h; y++ {
		for x := 0; x < w; x++ {
			var s [4]int
			n := 0
			for dy := -2; dy <= 2; dy++ {
				for dx := -2; dx <= 2; dx++ {
					xx, yy := min(max(x+dx, 0), w-1), min(max(y+dy, 0), h-1)
					i := yy*img.Stride + xx*4
					for c := 0; c < 4; c++ {
						s[c] += int(img.Pix[i+c])
					}
					n++
				}
			}
			i := y*img.Stride + x*4
			for c := 0; c < 4; c++ {
				out[i+c] = uint8(s[c] / n)
			}
		}
	}
	copy(img.Pix, out)
}

// photoTextPal: colori del testo sopra la testata con la foto.
func photoTextPal(p Pal) Pal {
	hp := p
	hp.Text = rgb(0xFFFFFF)
	hp.Muted = argb(0xFFFFFF, 0xD0)
	hp.Faint = argb(0xFFFFFF, 0xA0)
	hp.Accent = rgb(0xFFFFFF)
	hp.Online = rgb(0x9BF0C0)
	return hp
}

// photoHeaderBg disegna lo sfondo della testata: foto sfocata e scurita, oppure una
// sfumatura del colore della persona o del gruppo.
func photoHeaderBg(gtx C, be *Backend, jid string, size image.Point) {
	defer clip.Rect{Max: size}.Push(gtx.Ops).Pop()
	if img, _ := be.Avatar(jid); img != nil {
		o := blurredAvatar(jid, img)
		sz := o.Size()
		sx, sy := float32(size.X)/float32(sz.X), float32(size.Y)/float32(sz.Y)
		s := max(sx, sy)
		off := f32.Pt((float32(size.X)-float32(sz.X)*s)/2, (float32(size.Y)-float32(sz.Y)*s)/2)
		st := op.Affine(f32.Affine2D{}.Scale(f32.Point{}, f32.Pt(s, s)).Offset(off)).Push(gtx.Ops)
		o.Add(gtx.Ops)
		paint.PaintOp{}.Add(gtx.Ops)
		st.Pop()
		// velo scuro per leggere bene il nome
		paint.LinearGradientOp{Stop1: f32.Pt(0, 0), Color1: argb(0x000000, 0x30),
			Stop2: f32.Pt(0, float32(size.Y)), Color2: argb(0x000000, 0x70)}.Add(gtx.Ops)
		paint.PaintOp{}.Add(gtx.Ops)
	} else {
		c := hashColor(jid)
		paint.LinearGradientOp{Stop1: f32.Pt(0, 0), Color1: mixColor(c, rgb(0xFFFFFF), 0.10),
			Stop2: f32.Pt(float32(size.X), float32(size.Y)), Color2: mixColor(c, rgb(0x000000), 0.35)}.Add(gtx.Ops)
		paint.PaintOp{}.Add(gtx.Ops)
	}
}
