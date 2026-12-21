package main

// Spazio occupato da Ping sul PC e pulizia degli allegati scaricati (Opzioni › Archivio).
// Gli allegati si riscaricano da WhatsApp quando servono: svuotare la cartella è sicuro.

import (
	"io/fs"
	"os"
	"path/filepath"
	"strings"
	"sync"
	"time"
)

// StorageInfo: quanto occupa ogni parte della cartella dei dati.
type StorageInfo struct {
	Media, Avatars, Messages, Whisper int64
	Ready                             bool // calcolato almeno una volta
}

var storage = struct {
	sync.Mutex
	info     StorageInfo
	busy     bool
	clearing bool
}{}

// MediaDir: la cartella degli allegati scaricati (foto, video, vocali, documenti, sticker).
func (b *Backend) MediaDir() string {
	dir := filepath.Join(b.dir, "media")
	os.MkdirAll(dir, 0o755)
	return dir
}

func dirSize(dir string) int64 {
	var n int64
	filepath.WalkDir(dir, func(_ string, d fs.DirEntry, err error) error {
		if err == nil && !d.IsDir() {
			if fi, err := d.Info(); err == nil {
				n += fi.Size()
			}
		}
		return nil
	})
	return n
}

func fileSize(p string) int64 {
	if fi, err := os.Stat(p); err == nil {
		return fi.Size()
	}
	return 0
}

// Storage: l'ultimo calcolo dello spazio; refresh lo rifà in sottofondo (poi chiama done).
func (b *Backend) Storage(refresh bool, done func()) (StorageInfo, bool) {
	storage.Lock()
	info, busy := storage.info, storage.busy || storage.clearing
	if refresh && !busy {
		storage.busy = true
		busy = true
		go func() {
			var s StorageInfo
			s.Media = dirSize(filepath.Join(b.dir, "media"))
			s.Avatars = dirSize(filepath.Join(b.dir, "avatars"))
			for _, f := range []string{"ping.db", "ping.db-wal", "ping.db-shm"} {
				s.Messages += fileSize(filepath.Join(b.dir, f))
			}
			s.Whisper = dirSize(filepath.Join(b.dir, "whisper"))
			s.Ready = true
			storage.Lock()
			storage.info, storage.busy = s, false
			storage.Unlock()
			if done != nil {
				done()
			}
		}()
	}
	storage.Unlock()
	return info, busy
}

// ClearMedia svuota la cartella degli allegati. Restano gli allegati appena incollati e non
// ancora inviati, e quelli aperti in questo momento (Windows non lascia cancellarli).
func (b *Backend) ClearMedia(done func()) {
	storage.Lock()
	if storage.clearing {
		storage.Unlock()
		return
	}
	storage.clearing = true
	storage.Unlock()
	go func() {
		dir := filepath.Join(b.dir, "media")
		entries, _ := os.ReadDir(dir)
		for _, e := range entries {
			if e.IsDir() {
				continue
			}
			if fi, err := e.Info(); err == nil && strings.HasPrefix(e.Name(), "incollata_") && time.Since(fi.ModTime()) < time.Hour {
				continue // forse è ancora nella barra degli allegati da inviare
			}
			os.Remove(filepath.Join(dir, e.Name()))
		}
		storage.Lock()
		storage.clearing = false
		storage.Unlock()
		b.Storage(true, done)
	}()
}
