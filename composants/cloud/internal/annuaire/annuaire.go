// Package annuaire fait la seule écriture de l'API distante dans Cognito :
// admettre au groupe un compte que le hub vient d'associer (E05 AD-55).
package annuaire

import (
	"context"

	"github.com/aws/aws-sdk-go-v2/aws"
	cognito "github.com/aws/aws-sdk-go-v2/service/cognitoidentityprovider"
)

type client interface {
	AdminAddUserToGroup(context.Context, *cognito.AdminAddUserToGroupInput, ...func(*cognito.Options)) (*cognito.AdminAddUserToGroupOutput, error)
}

// Groupe des comptes admis dans un annuaire.
type Groupe struct {
	Client          client
	AnnuaireID, Nom string
}

// Admettre ajoute le compte au groupe.
func (g *Groupe) Admettre(ctx context.Context, utilisateur string) error {
	_, err := g.Client.AdminAddUserToGroup(ctx, &cognito.AdminAddUserToGroupInput{
		UserPoolId: aws.String(g.AnnuaireID), GroupName: aws.String(g.Nom), Username: aws.String(utilisateur),
	})
	return err
}
