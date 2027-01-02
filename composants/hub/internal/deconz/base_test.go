package deconz

import (
	"bytes"
	"context"
	"errors"
	"io/fs"
	"os"
	"path/filepath"
	"testing"
	"time"
)

func ecrire(t *testing.T, chemin string, data []byte) {
	t.Helper()
	if err := os.WriteFile(chemin, data, 0o600); err != nil {
		t.Fatal(err)
	}
}

func baseDEssai(version byte) []byte {
	data := make([]byte, 4096)
	copy(data, "SQLite format 3\x00")
	data[18], data[19] = version, version
	return data
}

// E01-REQ-90 : la copie est identique à la base.
func TestCopierBase(t *testing.T) {
	dossier := t.TempDir()
	base := baseDEssai(1)
	ecrire(t, filepath.Join(dossier, fichierBase), base)
	if data, err := CopierBase(context.Background(), dossier); err != nil || !bytes.Equal(data, base) {
		t.Fatalf("%d octets, %v", len(data), err)
	}
}

// E01-REQ-91 : base absente, d'un autre format ou en cours d'écriture.
func TestBaseIllisible(t *testing.T) {
	chemin := filepath.Join(t.TempDir(), fichierBase)
	if _, err := copierBase(context.Background(), chemin, time.Millisecond); !errors.Is(err, fs.ErrNotExist) {
		t.Errorf("absente : %v", err)
	}
	for nom, data := range map[string][]byte{"vide": nil, "autre": bytes.Repeat([]byte("x"), 4096), "WAL": baseDEssai(versionWAL)} {
		ecrire(t, chemin, data)
		if _, err := copierBase(context.Background(), chemin, time.Millisecond); err == nil || errors.Is(err, errBaseOccupee) {
			t.Errorf("%s : %v", nom, err)
		}
	}
	ecrire(t, chemin, baseDEssai(1))
	ecrire(t, chemin+"-journal", []byte("x"))
	if _, err := copierBase(context.Background(), chemin, time.Millisecond); !errors.Is(err, errBaseOccupee) {
		t.Errorf("journal présent : %v", err)
	}
	ctx, fin := context.WithCancel(context.Background())
	fin()
	if _, err := copierBase(ctx, chemin, time.Hour); !errors.Is(err, context.Canceled) {
		t.Errorf("arrêt du hub : %v", err)
	}
}

// Une écriture pendant la lecture écarte la copie ; l'essai suivant suffit.
func TestBaseModifieePendantLaLecture(t *testing.T) {
	chemin := filepath.Join(t.TempDir(), fichierBase)
	ecrire(t, chemin, baseDEssai(1))
	_, err := lireBase(chemin, func(c string) ([]byte, error) {
		data, err := os.ReadFile(c)
		ecrire(t, c, append(baseDEssai(1), 0))
		return data, err
	})
	if !errors.Is(err, errBaseOccupee) {
		t.Fatal(err)
	}
	if _, err := lireBase(chemin, os.ReadFile); err != nil {
		t.Fatal(err)
	}
}
