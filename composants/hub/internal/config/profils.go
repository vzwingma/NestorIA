package config

// profils.yaml : couleur d'accent et rôle de chaque personne (E06 AD-10, AD-61).

import (
	"errors"
	"fmt"
	"hash"
	"path/filepath"

	"github.com/vzwingma/NestorIA/composants/hub/internal/modele"
)

// FichierProfils est obligatoire : sans lui, personne ne serait administrateur.
const FichierProfils = "profils.yaml"

type fichierProfils struct {
	Profils []struct {
		ID      string `yaml:"id"`
		Alias   string `yaml:"alias"`
		Sujet   string `yaml:"sujet"`
		Couleur string `yaml:"couleur"`
		Role    string `yaml:"role"`
	} `yaml:"profils"`
}

// roles admis dans le fichier.
var roles = map[string]modele.Role{
	"administrateur": modele.Administrateur, "utilisateur": modele.Utilisateur, "invite": modele.Invite,
}

func chargerProfils(dir string, cfg *Config, h hash.Hash, ids, alias map[string]bool) error {
	chemin := filepath.Join(dir, FichierProfils)
	var fp fichierProfils
	lignes, err := lire(chemin, "profils", &fp, cfg, h)
	if err != nil {
		return err
	}
	sujets, administre := map[string]bool{}, false
	for i, p := range fp.Profils {
		ko := func(format string, a ...any) error {
			return &Erreur{chemin, ligne(lignes, i), fmt.Errorf("profil n°%d : "+format, append([]any{i + 1}, a...)...)}
		}
		if !modele.EstUUID(p.ID) || ids[p.ID] {
			return ko("id %q invalide ou déjà utilisé (UUID attendu)", p.ID)
		}
		ids[p.ID] = true
		if p.Alias != "" {
			if !reAlias.MatchString(p.Alias) || alias[p.Alias] {
				return ko("alias %q invalide ou déjà utilisé", p.Alias)
			}
			alias[p.Alias] = true
		}
		if p.Sujet == "" || sujets[p.Sujet] {
			return ko("sujet %q absent ou déjà utilisé", p.Sujet)
		}
		sujets[p.Sujet] = true
		couleur := modele.Couleur(p.Couleur)
		if couleur != modele.Jaune && couleur != modele.Bleu {
			return ko("couleur %q inconnue (jaune ou bleu)", p.Couleur)
		}
		role, connu := roles[p.Role]
		if !connu {
			return ko("role %q inconnu (administrateur, utilisateur ou invite)", p.Role)
		}
		administre = administre || role == modele.Administrateur
		cfg.Profils = append(cfg.Profils, modele.Profil{ID: p.ID, Alias: p.Alias, Sujet: p.Sujet, Couleur: couleur, Role: role})
	}
	if !administre {
		return &Erreur{chemin, 0, errors.New("aucun profil administrateur")}
	}
	return nil
}
