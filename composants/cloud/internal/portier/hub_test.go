package portier

import (
	"context"
	"encoding/json"
	"errors"
	"log/slog"
	"strings"
	"testing"
	"time"

	"github.com/vzwingma/NestorIA/composants/cloud/internal/messages"
)

// canal répond comme le hub : un statut, ou rien avant la fin du délai.
type canal struct {
	statut int
	muet   bool
	recue  messages.Commande
}

func (c *canal) Commander(ctx context.Context, id string, brut []byte) ([]byte, error) {
	_ = json.Unmarshal(brut, &c.recue)
	if c.muet {
		<-ctx.Done()
		return nil, errors.New("aucune réponse")
	}
	return json.Marshal(messages.Reponse{Version: messages.Version, CommandeID: id, Statut: c.statut})
}

// E05 AD-55 : un compte Google n'est créé que si le hub attend une association.
func TestPortierSelonLeHub(t *testing.T) {
	for _, c := range []struct {
		nom     string
		origine string
		canal   canal
		admis   bool
	}{
		{"ticket en cours", "PreSignUp_ExternalProvider", canal{statut: 200}, true},
		{"sans ticket", "PreSignUp_ExternalProvider", canal{statut: 404}, false},
		{"hub ancien", "PreSignUp_ExternalProvider", canal{statut: 403}, false},
		{"hub muet", "PreSignUp_ExternalProvider", canal{muet: true}, false},
		{"inscription par mot de passe", "PreSignUp_SignUp", canal{statut: 200}, false},
	} {
		log := slog.New(slog.DiscardHandler)
		h := &Handler{Log: log, Hub: &Maison{Canal: &c.canal, Log: log, Attente: 50 * time.Millisecond}}
		debut := time.Now()
		_, err := h.Traiter(context.Background(), evenement(c.origine, "Google_1", "a@exemple.fr"))
		if c.admis != (err == nil) || time.Since(debut) > time.Second {
			t.Errorf("%s : %v en %v", c.nom, err, time.Since(debut))
		}
		if r := c.canal.recue; r.CommandeID != "" && (r.Auteur.Role != "portier" || r.Auteur.Sujet != "" || !strings.HasSuffix(r.Chemin, "/comptes/association")) {
			t.Errorf("%s : question %+v", c.nom, r)
		}
	}
}
