//go:debug rsa1024min=0

// Commande nestor-ia-tydom-tls : relais TLS entre le hub et la box Tydom
// (E02 AD-2, ADR-0007). La box ne sait présenter qu'une clé RSA de 512 bits,
// refusée par Go ; ce programme est le seul à porter la dérogation
// « rsa1024min=0 », pour que le hub garde les réglages par défaut.
//
// Il ne connaît aucun secret : le hub lui donne l'adresse et l'empreinte
// attendue, rien d'autre. Il est lancé par le hub, sans environnement, avec un
// canal privé hérité (descripteur 3) :
//
//	nestor-ia-tydom-tls <ip:port> <empreinte>  vérifie l'empreinte, puis relaie
//	nestor-ia-tydom-tls <ip:port>              donne l'empreinte, ne relaie rien
//
// Premier octet écrit sur le canal : voir les constantes ci-dessous. Il se
// limite à la bibliothèque standard, sans HTTP ni JSON (dependances_test.go).
package main

import (
	"context"
	"crypto/sha256"
	"crypto/tls"
	"encoding/hex"
	"errors"
	"io"
	"net"
	"net/netip"
	"os"
	"time"
)

// Réponses du relais, lues par internal/tydom (relais.go).
const (
	ouvert        = 'O' // empreinte vérifiée : la suite est le flux de la box
	empreinteLue  = 'L' // suivi des 32 octets de l'empreinte
	refuse        = 'R' // arguments refusés
	injoignable   = 'J' // la box ne répond pas
	autreIdentite = 'E' // autre certificat : rien n'a été transmis
	negociation   = 'N' // chiffrement refusé par la box
)

const (
	canal = 3
	// La vraie box met environ 4 s à négocier, jusqu'à 8 s à deux connexions
	// (relevé du 22/12/2026).
	delaiConnexion = 20 * time.Second
)

var errEmpreinte = errors.New("empreinte différente")

func main() {
	f := os.NewFile(canal, "hub")
	if f == nil {
		os.Exit(2)
	}
	hub, err := net.FileConn(f)
	_ = f.Close()
	if err != nil {
		os.Exit(2)
	}
	if !relayer(hub, os.Args[1:]) {
		os.Exit(1)
	}
}

// relayer traite une connexion, du début à la fin ; faux en cas de refus.
func relayer(hub net.Conn, args []string) bool {
	defer hub.Close()
	repondre := func(code byte, suite ...byte) bool {
		_, err := hub.Write(append([]byte{code}, suite...))
		return err == nil
	}
	adresse, attendue, err := lireArguments(args)
	if err != nil {
		repondre(refuse)
		return false
	}
	ctx, annuler := context.WithTimeout(context.Background(), delaiConnexion)
	defer annuler()
	brut, err := (&net.Dialer{}).DialContext(ctx, "tcp", adresse)
	if err != nil {
		repondre(injoignable)
		return false
	}
	defer brut.Close()
	var lue [sha256.Size]byte
	box := tls.Client(brut, configuration(attendue, &lue))
	switch err := box.HandshakeContext(ctx); {
	case errors.Is(err, errEmpreinte):
		repondre(autreIdentite)
		return false
	case ctx.Err() != nil:
		repondre(injoignable)
		return false
	case err != nil:
		repondre(negociation)
		return false
	}
	if attendue == nil {
		return repondre(empreinteLue, lue[:]...)
	}
	if !repondre(ouvert) {
		return false
	}
	// Fin dès que l'un des deux côtés se ferme : box, ou hub.
	fin := make(chan struct{}, 2)
	copier := func(vers io.Writer, depuis io.Reader) {
		_, _ = io.Copy(vers, depuis)
		fin <- struct{}{}
	}
	go copier(box, hub)
	go copier(hub, box)
	<-fin
	return true
}

// configuration : une seule version et une seule suite, celles relevées sur la
// vraie box le 22/12/2026 ; l'échange de clé ECDHE protège les échanges passés.
// Le certificat autosigné de la box n'a pas d'autorité à vérifier : c'est son
// empreinte, enregistrée par l'administrateur, qui l'identifie.
func configuration(attendue []byte, lue *[sha256.Size]byte) *tls.Config {
	return &tls.Config{
		MinVersion:         tls.VersionTLS12,
		MaxVersion:         tls.VersionTLS12,
		CipherSuites:       []uint16{tls.TLS_ECDHE_RSA_WITH_AES_128_GCM_SHA256},
		CurvePreferences:   []tls.CurveID{tls.CurveP256},
		InsecureSkipVerify: true, // remplacée par VerifyConnection, appelée à chaque connexion
		VerifyConnection: func(s tls.ConnectionState) error {
			*lue = sha256.Sum256(s.PeerCertificates[0].Raw)
			if attendue != nil && string(attendue) != string(lue[:]) {
				return errEmpreinte
			}
			return nil
		},
	}
}

// lireArguments : une adresse IP privée, en chiffres, avec son port, et
// l'empreinte SHA-256 en hexadécimal ; nil si elle est à lire.
func lireArguments(args []string) (adresse string, empreinte []byte, err error) {
	if len(args) != 1 && len(args) != 2 {
		return "", nil, errors.New("adresse et empreinte attendues")
	}
	a, err := netip.ParseAddrPort(args[0])
	if err != nil {
		return "", nil, err
	}
	if ip := a.Addr().Unmap(); a.Port() == 0 || (!ip.IsPrivate() && !ip.IsLoopback()) {
		return "", nil, errors.New("adresse privée attendue")
	}
	if len(args) == 2 {
		empreinte, err = hex.DecodeString(args[1])
		if err == nil && len(empreinte) != sha256.Size {
			err = errors.New("empreinte SHA-256 attendue")
		}
	}
	return a.String(), empreinte, err
}
