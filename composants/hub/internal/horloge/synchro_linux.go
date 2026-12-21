//go:build linux

package horloge

import "syscall"

// timeError et staUnsync : valeurs de <sys/timex.h>.
const (
	timeError = 5
	staUnsync = 0x0040
)

// Synchronisee lit l'horloge par adjtimex, sans rien modifier (modes = 0).
func Synchronisee() (bool, error) {
	var t syscall.Timex
	etat, err := syscall.Adjtimex(&t)
	if err != nil {
		return false, err
	}
	return etat != timeError && t.Status&staUnsync == 0, nil
}
