package tydom

import (
	"net"
	"os"
	"os/exec"
	"syscall"
)

// lancerRelais démarre le relais avec un environnement vide et un canal privé
// hérité, sans port ni fichier (AD-2). Fermer la connexion rendue l'arrête ; il
// s'arrête aussi avec le hub.
func lancerRelais(programme string, args ...string) (net.Conn, error) {
	paire, err := syscall.Socketpair(syscall.AF_UNIX, syscall.SOCK_STREAM|syscall.SOCK_CLOEXEC, 0)
	if err != nil {
		return nil, err
	}
	hub, relais := os.NewFile(uintptr(paire[0]), "hub"), os.NewFile(uintptr(paire[1]), "relais")
	defer relais.Close()
	c, err := net.FileConn(hub)
	_ = hub.Close()
	if err != nil {
		return nil, err
	}
	cmd := exec.Command(programme, args...)
	cmd.Env = []string{}
	cmd.ExtraFiles = []*os.File{relais}
	if err := cmd.Start(); err != nil {
		_ = c.Close()
		return nil, err
	}
	go func() { _ = cmd.Wait() }()
	return c, nil
}
