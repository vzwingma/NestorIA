# ADR-0007 : connexion native à la box Tydom, chiffrement ancien isolé dans un relais

- Statut : Proposé. Connexion directe validée par VinZ & Caro le 22/12/2026 ; isolation du chiffrement ajoutée à leur demande le même jour, à valider
- Date : 2026-12-22
- Complète : [ADR-0001](0001-langage-go.md)

## Contexte

L'epic E02 remplace le bridge Node.js par un module Go du hub. La box Tydom ne parle qu'en HTTPS et WebSocket, avec un chiffrement ancien : pas de renégociation sécurisée, certificat auto-signé dont la clé fait moins de 1024 bits ([ADR 006 du dépôt domotique](https://github.com/vzwingma/domotique/blob/master/docs/adr/006-tydom-node26-arm64-tls-legacy.md), constaté sur la vraie box). Node a dû être affaibli pour s'y connecter.

Go refuse aussi ces clés depuis la version 1.24. Son seul réglage pour les accepter, `rsa1024min=0`, vaut pour tout le programme : Go n'offre rien par connexion. Posé sur le hub, il affaiblirait aussi ses liaisons vers la Freebox, le NAS et AWS. VinZ & Caro demandent la plus petite surface possible.

## Décision

Le hub garde les réglages TLS par défaut de Go. Le chiffrement ancien est enfermé dans un second petit programme, le **relais** `nestor-ia-tydom-tls`, seul à porter `rsa1024min=0`.

- Il est dans la même image. Le hub le lance pour ouvrir une connexion, et il s'arrête avec elle.
- Il ne fait que trois choses : joindre la box, vérifier l'empreinte SHA-256 de son certificat, transmettre les octets.
- Le hub lui parle par un canal privé, sans port réseau. Il ne lui confie ni mot de passe, ni clé, ni variable d'environnement.
- L'authentification, le WebSocket et la lecture des messages restent dans le hub.
- Une seule version TLS et une seule suite sont admises, relevées sur la vraie box au début du build.

Essai du 22/12/2026, Go 1.27.5, fausse box locale avec une clé de 512 bits :

| Vérification | Résultat |
| --- | --- |
| Hub en connexion directe | Refus : « 512-bit keys are insecure » |
| Hub par le relais | Authentification Digest, WebSocket et commande de volet simulée réussis |
| Autre certificat que celui enregistré | Refusé par le relais, aucune donnée transmise |
| Environnement du relais | Vide |
| Coût | 4,4 Mo de plus dans l'image arm64 ; 6 Mo de mémoire au plus et moins de 10 ms à l'ouverture, mesurés sur PC (amd64) |

La vraie box n'a pas encore été essayée.

## Alternatives

- **Réglage posé sur tout le hub** (première version de cet ADR) : plus simple, mais chaque autre connexion devrait se protéger elle-même, et un oubli passerait inaperçu.
- **Relais dans un conteneur séparé** : isole aussi les fichiers, mais demande un port entre conteneurs, donc une authentification de plus.
- **Bibliothèque TLS modifiée**, avec un réglage par connexion : aucun processus de plus, mais du code de sécurité à maintenir nous-mêmes.
- **Garder le bridge Node.js** : chiffrement affaibli sans vérification du certificat. **Repli** si l'essai sur la vraie box échoue.
- **Cloud Delta Dore** (`mediation.tydom.com`) : contraire au « local d'abord » (INV-1).

## Conséquences

- La faiblesse de la box demeure : une personne déjà sur le réseau de la maison, capable de casser sa clé, pourrait se faire passer pour elle. Elle pourrait mentir sur la position des volets et capter une empreinte du mot de passe, pas le mot de passe en clair. Un mot de passe de box long et unique limite ce risque.
- Les autres clients TLS du hub (AWS, NAS, Freebox) n'ont aucune règle à ajouter.
- Le relais tourne avec le même utilisateur que le hub et pourrait donc lire ses fichiers. Il n'interprète aucun message de la box au-delà du chiffrement, assuré par la bibliothèque standard de Go.
- SonarQube signalera la vérification de certificat remplacée (relais) et l'usage de MD5, imposé par la box (hub). À accepter un par un, avec un lien vers cet ADR.
- Si une version future de Go retire `rsa1024min`, la mise à jour bloquera au test de la fausse box, qui utilise une clé de 512 bits.
- Une box qui change de certificat demandera de relancer `tydom autoriser`.
