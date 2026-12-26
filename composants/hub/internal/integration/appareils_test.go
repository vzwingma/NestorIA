package integration

import (
	"bytes"
	"context"
	"crypto/tls"
	"crypto/x509"
	"encoding/json"
	"errors"
	"io"
	"log/slog"
	"net/http"
	"net/http/httptest"
	"net/netip"
	"os"
	"path/filepath"
	"strings"
	"testing"
	"time"

	"github.com/google/uuid"

	"github.com/vzwingma/NestorIA/composants/hub/internal/api"
	"github.com/vzwingma/NestorIA/composants/hub/internal/appareils"
	"github.com/vzwingma/NestorIA/composants/hub/internal/https"
	"github.com/vzwingma/NestorIA/composants/hub/internal/jeton"
	"github.com/vzwingma/NestorIA/composants/hub/internal/secrets"
)

var (
	urlHTTPS    string
	clientHTTPS *http.Client // ne connaît que l'autorité de la maison
)

// demarrerHTTPS sert l'API avec une autorité neuve. Le serveur écoute en local :
// le client vérifie le certificat pour l'adresse du Wi-Fi qu'il porte.
func demarrerHTTPS(h http.Handler, dir string, log *slog.Logger) (func(), error) {
	const adresse = "192.168.1.83"
	a, err := https.Nouvelle(https.Options{
		Chemin: filepath.Join(dir, https.FichierAutorite), CheminPublic: filepath.Join(dir, https.FichierPublic),
		Cle: secrets.Cle(make([]byte, secrets.TailleCle)), Adresse: netip.MustParseAddr(adresse), Log: log,
		Synchronisee: func() (bool, error) { return true, nil },
	})
	if err != nil {
		return nil, err
	}
	if _, err := a.Certificat(); err != nil {
		return nil, err
	}
	ts := httptest.NewUnstartedServer(h)
	ts.TLS = a.Configuration()
	// httptest présenterait sinon son propre certificat.
	c, _ := a.Certificat()
	ts.TLS.Certificates = []tls.Certificate{*c}
	ts.Config.ErrorLog = slog.NewLogLogger(log.Handler(), slog.LevelDebug)
	ts.StartTLS()
	if err := joindreHTTPS(ts.URL, dir); err != nil {
		ts.Close()
		return nil, err
	}
	clientHTTPS.Transport.(*http.Transport).TLSClientConfig.ServerName = adresse
	return ts.Close, nil
}

func joindreHTTPS(url, dir string) error {
	if url == "" {
		return errors.New("NESTOR_IA_URL_HTTPS attendue en mode externe")
	}
	pem, err := os.ReadFile(filepath.Join(dir, https.FichierPublic))
	if err != nil {
		return err
	}
	racines := x509.NewCertPool()
	if !racines.AppendCertsFromPEM(pem) {
		return errors.New("certificat de l'autorité illisible")
	}
	urlHTTPS = strings.TrimSuffix(url, "/")
	clientHTTPS = &http.Client{Transport: &http.Transport{TLSClientConfig: &tls.Config{RootCAs: racines, MinVersion: tls.VersionTLS12}}}
	return nil
}

// appelerHTTPS : comme appeler, par le port HTTPS.
func appelerHTTPS(t *testing.T, methode, chemin string, corps any, j string) reponse {
	t.Helper()
	ctx, annuler := context.WithTimeout(context.Background(), 5*time.Second)
	defer annuler()
	var lecteur io.Reader
	if corps != nil {
		b, err := json.Marshal(corps)
		if err != nil {
			t.Fatal(err)
		}
		lecteur = bytes.NewReader(b)
	}
	req, err := http.NewRequestWithContext(ctx, methode, urlHTTPS+chemin, lecteur)
	if err != nil {
		t.Fatal(err)
	}
	if corps != nil {
		req.Header.Set("Content-Type", "application/json")
	}
	if j != "" {
		req.Header.Set("Authorization", "Bearer "+j)
	}
	res, err := clientHTTPS.Do(req)
	if err != nil {
		t.Fatal(err)
	}
	defer res.Body.Close()
	data, err := io.ReadAll(res.Body)
	if err != nil {
		t.Fatal(err)
	}
	// Le contrat décrit un seul serveur : la même opération, en HTTP.
	contrat, _ := http.NewRequest(methode, baseURL+chemin, nil)
	verifierContrat(t, contrat, res, data)
	return reponse{res.StatusCode, data, res.Header}
}

func exiger(t *testing.T, r reponse, statut int, motif string) map[string]any {
	t.Helper()
	if r.statut != statut || (motif != "" && !strings.Contains(string(r.corps), `"`+motif+`"`)) {
		t.Fatalf("%d %s attendu, reçu %d %s", statut, motif, r.statut, r.corps)
	}
	if len(r.corps) == 0 {
		return nil
	}
	return r.json(t)
}

func appareil(t *testing.T, id string) map[string]any {
	t.Helper()
	m := exiger(t, appeler(t, "GET", "/api/v1/appareils", nil, jetonOK), 200, "")
	for _, a := range m["appareils"].([]any) {
		if x := a.(map[string]any); x["id"] == id {
			return x
		}
	}
	t.Fatalf("appareil %s absent", id)
	return nil
}

// E05-REQ-26, 27, 28, 29, 41, 51 : un code s'échange en HTTPS contre un jeton
// qui commande la maison, en HTTPS seulement.
func TestAppairerUnTelephone(t *testing.T) {
	cree := exiger(t, appeler(t, "POST", "/api/v1/appareils", map[string]any{}, jetonOK), 201, "")
	code, id := cree["code"].(string), cree["appareil"].(map[string]any)["id"].(string)
	if appareil(t, id)["etat"] != "attendu" {
		t.Fatal("état avant l'échange")
	}
	corps := map[string]any{"code": code, "nom": "Pixel 10"}
	exiger(t, appeler(t, "POST", "/api/v1/appareils/echange", corps, ""), 403, "https_obligatoire")
	echange := exiger(t, appelerHTTPS(t, "POST", "/api/v1/appareils/echange", corps, ""), 200, "")
	j := echange["jeton"].(string)
	if echange["id"] != id || appareil(t, id)["etat"] != "relie" || appareil(t, id)["nom"] != "Pixel 10" {
		t.Fatalf("appareil après l'échange : %v", appareil(t, id))
	}
	exiger(t, appelerHTTPS(t, "POST", "/api/v1/appareils/echange", corps, ""), 401, "code_invalide")

	attendreDispo(t, lumiereSalon, "disponible")
	exiger(t, appelerHTTPS(t, "POST", "/api/v1/equipements/"+lumiereSalon+"/commandes", map[string]any{"capacite": "marche", "valeur": true}, j), 200, "")
	// Comme le 405, ce refus vaut pour toute route : le contrat le dit dans sa
	// description, pas opération par opération.
	ctx, annuler := context.WithTimeout(context.Background(), 5*time.Second)
	defer annuler()
	_, res, data, err := appelerBrut(ctx, "GET", "/api/v1/maison", nil, j)
	if err != nil || res.StatusCode != 403 || !strings.Contains(string(data), `"https_obligatoire"`) {
		t.Fatalf("jeton de téléphone en HTTP : %v %s", err, data)
	}
	exiger(t, appeler(t, "POST", "/api/v1/appareils/moi/jeton", map[string]any{}, j), 403, "https_obligatoire")
	// Jeton neuf, ou accès provisoire : rien à renouveler.
	exiger(t, appelerHTTPS(t, "POST", "/api/v1/appareils/moi/jeton", map[string]any{}, j), 204, "")
	exiger(t, appeler(t, "POST", "/api/v1/appareils/moi/jeton", map[string]any{}, jetonOK), 204, "")

	journal := appeler(t, "GET", "/api/v1/journal?limite=100", nil, jetonOK)
	if s := string(journal.corps); !strings.Contains(s, "appareil_relie") || strings.Contains(s, code) || strings.Contains(s, j) {
		t.Errorf("journal : ligne absente, ou code ou jeton écrit")
	}
}

// E05-REQ-50, E05-REQ-54 : un utilisateur n'appaire que son téléphone et ne lit
// pas la liste.
func TestAppareilsSelonLeRole(t *testing.T) {
	utilisateur, err := emetteur.Emettre(jeton.Demande{Sujet: "utilisateur-test", Role: jeton.RoleAdmin, Appareil: "tests-integration"})
	if err != nil {
		t.Fatal(err)
	}
	profils := exiger(t, appeler(t, "GET", "/api/v1/profils", nil, jetonOK), 200, "")["profils"].([]any)
	var admin, soi, inconnu = "", "", "01a2b5c0-0000-7000-8000-00000000ffff"
	for _, p := range profils {
		x := p.(map[string]any)
		switch x["alias"] {
		case "admin-test":
			admin = x["id"].(string)
		case "utilisateur-test":
			soi = x["id"].(string)
		}
		if _, ok := x["sujet"]; ok {
			t.Error("sujet servi")
		}
	}
	exiger(t, appeler(t, "GET", "/api/v1/profils", nil, utilisateur), 403, "role_insuffisant")
	exiger(t, appeler(t, "GET", "/api/v1/appareils", nil, utilisateur), 403, "role_insuffisant")
	exiger(t, appeler(t, "POST", "/api/v1/appareils", map[string]any{"profilId": admin}, utilisateur), 403, "role_insuffisant")
	exiger(t, appeler(t, "POST", "/api/v1/appareils", map[string]any{"profilId": soi}, utilisateur), 201, "")
	exiger(t, appeler(t, "POST", "/api/v1/appareils", map[string]any{"profilId": soi}, jetonOK), 201, "")
	exiger(t, appeler(t, "POST", "/api/v1/appareils", map[string]any{"profilId": inconnu}, jetonOK), 404, "introuvable")
}

// E05-REQ-41 : le code demandé par AWS, la liste relue après l'échange.
// E05-REQ-31 : sans heure, ni code ni échange ; un jeton existant marche.
func TestAppairageADistanceEtSansHeure(t *testing.T) {
	if interne == nil {
		t.Skip("hub démarré à part : ni canal AWS ni horloge à piloter")
	}
	distante := func(methode, chemin, corps string) (int, []byte) {
		return interne.ServirDistante(context.Background(), api.Distante{
			Methode: methode, Chemin: chemin, Corps: []byte(corps), Sujet: "admin-test", Role: jeton.RoleAdmin,
			CommandeID: "01a2a300-0010-7000-8000-00000000d157", Recu: time.Now(),
		})
	}
	statut, corps := distante("POST", "/api/v1/appareils", "{}")
	var cree struct {
		Code     string
		Appareil struct{ ID, Etat string }
	}
	if err := json.Unmarshal(corps, &cree); err != nil || statut != 201 || cree.Appareil.Etat != "attendu" {
		t.Fatalf("code à distance : %d %s", statut, corps)
	}
	echange := exiger(t, appelerHTTPS(t, "POST", "/api/v1/appareils/echange", map[string]any{"code": cree.Code}, ""), 200, "")
	if statut, corps := distante("GET", "/api/v1/appareils", ""); statut != 200 || !strings.Contains(string(corps), `"relie"`) {
		t.Errorf("liste à distance : %d %s", statut, corps)
	}

	avant := interne.Appareils
	defer func() { interne.Appareils = avant }()
	dir := t.TempDir()
	sure := true
	interne.Appareils = appareils.Ouvrir(appareils.Options{
		Chemin: filepath.Join(dir, appareils.Fichier), CheminHeure: filepath.Join(dir, appareils.FichierHeure),
		Jetons: emetteur, Log: slog.New(slog.DiscardHandler), Synchronisee: func() (bool, error) { return sure, nil },
	})
	_, code, err := interne.Appareils.Creer("admin-test", "admin-test")
	if err != nil {
		t.Fatal(err)
	}
	_, existant, err := interne.Appareils.Echanger(code, "", func(string) bool { return true })
	if err != nil {
		t.Fatal(err)
	}
	sure = false
	exiger(t, appeler(t, "POST", "/api/v1/appareils", map[string]any{}, jetonOK), 503, "horloge_non_synchronisee")
	exiger(t, appelerHTTPS(t, "POST", "/api/v1/appareils/echange", map[string]any{"code": echange["jeton"]}, ""), 503, "horloge_non_synchronisee")
	exiger(t, appelerHTTPS(t, "GET", "/api/v1/maison", nil, existant), 200, "")
}

// compte fait la requête d'un compte du fournisseur d'identité, comme AWS.
func compte(t *testing.T, sub, methode, chemin string, corps any) reponse {
	t.Helper()
	if interne == nil {
		t.Skip("hub démarré à part : pas de canal AWS à piloter")
	}
	var brut []byte
	if corps != nil {
		brut, _ = json.Marshal(corps)
	}
	statut, rep := interne.ServirDistante(context.Background(), api.Distante{Methode: methode, Chemin: chemin, Corps: brut,
		Sujet: sub, Role: jeton.RoleAdmin, CommandeID: uuid.Must(uuid.NewV7()).String(), Recu: time.Now()})
	return reponse{statut: statut, corps: rep}
}

// telephoneDe appaire un téléphone à la personne du jeton j et rend le sien.
func telephoneDe(t *testing.T, j string) string {
	t.Helper()
	cree := exiger(t, appeler(t, "POST", "/api/v1/appareils", map[string]any{}, j), 201, "")
	echange := exiger(t, appelerHTTPS(t, "POST", "/api/v1/appareils/echange", map[string]any{"code": cree["code"]}, ""), 200, "")
	return echange["jeton"].(string)
}

// E05-REQ-21, 22, 42, 53 : un compte inconnu n'a rien ; avec le ticket d'un
// téléphone appairé, il devient la même personne, dedans comme dehors.
func TestAssocierUnCompteGoogle(t *testing.T) {
	telephone := telephoneDe(t, jetonOK)
	const demande, association = "/api/v1/appareils/moi/association", "/api/v1/comptes/association"
	vide := map[string]any{}
	exiger(t, appeler(t, "POST", demande, vide, jetonOK), 403, "role_insuffisant")
	exiger(t, appeler(t, "POST", association, map[string]any{"ticket": "x"}, jetonOK), 403, "a_distance_seulement")
	premier := exiger(t, appelerHTTPS(t, "POST", demande, vide, telephone), 201, "")["ticket"].(string)
	ticket := exiger(t, appelerHTTPS(t, "POST", demande, vide, telephone), 201, "")["ticket"].(string)
	if interne != nil && !interne.Appareils.TicketAttendu() {
		t.Error("aucun ticket attendu")
	}

	const nouveau = "compte-google-1"
	exiger(t, compte(t, nouveau, "GET", "/api/v1/maison", nil), 403, "compte_sans_profil")
	exiger(t, compte(t, nouveau, "PUT", "/api/v1/statuts/ete", map[string]any{"valeur": true}), 403, "compte_sans_profil")
	// Le ticket remplacé ne vaut plus.
	exiger(t, compte(t, nouveau, "POST", association, map[string]any{"ticket": premier}), 401, "code_invalide")
	exiger(t, compte(t, "admin-test", "POST", association, map[string]any{"ticket": ticket}), 409, "compte_deja_rattache")
	lie := exiger(t, compte(t, nouveau, "POST", association, map[string]any{"ticket": ticket}), 201, "")
	exiger(t, compte(t, "compte-google-2", "POST", association, map[string]any{"ticket": ticket}), 401, "code_invalide")
	profil := exiger(t, compte(t, nouveau, "GET", "/api/v1/profil", nil), 200, "")
	local := exiger(t, appeler(t, "GET", "/api/v1/profil", nil, jetonOK), 200, "")
	if profil["id"] != lie["profilId"] || profil["id"] != local["id"] || profil["role"] != local["role"] {
		t.Errorf("profil à distance %v, en local %v", profil, local)
	}

	// Une nouvelle association remplace l'ancienne.
	ticket = exiger(t, appelerHTTPS(t, "POST", demande, vide, telephone), 201, "")["ticket"].(string)
	exiger(t, compte(t, "compte-google-3", "POST", association, map[string]any{"ticket": ticket}), 201, "")
	exiger(t, compte(t, nouveau, "GET", "/api/v1/maison", nil), 403, "compte_sans_profil")
	exiger(t, compte(t, "compte-google-3", "GET", "/api/v1/maison", nil), 200, "")

	// La tablette, partagée, n'associe aucun compte.
	var tabletteID any
	for _, p := range exiger(t, appeler(t, "GET", "/api/v1/profils", nil, jetonOK), 200, "")["profils"].([]any) {
		if x := p.(map[string]any); x["alias"] == "tablette" {
			tabletteID = x["id"]
		}
	}
	cree := exiger(t, appeler(t, "POST", "/api/v1/appareils", map[string]any{"profilId": tabletteID}, jetonOK), 201, "")
	echange := exiger(t, appelerHTTPS(t, "POST", "/api/v1/appareils/echange", map[string]any{"code": cree["code"]}, ""), 200, "")
	exiger(t, appelerHTTPS(t, "POST", demande, vide, echange["jeton"].(string)), 403, "role_insuffisant")

	s := string(appeler(t, "GET", "/api/v1/journal?limite=100", nil, jetonOK).corps)
	if !strings.Contains(s, "compte_ticket") || !strings.Contains(s, "compte_associe") || strings.Contains(s, ticket) {
		t.Errorf("journal : lignes absentes, ou ticket écrit")
	}
}
