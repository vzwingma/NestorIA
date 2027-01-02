// Package iot parle à AWS IoT Core : abonnement à la réponse par MQTT sur
// WebSocket, puis message direct au hub (E05 AD-1, AD-2).
package iot

import (
	"context"
	"crypto/sha256"
	"encoding/hex"
	"errors"
	"fmt"
	"net/http"
	"net/url"
	"strings"
	"time"

	"github.com/aws/aws-sdk-go-v2/aws"
	v4 "github.com/aws/aws-sdk-go-v2/aws/signer/v4"
	awshttp "github.com/aws/aws-sdk-go-v2/aws/transport/http"
	"github.com/aws/aws-sdk-go-v2/service/iotdataplane"
	mqtt "github.com/eclipse/paho.mqtt.golang"

	"github.com/vzwingma/NestorIA/composants/cloud/internal/api"
	"github.com/vzwingma/NestorIA/composants/cloud/internal/messages"
)

// Canal vers le hub par IoT Core.
type Canal struct {
	// Endpoint du plan de données, « https://….iot.<région>.amazonaws.com ».
	Endpoint string
	Region   string
	HubID    string
	Identite aws.CredentialsProvider
	Envoi    *iotdataplane.Client
	// Sujet où partent les demandes : celui des commandes, sauf pour Muse.
	Sujet string
}

// Nouveau prépare le canal. Le message direct n'est jamais retenté : une
// commande ne doit pas partir deux fois.
func Nouveau(cfg aws.Config, endpoint, hubID string) *Canal {
	return &Canal{
		Endpoint: endpoint, Region: cfg.Region, HubID: hubID, Identite: cfg.Credentials,
		Sujet: messages.SujetCommandes(hubID),
		Envoi: iotdataplane.NewFromConfig(cfg, func(o *iotdataplane.Options) {
			o.BaseEndpoint = aws.String(endpoint)
			o.Retryer = aws.NopRetryer{}
		}),
	}
}

// Commander s'abonne à la seule réponse attendue, envoie la commande et attend.
func (c *Canal) Commander(ctx context.Context, commandeID string, commande []byte) ([]byte, error) {
	client, reponse, err := c.abonner(ctx, commandeID)
	if err != nil {
		return nil, fmt.Errorf("%w : %w", api.ErrNonEnvoyee, err)
	}
	defer client.Disconnect(50)
	_, err = c.Envoi.SendDirectMessage(ctx, &iotdataplane.SendDirectMessageInput{
		ClientId: aws.String(c.HubID), Topic: aws.String(c.Sujet),
		Payload: commande, Confirmation: false,
	})
	if err != nil {
		var e *awshttp.ResponseError
		if errors.As(err, &e) && e.HTTPStatusCode() == http.StatusNotFound {
			return nil, api.ErrHubAbsent
		}
		return nil, fmt.Errorf("%w : envoi : %w", api.ErrSansReponse, err)
	}
	select {
	case r := <-reponse:
		return r, nil
	case <-ctx.Done():
		return nil, api.ErrSansReponse
	}
}

func (c *Canal) abonner(ctx context.Context, commandeID string) (mqtt.Client, <-chan []byte, error) {
	adresse, err := c.adresse(ctx)
	if err != nil {
		return nil, nil, fmt.Errorf("signature : %w", err)
	}
	reponse := make(chan []byte, 1)
	client := mqtt.NewClient(mqtt.NewClientOptions().
		AddBroker(adresse).SetProtocolVersion(4).
		SetClientID("nestor-ia-api-" + commandeID).
		SetAutoReconnect(false).SetConnectRetry(false).SetCleanSession(true).
		SetConnectTimeout(reste(ctx)).SetOrderMatters(false))
	if err := attendre(ctx, client.Connect()); err != nil {
		return nil, nil, fmt.Errorf("connexion : %w", err)
	}
	sujet := messages.SujetReponse(c.HubID, commandeID)
	abonnement := client.Subscribe(sujet, 0, func(_ mqtt.Client, m mqtt.Message) {
		select {
		case reponse <- m.Payload():
		default:
		}
	})
	err = attendre(ctx, abonnement)
	// Un abonnement refusé par les droits AWS se lit dans le code de retour.
	if s, ok := abonnement.(*mqtt.SubscribeToken); err == nil && ok && s.Result()[sujet] == 0x80 {
		err = errors.New("refusé par les droits AWS")
	}
	if err != nil {
		client.Disconnect(0)
		return nil, nil, fmt.Errorf("abonnement : %w", err)
	}
	return client, reponse, nil
}

// adresse signe l'ouverture du WebSocket avec le rôle de la fonction. Le jeton
// de session s'ajoute après la signature, comme l'exige IoT Core.
func (c *Canal) adresse(ctx context.Context) (string, error) {
	identite, err := c.Identite.Retrieve(ctx)
	if err != nil {
		return "", err
	}
	jeton := identite.SessionToken
	identite.SessionToken = ""
	req, err := http.NewRequest(http.MethodGet, strings.TrimSuffix(c.Endpoint, "/")+"/mqtt", nil)
	if err != nil {
		return "", err
	}
	vide := sha256.Sum256(nil)
	signee, _, err := v4.NewSigner().PresignHTTP(ctx, identite, req, hex.EncodeToString(vide[:]),
		"iotdevicegateway", c.Region, time.Now())
	if err != nil {
		return "", err
	}
	u, err := url.Parse(signee)
	if err != nil {
		return "", err
	}
	u.Scheme = map[string]string{"https": "wss", "http": "ws"}[u.Scheme]
	if jeton != "" {
		u.RawQuery += "&X-Amz-Security-Token=" + url.QueryEscape(jeton)
	}
	return u.String(), nil
}

func attendre(ctx context.Context, t mqtt.Token) error {
	select {
	case <-t.Done():
		return t.Error()
	case <-ctx.Done():
		return ctx.Err()
	}
}

func reste(ctx context.Context) time.Duration {
	if fin, ok := ctx.Deadline(); ok {
		return time.Until(fin)
	}
	return api.Attente
}
