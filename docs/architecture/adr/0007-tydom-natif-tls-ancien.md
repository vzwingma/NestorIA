# ADR-0007 : connexion native à la box Tydom, chiffrement ancien limité à la box

- Statut : Proposé (à valider par VinZ & Caro avec la conception de la story 2.1)
- Date : 2026-12-22
- Complète : [ADR-0001](0001-langage-go.md)

## Contexte

L'epic E02 remplace le bridge Node.js par un module Go du hub. La box Tydom ne parle qu'en HTTPS et WebSocket, avec un chiffrement ancien : pas de renégociation sécurisée, certificat auto-signé dont la clé fait moins de 1024 bits ([ADR 006 du dépôt domotique](https://github.com/vzwingma/domotique/blob/master/docs/adr/006-tydom-node26-arm64-tls-legacy.md), constaté sur la vraie box). Node a dû être affaibli pour s'y connecter.

Go refuse aussi ces clés depuis la version 1.24. Essai du 22/12/2026 avec Go 1.27.5, contre un serveur local dont le certificat a une clé de 512 bits :

| Réglage | Résultat |
| --- | --- |
| Go par défaut | Refus : « 512-bit keys are insecure » |
| `rsa1024min=0` | Connexion établie, en TLS 1.1 et 1.2 |
| `rsa1024min=0`, empreinte du certificat vérifiée | Connexion, authentification Digest, WebSocket et commande de volet simulée réussies ; un autre certificat est refusé |

L'absence de renégociation sécurisée n'est pas une erreur pour un client Go (lu dans `crypto/tls`, 1.27.5). La vraie box n'a pas encore été essayée depuis Go.

## Décision

Le hub se connecte lui-même à la box, avec le réglage Go `rsa1024min=0` déclaré dans `cmd/nestor-ia-hub`.

- Ce réglage vaut pour tout le programme : Go n'offre pas de réglage par connexion. Chaque autre client TLS du hub refuse donc lui-même un certificat dont la clé RSA fait moins de 1024 bits.
- Le client Tydom n'accepte que le certificat enregistré à la mise en service, reconnu par son empreinte SHA-256. Node ne vérifiait rien.
- Les versions TLS et les suites de chiffrement admises sont limitées à celles que la vraie box négocie, relevées au début du build.

## Alternatives

- **Garder le bridge Node.js** et l'appeler depuis le hub : fonctionne aujourd'hui, mais garde un conteneur sur le NAS, un chiffrement affaibli sans vérification et l'obsolescence de Node. **Repli** si l'essai sur la vraie box échoue.
- **Programme Go séparé** pour Tydom, seul à porter le réglage : isole mieux, mais ajoute un conteneur sur un Pi 3 à 1 Go pour un gain faible.
- **Cloud Delta Dore** (`mediation.tydom.com`) : contraire au « local d'abord » (INV-1).

## Conséquences

- Un équipement du réseau local capable de casser une clé aussi courte pourrait se faire passer pour la box. Le risque existe déjà avec le bridge ; il reste limité au réseau de la maison.
- SonarQube signalera la vérification de certificat remplacée et l'usage de MD5, imposé par la box (authentification Digest). Ces signalements sont à accepter un par un, avec un lien vers cet ADR.
- Si une version future de Go retire `rsa1024min`, la mise à jour bloquera au test de la fausse box, qui utilise une clé de 512 bits.
- Une mise à jour de la box qui change son certificat demandera de relancer `tydom autoriser`.
