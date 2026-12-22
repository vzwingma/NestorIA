// Package secrets chiffre les accès que le hub garde sur son disque (jeton de
// la Freebox, Tydom en E02) avec la clé NESTOR_IA_CHIFFREMENT_CLE, qui n'est
// jamais écrite dans le volume (AD-26).
package secrets

import (
	"crypto/aes"
	"crypto/cipher"
	"crypto/rand"
	"encoding/base64"
	"errors"
	"fmt"
	"os"
	"path/filepath"
)

// TailleCle en octets (AES-256).
const TailleCle = 32

// Cle de chiffrement du hub.
type Cle []byte

// Generer renvoie une nouvelle clé, en base64.
func Generer() (string, error) {
	b := make([]byte, TailleCle)
	if _, err := rand.Read(b); err != nil {
		return "", err
	}
	return base64.StdEncoding.EncodeToString(b), nil
}

// Lire décode la clé en base64 ; une valeur vide donne une clé nil, sans erreur.
func Lire(s string) (Cle, error) {
	if s == "" {
		return nil, nil
	}
	b, err := base64.StdEncoding.DecodeString(s)
	if err != nil || len(b) != TailleCle {
		return nil, fmt.Errorf("clé de chiffrement invalide (%d octets en base64 attendus ; « nestor-ia-hub chiffrement generer » en produit une)", TailleCle)
	}
	return Cle(b), nil
}

func (c Cle) aead() (cipher.AEAD, error) {
	if len(c) != TailleCle {
		return nil, errors.New("clé de chiffrement absente")
	}
	bloc, err := aes.NewCipher(c)
	if err != nil {
		return nil, err
	}
	return cipher.NewGCM(bloc)
}

// Chiffrer renvoie clair chiffré : nonce puis message authentifié.
func (c Cle) Chiffrer(clair []byte) ([]byte, error) {
	g, err := c.aead()
	if err != nil {
		return nil, err
	}
	nonce := make([]byte, g.NonceSize())
	if _, err := rand.Read(nonce); err != nil {
		return nil, err
	}
	return g.Seal(nonce, nonce, clair, nil), nil
}

// Ouvrir déchiffre ce que Chiffrer a produit.
func (c Cle) Ouvrir(data []byte) ([]byte, error) {
	g, err := c.aead()
	if err != nil {
		return nil, err
	}
	if len(data) < g.NonceSize() {
		return nil, errors.New("fichier chiffré tronqué")
	}
	clair, err := g.Open(nil, data[:g.NonceSize()], data[g.NonceSize():], nil)
	if err != nil {
		return nil, errors.New("fichier chiffré illisible avec cette clé")
	}
	return clair, nil
}

// Ecrire chiffre clair et l'écrit dans chemin (0600), de façon atomique.
func (c Cle) Ecrire(chemin string, clair []byte) error {
	data, err := c.Chiffrer(clair)
	if err != nil {
		return err
	}
	return EcrireAtomique(chemin, data)
}

// Dechiffrer lit et déchiffre chemin.
func (c Cle) Dechiffrer(chemin string) ([]byte, error) {
	if _, err := c.aead(); err != nil {
		return nil, err
	}
	data, err := os.ReadFile(chemin)
	if err != nil {
		return nil, err
	}
	return c.Ouvrir(data)
}

// EcrireAtomique écrit data dans un fichier temporaire (0600) du même dossier,
// le synchronise puis le renomme : jamais de fichier partiel.
func EcrireAtomique(chemin string, data []byte) (err error) {
	f, err := os.CreateTemp(filepath.Dir(chemin), ".tmp-*")
	if err != nil {
		return err
	}
	defer func() {
		_ = f.Close()
		if err != nil {
			_ = os.Remove(f.Name())
		}
	}()
	if _, err = f.Write(data); err != nil {
		return err
	}
	if err = f.Sync(); err != nil {
		return err
	}
	if err = f.Close(); err != nil {
		return err
	}
	return os.Rename(f.Name(), chemin)
}
