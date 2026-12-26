// Commande portier : la fonction AWS Lambda qui refuse les comptes non
// déclarés de l'annuaire (E05 AD-14, AD-55).
package main

import (
	"context"
	"log/slog"
	"os"

	"github.com/aws/aws-lambda-go/lambda"
	"github.com/aws/aws-sdk-go-v2/config"

	"github.com/vzwingma/NestorIA/composants/cloud/internal/iot"
	"github.com/vzwingma/NestorIA/composants/cloud/internal/portier"
)

func main() {
	log := slog.New(slog.NewJSONHandler(os.Stdout, nil))
	h := &portier.Handler{Log: log}
	// Sans réglage ni configuration AWS, le portier reste fermé.
	cfg, err := config.LoadDefaultConfig(context.Background())
	endpoint, hubID := os.Getenv("IOT_ENDPOINT"), os.Getenv("HUB_ID")
	if err != nil || endpoint == "" || hubID == "" {
		log.Error("hub non réglé : aucune association possible", "erreur", err)
	} else {
		h.Hub = &portier.Maison{Canal: iot.Nouveau(cfg, "https://"+endpoint, hubID), Log: log}
	}
	lambda.Start(h.Traiter)
}
