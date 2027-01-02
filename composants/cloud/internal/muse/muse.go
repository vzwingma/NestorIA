// Package muse est la porte de Muse, l'IA de Meta (E09, essai) : un serveur MCP
// qui ne sait que lire les équipements et les alertes de la maison.
package muse

import (
	"bytes"
	"context"
	"encoding/base64"
	"encoding/json"
	"errors"
	"log/slog"
	"maps"
	"net/http"
	"slices"
	"strings"
	"time"

	"github.com/aws/aws-lambda-go/events"
	"github.com/modelcontextprotocol/go-sdk/mcp"
)

const (
	// Chemin du serveur MCP, et sa fiche de découverte (RFC 9728).
	Chemin      = "/mcp"
	cheminFiche = "/.well-known/oauth-protected-resource"

	corpsMax = 64 << 10
	outil    = "lire_maison"
)

var (
	errMaison = errors.New("La maison ne répond pas : son état est inconnu pour le moment.") //nolint:staticcheck // phrase lue par Muse
	errProfil = errors.New("Ce compte n'est associé à personne de la maison.")               //nolint:staticcheck // phrase lue par Muse
)

// Hub lit la maison au nom d'un compte admis.
type Hub interface {
	Admis(req events.APIGatewayV2HTTPRequest) (sujet string, admis bool)
	Lire(ctx context.Context, sujet, chemin string) (json.RawMessage, error)
}

// Porte traite les requêtes d'API Gateway, qui a déjà vérifié le jeton.
type Porte struct {
	Hub Hub
	Log *slog.Logger
	// Emetteur des jetons, et Droit demandé : annoncés dans la fiche.
	Emetteur, Droit string
}

// Traiter sert la fiche de découverte, publique, puis le protocole MCP.
func (p *Porte) Traiter(ctx context.Context, req events.APIGatewayV2HTTPRequest) (events.APIGatewayV2HTTPResponse, error) {
	if strings.HasPrefix(req.RawPath, cheminFiche) {
		return p.fiche(req)
	}
	sujet, admis := p.Hub.Admis(req)
	if !admis {
		p.Log.Info("refus", append([]any{"motif", "role_insuffisant", "compte", sujet}, jeton(req)...)...)
		return texte(http.StatusForbidden, "Ce compte ne peut pas lire la maison."), nil
	}
	corps := []byte(req.Body)
	if req.IsBase64Encoded {
		var err error
		if corps, err = base64.StdEncoding.DecodeString(req.Body); err != nil {
			return texte(http.StatusBadRequest, "Corps illisible."), nil
		}
	}
	if len(corps) > corpsMax {
		return texte(http.StatusRequestEntityTooLarge, "Requête trop longue."), nil
	}
	r, err := http.NewRequestWithContext(ctx, req.RequestContext.HTTP.Method, Chemin, bytes.NewReader(corps))
	if err != nil {
		return texte(http.StatusBadRequest, "Requête illisible."), nil
	}
	for nom, valeur := range req.Headers {
		r.Header.Set(nom, valeur)
	}
	// Le jeton ne sert plus à rien après API Gateway.
	r.Header.Del("Authorization")
	rep := &reponse{entetes: http.Header{}, statut: http.StatusOK}
	serveur := p.serveur(sujet)
	mcp.NewStreamableHTTPHandler(func(*http.Request) *mcp.Server { return serveur },
		&mcp.StreamableHTTPOptions{Stateless: true, JSONResponse: true}).ServeHTTP(rep, r)
	return rep.lambda(), nil
}

// jeton décrit le jeton refusé, pour comprendre le refus : les noms de ses
// champs, et la valeur de ceux qui ne désignent personne.
func jeton(req events.APIGatewayV2HTTPRequest) []any {
	a := req.RequestContext.Authorizer
	if a == nil || a.JWT == nil {
		return []any{"jeton", "absent"}
	}
	c := a.JWT.Claims
	return []any{
		"champs", slices.Sorted(maps.Keys(c)),
		"groupes", c["cognito:groups"], "droits", c["scope"], "audience", c["aud"], "usage", c["token_use"],
	}
}

// serveur d'une requête : il ne connaît que son auteur et un outil.
func (p *Porte) serveur(sujet string) *mcp.Server {
	s := mcp.NewServer(&mcp.Implementation{Name: "nestor-ia", Title: "NestorIA", Version: "1.0.0"}, &mcp.ServerOptions{
		Instructions: "État de la maison, en lecture seule : aucune commande n'est possible. " +
			"Ne déduis rien de ce qui n'est pas donné ; une valeur absente est inconnue.",
	})
	ferme := false
	mcp.AddTool(s, &mcp.Tool{
		Name: outil, Title: "Lire la maison",
		Description: "Donne l'état actuel des lumières, des volets, des fenêtres et de la porte, les températures, " +
			"le chauffage et les alertes en cours. Ne donne ni électricité, ni présence, ni mode. Ne change rien.",
		Annotations: &mcp.ToolAnnotations{ReadOnlyHint: true, IdempotentHint: true, OpenWorldHint: &ferme},
	}, func(ctx context.Context, _ *mcp.CallToolRequest, _ struct{}) (*mcp.CallToolResult, Maison, error) {
		m, err := p.lire(ctx, sujet)
		return nil, m, err
	})
	return s
}

// lire laisse une trace de chaque lecture, sans ce qui a été lu (E09 AD-17).
func (p *Porte) lire(ctx context.Context, sujet string) (Maison, error) {
	debut := time.Now()
	corps, err := p.Hub.Lire(ctx, sujet, cheminMaison)
	var m Maison
	if err == nil {
		if m, err = filtrer(corps); err != nil {
			err = errors.New("reponse_illisible")
		}
	}
	log := p.Log.With("outil", outil, "compte", sujet, "delaiMs", time.Since(debut).Milliseconds())
	if err != nil {
		log.Info("lecture", "resultat", "echec", "motif", err.Error())
		if err.Error() == "compte_sans_profil" {
			return Maison{}, errProfil
		}
		return Maison{}, errMaison
	}
	log.Info("lecture", "resultat", "succes")
	return m, nil
}

// fiche dit à Muse où se connecter ; elle ne contient rien de la maison.
func (p *Porte) fiche(req events.APIGatewayV2HTTPRequest) (events.APIGatewayV2HTTPResponse, error) {
	b, err := json.Marshal(map[string]any{
		"resource":                 "https://" + req.RequestContext.DomainName + Chemin,
		"resource_name":            "NestorIA",
		"authorization_servers":    []string{p.Emetteur},
		"scopes_supported":         []string{p.Droit},
		"bearer_methods_supported": []string{"header"},
	})
	if err != nil {
		return events.APIGatewayV2HTTPResponse{}, err
	}
	return events.APIGatewayV2HTTPResponse{
		StatusCode: http.StatusOK, Headers: map[string]string{"Content-Type": "application/json"}, Body: string(b),
	}, nil
}

func texte(statut int, message string) events.APIGatewayV2HTTPResponse {
	return events.APIGatewayV2HTTPResponse{
		StatusCode: statut, Body: message,
		Headers: map[string]string{"Content-Type": "text/plain; charset=utf-8", "Cache-Control": "no-store"},
	}
}

// reponse garde en mémoire la réponse HTTP, pour la rendre à Lambda.
type reponse struct {
	entetes http.Header
	statut  int
	ecrite  bool
	corps   bytes.Buffer
}

func (r *reponse) Header() http.Header { return r.entetes }

func (r *reponse) WriteHeader(statut int) {
	if !r.ecrite {
		r.statut, r.ecrite = statut, true
	}
}

func (r *reponse) Write(b []byte) (int, error) {
	r.ecrite = true
	return r.corps.Write(b)
}

func (r *reponse) lambda() events.APIGatewayV2HTTPResponse {
	entetes := make(map[string]string, len(r.entetes)+1)
	for nom := range r.entetes {
		entetes[nom] = r.entetes.Get(nom)
	}
	entetes["Cache-Control"] = "no-store"
	return events.APIGatewayV2HTTPResponse{StatusCode: r.statut, Headers: entetes, Body: r.corps.String()}
}
