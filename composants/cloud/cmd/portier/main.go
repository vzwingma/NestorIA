// Commande portier : la fonction AWS Lambda qui refuse les comptes non
// déclarés de l'annuaire (E05 AD-14).
package main

import (
	"log/slog"
	"os"

	"github.com/aws/aws-lambda-go/lambda"

	"github.com/vzwingma/NestorIA/composants/cloud/internal/portier"
)

func main() {
	h := &portier.Handler{Log: slog.New(slog.NewJSONHandler(os.Stdout, nil))}
	lambda.Start(h.Traiter)
}
