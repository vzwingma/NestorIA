package portier

import (
	"bytes"
	"context"
	"errors"
	"log/slog"
	"strings"
	"testing"

	"github.com/aws/aws-lambda-go/events"
)

func evenement(origine, nom, adresse string) events.CognitoEventUserPoolsPreSignup {
	e := events.CognitoEventUserPoolsPreSignup{}
	e.TriggerSource = origine
	e.UserName = nom
	e.Request.UserAttributes = map[string]string{"email": adresse, "name": "Prénom Nom"}
	return e
}

func TestSeulUnAdministrateurCreeUnProfil(t *testing.T) {
	for origine, admis := range map[string]bool{
		"PreSignUp_AdminCreateUser":  true,
		"PreSignUp_ExternalProvider": false,
		"PreSignUp_SignUp":           false,
		"PreSignUp_Inconnue":         false,
		"":                           false,
	} {
		var journal bytes.Buffer
		h := &Handler{Log: slog.New(slog.NewJSONHandler(&journal, nil))}
		_, err := h.Traiter(context.Background(), evenement(origine, "Google_123456", "vincent@exemple.fr"))
		if admis != (err == nil) {
			t.Errorf("%q : erreur %v", origine, err)
		}
		if !admis && !errors.Is(err, ErrRefus) {
			t.Errorf("%q : refus attendu, %v", origine, err)
		}
		if admis && journal.Len() != 0 {
			t.Errorf("%q : rien à journaliser, %s", origine, journal.String())
		}
	}
}

func TestRefusNeJournaliseNiNomNiAdresse(t *testing.T) {
	var journal bytes.Buffer
	h := &Handler{Log: slog.New(slog.NewJSONHandler(&journal, nil))}
	_, _ = h.Traiter(context.Background(), evenement("PreSignUp_ExternalProvider", "Google_123456", "vincent@exemple.fr"))
	ligne := journal.String()
	for _, attendu := range []string{`"identifiant":"123456"`, `"adresse":"vi…@exemple.fr"`} {
		if !strings.Contains(ligne, attendu) {
			t.Errorf("%s absent de %s", attendu, ligne)
		}
	}
	for _, interdit := range []string{"vincent", "Prénom"} {
		if strings.Contains(ligne, interdit) {
			t.Errorf("%q journalisé : %s", interdit, ligne)
		}
	}
}

func TestIdentifiantEtMasque(t *testing.T) {
	for nom, id := range map[string]string{"Google_1": "1", "google_2": "2", "jean_dupont@exemple.fr": "", "x": ""} {
		if obtenu := identifiant(nom); obtenu != id {
			t.Errorf("identifiant(%q) = %q", nom, obtenu)
		}
	}
	for adresse, masque := range map[string]string{"a@b.fr": "a…@b.fr", "éric@b.fr": "ér…@b.fr", "sansarobase": "sa…", "": ""} {
		if obtenu := masquer(adresse); obtenu != masque {
			t.Errorf("masquer(%q) = %q", adresse, obtenu)
		}
	}
}
