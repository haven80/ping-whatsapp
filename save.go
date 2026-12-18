package main

import (
	"io"
	"os"
	"path/filepath"
	"strings"
	"time"
)

// downloadsDir: la cartella Download dell'utente (o la home se non c'è).
func downloadsDir() string {
	home, _ := os.UserHomeDir()
	for _, d := range []string{xdgDownloads(home), filepath.Join(home, "Downloads"), filepath.Join(home, "Scaricati")} {
		if d == "" {
			continue
		}
		if st, err := os.Stat(d); err == nil && st.IsDir() {
			return d
		}
	}
	return home
}

// xdgDownloads legge la cartella Download configurata su Linux (user-dirs.dirs).
func xdgDownloads(home string) string {
	data, err := os.ReadFile(filepath.Join(home, ".config", "user-dirs.dirs"))
	if err != nil {
		return ""
	}
	for _, l := range strings.Split(string(data), "\n") {
		if v, ok := strings.CutPrefix(strings.TrimSpace(l), "XDG_DOWNLOAD_DIR="); ok {
			return strings.ReplaceAll(strings.Trim(v, `"`), "$HOME", home)
		}
	}
	return ""
}

// canSave: il messaggio ha un allegato da salvare?
func canSave(m *Message) bool {
	switch m.Kind {
	case KImage, KVideo, KAudio, KDoc, KSticker:
		return !m.Deleted
	}
	return false
}

// saveName: nome proposto per salvare l'allegato.
func saveName(m *Message, src string) string {
	if m.Kind == KDoc && m.FileName != "" {
		return m.FileName
	}
	kind := map[string]string{KImage: T("Foto"), KVideo: T("Video"), KAudio: T("Audio"), KSticker: T("Sticker")}[m.Kind]
	if m.Kind == KVideo && m.Extra.GIF {
		kind = "GIF"
	}
	if m.Kind == KAudio && strings.Contains(m.Text, "vocale") {
		kind = T("Vocale")
	}
	ext := filepath.Ext(src)
	if ext == "" || ext == ".bin" {
		ext = map[string]string{KImage: ".jpg", KVideo: ".mp4", KAudio: ".ogg", KSticker: ".webp"}[m.Kind]
	}
	return T("Ping ") + kind + " " + m.Time.Local().Format("2006-01-02 15.04.05") + ext
}

// saveAttachment: scarica (se serve) l'allegato e lo copia dove sceglie l'utente.
func (cw *chatWin) saveAttachment(m *Message) {
	msg, owner, be := *m, cw.owner(), cw.u.be
	safeGo("salva allegato", func() {
		src, err := be.MediaFile(msg.Chat, msg.ID)
		if err != nil {
			cw.showNotice(T("Allegato non disponibile: ") + T(err.Error()))
			return
		}
		name := saveName(&msg, src)
		ext := strings.ToLower(filepath.Ext(name))
		filter := T("Tutti i file|*.*")
		if ext != "" {
			filter = T("File ") + strings.ToUpper(strings.TrimPrefix(ext, ".")) + "|*" + ext + "|" + filter
		}
		dst := SaveFile(owner, T("Salva con nome"), name, filter)
		if dst == "" {
			return
		}
		if err := copyFile(src, dst); err != nil {
			cw.showNotice(T("Non salvato: ") + T(err.Error()))
			return
		}
		cw.notify(T("Salvato: ")+filepath.Base(dst), true)
	})
}

func copyFile(src, dst string) error {
	in, err := os.Open(src)
	if err != nil {
		return err
	}
	defer in.Close()
	tmp := dst + ".part"
	out, err := os.Create(tmp)
	if err != nil {
		return err
	}
	if _, err := io.Copy(out, in); err != nil {
		out.Close()
		os.Remove(tmp)
		return err
	}
	if err := out.Close(); err != nil {
		os.Remove(tmp)
		return err
	}
	os.Remove(dst)
	if err := os.Rename(tmp, dst); err != nil {
		return err
	}
	now := time.Now()
	os.Chtimes(dst, now, now)
	return nil
}
