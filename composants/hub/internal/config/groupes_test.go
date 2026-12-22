package config

import (
	"errors"
	"os"
	"path/filepath"
	"slices"
	"strings"
	"testing"

	"github.com/vzwingma/NestorIA/composants/hub/internal/modele"
)

const (
	idGroupeA = "01a29a9a-000a-7000-8000-00000000000a"
	idGroupeB = "01a29a9a-000b-7000-8000-00000000000b"
)

// equipementsGroupes : une lumière variable, une lumière à interrupteur, une prise.
const equipementsGroupes = "equipements:\n" +
	"  - { id: " + idLampe + ", nom: Lampe, pieceId: " + idSalon + ", type: lumiere, protocole: zigbee2mqtt, adresse: { nom: lampe } }\n" +
	"  - { id: " + idAutre + ", nom: Inter, pieceId: " + idSalon + ", type: lumiere_switch, protocole: zigbee2mqtt, adresse: { nom: inter } }\n" +
	"  - { id: 01a28e1d-9f70-783d-b9af-ab2a44c4abb2, nom: Prise, pieceId: " + idSalon + ", type: prise, protocole: zigbee2mqtt, adresse: { nom: prise } }\n"

func groupe(id, nom, famille, membres string) string {
	return "  - { id: " + id + ", nom: " + nom + ", famille: " + famille + ", membres: [" + membres + "] }\n"
}

// E01-REQ-12 : groupes imbriqués, référence à un groupe déclaré plus loin,
// équipements finals sans doublon.
func TestGroupesImbriques(t *testing.T) {
	dir := ecrire(t, piecesOK, equipementsGroupes)
	ecrireGroupes(t, dir, "groupes:\n"+
		groupe(idGroupeA, "Tout", "lumieres", idGroupeB+", "+idLampe)+
		groupe(idGroupeB, "Salon", "lumieres", idLampe+", "+idAutre))
	cfg, err := Charger(dir)
	if err != nil {
		t.Fatal(err)
	}
	tout := cfg.Groupes[0]
	if !slices.Equal(tout.EquipementIDs, []string{idLampe, idAutre}) || !tout.Commandable(modele.Niveau) {
		t.Fatalf("%+v", tout)
	}
	// Sans membre variable, pas de niveau (422 à la commande).
	ecrireGroupes(t, dir, "groupes:\n"+groupe(idGroupeA, "Inter", "lumieres", idAutre))
	if cfg, err = Charger(dir); err != nil || cfg.Groupes[0].Commandable(modele.Niveau) {
		t.Fatalf("%v", err)
	}
}

// E01-REQ-02, E01-REQ-13 : un groupe invalide est refusé en nommant le fichier,
// la ligne et l'erreur ; le cycle est nommé en entier.
func TestGroupesInvalides(t *testing.T) {
	ok := groupe(idGroupeA, "A", "lumieres", idLampe)
	for nom, c := range map[string]struct {
		groupes, message string
		ligne            int
	}{
		"cycle":            {groupe(idGroupeA, "A", "lumieres", idGroupeB) + groupe(idGroupeB, "B", "lumieres", idGroupeA), "groupe circulaire : A → B → A", 2},
		"cycle plus loin":  {groupe(idGroupeA, "X", "lumieres", idGroupeB) + groupe(idGroupeB, "B", "lumieres", idGroupeB), "groupe n°2 : groupe circulaire : B → B", 3},
		"soi-même":         {groupe(idGroupeA, "A", "lumieres", idGroupeA), "groupe circulaire : A → A", 2},
		"membre inconnu":   {groupe(idGroupeA, "A", "lumieres", idGroupeB), "inconnu", 2},
		"prise en lumière": {groupe(idGroupeA, "A", "lumieres", "01a28e1d-9f70-783d-b9af-ab2a44c4abb2"), "n'est pas admis", 2},
		"autre famille":    {ok + groupe(idGroupeB, "B", "prises", idGroupeA), "de la famille lumieres", 3},
		"doublon":          {groupe(idGroupeA, "A", "lumieres", idLampe+", "+idLampe), "en double", 2},
		"sans membre":      {groupe(idGroupeA, "A", "lumieres", ""), "au moins un membre", 2},
		"famille inconnue": {groupe(idGroupeA, "A", "chauffages", idLampe), "non prise en charge", 2},
		"homonymes":        {ok + groupe(idGroupeB, "A", "lumieres", idLampe), "déjà utilisé", 3},
		"id d'équipement":  {groupe(idLampe, "A", "lumieres", idAutre), "déjà utilisé", 2},
		"pièce inconnue":   {"  - { id: " + idGroupeA + ", nom: A, famille: lumieres, pieceId: " + idGroupeB + ", membres: [" + idLampe + "] }\n", "aucune pièce", 2},
	} {
		dir := ecrire(t, piecesOK, equipementsGroupes)
		ecrireGroupes(t, dir, "groupes:\n"+c.groupes)
		_, err := Charger(dir)
		var e *Erreur
		if !errors.As(err, &e) || filepath.Base(e.Fichier) != FichierGroupes || e.Ligne != c.ligne || !strings.Contains(err.Error(), c.message) {
			t.Errorf("%s : %v, attendu ligne %d et %q", nom, err, c.ligne, c.message)
		}
	}
}

func TestGroupesFichierObligatoire(t *testing.T) {
	dir := ecrire(t, piecesOK, equipementsGroupes)
	if err := os.Remove(filepath.Join(dir, FichierGroupes)); err != nil {
		t.Fatal(err)
	}
	if _, err := Charger(dir); err == nil || !strings.Contains(err.Error(), FichierGroupes) {
		t.Fatalf("%v", err)
	}
}
