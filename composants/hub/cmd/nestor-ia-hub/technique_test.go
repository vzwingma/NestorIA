package main

import (
	"log/slog"
	"testing"
)

func TestTechniqueADistance(t *testing.T) { // E06-REQ-51
	for valeur, attendu := range map[string]bool{"oui": true, "non": false, "": false, "1": false} {
		t.Setenv("NESTOR_IA_DISTANT_TECHNIQUE", valeur)
		if recu := techniqueADistance(slog.New(slog.DiscardHandler)); recu != attendu {
			t.Errorf("%q : %v, attendu %v", valeur, recu, attendu)
		}
	}
}
