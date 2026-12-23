package main

import (
	"github.com/vzwingma/NestorIA/composants/hub/internal/config"
	"github.com/vzwingma/NestorIA/composants/hub/internal/distant"
	"github.com/vzwingma/NestorIA/composants/hub/internal/modele"
	"github.com/vzwingma/NestorIA/composants/hub/internal/supervision"
)

// nomsDe : tout ce que les logs citent par son nom (AD-48).
func nomsDe(cfg *config.Config) modele.Noms {
	noms := supervision.NomsPasserelles()
	noms[modele.MesureFreebox], noms[modele.MesurePi] = "Freebox", "Raspberry Pi"
	noms[distant.CleMesure] = "accès distant"
	for _, m := range cfg.Mesures {
		noms[m.Cle] = m.Nom
	}
	for _, e := range cfg.Equipements {
		noms[e.ID] = e.Nom
	}
	for _, g := range cfg.Groupes {
		noms[g.ID] = g.Nom
	}
	for _, s := range cfg.Scenarios {
		noms[s.ID] = s.Nom
	}
	return noms
}
