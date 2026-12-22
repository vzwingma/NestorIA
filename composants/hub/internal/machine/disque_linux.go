package machine

import "syscall"

// disque rend le pourcentage occupé du volume, comme la commande df.
func disque(chemin string) (int, error) {
	var s syscall.Statfs_t
	if err := syscall.Statfs(chemin, &s); err != nil {
		return 0, err
	}
	occupe := s.Blocks - s.Bfree
	total := occupe + s.Bavail
	if total == 0 {
		return 0, nil
	}
	return int((occupe*100 + total - 1) / total), nil // df arrondit au-dessus
}
