package main

import (
	"reflect"
	"testing"
)

// Tutti gli elenchi (map) della chat devono essere pronti, in entrambi i modi di crearla:
// una map dimenticata manda in errore la chat (successo con gli spoiler nella finestra unica).
func TestChatStateMaps(t *testing.T) {
	cw := &chatWin{}
	cw.initState()
	v := reflect.ValueOf(cw).Elem()
	lazy := map[string]bool{"elemH": true, "rowOps": true, "ghostOps": true, "audioTags": true, "audioW": true, "rich": true, "pollOpen": true} // create al primo uso
	for i := 0; i < v.NumField(); i++ {
		f := v.Type().Field(i)
		if f.Type.Kind() == reflect.Map && v.Field(i).IsNil() && !lazy[f.Name] {
			t.Errorf("la map %s della chat non è inizializzata in initState", f.Name)
		}
	}
}
