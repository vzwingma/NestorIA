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
	Anciens  map[string]string // réseau Zigbee repris d'une archive plus ancienne : fichier, archive
	Fichiers []string          // fichiers écrits dans le volume
	// Ecarts : fichiers de configuration différents de ceux de l'image. La
	// configuration en service reste celle de l'image signée (INV-7).
	Ecarts []string
}

type archive struct {
	nom string
	le  time.Time
}

// archives du NAS, de la plus récente à la plus ancienne.
func archives(ctx context.Context, n *NAS) ([]archive, error) {
	var noms []string
	for j := range time.Weekday(7) {
		noms = append(noms, nomJour(j))
	}
	for m := time.January; m <= time.December; m++ {
		noms = append(noms, nomMois(m))
	}
	var out []archive
	for _, nom := range noms {
		t, err := n.modifieLe(ctx, nom)
		if errors.Is(err, errAbsent) {
			continue
		}
		if err != nil {
			return nil, err
		}
		out = append(out, archive{nom, t})
	}
	if len(out) == 0 {
		return nil, errors.New("aucune archive sur le NAS")
	}
	slices.SortStableFunc(out, func(a, b archive) int { return b.le.Compare(a.le) })
	return out, nil
}

func ouvrir(ctx context.Context, n *NAS, cle secrets.Cle, nom string) (map[string][]byte, error) {
	data, err := n.lire(ctx, nom, tailleMax)
	if err != nil {
		return nil, err
	}
	return extraire(cle, data)
}

// completerReseaux ajoute aux fichiers les réseaux Zigbee absents de la
// dernière archive, pris dans la plus récente qui les a ; une ancienne archive
// illisible est sautée.
func completerReseaux(ctx context.Context, n *NAS, cle secrets.Cle, anciennes []archive, fichiers map[string][]byte) map[string]string {
	anciens := map[string]string{}
	manquants := slices.DeleteFunc(slices.Clone(fichiersReseaux), func(f string) bool { return fichiers[f] != nil })
	for _, a := range anciennes {
		if len(manquants) == 0 {
			break
		}
		contenu, err := ouvrir(ctx, n, cle, a.nom)
		if err != nil {
			continue
		}
		manquants = slices.DeleteFunc(manquants, func(f string) bool {
			if contenu[f] == nil {
				return false
			}
			fichiers[f], anciens[f] = contenu[f], a.nom
			return true
		})
	}
	return anciens
}

// Restaurer écrit dans donnees les fichiers de l'archive la plus récente. Un
// volume déjà rempli n'est écrasé qu'avec remplacer (AD-38).
func Restaurer(ctx context.Context, n *NAS, cle secrets.Cle, donnees string, config map[string]string, remplacer bool) (Bilan, error) {
	var b Bilan
	if !remplacer {
		var presents []string
		for _, f := range restaurables {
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
	liste, err := archives(ctx, n)
	if err != nil {
		return b, err
	}
	b.Archive, b.Le = liste[0].nom, liste[0].le
	fichiers, err := ouvrir(ctx, n, cle, b.Archive)
	if err != nil {
		return b, err
	}
	b.Anciens = completerReseaux(ctx, n, cle, liste[1:], fichiers)
	for _, f := range restaurables {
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
