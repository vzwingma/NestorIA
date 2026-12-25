package invites_test

import (
	"errors"
	"log/slog"
	"os"
	"path/filepath"
	"strings"
	"testing"
	"time"

	"github.com/vzwingma/NestorIA/composants/hub/internal/invites"
	"github.com/vzwingma/NestorIA/composants/hub/internal/jeton"
)

type banc struct {
	*testing.T
	o       invites.Options
	r       *invites.Registre
	heure   time.Time
	alHeure bool
}

func monter(t *testing.T) *banc {
	t.Helper()
	dir := t.TempDir()
	cle, err := jeton.Generer(filepath.Join(dir, "cle.pem"))
	if err != nil {
		t.Fatal(err)
	}
	b := &banc{T: t, heure: time.Now(), alHeure: true}
	b.o = invites.Options{
		Chemin: filepath.Join(dir, invites.Fichier), Log: slog.New(slog.DiscardHandler),
		Jetons:       &jeton.Emetteur{HubID: "essai", Cle: cle, Maintenant: b.maintenant},
		Synchronisee: func() (bool, error) { return b.alHeure, nil }, Maintenant: b.maintenant,
	}
	b.r = invites.Ouvrir(b.o)
	return b
}

func (b *banc) maintenant() time.Time { return b.heure }

func (b *banc) creer(jours int, present bool) (invites.Invite, string) {
	b.Helper()
	i, code, err := b.r.Creer("Week-end", "admin", jours, present)
	if err != nil {
		b.Fatal(err)
	}
	return i, code
}

func (b *banc) relier(code string) string {
	b.Helper()
	_, pass, err := b.r.Echanger(code)
	if err != nil {
		b.Fatal(err)
	}
	return pass
}

func (b *banc) refuse(code string) {
	b.Helper()
	if _, pass, err := b.r.Echanger(code); !errors.Is(err, invites.ErrCode) || pass != "" {
		b.Errorf("code accepté : %v", err)
	}
}

func TestCodeUsageUnique(t *testing.T) { // E07-REQ-03, 04
	b := monter(t)
	i, code := b.creer(1, true)
	if b.r.Identifier(code) != "" || b.r.UnPresent() {
		t.Error("invité entré sans échanger son code")
	}
	pass := b.relier(code)
	if b.r.Identifier(pass) != i.ID || !b.r.UnPresent() {
		t.Error("pass refusé")
	}
	b.refuse(code)
	b.refuse(pass)
	b.refuse(code[:len(code)-4] + "AAAA")
	b.refuse("")
}

func TestCodePerime(t *testing.T) { // E07-REQ-04
	b := monter(t)
	_, code := b.creer(1, true)
	b.heure = b.heure.Add(invites.ValiditeCode + time.Second)
	b.refuse(code)
}

func TestNouveauCode(t *testing.T) { // AD-2 : l'ancien code tombe, pas l'ancien téléphone
	b := monter(t)
	i, code := b.creer(3, false)
	premier := b.relier(code)
	_, ancien, err := b.r.Recoder(i.ID)
	if err != nil {
		t.Fatal(err)
	}
	_, nouveau, err := b.r.Recoder(i.ID)
	if err != nil {
		t.Fatal(err)
	}
	b.refuse(ancien)
	second := b.relier(nouveau)
	if b.r.Identifier(premier) != i.ID || b.r.Identifier(second) != i.ID {
		t.Error("un des deux téléphones a perdu son accès")
	}
	if b.r.UnPresent() {
		t.Error("compté présent sans l'avoir demandé")
	}
}

func TestFinEtRetrait(t *testing.T) { // E07-REQ-06, 07
	b := monter(t)
	un, code := b.creer(1, true)
	passUn := b.relier(code)
	deux, code := b.creer(3, true)
	passDeux := b.relier(code)
	if _, err := b.r.Retirer(deux.ID); err != nil {
		t.Fatal(err)
	}
	if b.r.Identifier(passDeux) != "" || b.r.Identifier(passUn) != un.ID {
		t.Error("retrait")
	}
	if _, err := b.r.Retirer(deux.ID); !errors.Is(err, invites.ErrInconnu) {
		t.Errorf("retiré deux fois : %v", err)
	}
	if _, _, err := b.r.Recoder(deux.ID); !errors.Is(err, invites.ErrInconnu) {
		t.Errorf("nouveau code après le retrait : %v", err)
	}
	b.heure = b.heure.Add(24*time.Hour + time.Second)
	if b.r.Identifier(passUn) != "" || b.r.UnPresent() {
		t.Error("accès encore ouvert après sa fin")
	}
	if l := b.r.Lister(); len(l) != 2 || l[0].EtatA(b.heure) == invites.Actif {
		t.Errorf("liste : %+v", l)
	}
	b.heure = b.heure.Add(31 * 24 * time.Hour)
	if l := b.r.Lister(); len(l) != 0 {
		t.Errorf("après 30 jours : %+v", l)
	}
}

func TestHorlogeNonSynchronisee(t *testing.T) { // AD-2
	b := monter(t)
	i, code := b.creer(1, true)
	b.alHeure = false
	if _, _, err := b.r.Creer("", "admin", 1, true); !errors.Is(err, invites.ErrHorloge) {
		t.Errorf("création : %v", err)
	}
	if _, _, err := b.r.Recoder(i.ID); !errors.Is(err, invites.ErrHorloge) {
		t.Errorf("code : %v", err)
	}
	if _, _, err := b.r.Echanger(code); !errors.Is(err, invites.ErrHorloge) {
		t.Errorf("échange : %v", err)
	}
	b.alHeure = true
	b.relier(code)
}

func TestVingtInvitesAuPlus(t *testing.T) { // AD-4
	b := monter(t)
	var dernier invites.Invite
	for range invites.Max {
		dernier, _ = b.creer(1, false)
	}
	if _, _, err := b.r.Creer("", "admin", 1, false); !errors.Is(err, invites.ErrTrop) {
		t.Fatalf("un de trop : %v", err)
	}
	if _, err := b.r.Retirer(dernier.ID); err != nil {
		t.Fatal(err)
	}
	b.creer(1, false)
}

func TestFichier(t *testing.T) { // AD-4 : relu au démarrage, écrit avant de répondre
	b := monter(t)
	i, code := b.creer(7, true)
	pass := b.relier(code)
	data, err := os.ReadFile(b.o.Chemin)
	if err != nil || strings.Contains(string(data), pass) || strings.Contains(string(data), code) {
		t.Fatalf("fichier : %v %s", err, data)
	}
	b.r = invites.Ouvrir(b.o)
	if b.r.Identifier(pass) != i.ID {
		t.Error("invité perdu au redémarrage")
	}
	b.refuse(code)
	// Écriture impossible : rien ne change.
	b.o.Chemin = filepath.Join(filepath.Dir(b.o.Chemin), "absent", "invites.json")
	r := invites.Ouvrir(b.o)
	if _, _, err := r.Creer("", "admin", 1, true); err == nil || len(r.Lister()) != 0 {
		t.Errorf("créé sans être écrit : %v", err)
	}
}

func TestFichierIllisible(t *testing.T) {
	b := monter(t)
	if err := os.WriteFile(b.o.Chemin, []byte("{"), 0o600); err != nil {
		t.Fatal(err)
	}
	if l := invites.Ouvrir(b.o).Lister(); len(l) != 0 {
		t.Errorf("liste : %+v", l)
	}
	if _, err := os.Stat(b.o.Chemin + ".illisible"); err != nil {
		t.Error(err)
	}
	if (*invites.Registre)(nil).Identifier("x") != "" {
		t.Error("registre absent")
	}
}

// Un ancien invité quitte la liste pendant que le suivant demande un code.
func TestOubliNeDecalePas(t *testing.T) {
	b := monter(t)
	b.creer(1, false)
	b.heure = b.heure.Add(48 * time.Hour)
	suivant, _ := b.creer(30, false)
	b.heure = b.heure.Add(29*24*time.Hour + time.Hour)
	i, code, err := b.r.Recoder(suivant.ID)
	if err != nil || i.ID != suivant.ID {
		t.Fatalf("nouveau code : %+v, %v", i, err)
	}
	if i, _, err = b.r.Echanger(code); err != nil || i.ID != suivant.ID {
		t.Fatalf("échange : %+v, %v", i, err)
	}
	if l := b.r.Lister(); len(l) != 1 {
		t.Errorf("liste : %+v", l)
	}
}
