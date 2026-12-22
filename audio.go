package main

import (
	"bytes"
	"encoding/binary"
	"errors"
	"fmt"
	"io"
	"os"
	"sync"
	"time"

	"github.com/ebitengine/oto/v3"
	"github.com/hajimehoshi/go-mp3"
	"github.com/thesyncim/gopus"
	"github.com/thesyncim/gopus/container/ogg"
)

// Lettore audio integrato: i vocali e gli audio si ascoltano dentro Ping, senza aprire
// un altro programma. Tutto viene decodificato in PCM 16 bit stereo a 48 kHz (i vocali
// di WhatsApp sono brevi: pochi MB al massimo) e riprodotto con oto.

const (
	audioRate     = 48000
	audioFrame    = 4 // byte per campione stereo a 16 bit
	audioMaxLen   = 30 * time.Minute
	audioCacheLen = 6 // clip decodificate tenute in memoria
)

type audioClip struct {
	pcm []byte // s16le stereo 48 kHz
}

func (c *audioClip) duration() time.Duration {
	return time.Duration(len(c.pcm)/audioFrame) * time.Second / audioRate
}

// decodeAudioFile riconosce il formato dal contenuto e lo decodifica.
func decodeAudioFile(path string) (*audioClip, error) {
	data, err := os.ReadFile(path)
	if err != nil {
		return nil, err
	}
	switch {
	case bytes.HasPrefix(data, []byte("OggS")):
		return decodeOggOpus(data)
	case bytes.HasPrefix(data, []byte("RIFF")) && len(data) > 12 && string(data[8:12]) == "WAVE":
		return decodeWAV(data)
	case bytes.HasPrefix(data, []byte("ID3")) || (len(data) > 1 && data[0] == 0xFF && data[1]&0xE0 == 0xE0):
		return decodeMP3(data)
	}
	// M4A/AAC e altri: decoder di sistema (Media Foundation su Windows, ffmpeg su Linux)
	return decodeAudioPlatform(path)
}

func decodeOggOpus(data []byte) (*audioClip, error) {
	r, err := ogg.NewReader(bytes.NewReader(data))
	if err != nil {
		return nil, err
	}
	ch := int(r.Channels())
	if ch < 1 || ch > 2 {
		return nil, errors.New("audio con troppi canali")
	}
	dec, err := gopus.NewDecoder(gopus.DecoderConfig{SampleRate: audioRate, Channels: ch})
	if err != nil {
		return nil, err
	}
	buf := make([]int16, 5760*ch)
	var out []int16
	skip := int(r.PreSkip()) // campioni iniziali da scartare (ritardo del codificatore)
	for {
		pkt, _, err := r.ReadPacket()
		if err != nil {
			break
		}
		n, err := safeDecode(dec, pkt, buf)
		if err != nil || n <= 0 {
			continue // pacchetto rovinato: si salta, il resto si ascolta (e si trascrive) lo stesso
		}
		s := buf[:n*ch]
		if skip > 0 {
			d := min(skip, n)
			s = s[d*ch:]
			skip -= d
		}
		out = append(out, s...)
		if len(out)/ch > int(audioMaxLen/time.Second)*audioRate {
			break
		}
	}
	if len(out) == 0 {
		return nil, errors.New("audio vuoto o non leggibile")
	}
	return &audioClip{pcm: toStereoBytes(out, ch)}, nil
}

func decodeMP3(data []byte) (*audioClip, error) {
	d, err := mp3.NewDecoder(bytes.NewReader(data))
	if err != nil {
		return nil, err
	}
	raw, err := io.ReadAll(io.LimitReader(d, int64(audioMaxLen/time.Second)*int64(d.SampleRate())*audioFrame))
	if err != nil && len(raw) == 0 {
		return nil, err
	}
	return &audioClip{pcm: resampleStereo(raw, d.SampleRate())}, nil
}

func decodeWAV(data []byte) (*audioClip, error) {
	var ch, rate, bits int
	var pcm []byte
	for i := 12; i+8 <= len(data); {
		id, size := string(data[i:i+4]), int(binary.LittleEndian.Uint32(data[i+4:]))
		body := data[i+8 : min(len(data), i+8+size)]
		switch id {
		case "fmt ":
			if len(body) >= 16 {
				if binary.LittleEndian.Uint16(body) != 1 {
					return nil, errors.New("WAV non PCM")
				}
				ch, rate, bits = int(binary.LittleEndian.Uint16(body[2:])), int(binary.LittleEndian.Uint32(body[4:])), int(binary.LittleEndian.Uint16(body[14:]))
			}
		case "data":
			pcm = body
		}
		i += 8 + size + size%2
	}
	if bits != 16 || ch < 1 || ch > 2 || rate <= 0 || pcm == nil {
		return nil, errors.New("WAV non supportato")
	}
	s := make([]int16, len(pcm)/2)
	for i := range s {
		s[i] = int16(binary.LittleEndian.Uint16(pcm[2*i:]))
	}
	return &audioClip{pcm: resampleStereo(toStereoBytes(s, ch), rate)}, nil
}

// toStereoBytes: da campioni intercalati (mono o stereo) a byte s16le stereo.
func toStereoBytes(s []int16, ch int) []byte {
	frames := len(s) / ch
	out := make([]byte, frames*audioFrame)
	for i := 0; i < frames; i++ {
		l := s[i*ch]
		r := l
		if ch == 2 {
			r = s[i*ch+1]
		}
		binary.LittleEndian.PutUint16(out[i*4:], uint16(l))
		binary.LittleEndian.PutUint16(out[i*4+2:], uint16(r))
	}
	return out
}

// resampleStereo porta audio s16le stereo da rate a 48 kHz (interpolazione lineare).
func resampleStereo(in []byte, rate int) []byte {
	if rate == audioRate || rate <= 0 {
		return in
	}
	n := len(in) / audioFrame
	if n < 2 {
		return in
	}
	m := int(int64(n) * audioRate / int64(rate))
	out := make([]byte, m*audioFrame)
	get := func(i, c int) float64 { return float64(int16(binary.LittleEndian.Uint16(in[i*4+c*2:]))) }
	for j := 0; j < m; j++ {
		pos := float64(j) * float64(rate) / audioRate
		i := int(pos)
		if i >= n-1 {
			i = n - 2
		}
		t := pos - float64(i)
		for c := 0; c < 2; c++ {
			v := get(i, c)*(1-t) + get(i+1, c)*t
			binary.LittleEndian.PutUint16(out[j*4+c*2:], uint16(int16(v)))
		}
	}
	return out
}

// ---- riproduzione ----

// AudioState: come sta andando la riproduzione di un messaggio.
type AudioState struct {
	Loading, Playing bool
	Pos, Dur         time.Duration
	Err              string
}

var player struct {
	mu      sync.Mutex
	ctx     *oto.Context
	ctxErr  error
	once    sync.Once
	id      string // messaggio in riproduzione (o in pausa)
	p       *oto.Player
	r       *bytes.Reader
	clip    *audioClip
	loading map[string]bool
	errs    map[string]string
	cache   map[string]*audioClip
	order   []string
	onTick  func() // ridisegna le finestre mentre suona
	ticking bool
}

func audioContext() (*oto.Context, error) {
	player.once.Do(func() {
		ctx, ready, err := oto.NewContext(&oto.NewContextOptions{
			SampleRate: audioRate, ChannelCount: 2, Format: oto.FormatSignedInt16LE, ApplicationName: "Ping",
		})
		if err != nil {
			player.ctxErr = err
			return
		}
		<-ready
		player.ctx, player.ctxErr = ctx, ctx.Err()
	})
	return player.ctx, player.ctxErr
}

// AudioToggle avvia, mette in pausa o riprende l'audio del messaggio id. file scarica il
// file se serve; invalidate ridisegna le finestre.
func AudioToggle(id string, file func() (string, error), invalidate func()) {
	player.mu.Lock()
	if player.id == id && player.p != nil {
		if player.p.IsPlaying() {
			player.p.Pause()
		} else {
			if player.r.Len() == 0 && player.p.BufferedSize() == 0 { // era finito: da capo
				player.p.Seek(0, io.SeekStart)
			}
			player.p.Play()
			startTicker(invalidate)
		}
		player.mu.Unlock()
		invalidate()
		return
	}
	if player.loading == nil {
		player.loading, player.errs, player.cache = map[string]bool{}, map[string]string{}, map[string]*audioClip{}
	}
	if player.loading[id] {
		player.mu.Unlock()
		return
	}
	stopLocked()
	player.loading[id] = true
	delete(player.errs, id)
	clip := player.cache[id]
	player.mu.Unlock()
	invalidate()

	safeGo("audio", func() {
		var err error
		if clip == nil {
			var path string
			if path, err = file(); err == nil {
				clip, err = decodeAudioFile(path)
			}
		}
		var ctx *oto.Context
		if err == nil {
			ctx, err = audioContext()
		}
		player.mu.Lock()
		delete(player.loading, id)
		if err != nil {
			player.errs[id] = audioErrText(err)
			player.mu.Unlock()
			invalidate()
			return
		}
		if player.cache[id] == nil {
			player.cache[id] = clip
			player.order = append(player.order, id)
			if len(player.order) > audioCacheLen {
				delete(player.cache, player.order[0])
				player.order = player.order[1:]
			}
		}
		stopLocked()
		player.id, player.clip = id, clip
		player.r = bytes.NewReader(clip.pcm)
		player.p = ctx.NewPlayer(player.r)
		player.p.SetBufferSize(audioRate * audioFrame / 10) // 100 ms: pausa e salti reattivi
		player.p.Play()
		player.mu.Unlock()
		startTicker(invalidate)
		invalidate()
	})
}

func audioErrText(err error) string {
	switch {
	case errors.Is(err, errNoAudioDecoder):
		return T("formato non supportato")
	case err.Error() == "non connesso":
		return T("non collegato a WhatsApp")
	}
	return T("non riproducibile")
}

var errNoAudioDecoder = errors.New("nessun decoder per questo formato")

func stopLocked() {
	if player.p != nil {
		player.p.Pause()
		player.p.Close()
	}
	player.p, player.r, player.clip, player.id = nil, nil, nil, ""
}

// AudioStop ferma tutto (per esempio quando si chiude la finestra).
func AudioStop() {
	player.mu.Lock()
	stopLocked()
	player.mu.Unlock()
}

// AudioStopIf ferma l'audio se appartiene a uno dei messaggi indicati (chat chiusa).
func AudioStopIf(ids map[string]*rowTagT) {
	player.mu.Lock()
	defer player.mu.Unlock()
	if _, ok := ids[player.id]; ok && player.id != "" {
		stopLocked()
	}
}

// AudioSeek salta a una frazione (0..1) dell'audio in riproduzione.
func AudioSeek(id string, frac float64) {
	player.mu.Lock()
	defer player.mu.Unlock()
	if player.id != id || player.p == nil {
		return
	}
	frac = max(0, min(1, frac))
	off := int64(frac*float64(len(player.clip.pcm))) / audioFrame * audioFrame
	player.p.Seek(off, io.SeekStart)
	if cb := player.onTick; cb != nil {
		go startTicker(cb)
	}
}

// AudioStateOf: stato del lettore per il messaggio id.
func AudioStateOf(id string) AudioState {
	player.mu.Lock()
	defer player.mu.Unlock()
	st := AudioState{Loading: player.loading[id], Err: player.errs[id]}
	if c := player.cache[id]; c != nil {
		st.Dur = c.duration()
	}
	if player.id == id && player.p != nil {
		st.Playing = player.p.IsPlaying()
		played := int64(len(player.clip.pcm)) - int64(player.r.Len()) - int64(player.p.BufferedSize())
		st.Pos = time.Duration(max(0, played)/audioFrame) * time.Second / audioRate
		st.Dur = player.clip.duration()
	}
	return st
}

// startTicker ridisegna ~10 volte al secondo finché qualcosa suona. Si ferma dopo due
// controlli di fila senza audio (durante un salto il lettore si ferma per un attimo).
func startTicker(invalidate func()) {
	player.mu.Lock()
	player.onTick = invalidate
	if player.ticking {
		player.mu.Unlock()
		return
	}
	player.ticking = true
	player.mu.Unlock()
	go func() {
		t := time.NewTicker(100 * time.Millisecond)
		defer t.Stop()
		idle := 0
		for range t.C {
			player.mu.Lock()
			playing := player.p != nil && player.p.IsPlaying()
			cb := player.onTick
			if playing {
				idle = 0
			} else if idle++; idle >= 3 {
				player.ticking = false
				player.mu.Unlock()
				if cb != nil {
					cb()
				}
				return
			}
			player.mu.Unlock()
			if cb != nil {
				cb()
			}
		}
	}()
}

// safeDecode decodifica un pacchetto Opus; se il decodificatore va in errore su un pacchetto
// strano, quel pacchetto si salta invece di far fallire tutto il vocale.
func safeDecode(dec *gopus.Decoder, pkt []byte, buf []int16) (n int, err error) {
	defer func() {
		if r := recover(); r != nil {
			n, err = 0, fmt.Errorf("pacchetto opus non valido: %v", r)
		}
	}()
	return dec.DecodeInt16(pkt, buf)
}
