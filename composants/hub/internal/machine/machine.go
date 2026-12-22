// Package machine relève la santé du Raspberry Pi sans privilège et tient ses
// alertes (AD-35). Docker laisse /proc/meminfo, /proc/stat et la température
// lisibles, avec les valeurs de tout le Pi.
package machine

import (
	"bufio"
	"context"
	"errors"
	"log/slog"
	"math"
	"os"
	"path/filepath"
	"strconv"
	"strings"
	"sync"
	"time"

	"github.com/vzwingma/NestorIA/composants/hub/internal/alertes"
	"github.com/vzwingma/NestorIA/composants/hub/internal/modele"
)

const (
	// Periode entre deux relevés (E01-REQ-29).
	Periode = time.Minute
	// releves de suite pour ouvrir ou résoudre une alerte.
	releves = 5
	// marge sous le seuil (points ou °C) pour résoudre.
	marge = 5

	normale  = "normale"
	degradee = "degradee"
)

// Options du releveur.
type Options struct {
	Racine  string // "/" par défaut ; les tests lisent un dossier d'exemple
	Donnees string // volume dont on mesure l'espace
	Seuils  modele.SeuilsRaspberryPi
	Alertes *alertes.Registre
	Log     *slog.Logger
	// Disque rend le pourcentage occupé ; statfs par défaut.
	Disque func(chemin string) (int, error)
}

// suite compte les relevés consécutifs d'une mesure.
type suite struct {
	typ, libelle, unite string
	seuil               int
	au, sous            int
	ouverte             bool
}

// Releveur publie la mesure raspberry_pi.
type Releveur struct {
	o Options

	mu         sync.Mutex
	mesure     modele.Mesure
	suites     map[string]*suite
	cpuTotal   uint64
	cpuInactif uint64
	minimum    int
	illisibles map[string]bool
}

var cible = &alertes.Cible{Genre: alertes.GenreMesure, ID: modele.MesurePi}

// Nouveau reprend les alertes du Pi restées ouvertes.
func Nouveau(o Options) *Releveur {
	if o.Racine == "" {
		o.Racine = "/"
	}
	if o.Disque == nil {
		o.Disque = disque
	}
	r := &Releveur{o: o, illisibles: map[string]bool{}, mesure: modele.Mesure{Cle: modele.MesurePi, Nom: "Raspberry Pi"},
		suites: map[string]*suite{
			"memoire":     {typ: alertes.PiMemoire, libelle: "mémoire utilisée", unite: " %", seuil: o.Seuils.MemoirePct},
			"processeur":  {typ: alertes.PiProcesseur, libelle: "processeur", unite: " %", seuil: o.Seuils.ProcesseurPct},
			"temperature": {typ: alertes.PiTemperature, libelle: "température", unite: " °C", seuil: o.Seuils.TemperatureC},
			"disque":      {typ: alertes.PiDisque, libelle: "disque", unite: " %", seuil: o.Seuils.DisquePct},
		}}
	for _, a := range o.Alertes.Toutes() {
		for _, s := range r.suites {
			if a.Type == s.typ && a.Etat == alertes.Ouverte {
				s.ouverte = true
			}
		}
	}
	return r
}

// Surveiller relève chaque minute jusqu'à l'annulation de ctx.
func (r *Releveur) Surveiller(ctx context.Context) {
	t := time.NewTicker(Periode)
	defer t.Stop()
	for {
		r.Relever(time.Now().UTC())
		select {
		case <-ctx.Done():
			return
		case <-t.C:
		}
	}
}

// Relever lit les mesures et applique les seuils.
func (r *Releveur) Relever(maintenant time.Time) {
	r.mu.Lock()
	var p modele.MesuresPi
	var actions []func()
	noter := func(cle string, err error) bool {
		if err != nil && !r.illisibles[cle] {
			r.o.Log.Warn("mesure du Raspberry Pi illisible", "mesure", cle, "erreur", err)
		}
		r.illisibles[cle] = err != nil
		return err == nil
	}
	// Une mesure illisible ne compte pas : son alerte reste en l'état.
	juger := func(cle string, v float64) {
		s := r.suites[cle]
		switch {
		case v >= float64(s.seuil):
			s.au, s.sous = s.au+1, 0
		case v <= float64(s.seuil-marge):
			s.au, s.sous = 0, s.sous+1
		default:
			s.au, s.sous = 0, 0
		}
		switch {
		case s.au >= releves:
			s.ouverte = true
			msg := "Raspberry Pi : " + s.libelle + " à " + strconv.Itoa(int(math.Round(v))) + s.unite + "."
			actions = append(actions, func() { r.o.Alertes.Ouvrir(s.typ, cible, msg) })
		case s.sous >= releves:
			s.ouverte = false
			actions = append(actions, func() { r.o.Alertes.Resoudre(s.typ, cible) })
		}
	}

	total, libre, err := r.memoire()
	if noter("memoire", err) {
		pct, mo := pourcent(total-libre, total), int(libre/1024)
		if r.minimum == 0 || mo < r.minimum {
			r.minimum = mo
		}
		p.MemoirePct, p.MemoireDisponibleMo = &pct, &mo
		juger("memoire", float64(pct))
	}
	if r.minimum > 0 {
		m := r.minimum
		p.MemoireDisponibleMin = &m
	}
	cpuTotal, inactif, err := r.processeur()
	if noter("processeur", err) {
		// Le premier relevé n'a pas de point de comparaison.
		if r.cpuTotal > 0 && cpuTotal > r.cpuTotal && inactif >= r.cpuInactif {
			d, i := cpuTotal-r.cpuTotal, min(inactif-r.cpuInactif, cpuTotal-r.cpuTotal)
			pct := pourcent(d-i, d)
			p.ProcesseurPct = &pct
			juger("processeur", float64(pct))
		}
		r.cpuTotal, r.cpuInactif = cpuTotal, inactif
	}
	temp, err := r.temperature()
	if noter("temperature", err) {
		p.TemperatureC = &temp
		juger("temperature", temp)
	}
	occupe, err := r.o.Disque(r.o.Donnees)
	if noter("disque", err) {
		p.DisquePct = &occupe
		juger("disque", float64(occupe))
	}

	etat := normale
	for _, s := range r.suites {
		if s.ouverte {
			etat = degradee
		}
	}
	if etat != r.mesure.Etat {
		depuis := maintenant
		r.mesure.Etat, r.mesure.Depuis = etat, &depuis
		r.o.Log.Info("mesure technique", "cle", modele.MesurePi, "etat", etat)
	}
	releveLe := maintenant
	r.mesure.MisAJour, r.mesure.Pi = &releveLe, &p
	r.mu.Unlock()
	for _, a := range actions {
		a()
	}
}

// Mesures publiées : le Raspberry Pi.
func (r *Releveur) Mesures() []modele.Mesure {
	r.mu.Lock()
	defer r.mu.Unlock()
	return []modele.Mesure{r.mesure}
}

// pourcent arrondit partie/total.
func pourcent(partie, total uint64) int {
	if total == 0 {
		return 0
	}
	return int((partie*100 + total/2) / total)
}

// memoire rend MemTotal et MemAvailable, en ko.
func (r *Releveur) memoire() (total, libre uint64, err error) {
	f, err := os.Open(filepath.Join(r.o.Racine, "proc", "meminfo"))
	if err != nil {
		return 0, 0, err
	}
	defer f.Close()
	vus := 0
	s := bufio.NewScanner(f)
	for s.Scan() {
		champs := strings.Fields(s.Text())
		if len(champs) < 2 {
			continue
		}
		var dest *uint64
		switch champs[0] {
		case "MemTotal:":
			dest = &total
		case "MemAvailable:":
			dest = &libre
		default:
			continue
		}
		if *dest, err = strconv.ParseUint(champs[1], 10, 64); err != nil {
			return 0, 0, err
		}
		vus++
	}
	if err := s.Err(); err != nil {
		return 0, 0, err
	}
	if vus != 2 || total == 0 || libre > total {
		return 0, 0, errors.New("MemTotal ou MemAvailable absent")
	}
	return total, libre, nil
}

// processeur rend les temps cumulés (tous les cœurs) : total et inactif
// (idle et iowait).
func (r *Releveur) processeur() (total, inactif uint64, err error) {
	b, err := os.ReadFile(filepath.Join(r.o.Racine, "proc", "stat"))
	if err != nil {
		return 0, 0, err
	}
	ligne, _, _ := strings.Cut(string(b), "\n")
	champs := strings.Fields(ligne)
	if len(champs) < 6 || champs[0] != "cpu" {
		return 0, 0, errors.New("ligne « cpu » absente")
	}
	// guest et guest_nice (au-delà de steal) sont déjà comptés dans user et nice.
	for i, c := range champs[1:min(len(champs), 9)] {
		v, err := strconv.ParseUint(c, 10, 64)
		if err != nil {
			return 0, 0, err
		}
		total += v
		if i == 3 || i == 4 {
			inactif += v
		}
	}
	return total, inactif, nil
}

// temperature en °C, au dixième.
func (r *Releveur) temperature() (float64, error) {
	b, err := os.ReadFile(filepath.Join(r.o.Racine, "sys", "class", "thermal", "thermal_zone0", "temp"))
	if err != nil {
		return 0, err
	}
	milli, err := strconv.Atoi(strings.TrimSpace(string(b)))
	if err != nil {
		return 0, err
	}
	return math.Round(float64(milli)/100) / 10, nil
}
