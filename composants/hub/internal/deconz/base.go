package deconz

import (
	"bytes"
	"context"
	"errors"
	"fmt"
	"io/fs"
	"os"
	"path/filepath"
	"time"
)

// fichierBase : équipements appairés et clés d'accès de deCONZ (SQLite).
const fichierBase = "zll.db"

const (
	essaisBase = 3
	pauseBase  = 5 * time.Second
	// enteteBase : taille de l'en-tête d'un fichier SQLite.
	enteteBase = 100
	// versionWAL (octets 18 et 19) : des écritures seraient dans un autre fichier.
	versionWAL = 2
)

// errBaseOccupee : deCONZ écrit pendant la copie ; un nouvel essai suffit.
var errBaseOccupee = errors.New("base en cours d'écriture")

// CopierBase lit la base de deCONZ dans son dossier, sans rien y écrire
// (AD-53). Une base que deCONZ modifie est relue quelques secondes plus tard.
func CopierBase(ctx context.Context, dossier string) ([]byte, error) {
	return copierBase(ctx, filepath.Join(dossier, fichierBase), pauseBase)
}

func copierBase(ctx context.Context, chemin string, pause time.Duration) ([]byte, error) {
	for essai := 1; ; essai++ {
		data, err := lireBase(chemin, os.ReadFile)
		if !errors.Is(err, errBaseOccupee) || essai == essaisBase {
			return data, err
		}
		select {
		case <-ctx.Done():
			return nil, ctx.Err()
		case <-time.After(pause):
		}
	}
}

// lireBase ne rend qu'une copie cohérente : aucun journal d'écriture SQLite, et
// un fichier inchangé pendant la lecture.
func lireBase(chemin string, lire func(string) ([]byte, error)) ([]byte, error) {
	avant, err := baseAuRepos(chemin)
	if err != nil {
		return nil, err
	}
	data, err := lire(chemin)
	if err != nil {
		return nil, err
	}
	apres, err := baseAuRepos(chemin)
	if err != nil {
		return nil, err
	}
	if avant.Size() != apres.Size() || !avant.ModTime().Equal(apres.ModTime()) || int64(len(data)) != apres.Size() {
		return nil, errBaseOccupee
	}
	if len(data) < enteteBase || !bytes.HasPrefix(data, []byte("SQLite format 3\x00")) {
		return nil, fmt.Errorf("%s n'est pas une base SQLite", chemin)
	}
	if data[18] == versionWAL {
		return nil, fmt.Errorf("%s : format d'écriture WAL non pris en charge", chemin)
	}
	return data, nil
}

func baseAuRepos(chemin string) (fs.FileInfo, error) {
	_, err := os.Stat(chemin + "-journal")
	if err == nil {
		return nil, errBaseOccupee
	}
	if !errors.Is(err, fs.ErrNotExist) {
		return nil, err
	}
	return os.Stat(chemin)
}
