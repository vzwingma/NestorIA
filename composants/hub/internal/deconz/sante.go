package deconz

// Santé et maillage pour la supervision (AD-32, AD-34) : lectures seules, qui
// ne touchent ni à l'état ni à l'accusé des commandes.

import (
	"context"
	"errors"
	"sort"
	"strings"
	"time"

	"github.com/vzwingma/NestorIA/composants/hub/internal/modele"
)

// Repond vérifie que l'API de deCONZ répond.
func (a *Adaptateur) Repond(ctx context.Context) error {
	var conf map[string]any
	return a.rest.lire(ctx, "/config", &conf)
}

// Sante relit /lights et /sensors. Pour un équipement à plusieurs ressources :
// émission la plus récente, pile la plus basse, injoignable si l'une l'est.
// Un équipement sans ressource est injoignable.
func (a *Adaptateur) Sante(ctx context.Context) (map[string]modele.Sante, error) {
	out := make(map[string]modele.Sante, len(a.equipement))
	trouve := map[string]bool{}
	for id := range a.equipement {
		out[id] = modele.Sante{Joignable: true}
	}
	for _, genre := range []string{genreLumieres, genreCapteurs} {
		var l map[string]ressource
		if err := a.rest.lire(ctx, "/"+genre, &l); err != nil {
			return nil, err
		}
		for _, r := range l {
			if ignoree(r) {
				continue
			}
			id, ok := a.rattacher(r.UniqueID) // table fixée à la création
			if !ok {
				continue
			}
			trouve[id] = true
			s := out[id]
			if j, connue := joignable(genre, r.State, r.Config); connue && !j {
				s.Joignable = false
			}
			if f, ok := r.Config["battery"].(float64); ok {
				if p := int(f); s.Pile == nil || p < *s.Pile {
					s.Pile = &p
				}
			}
			if t, ok := heureDeconz(r.LastSeen); ok && t.After(s.DerniereEmission) {
				s.DerniereEmission = t.UTC()
			}
			out[id] = s
		}
	}
	for id, s := range out {
		if !trouve[id] {
			s.Joignable = false
			out[id] = s
		}
	}
	return out, nil
}

// Maillage lit GET /topology (fork vzwingma/deCONZ-rest-plugin) : nil sans
// erreur si ce deCONZ ne le fournit pas (404).
func (a *Adaptateur) Maillage(ctx context.Context) (*modele.Maillage, error) {
	var conf struct {
		BridgeID string `json:"bridgeid"`
	}
	if err := a.rest.lire(ctx, "/config", &conf); err != nil {
		return nil, err
	}
	var topologie struct {
		Liens []struct {
			Source string `json:"source"`
			Cible  string `json:"target"`
			Lqi    int    `json:"lqi"`
		} `json:"links"`
	}
	if err := a.rest.lire(ctx, "/topology", &topologie); err != nil {
		if errors.Is(err, errRessourceAbsente) {
			return nil, nil
		}
		return nil, err
	}
	// Équipement par adresse MAC (l'adresse déclarée ajoute l'endpoint).
	parMAC := map[string]string{}
	for id, e := range a.equipement {
		mac, _, _ := strings.Cut(e.Adresse, "-")
		if actuel, ok := parMAC[mac]; !ok || id < actuel {
			parMAC[mac] = id
		}
	}
	m := &modele.Maillage{ReleveLe: time.Now().UTC(), Noeuds: []modele.Noeud{}, Liens: []modele.Lien{}}
	vus := map[string]bool{}
	noeud := func(mac string) {
		if vus[mac] {
			return
		}
		vus[mac] = true
		n := modele.Noeud{ID: mac, Genre: modele.NoeudInconnu}
		if strings.EqualFold(strings.ReplaceAll(mac, ":", ""), conf.BridgeID) {
			n.Genre = modele.NoeudCoordinateur
		} else if id, ok := parMAC[mac]; ok {
			n.Genre, n.EquipementID = modele.NoeudEquipement, id
		}
		m.Noeuds = append(m.Noeuds, n)
	}
	for _, l := range topologie.Liens {
		source, cible := strings.ToLower(l.Source), strings.ToLower(l.Cible)
		if source == "" || cible == "" {
			continue
		}
		noeud(source)
		noeud(cible)
		m.Liens = append(m.Liens, modele.Lien{Source: source, Cible: cible, Lqi: l.Lqi})
	}
	sort.Slice(m.Noeuds, func(i, j int) bool { return m.Noeuds[i].ID < m.Noeuds[j].ID })
	return m, nil
}
