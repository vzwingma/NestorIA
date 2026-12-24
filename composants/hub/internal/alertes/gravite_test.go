package alertes

import "testing"

// E06 AD-12.
func TestGravite(t *testing.T) {
	for typ, attendu := range map[string]string{PileFaible: Alarme, PiDisque: Alarme, InternetCoupe: Erreur, "type_futur": Erreur} {
		if g := Gravite(typ); g != attendu {
			t.Errorf("%s : %s, attendu %s", typ, g, attendu)
		}
	}
}
