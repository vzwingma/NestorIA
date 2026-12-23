package main

// Box Tydom : adresse et accès (E02 AD-4).

import (
	"bufio"
	"context"
	"errors"
	"fmt"
	"io"
	"net/netip"
	"os"
	"path/filepath"
	"strings"
	"time"

	"golang.org/x/term"

	"github.com/vzwingma/NestorIA/composants/hub/internal/secrets"
	"github.com/vzwingma/NestorIA/composants/hub/internal/tydom"
)

// lireHoteTydom : absente, l'adresse n'empêche pas de démarrer ; illisible,
// elle est refusée en la nommant.
func lireHoteTydom(s string) (netip.AddrPort, error) {
	if s == "" {
		return netip.AddrPort{}, nil
	}
	h, err := tydom.LireHote(s)
	if err != nil {
		return h, fmt.Errorf("NESTOR_IA_TYDOM_HOTE (--tydom-hote) : %w", err)
	}
	return h, nil
}

// entree et relaisTydom sont remplacés par les tests.
var (
	entree      = os.Stdin
	relaisTydom = tydom.RelaisInstalle
)

// saisie lit les réponses de l'administrateur ; un secret n'est pas affiché.
type saisie struct {
	lignes *bufio.Reader
	sortie io.Writer
}

func (s saisie) demander(question string, secret bool) (string, error) {
	fmt.Fprint(s.sortie, question)
	if secret && term.IsTerminal(int(entree.Fd())) {
		b, err := term.ReadPassword(int(entree.Fd()))
		fmt.Fprintln(s.sortie)
		return string(b), err
	}
	l, err := s.lignes.ReadString('\n')
	if err != nil && (l == "" || !errors.Is(err, io.EOF)) {
		return "", errors.New("saisie interrompue (lancez la commande avec « docker exec -it »)")
	}
	return strings.TrimRight(l, "\r\n"), nil
}

// autoriserTydom enregistre l'accès à la box : l'empreinte de son certificat
// d'abord, lue sans rien transmettre, puis l'identifiant et le mot de passe,
// vérifiés avant d'être chiffrés. Rien n'est écrit si la box refuse.
func autoriserTydom(args []string, sortie, erreurs io.Writer) error {
	fs, o := drapeaux("tydom autoriser", erreurs)
	if err := fs.Parse(args); err != nil {
		return err
	}
	hote, err := lireHoteTydom(o.tydomHote)
	if err != nil {
		return err
	}
	if !hote.IsValid() {
		return errors.New("NESTOR_IA_TYDOM_HOTE absente : ajoutez l'adresse IP de la box à la pile")
	}
	cle, err := secrets.Lire(os.Getenv("NESTOR_IA_CHIFFREMENT_CLE"))
	if err != nil {
		return fmt.Errorf("NESTOR_IA_CHIFFREMENT_CLE : %w", err)
	}
	if cle == nil {
		return errors.New("NESTOR_IA_CHIFFREMENT_CLE absente : produisez-la avec « nestor-ia-hub chiffrement generer » et ajoutez-la à la pile")
	}
	ctx, fin := context.WithTimeout(context.Background(), 5*time.Minute)
	defer fin()
	fmt.Fprintf(sortie, "Lecture du certificat de la box %s…\n", hote)
	empreinte, err := tydom.LireEmpreinte(ctx, relaisTydom(), hote)
	if err != nil {
		return err
	}
	fmt.Fprintf(sortie, "Empreinte SHA-256 : %s\n", enOctets(empreinte))
	s := saisie{bufio.NewReader(entree), sortie}
	oui, err := s.demander("Est-ce bien votre box ? (oui/non) ", false)
	if err != nil {
		return err
	}
	if !strings.EqualFold(strings.TrimSpace(oui), "oui") {
		return errors.New("empreinte non confirmée : rien n'est enregistré")
	}
	id, err := s.demander("Identifiant (adresse MAC sur l'étiquette de la box) : ", false)
	if err != nil {
		return err
	}
	acces := tydom.Acces{Empreinte: empreinte}
	if acces.Identifiant, err = tydom.NormaliserIdentifiant(id); err != nil {
		return err
	}
	if acces.MotDePasse, err = s.demander("Mot de passe (non affiché) : ", true); err != nil {
		return err
	}
	fmt.Fprintln(sortie, "Connexion à la box…")
	endpoints, err := tydom.Verifier(ctx, relaisTydom(), hote, acces)
	if err != nil {
		return fmt.Errorf("rien n'est enregistré : %w", err)
	}
	if err := acces.Ecrire(cle, filepath.Join(o.donnees, tydom.FichierAcces)); err != nil {
		return err
	}
	fmt.Fprintln(sortie, "Accès enregistré ; le hub se connecte dans la minute. Équipements de la box :")
	for _, e := range endpoints {
		fmt.Fprintf(sortie, "%s\t%s\t%s\n", e.Adresse, e.Usage, e.Nom)
	}
	return nil
}

// enOctets présente une empreinte comme les navigateurs et openssl.
func enOctets(hexa string) string {
	var out []string
	for ; len(hexa) >= 2; hexa = hexa[2:] {
		out = append(out, strings.ToUpper(hexa[:2]))
	}
	return strings.Join(out, ":")
}

// decrireTydom affiche les champs d'un équipement de la box, avec l'accès déjà
// enregistré ; rien n'est commandé (E02 AD-12).
func decrireTydom(args []string, sortie, erreurs io.Writer) error {
	fs, o := drapeaux("tydom decrire", erreurs)
	if err := fs.Parse(args); err != nil {
		return err
	}
	if fs.NArg() != 1 {
		return errors.New("attendu : « nestor-ia-hub tydom decrire <appareil>/<endpoint> »")
	}
	hote, err := lireHoteTydom(o.tydomHote)
	if err != nil {
		return err
	}
	if !hote.IsValid() {
		return errors.New("NESTOR_IA_TYDOM_HOTE absente : ajoutez l'adresse IP de la box à la pile")
	}
	cle, err := secrets.Lire(os.Getenv("NESTOR_IA_CHIFFREMENT_CLE"))
	if err != nil {
		return fmt.Errorf("NESTOR_IA_CHIFFREMENT_CLE : %w", err)
	}
	acces, err := tydom.LireAcces(cle, filepath.Join(o.donnees, tydom.FichierAcces))
	if err != nil {
		return fmt.Errorf("accès à la box illisible (lancez « tydom autoriser ») : %w", err)
	}
	ctx, fin := context.WithTimeout(context.Background(), 3*time.Minute)
	defer fin()
	champs, err := tydom.Decrire(ctx, relaisTydom(), hote, acces, fs.Arg(0))
	if err != nil {
		return err
	}
	for _, c := range champs {
		valeur := c.Valeur
		if valeur == "" {
			valeur = "(aucune)"
		}
		fmt.Fprintf(sortie, "%s : %s %s\n", c.Nom, valeur, c.Validite)
		for _, a := range c.Attributs {
			fmt.Fprintf(sortie, "    %s\n", a)
		}
	}
	return nil
}
