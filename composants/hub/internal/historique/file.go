package historique

import (
	"bufio"
	"bytes"
	"encoding/json"
	"errors"
	"io"
	"io/fs"
	"log/slog"
	"math"
	"os"
	"sort"
	"time"
)

// Points en attente (AD-74).
const (
	attenteFichier = 15 * time.Minute
	gardeMax       = 30 * 24 * time.Hour
	// gardeApres : une fois la limite atteinte, un jour entier est abandonné,
	// pour ne réécrire le fichier qu'une fois par jour.
	gardeApres = gardeMax - 24*time.Hour
	// Un paquet reste sous la limite d'Atlas, 100 opérations par seconde : un
	// document par série et par jour, donc une opération chacun.
	documentsParPaquet = 50
	pointsParPaquet    = 2000
)

// ligne du fichier ; v nul : mesure inconnue.
type ligne struct {
	Serie  string   `json:"s"`
	Heure  int64    `json:"t"` // ms, UTC
	Valeur *float64 `json:"v"`
}

// file des points que la base n'a pas confirmés, du plus ancien au plus récent.
// Le fichier contient ses « ecrits » premiers points, et parfois des points
// déjà confirmés : les renvoyer est sans effet. Appelée sous Service.mu.
type file struct {
	chemin string
	ecrire func(chemin string, contenu []byte) error
	log    *slog.Logger

	points []Point
	ecrits int
	// oublies : points abandonnés depuis le démarrage.
	oublies int
	echec   bool // écriture en échec, déjà dite
	present bool // le fichier existe
	essai   time.Time
}

func (f *file) ajouter(p ...Point) { f.points = append(f.points, p...) }

func (f *file) ancien() (time.Time, bool) {
	if len(f.points) == 0 {
		return time.Time{}, false
	}
	return f.points[0].Heure, true
}

func jourDe(t time.Time) string { return t.UTC().Format(time.DateOnly) }

func documentDe(p Point) string { return p.Serie + "|" + jourDe(p.Heure) }

// paquet rend une copie des plus anciens points.
func (f *file) paquet() []Point {
	documents := map[string]bool{}
	n := 0
	for ; n < len(f.points) && n < pointsParPaquet; n++ {
		d := documentDe(f.points[n])
		if !documents[d] && len(documents) == documentsParPaquet {
			break
		}
		documents[d] = true
	}
	return append([]Point(nil), f.points[:n]...)
}

// confirmer oublie les n premiers points ; plus rien d'écrit n'attend : le
// fichier disparaît.
func (f *file) confirmer(n int) {
	if n <= 0 {
		return
	}
	if f.points = f.points[n:]; len(f.points) == 0 {
		f.points = nil // rend la mémoire d'un long rattrapage
	}
	f.ecrits = max(0, f.ecrits-n)
	if f.ecrits == 0 && f.present {
		if err := os.Remove(f.chemin); err != nil && !errors.Is(err, fs.ErrNotExist) {
			f.dire(err)
			return
		}
		f.present = false
	}
}

// entretenir écrit les points qui attendent depuis un quart d'heure, tous
// ensemble pour ménager la carte SD, et abandonne ceux de plus de 30 jours.
func (f *file) entretenir(maintenant time.Time) {
	f.oublier(maintenant)
	if f.ecrits < len(f.points) && maintenant.Sub(f.points[f.ecrits].Heure) >= attenteFichier &&
		maintenant.Sub(f.essai).Abs() >= time.Minute {
		f.essai = maintenant
		f.garder()
	}
}

func (f *file) oublier(maintenant time.Time) {
	if t, attend := f.ancien(); !attend || maintenant.Sub(t) <= gardeMax {
		return
	}
	limite := maintenant.Add(-gardeApres)
	n := sort.Search(len(f.points), func(i int) bool { return f.points[i].Heure.After(limite) })
	f.points = append([]Point(nil), f.points[n:]...)
	f.oublies += n
	f.ecrits = max(0, f.ecrits-n)
	f.log.Error("historique : mesures abandonnées, en attente depuis plus de 30 jours", "nombre", n)
	f.reecrire()
}

// garder ajoute au fichier les points qui n'y sont pas.
func (f *file) garder() {
	if f.chemin == "" || f.ecrits == len(f.points) {
		return
	}
	contenu := lignes(f.points[f.ecrits:])
	if f.echec { // l'essai précédent a pu laisser une ligne coupée
		contenu = append([]byte("\n"), contenu...)
	}
	if err := f.completer(contenu); err != nil {
		f.dire(err)
		return
	}
	f.ecrits, f.present, f.echec = len(f.points), true, false
}

func (f *file) completer(contenu []byte) (err error) {
	d, err := os.OpenFile(f.chemin, os.O_APPEND|os.O_CREATE|os.O_WRONLY, 0o600)
	if err != nil {
		return err
	}
	defer func() { err = errors.Join(err, d.Close()) }()
	if _, err = d.Write(contenu); err != nil {
		return err
	}
	return d.Sync()
}

func (f *file) reecrire() {
	if f.chemin == "" {
		return
	}
	if err := f.ecrire(f.chemin, lignes(f.points)); err != nil {
		// L'ancien fichier garde des points de trop : les renvoyer est sans effet.
		f.dire(err)
		return
	}
	f.ecrits, f.present, f.echec = len(f.points), true, false
}

func (f *file) dire(err error) {
	if !f.echec {
		f.log.Error("historique : fichier des mesures en attente impossible à écrire", "erreur", err)
	}
	f.echec = true
}

func lignes(points []Point) []byte {
	var b bytes.Buffer
	enc := json.NewEncoder(&b)
	for _, p := range points {
		l := ligne{Serie: p.Serie, Heure: p.Heure.UnixMilli()}
		if !math.IsNaN(p.Valeur) {
			l.Valeur = &p.Valeur
		}
		_ = enc.Encode(l) // ni NaN ni infini ici
	}
	return b.Bytes()
}

// relire reprend les points d'avant le redémarrage ; une ligne coupée par une
// panne de courant est ignorée, et le fichier remis au propre.
func (f *file) relire(maintenant time.Time) {
	if f.chemin == "" {
		return
	}
	d, err := os.Open(f.chemin)
	if errors.Is(err, fs.ErrNotExist) {
		return
	}
	if err != nil {
		f.dire(err)
		return
	}
	noms := map[string]string{} // un seul exemplaire de chaque nom en mémoire
	abimees := 0
	lecteur := bufio.NewReader(d)
	for err == nil {
		var brut []byte
		brut, err = lecteur.ReadBytes('\n')
		if brut = bytes.TrimSpace(brut); len(brut) == 0 {
			continue
		}
		var l ligne
		if json.Unmarshal(brut, &l) != nil || l.Serie == "" || l.Heure <= 0 {
			abimees++
			continue
		}
		if _, connu := noms[l.Serie]; !connu {
			noms[l.Serie] = l.Serie
		}
		p := Point{noms[l.Serie], time.UnixMilli(l.Heure), Inconnue}
		if l.Valeur != nil {
			p.Valeur = *l.Valeur
		}
		f.points = append(f.points, p)
	}
	_ = d.Close()
	f.present = true
	// Une horloge corrigée entre deux relevés a pu les écrire en désordre.
	sort.SliceStable(f.points, func(i, j int) bool { return f.points[i].Heure.Before(f.points[j].Heure) })
	f.ecrits = len(f.points)
	if !errors.Is(err, io.EOF) { // carte SD en défaut : la suite du fichier est mise de côté
		f.log.Error("historique : fichier des mesures en attente lu en partie", "erreur", err)
		f.ecrits, f.present = 0, false
		if err := os.Rename(f.chemin, f.chemin+".illisible"); err != nil {
			f.dire(err)
		}
	} else if abimees > 0 {
		f.log.Warn("historique : fichier des mesures en attente abîmé, lignes ignorées", "lignes", abimees)
		f.reecrire()
	}
	f.oublier(maintenant)
}
