package config

import (
	"errors"
	"fmt"
	"hash"
	"path/filepath"
	"strings"

	"github.com/vzwingma/NestorIA/composants/hub/internal/modele"
)

type fichierGroupes struct {
	Groupes []struct {
		ID      string   `yaml:"id"`
		Alias   string   `yaml:"alias"`
		Nom     string   `yaml:"nom"`
		Famille string   `yaml:"famille"`
		PieceID string   `yaml:"pieceId"`
		Membres []string `yaml:"membres"`
	} `yaml:"groupes"`
}

// chargerGroupes lit et valide groupes.yaml, après les pièces et les
// équipements : références, familles et absence de cycle (E01-REQ-13). Une
// liste vide est permise ; l'absence du fichier ne l'est pas.
func chargerGroupes(dir string, cfg *Config, h hash.Hash, pieces, ids, alias map[string]bool) error {
	chemin := filepath.Join(dir, FichierGroupes)
	var f fichierGroupes
	lignes, err := lire(chemin, "groupes", &f, cfg, h)
	if err != nil {
		return err
	}
	ko := func(i int, format string, a ...any) error {
		return &Erreur{chemin, ligne(lignes, i), fmt.Errorf("groupe n°%d : "+format, append([]any{i + 1}, a...)...)}
	}
	equipements := map[string]modele.Equipement{}
	for _, e := range cfg.Equipements {
		equipements[e.ID] = e
	}
	// Identités d'abord : un membre peut désigner un groupe déclaré plus loin.
	rang, noms := map[string]int{}, map[string]bool{}
	for i, g := range f.Groupes {
		if err := verifierIdentite(g.ID, g.Alias, g.Nom, ids, alias); err != nil {
			return ko(i, "%v", err)
		}
		if noms[g.Nom] {
			return ko(i, "nom %q déjà utilisé par un autre groupe", g.Nom)
		}
		noms[g.Nom], rang[g.ID] = true, i
		if !modele.Famille(g.Famille).Connue() {
			return ko(i, "famille %q non prise en charge (attendu : %s, %s)", g.Famille, modele.FamilleLumieres, modele.FamillePrises)
		}
		if g.PieceID != "" && !pieces[g.PieceID] {
			return ko(i, "pieceId %q ne renvoie à aucune pièce", g.PieceID)
		}
		if len(g.Membres) == 0 {
			return ko(i, "au moins un membre est attendu")
		}
	}
	for i, g := range f.Groupes {
		vus := map[string]bool{}
		for _, m := range g.Membres {
			if vus[m] {
				return ko(i, "membre %s en double", m)
			}
			vus[m] = true
			if e, ok := equipements[m]; ok {
				if !modele.Famille(g.Famille).Admet(e.Type) {
					return ko(i, "l'équipement %q (type %s) n'est pas admis dans la famille %s", e.Nom, e.Type, g.Famille)
				}
				continue
			}
			j, ok := rang[m]
			if !ok {
				return ko(i, "membre %q inconnu (ni équipement ni groupe)", m)
			}
			if f.Groupes[j].Famille != g.Famille {
				return ko(i, "le groupe %q est de la famille %s, pas %s", f.Groupes[j].Nom, f.Groupes[j].Famille, g.Famille)
			}
		}
	}
	for i, g := range f.Groupes {
		fautif := i // groupe en cause, pour la ligne de l'erreur
		var finals []string
		var chemins []string // noms des groupes en cours de développement
		enCours, ajoutes, faits := map[string]bool{}, map[string]bool{}, map[string]bool{}
		var developper func(id string) error
		developper = func(id string) error {
			j, estGroupe := rang[id]
			if !estGroupe {
				if !ajoutes[id] {
					ajoutes[id], finals = true, append(finals, id)
				}
				return nil
			}
			if enCours[id] {
				fautif = j
				debut := 0
				for k, n := range chemins {
					if n == f.Groupes[j].Nom {
						debut = k
					}
				}
				return errors.New("groupe circulaire : " + strings.Join(append(chemins[debut:], f.Groupes[j].Nom), " → "))
			}
			if faits[id] {
				return nil
			}
			enCours[id], chemins = true, append(chemins, f.Groupes[j].Nom)
			for _, m := range f.Groupes[j].Membres {
				if err := developper(m); err != nil {
					return err
				}
			}
			enCours[id], faits[id], chemins = false, true, chemins[:len(chemins)-1]
			return nil
		}
		if err := developper(g.ID); err != nil {
			return ko(fautif, "%v", err)
		}
		groupe := modele.Groupe{
			ID: g.ID, Alias: g.Alias, Nom: g.Nom, Famille: modele.Famille(g.Famille), PieceID: g.PieceID,
			Membres: g.Membres, EquipementIDs: finals, Capacites: []modele.Capacite{modele.Marche},
		}
		for _, id := range finals {
			if equipements[id].A(modele.Niveau) {
				groupe.Capacites = append(groupe.Capacites, modele.Niveau)
				break
			}
		}
		cfg.Groupes = append(cfg.Groupes, groupe)
	}
	return nil
}
