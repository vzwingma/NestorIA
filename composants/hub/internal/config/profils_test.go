package config

import (
	"crypto/sha256"
	"os"
	"path/filepath"
	"testing"
)

// E06 AD-10 : profils facultatifs, refusés s'ils sont faux.
func TestProfils(t *testing.T) {
	const bon = "profils:\n  - {id: 01a2b5c0-0000-7000-8000-000000000001, sujet: a, couleur: bleu}\n"
	cas := map[string]string{
		"couleur inconnue": "profils:\n  - {id: 01a2b5c0-0000-7000-8000-000000000001, sujet: a, couleur: vert}\n",
		"sans sujet":       "profils:\n  - {id: 01a2b5c0-0000-7000-8000-000000000001, couleur: bleu}\n",
		"sujet en double":  bon + "  - {id: 01a2b5c0-0000-7000-8000-000000000002, sujet: a, couleur: jaune}\n",
		"id invalide":      "profils:\n  - {id: a, sujet: a, couleur: bleu}\n",
		"champ inconnu":    "profils:\n  - {id: 01a2b5c0-0000-7000-8000-000000000001, sujet: a, couleur: bleu, nom: x}\n",
	}
	charger := func(contenu string) (*Config, error) {
		dir := t.TempDir()
		if contenu != "" {
			if err := os.WriteFile(filepath.Join(dir, FichierProfils), []byte(contenu), 0o600); err != nil {
				t.Fatal(err)
			}
		}
		cfg := &Config{}
		return cfg, chargerProfils(dir, cfg, sha256.New(), map[string]bool{}, map[string]bool{})
	}
	if cfg, err := charger(""); err != nil || len(cfg.Profils) != 0 {
		t.Fatalf("sans fichier : %v %v", cfg.Profils, err)
	}
	if cfg, err := charger(bon); err != nil || len(cfg.Profils) != 1 {
		t.Fatalf("fichier valide : %v %v", cfg.Profils, err)
	}
	for nom, contenu := range cas {
		if _, err := charger(contenu); err == nil {
			t.Errorf("%s : accepté", nom)
		}
	}
}

// E06 AD-11 : une place incomplète ou hors du plan est refusée.
func TestPlan(t *testing.T) {
	n := func(v int) *int { return &v }
	if _, err := lirePlan(n(0), n(0), n(100), n(100)); err != nil {
		t.Fatal(err)
	}
	for _, c := range [][4]*int{
		{nil, n(0), n(10), n(10)},
		{n(-1), n(0), n(10), n(10)},
		{n(0), n(0), n(0), n(10)},
		{n(95), n(0), n(10), n(10)},
		{n(0), n(95), n(10), n(10)},
	} {
		if _, err := lirePlan(c[0], c[1], c[2], c[3]); err == nil {
			t.Errorf("plan accepté : %v", c)
		}
	}
}
