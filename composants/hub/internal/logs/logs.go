// Package logs met en forme les logs du hub, lus à l'œil dans Portainer
// (story 8, AD-44, AD-45, AD-48) : une ligne par événement, à la façon de
// Logback, « date heure NIVEAU Rubrique phrase ».
package logs

import (
	"context"
	"io"
	"log/slog"
	"slices"
	"strconv"
	"strings"
	"sync"
	"time"
	"unicode"
	"unicode/utf8"
)

// Rubriques d'une ligne (AD-45).
const (
	Hub          = "Hub"
	Zigbee       = "Zigbee"
	Tydom        = "Tydom"
	Freebox      = "Freebox"
	Presence     = "Présence"
	Phase        = "Phase"
	Scenario     = "Scénario"
	Commande     = "Commande"
	Alerte       = "Alerte"
	Pi           = "Pi"
	Distant      = "Distant"
	Notification = "Notification"
	Historique   = "Historique"
	Linky        = "Linky"
)

const (
	cleRubrique = "rubrique"
	cleErreur   = "erreur"
	formatHeure = "2006-01-02 15:04:05.000"

	largeurNiveau   = 5
	largeurRubrique = 16
)

// Nouveau écrit sur w des lignes à l'heure de fuseau, sous la rubrique Hub.
func Nouveau(w io.Writer, fuseau *time.Location) *slog.Logger {
	return slog.New(&gestionnaire{mu: &sync.Mutex{}, w: w, fuseau: fuseau, rubrique: Hub})
}

// Pour donne le logger d'une rubrique.
func Pour(log *slog.Logger, rubrique string) *slog.Logger {
	return log.With(cleRubrique, rubrique)
}

type gestionnaire struct {
	mu       *sync.Mutex
	w        io.Writer
	fuseau   *time.Location
	rubrique string
	prefixe  string // groupes ouverts
	attrs    []slog.Attr
}

func (g *gestionnaire) Enabled(_ context.Context, niveau slog.Level) bool {
	return niveau >= slog.LevelInfo
}

func (g *gestionnaire) WithAttrs(attrs []slog.Attr) slog.Handler {
	c := *g
	c.attrs = slices.Clone(g.attrs)
	for _, a := range attrs {
		if a.Key == cleRubrique {
			c.rubrique = a.Value.String()
			continue
		}
		a.Key = g.prefixe + a.Key
		c.attrs = append(c.attrs, a)
	}
	return &c
}

func (g *gestionnaire) WithGroup(nom string) slog.Handler {
	c := *g
	if nom != "" {
		c.prefixe += nom + "."
	}
	return &c
}

// Handle écrit la phrase, puis les autres attributs entre parenthèses et
// l'erreur technique après « : ».
func (g *gestionnaire) Handle(_ context.Context, r slog.Record) error {
	var details []string
	erreur := ""
	noter := func(a slog.Attr) {
		if a.Key == cleErreur {
			erreur = a.Value.String()
			return
		}
		details = append(details, a.Key+"="+a.Value.String())
	}
	for _, a := range g.attrs {
		noter(a)
	}
	r.Attrs(func(a slog.Attr) bool {
		if a.Key != cleErreur {
			a.Key = g.prefixe + a.Key
		}
		noter(a)
		return true
	})
	var b strings.Builder
	b.WriteString(r.Time.In(g.fuseau).Format(formatHeure))
	b.WriteByte(' ')
	b.WriteString(completer(r.Level.String(), largeurNiveau))
	b.WriteByte(' ')
	b.WriteString(completer(g.rubrique, largeurRubrique))
	phrase := r.Message
	if len(details) > 0 {
		phrase += " (" + strings.Join(details, ", ") + ")"
	}
	if erreur != "" {
		phrase += " : " + erreur
	}
	b.WriteString(echapper(phrase))
	b.WriteByte('\n')
	g.mu.Lock()
	defer g.mu.Unlock()
	_, err := io.WriteString(g.w, b.String())
	return err
}

func completer(s string, largeur int) string {
	return s + strings.Repeat(" ", max(0, largeur-utf8.RuneCountInString(s)))
}

// echapper remplace sauts de ligne et caractères de contrôle : un texte reçu
// d'un équipement ou d'un client ne fabrique pas de ligne (AD-48).
func echapper(s string) string {
	if strings.IndexFunc(s, interdit) < 0 {
		return s
	}
	var b strings.Builder
	for _, r := range s {
		if !interdit(r) {
			b.WriteRune(r)
			continue
		}
		q := strconv.QuoteRune(r)
		b.WriteString(q[1 : len(q)-1])
	}
	return b.String()
}

func interdit(r rune) bool { return !unicode.IsGraphic(r) }
