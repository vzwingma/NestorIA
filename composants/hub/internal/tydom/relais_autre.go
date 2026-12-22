//go:build !linux

package tydom

import (
	"errors"
	"net"
)

func lancerRelais(string, ...string) (net.Conn, error) {
	return nil, errors.New("disponible sous Linux seulement (image Docker du hub)")
}
