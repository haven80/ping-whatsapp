package main

// Trascrizione dei vocali con Whisper (whisper.cpp), tutta sul PC.
//
// Il motore (whisper-cli, pochi MB) è incorporato in Ping nelle build ufficiali e viene
// estratto nella cartella dei dati solo quando serve. Il modello di riconoscimento, che pesa
// da 60 a 540 MB, NON si scarica mai da solo: solo dopo che l'utente l'ha chiesto.

import (
	"bytes"
	"context"
	"crypto/sha256"
	"encoding/binary"
	"encoding/hex"
	"errors"
	"fmt"
	"io"
	"net/http"
	"os"
	"os/exec"
	"path/filepath"
	"runtime"
	"strings"
	"sync"
	"time"
)

// WhisperModel: un modello scaricabile (versioni compresse: stessa qualità, meno spazio).
type WhisperModel struct {
	ID, Name, File, SHA string
	Size                int64
	Desc                string // in italiano: passa da T()
}

// Revisione fissa del repository ufficiale dei modelli: il file non può cambiare sotto ai piedi.
const whisperModelBase = "https://huggingface.co/ggerganov/whisper.cpp/resolve/5359861c739e955e79d9a303bcbc70fb988958b1/"

var whisperModels = []WhisperModel{
	{ID: "base", Name: "Base", File: "ggml-base-q5_1.bin", Size: 59707625,
		SHA:  "422f1ae452ade6f30a004d7e5c6a43195e4433bc370bf23fac9cc591f01a8898",
		Desc: "Il più leggero: va bene per i vocali chiari"},
	{ID: "small", Name: "Small", File: "ggml-small-q5_1.bin", Size: 190085487,
		SHA:  "ae85e4a935d7a567bd102fe55afc16bb595bdb618e11b2fc7591bc08120411bb",
		Desc: "Consigliato: preciso e veloce"},
	{ID: "medium", Name: "Medium", File: "ggml-medium-q5_0.bin", Size: 539212467,
		SHA:  "19fea4b380c3a618ec4723c3eef2eb785ffba0d0538cf43f8f235e7b3b34220f",
		Desc: "Il più preciso, anche con rumore e accenti, ma più lento"},
}

func whisperModelByID(id string) WhisperModel {
	for _, m := range whisperModels {
		if m.ID == id {
			return m
		}
	}
	return whisperModels[1] // Small
}

// stato di una trascrizione
const (
	trNone = iota
	trQueued
	trRunning
	trDone
	trFailed
)

type trJob struct {
	chat, id string
	file     func() (string, error)
}

var trs = struct {
	sync.Mutex
	dir   string
	store *Store
	inv   func() // ridisegna le finestre

	// download del modello
	dlModel    string
	dlDone     int64
	dlErr      string
	dlCancel   context.CancelFunc
	installed  map[string]bool // modelli presenti (verificati una volta)
	checkedDir bool

	// trascrizioni
	state   map[string]int    // chat/id -> stato
	errs    map[string]string // chat/id -> errore
	text    map[string]string // cache dei testi già letti dall'archivio
	miss    map[string]bool   // vocali già cercati nell'archivio senza trovare il testo
	queue   []trJob
	busy    bool
	started map[string]time.Time // inizio della trascrizione in corso
}{state: map[string]int{}, errs: map[string]string{}, text: map[string]string{}, miss: map[string]bool{}, installed: map[string]bool{}, started: map[string]time.Time{}}

// initTranscribe va chiamata all'avvio, con la cartella dei dati.
func initTranscribe(dir string, store *Store, invalidate func()) {
	trs.Lock()
	trs.dir, trs.store, trs.inv = filepath.Join(dir, "whisper"), store, invalidate
	trs.Unlock()
	if store != nil {
		store.db.Exec(`CREATE TABLE IF NOT EXISTS transcripts(chat TEXT NOT NULL, id TEXT NOT NULL,
  text TEXT NOT NULL, model TEXT NOT NULL DEFAULT '', ts INTEGER NOT NULL DEFAULT 0, PRIMARY KEY(chat, id))`)
	}
}

func trKey(chat, id string) string { return chat + "/" + id }

func trInvalidate() {
	if trs.inv != nil {
		trs.inv()
	}
}

// ---- motore ----

// TranscribeAvailable: questa build di Ping sa trascrivere?
func TranscribeAvailable() bool { return len(whisperEngine) > 0 || os.Getenv("PING_WHISPER") != "" }

// enginePath estrae il motore incorporato (solo se manca o è cambiato) e ne restituisce il percorso.
func enginePath() (string, error) {
	if p := os.Getenv("PING_WHISPER"); p != "" { // per le prove: un whisper-cli già installato
		return p, nil
	}
	if len(whisperEngine) == 0 {
		return "", errors.New("questa versione di Ping non include il motore di trascrizione")
	}
	name := "whisper-cli"
	if runtime.GOOS == "windows" {
		name += ".exe"
	}
	path := filepath.Join(trs.dir, name)
	if old, err := os.ReadFile(path); err == nil && bytes.Equal(old, whisperEngine) {
		return path, nil
	}
	os.MkdirAll(trs.dir, 0o755)
	tmp := path + ".tmp"
	if err := os.WriteFile(tmp, whisperEngine, 0o755); err != nil {
		return "", err
	}
	os.Remove(path)
	if err := os.Rename(tmp, path); err != nil {
		return "", err
	}
	return path, nil
}

// ---- modello ----

func modelPath(m WhisperModel) string { return filepath.Join(trs.dir, m.File) }

// ModelInstalled: il modello è sul PC e integro? (lo SHA si controlla una volta per avvio)
func ModelInstalled(id string) bool {
	m := whisperModelByID(id)
	trs.Lock()
	ok, seen := trs.installed[m.ID]
	trs.Unlock()
	if seen {
		return ok
	}
	ok = false
	if st, err := os.Stat(modelPath(m)); err == nil && st.Size() == m.Size {
		ok = fileSHA(modelPath(m)) == m.SHA
	}
	trs.Lock()
	trs.installed[m.ID] = ok
	trs.Unlock()
	return ok
}

func fileSHA(path string) string {
	f, err := os.Open(path)
	if err != nil {
		return ""
	}
	defer f.Close()
	h := sha256.New()
	io.Copy(h, f)
	return hex.EncodeToString(h.Sum(nil))
}

// ModelDownload: stato del download (modello, byte scaricati, errore).
func ModelDownload() (model string, done int64, errText string) {
	trs.Lock()
	defer trs.Unlock()
	return trs.dlModel, trs.dlDone, trs.dlErr
}

// StartModelDownload scarica il modello scelto. Se era già iniziato, riprende da dove era arrivato.
// onDone parte quando il modello è pronto.
func StartModelDownload(id string, onDone func()) {
	m := whisperModelByID(id)
	trs.Lock()
	if trs.dlModel != "" {
		trs.Unlock()
		return
	}
	ctx, cancel := context.WithCancel(context.Background())
	trs.dlModel, trs.dlDone, trs.dlErr, trs.dlCancel = m.ID, 0, "", cancel
	trs.Unlock()
	trInvalidate()
	safeGo("download modello whisper", func() {
		err := downloadModel(ctx, m)
		trs.Lock()
		trs.dlModel, trs.dlCancel = "", nil
		if err != nil {
			if ctx.Err() == nil {
				trs.dlErr = err.Error()
			}
		} else {
			trs.installed[m.ID] = true
			// un modello solo alla volta: gli altri si eliminano per liberare spazio
			for _, o := range whisperModels {
				if o.ID != m.ID {
					os.Remove(modelPath(o))
					os.Remove(modelPath(o) + ".part")
					trs.installed[o.ID] = false
				}
			}
		}
		trs.Unlock()
		cancel()
		trInvalidate()
		if err == nil && onDone != nil {
			onDone()
		}
	})
}

// CancelModelDownload ferma il download (il file parziale resta, per riprendere dopo).
func CancelModelDownload() {
	trs.Lock()
	if trs.dlCancel != nil {
		trs.dlCancel()
	}
	trs.Unlock()
}

// DeleteModel toglie il modello dal PC.
func DeleteModel(id string) {
	m := whisperModelByID(id)
	os.Remove(modelPath(m))
	os.Remove(modelPath(m) + ".part")
	trs.Lock()
	trs.installed[m.ID] = false
	trs.Unlock()
	trInvalidate()
}

func downloadModel(ctx context.Context, m WhisperModel) error {
	os.MkdirAll(trs.dir, 0o755)
	part := modelPath(m) + ".part"
	base := whisperModelBase
	if b := os.Getenv("PING_WHISPER_URL"); b != "" { // per le prove
		base = b
	}
	f, err := os.OpenFile(part, os.O_CREATE|os.O_RDWR, 0o644)
	if err != nil {
		return err
	}
	defer f.Close()
	have, _ := f.Seek(0, io.SeekEnd)
	if have > m.Size {
		f.Truncate(0)
		have, _ = f.Seek(0, io.SeekStart)
	}
	if have < m.Size {
		req, _ := http.NewRequestWithContext(ctx, "GET", base+m.File, nil)
		req.Header.Set("User-Agent", "Ping/"+Version)
		if have > 0 {
			req.Header.Set("Range", fmt.Sprintf("bytes=%d-", have))
		}
		resp, err := (&http.Client{Timeout: 0}).Do(req)
		if err != nil {
			return errors.New("download non riuscito, controlla la connessione")
		}
		defer resp.Body.Close()
		switch {
		case resp.StatusCode == http.StatusPartialContent:
		case resp.StatusCode == 200: // il server non riprende: si ricomincia
			f.Truncate(0)
			f.Seek(0, io.SeekStart)
			have = 0
		default:
			return fmt.Errorf("download non riuscito (%s)", resp.Status)
		}
		buf := make([]byte, 256<<10)
		last := time.Now()
		for {
			n, rerr := resp.Body.Read(buf)
			if n > 0 {
				if _, err := f.Write(buf[:n]); err != nil {
					return errors.New("spazio su disco insufficiente")
				}
				have += int64(n)
				if have > m.Size {
					return errors.New("file più grande del previsto")
				}
			}
			if time.Since(last) > 200*time.Millisecond || rerr != nil {
				last = time.Now()
				trs.Lock()
				trs.dlDone = have
				trs.Unlock()
				trInvalidate()
			}
			if rerr == io.EOF {
				break
			}
			if rerr != nil {
				return errors.New("download interrotto")
			}
		}
	}
	f.Close()
	if fileSHA(part) != m.SHA {
		os.Remove(part)
		return errors.New("il file scaricato non è quello previsto")
	}
	return os.Rename(part, modelPath(m))
}

// ---- trascrizioni ----

// Transcript: testo già pronto, oppure lo stato della trascrizione di quel vocale.
func Transcript(chat, id string) (text string, state int, errText string) {
	k := trKey(chat, id)
	trs.Lock()
	if t, ok := trs.text[k]; ok {
		trs.Unlock()
		return t, trDone, ""
	}
	st, e := trs.state[k], trs.errs[k]
	store := trs.store
	trs.Unlock()
	if st != trNone {
		return "", st, e
	}
	trs.Lock()
	miss := trs.miss[k]
	trs.Unlock()
	if store != nil && !miss { // l'archivio si interroga una volta sola per vocale
		var t string
		if store.db.QueryRow(`SELECT text FROM transcripts WHERE chat=? AND id=?`, chat, id).Scan(&t) == nil {
			trs.Lock()
			trs.text[k] = t
			trs.Unlock()
			return t, trDone, ""
		}
		trs.Lock()
		trs.miss[k] = true
		trs.Unlock()
	}
	return "", trNone, ""
}

// QueueTranscript mette il vocale in coda (uno alla volta, per non occupare tutto il PC).
func QueueTranscript(chat, id string, file func() (string, error)) {
	k := trKey(chat, id)
	trs.Lock()
	if st := trs.state[k]; st == trQueued || st == trRunning {
		trs.Unlock()
		return
	}
	trs.state[k] = trQueued
	delete(trs.errs, k)
	trs.queue = append(trs.queue, trJob{chat, id, file})
	start := !trs.busy
	trs.busy = true
	trs.Unlock()
	trInvalidate()
	if start {
		safeGo("trascrizione", trWorker)
	}
}

func trWorker() {
	defer func() { // qualunque cosa succeda, la coda non resta "occupata" per sempre
		trs.Lock()
		trs.busy = false
		again := len(trs.queue) > 0
		if again {
			trs.busy = true
		}
		trs.Unlock()
		if again {
			safeGo("trascrizione", trWorker)
		}
	}()
	for {
		trs.Lock()
		if len(trs.queue) == 0 {
			trs.Unlock()
			return
		}
		j := trs.queue[0]
		trs.queue = trs.queue[1:]
		k := trKey(j.chat, j.id)
		trs.state[k] = trRunning
		trs.started[k] = time.Now()
		trs.Unlock()
		trInvalidate()

		text, model, err := runJob(j)
		trs.Lock()
		delete(trs.started, k)
		if err != nil {
			trs.state[k], trs.errs[k] = trFailed, err.Error()
		} else {
			trs.state[k], trs.text[k] = trDone, text
			if trs.store != nil {
				trs.store.db.Exec(`INSERT OR REPLACE INTO transcripts(chat, id, text, model, ts) VALUES(?,?,?,?,?)`,
					j.chat, j.id, text, model, time.Now().Unix())
			}
		}
		trs.Unlock()
		trInvalidate()
	}
}

// runJob trascrive un vocale al riparo: un errore imprevisto diventa "non riuscita" e, se
// qualcosa si blocca, dopo il tempo massimo la coda passa avanti comunque.
func runJob(j trJob) (text, model string, err error) {
	type res struct {
		text, model string
		err         error
	}
	ch := make(chan res, 1)
	go func() {
		defer func() {
			if r := recover(); r != nil {
				logHandled("trascrizione", r)
				ch <- res{err: errors.New("trascrizione non riuscita")}
			}
		}()
		t, m, e := transcribeOne(j)
		ch <- res{t, m, e}
	}()
	select {
	case r := <-ch:
		return r.text, r.model, r.err
	case <-time.After(trJobLimit + 30*time.Second):
		logHandled("trascrizione", fmt.Errorf("vocale %s bloccato oltre il tempo massimo", j.id))
		return "", "", errors.New("trascrizione troppo lunga, riprova")
	}
}

// TranscribeElapsed: da quanto si sta trascrivendo il vocale (0 se non è in corso).
func TranscribeElapsed(chat, id string) time.Duration {
	trs.Lock()
	defer trs.Unlock()
	if t, ok := trs.started[trKey(chat, id)]; ok {
		return time.Since(t)
	}
	return 0
}

const (
	trFileLimit = 2 * time.Minute // per avere il file audio (anche riscaricandolo)
	trJobLimit  = 5 * time.Minute // per l'intera trascrizione
)

// trSettings: modello e lingua scelti (li imposta l'interfaccia).
var trSettings = struct {
	sync.Mutex
	model, lang string
}{}

func setTranscribeSettings(model, lang string) {
	trSettings.Lock()
	trSettings.model, trSettings.lang = model, lang
	trSettings.Unlock()
}

func transcribeOne(j trJob) (string, string, error) {
	trSettings.Lock()
	m, lang := whisperModelByID(trSettings.model), trSettings.lang
	trSettings.Unlock()
	if !ModelInstalled(m.ID) {
		return "", "", errors.New("modello di trascrizione non scaricato")
	}
	engine, err := enginePath()
	if err != nil {
		return "", "", err
	}
	type fileRes struct {
		path string
		err  error
	}
	fch := make(chan fileRes, 1)
	go func() {
		defer func() {
			if r := recover(); r != nil {
				logHandled("trascrizione: file audio", r)
				fch <- fileRes{err: errors.New("contenuto non disponibile")}
			}
		}()
		p, e := j.file()
		fch <- fileRes{p, e}
	}()
	var src string
	select {
	case r := <-fch:
		if r.err != nil {
			return "", "", r.err
		}
		src = r.path
	case <-time.After(trFileLimit):
		return "", "", errors.New("il vocale non si riesce a scaricare, riprova")
	}
	clip, err := decodeAudioFile(src)
	if err != nil {
		return "", "", err
	}
	wav := filepath.Join(os.TempDir(), fmt.Sprintf("ping-tr-%d.wav", time.Now().UnixNano()))
	if err := os.WriteFile(wav, wav16kMono(clip.pcm), 0o600); err != nil {
		return "", "", err
	}
	defer os.Remove(wav)
	if lang == "" {
		lang = "auto"
	}
	threads := min(8, max(1, runtime.NumCPU()-1))
	ctx, cancel := context.WithTimeout(context.Background(), trJobLimit)
	defer cancel()
	cmd := exec.CommandContext(ctx, engine, "-m", modelPath(m), "-f", wav, "-l", lang,
		"-t", fmt.Sprint(threads), "-nt", "-np",
		"-nf") // niente ripetizioni a temperatura più alta: su audio rumoroso moltiplicavano il tempo
	lowPriority(cmd)
	var out, errb bytes.Buffer
	cmd.Stdout, cmd.Stderr = &out, &errb
	t0 := time.Now()
	err = cmd.Start()
	if err == nil {
		afterStart(cmd)
		err = cmd.Wait()
	}
	if err != nil {
		// Su Windows un motore fermato per tempo scaduto esce con "exit status 1" e nessun
		// messaggio: lo si dice chiaro, così nel registro si capisce cosa è successo.
		why := fmt.Sprintf("%v dopo %s, modello %s, %d thread, audio %.0f s", err,
			time.Since(t0).Round(time.Second), m.ID, threads, clip.duration().Seconds())
		if ctx.Err() != nil {
			why = "motore fermato per tempo scaduto: " + why
		}
		logHandled("trascrizione", fmt.Errorf("%s: %s", why, lastLines(errb.String(), 3)))
		if ctx.Err() != nil {
			return "", "", errors.New("trascrizione troppo lunga, riprova")
		}
		return "", "", errors.New("trascrizione non riuscita")
	}
	text := cleanTranscript(out.String())
	if text == "" {
		text = "…"
	}
	return text, m.ID, nil
}

// cleanTranscript mette insieme le righe e toglie gli spazi in più.
func cleanTranscript(s string) string {
	var parts []string
	for _, l := range strings.Split(s, "\n") {
		if l = strings.TrimSpace(l); l != "" {
			parts = append(parts, l)
		}
	}
	return strings.Join(parts, " ")
}

// wav16kMono converte il PCM di Ping (48 kHz, stereo, 16 bit) nel WAV che vuole Whisper (16 kHz, mono).
func wav16kMono(pcm []byte) []byte {
	frames := len(pcm) / 4
	n := frames / 3
	out := make([]byte, 44+n*2)
	for i := 0; i < n; i++ {
		var sum int
		for k := 0; k < 3; k++ { // media di 3 campioni: filtro e riduzione in un colpo
			f := (i*3 + k) * 4
			l := int(int16(binary.LittleEndian.Uint16(pcm[f:])))
			r := int(int16(binary.LittleEndian.Uint16(pcm[f+2:])))
			sum += l + r
		}
		binary.LittleEndian.PutUint16(out[44+i*2:], uint16(int16(sum/6)))
	}
	copy(out[0:], "RIFF")
	binary.LittleEndian.PutUint32(out[4:], uint32(36+n*2))
	copy(out[8:], "WAVEfmt ")
	binary.LittleEndian.PutUint32(out[16:], 16)
	binary.LittleEndian.PutUint16(out[20:], 1) // PCM
	binary.LittleEndian.PutUint16(out[22:], 1) // mono
	binary.LittleEndian.PutUint32(out[24:], 16000)
	binary.LittleEndian.PutUint32(out[28:], 32000)
	binary.LittleEndian.PutUint16(out[32:], 2)
	binary.LittleEndian.PutUint16(out[34:], 16)
	copy(out[36:], "data")
	binary.LittleEndian.PutUint32(out[40:], uint32(n*2))
	return out
}

// lastLines: le ultime n righe non vuote (per il registro degli errori).
func lastLines(s string, n int) string {
	var keep []string
	for _, l := range strings.Split(s, "\n") {
		if l = strings.TrimSpace(l); l != "" {
			keep = append(keep, l)
		}
	}
	if len(keep) > n {
		keep = keep[len(keep)-n:]
	}
	if len(keep) == 0 {
		return "(nessun messaggio dal motore)"
	}
	return strings.Join(keep, " | ")
}
