package commandes

import (
	"context"
	"fmt"
	"log/slog"
	"strconv"

	"github.com/vzwingma/NestorIA/composants/hub/internal/journal"
	"github.com/vzwingma/NestorIA/composants/hub/internal/modele"
)

// longueurAnnonce borne un texte venu d'un client dans les logs.
const longueurAnnonce = 200

var canaux = map[string]string{"locale": "en local", "distante": "à distance", "regle": "par un scénario"}

var motifs = map[string]string{
	Introuvable: "cible inconnue", RequeteInvalide: "requête invalide", CapaciteAbsente: "capacité absente",
	ValeurInvalide: "valeur invalide", Injoignable: "injoignable", Annulee: "requête annulée",
	Remplacee: "remplacée par une commande plus récente", SansAccuse: "sans confirmation",
	ErreurInterne: "erreur interne", CoupeeAuMur: "coupée au mur", MembresEnEchec: "au moins un membre en échec",
	ThermostatArrete:   "chauffage arrêté",
	"role_insuffisant": "rôle insuffisant", "expiree": "commande expirée", "hors_perimetre_distant": "hors du périmètre à distance",
	"corps_trop_grand": "demande trop grande", "releve_en_cours": "relevé déjà en cours", "manque": "manqué",
	"conditions_non_remplies": "conditions non remplies", "alerte_resolue": "alerte déjà résolue",
	"sans_rappel": "alerte sans rappel",
}

// actions : les demandes sans capacité, telles que les logs les nomment.
var actions = map[string]string{"ete": "Été", "releve_maillage": "relevé du maillage", "etat_scenario": "état", laisserOuvert: "laisser ouvert"}

// laisserOuvert vise un équipement sans capacité : son nom est celui de l'action.
const laisserOuvert = "laisser_ouvert"

// Motif en clair d'un code de refus ou d'échec ; le code s'il est inconnu.
func Motif(code string) string {
	if m, ok := motifs[code]; ok {
		return m
	}
	return code
}

// Annoncer écrit dans les logs la commande que le journal vient de recevoir
// (AD-47) : le journal reste la référence, les autres entrées sont ignorées.
func Annoncer(log *slog.Logger, noms modele.Noms, e journal.Entree) {
	if log == nil || e.Type != "commande" {
		return
	}
	phrase := couper(sujet(noms, e))
	if canal, ok := canaux[e.Origine.Canal]; ok {
		phrase += ", " + canal
	}
	niveau := slog.LevelInfo
	if e.Resultat != journal.ResultatSucces {
		issue := "échec"
		if e.Resultat == journal.ResultatRefus {
			issue = "refusée"
		}
		phrase += ", " + issue + " (" + Motif(e.Motif) + ")"
		if e.Motif != Remplacee && e.Motif != CoupeeAuMur {
			niveau = slog.LevelWarn
		}
	}
	log.Log(context.Background(), niveau, phrase)
}

// sujet : « cible : capacité = valeur », « réglage = valeur » ou l'action seule.
func sujet(noms modele.Noms, e journal.Entree) string {
	cible := e.GroupeID
	for _, id := range []string{e.EquipementID, e.ScenarioID} {
		if cible == "" {
			cible = id
		}
	}
	quoi := e.Capacite
	switch {
	case quoi != "":
	case cible != "" && e.Action != laisserOuvert:
		quoi = "état"
	default:
		quoi = e.Action
		if a, ok := actions[quoi]; ok {
			quoi = a
		}
	}
	if v := texte(e.Valeur); v != "" {
		quoi += " = " + v
	}
	if cible == "" {
		return quoi
	}
	return noms.De(cible) + " : " + quoi
}

func texte(v any) string {
	switch x := v.(type) {
	case nil:
		return ""
	case bool:
		if x {
			return "oui"
		}
		return "non"
	case float64:
		return strconv.FormatFloat(x, 'f', -1, 64)
	default:
		return couper(fmt.Sprint(x))
	}
}

func couper(s string) string {
	if r := []rune(s); len(r) > longueurAnnonce {
		return string(r[:longueurAnnonce]) + "…"
	}
	return s
}
