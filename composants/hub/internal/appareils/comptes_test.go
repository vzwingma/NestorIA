package appareils

import (
	"errors"
	"os"
	"path/filepath"
	"testing"
	"time"
)

// E05-REQ-42 : un ticket ne sert qu'une fois, 10 minutes, et le dernier seul
// vaut ; l'association survit à un redémarrage.
func TestTicketDAssociation(t *testing.T) {
	b := monter(t)
	if b.r.TicketAttendu() {
		t.Error("ticket attendu au départ")
	}
	ancien, _, err := b.r.Ticket("adulte", "tel")
	if err != nil {
		t.Fatal(err)
	}
	ticket, _, err := b.r.Ticket("adulte", "tel")
	if err != nil || !b.r.TicketAttendu() {
		t.Fatal(err)
	}
	_, code, _ := b.r.Creer("adulte", "adulte")
	for _, faux := range []string{"", "abc", ancien, code} {
		if _, _, err := b.r.Associer(faux, "compte-1", connu); !errors.Is(err, ErrTicket) {
			t.Errorf("%q : %v", faux, err)
		}
	}
	if _, _, err := b.r.Associer(ticket, "compte-1", func(string) bool { return false }); !errors.Is(err, ErrTicket) {
		t.Errorf("personne sans profil : %v", err)
	}
	if sujet, appareil, err := b.r.Associer(ticket, "compte-1", connu); err != nil || sujet != "adulte" || appareil != "tel" {
		t.Fatal(sujet, appareil, err)
	}
	if _, _, err := b.r.Associer(ticket, "compte-2", connu); !errors.Is(err, ErrTicket) || b.r.TicketAttendu() {
		t.Errorf("ticket réutilisé : %v", err)
	}
	b.ouvrir()
	if sujet, ok := b.r.Personne("compte-1"); !ok || sujet != "adulte" {
		t.Errorf("après redémarrage : %q %v", sujet, ok)
	}
}

func TestTicketPerimeHorlogeEtFichierIllisible(t *testing.T) {
	b := monter(t)
	ticket, _, err := b.r.Ticket("adulte", "tel")
	if err != nil {
		t.Fatal(err)
	}
	b.horloge = b.horloge.Add(ValiditeTicket + time.Second)
	if _, _, err := b.r.Associer(ticket, "compte-1", connu); !errors.Is(err, ErrTicket) || b.r.TicketAttendu() {
		t.Errorf("ticket périmé : %v", err)
	}
	b.sure = false
	if _, _, err := b.r.Ticket("adulte", "tel"); !errors.Is(err, ErrHorloge) {
		t.Errorf("sans heure : %v", err)
	}
	chemin := filepath.Join(b.dir, FichierComptes)
	if err := os.WriteFile(chemin, []byte("{"), 0o600); err != nil {
		t.Fatal(err)
	}
	b.ouvrir()
	if _, err := os.Stat(chemin + ".illisible"); err != nil {
		t.Error("fichier illisible non mis de côté", err)
	}
}
