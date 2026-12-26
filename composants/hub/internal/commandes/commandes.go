// Package commandes est le chemin unique d'une commande d'équipement ou de
// groupe (E05 AD-4) : contrôle de la demande, contrôle du journal, envoi à la
// passerelle, écriture au journal et choix du motif. Il ignore HTTP et MQTT :
// « api » et « distant » traduisent les motifs dans leur protocole.
package commandes

import (
	"context"
	"errors"
	"log/slog"
	"time"

	"github.com/google/uuid"

	"github.com/vzwingma/NestorIA/composants/hub/internal/journal"
	"github.com/vzwingma/NestorIA/composants/hub/internal/modele"
	"github.com/vzwingma/NestorIA/composants/hub/internal/pilotage"
)

// Motifs de refus et d'échec.
const (
	Introuvable         = "introuvable"
	RequeteInvalide     = "requete_invalide"
	CapaciteAbsente     = "capacite_absente"
	ValeurInvalide      = "valeur_invalide"
	Injoignable         = "injoignable"
	Annulee             = "annulee"
	Remplacee           = "remplacee"
	SansAccuse          = "sans_accuse"
	JournalIndisponible = "journal_indisponible"
	ErreurInterne       = "erreur_interne"
	// CoupeeAuMur : lumière murale injoignable dans un groupe (AD-21).
	CoupeeAuMur = "coupee_au_mur"
	// MembresEnEchec : au moins un membre d'un groupe a échoué.
	MembresEnEchec = "membres_en_echec"
	// ThermostatArrete : un scénario ne relance pas un chauffage (E03 AD-23).
	ThermostatArrete = "thermostat_arrete"
)

// Issue d'une commande réussie (E05 AD-4). Une lumière est toujours
// confirmée ; un volet qui part est « accepté » (E02 AD-5).
type Issue string

// Issues possibles.
const (
	Confirmee Issue = "confirmee"
	Acceptee  Issue = "acceptee"
)

// Refus d'une commande : motif stable et explication.
type Refus struct {
	Motif, Detail string
}

func (r *Refus) Error() string { return r.Motif + " : " + r.Detail }

// resultatJournal : un incident de la maison est un échec, le reste un refus.
func resultatJournal(motif string) string {
	switch motif {
	case Injoignable, Annulee, SansAccuse, ErreurInterne:
		return journal.ResultatEchec
	}
	return journal.ResultatRefus
}

// Pilote commande un équipement et donne son état (pilotage.Multi).
type Pilote interface {
	pilotage.Commandeur
	Etat(id string) modele.Instantane
}

// Service exécute les commandes et les journalise.
type Service struct {
	Pilote  Pilote
	Journal *journal.Journal
	Log     *slog.Logger
	Noms    modele.Noms
}

// Journaliser écrit une entrée et l'annonce dans les logs.
func (s *Service) Journaliser(e journal.Entree) {
	s.ecrire(e)
	Annoncer(s.Log, s.Noms, e)
}

// ecrire écrit une entrée ; une panne est signalée sans bloquer.
func (s *Service) ecrire(e journal.Entree) {
	if err := s.Journal.Ecrire(e); err != nil {
		s.Log.Error("écriture du journal impossible", "erreur", err, "action", e.Action)
	}
}

// Refuser journalise le refus et le renvoie. Une commande dont le journal est
// indisponible n'est pas journalisée.
func (s *Service) Refuser(entree *journal.Entree, motif, detail string) *Refus {
	if motif != JournalIndisponible {
		entree.Resultat, entree.Motif = resultatJournal(motif), motif
		s.Journaliser(*entree)
	}
	return &Refus{motif, detail}
}

// refuserCoupeeAuMur : le journal et la réponse gardent « injoignable » ; les
// logs disent que la lumière est coupée au mur, ce qui n'est pas une panne.
func (s *Service) refuserCoupeeAuMur(entree *journal.Entree) *Refus {
	entree.Resultat, entree.Motif = resultatJournal(Injoignable), Injoignable
	s.ecrire(*entree)
	ligne := *entree
	ligne.Resultat, ligne.Motif = journal.ResultatRefus, CoupeeAuMur
	Annoncer(s.Log, s.Noms, ligne)
	return &Refus{Injoignable, "L'équipement est injoignable."}
}

// Controler vérifie une demande, d'équipement comme de groupe, puis que le
// journal peut être écrit : rien n'est envoyé sinon (AD-14). La valeur rendue
// est normalisée.
func (s *Service) Controler(entree *journal.Entree, capacite modele.Capacite, brute any,
	commandable func(modele.Capacite) bool, refusCapacite string) (any, *Refus) {
	entree.Capacite, entree.Valeur = string(capacite), brute
	if !capacite.Connue() {
		return nil, s.Refuser(entree, RequeteInvalide, "Capacité inconnue.")
	}
	if !commandable(capacite) {
		return nil, s.Refuser(entree, CapaciteAbsente, refusCapacite)
	}
	v, err := modele.NormaliserValeur(capacite, brute)
	if err != nil {
		return nil, s.Refuser(entree, ValeurInvalide, err.Error())
	}
	entree.Valeur = v
	if err := s.Journal.Pret(); err != nil {
		id := entree.EquipementID
		if entree.GroupeID != "" {
			id = entree.GroupeID
		}
		s.Log.Error("journal indisponible : commande refusée", "cible", s.Noms.De(id), "capacite", capacite, "erreur", err)
		return nil, &Refus{JournalIndisponible, "Le journal ne peut pas être écrit ; commande non envoyée."}
	}
	return v, nil
}

// Executer envoie une commande contrôlée et journalise son résultat. recu est
// l'instant d'arrivée de la demande, origine du délai.
func (s *Service) Executer(ctx context.Context, entree *journal.Entree, e modele.Equipement,
	capacite modele.Capacite, v any, recu time.Time) (modele.Etat, Issue, float64, *Refus) {
	etat, err := s.Pilote.Commander(ctx, e.ID, capacite, v)
	var refus *Refus
	switch {
	case err == nil:
	case errors.Is(err, modele.ErrInjoignable) && e.Murale && s.Pilote.Etat(e.ID).Disponibilite == modele.Injoignable:
		refus = s.refuserCoupeeAuMur(entree)
	case errors.Is(err, modele.ErrInjoignable):
		refus = s.Refuser(entree, Injoignable, "L'équipement est injoignable.")
	case errors.Is(err, context.Canceled) || errors.Is(err, context.DeadlineExceeded):
		// Le client est parti : ce n'est pas l'équipement qui est en cause.
		refus = s.Refuser(entree, Annulee, "Requête annulée par le client avant l'accusé.")
	case errors.Is(err, modele.ErrRemplacee):
		refus = s.Refuser(entree, Remplacee, "Une commande plus récente a remplacé celle-ci.")
	case errors.Is(err, modele.ErrSansAccuse):
		refus = s.Refuser(entree, SansAccuse, "L'équipement n'a pas confirmé la commande.")
	default:
		refus = s.Refuser(entree, Injoignable, "Commande impossible.")
		s.Log.Error("commande en échec : "+e.Nom, "erreur", err)
	}
	if refus != nil {
		return nil, "", 0, refus
	}
	delai := Millisecondes(time.Since(recu))
	entree.Resultat, entree.DelaiMs = journal.ResultatSucces, &delai
	s.Journaliser(*entree)
	if i := s.Pilote.Etat(e.ID); i.Mouvement != nil || i.Demande != nil {
		return etat, Acceptee, delai, nil
	}
	return etat, Confirmee, delai, nil
}

// Membre est le résultat d'un équipement d'un groupe.
type Membre struct {
	EquipementID string
	Resultat     string
	Motif        string
	DelaiMs      *float64
	Mouvement    *modele.Mouvement // volet parti vers sa cible
}

// Groupe est le résultat d'une commande de groupe.
type Groupe struct {
	Membres []Membre
	// EnEchec : au moins un membre n'a pas suivi, hors lumière coupée au mur.
	EnEchec bool
	// EnMouvement : au moins un volet est parti (E02 AD-5).
	EnMouvement bool
	DelaiMs     float64
}

// ExecuterGroupe commande chaque équipement et journalise une ligne par
// équipement puis une pour le groupe (E01-REQ-12, E01-REQ-15, AD-22).
func (s *Service) ExecuterGroupe(ctx context.Context, entree *journal.Entree, equipements []modele.Equipement,
	capacite modele.Capacite, v any, recu time.Time) (Groupe, *Refus) {
	// À distance, l'identifiant vient d'AWS (E05 AD-19).
	if entree.CommandeID == "" {
		commandeID, err := uuid.NewV7()
		if err != nil {
			return Groupe{}, s.Refuser(entree, ErreurInterne, "Commande impossible.")
		}
		entree.CommandeID = commandeID.String()
	}
	entree.Capacite, entree.Valeur = string(capacite), v

	resultats := pilotage.Diffuser(ctx, s.Pilote, pilotage.Ordres(equipements, capacite, v))
	g := Groupe{Membres: make([]Membre, 0, len(resultats))}
	for _, res := range resultats {
		m := s.membre(res, recu)
		g.Membres = append(g.Membres, m)
		g.EnMouvement = g.EnMouvement || m.Mouvement != nil
		if m.Resultat != journal.ResultatSucces && m.Motif != CoupeeAuMur {
			g.EnEchec = true
		}
		ligne := *entree
		ligne.Action, ligne.GroupeID, ligne.EquipementID = "commande", "", m.EquipementID
		ligne.Capacite, ligne.Valeur = string(res.Capacite), res.Valeur
		ligne.Resultat, ligne.Motif, ligne.DelaiMs = m.Resultat, m.Motif, m.DelaiMs
		s.ecrire(ligne)
		// Seuls les membres qui n'ont pas suivi ont leur ligne (AD-47).
		if m.Resultat != journal.ResultatSucces && m.Motif != CoupeeAuMur {
			Annoncer(s.Log, s.Noms, ligne)
		}
	}
	g.DelaiMs = Millisecondes(time.Since(recu))
	delai := g.DelaiMs
	entree.Resultat, entree.DelaiMs = journal.ResultatSucces, &delai
	if g.EnEchec {
		entree.Resultat, entree.Motif, entree.DelaiMs = journal.ResultatEchec, MembresEnEchec, nil
	}
	s.Journaliser(*entree)
	return g, nil
}

// membre traduit la réponse d'une passerelle en résultat de membre ; une
// lumière murale injoignable est coupée au mur, pas en échec (AD-21).
func (s *Service) membre(res pilotage.Resultat, recu time.Time) Membre {
	m := Membre{EquipementID: res.Equipement.ID, Resultat: journal.ResultatEchec}
	switch {
	case res.Err == nil:
		delai := Millisecondes(res.Fin.Sub(recu))
		m.Resultat, m.DelaiMs = journal.ResultatSucces, &delai
		m.Mouvement = s.Pilote.Etat(res.Equipement.ID).Mouvement
	// Une passerelle qui refuse la commande d'une lumière qu'elle dit joignable
	// reste un échec.
	case errors.Is(res.Err, modele.ErrInjoignable) && res.Equipement.Murale &&
		s.Pilote.Etat(res.Equipement.ID).Disponibilite == modele.Injoignable:
		m.Resultat, m.Motif = journal.ResultatRefus, CoupeeAuMur
	case errors.Is(res.Err, modele.ErrRemplacee):
		m.Resultat, m.Motif = journal.ResultatRefus, Remplacee
	case errors.Is(res.Err, modele.ErrSansAccuse):
		m.Motif = SansAccuse
	default:
		m.Motif = Injoignable
		if !errors.Is(res.Err, modele.ErrInjoignable) {
			s.Log.Error("commande en échec : "+res.Equipement.Nom, "erreur", res.Err)
		}
	}
	return m
}

// Millisecondes d'une durée, à la microseconde.
func Millisecondes(d time.Duration) float64 { return float64(d.Microseconds()) / 1000 }
