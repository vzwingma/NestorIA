package linky

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"net/http"
	"net/url"
	"regexp"
	"time"
)

// Adresse de Conso API, relais gratuit vers les données d'Enedis.
const Adresse = "https://conso.boris.sh/api"

const (
	courbe  = "courbe_de_charge_consommation"
	totaux  = "consommation_quotidienne"
	projet  = "https://github.com/vzwingma/NestorIA"
	agent   = "NestorIA (" + projet + ")"
	attente = 30 * time.Second
	// tailleMax d'une réponse : un an de totaux tient dans 50 ko.
	tailleMax = 2 << 20
)

// Acces à Conso API. Ses deux valeurs ne sortent jamais du paquet (AD-7).
type Acces struct{ jeton, prm string }

var rePRM = regexp.MustCompile(`^\d{14}$`)

// LireAcces contrôle les deux variables ; vides, elles rendent nil. L'erreur ne
// les cite pas.
func LireAcces(jeton, prm string) (*Acces, error) {
	switch {
	case jeton == "" && prm == "":
		return nil, nil
	case jeton == "" || prm == "":
		return nil, errors.New("les deux variables sont attendues ensemble, ou aucune")
	case !rePRM.MatchString(prm):
		return nil, errors.New("le numéro de compteur attend 14 chiffres")
	}
	for _, c := range jeton {
		if c <= ' ' || c > '~' {
			return nil, errors.New("jeton illisible : espace, retour à la ligne ou caractère spécial")
		}
	}
	return &Acces{jeton, prm}, nil
}

func (a *Acces) String() string   { return "accès Conso API" }
func (a *Acces) GoString() string { return a.String() }

// refusAPI : Conso API ou Enedis a répondu, sans donnée.
type refusAPI struct {
	statut int
	code   string // code d'Enedis, s'il est connu
}

func (r *refusAPI) Error() string {
	if r.code != "" {
		return fmt.Sprintf("Conso API répond %d (%s)", r.statut, r.code)
	}
	return fmt.Sprintf("Conso API répond %d", r.statut)
}

// jeton refusé, ou sans droit sur ce compteur.
func (r *refusAPI) acces() bool {
	return r.statut == http.StatusUnauthorized || r.statut == http.StatusForbidden
}

type client struct {
	acces   *Acces
	adresse string
	http    *http.Client
}

// nouveauClient n'envoie jamais deux requêtes pour une : ni redirection, ni
// connexion gardée, car le client de Go y renvoie seul une requête coupée.
func nouveauClient(acces *Acces, adresse string) *client {
	protocoles := new(http.Protocols)
	protocoles.SetHTTP1(true)
	return &client{acces, adresse, &http.Client{
		Timeout:       attente,
		Transport:     &http.Transport{Proxy: http.ProxyFromEnvironment, DisableKeepAlives: true, Protocols: protocoles},
		CheckRedirect: func(*http.Request, []*http.Request) error { return http.ErrUseLastResponse },
	}}
}

// demander envoie une requête, une seule ; « a » est exclu. L'erreur est une
// phrase fixe : celle du client HTTP cite l'adresse, donc le compteur.
func (c *client) demander(ctx context.Context, mesure, de, a string) ([]point, error) {
	q := url.Values{"pointId": {c.acces.prm}, "dateDebut": {de}, "dateFin": {a}}
	req, err := http.NewRequestWithContext(ctx, http.MethodGet, c.adresse+"/"+mesure+"?"+q.Encode(), nil)
	if err != nil {
		return nil, errors.New("requête à Conso API impossible à préparer")
	}
	req.Header.Set("Authorization", "Bearer "+c.acces.jeton)
	req.Header.Set("User-Agent", agent)
	req.Header.Set("From", projet)
	req.Header.Set("Accept", "application/json")
	rep, err := c.http.Do(req)
	if err != nil {
		return nil, errors.New("Conso API injoignable ou trop lente")
	}
	defer func() { _ = rep.Body.Close() }()
	corps, err := io.ReadAll(io.LimitReader(rep.Body, tailleMax))
	if rep.StatusCode != http.StatusOK {
		return nil, &refusAPI{rep.StatusCode, codeEnedis(corps)}
	}
	if err != nil {
		return nil, errors.New("réponse de Conso API coupée")
	}
	return lirePoints(corps)
}

var reCode = regexp.MustCompile(`"(ADAM-[A-Z]{2,3}-?\d{4})"`)

// codeEnedis ne garde du corps que le code d'erreur : le reste peut citer le
// compteur.
func codeEnedis(corps []byte) string {
	if m := reCode.FindSubmatch(corps); m != nil {
		return string(m[1])
	}
	return ""
}

func lirePoints(corps []byte) ([]point, error) {
	var r struct {
		Grandeur []struct {
			Metier string `json:"grandeurMetier"`
			Points []struct {
				V json.RawMessage `json:"v"`
				D string          `json:"d"`
				P string          `json:"p"`
			} `json:"points"`
		} `json:"grandeur"`
	}
	if err := json.Unmarshal(corps, &r); err != nil || r.Grandeur == nil {
		return nil, errors.New("réponse de Conso API illisible")
	}
	var out []point
	for _, g := range r.Grandeur {
		if g.Metier != "CONS" {
			continue
		}
		for _, p := range g.Points {
			if v, ok := lireValeur(p.V); ok {
				out = append(out, point{v, p.D, p.P})
			}
		}
	}
	return out, nil
}
