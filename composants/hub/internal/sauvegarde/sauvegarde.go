// Package sauvegarde envoie chaque jour au NAS, par WebDAV, une archive
// chiffrée de la configuration et des états persistants, la restaure et tient
// l'alerte « sauvegarde_en_echec » (AD-37, AD-38).
package sauvegarde

import (
	"context"
	"crypto/sha256"
	"errors"
	"fmt"
	"log/slog"
	"sync"
	"time"

	"github.com/vzwingma/NestorIA/composants/hub/internal/alertes"
	"github.com/vzwingma/NestorIA/composants/hub/internal/etats"
	"github.com/vzwingma/NestorIA/composants/hub/internal/secrets"
)

const (
	// periode de contrôle de l'échéance.
	periode = time.Minute
	// reprise après un échec (AD-37).
	reprise = time.Hour
	// delaiAlerte sans sauvegarde réussie (E01-REQ-77).
	delaiAlerte = 48 * time.Hour
	// provisoire : nom de l'archive tant qu'elle n'est pas vérifiée.
	provisoire = "nestor-ia-en-cours.tmp"
)

var jours = [...]string{"dimanche", "lundi", "mardi", "mercredi", "jeudi", "vendredi", "samedi"}

// nomJour : une archive par jour de la semaine, remplacée la semaine suivante.
func nomJour(j time.Weekday) string { return "nestor-ia-" + jours[j] + ".sauvegarde" }

// nomMois : une archive par mois, remplacée un an plus tard.
func nomMois(m time.Month) string { return fmt.Sprintf("nestor-ia-mois-%02d.sauvegarde", int(m)) }

// Sauvegarde faite, mais sans un réseau Zigbee. Le texte sert à l'alerte.
var (
	ErrSansZigbee = errors.New("Zigbee2MQTT n'a pas donné son archive")
	ErrSansDeconz = errors.New("la base de deCONZ est illisible")
)

// Options d'une sauvegarde.
type Options struct {
	NAS     *NAS        // nil : réglages du NAS absents
	Cle     secrets.Cle // nil : NESTOR_IA_CHIFFREMENT_CLE absente
	Donnees string
	Config  map[string]string // fichiers de configuration en service
	Heure   time.Duration     // heure UTC quotidienne, depuis minuit
	// Zigbee donne l'archive de Zigbee2MQTT ; nil : aucun équipement n'en dépend.
	Zigbee func(context.Context) ([]byte, error)
	// Deconz donne la base des appairages de deCONZ ; nil : pas de dossier (AD-53).
	Deconz  func(context.Context) ([]byte, error)
	Alertes *alertes.Registre
	Depot   *etats.Depot
	Log     *slog.Logger
}

// Sauvegarde quotidienne.
type Sauvegarde struct {
	o Options

	mu       sync.Mutex
	derniere time.Time // dernière réussite
	depuis   time.Time // premier démarrage sans réussite connue
	essai    time.Time // dernier essai
}

// Creer reprend la date de la dernière réussite.
func Creer(o Options) *Sauvegarde {
	s := &Sauvegarde{o: o}
	o.Depot.Lire(func(c *etats.Contenu) { s.derniere, s.depuis = c.Sauvegarde.Derniere, c.Sauvegarde.Depuis })
	return s
}

// Derniere réussite ; zéro : aucune.
func (s *Sauvegarde) Derniere() time.Time {
	s.mu.Lock()
	defer s.mu.Unlock()
	return s.derniere
}

// Surveiller fait la sauvegarde à son heure jusqu'à l'annulation de ctx.
func (s *Sauvegarde) Surveiller(ctx context.Context) {
	t := time.NewTicker(periode)
	defer t.Stop()
	for {
		s.Controler(ctx, time.Now().UTC())
		select {
		case <-ctx.Done():
			return
		case <-t.C:
		}
	}
}

// echeance : dernière heure de sauvegarde passée.
func echeance(maintenant time.Time, heure time.Duration) time.Time {
	e := maintenant.UTC().Truncate(24 * time.Hour).Add(heure)
	if e.After(maintenant) {
		e = e.Add(-24 * time.Hour)
	}
	return e
}

// Controler sauvegarde si l'échéance n'est pas couverte, puis tient l'alerte.
// Un Pi éteint à l'heure dite rattrape au démarrage.
func (s *Sauvegarde) Controler(ctx context.Context, maintenant time.Time) {
	s.mu.Lock()
	nouveau := s.depuis.IsZero()
	if nouveau {
		s.depuis = maintenant
	}
	du := s.derniere.Before(echeance(maintenant, s.o.Heure)) && (s.essai.IsZero() || maintenant.Sub(s.essai) >= reprise)
	if du {
		s.essai = maintenant
	}
	s.mu.Unlock()
	reussi := false
	if du && s.o.NAS != nil && s.o.Cle != nil {
		if err := s.Envoyer(ctx, maintenant); err != nil {
			if ctx.Err() != nil {
				return
			}
			s.o.Log.Warn("sauvegarde impossible ou incomplète, nouvel essai dans une heure", "erreur", err)
			for _, sans := range []error{ErrSansZigbee, ErrSansDeconz} {
				if errors.Is(err, sans) {
					s.o.Alertes.Ouvrir(alertes.SauvegardeEnEchec, nil, "Sauvegarde faite sans le réseau Zigbee : "+sans.Error()+".")
				}
			}
		} else {
			reussi = true
		}
	}
	s.mu.Lock()
	if reussi {
		s.derniere = maintenant
	}
	derniere, depuis := s.derniere, s.depuis
	s.mu.Unlock()
	if nouveau || reussi {
		s.o.Depot.Modifier(func(c *etats.Contenu) { c.Sauvegarde = etats.Sauvegarde{Derniere: derniere, Depuis: depuis} })
	}
	reference := derniere
	if reference.IsZero() {
		reference = depuis
	}
	switch {
	case maintenant.Sub(reference) >= delaiAlerte:
		s.o.Alertes.Ouvrir(alertes.SauvegardeEnEchec, nil, "Aucune sauvegarde sur le NAS depuis 48 heures.")
	case reussi: // seule une sauvegarde complète résout l'alerte
		s.o.Alertes.Resoudre(alertes.SauvegardeEnEchec, nil)
	}
}

// Envoyer écrit l'archive sous un nom provisoire, la relit, la compare puis la
// renomme ; la première du mois est aussi gardée sous le nom du mois. Le hub
// ne supprime rien. S'il manque un réseau Zigbee, le reste est déposé pour le
// jour seulement, celle du mois garde le réseau, et l'erreur est ErrSansZigbee
// (E04 AD-10) ou ErrSansDeconz (AD-53).
func (s *Sauvegarde) Envoyer(ctx context.Context, maintenant time.Time) error {
	if s.o.NAS == nil {
		return errors.New("réglages du NAS absents (NESTOR_IA_SAUVEGARDE_URL, _UTILISATEUR, _MOT_DE_PASSE)")
	}
	if s.o.Cle == nil {
		return errors.New("NESTOR_IA_CHIFFREMENT_CLE absente : aucune sauvegarde sans chiffrement")
	}
	reseaux, manque := s.lireReseaux(ctx)
	data, err := archiver(s.o.Cle, s.o.Donnees, s.o.Config, reseaux, maintenant)
	if err != nil {
		return fmt.Errorf("archive : %w", err)
	}
	jour := maintenant.UTC()
	noms := []string{nomJour(jour.Weekday())}
	derniere := s.Derniere().UTC()
	if manque != nil {
		// L'archive du mois attend une sauvegarde complète.
	} else if jour.Day() == 1 || derniere.IsZero() || derniere.Month() != jour.Month() || derniere.Year() != jour.Year() {
		noms = append(noms, nomMois(jour.Month()))
	}
	for _, nom := range noms {
		if err := s.deposer(ctx, nom, data); err != nil {
			return err
		}
	}
	s.o.Log.Info("sauvegarde envoyée sur le NAS", "archives", noms, "octets", len(data), "zigbee", len(reseaux) > 0)
	return manque
}

// lireReseaux demande à chaque passerelle son réseau Zigbee ; l'erreur réunit
// ceux qui manquent.
func (s *Sauvegarde) lireReseaux(ctx context.Context) (map[string][]byte, error) {
	reseaux := map[string][]byte{}
	var manque error
	for _, r := range []struct {
		fichier string
		lire    func(context.Context) ([]byte, error)
		sans    error
	}{
		{fichierZigbee, s.o.Zigbee, ErrSansZigbee},
		{fichierDeconz, s.o.Deconz, ErrSansDeconz},
	} {
		if r.lire == nil {
			continue
		}
		data, err := r.lire(ctx)
		if err != nil {
			manque = errors.Join(manque, fmt.Errorf("%w : %w", r.sans, err))
			continue
		}
		reseaux[r.fichier] = data
	}
	return reseaux, manque
}

func (s *Sauvegarde) deposer(ctx context.Context, nom string, data []byte) error {
	if err := s.o.NAS.ecrire(ctx, provisoire, data); err != nil {
		return err
	}
	relu, err := s.o.NAS.lire(ctx, provisoire, int64(len(data)))
	if err != nil {
		return err
	}
	if sha256.Sum256(relu) != sha256.Sum256(data) {
		return errors.New("l'archive relue sur le NAS diffère de l'archive envoyée")
	}
	return s.o.NAS.renommer(ctx, provisoire, nom)
}
