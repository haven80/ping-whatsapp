package main

import (
	"encoding/binary"
	"os"
	"path/filepath"
	"testing"
	"time"
)

func TestWav16kMono(t *testing.T) {
	pcm := make([]byte, 48000*4) // 1 s di silenzio a 48 kHz stereo
	w := wav16kMono(pcm)
	if string(w[:4]) != "RIFF" || string(w[8:12]) != "WAVE" {
		t.Fatal("intestazione WAV sbagliata")
	}
	if binary.LittleEndian.Uint32(w[24:]) != 16000 || binary.LittleEndian.Uint32(w[40:]) != 16000*2 {
		t.Fatal("frequenza o lunghezza sbagliate")
	}
}

func TestModelsList(t *testing.T) {
	for _, m := range whisperModels {
		if len(m.SHA) != 64 || m.Size < 10<<20 || m.File == "" {
			t.Errorf("modello %s incompleto", m.ID)
		}
		if T(m.Desc) == "" || english[m.Desc] == "" {
			t.Errorf("descrizione di %s senza traduzione", m.ID)
		}
	}
	if whisperModelByID("").ID != "small" {
		t.Error("il modello predefinito dovrebbe essere Small")
	}
}

// Prova vera: PING_WHISPER=whisper-cli PING_WHISPER_TEST=cartella-con-modelli-e-frase.wav
func TestTranscribeReal(t *testing.T) {
	src := os.Getenv("PING_WHISPER_TEST")
	if src == "" || os.Getenv("PING_WHISPER") == "" {
		t.Skip("serve whisper-cli e un modello")
	}
	dir := t.TempDir()
	st, err := OpenStore(filepath.Join(dir, "ping.db"))
	if err != nil {
		t.Fatal(err)
	}
	initTranscribe(dir, st, func() {})
	os.MkdirAll(filepath.Join(dir, "whisper"), 0o755)
	m := whisperModelByID("base")
	os.Symlink(filepath.Join(src, m.File), filepath.Join(dir, "whisper", m.File))
	setTranscribeSettings("base", "it")
	if !ModelInstalled("base") {
		t.Fatal("modello non riconosciuto")
	}
	QueueTranscript("chat", "id1", func() (string, error) { return filepath.Join(src, "frase.wav"), nil })
	for i := 0; i < 600; i++ {
		text, state, e := Transcript("chat", "id1")
		if state == trDone {
			t.Logf("trascrizione: %q", text)
			if len(text) < 20 {
				t.Fatal("testo troppo corto")
			}
			// riletta dall'archivio
			trs.Lock()
			delete(trs.text, trKey("chat", "id1"))
			delete(trs.state, trKey("chat", "id1"))
			trs.Unlock()
			if again, st2, _ := Transcript("chat", "id1"); st2 != trDone || again != text {
				t.Fatal("non salvata nell'archivio")
			}
			return
		}
		if state == trFailed {
			t.Fatal(e)
		}
		time.Sleep(100 * time.Millisecond)
	}
	t.Fatal("tempo scaduto")
}
