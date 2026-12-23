package commandes

import (
	"context"
	"log/slog"
	"os"
	"path/filepath"
	"strings"
	"testing"
	"time"

	"github.com/vzwingma/NestorIA/composants/hub/internal/journal"
	"github.com/vzwingma/NestorIA/composants/hub/internal/modele"
)

// muetSur refuse la commande de l'équipement « b ».
type muetSur struct{}

func (muetSur) Commander(_ context.Context, id string, c modele.Capacite, v any) (modele.Etat, error) {
	if id == "b" {
		return nil, modele.ErrSansAccuse
	}
	return modele.Etat{c: v}, nil
}
func (muetSur) Etat(string) modele.Instantane { return modele.Instantane{} }

var noms = modele.Noms{"g": "Lumières Salon", "a": "Lampe A", "b": "Lampe B"}

func service(t *testing.T) (*Service, *strings.Builder, string) {
	t.Helper()
	chemin := filepath.Join(t.TempDir(), "journal.jsonl")
	jl, err := journal.Ouvrir(chemin, 10)
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { _ = jl.Fermer() })
	sortie := &strings.Builder{}
	return &Service{Pilote: muetSur{}, Journal: jl, Log: slog.New(slog.NewTextHandler(sortie, nil)), Noms: noms}, sortie, chemin
}

// E01-REQ-83 : une ligne pour le groupe, une pour le membre en échec, aucune
// pour les autres ; le journal garde tout.
func TestAnnonceDeGroupe(t *testing.T) {
	s, sortie, _ := service(t)
	entree := &journal.Entree{Type: "commande", Action: "commande_groupe", GroupeID: "g", Origine: journal.Origine{Canal: "regle"}}
	eqs := []modele.Equipement{{ID: "a", Nom: "Lampe A", Capacites: []modele.Capacite{modele.Marche}}, {ID: "b", Nom: "Lampe B", Capacites: []modele.Capacite{modele.Marche}}}
	if _, refus := s.ExecuterGroupe(context.Background(), entree, eqs, modele.Marche, true, time.Now()); refus != nil {
		t.Fatal(refus)
	}
	log := sortie.String()
	for _, attendu := range []string{
		`level=WARN msg="Lampe B : marche = oui, par un scénario, échec (sans confirmation)"`,
		`level=WARN msg="Lumières Salon : marche = oui, par un scénario, échec (au moins un membre en échec)"`,
	} {
		if !strings.Contains(log, attendu) {
			t.Errorf("ligne absente %s\n%s", attendu, log)
		}
	}
	if strings.Count(log, "msg=") != 2 || len(s.Journal.Dernieres(10)) != 3 {
		t.Errorf("%d au journal\n%s", len(s.Journal.Dernieres(10)), log)
	}
}

// Un succès est en INFO ; un journal en panne donne une seule ligne ERROR.
func TestAnnonceEtJournalEnPanne(t *testing.T) {
	s, sortie, chemin := service(t)
	s.Journaliser(journal.Entree{Type: "commande", EquipementID: "a", Capacite: "niveau", Valeur: 40.0, Resultat: journal.ResultatSucces, Origine: journal.Origine{Canal: "locale"}})
	s.Journaliser(journal.Entree{Type: "securite", Action: "requete_refusee"})
	if log := sortie.String(); strings.Count(log, "msg=") != 1 || !strings.Contains(log, `level=INFO msg="Lampe A : niveau = 40, en local"`) {
		t.Fatal(log)
	}
	if err := os.Remove(chemin); err != nil {
		t.Fatal(err)
	}
	if err := os.Mkdir(chemin, 0o700); err != nil {
		t.Fatal(err)
	}
	sortie.Reset()
	entree := &journal.Entree{Type: "commande", EquipementID: "a"}
	if _, refus := s.Controler(entree, modele.Marche, true, func(modele.Capacite) bool { return true }, ""); refus == nil {
		t.Fatal("commande acceptée")
	}
	if log := sortie.String(); strings.Count(log, "msg=") != 1 || !strings.Contains(log, "level=ERROR") || !strings.Contains(log, "cible=\"Lampe A\"") {
		t.Fatal(log)
	}
}

// Les demandes sans capacité et les codes de refus sont écrits en clair ; une
// lumière coupée au mur n'est pas une panne.
func TestAnnonceEnClair(t *testing.T) {
	s, sortie, _ := service(t)
	s.Journaliser(journal.Entree{Type: "commande", Action: "ete", Valeur: "actif", Resultat: journal.ResultatSucces})
	s.Journaliser(journal.Entree{Type: "commande", EquipementID: "a", Capacite: "marche", Valeur: true, Resultat: journal.ResultatRefus, Motif: "hors_perimetre_distant"})
	s.Pilote = coupe{}
	mur := modele.Equipement{ID: "a", Murale: true}
	_, _, _, refus := s.Executer(context.Background(), &journal.Entree{Type: "commande", EquipementID: "a"}, mur, modele.Marche, true, time.Now())
	if refus == nil || refus.Motif != Injoignable || s.Journal.Dernieres(1)[0].Motif != Injoignable {
		t.Fatal(refus)
	}
	for _, attendu := range []string{
		`level=INFO msg="Été = actif"`,
		`refusée (hors du périmètre à distance)`,
		`level=INFO msg="Lampe A : état, refusée (coupée au mur)"`,
	} {
		if !strings.Contains(sortie.String(), attendu) {
			t.Errorf("ligne absente %s\n%s", attendu, sortie.String())
		}
	}
}

// coupe : une lumière dont le mur est coupé.
type coupe struct{}

func (coupe) Commander(context.Context, string, modele.Capacite, any) (modele.Etat, error) {
	return nil, modele.ErrInjoignable
}
func (coupe) Etat(string) modele.Instantane {
	return modele.Instantane{Disponibilite: modele.Injoignable}
}
