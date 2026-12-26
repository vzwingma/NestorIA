package appareils

import (
	"errors"
	"log/slog"
	"os"
	"path/filepath"
	"testing"
	"time"

	"github.com/vzwingma/NestorIA/composants/hub/internal/jeton"
)

type banc struct {
	t       *testing.T
	dir     string
	horloge time.Time
	sure    bool
	jetons  *jeton.Emetteur
	r       *Registre
}

func monter(t *testing.T) *banc {
	t.Helper()
	b := &banc{t: t, dir: t.TempDir(), horloge: time.Now().UTC().Truncate(time.Second), sure: true}
	cle, err := jeton.Generer(filepath.Join(b.dir, "cle.pem"))
	if err != nil {
		t.Fatal(err)
	}
	b.jetons = &jeton.Emetteur{HubID: "hub-test", Cle: cle, Maintenant: func() time.Time { return b.horloge }}
	b.ouvrir()
	return b
}

func (b *banc) ouvrir() {
	b.r = Ouvrir(Options{
		Chemin: filepath.Join(b.dir, Fichier), CheminHeure: filepath.Join(b.dir, FichierHeure), CheminComptes: filepath.Join(b.dir, FichierComptes), Jetons: b.jetons,
		Synchronisee: func() (bool, error) { return b.sure, nil }, Maintenant: func() time.Time { return b.horloge },
		Log: slog.New(slog.DiscardHandler),
	})
}

func connu(string) bool { return true }

func (b *banc) appairer() (Appareil, string) {
	b.t.Helper()
	_, code, err := b.r.Creer("adulte", "adulte")
	if err != nil {
		b.t.Fatal(err)
	}
	a, j, err := b.r.Echanger(code, "Pixel", connu)
	if err != nil {
		b.t.Fatal(err)
	}
	return a, j
}

func (b *banc) renouveler(j string) string {
	b.t.Helper()
	rev, err := b.r.Verifier(j)
	if err != nil {
		b.t.Fatal(err)
	}
	neuf, _, err := b.r.Renouveler(rev)
	if err != nil {
		b.t.Fatal(err)
	}
	return neuf
}

// E05-REQ-28 : un code ne sert qu'une fois, 5 minutes, et ne se remplace par
// aucun autre jeton.
func TestCodeInvalide(t *testing.T) {
	b := monter(t)
	_, code, err := b.r.Creer("adulte", "adulte")
	if err != nil {
		t.Fatal(err)
	}
	pass, _ := b.jetons.EmettreInvite(jeton.TypeInvitation, "adulte", "x", b.horloge.Add(time.Minute))
	for _, faux := range []string{"", "abc", code + "x", pass} {
		if _, _, err := b.r.Echanger(faux, "", connu); !errors.Is(err, ErrCode) {
			t.Errorf("%q : %v", faux, err)
		}
	}
	if _, _, err := b.r.Echanger(code, "", func(string) bool { return false }); !errors.Is(err, ErrCode) {
		t.Errorf("personne sans profil : %v", err)
	}
	_, j, err := b.r.Echanger(code, "", connu)
	if err != nil {
		t.Fatal(err)
	}
	if _, _, err := b.r.Echanger(code, "", connu); !errors.Is(err, ErrCode) {
		t.Errorf("code rejoué : %v", err)
	}
	// Un jeton n'est pas un code, et un code n'est pas un jeton.
	if _, _, err := b.r.Echanger(j, "", connu); !errors.Is(err, ErrCode) {
		t.Errorf("jeton pris pour un code : %v", err)
	}
	if _, err := b.r.Verifier(code); err == nil {
		t.Error("code pris pour un jeton")
	}
	_, code, _ = b.r.Creer("adulte", "adulte")
	b.horloge = b.horloge.Add(ValiditeCode + time.Second)
	if _, _, err := b.r.Echanger(code, "", connu); !errors.Is(err, ErrCode) {
		t.Errorf("code périmé : %v", err)
	}
}

// AD-50 : le code affiché sur le Pi, que le registre n'attend pas, sert une
// fois lui aussi.
func TestCodeDuPi(t *testing.T) {
	b := monter(t)
	code, err := b.jetons.EmettreAppairage("adulte", "01a2b5c0-0000-7000-8000-00000000abcd", b.horloge.Add(ValiditeCode))
	if err != nil {
		t.Fatal(err)
	}
	a, _, err := b.r.Echanger(code, "", connu)
	if err != nil || a.CreePar != ParLePi {
		t.Fatalf("%+v %v", a, err)
	}
	if _, _, err := b.r.Echanger(code, "", connu); !errors.Is(err, ErrCode) {
		t.Errorf("rejoué : %v", err)
	}
}

// E05-REQ-30, E05-REQ-52 : renouvellement à moins de 30 jours, et réponse
// perdue sans conséquence.
func TestRenouvellement(t *testing.T) {
	b := monter(t)
	_, ancien := b.appairer()
	b.horloge = b.horloge.Add(Validite - Renouvellement - 24*time.Hour) // 31 jours restants
	if b.renouveler(ancien) != "" {
		t.Fatal("renouvelé à 31 jours")
	}
	b.horloge = b.horloge.Add(48 * time.Hour) // 29 jours
	perdu := b.renouveler(ancien)
	if perdu == "" {
		t.Fatal("non renouvelé à 29 jours")
	}
	// Tant que le nouveau jeton n'a pas servi, la liste garde la fin de l'ancien.
	if fin := b.r.Lister()[0].FinLe; fin.Sub(b.horloge) >= Renouvellement {
		t.Errorf("fin annoncée avant le premier usage : %v", fin)
	}
	neuf := b.renouveler(ancien) // réponse perdue : le téléphone redemande
	if neuf == "" {
		t.Fatal("renouvellement refusé après une réponse perdue")
	}
	if _, err := b.r.Verifier(neuf); err != nil {
		t.Fatal(err)
	}
	if fin := b.r.Lister()[0].FinLe; !fin.Equal(b.horloge.Add(Validite)) {
		t.Errorf("fin après le premier usage : %v", fin)
	}
	// Requêtes parties avec l'ancien jeton : admises 1 minute.
	b.horloge = b.horloge.Add(30 * time.Second)
	rev, err := b.r.Verifier(ancien)
	if err != nil {
		t.Fatalf("ancien jeton pendant la tolérance : %v", err)
	}
	if j, _, err := b.r.Renouveler(rev); j != "" || err != nil {
		t.Errorf("l'ancien jeton renouvelle encore : %v", err)
	}
	b.horloge = b.horloge.Add(ToleranceAncien)
	if _, err := b.r.Verifier(ancien); !errors.Is(err, ErrGeneration) {
		t.Errorf("ancien jeton : %v", err)
	}
	b.ouvrir()
	if _, err := b.r.Verifier(neuf); err != nil {
		t.Errorf("après redémarrage : %v", err)
	}
}

// E05-REQ-31, AD-51 : sans heure, ni code ni renouvellement ; un jeton existant
// marche, et une horloge revenue en arrière ne le rajeunit pas.
func TestHorloge(t *testing.T) {
	b := monter(t)
	_, j := b.appairer()
	b.sure = false
	if _, _, err := b.r.Creer("adulte", "adulte"); !errors.Is(err, ErrHorloge) {
		t.Errorf("code : %v", err)
	}
	if _, _, err := b.r.Echanger("x", "", connu); !errors.Is(err, ErrHorloge) {
		t.Errorf("échange : %v", err)
	}
	rev, err := b.r.Verifier(j)
	if err != nil {
		t.Fatal(err)
	}
	if _, _, err := b.r.Renouveler(rev); !errors.Is(err, ErrHorloge) {
		t.Errorf("renouvellement : %v", err)
	}
	// Heure sûre gardée 100 jours plus tard, puis horloge revenue en arrière.
	depart := b.horloge
	b.sure, b.horloge = true, depart.Add(100*24*time.Hour)
	b.appairer()
	b.sure, b.horloge = false, depart
	b.ouvrir()
	if _, err := b.r.Verifier(j); err == nil {
		t.Error("jeton périmé rajeuni par une horloge en retard")
	}
}

// AD-51 : registre perdu ou illisible, plus aucun téléphone ; 20 au plus.
func TestRegistre(t *testing.T) {
	b := monter(t)
	_, j := b.appairer()
	for range Max - 1 {
		if _, _, err := b.r.Creer("adulte", "adulte"); err != nil {
			t.Fatal(err)
		}
	}
	if _, _, err := b.r.Creer("adulte", "adulte"); !errors.Is(err, ErrTrop) {
		t.Errorf("21e appareil : %v", err)
	}
	b.horloge = b.horloge.Add(ValiditeCode + time.Second)
	if _, _, err := b.r.Creer("adulte", "adulte"); err != nil {
		t.Errorf("les codes périmés ne comptent pas : %v", err)
	}
	if err := os.WriteFile(filepath.Join(b.dir, Fichier), []byte("{"), 0o600); err != nil {
		t.Fatal(err)
	}
	b.ouvrir()
	if _, err := b.r.Verifier(j); !errors.Is(err, ErrInconnu) {
		t.Errorf("registre illisible : %v", err)
	}
}
