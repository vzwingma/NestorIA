// Package annuaire tient le groupe des comptes admis dans Cognito : l'API
// distante y admet un compte que le hub vient d'associer (E05 AD-55), et la
// porte de Muse vérifie qu'un compte y est (E09 AD-14).
package annuaire

import (
	"context"

	"github.com/aws/aws-sdk-go-v2/aws"
	cognito "github.com/aws/aws-sdk-go-v2/service/cognitoidentityprovider"
)

type client interface {
	AdminAddUserToGroup(context.Context, *cognito.AdminAddUserToGroupInput, ...func(*cognito.Options)) (*cognito.AdminAddUserToGroupOutput, error)
	AdminListGroupsForUser(context.Context, *cognito.AdminListGroupsForUserInput, ...func(*cognito.Options)) (*cognito.AdminListGroupsForUserOutput, error)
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

// Membre dit si le compte est dans le groupe.
func (g *Groupe) Membre(ctx context.Context, utilisateur string) (bool, error) {
	pages := cognito.NewAdminListGroupsForUserPaginator(g.Client, &cognito.AdminListGroupsForUserInput{
		UserPoolId: aws.String(g.AnnuaireID), Username: aws.String(utilisateur),
	})
	for pages.HasMorePages() {
		page, err := pages.NextPage(ctx)
		if err != nil {
			return false, err
		}
		for _, groupe := range page.Groups {
			if aws.ToString(groupe.GroupName) == g.Nom {
				return true, nil
			}
		}
	}
	return false, nil
}
