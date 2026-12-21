package main

import "testing"

func TestSplitSpoilers(t *testing.T) {
	cases := []struct {
		in   string
		want []spoilerPart
	}{
		{"niente spoiler", nil},
		{"a || b", nil},         // un solo paio di barre
		{"vuoto |||| qui", nil}, // niente in mezzo
		{"||tutto||", []spoilerPart{{"tutto", true}}},
		{"il finale: ||muore|| 😭", []spoilerPart{{"il finale: ", false}, {"muore", true}, {" 😭", false}}},
		{"||a|| e ||b||", []spoilerPart{{"a", true}, {" e ", false}, {"b", true}}},
	}
	for _, c := range cases {
		got := splitSpoilers(c.in)
		if len(got) != len(c.want) {
			t.Fatalf("%q: %v, atteso %v", c.in, got, c.want)
		}
		for i := range got {
			if got[i] != c.want[i] {
				t.Fatalf("%q: %v, atteso %v", c.in, got, c.want)
			}
		}
	}
	if hideSpoilers("il finale: ||muore||") != "il finale: •••" {
		t.Fatal("anteprima sbagliata")
	}
	if stripSpoilers("a ||b|| c") != "a b c" {
		t.Fatal("testo svelato sbagliato")
	}
	if bar := []rune(spoilerBar("ab cd")); len(bar) != 5 || bar[2] != ' ' || bar[0] != spoilerGlyph {
		t.Fatal("barra sbagliata")
	}
	if previewOf(KText, "visto? ||finale||", "") == "visto? ||finale||" {
		t.Fatal("l'anteprima mostra lo spoiler")
	}
}
