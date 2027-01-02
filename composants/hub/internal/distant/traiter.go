package distant

import (
	"bytes"
	"context"
	"encoding/json"
	"io"
	"net/http"
	"runtime/debug"
	"strings"
	"time"

	"github.com/google/uuid"

	"github.com/vzwingma/NestorIA/composants/hub/internal/commandes"
	"github.com/vzwingma/NestorIA/composants/hub/internal/jeton"
	"github.com/vzwingma/NestorIA/composants/hub/internal/journal"
	"github.com/vzwingma/NestorIA/composants/hub/internal/modele"
)

// Motifs propres au canal distant.
const (
	Expiree           = "expiree"
	RoleInsuffisant   = "role_insuffisant"
	HorsPerimetre     = "hors_perimetre_distant"
	ReponseTropGrande = "reponse_trop_grande"
	compteSansProfil  = "compte_sans_profil"
	rolePortier       = "portier"
	cheminTicket      = "/api/v1/comptes/association"
	// cheminAssistant est la seule route ouverte à un assistant (E09 AD-22).
	cheminAssistant   = "/api/v1/maison"
	echeanceMax       = 30 * time.Second // AD-3
	tailleMaxCommande = 4096
	tailleMaxRequete  = 32 << 10   // corps de 4096 octets et chemin de 512, une fois échappés en JSON
	tailleMaxReponse  = 100 * 1000 // AWS IoT Core refuse au-delà de 128 ko
	canalDistant      = "distante"
	canalIA           = "ia"
)

// decoder lit un seul objet JSON, sans champ inconnu ni reste.
func decoder(brut []byte, cible any) error {
	dec := json.NewDecoder(bytes.NewReader(brut))
	dec.DisallowUnknownFields()
	if err := dec.Decode(cible); err != nil {
		return err
	}
	if _, err := dec.Token(); err != io.EOF {
		return io.ErrUnexpectedEOF
	}
	return nil
}

func estID(s string) bool {
	id, err := uuid.Parse(s)
	return err == nil && id.String() == s
}

func horsEcheance(expire, recu time.Time) bool {
	return expire.Before(recu) || expire.After(recu.Add(echeanceMax))
}

// traiter répond à un message ; un message ou une réponse nil ne dit rien. Le
// type de la réponse suit la version du message (AD-22).
//
// Rien d'ici ne doit arrêter le hub (AD-24) : « executer » répond à une panique
// de l'API locale, celle du reste laisse le message sans réponse.
func (l *Liaison) traiter(ctx context.Context, brut []byte, assistant bool) (commandeID string, reponse any) {
	recu := time.Now()
	defer func() {
		if p := recover(); p != nil {
			l.o.Log.Error("erreur interne sur un message distant", "erreur", p, "pile", string(debug.Stack()))
			commandeID, reponse = "", nil
		}
	}()
	var entete struct {
		Version    int    `json:"version"`
		CommandeID string `json:"commandeId"`
	}
	if json.Unmarshal(brut, &entete) == nil && entete.Version == VersionMessages {
		if rep := l.relayer(ctx, brut, recu, assistant); rep != nil {
			return rep.CommandeID, rep
		}
		return "", nil
	}
	// Un assistant n'envoie que des requêtes de version 2.
	if assistant {
		l.o.Log.Warn("message d'assistant illisible, ignoré", "octets", len(brut))
		return "", nil
	}
	if rep := l.commander(ctx, brut, recu); rep != nil {
		return rep.CommandeID, rep
	}
	return "", nil
}

// relayer fait traiter une requête de version 2 par l'API locale (AD-19).
func (l *Liaison) relayer(ctx context.Context, brut []byte, recu time.Time, assistant bool) *ReponseRequete {
	var q Requete
	erreur := decoder(brut, &q)
	q.Assistant = assistant
	if len(brut) > tailleMaxRequete || !estID(q.CommandeID) {
		l.o.Log.Warn("message distant illisible, ignoré", "octets", len(brut))
		return nil
	}
	rep := &ReponseRequete{Version: VersionMessages, CommandeID: q.CommandeID}
	refuser := func(statut int, motif, detail string) *ReponseRequete {
		l.refuserRequete(q, recu, motif, detail)
		return rep.finir(statut, probleme(statut, motif, detail), recu)
	}
	// Jamais au journal : n'importe quelle tentative de connexion la provoque.
	if q.Auteur.Role == rolePortier && !assistant {
		statut := http.StatusNotFound
		if erreur == nil && !horsEcheance(q.ExpireLe, recu) {
			statut = l.repondreAuPortier(q)
		}
		return rep.finir(statut, nil, recu)
	}
	switch {
	case erreur != nil || q.Nature != journal.NatureHumain || (q.Auteur.Sujet == "") != (q.Auteur.Role == jeton.RoleInvite) ||
		(q.Methode != http.MethodGet && q.Methode != http.MethodPost && q.Methode != http.MethodPut):
		return refuser(http.StatusBadRequest, commandes.RequeteInvalide, "Requête distante illisible.")
	case horsEcheance(q.ExpireLe, recu):
		return refuser(http.StatusGatewayTimeout, Expiree, "Demande arrivée hors de son échéance.")
	// Rôle donné par AWS à tout compte admis ; l'API locale applique le profil,
	// ou contrôle le pass d'un invité (E07 AD-3).
	case q.Auteur.Role != jeton.RoleAdmin && q.Auteur.Role != jeton.RoleInvite:
		return refuser(http.StatusForbidden, RoleInsuffisant, "Ce compte n'est pas admis à distance.")
	}
	if assistant {
		// Ni invité, ni autre route que la lecture de la maison (E09 AD-22).
		if q.Auteur.Role != jeton.RoleAdmin || q.Methode != http.MethodGet || q.Chemin != cheminAssistant {
			return refuser(http.StatusForbidden, HorsPerimetre, "Cette demande n'est pas accordée à l'assistant.")
		}
		q.Auteur.Role = string(modele.Utilisateur)
	}
	statut, corps := l.executer(ctx, q, recu)
	if len(corps) > tailleMaxReponse {
		l.o.Log.Error("réponse trop grande pour AWS", "commandeId", q.CommandeID, "octets", len(corps))
		statut = http.StatusBadGateway
		corps = probleme(statut, ReponseTropGrande, "La réponse de la maison est trop grande.")
	}
	return rep.finir(statut, corps, recu)
}

// repondreAuPortier dit si une association de compte est en cours. Le portier
// n'obtient rien d'autre, et n'écrit rien au journal.
func (l *Liaison) repondreAuPortier(q Requete) int {
	if q.Methode != http.MethodGet || q.Chemin != cheminTicket || q.Auteur.Sujet != "" ||
		l.o.TicketAttendu == nil || !l.o.TicketAttendu() {
		return http.StatusNotFound
	}
	return http.StatusOK
}

// executer rattrape une panique : à distance, rien ne doit arrêter le hub (AD-24).
func (l *Liaison) executer(ctx context.Context, q Requete, recu time.Time) (statut int, corps []byte) {
	defer func() {
		if p := recover(); p != nil {
			l.o.Log.Error("erreur interne pendant une requête distante", "commandeId", q.CommandeID, "erreur", p, "pile", string(debug.Stack()))
			statut = http.StatusInternalServerError
			corps = probleme(statut, commandes.ErreurInterne, "Erreur interne du hub.")
		}
	}()
	return l.o.Servir(ctx, q, recu)
}

// refuserRequete journalise le refus, sauf celui d'une lecture en retard : rien
// n'était demandé à la maison, et chaque ligne s'écrit sur la carte SD.
func (l *Liaison) refuserRequete(q Requete, recu time.Time, motif, detail string) {
	chemin, _, _ := strings.Cut(q.Chemin, "?")
	if motif == Expiree && q.Methode == http.MethodGet {
		l.o.Log.Warn("lecture distante hors délai", "chemin", chemin, "retard", recu.Sub(q.EmiseLe))
		return
	}
	// Ce qui était demandé, si le corps se lit (E05-REQ-08, INV-6).
	var demande struct {
		Capacite string `json:"capacite"`
		Valeur   any    `json:"valeur"`
	}
	_ = json.Unmarshal(q.Corps, &demande)
	auteur, canal := q.Auteur, canalDistant
	if q.Assistant {
		auteur.Role, canal = string(modele.PlusBas(modele.Role(auteur.Role), modele.Utilisateur)), canalIA
	}
	l.o.Commandes.Refuser(&journal.Entree{
		Heure: recu, Type: "commande", Auteur: l.auteur(auteur),
		Origine: journal.Origine{Canal: canal}, Nature: journal.NatureHumain,
		Action: "requete_refusee " + q.Methode + " " + chemin, CommandeID: q.CommandeID,
		Capacite: demande.Capacite, Valeur: demande.Valeur,
	}, motif, detail)
}

func (rep *ReponseRequete) finir(statut int, corps []byte, recu time.Time) *ReponseRequete {
	rep.Statut, rep.Corps, rep.DelaiHubMs = statut, corps, commandes.Millisecondes(time.Since(recu))
	return rep
}

// probleme : même forme d'erreur que l'API locale.
func probleme(statut int, motif, detail string) []byte {
	corps, _ := json.Marshal(map[string]any{
		"type": "https://github.com/vzwingma/NestorIA/blob/main/docs/hub/api.md#erreurs", "title": http.StatusText(statut), "status": statut, "motif": motif, "detail": detail,
	})
	return corps
}

// commander exécute une commande de version 1 et renvoie la réponse à publier ; nil si
// le message ne permet pas de répondre (identifiant de commande illisible).
func (l *Liaison) commander(ctx context.Context, brut []byte, recu time.Time) *Reponse {
	var c Commande
	erreur := decoder(brut, &c)
	// L'identifiant entre dans le sujet de la réponse : un UUID, rien d'autre.
	if len(brut) > tailleMaxCommande || !estID(c.CommandeID) {
		l.o.Log.Warn("message distant illisible, ignoré", "octets", len(brut))
		return nil
	}
	entree := journal.Entree{
		Heure: recu, Type: "commande", Auteur: l.auteur(c.Auteur),
		Origine: journal.Origine{Canal: canalDistant}, Nature: journal.NatureHumain,
		Action: "commande", EquipementID: c.EquipementID, CommandeID: c.CommandeID,
		Capacite: string(c.Capacite), Valeur: c.Valeur,
	}
	rep := &Reponse{Version: versionCommandes, CommandeID: c.CommandeID}
	refuser := func(motif, detail string) *Reponse {
		return rep.refus(l.o.Commandes.Refuser(&entree, motif, detail), recu)
	}
	switch {
	case erreur != nil || c.Version != versionCommandes || c.Nature != journal.NatureHumain ||
		c.Auteur.Sujet == "" || c.Valeur == nil:
		return refuser(commandes.RequeteInvalide, "Commande distante illisible.")
	case horsEcheance(c.ExpireLe, recu):
		return refuser(Expiree, "Commande arrivée hors de son échéance.")
	case c.Auteur.Role != jeton.RoleAdmin:
		return refuser(RoleInsuffisant, "Ce compte n'est pas admis à distance.")
	}
	if _, connu := l.personne(c.Auteur.Sujet); !connu {
		return refuser(compteSansProfil, "Ce compte n'est associé à personne de la maison.")
	}
	e, ok := l.equipement(c.EquipementID)
	if !ok {
		return refuser(commandes.Introuvable, "Équipement inconnu.")
	}
	// La liste de ce qui se commande à distance est dans le code (AD-5).
	if (e.Type != modele.Lumiere && e.Type != modele.LumiereSwitch) || (c.Capacite != modele.Marche && c.Capacite != modele.Niveau) {
		return refuser(HorsPerimetre, "Cet équipement ne se commande pas à distance.")
	}
	v, r := l.o.Commandes.Controler(&entree, c.Capacite, c.Valeur, e.Commandable, "L'équipement n'a pas cette capacité commandable.")
	if r != nil {
		return rep.refus(r, recu)
	}
	etat, _, _, r := l.o.Commandes.Executer(ctx, &entree, e, c.Capacite, v, recu)
	if r != nil {
		return rep.refus(r, recu)
	}
	i := l.o.Commandes.Pilote.Etat(e.ID)
	eq := &Equipement{ID: e.ID, Disponibilite: i.Disponibilite, Etat: etat}
	if !i.MisAJour.IsZero() {
		m := i.MisAJour.UTC()
		eq.MisAJour = &m
	}
	rep.Resultat, rep.Equipement, rep.DelaiHubMs = journal.ResultatSucces, eq, commandes.Millisecondes(time.Since(recu))
	return rep
}

func (rep *Reponse) refus(r *commandes.Refus, recu time.Time) *Reponse {
	rep.Resultat, rep.Motif, rep.Detail = journal.ResultatRefus, r.Motif, r.Detail
	switch r.Motif {
	case commandes.Injoignable, commandes.Annulee, commandes.SansAccuse, commandes.JournalIndisponible, commandes.ErreurInterne:
		rep.Resultat = journal.ResultatEchec
	}
	rep.DelaiHubMs = commandes.Millisecondes(time.Since(recu))
	return rep
}

func (l *Liaison) auteur(a Auteur) *journal.Auteur {
	sujet, _ := l.personne(a.Sujet)
	return &journal.Auteur{Sujet: sujet, Role: l.o.Role(sujet, a.Role)}
}

func (l *Liaison) personne(compte string) (string, bool) {
	if l.o.Personne == nil || compte == "" {
		return compte, true
	}
	return l.o.Personne(compte)
}

func (l *Liaison) equipement(id string) (modele.Equipement, bool) {
	for _, e := range l.o.Equipements {
		if e.ID == id {
			return e, true
		}
	}
	return modele.Equipement{}, false
}
