package main

import (
	"os"
	"testing"
)

// Prova reale (rete): PING_NET_TEST=1 go test -run TestPreviewNet -v
func TestPreviewNet(t *testing.T) {
	if os.Getenv("PING_NET_TEST") == "" {
		t.Skip("serve la rete")
	}
	for _, u := range []string{
		"https://www.youtube.com/watch?v=dQw4w9WgXcQ",
		"https://youtu.be/dQw4w9WgXcQ",
		"https://www.youtube.com/shorts/aqz-KE-bpKQ",
		"https://vimeo.com/76979871",
		"https://open.spotify.com/track/4cOdK2wGLETKBW3PvgPWqT",
		"https://x.com/NASA/status/1800000000000000000",
	} {
		p, err := fetchPreview(u)
		if err != nil {
			t.Logf("%s: errore %v", u, err)
			continue
		}
		t.Logf("%s\n   titolo: %q\n   desc: %q\n   miniatura: %d byte", u, p.Title, p.Desc, len(p.Thumb))
	}
}
