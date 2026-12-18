package main

import (
	"os"
	"path/filepath"
	"regexp"
	"strconv"
	"testing"
)

// Ogni testo passato a T(…) deve avere la traduzione inglese.
func TestEnglishComplete(t *testing.T) {
	re := regexp.MustCompile(`\bT\(("(?:[^"\\]|\\.)*")\)`)
	files, _ := filepath.Glob("*.go")
	n := 0
	for _, f := range files {
		src, err := os.ReadFile(f)
		if err != nil {
			t.Fatal(err)
		}
		for _, m := range re.FindAllSubmatch(src, -1) {
			s, err := strconv.Unquote(string(m[1]))
			if err != nil {
				continue
			}
			n++
			if _, ok := english[s]; !ok {
				t.Errorf("%s: manca la traduzione inglese di %q", f, s)
			}
		}
	}
	if n < 200 {
		t.Errorf("trovati solo %d testi da tradurre", n)
	}
}

func TestLangSwitch(t *testing.T) {
	defer setLang("it")
	setLang("en")
	if T("Annulla") != "Cancel" || trStored("Messaggio vocale · 0:42") != "Voice message · 0:42" {
		t.Fatal("inglese non applicato")
	}
	setLang("it")
	if T("Annulla") != "Annulla" || trStored("Voice message") != "Messaggio vocale" {
		t.Fatal("italiano non applicato")
	}
}
