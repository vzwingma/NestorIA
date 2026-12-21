//go:build unix

package journal

import "syscall"

// espaceLibre donne la place disponible sur le volume du dossier, en octets.
func espaceLibre(dossier string) (uint64, error) {
	var s syscall.Statfs_t
	if err := syscall.Statfs(dossier, &s); err != nil {
		return 0, err
	}
	return uint64(s.Bavail) * uint64(s.Bsize), nil
}
