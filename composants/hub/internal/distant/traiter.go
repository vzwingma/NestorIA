package distant

import (
	"bytes"
	"context"
	"encoding/json"
	"io"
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
	echeanceMax       = 30 * time.Second // AD-3
	tailleMaxCommande = 4096
	canalDistant      = "distante"
)

// traiter exécute une commande reçue et renvoie la réponse à publier ; nil si
// le message ne permet pas de répondre (identifiant de commande illisible).
func (l *Liaison) traiter(ctx context.Context, brut []byte) *Reponse {
	recu := time.Now()
	var c Commande
	dec := json.NewDecoder(bytes.NewReader(brut))
	dec.DisallowUnknownFields()
	erreur := dec.Decode(&c)
	if erreur == nil {
		if _, err := dec.Token(); err != io.EOF {
			erreur = io.ErrUnexpectedEOF
		}
	}
	// L'identifiant entre dans le sujet de la réponse : un UUID, rien d'autre.
	id, err := uuid.Parse(c.CommandeID)
	if len(brut) > tailleMaxCommande || err != nil || id.String() != c.CommandeID {
		l.o.Log.Warn("message distant illisible, ignoré", "octets", len(brut))
		return nil
	}
	entree := journal.Entree{
		Heure: recu, Type: "commande", Auteur: &journal.Auteur{Sujet: c.Auteur.Sujet, Role: c.Auteur.Role},
		Origine: journal.Origine{Canal: canalDistant}, Nature: journal.NatureHumain,
		Action: "commande", EquipementID: c.EquipementID, CommandeID: c.CommandeID,
		Capacite: string(c.Capacite), Valeur: c.Valeur,
	}
	rep := &Reponse{Version: VersionMessages, CommandeID: c.CommandeID}
	refuser := func(motif, detail string) *Reponse {
		return rep.refus(l.o.Commandes.Refuser(&entree, motif, detail), recu)
	}
	switch {
	case erreur != nil || c.Version != VersionMessages || c.Nature != journal.NatureHumain ||
		c.Auteur.Sujet == "" || c.Valeur == nil:
		return refuser(commandes.RequeteInvalide, "Commande distante illisible.")
	case c.ExpireLe.Before(recu) || c.ExpireLe.After(recu.Add(echeanceMax)):
		return refuser(Expiree, "Commande arrivée hors de son échéance.")
	case c.Auteur.Role != jeton.RoleAdmin:
		return refuser(RoleInsuffisant, "Réservé aux administrateurs.")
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

func (l *Liaison) equipement(id string) (modele.Equipement, bool) {
	for _, e := range l.o.Equipements {
		if e.ID == id {
			return e, true
		}
	}
	return modele.Equipement{}, false
}
