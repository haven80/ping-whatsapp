package main

import (
	"path/filepath"
	"testing"
	"time"
)

// Alla riaccensione la conferma "letto altrove" può arrivare prima dei messaggi:
// quelli più vecchi del punto di lettura devono comunque risultare già letti.
func TestReadMarkBeforeMessages(t *testing.T) {
	s, err := OpenStore(filepath.Join(t.TempDir(), "ping.db"))
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { s.db.Close() }) // su Windows un file aperto non si può cancellare
	chat := "393331112222@s.whatsapp.net"
	base := time.Unix(1_800_000_000, 0)
	add := func(id string, at time.Time) {
		s.AddMessage(&Message{Chat: chat, ID: id, Sender: chat, Time: at, Text: id, Kind: KText, Unread: true})
	}
	unread := func() int {
		for _, c := range s.Chats() {
			if c.JID == chat {
				return c.Unread
			}
		}
		return -1
	}
	s.EnsureChat(chat, "Prova", false)

	add("m1", base)                      // arrivato prima della conferma
	s.MarkReadUpTo(chat, base.Unix()+60) // letto sul telefono un minuto dopo
	add("m2", base.Add(30*time.Second))  // arrivato dopo la conferma, ma più vecchio: già letto
	add("m3", base.Add(5*time.Minute))   // scritto dopo la lettura: da leggere
	if n := unread(); n != 1 {
		t.Fatalf("non letti = %d, attesi 1 (solo m3)", n)
	}
	s.MarkReadUpTo(chat, base.Unix()+600)
	if n := unread(); n != 0 {
		t.Fatalf("non letti = %d dopo la seconda lettura, attesi 0", n)
	}
}

// Conferma "letto da me" con l'ID del messaggio ma senza orario utile: vale l'orario del
// messaggio, e anche i messaggi precedenti arrivati dopo risultano letti.
func TestReadByIDs(t *testing.T) {
	s, err := OpenStore(filepath.Join(t.TempDir(), "ping.db"))
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { s.db.Close() })
	chat := "393331112222@s.whatsapp.net"
	s.EnsureChat(chat, "Prova", false)
	base := time.Unix(1_800_000_000, 0)
	s.AddMessage(&Message{Chat: chat, ID: "b", Sender: chat, Time: base.Add(time.Minute), Text: "b", Kind: KText, Unread: true})
	ts := max(s.MaxMsgTime(chat, []string{"b"}), 0)
	s.MarkReadIDs(chat, []string{"b"})
	s.MarkReadUpTo(chat, ts)
	s.AddMessage(&Message{Chat: chat, ID: "a", Sender: chat, Time: base, Text: "a", Kind: KText, Unread: true}) // più vecchio, arriva dopo
	for _, c := range s.Chats() {
		if c.JID == chat && c.Unread != 0 {
			t.Fatalf("non letti = %d, attesi 0", c.Unread)
		}
	}
}
