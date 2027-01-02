package sauvegarde

import (
	"archive/tar"
	"bytes"
	"compress/gzip"
	"errors"
	"fmt"
	"io"
	"io/fs"
	"os"
	"path"
	"path/filepath"
	"slices"
	"strings"
	"time"

	"github.com/vzwingma/NestorIA/composants/hub/internal/secrets"
)

// tailleMax d'une archive, chiffrée ou déchiffrée.
const tailleMax = 512 << 20

// prefixeConfig des fichiers de configuration dans l'archive.
const prefixeConfig = "config/"

// fichiersDonnees : liste fermée des fichiers du volume sauvegardés (AD-38).
// Un fichier nouveau n'y entre que par décision ; la clé des jetons jamais.
var fichiersDonnees = []string{"etats.json", "journal.jsonl", "freebox.jeton", "tydom.acces", "invites.json", "autorite.cle", "comptes.json"}

// Réseaux Zigbee : archive de Zigbee2MQTT (E04 AD-10) et base de deCONZ
// (AD-53). Ils viennent des passerelles, jamais du volume, où une restauration
// a pu laisser des anciens.
const (
	fichierZigbee = "zigbee2mqtt.zip"
	fichierDeconz = "deconz-zll.db"
)

var fichiersReseaux = []string{fichierZigbee, fichierDeconz}

// restaurables : fichiers de l'archive écrits dans le volume.
var restaurables = slices.Concat(fichiersDonnees, fichiersReseaux)

// archiver assemble les fichiers de configuration et ceux du volume, puis
// chiffre le tout. reseaux : contenu par fichier de fichiersReseaux.
func archiver(cle secrets.Cle, donnees string, config map[string]string, reseaux map[string][]byte, le time.Time) ([]byte, error) {
	var clair bytes.Buffer
	gz := gzip.NewWriter(&clair)
	t := tar.NewWriter(gz)
	ajouter := func(nom string, data []byte) error {
		if err := t.WriteHeader(&tar.Header{Name: nom, Mode: 0o600, Size: int64(len(data)), ModTime: le, Format: tar.FormatPAX}); err != nil {
			return err
		}
		_, err := t.Write(data)
		return err
	}
	noms := make([]string, 0, len(config))
	for nom := range config {
		noms = append(noms, nom)
	}
	slices.Sort(noms)
	for _, nom := range noms {
		if err := ajouter(prefixeConfig+nom, []byte(config[nom])); err != nil {
			return nil, err
		}
	}
	for _, nom := range fichiersDonnees {
		data, err := os.ReadFile(filepath.Join(donnees, nom))
		if errors.Is(err, fs.ErrNotExist) {
			continue
		}
		if err != nil {
			return nil, err
		}
		if err := ajouter(nom, data); err != nil {
			return nil, err
		}
	}
	for _, nom := range fichiersReseaux {
		if len(reseaux[nom]) == 0 {
			continue
		}
		if err := ajouter(nom, reseaux[nom]); err != nil {
			return nil, err
		}
	}
	if err := errors.Join(t.Close(), gz.Close()); err != nil {
		return nil, err
	}
	return cle.Chiffrer(clair.Bytes())
}

// extraire déchiffre une archive et rend ses fichiers par nom. Seuls les noms
// attendus sont admis : aucun chemin ne sort du volume.
func extraire(cle secrets.Cle, data []byte) (map[string][]byte, error) {
	clair, err := cle.Ouvrir(data)
	if err != nil {
		return nil, err
	}
	gz, err := gzip.NewReader(bytes.NewReader(clair))
	if err != nil {
		return nil, fmt.Errorf("archive illisible : %w", err)
	}
	t := tar.NewReader(io.LimitReader(gz, tailleMax))
	out := map[string][]byte{}
	for {
		h, err := t.Next()
		if errors.Is(err, io.EOF) {
			return out, nil
		}
		if err != nil {
			return nil, fmt.Errorf("archive illisible : %w", err)
		}
		nom := h.Name
		conf := strings.HasPrefix(nom, prefixeConfig) && path.Base(nom) == strings.TrimPrefix(nom, prefixeConfig)
		if !conf && !slices.Contains(restaurables, nom) {
			return nil, fmt.Errorf("archive : fichier inattendu %q", nom)
		}
		if out[nom], err = io.ReadAll(t); err != nil {
			return nil, fmt.Errorf("archive illisible : %w", err)
		}
	}
}
