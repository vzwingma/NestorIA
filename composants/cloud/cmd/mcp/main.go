// Commande mcp : la fonction AWS Lambda qui laisse Muse lire la maison
// (E09 AD-13). Elle n'existe que si l'essai est activé (AD-18).
package main

import (
	"context"
	"log/slog"
	"os"

	"github.com/aws/aws-lambda-go/lambda"
	"github.com/aws/aws-sdk-go-v2/config"
	cognito "github.com/aws/aws-sdk-go-v2/service/cognitoidentityprovider"

	"github.com/vzwingma/NestorIA/composants/cloud/internal/annuaire"
	"github.com/vzwingma/NestorIA/composants/cloud/internal/api"
	"github.com/vzwingma/NestorIA/composants/cloud/internal/iot"
	"github.com/vzwingma/NestorIA/composants/cloud/internal/muse"
)

func main() {
	log := slog.New(slog.NewJSONHandler(os.Stdout, nil))
	cfg, err := config.LoadDefaultConfig(context.Background())
	if err != nil {
		log.Error("configuration AWS illisible", "erreur", err)
		os.Exit(1)
	}
	reglages := map[string]string{}
	for _, nom := range []string{"IOT_ENDPOINT", "HUB_ID", "GROUPE", "ANNUAIRE_ID", "EMETTEUR", "DROIT"} {
		if reglages[nom] = os.Getenv(nom); reglages[nom] == "" {
			log.Error("réglage attendu", "nom", nom)
			os.Exit(1)
		}
	}
	p := &muse.Porte{
		Hub: &api.Handler{
			Canal: iot.Nouveau(cfg, "https://"+reglages["IOT_ENDPOINT"], reglages["HUB_ID"]),
			Log:   log,
		},
		Comptes: &annuaire.Groupe{
			Client: cognito.NewFromConfig(cfg), AnnuaireID: reglages["ANNUAIRE_ID"], Nom: reglages["GROUPE"],
		},
		Log: log, Emetteur: reglages["EMETTEUR"], Droit: reglages["DROIT"],
	}
	lambda.Start(p.Traiter)
}
