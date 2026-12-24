package main

// QR code d'accès provisoire de l'application (E06 AD-5).

import (
	"fmt"
	"io"
	"strings"

	"rsc.io/qr"
)

// prefixeAcces ouvre le contenu du QR code ; l'application refuse tout autre.
const prefixeAcces = "nestor-ia:1:"

// marge claire autour du code, en modules.
const marge = 4

// afficherQR dessine le QR code dans le terminal, deux lignes du code par
// ligne de texte, en noir sur blanc quel que soit le thème du terminal.
func afficherQR(w io.Writer, contenu string) error {
	code, err := qr.Encode(contenu, qr.L)
	if err != nil {
		return fmt.Errorf("QR code : %w", err)
	}
	noir := func(x, y int) int {
		if x >= 0 && y >= 0 && x < code.Size && y < code.Size && code.Black(x, y) {
			return 1
		}
		return 0
	}
	blocs := []string{" ", "▀", "▄", "█"}
	var b strings.Builder
	for y := -marge; y < code.Size+marge; y += 2 {
		b.WriteString("\x1b[30;107m")
		for x := -marge; x < code.Size+marge; x++ {
			b.WriteString(blocs[noir(x, y)+2*noir(x, y+1)])
		}
		b.WriteString("\x1b[0m\n")
	}
	_, err = io.WriteString(w, b.String())
	return err
}
