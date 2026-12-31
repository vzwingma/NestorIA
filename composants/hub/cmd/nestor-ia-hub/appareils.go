package main

import (
	"context"
	"errors"
	"fmt"
	"io"
	"log/slog"
	"net"
	"net/http"
	"net/netip"
	"path/filepath"
	"time"

	"github.com/google/uuid"

	"github.com/vzwingma/NestorIA/composants/hub/internal/appareils"
	"github.com/vzwingma/NestorIA/composants/hub/internal/config"
	"github.com/vzwingma/NestorIA/composants/hub/internal/horloge"
	"github.com/vzwingma/NestorIA/composants/hub/internal/https"
	"github.com/vzwingma/NestorIA/composants/hub/internal/jeton"
)

// prefixeAppairage ouvre le contenu du QR code d'appairage (E05 AD-50).
const prefixeAppairage = "nestor-ia:2:"

// ouvrirAppareils relit le registre des téléphones et garde l'heure sûre.
func ouvrirAppareils(ctx context.Context, o *options, jetons *jeton.Emetteur, fbx reglagesFreebox, log *slog.Logger) *appareils.Registre {
	r := appareils.Ouvrir(appareils.Options{
		Chemin:        filepath.Join(o.donnees, appareils.Fichier),
		CheminHeure:   filepath.Join(o.donnees, appareils.FichierHeure),
		CheminComptes: filepath.Join(o.donnees, appareils.FichierComptes),
		Jetons:        jetons, Synchronisee: horloge.Synchronisee, Log: log,
		Adresses: fbx.acces(o.donnees).AdresseMAC, CleEmpreinte: appareils.CleEmpreinte(fbx.cle),
	})
	go r.Surveiller(ctx, time.Minute)
	return r
}

// ecouterHTTPS ouvre l'API en HTTPS (AD-53), avec les mêmes routes que le HTTP.
// Sans adresse ou sans clé de chiffrement, ou si le réglage est refusé, le hub
// reste en HTTP seul : le reste marche.
func ecouterHTTPS(ctx context.Context, o *options, hs *http.Server, log *slog.Logger) (*http.Server, net.Listener) {
	if o.httpsAdresse == "" {
		log.Warn("NESTOR_IA_HTTPS_ADRESSE absente : pas de HTTPS, aucun téléphone ne peut être appairé")
		return nil, nil
	}
	if o.cleChiffrement == nil {
		log.Warn("NESTOR_IA_CHIFFREMENT_CLE absente : pas de HTTPS, aucun téléphone ne peut être appairé")
		return nil, nil
	}
	adresse, err := netip.ParseAddr(o.httpsAdresse)
	var autorite *https.Autorite
	if err == nil {
		autorite, err = https.Nouvelle(https.Options{
			Chemin:       filepath.Join(o.donnees, https.FichierAutorite),
			CheminPublic: filepath.Join(o.donnees, https.FichierPublic),
			Cle:          o.cleChiffrement, Adresse: adresse, Synchronisee: horloge.Synchronisee, Log: log,
		})
	}
	if err != nil {
		log.Error("NESTOR_IA_HTTPS_ADRESSE refusée : pas de HTTPS", "erreur", err)
		return nil, nil
	}
	l, err := net.Listen("tcp", o.httpsEcoute)
	if err != nil {
		log.Error("écoute HTTPS impossible", "erreur", err)
		return nil, nil
	}
	go autorite.Surveiller(ctx, time.Minute)
	securise := &http.Server{
		Addr: o.httpsEcoute, Handler: hs.Handler, TLSConfig: autorite.Configuration(),
		ReadHeaderTimeout: hs.ReadHeaderTimeout, ReadTimeout: hs.ReadTimeout, WriteTimeout: hs.WriteTimeout,
		// Un client sans l'autorité échoue à chaque essai : pas des erreurs du hub.
		ErrorLog: slog.NewLogLogger(log.Handler(), slog.LevelDebug),
	}
	return securise, l
}

// inviterAppareil affiche un code d'appairage sur le Pi, sans site ni internet
// (AD-50) ; le hub l'accepte une fois.
func inviterAppareil(args []string, sortie, erreurs io.Writer) error {
	fs, o := drapeaux("appareil inviter", erreurs)
	profil := fs.String("profil", "", "alias ou id de la personne (config/profils.yaml)")
	qrCode := fs.Bool("qr", false, "affiche le QR code à scanner, à la place du code")
	if err := fs.Parse(args); err != nil {
		return err
	}
	cfg, err := config.Charger(o.config)
	if err != nil {
		return err
	}
	sujet := ""
	for _, p := range cfg.Profils {
		if *profil != "" && (p.Alias == *profil || p.ID == *profil) {
			sujet = p.Sujet
		}
	}
	if sujet == "" {
		return fmt.Errorf("profil %q inconnu (--profil)", *profil)
	}
	if ok, err := horloge.Synchronisee(); err != nil || !ok {
		return errors.New("horloge non synchronisée : aucun code ne peut être créé")
	}
	cle, err := jeton.Charger(filepath.Join(o.donnees, fichierCle))
	if err != nil {
		return err
	}
	id, err := uuid.NewV7()
	if err != nil {
		return err
	}
	code, err := (&jeton.Emetteur{HubID: o.hubID, Cle: cle}).EmettreAppairage(sujet, id.String(), time.Now().Add(appareils.ValiditeCode))
	if err != nil {
		return err
	}
	if *qrCode {
		return afficherQR(sortie, prefixeAppairage+code)
	}
	fmt.Fprintln(sortie, code)
	return nil
}
