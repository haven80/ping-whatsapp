package main

import (
	"path/filepath"
	"testing"
	"time"
)

func TestDecodeOggOpus(t *testing.T) {
	path := filepath.Join(t.TempDir(), "voce.ogg")
	wave, err := writeDemoVoice(path, 3)
	if err != nil {
		t.Fatal(err)
	}
	if len(wave) != 64 {
		t.Fatalf("forma d'onda: %d valori", len(wave))
	}
	clip, err := decodeAudioFile(path)
	if err != nil {
		t.Fatal(err)
	}
	if d := clip.duration(); d < 2900*time.Millisecond || d > 3100*time.Millisecond {
		t.Fatalf("durata %v, attesa ~3s", d)
	}
	peak := 0
	for i := 0; i+1 < len(clip.pcm); i += 2 {
		v := int(int16(uint16(clip.pcm[i]) | uint16(clip.pcm[i+1])<<8))
		peak = max(peak, v, -v)
	}
	if peak < 3000 {
		t.Fatalf("audio troppo basso o muto: picco %d", peak)
	}
}

func TestResampleStereo(t *testing.T) {
	in := make([]byte, 44100*audioFrame) // 1 s a 44.1 kHz
	out := resampleStereo(in, 44100)
	if len(out)/audioFrame != audioRate {
		t.Fatalf("campioni: %d", len(out)/audioFrame)
	}
}
