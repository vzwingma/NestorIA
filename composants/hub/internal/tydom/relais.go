package tydom

import (
	"context"
	"encoding/hex"
	"errors"
	"fmt"
	"io"
	"net"
	"net/netip"
	"os"
	"path/filepath"
	"runtime"
	"time"

	"github.com/vzwingma/NestorIA/composants/hub/internal/modele"
)

const (
	programmeRelais = "nestor-ia-tydom-tls"
	tailleEmpreinte = 32
	delaiRelais     = 25 * time.Second // un peu plus que celui du relais lui-même
)

// Réponses du relais (cmd/nestor-ia-tydom-tls).
var reponsesRelais = map[byte]error{
	'R': errors.New("relais Tydom : adresse ou empreinte refusée"),
	'J': errors.New("la box ne répond pas"),
	'E': fmt.Errorf("%w : le certificat de la box a changé", modele.ErrNonAutorisee),
	'N': errors.New("la box refuse le chiffrement proposé"),
}

// RelaisInstalle : le relais est livré à côté du programme du hub.
func RelaisInstalle() string {
	nom := programmeRelais
	if runtime.GOOS == "windows" {
		nom += ".exe"
	}
	hub, err := os.Executable()
	if err != nil {
		return nom
	}
	return filepath.Join(filepath.Dir(hub), nom)
}

// joindre ouvre une connexion vers la box par le relais : le flux rendu est en
// clair dans le canal privé, chiffré par le relais au-delà (AD-2).
func joindre(ctx context.Context, relais string, hote netip.AddrPort, empreinte string) (net.Conn, error) {
	return ouvrir(ctx, 'O', nil, relais, hote.String(), empreinte)
}

// LireEmpreinte donne l'empreinte du certificat de la box, sans rien lui
// transmettre.
func LireEmpreinte(ctx context.Context, relais string, hote netip.AddrPort) (string, error) {
	lue := make([]byte, tailleEmpreinte)
	c, err := ouvrir(ctx, 'L', lue, relais, hote.String())
	if err != nil {
		return "", err
	}
	return hex.EncodeToString(lue), c.Close()
}

// ouvrir lance le relais et attend la réponse voulue, puis suite.
func ouvrir(ctx context.Context, attendue byte, suite []byte, relais string, args ...string) (net.Conn, error) {
	c, err := lancerRelais(relais, args...)
	if err != nil {
		return nil, fmt.Errorf("relais Tydom : %w", err)
	}
	fin := time.Now().Add(delaiRelais)
	if d, ok := ctx.Deadline(); ok && d.Before(fin) {
		fin = d
	}
	_ = c.SetReadDeadline(fin)
	arret := context.AfterFunc(ctx, func() { _ = c.Close() })
	defer arret()
	code := make([]byte, 1)
	if _, err = io.ReadFull(c, code); err == nil && code[0] != attendue {
		if err = reponsesRelais[code[0]]; err == nil {
			err = errors.New("relais Tydom : réponse inconnue")
		}
	}
	if err == nil {
		_, err = io.ReadFull(c, suite)
	}
	if err != nil {
		_ = c.Close()
		return nil, err
	}
	return c, c.SetReadDeadline(time.Time{})
}
