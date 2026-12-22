package tydom

import (
	"encoding/hex"
	"encoding/json"
	"errors"
	"strings"

	"github.com/vzwingma/NestorIA/composants/hub/internal/secrets"
)

// FichierAcces est le nom de l'accès chiffré dans le volume de données.
const FichierAcces = "tydom.acces"

// Acces à la box, saisi par « tydom autoriser » (AD-4).
type Acces struct {
	Identifiant string `json:"identifiant"` // adresse MAC de la box
	MotDePasse  string `json:"motDePasse"`
	Empreinte   string `json:"empreinte"` // SHA-256 du certificat, en hexadécimal
}

func (a Acces) valider() error {
	if a.Identifiant == "" || a.MotDePasse == "" {
		return errors.New("identifiant et mot de passe attendus")
	}
	if b, err := hex.DecodeString(a.Empreinte); err != nil || len(b) != tailleEmpreinte {
		return errors.New("empreinte du certificat attendue")
	}
	return nil
}

// NormaliserIdentifiant rend l'adresse MAC de l'étiquette de la box sous la
// forme attendue par la box : 12 chiffres hexadécimaux, en majuscules.
func NormaliserIdentifiant(s string) (string, error) {
	s = strings.ToUpper(strings.NewReplacer(":", "", "-", "", " ", "").Replace(s))
	if b, err := hex.DecodeString(s); err != nil || len(b) != 6 {
		return "", errors.New("identifiant attendu : l'adresse MAC de la box, 12 caractères")
	}
	return s, nil
}

// LireAcces déchiffre l'accès enregistré.
func LireAcces(cle secrets.Cle, chemin string) (Acces, error) {
	var a Acces
	clair, err := cle.Dechiffrer(chemin)
	if err != nil {
		return a, err
	}
	if json.Unmarshal(clair, &a) != nil || a.valider() != nil {
		return Acces{}, errors.New("accès à la box illisible")
	}
	return a, nil
}

// Ecrire chiffre et enregistre l'accès.
func (a Acces) Ecrire(cle secrets.Cle, chemin string) error {
	if err := a.valider(); err != nil {
		return err
	}
	clair, err := json.Marshal(a)
	if err != nil {
		return err
	}
	return cle.Ecrire(chemin, clair)
}

type erreurMasquee struct {
	texte string
	err   error
}

func (e erreurMasquee) Error() string { return e.texte }
func (e erreurMasquee) Unwrap() error { return e.err }

// masquer retire l'identifiant et le mot de passe d'une erreur.
func (a Acces) masquer(err error) error {
	if err == nil {
		return nil
	}
	texte := err.Error()
	for _, s := range []string{a.Identifiant, a.MotDePasse} {
		if s != "" {
			texte = strings.ReplaceAll(texte, s, "***")
		}
	}
	return erreurMasquee{texte, err}
}
