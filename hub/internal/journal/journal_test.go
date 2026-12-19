package journal

import (
	"encoding/json"
	"os"
	"path/filepath"
	"strings"
	"testing"
)

// E01-REQ-08, INV-6 : chaque entrée est écrite en JSON Lines (0600) et relue
// après un redémarrage.
func TestFichierEtRelecture(t *testing.T) {
	chemin := filepath.Join(t.TempDir(), "journal.jsonl")
	j, err := Ouvrir(chemin, 3)
	if err != nil {
		t.Fatal(err)
	}
	for _, a := range []string{"a", "b", "c", "d"} {
		if err := j.Ecrire(Entree{Type: "commande", Auteur: &Auteur{Sujet: "s", Role: "admin"}, Origine: Origine{Canal: "locale"}, Nature: NatureHumain, Action: a, Resultat: ResultatSucces}); err != nil {
			t.Fatal(err)
		}
	}
	_ = j.Fermer()

	info, _ := os.Stat(chemin)
	if info.Mode().Perm() != 0o600 {
		t.Fatalf("permissions %v", info.Mode().Perm())
	}
	data, _ := os.ReadFile(chemin)
	lignes := strings.Split(strings.TrimSpace(string(data)), "\n")
	if len(lignes) != 4 {
		t.Fatalf("%d lignes", len(lignes))
	}
	var e Entree
	if err := json.Unmarshal([]byte(lignes[0]), &e); err != nil || e.Heure.IsZero() || e.Auteur.Sujet != "s" || e.Origine.Canal != "locale" || e.Nature != NatureHumain || e.Resultat != ResultatSucces {
		t.Fatalf("entrée %+v (%v)", e, err)
	}

	// Ligne tronquée par une coupure : ignorée à la relecture.
	f, _ := os.OpenFile(chemin, os.O_APPEND|os.O_WRONLY, 0o600)
	_, _ = f.WriteString(`{"heure":"2026-`)
	_ = f.Close()

	j2, err := Ouvrir(chemin, 3)
	if err != nil {
		t.Fatal(err)
	}
	defer j2.Fermer()
	d := j2.Dernieres(10)
	if len(d) != 3 || d[0].Action != "d" || d[2].Action != "b" {
		t.Fatalf("relecture %+v", d)
	}
}
