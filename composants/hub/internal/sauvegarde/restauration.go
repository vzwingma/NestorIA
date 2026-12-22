package sauvegarde

import (
	"context"
	"errors"
	"fmt"
	"io/fs"
	"os"
	"path/filepath"
	"slices"
	"strings"
	"time"

	"github.com/vzwingma/NestorIA/composants/hub/internal/secrets"
)

// Bilan d'une restauration.
type Bilan struct {
	Archive  string
	Le       time.Time
	Fichiers []string // fichiers écrits dans le volume
	// Ecarts : fichiers de configuration différents de ceux de l'image. La
	// configuration en service reste celle de l'image signée (INV-7).
	Ecarts []string
}

// plusRecente cherche l'archive écrite en dernier.
func plusRecente(ctx context.Context, n *NAS) (nom string, le time.Time, err error) {
	var noms []string
	for j := range time.Weekday(7) {
		noms = append(noms, nomJour(j))
	}
	for m := time.January; m <= time.December; m++ {
		noms = append(noms, nomMois(m))
	}
	for _, candidat := range noms {
		t, err := n.modifieLe(ctx, candidat)
		if errors.Is(err, errAbsent) {
			continue
		}
		if err != nil {
			return "", le, err
		}
		if t.After(le) {
			nom, le = candidat, t
		}
	}
	if nom == "" {
		return "", le, errors.New("aucune archive sur le NAS")
	}
	return nom, le, nil
}

// Restaurer écrit dans donnees les fichiers de l'archive la plus récente. Un
// volume déjà rempli n'est écrasé qu'avec remplacer (AD-38).
func Restaurer(ctx context.Context, n *NAS, cle secrets.Cle, donnees string, config map[string]string, remplacer bool) (Bilan, error) {
	var b Bilan
	if !remplacer {
		var presents []string
		for _, f := range fichiersDonnees {
			_, err := os.Stat(filepath.Join(donnees, f))
			if err == nil {
				presents = append(presents, f)
			} else if !errors.Is(err, fs.ErrNotExist) {
				return b, err
			}
		}
		if len(presents) > 0 {
			return b, fmt.Errorf("le volume contient déjà %s : ajoutez --remplacer pour les écraser", strings.Join(presents, ", "))
		}
	}
	var err error
	if b.Archive, b.Le, err = plusRecente(ctx, n); err != nil {
		return b, err
	}
	data, err := n.lire(ctx, b.Archive, tailleMax)
	if err != nil {
		return b, err
	}
	fichiers, err := extraire(cle, data)
	if err != nil {
		return b, err
	}
	for _, f := range fichiersDonnees {
		contenu, ok := fichiers[f]
		if !ok {
			continue
		}
		if err := secrets.EcrireAtomique(filepath.Join(donnees, f), contenu); err != nil {
			return b, err
		}
		b.Fichiers = append(b.Fichiers, f)
	}
	for nom, contenu := range fichiers {
		if court, ok := strings.CutPrefix(nom, prefixeConfig); ok && config[court] != string(contenu) {
			b.Ecarts = append(b.Ecarts, court)
		}
	}
	for nom := range config {
		if _, ok := fichiers[prefixeConfig+nom]; !ok {
			b.Ecarts = append(b.Ecarts, nom)
		}
	}
	slices.Sort(b.Ecarts)
	return b, nil
}
