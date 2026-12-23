package tydom

// Description d'un équipement de la box, en lecture seule (E02 AD-12) : avant de
// commander, lire ce que le vrai thermostat permet. Le hub en marche n'appelle
// jamais /devices/meta.

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"net/http"
	"net/netip"
	"sort"
	"strings"
	"unicode"
)

const cheminMeta = "/devices/meta"

// Champ d'un équipement, tel que la box le décrit.
type Champ struct {
	Nom       string
	Attributs []string // « clé=valeur » : droits, bornes, valeurs admises
	Valeur    string   // valeur actuelle en JSON ; vide : la box n'en donne pas
	Validite  string
}

type champsBox []struct {
	ID        json.Number `json:"id"`
	Endpoints []struct {
		ID       json.Number                  `json:"id"`
		Metadata []map[string]json.RawMessage `json:"metadata"`
		Data     []map[string]json.RawMessage `json:"data"`
	} `json:"endpoints"`
}

// texteMax d'un attribut : une liste de valeurs admises dépasse un nom (AD-11).
const texteMax = 256

// propre borne un texte de la box et en retire les caractères de contrôle, qui
// agiraient sur le terminal.
func propre(s string) string {
	r := []rune(strings.Map(func(r rune) rune {
		if unicode.IsControl(r) {
			return -1
		}
		return r
	}, s))
	return string(r[:min(len(r), texteMax)])
}

// texte d'une valeur JSON, sans guillemets pour une chaîne.
func texte(v json.RawMessage) string {
	var s string
	if json.Unmarshal(v, &s) != nil {
		s = string(v)
	}
	return propre(s)
}

// Decrire se connecte avec l'accès donné et liste les champs d'un équipement.
func Decrire(ctx context.Context, relais string, hote netip.AddrPort, acces Acces, adresse string) (_ []Champ, err error) {
	if err := ValiderAdresse(adresse); err != nil {
		return nil, err
	}
	defer func() { err = acces.masquer(err) }()
	l, err := connecter(ctx, relais, hote, acces)
	if err != nil {
		return nil, err
	}
	defer l.conn.CloseNow()
	lctx, fin := context.WithCancel(ctx)
	defer fin()
	ignorer := func([]byte) {
		// Lecture seule : les messages poussés par la box ne servent pas.
	}
	go func() { _ = l.lire(lctx, ignorer) }()
	lire := func(chemin string) (champsBox, error) {
		corps, err := l.demander(ctx, dureesDefaut.connexion, http.MethodGet, chemin)
		if err != nil {
			return nil, err
		}
		var c champsBox
		if err := json.Unmarshal(corps, &c); err != nil {
			return nil, fmt.Errorf("réponse de la box illisible (%s)", chemin)
		}
		return c, nil
	}
	meta, err := lire(cheminMeta)
	if err != nil {
		return nil, err
	}
	donnees, err := lire(cheminEtats)
	if err != nil {
		return nil, err
	}
	champs := map[string]*Champ{}
	champ := func(nom string) *Champ {
		if champs[nom] == nil {
			champs[nom] = &Champ{Nom: nom}
		}
		return champs[nom]
	}
	for _, d := range meta {
		for _, e := range d.Endpoints {
			if d.ID.String()+"/"+e.ID.String() != adresse {
				continue
			}
			for _, m := range e.Metadata {
				c := champ(texte(m["name"]))
				for cle, v := range m {
					if cle != "name" {
						c.Attributs = append(c.Attributs, propre(cle)+"="+texte(v))
					}
				}
				sort.Strings(c.Attributs)
			}
		}
	}
	for _, d := range donnees {
		for _, e := range d.Endpoints {
			if d.ID.String()+"/"+e.ID.String() != adresse {
				continue
			}
			for _, x := range e.Data {
				c := champ(texte(x["name"]))
				c.Valeur, c.Validite = propre(string(x["value"])), texte(x["validity"])
			}
		}
	}
	if len(champs) == 0 {
		return nil, errors.New("équipement absent de la box : " + adresse)
	}
	out := make([]Champ, 0, len(champs))
	for _, c := range champs {
		out = append(out, *c)
	}
	sort.Slice(out, func(i, j int) bool { return out[i].Nom < out[j].Nom })
	return out, nil
}
