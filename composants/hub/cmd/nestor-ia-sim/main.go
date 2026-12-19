// Commande nestor-ia-sim : simule au format Zigbee2MQTT les équipements
// déclarés dans la configuration du hub dont l'adresse commence par « sim_ »
// (E01-REQ-10). Il ne touche ni deCONZ ni la clé ConBee.
package main

import (
	"flag"
	"fmt"
	"log/slog"
	"os"
	"os/signal"
	"strings"
	"syscall"
	"time"

	"github.com/vzwingma/NestorIA/composants/hub/internal/config"
	"github.com/vzwingma/NestorIA/composants/hub/internal/simulateur"
)

func env(nom, defaut string) string {
	if v := os.Getenv(nom); v != "" {
		return v
	}
	return defaut
}

func main() {
	dossier := flag.String("config", env("NESTOR_IA_CONFIG", "/etc/nestor-ia/config"), "dossier de configuration du hub")
	broker := flag.String("broker", env("NESTOR_IA_BROKER", "tcp://127.0.0.1:1883"), "broker MQTT local")
	periode := flag.Duration("periode", time.Minute, "intervalle des mesures des capteurs")
	flag.Parse()

	log := slog.New(slog.NewJSONHandler(os.Stderr, nil))
	cfg, err := config.Charger(*dossier)
	if err != nil {
		fmt.Fprintln(os.Stderr, "nestor-ia-sim :", err)
		os.Exit(1)
	}
	var eqs []simulateur.Equipement
	for _, e := range cfg.Equipements {
		if strings.HasPrefix(e.Adresse, "sim_") {
			eqs = append(eqs, simulateur.Equipement{Nom: e.Adresse, Type: e.Type})
		}
	}
	if len(eqs) == 0 {
		fmt.Fprintln(os.Stderr, "nestor-ia-sim : aucun équipement dont l'adresse commence par sim_")
		os.Exit(1)
	}
	sim, err := simulateur.Demarrer(*broker, eqs, *periode, log)
	if err != nil {
		fmt.Fprintln(os.Stderr, "nestor-ia-sim :", err)
		os.Exit(1)
	}
	sig := make(chan os.Signal, 1)
	signal.Notify(sig, syscall.SIGINT, syscall.SIGTERM)
	<-sig
	sim.Arreter()
}
