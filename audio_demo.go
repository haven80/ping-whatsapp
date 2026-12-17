package main

import (
	"math"
	"os"

	"github.com/thesyncim/gopus"
	"github.com/thesyncim/gopus/container/ogg"
)

// writeDemoVoice crea un breve "vocale" Ogg Opus (una melodia) per la demo e per i test,
// e restituisce la sua forma d'onda in 64 valori 0-100, come quella che manda WhatsApp.
func writeDemoVoice(path string, seconds float64) ([]byte, error) {
	f, err := os.Create(path)
	if err != nil {
		return nil, err
	}
	defer f.Close()
	w, err := ogg.NewWriter(f, audioRate, 1)
	if err != nil {
		return nil, err
	}
	enc, err := gopus.NewEncoder(gopus.EncoderConfig{SampleRate: audioRate, Channels: 1, Application: gopus.ApplicationAudio})
	if err != nil {
		return nil, err
	}
	notes := []float64{523.25, 659.25, 783.99, 659.25, 698.46, 880, 783.99, 659.25}
	total := int(seconds * audioRate)
	const frame = 960 // 20 ms
	pcm := make([]float32, frame)
	pkt := make([]byte, 4000)
	env := make([]float64, 64)
	for start := 0; start < total; start += frame {
		for i := range pcm {
			n := start + i
			t := float64(n) / audioRate
			note := notes[int(t*2)%len(notes)]
			ph := math.Mod(t*2, 1) // posizione nella nota (mezzo secondo l'una)
			a := 0.32 * math.Min(1, ph*12) * math.Exp(-ph*2.2) * (0.75 + 0.25*math.Sin(t*7))
			v := a * (math.Sin(2*math.Pi*note*t) + 0.25*math.Sin(4*math.Pi*note*t))
			if n >= total {
				v = 0
			}
			pcm[i] = float32(v)
			if k := n * 64 / total; k < 64 && n < total {
				env[k] = math.Max(env[k], math.Abs(v))
			}
		}
		n, err := enc.Encode(pcm, pkt)
		if err != nil {
			return nil, err
		}
		if err := w.WritePacket(pkt[:n], frame); err != nil {
			return nil, err
		}
	}
	if err := w.Close(); err != nil {
		return nil, err
	}
	wave := make([]byte, 64)
	for i, v := range env {
		wave[i] = byte(math.Min(100, v/0.42*100))
	}
	return wave, nil
}
