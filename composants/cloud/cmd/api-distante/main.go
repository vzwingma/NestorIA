// Commande api-distante : la fonction AWS Lambda de l'API distante (E05).
package main

import (
	"context"
	"log/slog"
	"os"

	"github.com/aws/aws-lambda-go/lambda"
	"github.com/aws/aws-sdk-go-v2/config"

	"github.com/vzwingma/NestorIA/composants/cloud/internal/api"
	"github.com/vzwingma/NestorIA/composants/cloud/internal/iot"
)

func main() {
	log := slog.New(slog.NewJSONHandler(os.Stdout, nil))
	cfg, err := config.LoadDefaultConfig(context.Background())
	if err != nil {
		log.Error("configuration AWS illisible", "erreur", err)
		os.Exit(1)
	}
	endpoint, hubID, groupe := os.Getenv("IOT_ENDPOINT"), os.Getenv("HUB_ID"), os.Getenv("GROUPE")
	if endpoint == "" || hubID == "" || groupe == "" {
		log.Error("IOT_ENDPOINT, HUB_ID et GROUPE sont attendus")
		os.Exit(1)
	}
	h := &api.Handler{Canal: iot.Nouveau(cfg, "https://"+endpoint, hubID), Groupe: groupe, Log: log}
	lambda.Start(h.Traiter)
}
