package main

// Messaggi spoiler: il testo tra ||…|| resta coperto da una barra finché non lo si clicca.
// È la stessa sintassi che WhatsApp sta introducendo, quindi gli spoiler passano da e verso il telefono.

import (
	_ "embed"
	"strings"
	"unicode"

	"gioui.org/font"
	"gioui.org/font/opentype"
)

// Un font minuscolo con un solo segno: una barra larga quanto il suo passo, così ripetuta
// forma una striscia continua (in Windows e Linux allo stesso modo).
//
//go:embed fonts/PingSpoiler.ttf
var spoilerTTF []byte

const (
	spoilerFace  = font.Typeface("Ping Spoiler")
	spoilerGlyph = '\uE000'
)

func spoilerFaces() []font.FontFace {
	faces, err := opentype.ParseCollection(spoilerTTF)
	if err != nil {
		return nil
	}
	for i := range faces {
		faces[i].Font.Typeface = spoilerFace
	}
	return faces
}

// spoilerPart: un pezzo di testo, nascosto o no.
type spoilerPart struct {
	text   string
	hidden bool
}

// splitSpoilers divide il testo nei pezzi normali e in quelli tra ||…||. nil se non ci sono spoiler.
func splitSpoilers(s string) []spoilerPart {
	if !strings.Contains(s, "||") {
		return nil
	}
	var out []spoilerPart
	rest := s
	found := false
	for {
		a := strings.Index(rest, "||")
		if a < 0 {
			break
		}
		b := strings.Index(rest[a+2:], "||")
		if b < 0 {
			break
		}
		inner := rest[a+2 : a+2+b]
		if strings.TrimSpace(inner) == "" { // "||||" o solo spazi: non è uno spoiler
			out = append(out, spoilerPart{text: rest[:a+2]})
			rest = rest[a+2:]
			continue
		}
		if a > 0 {
			out = append(out, spoilerPart{text: rest[:a]})
		}
		out = append(out, spoilerPart{text: inner, hidden: true})
		found = true
		rest = rest[a+2+b+2:]
	}
	if !found {
		return nil
	}
	if rest != "" {
		out = append(out, spoilerPart{text: rest})
	}
	return out
}

// spoilerBar: la barra al posto del testo nascosto. Gli spazi restano spazi, così va a capo
// come farebbe il testo; la lunghezza dà un'idea di quanto è lungo.
func spoilerBar(s string) string {
	var b strings.Builder
	for _, r := range s {
		switch {
		case r == '\n':
			b.WriteRune('\n')
		case unicode.IsSpace(r):
			b.WriteRune(' ')
		default:
			b.WriteRune(spoilerGlyph)
		}
	}
	return b.String()
}

// hideSpoilers: per anteprime e notifiche, il contenuto nascosto diventa "•••".
func hideSpoilers(s string) string {
	parts := splitSpoilers(s)
	if parts == nil {
		return s
	}
	var b strings.Builder
	for _, p := range parts {
		if p.hidden {
			b.WriteString("•••")
		} else {
			b.WriteString(p.text)
		}
	}
	return b.String()
}

// stripSpoilers: il testo senza i segni || (per copiarlo già svelato).
func stripSpoilers(s string) string {
	parts := splitSpoilers(s)
	if parts == nil {
		return s
	}
	var b strings.Builder
	for _, p := range parts {
		b.WriteString(p.text)
	}
	return b.String()
}
