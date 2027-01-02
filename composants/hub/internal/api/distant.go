package api

// Requêtes reçues d'AWS (E05 AD-19, AD-20) : les mêmes routes qu'en local,
// pour celles qui sont ouvertes à distance.

import (
	"bytes"
	"context"
	"net/http"
	"net/url"
	"path"
	"strings"
	"time"

	"github.com/vzwingma/NestorIA/composants/hub/internal/jeton"
	"github.com/vzwingma/NestorIA/composants/hub/internal/journal"
)

// racine des chemins de l'API.
const racine = "/api/v1/"

// canalDistant : origine écrite au journal, jamais reçue.
const canalDistant = "distante"

// Distante est une requête de l'API locale portée par la liaison avec AWS.
// L'identité vient du message, déjà contrôlée, ou du pass d'un invité, que le
// hub contrôle ici (E07 AD-3) ; aucun jeton d'appareil ne circule.
type Distante struct {
	Methode, Chemin string
	Corps           []byte
	Sujet, Role     string
	CommandeID      string
	Recu            time.Time
	Pass            string
	// Assistant : venue du sujet réservé, avec les droits que la personne a
	// accordés (E09 AD-21, AD-25).
	Assistant bool
	Droits    []string
	// Compte du fournisseur d'identité, avant traduction ; posé par le hub.
	Compte string
}

type cleDistante struct{}

func (d Distante) canal() string {
	if d.Assistant {
		return canalIA
	}
	return canalDistant
}

func (d Distante) nature() string {
	if d.Assistant {
		return journal.NatureIA
	}
	return journal.NatureHumain
}

// nature d'une demande : d'une personne, ou d'un assistant en son nom.
func nature(r *http.Request) string {
	if d := distanteDe(r); d != nil {
		return d.nature()
	}
	return journal.NatureHumain
}

// ServirDistante fait traiter la requête par les routes locales et rend leur
// statut et leur corps, sans les transformer.
func (s *Serveur) ServirDistante(ctx context.Context, d Distante) (int, []byte) {
	s.routesDistantes.Do(func() { s.distantes, s.assistants = s.handlerDistant(false), s.handlerDistant(true) })
	if d.Role == jeton.RoleInvite {
		d.Sujet = s.Invites.Identifier(d.Pass)
	}
	// Le compte devient la personne avant toute chose (E05 AD-55) : droits,
	// journal et notifications voient la même à la maison et dehors.
	connu := true
	if d.Role != jeton.RoleInvite {
		d.Compte = d.Sujet
		if sujet, ok := s.Personne(d.Sujet); ok {
			d.Sujet = sujet
		} else {
			connu = false
		}
	}
	rep := &reponseDistante{entetes: http.Header{}, statut: http.StatusOK}
	ctx = context.WithValue(context.WithValue(ctx, cleRecu{}, d.Recu), cleDistante{}, d)
	u, err := url.ParseRequestURI(d.Chemin)
	// Un chemin non canonique serait redirigé par ServeMux, pas traité : c'est
	// une route inconnue.
	if err != nil || u.Host != "" || !strings.HasPrefix(u.Path, racine) || path.Clean(u.Path) != u.Path {
		s.refuserDistante(rep, d)
		return rep.statut, rep.corps.Bytes()
	}
	if !connu && u.Path != cheminAssociation {
		s.refuserSansProfil(rep, d)
		return rep.statut, rep.corps.Bytes()
	}
	r, err := http.NewRequestWithContext(ctx, d.Methode, u.RequestURI(), bytes.NewReader(d.Corps))
	if err != nil {
		s.refuserDistante(rep, d)
		return rep.statut, rep.corps.Bytes()
	}
	if d.Assistant {
		s.assistants.ServeHTTP(rep, r)
	} else {
		s.distantes.ServeHTTP(rep, r)
	}
	return rep.statut, rep.corps.Bytes()
}

// handlerDistant n'ouvre que les routes marquées ; tout le reste est refusé,
// routes ajoutées un jour comprises (AD-20). Un assistant n'a que les siennes
// (E09 AD-26).
func (s *Serveur) handlerDistant(assistant bool) http.Handler {
	mux := http.NewServeMux()
	fermee := func(w http.ResponseWriter, req *http.Request) { s.refuserDistante(w, *distanteDe(req)) }
	permises := s.routesAssistant()
	for _, r := range s.Routes() {
		switch {
		case r.Distante == Assistant && !assistant:
			r.h = assistantSeulement
		case r.Distante != Assistant && assistant:
			if r.h = permises[r.Methode+" "+r.Chemin]; r.h == nil {
				r.Distante = Fermee
			}
		}
		if r.Distante == Fermee || (r.Distante == SelonReglage && !s.TechniqueADistance) {
			mux.HandleFunc(r.Methode+" "+r.Chemin, fermee)
			continue
		}
		servir := s.reserver(r)
		mux.HandleFunc(r.Methode+" "+r.Chemin, func(w http.ResponseWriter, req *http.Request) {
			d := distanteDe(req)
			rev := &jeton.Revendications{Role: d.Role}
			rev.Subject = d.Sujet
			if rev.Subject == "" && !sansPass[r.Chemin] {
				s.refuserPass(w, req, d)
				return
			}
			servir(w, req, rev)
		})
	}
	mux.HandleFunc("/", fermee)
	return mux
}

func (s *Serveur) refuserDistante(w http.ResponseWriter, d Distante) {
	chemin, _, _ := strings.Cut(d.Chemin, "?")
	s.journaliser(journal.Entree{
		Heure: d.Recu, Type: "securite", Auteur: &journal.Auteur{Sujet: d.Sujet, Role: s.RoleApplique(d.Sujet, d.Role)}, Origine: journal.Origine{Canal: d.canal()},
		Nature: d.nature(), Action: "requete_refusee " + d.Methode + " " + chemin,
		CommandeID: d.CommandeID, Resultat: journal.ResultatRefus, Motif: "hors_perimetre_distant",
	})
	probleme(w, http.StatusForbidden, "hors_perimetre_distant", "Cette route n'est pas ouverte à distance.")
}

// Personne que désigne un compte : lui-même s'il a un profil, sinon celle à
// laquelle il a été associé (E05 AD-55).
func (s *Serveur) Personne(compte string) (string, bool) {
	if s.Config.Profils.De(compte).Sujet != "" {
		return compte, true
	}
	if s.Appareils != nil {
		if sujet, ok := s.Appareils.Personne(compte); ok && s.Config.Profils.De(sujet).Sujet != "" {
			return sujet, true
		}
	}
	return compte, false
}

// refuserSansProfil : un compte sans profil ni association n'a aucun droit à
// distance. Une lecture ne va que dans les logs, comme dans « reserver ».
func (s *Serveur) refuserSansProfil(w http.ResponseWriter, d Distante) {
	chemin, _, _ := strings.Cut(d.Chemin, "?")
	if d.Methode == http.MethodGet {
		s.Log.Warn("lecture refusée : compte sans profil", "chemin", chemin)
	} else {
		s.journaliser(journal.Entree{
			Heure: d.Recu, Type: "securite", Auteur: &journal.Auteur{Sujet: d.Sujet, Role: jeton.RoleInvite},
			Origine: journal.Origine{Canal: d.canal()}, Nature: d.nature(),
			Action: "requete_refusee " + d.Methode + " " + chemin, CommandeID: d.CommandeID,
			Resultat: journal.ResultatRefus, Motif: CompteSansProfil,
		})
	}
	probleme(w, http.StatusForbidden, CompteSansProfil, "Ce compte n'est associé à personne de la maison.")
}

// distanteDe rend la requête distante d'origine ; nil en local.
func distanteDe(r *http.Request) *Distante {
	d, ok := r.Context().Value(cleDistante{}).(Distante)
	if !ok {
		return nil
	}
	return &d
}

// commandeDe : l'identifiant donné par AWS suit la commande jusqu'au journal ;
// vide en local.
func commandeDe(r *http.Request) string {
	if d := distanteDe(r); d != nil {
		return d.CommandeID
	}
	return ""
}

// reponseDistante garde en mémoire la réponse d'une route.
type reponseDistante struct {
	entetes http.Header
	statut  int
	corps   bytes.Buffer
}

func (r *reponseDistante) Header() http.Header         { return r.entetes }
func (r *reponseDistante) WriteHeader(statut int)      { r.statut = statut }
func (r *reponseDistante) Write(b []byte) (int, error) { return r.corps.Write(b) }
