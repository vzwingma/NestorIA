package portier

import (
	"context"
	"encoding/json"
	"log/slog"
	"net/http"
	"time"

	"github.com/google/uuid"

	"github.com/vzwingma/NestorIA/composants/cloud/internal/api"
	"github.com/vzwingma/NestorIA/composants/cloud/internal/messages"
)

// Attente de la réponse du hub : Cognito laisse 5 s au portier, démarrage de la
// fonction compris.
const Attente = 3500 * time.Millisecond

// Maison pose la question au hub par IoT Core.
type Maison struct {
	Canal   api.Canal
	Log     *slog.Logger
	Attente time.Duration // Attente par défaut
}

// TicketAttendu : le hub répond 200 si une association est en cours.
func (m *Maison) TicketAttendu(ctx context.Context) bool {
	attente := m.Attente
	if attente == 0 {
		attente = Attente
	}
	ctx, annuler := context.WithTimeout(ctx, attente)
	defer annuler()
	id, err := uuid.NewV7()
	if err != nil {
		return false
	}
	maintenant := time.Now().UTC()
	message, err := json.Marshal(messages.Commande{
		Version: messages.Version, CommandeID: id.String(), EmiseLe: maintenant, ExpireLe: maintenant.Add(api.Echeance),
		Auteur: messages.Auteur{Role: "portier"}, Nature: "humain",
		Methode: http.MethodGet, Chemin: "/api/v1/comptes/association",
	})
	if err != nil {
		return false
	}
	brut, err := m.Canal.Commander(ctx, id.String(), message)
	if err != nil {
		m.Log.Warn("hub sans réponse : compte refusé", "erreur", err)
		return false
	}
	var rep messages.Reponse
	return json.Unmarshal(brut, &rep) == nil && rep.CommandeID == id.String() && rep.Statut == http.StatusOK
}
