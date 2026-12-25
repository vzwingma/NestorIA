package api

// Par AWS ne sortent ni adresse matérielle ni identifiant de compte
// (E05-REQ-12, E06 AD-30).

import (
	"fmt"
	"regexp"

	"github.com/vzwingma/NestorIA/composants/hub/internal/config"
	"github.com/vzwingma/NestorIA/composants/hub/internal/modele"
)

const masque = "masqué"

var (
	// Adresse MAC ou EUI-64, avec l'endpoint et le cluster de deCONZ, ou adresse
	// IEEE de Zigbee2MQTT (« 0x » et 16 chiffres).
	adresseMaterielle = regexp.MustCompile(`(?i)\b0x[0-9a-f]{16}\b|\b(?:[0-9a-f]{2}[:-]){5}(?:[0-9a-f]{2}[:-]){0,2}[0-9a-f]{2}(?:-[0-9a-f]{2}(?:-[0-9a-f]{4})?)?\b`)
	sujetDeProfil     = regexp.MustCompile(`(\bsujet:[ \t]*)("[^"\n]*"|'[^'\n]*'|[^\s,}#]+)`)
)

func masquerFichiers(fichiers []config.Fichier) []config.Fichier {
	out := make([]config.Fichier, len(fichiers))
	for i, f := range fichiers {
		f.Contenu = adresseMaterielle.ReplaceAllString(f.Contenu, masque)
		out[i] = config.Fichier{Nom: f.Nom, Contenu: sujetDeProfil.ReplaceAllString(f.Contenu, "${1}"+masque)}
	}
	return out
}

// masquerMaillage rend une copie dont chaque nœud porte, à la place de son
// adresse, son équipement, « coordinateur » ou « inconnu-N ».
func masquerMaillage(m *modele.Maillage) *modele.Maillage {
	ids := map[string]string{}
	inconnus := 0
	out := &modele.Maillage{ReleveLe: m.ReleveLe, Noeuds: []modele.Noeud{}, Liens: []modele.Lien{}}
	for _, n := range m.Noeuds {
		adresse := n.ID
		switch {
		case n.EquipementID != "":
			n.ID = n.EquipementID
		case n.Genre == modele.NoeudCoordinateur:
			n.ID = modele.NoeudCoordinateur
		default:
			inconnus++
			n.ID = fmt.Sprintf("%s-%d", modele.NoeudInconnu, inconnus)
		}
		ids[adresse] = n.ID
		out.Noeuds = append(out.Noeuds, n)
	}
	for _, l := range m.Liens {
		source, okS := ids[l.Source]
		cible, okC := ids[l.Cible]
		if okS && okC {
			out.Liens = append(out.Liens, modele.Lien{Source: source, Cible: cible, Lqi: l.Lqi})
		}
	}
	return out
}
