package deconz

import (
	"bytes"
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"net/http"
	"net/url"
	"strings"
)

// client REST de deCONZ, limité aux lectures (GET) et à la commande d'état
// d'une lumière (PUT /lights/<id>/state) : aucune écriture de configuration,
// d'appairage ni de groupe (AD-5, E01-REQ-38). La clé n'apparaît jamais dans
// une erreur (AD-6).
type client struct {
	base string // ex. http://192.168.1.83:9102
	cle  string
	http *http.Client
}

// erreurDeconz : erreur renvoyée par deCONZ (tableau [{"error": {...}}]).
type erreurDeconz struct {
	Type        int    `json:"type"`
	Adresse     string `json:"address"`
	Description string `json:"description"`
}

type refusCommandeDeconz struct{ error }

var errRessourceAbsente = errors.New("ressource absente (404)")

// masquer remplace la clé par *** dans le message d'erreur ; net/http
// recopie l'URL, donc la clé, dans ses erreurs.
func (c *client) masquer(err error) error {
	if err == nil {
		return nil
	}
	return errors.New(c.masquerTexte(err.Error()))
}

func (c *client) masquerTexte(s string) string {
	if c.cle == "" {
		return s
	}
	s = strings.ReplaceAll(s, c.cle, "***")
	if e := url.PathEscape(c.cle); e != c.cle {
		s = strings.ReplaceAll(s, e, "***")
	}
	return s
}

func (c *client) url(chemin string) string { return c.base + "/api/" + url.PathEscape(c.cle) + chemin }

// lire : GET /api/<clé><chemin>, réponse JSON décodée dans v.
func (c *client) lire(ctx context.Context, chemin string, v any) error {
	req, err := http.NewRequestWithContext(ctx, http.MethodGet, c.url(chemin), nil)
	if err != nil {
		return c.masquer(err)
	}
	corps, err := c.executer(req)
	if err != nil {
		return err
	}
	if err := json.Unmarshal(corps, v); err != nil {
		return fmt.Errorf("deCONZ GET %s : réponse illisible : %v", chemin, err)
	}
	return nil
}

// commanderEtat : PUT /api/<clé>/lights/<id>/state, seule écriture permise.
func (c *client) commanderEtat(ctx context.Context, idLumiere string, etat map[string]any) error {
	data, err := json.Marshal(etat)
	if err != nil {
		return err
	}
	req, err := http.NewRequestWithContext(ctx, http.MethodPut, c.url("/lights/"+url.PathEscape(idLumiere)+"/state"), bytes.NewReader(data))
	if err != nil {
		return c.masquer(err)
	}
	req.Header.Set("Content-Type", "application/json")
	corps, err := c.executer(req)
	if err != nil {
		return err
	}
	adresse := "/lights/" + idLumiere + "/state/"
	if !succesDeconz(corps, adresse, etat) {
		return errors.New("réponse de commande deCONZ sans succès valide")
	}
	return nil
}

// Chaque valeur envoyée doit être confirmée à son adresse exacte.
func succesDeconz(corps []byte, adresse string, attendu map[string]any) bool {
	var elements []struct {
		Succes map[string]any `json:"success"`
	}
	if json.Unmarshal(corps, &elements) != nil || len(elements) == 0 {
		return false
	}
	recus := make(map[string]bool, len(attendu))
	for _, el := range elements {
		if len(el.Succes) == 0 {
			return false
		}
		for chemin, valeur := range el.Succes {
			champ, ok := strings.CutPrefix(chemin, adresse)
			v, demande := attendu[champ]
			if n, ok := v.(int); ok {
				v = float64(n)
			}
			if !ok || !demande || recus[champ] || valeur != v {
				return false
			}
			recus[champ] = true
		}
	}
	return len(recus) == len(attendu)
}

// executer envoie la requête ; une erreur réseau, un statut autre que 200 ou
// un élément « error » dans la réponse sont des erreurs, clé masquée.
func (c *client) executer(req *http.Request) ([]byte, error) {
	chemin := strings.TrimPrefix(req.URL.Path, "/api/"+c.cle)
	res, err := c.http.Do(req)
	if err != nil {
		return nil, c.masquer(err)
	}
	defer res.Body.Close()
	const tailleMax = 4 << 20
	corps, err := io.ReadAll(io.LimitReader(res.Body, tailleMax+1))
	if err != nil {
		return nil, c.masquer(err)
	}
	if len(corps) > tailleMax {
		return nil, errors.New("réponse deCONZ trop grande")
	}
	if req.Method == http.MethodGet && res.StatusCode == http.StatusNotFound {
		return nil, fmt.Errorf("deCONZ GET %s : %w", c.masquerTexte(chemin), errRessourceAbsente)
	}
	if e, refusComplet := premiereErreur(corps); e != nil {
		err := c.masquer(fmt.Errorf("deCONZ %s %s : erreur %d %s", req.Method, chemin, e.Type, e.Description))
		if req.Method == http.MethodPut && refusComplet &&
			(res.StatusCode == http.StatusOK || res.StatusCode >= 400 && res.StatusCode < 500) {
			return nil, refusCommandeDeconz{err}
		}
		return nil, err
	}
	if res.StatusCode != http.StatusOK {
		return nil, c.masquer(fmt.Errorf("deCONZ %s %s : statut %d", req.Method, chemin, res.StatusCode))
	}
	return corps, nil
}

func premiereErreur(corps []byte) (premiere *erreurDeconz, refusComplet bool) {
	var l []map[string]json.RawMessage
	if json.Unmarshal(corps, &l) != nil {
		return nil, false
	}
	refusComplet = len(l) > 0
	for _, el := range l {
		brut, ok := el["error"]
		if !ok {
			refusComplet = false
			continue
		}
		var e erreurDeconz
		if json.Unmarshal(brut, &e) != nil || len(el) != 1 || e.Type <= 0 ||
			strings.TrimSpace(e.Adresse) == "" || strings.TrimSpace(e.Description) == "" {
			refusComplet = false
		}
		if premiere == nil {
			premiere = &e
		}
	}
	return premiere, refusComplet
}
