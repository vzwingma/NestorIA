// Package ouvertures surveille les ouvertures déclarées (E03 AD-40 à AD-48) :
// une ouverture qui dure ouvre une alerte, rappelée puis laissée en place ;
// maison vide, chaque passage est signalé (passages.go). Il ne commande aucun équipement et n'importe que modele et alertes.
package ouvertures

import (
	"context"
	"fmt"
	"strings"
	"time"

	"github.com/vzwingma/NestorIA/composants/hub/internal/alertes"
	"github.com/vzwingma/NestorIA/composants/hub/internal/modele"
)

// Options de la surveillance.
type Options struct {
	Ouvertures []modele.Ouverture
	Noms       modele.Noms
	// Etat d'un capteur, tel que sa passerelle le connaît.
	Etat    func(id string) modele.Instantane
	Alertes *alertes.Registre
	// Horloge donne les dates publiées ; Ecoule, le temps monotone écoulé
	// depuis un point fixe, qui mesure les durées (AD-41).
	Horloge func() time.Time
	Ecoule  func() time.Duration
	// Synchronisee dit si l'heure est sûre (AD-44).
	Synchronisee func() (bool, error)
	// Vide dit si la présence est Absents (AD-47) ; nil : jamais.
	Vide    func() bool
	Periode time.Duration // 1 s si nulle
}

// suivi d'un capteur vu ouvert.
type suivi struct {
	depuis time.Time
	debut  time.Duration // Ecoule à l'ouverture
	// parDates : ouverture reprise d'avant le redémarrage, dont la durée vient
	// des dates (AD-44).
	parDates bool
}

// Surveillance des ouvertures ; son état n'est lu et écrit que par une
// goroutine.
type Surveillance struct {
	o      Options
	suivis map[string]*suivi
	// Dernier état lu de chaque capteur, et passages en attente d'un retour.
	connus   map[string]bool
	attentes map[string]*passage
}

// Nouvelle prépare la surveillance et résout les alertes conservées dont
// l'ouverture n'est plus déclarée (AD-44).
func Nouvelle(o Options) *Surveillance {
	if o.Periode <= 0 {
		o.Periode = time.Second
	}
	declarees := map[string]bool{}
	for _, d := range o.Ouvertures {
		declarees[d.EquipementID] = true
	}
	for _, a := range o.Alertes.Lister(alertes.Ouverte, 1<<20) {
		if (a.Type == alertes.OuvertureOubliee || a.Type == alertes.OuvertureMaisonVide) && a.Cible != nil && !declarees[a.Cible.ID] {
			o.Alertes.Resoudre(a.Type, a.Cible)
		}
	}
	return &Surveillance{o: o, suivis: map[string]*suivi{}, connus: map[string]bool{}, attentes: map[string]*passage{}}
}

// Surveiller relit les capteurs à chaque période, jusqu'à la fin du contexte.
func (s *Surveillance) Surveiller(ctx context.Context) {
	t := time.NewTicker(s.o.Periode)
	defer t.Stop()
	for {
		s.Relever()
		select {
		case <-ctx.Done():
			return
		case <-t.C:
		}
	}
}

// Relever lit une fois chaque capteur déclaré.
func (s *Surveillance) Relever() {
	for _, d := range s.o.Ouvertures {
		s.relever(d)
		s.signaler(d)
	}
}

func (s *Surveillance) relever(d modele.Ouverture) {
	inst := s.o.Etat(d.EquipementID)
	ouvert, connu := inst.Etat[modele.Ouvert].(bool)
	// AD-43 : un capteur muet ne prouve rien ; la durée court toujours.
	if inst.Disponibilite != modele.Disponible || !connu {
		return
	}
	cible := cibleDe(d)
	s.noterPassage(d, ouvert)
	if !ouvert {
		delete(s.suivis, d.EquipementID)
		s.o.Alertes.Resoudre(alertes.OuvertureOubliee, cible)
		return
	}
	a, alerte := s.o.Alertes.OuverteDe(alertes.OuvertureOubliee, cible)
	v := s.suivis[d.EquipementID]
	if v == nil {
		v = &suivi{depuis: s.o.Horloge(), debut: s.o.Ecoule()}
		if alerte && a.Depuis != nil {
			v.depuis, v.parDates = *a.Depuis, true
		}
		s.suivis[d.EquipementID] = v
	}
	if !alerte {
		if s.o.Ecoule()-v.debut >= d.Alerte {
			s.o.Alertes.OuvrirOubli(cible, s.o.Noms.De(d.EquipementID)+" : restée ouverte.", v.depuis, prochain(d, v.depuis, 0))
		}
		return
	}
	s.rappeler(d, v, a)
}

func (s *Surveillance) rappeler(d modele.Ouverture, v *suivi, a alertes.Alerte) {
	if a.Rappels == nil || a.Rappels.ArretesLe != nil {
		return
	}
	s.o.Alertes.Prevoir(a.ID, prochain(d, v.depuis, a.Rappels.Nombre))
	duree := s.o.Ecoule() - v.debut
	if v.parDates {
		if ok, err := s.o.Synchronisee(); err != nil || !ok {
			return
		}
		duree = s.o.Horloge().Sub(v.depuis)
	}
	// Plusieurs rappels échus : un seul part, au rang du dernier (AD-44).
	echus := 0
	for _, r := range d.Rappels {
		if duree >= r {
			echus++
		}
	}
	if echus > a.Rappels.Nombre {
		s.o.Alertes.Rappeler(a.ID, echus, prochain(d, v.depuis, echus), "ouverte depuis "+Duree(duree))
	}
}

// prochain donne l'heure du rappel qui suit les n premiers ; nil s'il n'y en a
// plus.
func prochain(d modele.Ouverture, depuis time.Time, n int) *time.Time {
	if n >= len(d.Rappels) {
		return nil
	}
	t := depuis.Add(d.Rappels[n])
	return &t
}

// Duree écrit une durée pour les logs : « 30 s », « 5 min », « 2 h 15 min ».
func Duree(d time.Duration) string {
	if d < time.Minute {
		return fmt.Sprintf("%d s", int(d/time.Second))
	}
	var parties []string
	if h := int(d / time.Hour); h > 0 {
		parties = append(parties, fmt.Sprintf("%d h", h))
	}
	if m := int(d % time.Hour / time.Minute); m > 0 {
		parties = append(parties, fmt.Sprintf("%d min", m))
	}
	return strings.Join(parties, " ")
}
