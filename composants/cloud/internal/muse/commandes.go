package muse

import (
	"context"
	"encoding/json"
	"errors"
	"net/http"
	"slices"
	"strings"
	"time"

	"github.com/aws/aws-lambda-go/events"
	"github.com/google/uuid"
	"github.com/modelcontextprotocol/go-sdk/mcp"

	"github.com/vzwingma/NestorIA/composants/cloud/internal/messages"
)

const (
	cheminVolets       = "/api/v1/assistant/volets"
	cheminConfirmation = cheminVolets + "/confirmation"
)

// prefixeDroits des scopes Cognito : « nestor-ia/lumieres ».
const prefixeDroits = "nestor-ia/"

// droits de commande du jeton, déjà vérifié par API Gateway ; aucun si
// l'interrupteur est coupé (E09 AD-31).
func (p *Porte) droits(req events.APIGatewayV2HTTPRequest) []string {
	a := req.RequestContext.Authorizer
	if !p.Commandes || a == nil || a.JWT == nil {
		return nil
	}
	var out []string
	for _, s := range strings.Fields(a.JWT.Claims["scope"]) {
		if d, ok := strings.CutPrefix(s, prefixeDroits); ok && (d == droitLumieres || d == droitVolets) {
			out = append(out, d)
		}
	}
	return out
}

// scopes annoncés dans la fiche de découverte.
func (p *Porte) scopes() []string {
	if !p.Commandes {
		return []string{p.Droit}
	}
	return []string{p.Droit, prefixeDroits + droitLumieres, prefixeDroits + droitVolets}
}

type ordreLumieres struct {
	EquipementID string `json:"equipementId,omitempty" jsonschema:"une lumière, telle que donnée par lire_maison ; sinon groupeId"`
	GroupeID     string `json:"groupeId,omitempty" jsonschema:"un groupe de lumières ; sinon equipementId"`
	Allumee      *bool  `json:"allumee,omitempty" jsonschema:"vrai pour allumer, faux pour éteindre ; sinon intensite"`
	Intensite    *int   `json:"intensite,omitempty" jsonschema:"en %, de 0 à 100 ; sinon allumee"`
}

// Issue d'une commande, telle que le hub la confirme.
type Issue struct {
	Resultat string  `json:"resultat" jsonschema:"fait, en_cours (les volets bougent) ou en_partie"`
	Echecs   []Echec `json:"echecs,omitempty" jsonschema:"équipements qui n'ont pas suivi"`
}

// Echec d'un équipement d'un groupe.
type Echec struct {
	EquipementID string `json:"equipementId"`
	Motif        string `json:"motif"`
}

type ordreVolets struct {
	EquipementID string `json:"equipementId,omitempty" jsonschema:"un volet, tel que donné par lire_maison ; sinon groupeId"`
	GroupeID     string `json:"groupeId,omitempty" jsonschema:"un groupe de volets ; sinon equipementId"`
	Position     *int   `json:"position" jsonschema:"ouverture voulue en % : 0 fermé, 100 ouvert"`
}

// Demande de volets en attente de son code.
type Demande struct {
	Volets []struct {
		Nom      string `json:"nom"`
		Position *int   `json:"position,omitempty" jsonschema:"position actuelle ; absente si elle est inconnue"`
		Demandee int    `json:"demandee"`
	} `json:"volets"`
	ExpireLe time.Time `json:"expireLe"`
	AFaire   string    `json:"aFaire"`
}

type confirmation struct {
	Code string `json:"code" jsonschema:"le code écrit par la personne, reçu sur son téléphone"`
}

// ajouterCommandes ne propose que les outils des droits accordés (E09 AD-25).
func (p *Porte) ajouterCommandes(s *mcp.Server, sujet string, droits []string) {
	ferme, sans := false, false
	agit := &mcp.ToolAnnotations{DestructiveHint: &sans, OpenWorldHint: &ferme}
	if slices.Contains(droits, droitLumieres) {
		mcp.AddTool(s, &mcp.Tool{
			Name: "commander_lumieres", Title: "Commander des lumières", Annotations: agit,
			Description: "Allume, éteint ou règle tout de suite une lumière ou un groupe de lumières.",
		}, func(ctx context.Context, _ *mcp.CallToolRequest, o ordreLumieres) (*mcp.CallToolResult, Issue, error) {
			i, err := p.commanderLumieres(ctx, sujet, droits, o)
			return nil, i, err
		})
	}
	if !slices.Contains(droits, droitVolets) {
		return
	}
	mcp.AddTool(s, &mcp.Tool{
		Name: "demander_volets", Title: "Demander un mouvement de volets", Annotations: agit,
		Description: "Prépare un mouvement de volets SANS rien bouger. NestorIA envoie un code sur le téléphone de la personne. " +
			"Résume-lui ensuite chaque volet (position actuelle et demandée) et demande-lui ce code.",
	}, func(ctx context.Context, _ *mcp.CallToolRequest, o ordreVolets) (*mcp.CallToolResult, Demande, error) {
		d, err := p.demanderVolets(ctx, sujet, droits, o)
		return nil, d, err
	})
	mcp.AddTool(s, &mcp.Tool{
		Name: "confirmer_volets", Title: "Confirmer avec le code", Annotations: agit,
		Description: "Bouge les volets de la demande en attente. N'appelle cet outil qu'avec le code que la personne " +
			"vient d'écrire ; ne le devine jamais.",
	}, func(ctx context.Context, _ *mcp.CallToolRequest, c confirmation) (*mcp.CallToolResult, Issue, error) {
		var i Issue
		err := p.envoyer(ctx, "confirmer_volets", sujet, droits, cheminConfirmation, c, &i)
		return nil, i, err
	})
}

// cibleValide : exactement un des deux identifiants, et un UUID, car il entre
// dans le chemin demandé au hub.
func cibleValide(equipement, groupe string) (id string, estGroupe bool, err error) {
	id = equipement + groupe
	if (equipement == "") == (groupe == "") || uuid.Validate(id) != nil {
		return "", false, errors.New("Donner un equipementId ou un groupeId rendu par lire_maison.") //nolint:staticcheck // phrase lue par Muse
	}
	return id, groupe != "", nil
}

func (p *Porte) commanderLumieres(ctx context.Context, sujet string, droits []string, o ordreLumieres) (Issue, error) {
	id, groupe, err := cibleValide(o.EquipementID, o.GroupeID)
	if err != nil {
		return Issue{}, err
	}
	corps := map[string]any{"capacite": "marche", "valeur": o.Allumee}
	switch {
	case (o.Allumee == nil) == (o.Intensite == nil):
		return Issue{}, errors.New("Donner allumee ou intensite, pas les deux.") //nolint:staticcheck // phrase lue par Muse
	case o.Intensite != nil:
		corps = map[string]any{"capacite": "niveau", "valeur": o.Intensite}
	}
	chemin := "/api/v1/equipements/" + id + "/commandes"
	if groupe {
		chemin = "/api/v1/groupes/" + id + "/commandes"
	}
	var i Issue
	err = p.envoyer(ctx, "commander_lumieres", sujet, droits, chemin, corps, &i)
	return i, err
}

func (p *Porte) demanderVolets(ctx context.Context, sujet string, droits []string, o ordreVolets) (Demande, error) {
	id, _, err := cibleValide(o.EquipementID, o.GroupeID)
	if err != nil {
		return Demande{}, err
	}
	var d Demande
	if err := p.envoyer(ctx, "demander_volets", sujet, droits, cheminVolets,
		map[string]any{"cibleId": id, "position": o.Position}, &d); err != nil {
		return Demande{}, err
	}
	d.AFaire = "Rien n'a bougé. Demander à la personne le code reçu sur son téléphone, puis appeler confirmer_volets."
	return d, nil
}

// envoyer porte une commande au hub et lit sa réponse dans « vers ». La trace
// ne contient ni la cible, ni le code.
func (p *Porte) envoyer(ctx context.Context, nom, sujet string, droits []string, chemin string, corps, vers any) error {
	debut := time.Now()
	statut, reponse, motif := 0, json.RawMessage(nil), ""
	b, err := json.Marshal(corps)
	if err == nil {
		statut, reponse, err = p.Hub.Demander(ctx, messages.Commande{
			Auteur: messages.Auteur{Sujet: sujet}, Methode: http.MethodPost, Chemin: chemin, Corps: b, Droits: droits,
		})
	}
	switch {
	case err != nil:
		motif, err = err.Error(), errSansReponse
	case statut >= http.StatusBadRequest:
		motif, err = refusDuHub(reponse)
	default:
		if err = lireReponse(statut, reponse, vers); err != nil {
			motif, err = "reponse_illisible", errSansReponse
		}
	}
	log := p.Log.With("outil", nom, "compte", sujet, "delaiMs", time.Since(debut).Milliseconds())
	if err != nil {
		log.Info("commande", "resultat", "echec", "motif", motif)
		return err
	}
	log.Info("commande", "resultat", "succes")
	return nil
}

var errSansReponse = errors.New("La maison n'a pas répondu : l'effet de la demande est inconnu.") //nolint:staticcheck // phrase lue par Muse

// refusDuHub rend le motif et l'explication du hub, écrite pour la personne.
func refusDuHub(corps json.RawMessage) (string, error) {
	var pb struct{ Motif, Detail string }
	if json.Unmarshal(corps, &pb) != nil || pb.Detail == "" {
		return "reponse_illisible", errSansReponse
	}
	if pb.Motif == "compte_sans_profil" {
		return pb.Motif, errProfil
	}
	return pb.Motif, errors.New(pb.Detail)
}

func lireReponse(statut int, corps json.RawMessage, vers any) error {
	issue, ok := vers.(*Issue)
	if !ok {
		return json.Unmarshal(corps, vers)
	}
	var r struct {
		Resultats []struct{ EquipementID, Resultat, Motif string } `json:"resultats"`
	}
	if err := json.Unmarshal(corps, &r); err != nil {
		return err
	}
	issue.Resultat = map[int]string{http.StatusOK: "fait", http.StatusAccepted: "en_cours", http.StatusMultiStatus: "en_partie"}[statut]
	if issue.Resultat == "" {
		return errors.New("statut inattendu")
	}
	for _, m := range r.Resultats {
		if m.Resultat != "succes" {
			issue.Echecs = append(issue.Echecs, Echec{m.EquipementID, m.Motif})
		}
	}
	return nil
}
