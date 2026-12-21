package journal

import (
	"errors"
	"os"
	"path/filepath"
	"strings"
	"testing"
	"unicode/utf8"
)

func ouvrir(t *testing.T, chemin string, capacite int) *Journal {
	t.Helper()
	j, err := Ouvrir(chemin, capacite)
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { _ = j.Fermer() })
	return j
}

func actions(j *Journal) string {
	var l []string
	for _, e := range j.Dernieres(100) {
		l = append(l, e.Action)
	}
	return strings.Join(l, ",")
}

// E01-REQ-63 : 200 caractères au plus pour tout texte venu d'un client.
func TestTextesBornes(t *testing.T) {
	j := ouvrir(t, "", 5)
	long := strings.Repeat("é", 5000)
	if err := j.Ecrire(Entree{Action: long, Motif: long, EquipementID: long, Capacite: long, Valeur: long}); err != nil {
		t.Fatal(err)
	}
	e := j.Dernieres(1)[0]
	for nom, s := range map[string]string{"action": e.Action, "motif": e.Motif, "equipementId": e.EquipementID, "capacite": e.Capacite, "valeur": e.Valeur.(string)} {
		if n := utf8.RuneCountInString(s); n != 200 || !utf8.ValidString(s) {
			t.Errorf("%s : %d caractères", nom, n)
		}
	}
	if s := strings.Repeat("é", 200); tronquer(s) != s {
		t.Error("texte de 200 caractères modifié")
	}
}

// E01-REQ-64 : la ligne coupée est ignorée et l'entrée suivante reste lisible.
func TestLigneCoupeePuisEntree(t *testing.T) {
	chemin := filepath.Join(t.TempDir(), "journal.jsonl")
	if err := os.WriteFile(chemin, []byte(`{"action":"a"}`+"\n"+`{"heure":"2026-`), 0o600); err != nil {
		t.Fatal(err)
	}
	j := ouvrir(t, chemin, 10)
	if err := j.Ecrire(Entree{Action: "b"}); err != nil {
		t.Fatal(err)
	}
	if got := actions(ouvrir(t, chemin, 10)); got != "b,a" {
		t.Fatalf("relecture %q", got)
	}
}

// E01-REQ-65, AD-14 : une entrée en échec est gardée, bloque les commandes,
// puis s'écrit avant les suivantes.
func TestEntreeEnEchecReecrite(t *testing.T) {
	dir := t.TempDir()
	chemin := filepath.Join(dir, "journal.jsonl")
	j := ouvrir(t, chemin, 2)
	if err := j.Pret(); err != nil {
		t.Fatal(err)
	}
	// Panne : descripteur fermé et chemin remplacé par un dossier.
	_ = j.f.Close()
	if err := os.Rename(chemin, chemin+".avant"); err != nil {
		t.Fatal(err)
	}
	if err := os.Mkdir(chemin, 0o700); err != nil {
		t.Fatal(err)
	}
	for _, e := range []Entree{
		{Action: "a", Resultat: ResultatSucces},
		{Action: "b", Resultat: ResultatRefus},
		{Action: "c", Resultat: ResultatRefus},
		{Action: "d", Resultat: ResultatSucces},
	} {
		if err := j.Ecrire(e); err == nil {
			t.Fatal("échec d'écriture non signalé")
		}
	}
	if err := j.Pret(); err == nil {
		t.Fatal("journal en panne déclaré prêt")
	}
	// Réparation : tout est écrit, sauf le refus reçu au-delà de la capacité.
	if err := os.Remove(chemin); err != nil {
		t.Fatal(err)
	}
	if err := j.Pret(); err != nil {
		t.Fatal(err)
	}
	if err := j.Ecrire(Entree{Action: "e"}); err != nil {
		t.Fatal(err)
	}
	if got := actions(ouvrir(t, chemin, 10)); got != "e,d,b,a" {
		t.Fatalf("relecture %q", got)
	}
}

// E01-REQ-65 : place insuffisante ou illisible, journal non prêt.
func TestPlaceInsuffisante(t *testing.T) {
	j := ouvrir(t, filepath.Join(t.TempDir(), "journal.jsonl"), 2)
	j.espace = func(string) (uint64, error) { return espaceMin - 1, nil }
	if err := j.Pret(); err == nil {
		t.Fatal("volume plein accepté")
	}
	j.espace = func(string) (uint64, error) { return 0, errors.New("statfs") }
	if err := j.Pret(); err == nil {
		t.Fatal("place inconnue acceptée")
	}
	j.espace = func(string) (uint64, error) { return espaceMin, nil }
	if err := j.Pret(); err != nil {
		t.Fatal(err)
	}
}

// Revue de la story 1.1 : relecture de plus de 2 × capacité entrées.
func TestRelectureCompactee(t *testing.T) {
	chemin := filepath.Join(t.TempDir(), "journal.jsonl")
	j := ouvrir(t, chemin, 3)
	for _, a := range strings.Split("abcdefgh", "") {
		if err := j.Ecrire(Entree{Action: a}); err != nil {
			t.Fatal(err)
		}
	}
	if got := actions(ouvrir(t, chemin, 3)); got != "h,g,f" {
		t.Fatalf("relecture %q", got)
	}
}

// AD-14 : réparé sans nouvelle commande, le journal est complété à l'arrêt.
func TestEntreeEnEchecEcriteALaFermeture(t *testing.T) {
	chemin := filepath.Join(t.TempDir(), "journal.jsonl")
	j := ouvrir(t, chemin, 2)
	_ = j.f.Close()
	if err := j.Ecrire(Entree{Action: "a"}); err == nil {
		t.Fatal("échec d'écriture non signalé")
	}
	if err := j.Fermer(); err != nil {
		t.Fatal(err)
	}
	if got := actions(ouvrir(t, chemin, 10)); got != "a" {
		t.Fatalf("relecture %q", got)
	}
}
