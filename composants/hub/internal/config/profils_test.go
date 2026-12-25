package config

import (
	"crypto/sha256"
	"os"
	"path/filepath"
	"testing"

	"github.com/vzwingma/NestorIA/composants/hub/internal/modele"
)

// E06 AD-10 : et AD-61 : profils obligatoires, refusés s'ils sont faux.
func TestProfils(t *testing.T) {
	const bon = "profils:\n  - {id: 01a2b5c0-0000-7000-8000-000000000001, sujet: a, couleur: bleu, role: administrateur}\n"
	cas := map[string]string{
		"couleur inconnue":    "profils:\n  - {id: 01a2b5c0-0000-7000-8000-000000000001, sujet: a, couleur: vert, role: administrateur}\n",
		"sans sujet":          "profils:\n  - {id: 01a2b5c0-0000-7000-8000-000000000001, couleur: bleu, role: administrateur}\n",
		"sujet en double":     bon + "  - {id: 01a2b5c0-0000-7000-8000-000000000002, sujet: a, couleur: jaune, role: invite}\n",
		"id invalide":         "profils:\n  - {id: a, sujet: a, couleur: bleu, role: administrateur}\n",
		"champ inconnu":       "profils:\n  - {id: 01a2b5c0-0000-7000-8000-000000000001, sujet: a, couleur: bleu, role: administrateur, nom: x}\n",
		"sans rôle":           bon + "  - {id: 01a2b5c0-0000-7000-8000-000000000002, sujet: b, couleur: jaune}\n",
		"rôle inconnu":        bon + "  - {id: 01a2b5c0-0000-7000-8000-000000000002, sujet: b, couleur: jaune, role: enfant}\n",
		"sans administrateur": "profils:\n  - {id: 01a2b5c0-0000-7000-8000-000000000001, sujet: a, couleur: bleu, role: utilisateur}\n",
		"aucun profil":        "profils: []\n",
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
	if _, err := charger(""); err == nil {
		t.Fatal("sans fichier : accepté")
	}
	if cfg, err := charger(bon); err != nil || cfg.Profils.De("a").Role != modele.Administrateur || cfg.Profils.De("b").Role != modele.Invite {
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
