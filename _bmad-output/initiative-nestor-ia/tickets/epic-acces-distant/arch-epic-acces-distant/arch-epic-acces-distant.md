---
title: "Conception technique de l'epic E05 : accès distant (stories 1 à 6)"
template: arch-epic
status: final
created: "2026-12-22"
updated: "2026-12-25"
sources:
  - _bmad-output/initiative-nestor-ia/tickets/epic-acces-distant/epic-acces-distant.md
  - _bmad-output/initiative-nestor-ia/tickets/epic-acces-distant/tickets/story-commander-une-lumiere-a-distance.md
  - _bmad-output/initiative-nestor-ia/tickets/epic-socle-du-hub/arch-epic-socle-du-hub/arch-epic-socle-du-hub.md
  - _bmad-output/initiative-nestor-ia/prd-nestor-ia/prd-nestor-ia.md
  - docs/architecture/architecture.md
  - docs/architecture/adr/0004-hub-local-et-plan-de-controle-aws.md
  - docs/architecture/adr/0005-jetons-identite-emis-par-le-hub.md
  - docs/hub/api.md
  - docs/hub/modele-donnees.md
  - docs/exploitation/deploiement.md
  - composants/hub/internal/api/api.go
  - composants/hub/internal/api/groupes.go
  - composants/hub/cmd/nestor-ia-hub/main.go
  - https://docs.aws.amazon.com/iot/latest/developerguide/direct-messaging.html
  - https://aws.amazon.com/blogs/iot/mechanisms-for-iot-commands-control-and-configuration/
  - https://aws.amazon.com/iot-core/pricing/
  - https://aws.amazon.com/cognito/pricing/
---

# Conception technique de l'epic E05 : accès distant

> **Story 1 : conception validée par VinZ & Caro le 22/12/2026, en service.** Story 2 (compte Google) : [conception validée le 23/12/2026](#story-2--se-connecter-avec-son-compte-google). **Story 3 (toute la maison) : [conception validée le 24/12/2026](#story-3--consulter-et-piloter-toute-la-maison-à-distance).** **Story 4 (appairage) : [conception validée le 25/12/2026](#story-4--appairer-un-téléphone-au-hub-en-local-et-en-https).** **Story 5 (révoquer un téléphone) : [conception validée le 25/12/2026](#story-5--révoquer-un-téléphone-perdu-même-à-distance).** **Story 6 (historique) : [conception validée le 25/12/2026](#story-6--conserver-lhistorique-des-mesures).**

## Table of Contents

- [Context and inherited spine](#context-and-inherited-spine) : epic, story, règles reprises
- [Codebase grounding](#codebase-grounding) : ce que le hub a déjà, ce qui manque
- [Vue d'ensemble](#vue-densemble) : les composants de la story 1
- [Story seam contracts](#story-seam-contracts) : API distante, messages entre AWS et le hub, refus
- [Data schema and migrations](#data-schema-and-migrations) : journal, mesure, alerte, fichier
- [Component and state flows](#component-and-state-flows) : commande, hub absent, réponse perdue
- [Invariants and decisions](#invariants-and-decisions) : AD-1 à AD-11
- [Coût](#coût) : prix relevés à Paris
- [Déploiement](#déploiement) : dossiers, étapes humaines, retour arrière
- [Tests et recette](#tests-et-recette)
- [Stack](#stack)
- [Vérification de conception](#vérification-de-conception) : modules et diagrammes à venir
- [Story 2 : se connecter avec son compte Google](#story-2--se-connecter-avec-son-compte-google) : AD-12 à AD-18, étapes humaines, choix
- [Story 3 : consulter et piloter toute la maison à distance](#story-3--consulter-et-piloter-toute-la-maison-à-distance) : AD-19 à AD-24, étapes de livraison
- [Story 4 : appairer un téléphone au hub](#story-4--appairer-un-téléphone-au-hub-en-local-et-en-https) : AD-50 à AD-57, codes, HTTPS, compte Google associé
- [Story 5 : révoquer un téléphone perdu, même à distance](#story-5--révoquer-un-téléphone-perdu-même-à-distance) : AD-60 à AD-67
- [Story 6 : conserver l'historique des mesures](#story-6--conserver-lhistorique-des-mesures) : AD-70 à AD-78, contrat de lecture, coût
- [Spine impact and deferred](#spine-impact-and-deferred) : documents touchés, suite de l'epic
- [Assumptions](#assumptions)
- [Open questions](#open-questions)

## Context and inherited spine

- Epic : [Les administrateurs pilotent la maison de l'extérieur](../epic-acces-distant.md) (E05, CAP-6). Story détaillée ici : [Commander une lumière à distance](../tickets/story-commander-une-lumiere-a-distance.md), exigences E05-REQ-01 à 19. Les stories 2 à 6 auront leur section avant leur build.
- OKR-3 à distance, au 95e centile : Passable < 2 s, Bien < 1 s. Coût AWS et IA de toute l'initiative : 5 € par mois au plus.
- Invariants : local d'abord (INV-1), aucun port entrant (INV-2), identité obligatoire (INV-3), journal complet (INV-6), déploiement industrialisé (INV-7).
- Pas d'`arch-spine` parent. Déjà décidé : IoT Core, connexion sortante, Cognito ([ADR-0004](../../../../../docs/architecture/adr/0004-hub-local-et-plan-de-controle-aws.md)) ; auteur transmis par le cloud, aucun jeton du hub vers AWS ([ADR-0005](../../../../../docs/architecture/adr/0005-jetons-identite-emis-par-le-hub.md)).
- Les décisions de ce document se numérotent à partir d'AD-1 et se citent « E05 AD-1 ». Celles du hub se citent « E01 AD-n ».

## Codebase grounding

| Constat dans le code (commit `7224336`) | Conséquence |
| --- | --- |
| Contrôles, journal et envoi d'une commande sont écrits dans le gestionnaire HTTP `api.commander`, et repris dans `api.commanderGroupe` | Une commande venue d'AWS n'est pas une requête HTTP locale : cette logique passe dans un paquet commun (AD-4) |
| Le journal prévoit déjà l'origine `distante` et le champ `commandeId` | Aucun champ à ajouter |
| `secrets` chiffre un fichier avec `NESTOR_IA_CHIFFREMENT_CLE` (E01 AD-26) | Réutilisé pour la clé privée de la liaison (AD-7) |
| Mesures et alertes ont une forme commune à plusieurs producteurs (E01 AD-39) | Une clé et un type d'alerte s'ajoutent (AD-11) |
| Le client MQTT Paho et le broker de test Mochi sont déjà des dépendances du hub | Aucune dépendance ajoutée au hub |
| `TestContratUnique` refuse un second fichier nommé `openapi.yaml` dans le dépôt | Le contrat distant s'appelle `contrat-distant.yaml` ; le test ne change pas |

## Vue d'ensemble

```mermaid
flowchart LR
  C[Bruno, puis l'application en E06]
  subgraph AWS["AWS, région Paris"]
    COG[Cognito<br/>comptes]
    GW[API Gateway<br/>vérifie le jeton, limite le débit]
    L[API distante<br/>fonction Lambda en Go]
    IOT[IoT Core]
  end
  subgraph Maison
    H[Hub<br/>paquet distant]
    Z[deCONZ, lumières]
  end
  C -->|1. se connecte| COG
  C -->|2. commande + jeton| GW --> L
  L -->|3. message direct| IOT
  H ==>|connexion sortante, toujours ouverte| IOT
  H --> Z
```

La flèche épaisse est la seule connexion entre la maison et AWS. Le hub l'ouvre ; la commande et sa réponse passent dedans. Il n'y a ni base de données, ni serveur permanent, ni nom de domaine.

## Story seam contracts

### API distante

Contrat complet : [contract.yaml](contract.yaml). Une seule route en story 1, avec le chemin et le corps de l'API locale : l'application changera seulement d'adresse.

```http
POST https://<api>.execute-api.eu-west-3.amazonaws.com/api/v1/equipements/{id}/commandes
Authorization: Bearer <jeton d'accès Cognito>
{ "capacite": "marche", "valeur": true }
```

```json
{ "commandeId": "01a29b10-…",
  "equipement": { "id": "01a28e1d-…", "disponibilite": "disponible",
                  "etat": { "marche": true, "niveau": 40 }, "misAJour": "2026-12-22T08:00:00Z" },
  "delaiMs": 412.5, "delaiHubMs": 18.2 }
```

`delaiMs` va de l'arrivée dans l'API distante à la réponse du hub ; `delaiHubMs` est la part de la maison. Ni `nom`, ni `alias`, ni `pieceId` : voir AD-5.

### Messages entre AWS et le hub

| Sujet MQTT | Sens | Contenu |
| --- | --- | --- |
| `nestor-ia/{hubId}/commandes` | AWS vers hub, message direct | Commande |
| `nestor-ia/{hubId}/reponses/{commandeId}` | Hub vers AWS | Réponse |

```json
{ "version": 1, "commandeId": "01a29b10-…",
  "emiseLe": "2026-12-22T08:00:00.120Z", "expireLe": "2026-12-22T08:00:04.120Z",
  "auteur": { "sujet": "<sub Cognito>", "role": "admin" }, "nature": "humain",
  "equipementId": "01a28e1d-…", "capacite": "marche", "valeur": true }
```

```json
{ "version": 1, "commandeId": "01a29b10-…", "resultat": "succes",
  "equipement": { "id": "01a28e1d-…", "disponibilite": "disponible", "etat": { "marche": true, "niveau": 40 }, "misAJour": "…" },
  "delaiHubMs": 18.2 }
```

En cas de refus ou d'échec, `resultat` vaut `refus` ou `echec`, avec `motif` et `detail`, sans `equipement`.

| Champ | Valeurs possibles |
| --- | --- |
| `version` | `1` ; toute valeur inconnue est refusée (`requete_invalide`). Une version 2 garderait la 1 acceptée le temps de la mise à jour (AD-9) |
| `auteur.role` | `admin` |
| `nature` | `humain` ; `ia` viendra avec E09 |
| `equipementId`, `capacite`, `valeur` | Comme l'API locale, contrôlés par le hub |
| `resultat` | `succes`, `refus`, `echec`, comme au journal |

### Refus et échecs

Les motifs du hub gardent leur statut HTTP local ([docs/hub/api.md](../../../../../docs/hub/api.md#erreurs)). S'y ajoutent :

| Statut | `motif` | Cas | La lumière a pu changer ? |
| --- | --- | --- | --- |
| 401 | — (corps d'API Gateway) | Jeton absent, expiré ou d'un autre type | Non |
| 403 | `role_insuffisant` | Compte hors du groupe `administrateurs` ; même motif que la story 3.1 (E03 AD-6) | Non |
| 403 | `hors_perimetre_distant` | Équipement non commandable à distance | Non |
| 429 | — (corps d'API Gateway) | Débit dépassé | Non |
| 503 | `hub_injoignable` | Hub non connecté à AWS | Non |
| 504 | `expiree` | Commande arrivée après son échéance | Non |
| 504 | `sans_reponse` | Commande partie, aucune réponse en 7 s | **Oui, état inconnu** |

## Data schema and migrations

| Objet | Changement |
| --- | --- |
| Journal | Aucun champ. Une commande distante porte `origine.canal: distante`, l'`auteur` transmis et son `commandeId`. Ce champ, réservé jusqu'ici aux groupes, relie la ligne du hub à celle d'AWS |
| Mesure technique `acces_distant` | `normale` : liaison ouverte ; `injoignable` : liaison fermée. Absente si l'accès distant n'est pas réglé |
| Alerte `acces_distant_coupe` | `cible` : `{ genre: mesure, id: acces_distant }` |
| `/donnees/distant.cle` | Clé privée de la liaison, chiffrée (AD-7), droits 0600 |
| `config/*.yaml` | Aucun changement |
| AWS | Seuls les comptes Cognito et 30 jours de logs sont conservés |

Retour arrière : une version antérieure du hub ignore ce fichier, cette mesure et cette alerte.

## Component and state flows

```mermaid
sequenceDiagram
  participant C as Client
  participant G as API Gateway
  participant L as API distante
  participant I as IoT Core
  participant H as Hub
  C->>G: POST commande + jeton
  G->>G: jeton et débit
  G->>L: commande, auteur
  L->>L: groupe administrateurs
  L->>I: s'abonne à reponses/{commandeId}
  L->>I: message direct vers le hub
  alt hub non connecté
    I-->>L: 404 immédiat
    L-->>C: 503 hub_injoignable, rien n'est gardé
  else hub connecté
    I->>H: commande
    H->>H: échéance, périmètre, journal prêt
    H->>H: commande l'équipement, attend l'accusé
    H->>I: réponse
    I-->>L: réponse
    L-->>C: 200, ou le refus du hub
  end
  Note over L,C: 7 s sans réponse : 504 sans_reponse
```

Liaison du hub : à la coupure, le hub se reconnecte après 1 s, puis 2 s, 4 s, jusqu'à 60 s. AWS coupe parfois une connexion pour sa maintenance ; c'est un cas normal, sans alerte.

## Invariants and decisions

### AD-1 — Message direct, jamais mis en attente
- **Binds:** E05-REQ-01, 07, 08, INV-2
- **Prevents:** une lumière qui s'allume à 3 h du matin parce que la box revient.
- **Rule:** L'API distante envoie la commande par `SendDirectMessage`, sans confirmation de réception (au plus une fois). Le hub se connecte sans session persistante.
- **Rule:** Personne ne renvoie une commande automatiquement.
- **Why:** AWS répond aussitôt 404 si le hub est absent, et ne garde pas le message.
- **Limite:** après une coupure brutale (prise débranchée), AWS croit le hub présent jusqu'à 45 s, avec un signe de vie toutes les 30 s. Pendant ce temps, la réponse est `sans_reponse` au lieu de `hub_injoignable`.

| Critère | **A. Message direct + réponse MQTT** | B. IoT Commands | C. Device Shadow |
| --- | --- | --- | --- |
| Hub absent | Refus immédiat | Connu à l'expiration du délai | Commande gardée |
| Commande exécutée en retard | Impossible | Évitable par réglage | Oui, par principe |
| Réponse à l'appelant | Reçue dans la même requête | À relire en boucle | À déduire de l'état |
| Suivi intégré par AWS | Non : journal du hub et logs | Oui | Partiel |
| Code à écrire | Moyen | Moyen | Faible |

B est le meilleur repli si l'attente de la réponse (AD-2) déçoit. Détail : [ADR-0009](../../../../../docs/architecture/adr/0009-canal-distant-iot-core.md).

### AD-2 — La fonction attend la réponse elle-même
- **Binds:** E05-REQ-02, 13, OKR-3
- **Prevents:** une base de données et une seconde requête du client pour un résultat qui arrive en moins d'une seconde.
- **Rule:** Avant l'envoi, la fonction ouvre une connexion MQTT par WebSocket, signée par son rôle AWS, et s'abonne à la seule réponse attendue. Elle ferme la connexion après la réponse ou après 7 s.
- **Rule:** Sans réponse, elle répond `sans_reponse` et n'affirme jamais que la commande a échoué.
- **Limite:** ouvrir cette connexion à chaque commande a un coût en délai, non mesuré. C'est, avec le démarrage à froid de la fonction, le principal risque sur OKR-3.

### AD-3 — Une commande vit 4 secondes
- **Binds:** E05-REQ-08
- **Prevents:** une commande retenue par un réseau lent, exécutée après que l'écran a affiché une erreur.
- **Rule:** L'API distante fixe `expireLe` à l'émission plus 4 s. Le hub refuse une commande dont l'échéance est passée, ou plus lointaine que 30 s.
- **Rule:** 4 s d'échéance et 2 s d'accusé de l'équipement tiennent dans les 7 s d'attente d'AD-2. Les trois valeurs changent ensemble.
- **Limite:** ces délais sont réglés pour les lumières. La box Tydom peut mettre 5 s à répondre (E02 AD-5) : ils seront revus avant d'ouvrir les volets à distance.
- **Limite:** si l'horloge du Pi avance de plus de 4 s, ou retarde de plus de 26 s, les commandes distantes sont refusées. L'alerte `horloge_non_synchronisee` existe déjà. Les commandes locales ne sont pas touchées.

### AD-4 — Un seul chemin de commande dans le hub
- **Binds:** E05-REQ-01, 10, INV-6, E01 AD-14
- **Prevents:** deux copies des contrôles, dont une oublie le journal.
- **Rule:** Un paquet `commandes` porte le contrôle de la demande, le contrôle du journal, l'envoi à `pilotage`, l'écriture au journal et le choix du motif. `api` et `distant` l'appellent ; aucun des deux n'appelle `pilotage` pour commander.
- **Rule:** `commandes` ignore HTTP et MQTT. `api` garde la traduction des motifs en statuts. Les réponses et le journal de l'API locale ne changent pas : les tests existants passent sans être modifiés.
- **Rule:** `commandes` rend un résultat « confirmée » ou « acceptée ». Une lumière est toujours confirmée. « Acceptée » servira aux volets, qui répondent 202 avant la fin du mouvement (E02 AD-5).
- **Rule:** Les commandes de groupe passent aussi dans ce paquet, pour ne pas laisser deux chemins. Elles restent refusées à distance jusqu'à la story 3.
- **Rule:** Une commande distante reçue va jusqu'au bout, même si la liaison tombe. À l'arrêt du hub, la liaison se ferme après la dernière commande et avant les passerelles (E01 AD-11).

### AD-5 — Le hub décide de ce qui est permis à distance
- **Binds:** E05-REQ-09, 12, INV-3, OQ-16
- **Prevents:** une erreur ou une intrusion côté AWS qui ouvrirait les volets.
- **Rule:** Le hub n'accepte à distance que `marche` et `niveau` des équipements `lumiere` et `lumiere_switch`. La liste est dans le code du hub ; l'élargir demande une story.
- **Rule:** Le canal ne transporte que des commandes d'équipement. Aucune autre route de l'API locale n'y passe, dont `PUT /api/v1/statuts/mode` de la story 3.1 : changer le mode de loin viendra au plus tôt avec la story 3.
- **Rule:** Le hub refuse aussi un `auteur.role` autre que `admin` (`role_insuffisant`).
- **Rule:** Le hub écrit lui-même l'origine `distante`. Il ne la lit jamais dans le message.
- **Rule:** Un message porte seulement les champs des tableaux ci-dessus : aucun nom, jeton, adresse MAC ou adresse IP.
- **Limite:** le hub ne vérifie pas lui-même l'identité Cognito ; il se fie aux droits AWS (ADR-0005). Qui contrôle le compte AWS peut donc allumer une lumière. D'où ce périmètre étroit, et l'interrupteur d'AD-8.

### AD-6 — Comptes Cognito, Google ensuite, même identité
- **Binds:** E05-REQ-05, 06, 20 à 22, ADR-0005
- **Prevents:** un compte Google quelconque admis, ou deux auteurs différents pour une même personne.
- **Rule:** L'inscription libre est désactivée. Story 1 : un compte administrateur, avec mot de passe et code temporaire d'une application d'authentification, obligatoire.
- **Rule:** L'accès dépend du groupe Cognito `administrateurs`, contrôlé par la fonction, jamais de la seule existence d'un compte.
- **Rule:** La route exige l'autorisation OAuth `nestor-ia/commander`, que seul un jeton d'accès porte. Le client public utilise le code d'autorisation avec PKCE ; aucun secret dans Bruno ni dans l'application. Jeton d'accès : 1 h.
- **Rule:** En story 2, chaque compte Google est rattaché à un compte Cognito existant avant sa première connexion (`AdminLinkProviderForUser`). Le `sujet` du journal reste le même.
- **Why:** offre Essentials, gratuite jusqu'à 10 000 utilisateurs actifs par mois, Google compris. Elle permet aussi les clés d'accès (passkeys) de l'architecture.
- **Limite:** avec Google, la double authentification est celle du compte Google : Cognito n'en demande pas d'autre.
- **Limite:** un compte désactivé garde un jeton utilisable 1 h au plus. La story 5 le supprime (AD-61).

### AD-7 — La clé privée naît et reste sur le hub
- **Binds:** E05-REQ-03, INV-2
- **Prevents:** une clé copiée dans GitHub, dans un courriel ou sur un PC.
- **Rule:** `nestor-ia-hub distant preparer` crée une clé P-256, l'écrit chiffrée dans `/donnees/distant.cle` et affiche une demande de certificat, qui n'est pas secrète. AWS signe cette demande.
- **Rule:** Le hub se connecte sur le port 8883 et vérifie AWS avec l'autorité racine Amazon embarquée dans le binaire, comme pour la Freebox (E01 AD-29).
- **Rule:** Le certificat permet seulement de se connecter sous le nom du hub, de recevoir `commandes` et de publier dans `reponses/`. La fonction peut seulement écrire au hub et lire `reponses/`.
- **Rule:** Clé perdue ou carte SD volée : le certificat est révoqué dans AWS et l'étape est refaite. La clé suit la règle de sauvegarde de la clé des jetons (E01 AD-38) : elle n'est pas sauvegardée.

### AD-8 — Accès distant facultatif, coupé en un geste
- **Binds:** E05-REQ-04, 11, INV-1
- **Prevents:** une maison muette à cause d'AWS.
- **Rule:** Sans `NESTOR_IA_DISTANT_URL`, le hub ne tente aucune connexion à AWS. Vider cette variable dans Portainer coupe l'accès distant.
- **Rule:** Le hub démarre sans attendre la liaison. Aucune erreur de la liaison n'arrête le hub. Seule une valeur présente mais illisible fait refuser le démarrage, comme les autres variables.

### AD-9 — AWS décrit dans le dépôt, déployé avec le hub
- **Binds:** E05-REQ-16, 17, INV-7
- **Prevents:** des réglages faits à la main que personne ne sait refaire, ou une clé AWS volée dans GitHub.
- **Rule:** `deploy/aws/` contient deux modèles : `amorce.yaml`, en CloudFormation (droits de la CI, à créer une fois à la main), et `distant.yaml`, en AWS SAM (tout le reste).
- **Rule:** Le workflow du hub, `hub.yml`, teste aussi `composants/cloud` à chaque PR. À chaque fusion sur `main`, tests réussis, il publie le hub puis déploie AWS. Chaque partie se déploie **seulement si elle a changé**, et l'une peut partir sans l'autre. Ni tag, ni approbation.
- **Rule:** « Changé » se juge sur une empreinte des sources de la fonction (`composants/cloud` et tout paquet partagé qu'elle utilise), de `distant.yaml` et de ses réglages. Elle est comparée à celle enregistrée dans la pile AWS au dernier déploiement réussi, pas au commit précédent : un déploiement raté est donc repris à la fusion suivante. Si l'empreinte est absente ou illisible, le workflow déploie. Le lancement manuel avec « forcer », qui existe déjà pour le hub, vaut aussi pour AWS.
- **Rule:** Si la publication du hub échoue, AWS n'est pas déployé. Portainer installe le hub quelques minutes après la CI : les deux ne changent pas à la même seconde. Un changement du format des messages se fait donc en deux fusions : le hub d'abord, AWS ensuite. Le hub accepte la version courante et la précédente des messages ; toute autre est refusée.
- **Limite:** la fusion vaut accord. Les mises à jour mineures fusionnées seules par Dependabot partent donc aussi sur AWS, comme pour le hub, après les mêmes tests.
- **Rule:** Le workflow obtient un accès temporaire par OIDC, réservé à ce dépôt et à l'environnement GitHub `aws`, qui n'accepte que la branche `main`. Une PR n'y a pas accès. Aucune clé AWS permanente dans GitHub.
- **Rule:** Les droits de la CI se limitent aux ressources `nestor-ia-*`.
- **Why:** un seul déclencheur évite un décalage entre le hub et AWS, ou un tag oublié. SAM est déjà utilisé dans `gestion-budget-serverless`. L'accès est temporaire, au lieu d'une clé AWS enregistrée dans GitHub, car ce dépôt commande la maison. SAM s'appuie sur CloudFormation, sans fichier d'état à gérer. Terraform impose de stocker cet état ; le CDK ajoute un langage ou une chaîne Node.

### AD-10 — Dépense bornée
- **Binds:** E05-REQ-14, 15, contre-mesure ≤ 5 € par mois
- **Prevents:** une facture surprise après un abus ou une boucle.
- **Rule:** L'API accepte 5 requêtes par seconde, avec des pointes de 10. La fonction a 10 s au plus par appel.
- **Rule:** Un budget AWS de 1 $ par mois prévient par courriel sur la dépense réelle et prévue. Son filtre est l'étiquette `projet: nestor-ia`.
- **Rule:** Ni pare-feu applicatif (WAF), ni nom de domaine, ni Secrets Manager en story 1 : ils ajoutent un prix fixe sans besoin aujourd'hui.
- **Limite:** le budget prévient, avec retard ; il ne coupe rien. Il ne voit que les services qui portent l'étiquette [ASSUMPTION : l'usage d'IoT Core peut y manquer, pour moins d'un centime].

### AD-11 — Liaison suivie comme une mesure
- **Binds:** E05-REQ-18, 19, E01 AD-28, E01 AD-39
- **Prevents:** découvrir la panne le jour où l'on est dehors.
- **Rule:** `distant` produit la mesure `acces_distant`. Elle suit la forme commune, sans champ propre.
- **Rule:** L'alerte `acces_distant_coupe` s'ouvre après 5 minutes de coupure, sauf si `internet_coupe` est ouverte. Elle se résout quand la liaison revient.
- **Limite:** jusqu'aux notifications (E06), l'alerte se lit seulement par l'API locale.

Vérification contre les seuils : aucun AD n'ouvre de port entrant (INV-2) ni ne met AWS sur le chemin d'une commande locale (INV-1). La part de la maison est connue, 18 ms au p95. La part d'AWS n'est pas mesurée : la cible Bien (< 1 s) est une hypothèse, à vérifier à la recette.

## Coût

Prix de la région Paris, hors taxes, lus dans les [tarifs publiés par AWS](https://pricing.us-east-1.amazonaws.com/offers/v1.0/aws/AWSIoT/current/eu-west-3/index.json) le 22/12/2026, pour 1 000 commandes par mois et sans compter d'offre gratuite, sauf Cognito :

| Poste | Prix unitaire | Par mois |
| --- | --- | --- |
| Hub connecté en permanence | 0,096 $ par million de minutes | 0,004 $ |
| Messages directs | 2,16 $ par million | 0,002 $ |
| Réponses (publiées et reçues) | 1,20 $ par million | 0,002 $ |
| API Gateway | 1,17 $ par million | 0,001 $ |
| Lambda, 256 Mo ARM, 1 s par commande | 0,0000133 $ par Go-seconde | 0,004 $ |
| Logs | 0,60 $ par Go | moins de 0,01 $ |
| Cognito, 2 comptes | gratuit jusqu'à 10 000 | 0 $ |
| Budget | gratuit | 0 $ |
| **Total** | | **environ 0,02 $** |

La limite de 5 € couvre AWS **et** l'IA de toute l'initiative. L'accès distant n'y pèse presque rien. Le point à surveiller est plus loin : Signal (3 à 4 $) et l'IA (1 à 2 $), estimés dans l'architecture, peuvent à eux deux atteindre ce plafond.

## Déploiement

| Emplacement | Contenu |
| --- | --- |
| `composants/cloud/` | Module Go de l'API distante, avec son `contrat-distant.yaml` |
| `composants/hub/internal/distant/`, `internal/commandes/` | Liaison AWS du hub ; chemin de commande commun |
| `deploy/aws/` | `amorce.yaml`, `distant.yaml` |
| `.github/workflows/hub.yml` | Tests de la partie AWS à chaque PR, déploiement à la fusion si elle a changé |

Les règles du projet disent aujourd'hui que le déploiement passe « uniquement » par Docker Hub et Portainer (`AGENTS.md`). Cela reste vrai pour le hub ; la règle sera complétée pour AWS au build.

| Variable Portainer | Valeur | Si elle manque |
| --- | --- | --- |
| `NESTOR_IA_DISTANT_URL` | Adresse IoT Core du compte, `ssl://….iot.eu-west-3.amazonaws.com:8883` | Accès distant inactif |
| `NESTOR_IA_DISTANT_CERTIFICAT` | Certificat du hub en base64 ; il n'est pas secret | Refus de démarrer si l'adresse est réglée |

`NESTOR_IA_CHIFFREMENT_CLE`, déjà prévue pour la Freebox, est nécessaire. Aucun nouveau conteneur ni port.

**Étapes humaines**, une fois, à écrire dans le wiki au build :

1. Sur le compte AWS : vérifier la double authentification du compte racine, puis créer la pile `amorce.yaml` dans la console.
2. Sur le Pi : `docker exec nestor-ia-hub /nestor-ia-hub distant preparer`, et copier la demande de certificat affichée.
3. Dans GitHub : créer l'environnement `aws`, limité à la branche `main` ; y mettre le rôle AWS, la demande de certificat et l'adresse de courriel des alertes.
4. Lancer le workflow Hub avec « forcer » : le premier déploiement AWS part. Avant l'étape 3, la CI saute AWS sans échouer.
5. Dans la console AWS : activer l'étiquette de coût `projet`, créer le compte administrateur, copier l'adresse et le certificat.
6. Dans Portainer : régler les deux variables, redéployer.

Retour arrière : vider `NESTOR_IA_DISTANT_URL` coupe tout de suite l'accès. Pour revenir à une version, annuler le changement par une PR : la fusion redéploie. Supprimer la pile `distant` retire toutes les ressources, comptes compris.

## Tests et recette

- **Sans internet, dans la CI :** `nestor-ia-sim aws` joue IoT Core avec le broker Mochi : TLS, certificat client, commandes, coupures. Une variable réservée aux tests remplace l'autorité racine Amazon par celle du faux AWS ; la pile du Pi ne la définit pas. La pile de bout en bout reste coupée d'internet.
- **API distante :** tests Go des contrôles et de chaque refus, avec le même faux AWS ; réponses vérifiées contre `contrat-distant.yaml`.
- **Bruno :** un dossier `distant/` avec un environnement `aws`, hors de la CI, car il vise le vrai compte. Playwright n'a rien à y vérifier avant l'application : exception à la règle « une route, un parcours », à valider ici.
- **Recette :** les cas de la [fiche](../tickets/story-commander-une-lumiere-a-distance.md#verification), dont 100 commandes depuis le réseau mobile. Première commande après une pause relevée à part : c'est l'usage réel d'une famille.

## Stack

| Nom | Version (proxy.golang.org, 22/12/2026) | Où |
| --- | --- | --- |
| `github.com/aws/aws-lambda-go` | v1.55.1 | `composants/cloud` |
| `github.com/aws/aws-sdk-go-v2/service/iotdataplane` | v1.44.2 | `composants/cloud` |
| `github.com/aws/aws-sdk-go-v2/config` | v1.34.2 | `composants/cloud` |
| `github.com/eclipse/paho.mqtt.golang` | v1.5.2 | hub (déjà présent) et cloud |

Go 1.27 comme le hub. Dependabot, `govulncheck` et Sonar s'étendent à `composants/cloud`.

## Vérification de conception

- Graphify : `validerDemande` et `journalPret` ne sont appelés que par `commander` et `commanderGroupe` ; `Diffuser` seulement par `commanderGroupe`. L'extraction d'AD-4 reste donc dans `api`.
- Archify, à modifier après validation : modules `commandes` et `distant`, plus l'acteur externe AWS IoT Core dans `architecture-hub`. Liens : `api` et `distant` vers `commandes` ; `commandes` vers `pilotage`, `journal` et `modele` ; `distant` vers `secrets` et `alertes`. Le lien de commande `api` vers `pilotage` est remplacé ; la lecture d'état le garde.
- `architecture-globale` : seul le détail du canal change. `erd-modele` : une valeur de mesure et une d'alerte.
- Contrôle d'écart non lancé : aucun code n'est modifié.

## Story 2 : se connecter avec son compte Google

> **Conception validée par VinZ & Caro le 23/12/2026.** Rien n'est construit. Décisions AD-12 à AD-18, [ADR-0013](../../../../../docs/architecture/adr/0013-connexion-google-comptes-rattaches.md). Fiche : [Se connecter avec son compte Google](../tickets/story-se-connecter-avec-son-compte-google.md), E05-REQ-20 à 22.

### Ce qui change, ce qui ne change pas

La connexion passe par Google au lieu du mot de passe. L'API distante, les messages et le hub ne changent pas : ils reçoivent le même jeton, avec le même `sujet`.

| Constat (commit `1076ad6`) | Conséquence |
| --- | --- |
| `AllowAdminCreateUserOnly` bloque l'inscription libre ; la première connexion par Google crée quand même un profil | Une fonction refuse les comptes Google inconnus (AD-14) |
| L'API distante lit `sub` et `cognito:groups` dans le jeton | Un compte rattaché garde les deux : aucun code à changer dans `api-distante` |
| La CI peut modifier et supprimer tous les annuaires Cognito de la région | Droits limités à l'annuaire de NestorIA (AD-17). La [PR 83](https://github.com/vzwingma/NestorIA/pull/83) fait de même pour API Gateway, pas pour Cognito |
| L'annuaire porte `DeletionPolicy: Delete` | Le perdre changerait les `sujet` du journal : il devient protégé (AD-17) |
| `jeton emettre --sujet` accepte n'importe quel texte | Les jetons locaux doivent porter le `sub` Cognito (AD-13) |

```mermaid
sequenceDiagram
  participant T as Téléphone ou Bruno
  participant C as Cognito
  participant G as Google
  participant P as Portier (fonction)
  T->>C: demande de connexion (PKCE)
  C->>G: choix du compte Google
  G-->>C: identifiant Google, adresse
  alt compte rattaché
    C-->>T: jeton : même sujet, groupe administrateurs
  else compte inconnu
    C->>P: création d'un profil ?
    P-->>C: refus
    C-->>T: retour avec une erreur, aucun jeton
  end
```

### AD-12 — Google passe par Cognito
- **Binds:** E05-REQ-20, INV-3
- **Prevents:** deux sortes de jetons à vérifier dans l'API, ou un secret Google dans l'application.
- **Rule:** Google est un fournisseur d'identité de l'annuaire Cognito. L'application, l'API distante et le hub ne voient que des jetons Cognito.
- **Rule:** NestorIA demande à Google l'identifiant et l'adresse de courriel, rien d'autre : ni nom, ni photo, ni agenda. Le futur accès au calendrier (E10) sera une autorisation séparée.
- **Rule:** `email` et `email_verified` sont recopiés à chaque connexion. Sans le second, l'adresse redevient « non vérifiée ».
- **Why:** ces autorisations de base n'exigent de Google ni validation de l'application, ni liste de testeurs, et n'expirent pas après 7 jours. En contrepartie, **Google ne filtre personne** : c'est à NestorIA de le faire (AD-14).

### AD-13 — Chaque compte Google est rattaché avant d'entrer
- **Binds:** E05-REQ-20, 22, INV-6, AD-6
- **Prevents:** une personne avec deux identités dans le journal, ou un accès donné sur la foi d'une adresse.
- **Rule:** Chaque administrateur a un compte Cognito dans le groupe `administrateurs`. Son compte Google y est rattaché par `AdminLinkProviderForUser`, avec l'identifiant Google (`sub`) et non l'adresse. Cognito l'impose pour Google.
- **Rule:** Le rattachement est une commande lancée par une personne dans CloudShell. La console AWS ne le propose pas. Ni la CI ni aucune fonction n'a ce droit.
- **Rule:** L'identifiant Google se lit dans le journal du portier, après un premier essai refusé.
- **Rule:** Un jeton local porte le même `sujet`, le `sub` Cognito. Les jetons de test émis avec un autre texte sont réémis. Les anciennes lignes du journal ne changent pas.
- **Suite:** en story 4, VinZ & Caro veulent associer le compte Google depuis l'écran d'appairage (E05-REQ-42). Cette règle sera alors revue ; elle suffit aux deux premiers comptes.
- **Limite:** l'adresse du compte Cognito devient celle du compte Google à la première connexion.

| Critère | **A. À la main, une fois** | B. Automatique, par liste d'adresses |
| --- | --- | --- |
| Effort par personne | Un essai refusé, puis une commande | Aucun |
| Premier essai | Refusé, attendu | Erreur connue de Cognito, un second essai passe |
| Droits d'une fonction sur les comptes | Aucun | Rattacher un compte à un administrateur |
| Intérêt | Deux personnes, une fois | Beaucoup de personnes |

### AD-14 — Un portier refuse tout compte inconnu
- **Binds:** E05-REQ-21, INV-3
- **Prevents:** un inconnu avec un profil et un jeton valide, arrêté seulement par le contrôle du groupe.
- **Rule:** Une fonction `portier`, appelée par Cognito avant toute création de profil (« pre sign-up »), accepte seulement `PreSignUp_AdminCreateUser`. Elle refuse tout le reste, y compris une origine inconnue.
- **Rule:** Le contrôle du groupe dans l'API distante reste. Ce sont deux barrières indépendantes.
- **Rule:** Un refus écrit une ligne : l'identifiant Google et l'adresse masquée (`vi…@gmail.com`), gardés 30 jours. Ni l'adresse entière, ni le nom.
- **Rule:** Le portier a son propre rôle, `nestor-ia-api-portier`, qui permet seulement d'écrire ses journaux. Il est écrit en Go dans `composants/cloud/cmd/portier`.
- **Limite:** le pass invité (E07) ne passe pas par là : il n'a pas de compte (ADR-0005). Un futur compte enfant devra être créé puis rattaché, dans un autre groupe.

### AD-15 — Google seul, sans mot de passe NestorIA
- **Binds:** E05-REQ-20, AD-6
- **Prevents:** une seconde porte d'entrée à protéger, ou un mot de passe oublié.
- **Rule:** Une fois Google réglé, le client Cognito n'accepte plus que Google. Le mot de passe de la story 1 ne sert plus. Le compte reste, avec son `sujet`.
- **Rule:** Tant que Google n'est pas réglé (AD-16), le mot de passe et le code temporaire de la story 1 marchent comme aujourd'hui.
- **Rule:** Le second compte est créé sans invitation : son mot de passe provisoire n'est communiqué à personne.
- **Rule:** La double authentification dépend du compte Google : les deux comptes doivent avoir la validation en deux étapes.
- **Limite:** si Google est en panne ou bloque les deux comptes, l'accès à distance est perdu. Dépannage : retirer Google (retour arrière plus bas) rend la connexion par mot de passe au premier compte.
- **Accès local :** il n'utilise pas Google. Le hub vérifie ses propres jetons, sans internet (ADR-0005). En story 4, la connexion Google pourra servir une fois à appairer un téléphone ; un code affiché à la maison le permettra aussi, sans elle.
- **Choix :** VinZ & Caro, 23/12/2026. Écarté : garder un mot de passe de secours sur le premier compte.

### AD-16 — Le secret Google reste dans GitHub et Cognito
- **Binds:** E05-REQ-16, AD-9, AD-10
- **Prevents:** un secret dans le dépôt, ou un coffre payant pour une seule valeur.
- **Rule:** L'identifiant Google est la variable `NESTOR_IA_GOOGLE_CLIENT`, et le secret `NESTOR_IA_GOOGLE_SECRET`, dans l'environnement GitHub `aws`. Le modèle les reçoit en paramètres, le secret en `NoEcho`.
- **Rule:** Ces deux valeurs entrent dans l'empreinte d'AD-9 : les changer suffit à redéployer.
- **Rule:** Si l'une manque, la pile se déploie sans Google. La fusion ne dépend donc pas des étapes humaines.
- **Why:** Secrets Manager coûterait 0,40 $ par mois, vingt fois tout l'accès distant. Le paramètre chiffré de Systems Manager n'est pas accepté par CloudFormation pour cette ressource.

### AD-17 — La CI ne touche qu'à l'annuaire de NestorIA
- **Binds:** E05-REQ-16, 17, 22, AD-9
- **Prevents:** un déploiement qui modifie les comptes d'un autre projet du même compte AWS, ou qui efface les vôtres.
- **Rule:** Quatre droits s'ajoutent à la CI : créer, lire, modifier et supprimer un fournisseur d'identité.
- **Rule:** Tous ses droits sur les annuaires Cognito, anciens et nouveaux, exigent l'étiquette `projet: nestor-ia` sur l'annuaire (`aws:ResourceTag`). La création d'un annuaire exige la même étiquette dans la demande.
- **Rule:** L'annuaire passe en `DeletionProtection: ACTIVE` et `DeletionPolicy: Retain`. Supprimer la pile ne supprime plus les comptes.
- **Limite:** la CI ne peut pas étiqueter un annuaire qui ne l'est pas déjà. Recréer l'annuaire de zéro demandera donc une modification à la main de la pile d'amorçage.

### AD-18 — Contrat de connexion pour l'application (E06)
- **Binds:** E05-REQ-20, 21, epic-application-v1
- **Prevents:** une application qui réinvente la connexion ou affiche une page Google interdite.
- **Rule:** L'application ouvre `/oauth2/authorize` dans le navigateur du téléphone, jamais dans une vue web intégrée, que Google refuse. Paramètres : `response_type=code`, PKCE `S256`, `state`, `scope=openid email nestor-ia/commander` (« email » depuis le 25/12 : Réglages montre le compte connecté), et `identity_provider=Google` pour aller droit à Google.
- **Rule:** Retour sans jeton : l'adresse de retour reçoit `error` et `error_description`. L'application affiche « Ce compte Google n'a pas accès à NestorIA », sans recopier la description.
- **Rule:** Les adresses de retour deviennent une liste dans le modèle. E06 y ajoute les siennes. Un seul client public, sans secret.
- **Rule:** Jeton d'accès 1 h, jeton de renouvellement 30 jours, comme en story 1. Ensuite, un nouveau passage par Google suffit.
- **Limite:** un compte Google fermé ou volé garde sa session NestorIA jusqu'à 30 jours. D'ici la story 5, désactiver le compte Cognito empêche tout renouvellement ; le dernier jeton d'accès vit 1 h au plus.

### Étapes humaines

À écrire dans le wiki au build, une fois :

1. **Google** ([console](https://console.cloud.google.com/)) : créer un projet `nestor-ia`, puis dans « Google Auth Platform » une application externe et un client « Application Web ». Adresse de retour : `<page de connexion>/oauth2/idpresponse`. Google ne montre le secret qu'une fois.
2. **AWS** : mettre à jour la pile `nestor-ia-amorce` avec le nouveau modèle, après celui de la PR 83.
3. **GitHub** : ajouter la variable et le secret d'AD-16 dans l'environnement `aws`, puis lancer le workflow Hub avec « forcer ».
4. **AWS** : créer le second compte dans l'annuaire, sans invitation, et l'ajouter au groupe `administrateurs`.
5. **Chacun** : essayer Google une fois (refus attendu). Une personne lit l'identifiant dans le journal du portier et lance la commande de rattachement dans CloudShell.
6. **Sur le Pi** : réémettre les jetons locaux avec le `sub` Cognito de chacun.

Retour arrière : vider la variable `NESTOR_IA_GOOGLE_CLIENT` et relancer le workflow retire Google. La connexion par mot de passe revient pour le premier compte. Pour retirer une personne : `admin-disable-user`.

### Tests, coût et vérification

- **Tests Go :** chaque origine du portier, dont une inconnue ; adresse masquée ; rien d'autre dans les journaux. `cfn-lint` vérifie le modèle avec et sans Google.
- **Recette, sur le vrai compte :** les cas de la fiche. La connexion Google ne peut pas tourner dans la CI, qui est sans internet : même exception que la story 1 pour Playwright.
- **Coût :** 0 $ de plus. Deux utilisateurs, sous la limite gratuite de 10 000 ; quelques appels du portier.
- **Diagrammes, au build :** Google devient un acteur externe d'`architecture-globale`. `architecture-hub` et `erd-modele` ne changent pas.
- **Documents, au build :** `docs/hub/api.md`, `docs/exploitation/deploiement.md`, l'index des ADR et le wiki.
- **Supervision :** l'état de la connexion aux comptes reste en story 3 (E05-REQ-39, 40).

### À vérifier au début du build

- Un compte rattaché avant sa première connexion ne déclenche pas le portier. AWS documente la recherche du profil rattaché avant la création, sans le dire du portier.
- Google accepte la demande sans l'autorisation `profile`. La documentation d'AWS montre toujours les trois ensemble ; à défaut, `profile` est demandé, mais le nom n'est pas recopié.
- Un compte Cognito jamais utilisé peut être rattaché.
- `aws:ResourceTag` suffit à la CI pour chaque action de CloudFormation sur l'annuaire.

### Questions tranchées

Par VinZ & Caro, le 23/12/2026.

| Question | Retenu |
| --- | --- |
| Garder un mot de passe de secours, ou Google seul ? | Google seul (AD-15) |
| Rattacher les comptes à la main ou automatiquement ? | À la main : deux commandes, une fois (AD-13) |

Sources lues le 23/12/2026 : [Google dans Cognito](https://docs.aws.amazon.com/cognito/latest/developerguide/cognito-user-pools-social-idp-google.html), [rattachement](https://docs.aws.amazon.com/cognito/latest/developerguide/cognito-user-pools-identity-federation-consolidate-users.html), [`AdminLinkProviderForUser`](https://docs.aws.amazon.com/cognito-user-identity-pools/latest/APIReference/API_AdminLinkProviderForUser.html), [« pre sign-up »](https://docs.aws.amazon.com/cognito/latest/developerguide/user-pool-lambda-pre-sign-up.html), [droits Cognito](https://docs.aws.amazon.com/service-authorization/latest/reference/list_cognito-idp.html), [public d'une application Google](https://support.google.com/cloud/answer/15549945?hl=en), [erreur du rattachement automatique](https://repost.aws/questions/QUgWVkIodQS1W3Yj8MYjInbA/cognito-auth-flow-fails-with-already-found-an-entry-for-username-username).

## Story 3 : consulter et piloter toute la maison à distance

> **Conception validée par VinZ & Caro le 24/12/2026**, mise à jour du hub pendant l'absence comprise. Décisions AD-19 à AD-24, [ADR-0015](../../../../../docs/architecture/adr/0015-api-locale-relayee-a-distance.md). Fiche : [Consulter et piloter toute la maison à distance](../tickets/story-consulter-et-piloter-toute-la-maison-a-distance.md), E05-REQ-23 à 25, 39, 40 et 43. L'application et la version web : [arch-epic d'E06, story 3](../../epic-application-v1/arch-epic-application-v1/arch-epic-application-v1.md#story-3--lapplication-hors-de-la-maison-et-sur-le-web).

### Ce qui manque aujourd'hui

| Constat (commit `fb2aab6`) | Conséquence |
| --- | --- |
| Le hub en service n'accepte d'AWS que `marche` et `niveau` d'une lumière | Aucun état ne se lit de loin : **sans mise à jour du hub, l'application n'a rien à afficher à l'extérieur** |
| Il refuse un message d'une autre forme par `requete_invalide`, version 1, et l'écrit au journal | AWS peut être livré d'abord et reconnaître un hub trop ancien (AD-22) |
| Toute l'API locale passe par une table de routes (`Serveur.Routes`) et un contrôle du jeton (`authentifier`) | La même table peut servir au canal distant, avec une autre identité (AD-19) |
| Une lecture complète de l'accueil pèse 14 ko (6 requêtes, mesurées avec la vraie configuration) | Elle tient dans un message d'IoT Core (128 ko au plus) |
| `/configuration`, `/journal`, `/equipements/hors-inventaire` et le maillage Zigbee contiennent des adresses matérielles ou IP | Refusés à distance (E05-REQ-12, AD-20) |
| Portainer n'est pas joignable de l'extérieur | Aucune nouvelle variable obligatoire pour le hub |
| `openapi.yaml`, `config/` et `hub.yml` font partie de `CHEMINS_PUBLICATION` | Les modifier met à jour le Pi, même sans changer le code du hub (AD-24) |

```mermaid
sequenceDiagram
  participant A as Application ou web
  participant G as API Gateway
  participant L as API distante
  participant H as Hub, paquet distant
  participant R as Hub, routes de l'API locale
  A->>G: GET /api/v1/maison + jeton Cognito
  G->>L: jeton vérifié
  L->>L: groupe administrateurs
  L->>H: message direct, version 2
  H->>H: échéance, rôle, route ouverte à distance
  H->>R: même traitement qu'en local
  R-->>H: statut et corps
  H-->>L: réponse
  L-->>A: même statut, même corps qu'en local
```

### Messages, version 2

Mêmes sujets MQTT, donc aucun droit IoT à changer.

```json
{ "version": 2, "commandeId": "01a2ba10-…",
  "emiseLe": "2026-12-24T10:00:00.120Z", "expireLe": "2026-12-24T10:00:04.120Z",
  "auteur": { "sujet": "<sub Cognito>", "role": "admin" }, "nature": "humain",
  "methode": "POST", "chemin": "/api/v1/groupes/01a29a8d-…/commandes",
  "corps": { "capacite": "marche", "valeur": false } }
```

```json
{ "version": 2, "commandeId": "01a2ba10-…", "statut": 207,
  "corps": { "commandeId": "…", "groupe": { }, "resultats": [ ], "delaiMs": 63.4 },
  "delaiHubMs": 64.1 }
```

| Champ | Valeurs possibles |
| --- | --- |
| `methode` | `GET`, `POST`, `PUT` |
| `chemin` | Chemin de l'API locale avec ses paramètres, 512 caractères au plus |
| `corps` | Objet JSON de 4096 octets au plus ; absent pour une lecture |
| `statut`, `corps` de la réponse | Ceux de l'API locale, erreurs comprises ([docs/hub/api.md](../../../../../docs/hub/api.md#erreurs)) |

### Nouvelle route `GET /api/v1/maison`

Une seule lecture pour l'accueil, en local comme à distance. Elle réunit les réponses actuelles, sans en changer la forme :

```json
{ "version": "0.1.0-20261224-…", "statuts": [ ], "pieces": [ ], "equipements": [ ], "groupes": [ ],
  "alertes": [ ], "coupeesAuMur": ["01a29939-1f6a-…"] }
```

`alertes` contient les alertes ouvertes, dans la même limite de 50 que `/alertes`. `coupeesAuMur` liste les lumières coupées au mur ; elle évite de lire la carte Zigbee. Les routes actuelles restent.

### Refus propres au canal

Ils s'ajoutent à ceux de la [story 1](#refus-et-échecs).

| Statut | `motif` | Cas | La maison a pu changer ? |
| --- | --- | --- | --- |
| 403 | `hors_perimetre_distant` | Route fermée à distance, ou inconnue du hub | Non |
| 502 | `reponse_trop_grande` | Réponse du hub de plus de 100 ko | Oui, pour une commande |
| 503 | `hub_a_mettre_a_jour` | Le hub ne connaît que les messages de version 1 | Non |

### AD-19 — À distance, la même API qu'à la maison
- **Binds:** E05-REQ-23 à 25, 43, INV-6
- **Prevents:** un second format de messages à écrire, dans le hub et dans AWS, à chaque nouvel écran.
- **Rule:** Le message porte une requête de l'API locale. Le hub la fait traiter par ses propres routes et renvoie le statut et le corps, sans les transformer.
- **Rule:** L'API distante ne connaît aucune route : elle accepte `GET`, `POST` et `PUT` sous `/api/v1/`, vérifie le groupe, transmet et attend. Elle n'écrit dans ses journaux ni le corps, ni les paramètres.
- **Rule:** L'identité vient du message, jamais d'un en-tête : `sujet` Cognito, rôle `admin`, origine `distante` écrite par le hub. Aucun jeton du hub ne circule (ADR-0005).
- **Rule:** Le paquet `distant` ne dépend pas d'`api` : le programme principal lui passe la fonction qui exécute une requête.
- **Rule:** Le `commandeId` d'AWS suit la commande jusqu'au journal, y compris pour un groupe.

| Critère | **A. Relayer l'API locale** | B. Un message par usage | C. Copie de l'état dans AWS |
| --- | --- | --- | --- |
| Écran suivant (scénarios, chauffage) | Routes déjà ouvertes | Hub et AWS à modifier | Hub et AWS à modifier |
| Mises à jour du hub pendant l'absence | Une | Une par écran | Une par écran |
| Lecture sans internet à la maison | Refusée tout de suite | Idem | Dernière copie, peut-être fausse |
| Données de la maison gardées par AWS | Aucune | Aucune | Oui |
| Délai d'une lecture | Un aller-retour, comme une commande | Idem | Plus court |
| Code à écrire | Faible | Fort | Fort |

### AD-20 — Le hub garde la liste de ce qui est ouvert à distance
- **Binds:** E05-REQ-12, 23 à 25, INV-3
- **Prevents:** une route ajoutée un jour pour la maison et ouverte au monde sans que personne ne l'ait décidé.
- **Rule:** Chaque route de la table du hub dit si elle est ouverte à distance. Par défaut, non. Un test compare cette liste à celle de `openapi.yaml` (`x-distante: true`).
- **Ajustement proposé le 25/12/2026** ([E06 AD-26, AD-29, AD-30](../../epic-application-v1/arch-epic-application-v1/arch-epic-application-v1.md#ad-26--les-écrans-techniques-à-distance-sur-interrupteur)) : `configuration`, `supervision/zigbee` et le relevé du maillage s'ouvrent sur interrupteur du hub, adresses et identifiants masqués.
- **Remplace :** le périmètre d'AD-5, limité aux lumières. Le reste d'AD-5 tient : c'est le hub qui décide, pas AWS.

| Ouvert à distance | Fermé à distance |
| --- | --- |
| Lire : `maison`, `hub`, `profil`, `pieces`, `equipements`, `groupes`, `statuts`, `alertes`, `scenarios`, `mesures-techniques`, jours fériés | `configuration`, `journal`, `equipements/hors-inventaire`, `supervision/zigbee` et relevé du maillage, `openapi.yaml` |
| Commander : équipements et groupes, **volets et thermostat compris** | |
| Régler : mode, Été, état d'un scénario | |

- **À savoir :** qui contrôlerait votre compte AWS ou l'un des deux comptes Google pourrait ouvrir les volets. Le hub fait confiance à AWS pour l'identité (AD-5). Protections : compte Google rattaché à la main, validation en deux étapes, aucune inscription, journal complet, coupure par `NESTOR_IA_DISTANT_URL`. Cette coupure demande Portainer, donc d'être à la maison ; de loin, on désactive le compte dans Cognito ou le certificat du hub dans IoT Core.

### AD-21 — Des délais assez longs pour les volets
- **Binds:** E05-REQ-08, 25, OKR-3
- **Prevents:** un volet qui part après que l'écran a affiché un échec.
- **Rule:** L'échéance reste à 4 s. L'attente de la réponse passe de 7 à 10 s : 4 s d'échéance, 5 s laissées à la box Tydom (E02 AD-5), 1 s de marge. La fonction a 13 s au plus. L'application attend 14 s pour une commande et 8 s pour une lecture.
- **Rule:** Ces valeurs changent ensemble, comme en AD-3. Le délai d'une lumière ne change pas : la réponse part dès la confirmation.
- **Rule:** Ni AWS, ni le hub, ni l'application ne renvoient une commande.

### AD-22 — AWS d'abord, le hub ensuite, sans rien casser
- **Binds:** E05-REQ-43, AD-9
- **Prevents:** un ordre de livraison imposé alors que le Pi n'est pas accessible.
- **Rule:** L'API distante n'envoie plus que des messages de version 2. À la réponse `requete_invalide` de version 1 d'un hub ancien, elle répond 503 `hub_a_mettre_a_jour`.
- **Rule:** Le nouveau hub accepte encore la version 1. Revenir à l'ancienne API distante reste donc possible.
- **Écart assumé avec AD-9** (« le hub d'abord ») : entre les deux fusions, les commandes de lumière par Bruno ne marchent plus. Aucune application ne s'en sert aujourd'hui.
- **Rule:** Après `hub_a_mettre_a_jour`, l'application n'interroge plus d'elle-même : chaque refus s'écrit sur la carte SD du Pi. Un bouton « Réessayer » suffit.

### AD-23 — L'état d'AWS vu par le hub
- **Binds:** E05-REQ-39, 40, E01 AD-39
- **Prevents:** une panne d'AWS prise pour une panne de la maison.
- **Rule:** L'API distante gagne `GET /etat`, sans jeton, qui répond 204 sans interroger la maison. Le hub la lit toutes les 5 minutes, ainsi que la page publique de configuration de Cognito.
- **Rule:** Deux mesures, `api_distante` et `comptes_distants`, valent `normale` ou `injoignable`. Deux alertes, `api_distante_en_panne` et `comptes_distants_en_panne`, s'ouvrent après 3 échecs de suite si la mesure `acces_distant` est `normale`.
- **Rule:** Les deux adresses sont des variables facultatives de Portainer. Sans elles, ni mesure ni alerte.
- **Quand :** au retour (étape C), car il faut Portainer. En attendant, la mise à jour du hub reste la plus petite possible.
- **Écarté pour l'instant :** le coût dans le synoptique et l'alerte envoyée par AWS quand le hub se tait, à étudier avec les notifications (E06, story 5).

### AD-24 — Une seule mise à jour du hub, qu'une PR suffit à annuler
- **Binds:** INV-1, INV-7
- **Prevents:** une maison en panne que personne ne peut réparer de loin.
- **Rule:** L'étape B ne touche ni aux passerelles, ni aux scénarios, ni aux fichiers de `/donnees`, ni à `config/`, ni aux variables. Aucune donnée ne change de forme : revenir à l'image précédente ne perd rien.
- **Rule:** Rien d'autre n'est fusionné côté hub en même temps. Les PR 108 et 120 attendent le retour.
- **Rule:** Une erreur du traitement distant ne peut pas arrêter le hub : elle est rattrapée et répond `erreur_interne`.
- **Retour arrière à distance :** annuler la fusion par une PR. Une fois ses tests passés et la PR fusionnée, la CI republie en 6 minutes environ (relevé sur les fusions du 23/12), puis Portainer relit la branche `deploy` toutes les 5 minutes.
- **Limite :** cela suppose le Pi, le NAS (qui porte Portainer) et la Freebox en marche. Une panne de l'un d'eux n'est pas réparable de loin, avec ou sans cette mise à jour. Hub arrêté, les scénarios d'éclairage s'arrêtent aussi ; volets et chauffage automatiques restent dans Domoticz jusqu'à la PR 108.

### Étapes de livraison

| Étape | Contenu | Le Pi est-il mis à jour ? | Vérifiable à distance |
| --- | --- | --- | --- |
| **A. AWS, web et connexion** | API distante version 2, hébergement web, connexion Google dans l'application et sur le web (E06) | **Non** | Oui : connexion, installation sur la tablette, compte inconnu refusé, message « hub à mettre à jour » |
| **B. Hub** | Messages version 2, routes ouvertes, `GET /maison` ; l'application s'en sert | **Oui, une fois** | Oui : états comparés à Domoticz Ext, commandes, version du hub affichée |
| **C. Au retour** | État des services AWS (AD-23), accès local de la tablette (E06 AD-19), 100 commandes mesurées | Oui | Non : demande le Wi-Fi ou Portainer |

Pour que l'étape A ne touche pas au Pi, elle ne modifie aucun fichier de `CHEMINS_PUBLICATION`. En particulier : ni `hub.yml` (la version web a son propre workflow), ni `openapi.yaml`. La PR le prouve par la liste de ses fichiers.

### Coût

Hypothèse : 1 heure d'écran allumé par jour en tout, une lecture toutes les 10 s, soit 10 800 lectures par mois. Mêmes prix de Paris qu'en story 1.

| Poste | Calcul | Par mois |
| --- | --- | --- |
| Réponses de 14 à 17 ko | 4 unités de 5 ko, publiées puis reçues | 0,10 $ |
| Messages directs | 1 unité par lecture | 0,02 $ |
| Lambda, 0,6 s à 256 Mo | 1 620 Go-secondes | 0,02 $ |
| API Gateway | 10 800 requêtes | 0,01 $ |
| Version web (CloudFront, S3) | Sous la limite gratuite de CloudFront ; quelques Mo sur S3 | moins de 0,01 $ |
| **Total ajouté** | | **environ 0,20 $** |

L'epic reste sous sa limite de 0,50 $. Un écran laissé ouvert toute la journée coûterait environ 4 $ par mois : l'application arrête donc de lire quand elle n'est plus visible, et ralentit après 10 minutes sans geste (E06 AD-16). Le budget de 1 $ prévient par courriel.

### Droits et étapes humaines

1. **AWS**, avant la fusion de l'étape A : mettre à jour la pile d'amorçage avec le nouveau `amorce.yaml`, dans la console, faisable de n'importe où. Elle donne à la CI le droit de créer l'hébergement web (E06 AD-18).
2. **Le second compte Google** (facultatif) : il n'est pas encore rattaché. Tant qu'il ne l'est pas, une seule personne a l'accès distant. Le rattachement à la main de la story 2 (AD-13) se fait depuis un navigateur ; sinon, la story 4 l'apportera.

### Tests

- **Go, hub :** chaque route de la table, ouverte ou fermée, par le canal distant ; mêmes statuts et corps qu'en local ; versions 1 et 2 ; erreur interne sans arrêt du hub ; réponse trop grande.
- **Go, API distante :** transmission sans changement, hub ancien, délais, rien de privé dans les journaux.
- **Pile sans internet :** le faux AWS porte les messages version 2 ; Playwright joue les parcours de l'application par ce chemin (E06).
- **Bruno :** `maison/lire.bru` en local ; le dossier `distant/` gagne les lectures, un groupe, un volet et le mode.

### Vérification de conception

- Graphify : `traiter` (paquet `distant`) n'est appelé que par `recevoir`, `authentifier` que par `Handler`, et `origine` par les cinq routes qui écrivent. Le relais s'insère à ces trois endroits.
- Archify, à modifier après validation : aucun module de plus dans `architecture-hub`, aucun lien `distant` vers `api`. `architecture-globale` : l'hébergement web. `erd-modele` : rien en étape B ; deux mesures et deux alertes en étape C.
- Contrôle d'écart non lancé : aucun code n'est modifié.

### À vérifier au début du build

- Délai d'une lecture complète de bout en bout. Une commande de lumière a mis 459 ms à la recette de la story 1.
- Un message de 17 ko passe par la connexion Paho du hub et par celle de la fonction.

Sources lues le 24/12/2026 : [messages directs](https://docs.aws.amazon.com/iot/latest/developerguide/direct-messaging.html), [unités facturées d'IoT Core](https://aws.amazon.com/iot-core/pricing/additional-details/), [taille des messages](https://docs.aws.amazon.com/guidance/latest/connected-mobility-on-aws/rd-design.html), [CORS et jetons dans API Gateway](https://docs.aws.amazon.com/apigateway/latest/developerguide/http-api-cors.html), [offre gratuite de CloudFront](https://aws.amazon.com/cloudfront/pricing/pay-as-you-go/).

## Story 4 : appairer un téléphone au hub, en local et en HTTPS

> **Conception validée par VinZ & Caro le 25/12/2026, association Google depuis le téléphone comprise.** Aucun code écrit. Décisions AD-50 à AD-57, [ADR-0023](../../../../../docs/architecture/adr/0023-appairage-par-code-et-comptes-associes-sur-le-hub.md). Fiche : [Appairer un téléphone au hub](../tickets/story-appairer-un-telephone-au-hub.md), E05-REQ-26 à 31, 41, 42 et 50 à 54. Les écrans sont dans la story 4 d'E06.

**En bref.** Un administrateur choisit une personne sur le web ou la tablette ; un QR code s'affiche 5 minutes. Le nouveau téléphone le scanne et l'échange sur le Wi-Fi, en HTTPS, contre son propre accès. Cet accès se renouvelle seul. Ensuite, le téléphone peut associer un compte Google : la même personne pilote alors la maison de l'extérieur, sans commande à lancer dans AWS.

### Parcours

| Cas | Ce que fait la personne | Internet nécessaire |
| --- | --- | --- |
| Nouveau téléphone | Un administrateur affiche le QR code, le téléphone le scanne sur le Wi-Fi | Pour afficher le code depuis le site, oui ; pour l'échanger, non |
| Téléphone déjà connecté avec Google | Rien à scanner : à la maison, l'application demande un code pour elle-même et l'échange aussitôt | Oui, une fois |
| Secours, sans site ni internet | `docker exec` sur le Pi affiche le QR code dans le terminal | Non |
| Téléphone absent plus de 90 jours | Comme un nouveau, ou tout seul s'il est connecté avec Google | Selon le cas |

```mermaid
sequenceDiagram
  participant A as Administrateur (web, tablette)
  participant C as API distante (AWS)
  participant H as Hub
  participant T as Nouveau téléphone
  A->>C: ajouter un appareil pour une personne
  C->>H: requête relayée
  H-->>A: code signé, 5 minutes, usage unique
  A->>A: affiche le QR code
  T->>T: scanne le code
  T->>H: échange, sur le Wi-Fi et en HTTPS
  H->>H: signature, date, code jamais utilisé
  H-->>T: jeton du téléphone, 90 jours
  A->>H: relit la liste (par AWS) : « relié »
  T->>H: allumer une lampe, sans internet
```

### Constats de la story 4

| Constat (commit `fe6aa13`) | Conséquence |
| --- | --- |
| La story 1 d'E07 a construit un code signé, à usage unique et de 5 minutes, et sa liste sur le hub | Même mécanisme pour les téléphones, dans une liste à part |
| Le rôle vient du profil, retrouvé par le `sujet` (ADR-0021) | Le code désigne une personne ; aucun rôle à choisir |
| `jeton emettre` donne un jeton que le hub ne connaît pas : il ne peut ni le lister, ni le renouveler, ni le retirer | Un nouveau type de jeton, toujours inscrit (AD-51) |
| L'API locale est en HTTP, port 8080. Le hub ne connaît pas son adresse sur le Wi-Fi, car il tourne dans Docker | L'adresse du certificat vient de la pile (AD-53) |
| `adulte-c` n'a pas encore de compte Cognito | Son compte peut naître à la première connexion Google : rien à rattacher (AD-55) |
| Le portier refuse tout compte Google inconnu. Les droits de nos fonctions AWS sont plafonnés par la pile d'amorçage | L'association demande une mise à jour de cette pile, une fois |
| Un compte admis à distance, mais sans profil, a le rôle `invite` (E06 AD-62) | À fermer : ce compte ne doit rien pouvoir faire (AD-55) |

### Modèle et API de la story 4

`/donnees/appareils.json`, droits 0600, **hors de la sauvegarde** : restaurer une vieille liste rendrait l'accès à un téléphone retiré.

| Champ | Sens |
| --- | --- |
| `id` | UUID ; porté par le code, puis par le jeton, et repris pour les notifications |
| `sujet` | Personne, par son `sujet` de `config/profils.yaml` |
| `nom` | Modèle donné par le téléphone (« Pixel 10 »), 40 caractères au plus, jamais un nom de personne |
| `creePar`, `creeLe`, `relieLe` | Auteur du code et dates |
| `vuLe` | Dernier usage, écrit une fois par jour au plus |
| `finLe` | Fin du jeton en cours |
| `generation`, `generationEmise` | Dernière génération utilisée, dernière génération remise (AD-52) |
| `revoqueLe`, `revoquePar` | Réservés à la story 5 |

`/donnees/comptes.json`, **sauvegardé** : `compte` (sub Cognito), `sujet`, `associeLe`. Ni nom, ni adresse de courriel.

| Route du hub | Rôle | À distance | Usage |
| --- | --- | --- | --- |
| `GET /api/v1/profils` | Administrateur | Oui | Personnes à choisir : `id`, `alias`, `couleur`, `role` |
| `GET /api/v1/appareils` | Administrateur | Oui | Liste ; `etat` : `attendu`, `relie`, `expire`. L'écran la relit pour savoir que le code a servi |
| `POST /api/v1/appareils` | Utilisateur | Oui | Crée un code ; sans `profilId`, pour soi. Pour un autre, administrateur seulement |
| `POST /api/v1/appareils/echange` | Aucun jeton : le code fait foi | **Non** | Rend le jeton, l'`id` et la date de fin |
| `POST /api/v1/appareils/moi/jeton` | Invité | **Non** | Renouvelle ; 204 s'il reste plus de 30 jours |
| `POST /api/v1/appareils/moi/association` | Utilisateur | **Non** | Rend un ticket de 10 minutes pour associer Google |
| `POST /api/v1/comptes/association` | Aucun rôle : le ticket fait foi | **Seulement** | Associe le compte Google connecté à la personne du ticket |

Refus : `code_invalide` (faux, déjà utilisé ou périmé, sans dire lequel), `horloge_non_synchronisee`, `https_obligatoire`, `trop_d_appareils` (20 au plus), `compte_sans_profil`.

### AD-50 — Un code pour entrer, toujours échangé à la maison
- **Binds:** E05-REQ-26 à 28, 31, 41, INV-3
- **Prevents:** un accès de téléphone obtenu de loin, ou deux mécanismes d'appairage à tenir.
- **Rule:** Le code est un jeton Ed25519 de type `appairage`, avec la personne et l'`id` du futur appareil. Il vaut 5 minutes et une fois. Le hub note l'échange avant de rendre le jeton.
- **Rule:** On peut demander un code de loin ; on ne l'échange que sur le Wi-Fi, en HTTPS. La route d'échange est fermée à distance.
- **Rule:** Une personne connectée avec Google peut demander un code pour son propre profil. Elle n'y gagne aucun droit : le rôle reste celui du profil.
- **Rule:** Le secours `appareil inviter --profil adulte-v --qr`, sur le Pi, signe le même code. Le hub l'accepte sans l'avoir en attente, une seule fois lui aussi.
- **Rule:** Le QR code contient `nestor-ia:2:<code>`, sans adresse (E06 AD-6). L'application le lit avec son propre scanner. L'ancien préfixe `nestor-ia:1:` disparaît avec l'accès provisoire.
- **Rule:** Horloge non synchronisée : ni code, ni jeton, ni renouvellement.
- **Exception à E05-REQ-12 :** le code passe par AWS quand le site l'affiche, comme celui d'un invité (E07 AD-3). Il n'y est ni gardé ni journalisé. Le jeton du téléphone, lui, ne quitte jamais la maison.
- **Limite :** si la réponse de l'échange se perd, le code est consommé : on en affiche un autre.

| Critère | **A. Un code dans tous les cas (retenu)** | B. Le hub vérifie aussi les jetons Cognito (ADR-0005, voie a) |
| --- | --- | --- |
| Téléphone déjà connecté avec Google | Automatique : il demande son code par AWS | Automatique : il présente son jeton au hub |
| À régler dans Portainer | Rien | Adresse et client de Cognito |
| Le hub dépend des clés de Cognito | Non | Oui, à garder à jour |
| Maison sans internet, téléphone en 4G | QR code du Pi, ou plus tard | Possible |
| Confiance dans AWS pour l'identité | Oui, comme toute commande distante | Oui |

### AD-51 — Un jeton que le hub connaît, et rien d'autre
- **Binds:** E05-REQ-26, 27, 51, INV-3
- **Prevents:** un accès que personne ne peut lister ni retirer.
- **Rule:** Le jeton du téléphone est de type `telephone`, valable 90 jours. Le hub l'accepte si la signature, la date, l'appareil inscrit et la génération sont bons.
- **Rule:** Il n'est accepté et remis qu'en HTTPS. Présenté en HTTP, il est refusé par `https_obligatoire`.
- **Rule:** La date se compare à la plus tardive entre l'horloge et la dernière heure sûre, gardée dans `/donnees/heure.json` à chaque émission et une fois par jour. Un redémarrage sans internet ne rajeunit donc aucun jeton.
- **Rule:** Si `appareils.json` est perdu ou illisible, tous les téléphones sont à appairer de nouveau. Le hub ne devine jamais.
- **Fin de l'accès provisoire :** les jetons actuels, de type `appareil`, marchent jusqu'à la livraison de la story 4 d'E06. Ensuite le hub ne les accepte que s'ils vivent 1 heure au plus, pour les tests et le dépannage.

### AD-52 — Un renouvellement qui supporte une réponse perdue
- **Binds:** E05-REQ-30, 35, 52
- **Prevents:** un téléphone honnête pris pour un voleur parce que le Wi-Fi a coupé au mauvais moment.
- **Rule:** L'application demande le renouvellement à l'ouverture, une fois par jour au plus. Le hub décide seul, selon son horloge : nouveau jeton s'il reste moins de 30 jours, rien sinon.
- **Rule:** L'ancienne génération reste admise jusqu'au premier usage de la nouvelle, puis 1 minute pour les requêtes déjà parties. Si la réponse s'est perdue, le téléphone redemande.
- **Rule:** Après cela, une ancienne génération est refusée (401) et va au journal. La story 5 y ajoute la révocation et l'alerte (E05-REQ-35).

### AD-53 — HTTPS avec une autorité propre à la maison
- **Binds:** E05-REQ-29, INV-1, INV-7, ADR-0005
- **Prevents:** un jeton lisible par un autre appareil du Wi-Fi, ou un certificat à renouveler à la main.
- **Rule:** Le hub crée une autorité (P-256, 10 ans) au premier démarrage à l'heure. Elle ne peut signer que pour des adresses privées `192.168.0.0/16` : volée, elle ne permet pas d'imiter un site d'internet.
- **Rule:** Il signe son certificat de service pour l'adresse de `NESTOR_IA_HTTPS_ADRESSE` (défaut de la pile : `192.168.1.83`), valable 1 an. Il le renouvelle seul à 30 jours de la fin, sans redémarrer.
- **Rule:** L'API écoute en HTTPS sur le port 8443, avec les mêmes routes. TLS 1.2 au minimum.
- **Rule:** L'APK embarque le certificat de l'autorité et ne l'admet que pour le hub. Il vient de la variable GitHub `NESTOR_IA_AUTORITE`. Ce certificat est public ; le hub l'écrit dans ses logs à sa création.
- **Rule:** La clé de l'autorité est chiffrée dans `/donnees/autorite.cle`, avec `NESTOR_IA_CHIFFREMENT_CLE`. Sans cette variable, pas de HTTPS et un avertissement au démarrage ; le reste marche.
- **Change dans l'ADR-0005 :** cette clé entre dans la sauvegarde, elle-même chiffrée. Sans cela, une carte SD en panne obligerait à construire et réinstaller l'APK partout. La clé des jetons, elle, reste hors de la sauvegarde.
- **Limite :** changer l'adresse du hub demande un nouvel APK, comme aujourd'hui.

### AD-54 — Le HTTP s'éteint en dernier
- **Binds:** E05-REQ-29, 51
- **Prevents:** un téléphone coupé de la maison pendant la transition.
- **Rule:** Le port 8080 reste ouvert, pour l'application actuelle et ses jetons provisoires, jusqu'à ce que chaque téléphone ait le nouvel APK et son appairage.
- **Rule:** Une PR retire alors le port 8080 de la pile du Pi et applique la fin des jetons provisoires (AD-51). Elle clôt la story 4 d'E06 et demande votre accord.
- **Rule:** Dans la pile de tests, le HTTP reste, sans sortir du réseau Docker. Un parcours y couvre le HTTPS.

### AD-55 — Google s'associe depuis le téléphone, sans commande dans AWS
- **Binds:** E05-REQ-21, 22, 42, 53, INV-3, INV-6
- **Prevents:** une commande à lancer dans CloudShell, ou deux auteurs pour une même personne.
- **Rule:** Le téléphone appairé demande un ticket au hub, sur le Wi-Fi. Le ticket est signé, vaut 10 minutes et une fois, et désigne la personne.
- **Rule:** Le téléphone se connecte à Google. Si le compte est inconnu, le portier demande au hub si un ticket est en cours : oui, le compte est créé, sans aucun droit ; non, il est refusé comme aujourd'hui. Sans réponse du hub, il refuse.
- **Rule:** Le téléphone présente le ticket par AWS, avec sa connexion Google. Le hub note que ce compte est cette personne. L'API distante ajoute alors le compte au groupe `administrateurs`, puis l'application renouvelle son jeton.
- **Rule:** Le hub traduit le compte en `sujet` du profil avant toute chose : droits, journal et notifications voient la même personne à la maison et dehors. `config/profils.yaml` ne change pas.
- **Rule:** Un compte sans profil ni association est refusé à distance par `compte_sans_profil`, sauf pour présenter un ticket. Cela remplace « sans profil, le rôle est `invite` » (E06 AD-62), à distance seulement.
- **Rule:** L'association est facultative et peut se faire plus tard. Une nouvelle association remplace la précédente de la même personne. Le premier compte, rattaché à la main, ne change pas.
- **Remplace :** AD-13 pour les nouveaux comptes, et la règle « création par un administrateur seulement » d'AD-14 pendant la vie d'un ticket.
- **Droits AWS ajoutés :** le portier peut écrire au hub ; l'API distante peut ajouter un compte au groupe, et rien d'autre dans l'annuaire. Elle parle déjà au hub au nom des administrateurs : ce droit n'ouvre rien de plus à qui la détournerait.
- **Limite :** un inconnu qui se connecterait pendant ces 10 minutes obtiendrait un compte vide. Sans ticket, le hub lui refuse tout.

| Critère | **A. Ticket du téléphone (retenu)** | B. À la main, une dernière fois | C. Fonction qui rattache les comptes |
| --- | --- | --- | --- |
| À faire pour le second compte | Se connecter à Google | Un essai refusé, une commande, une PR de configuration | Se connecter à Google |
| Compte suivant | Rien de plus | Tout refaire | Rien de plus |
| Droit de créer un administrateur, dans AWS | Aucun à lui seul : il faut aussi le hub | Aucun | Oui |
| À construire | Moyen | Rien | Fort |

Choix de VinZ & Caro, 25/12/2026.

### AD-56 — La tablette est un appareil à part entière
- **Binds:** E05-REQ-41, E06 AD-19, AD-66
- **Prevents:** des gestes de toute la famille signés du nom d'une seule personne.
- **Rule:** La tablette reçoit son propre profil dans `config/profils.yaml`, alias `tablette`, avec le `sujet` `tablette`. Le journal montre « tablette ».
- **Rule:** Son rôle est `administrateur`, pour afficher les QR codes des téléphones et des invités, comme aujourd'hui. Le passer à `utilisateur` est une ligne à changer, mais elle n'affichera plus de QR code.
- **Rule:** Elle s'appaire comme un téléphone, sans compte Google. Elle ne pilote alors la maison que sur le Wi-Fi.
- **Condition :** la tablette utilise le site, pas l'APK. Il faut y installer une fois le certificat de l'autorité, dans les réglages d'Android, et que le hub accepte l'adresse du site. Cette partie reste dans l'étape C de la story 3 d'E06, à essayer sur la vraie tablette. D'ici là, elle garde le compte Google connecté.

### AD-57 — Ce que le journal garde
- **Binds:** INV-6, E05-REQ-22, E05-REQ-54
- **Rule:** Code créé, appareil relié, jeton renouvelé, compte associé, refus : une ligne de type `securite`, avec la personne et l'`id` de l'appareil. Jamais le code, le jeton, le ticket ni une adresse de courriel.
- **Rule:** Le portier garde ses 30 jours de logs, avec l'adresse masquée.

### Livraison de la story 4

| Étape | Contenu | Met à jour le Pi | À faire par VinZ & Caro |
| --- | --- | --- | --- |
| 1. Hub | HTTPS sur 8443, appareils, codes, renouvellement | Oui, seul | Copier le certificat de l'autorité des logs vers la variable GitHub |
| 2. Google | Tickets, comptes associés, portier, API distante | Oui, seul | Avant la fusion : mettre à jour la pile d'amorçage dans la console AWS |
| 3. Écrans | Story 4 d'E06 : scan, liste, association ; nouvel APK | Non | Installer l'APK, appairer chaque téléphone |
| 4. Fin du HTTP | AD-54 | Oui, seul | Donner l'accord |

- Les étapes 1 et 2 ajoutent sans rien retirer : l'application actuelle continue de marcher.
- Retour arrière : annuler la PR. À l'étape 1, les accès provisoires restent valables. À l'étape 2, le second compte perd l'accès distant, pas l'accès local.
- Coût AWS : aucun coût fixe, quelques appels par association.

### Tests et recette de la story 4

- **Unitaires :** code réutilisé, périmé, falsifié, pris pour un pass d'invité et inversement ; chaque type de jeton à la place d'un autre ; réponse de renouvellement perdue ; requêtes croisées pendant le changement ; horloge non synchronisée, en retard ; certificat renouvelé sans coupure ; autorité restaurée.
- **Intégration :** chaque route avec les trois rôles, en local, à distance et en HTTP ; ticket réutilisé, d'une autre personne, sans connexion ; compte sans profil refusé partout ; même auteur en local et à distance.
- **AWS :** portier avec et sans ticket en cours, hub muet, délai de 5 s ; rien de secret dans les logs.
- **Bruno et Playwright :** une requête par route ; appairage complet en HTTPS dans la pile sans internet.
- **Réel :** internet coupé, un téléphone appairé allume une lampe ; le second compte Google s'associe et commande depuis la 4G sous le même auteur ; un troisième est refusé.

### À vérifier au début du build de la story 4

- Android admet une autorité privée limitée à une adresse IP. La documentation ne le dit que pour un nom, mais l'exception HTTP actuelle vise déjà une adresse IP. À prouver par un petit APK **avant** le reste. En cas d'échec : autorité admise pour toute l'application, toujours limitée aux adresses privées.
- Android applique bien cette limite d'adresses, inscrite dans l'autorité.
- Le portier obtient la réponse du hub avant la limite de 5 s de Cognito, démarrage à froid compris.
- Le groupe apparaît dans le jeton dès son renouvellement. À défaut, l'application refait la connexion Google, sans question.
- Un compte créé à la première connexion Google garde le même identifiant ensuite.

### Vérification de conception de la story 4

- `architecture-hub` : un module `appareils` (codes, appareils, comptes) et un module `https` (autorité, certificat), appelés par `api` ; `appareils` appelle `jeton` et `secrets`, `https` appelle `secrets`. À déclarer après validation.
- `erd-modele` : entités « appareil » et « compte ». `architecture-globale` : le lien local devient HTTPS ; un lien du portier vers IoT Core.
- Au build : `docs/architecture/architecture.md` §7, `openapi.yaml`, `docs/hub/api.md`, `docs/hub/modele-donnees.md`, `docs/exploitation/deploiement.md`, E06 AD-62, wiki.
- Contrôle d'écart non lancé : aucun code n'est modifié.

### Questions de la story 4, tranchées par la validation du 25/12/2026

| Question | Retenu |
| --- | --- |
| Associer Google depuis le téléphone, ou rattacher le second compte à la main ? | Depuis le téléphone (AD-55) |
| À qui appartient l'accès de la tablette ? | À elle-même, avec le rôle administrateur (AD-56) |
| Une personne connectée avec Google peut-elle appairer son propre téléphone sans l'autre ? | Oui, pour son profil seulement (AD-50) |
| Sauvegarder la clé de l'autorité ? | Oui, chiffrée sur le NAS (AD-53) |

Sources lues le 25/12/2026 : [sécurité réseau d'Android](https://developer.android.com/privacy-and-security/security-config), [« pre sign-up »](https://docs.aws.amazon.com/cognito/latest/developerguide/user-pool-lambda-pre-sign-up.html), [délai des fonctions de Cognito](https://repost.aws/knowledge-center/cognito-lambda-trigger-errors), [`AdminAddUserToGroup`](https://docs.aws.amazon.com/cognito-user-identity-pools/latest/APIReference/API_AdminAddUserToGroup.html), [renouvellement des jetons](https://docs.aws.amazon.com/cognito/latest/developerguide/amazon-cognito-user-pools-using-the-refresh-token.html), [accès au réseau local dans Chrome](https://developer.chrome.com/blog/local-network-access).

## Story 5 : révoquer un téléphone perdu, même à distance

> **Conception validée par VinZ & Caro le 25/12/2026.** Rien n'est construit. Décisions AD-60 à AD-67, [ADR-0024](../../../../../docs/architecture/adr/0024-le-hub-refuse-les-sessions-distantes.md). Fiche : [Révoquer un téléphone perdu, même à distance](../tickets/story-revoquer-un-telephone-perdu-meme-a-distance.md).

**En bref.** Un téléphone perdu a trois liens avec la maison : son jeton du hub, sa session Google et ses notifications. L'administrateur touche « Révoquer » une fois, à la maison ou depuis n'importe quel navigateur, et le hub coupe les trois. Le hub apprend donc à reconnaître chaque session distante, ce qu'il ne sait pas faire aujourd'hui.

### Parcours de la story 5

| Situation | Ce que fait l'administrateur | Effet |
| --- | --- | --- |
| Téléphone perdu | Sur le web ou sur un autre téléphone : Réglages → Téléphones → « Révoquer » | Jeton du hub, session distante et notifications refusés à la requête suivante |
| Tablette ou navigateur perdu | Même écran, liste des sessions → « Fermer » | Cette session est refusée ; les autres continuent |
| Compte Google volé, personne à écarter | « Suspendre l'accès » de la personne | Tous ses téléphones et toutes ses sessions sont refusés, et aucune nouvelle ne s'ouvre avant « Rouvrir » |
| Téléphone retrouvé | L'appairer de nouveau (story 4) | Nouveau jeton ; l'ancien reste refusé |

**Le bon réflexe, en premier : retirer aussi le téléphone de votre compte Google**, par « Localiser mon appareil ». Un voleur qui a déverrouillé le téléphone pourrait sinon rouvrir une session avec Google. Le wiki le dira.

```mermaid
sequenceDiagram
  participant A as Administrateur (navigateur)
  participant C as API distante (AWS)
  participant H as Hub
  participant T as Téléphone perdu
  A->>C: révoquer ce téléphone
  C->>H: requête relayée, avec la session de l'administrateur
  H->>H: téléphone et ses sessions révoqués, notifications effacées, journal
  H-->>A: téléphone révoqué
  T->>C: lire la maison (jeton Cognito encore valable)
  C->>H: requête, avec la session du téléphone
  H-->>T: 401 acces_revoque, rien d'exécuté
  T->>H: sur le Wi-Fi, jeton du hub
  H-->>T: 401 acces_revoque
```

### Constats de la story 5

| Constat (commit `fe6aa13`) | Conséquence |
| --- | --- |
| Le téléphone garde un jeton de renouvellement Google de 30 jours, en plus du jeton du hub | Révoquer le seul jeton du hub laisserait la maison commandable de l'extérieur, là où est un téléphone perdu (AD-60) |
| La passerelle AWS vérifie la signature et la date du jeton Cognito, pas sa révocation : un jeton révoqué passe encore 1 h | Le refus doit venir du hub (AD-61) |
| Le hub reçoit le `sujet` de la personne, sans savoir de quel appareil vient la requête | Le message porte aussi la session (AD-61) |
| Tous les jetons d'une même connexion Cognito portent le même `origin_jti` ; le renouvellement tournant est actif | Il identifie la session, sans rien écrire dans AWS |
| Le téléphone s'inscrit aux notifications sous un UUID choisi par lui | Avec la story 4 d'E06, il s'inscrira sous son identifiant au registre (AD-60) |
| Chaque requête locale sans jeton valide écrit une ligne au journal, sur la carte SD | Un téléphone révoqué qui insiste ne doit pas la remplir (AD-65) |
| Le retrait d'un invité (story 1 d'E07) : `PUT …/etat`, contrôle à chaque requête, liste sur le hub | Même modèle, même forme de route |

### Modèle et API de la story 5

Le registre des téléphones, `/donnees/appareils.json`, vient de la story 4. Cette story y remplit `revoqueLe` et `revoquePar`, et ajoute un second fichier, `/donnees/acces.json` :

| Champ | Sens |
| --- | --- |
| `sessions[].id` | UUID donné par le hub, montré à l'écran |
| `sessions[].empreinte` | SHA-256 d'`origin_jti` ; jamais montrée ni journalisée |
| `sessions[].sujet` | Personne connectée |
| `sessions[].appareil` | UUID du téléphone au registre ; absent pour un navigateur |
| `sessions[].repere` | Facultatif, 30 caractères : « Tablette du salon » |
| `sessions[].ouverteLe`, `vueLe`, `revoqueeLe` | Connexion Google ; dernier passage, au jour près ; fermeture |
| `suspensions[]` | `sujet`, `par`, `le`, `rouverteLe` ; après réouverture, ce qui a été émis avant reste refusé |
| `refuserAvant` | Toute session ouverte avant cette date est refusée ; posée par une restauration (AD-64) |

| Route du hub | Rôle | Usage | À distance |
| --- | --- | --- | --- |
| `PUT /api/v1/appareils/{id}/etat` | Administrateur | `{"etat": "revoque"}` ; annule aussi un code en attente | Oui |
| `GET /api/v1/sessions` | Administrateur | Sessions distantes ; celle qui demande est marquée `courante` | Oui |
| `PUT /api/v1/sessions/{id}/etat` | Administrateur | `{"etat": "fermee"}` | Oui |
| `PUT /api/v1/sessions/courante` | Utilisateur | Lier sa session à son téléphone, ou lui donner un repère | Oui, et seulement à distance |
| `PUT /api/v1/profils/{id}/acces` | Administrateur | `{"etat": "suspendu"}` ou `{"etat": "ouvert"}` | Oui |

Message d'AWS au hub, version 2 : deux champs de plus, `session` (`origin_jti`) et `connecteLe` (`auth_time`), lus dans le jeton Cognito. Refus nouveaux : 401 `acces_revoque`, 409 `dernier_administrateur`.

### AD-60 — Révoquer un téléphone coupe ses trois accès d'un coup
- **Binds:** E05-REQ-32, 60, 63, INV-3, E06 AD-46
- **Prevents:** un téléphone « révoqué » qui ouvre encore les volets par AWS ou reçoit encore les alertes.
- **Rule:** Le hub marque le téléphone révoqué, ferme les sessions distantes liées à lui et efface son inscription aux notifications. Le fichier est écrit avant la réponse.
- **Rule:** La révocation est définitive. Pour revenir, le téléphone est appairé de nouveau, sous un nouvel identifiant.
- **Rule:** Seul un administrateur révoque. Il peut révoquer le téléphone qu'il tient, après une confirmation à l'écran (E06).

### AD-61 — Le hub reconnaît chaque session distante et peut la refuser
- **Binds:** E05-REQ-33, 60, 61, 62, E05-REQ-12, ADR-0024
- **Prevents:** l'heure pendant laquelle un jeton Cognito révoqué marche encore (limite notée en AD-6).
- **Rule:** L'API distante transmet `origin_jti` et `auth_time`. Elle refuse un jeton qui n'a pas ces champs. Elle ne garde rien et ne reçoit aucun droit sur les comptes.
- **Rule:** Le hub cherche la session à chaque requête, en mémoire. Première requête d'une session : il l'inscrit et l'écrit au journal. Révoquée, suspendue ou antérieure à `refuserAvant` : 401 `acces_revoque`, rien n'est exécuté.
- **Rule:** Une session quitte la liste 31 jours après son ouverture : Cognito ne la renouvelle pas au-delà de 30 jours.
- **Rule:** L'accès des invités ne change pas : il a déjà sa liste (E07 AD-4).

| Critère | **A. Le hub refuse la session (retenu)** | B. Révoquer dans Cognito | C. Liste des révocations dans AWS |
| --- | --- | --- | --- |
| Effet | Requête suivante | 1 h au plus | Requête suivante |
| Couper un seul appareil | Oui | Non : toute la personne, sauf avec le jeton du téléphone perdu | Oui |
| Droits donnés à une fonction AWS | Aucun | Déconnecter les comptes | Écrire dans une base |
| Ressource AWS de plus | Aucune | Aucune | Une table |
| À construire | Moyen | Faible | Fort |

### AD-62 — Le téléphone se déclare, et une session inconnue se voit
- **Binds:** E05-REQ-60, 61, 62
- **Prevents:** une session qu'on ne saurait pas rattacher au téléphone perdu.
- **Rule:** Après la connexion Google, l'application lie sa session à son téléphone par `PUT /sessions/courante`. Le hub vérifie que le téléphone est actif et appartient à la même personne. Un lien fait ne se change pas.
- **Rule:** Une session ouverte dans un navigateur, tablette comprise tant qu'elle passe par Google (AD-56), n'est liée à aucun appareil : la page donne un repère, par exemple « Chrome sur Windows ».
- **Limite :** un voleur qui se reconnecte avec le compte Google ouvre une session neuve, sans lien. Elle apparaît dans la liste et au journal, et se ferme de la même façon. S'il recommence, l'administrateur suspend la personne.

### AD-63 — Suspendre une personne, dans NestorIA
- **Binds:** E05-REQ-34, 65, ADR-0021
- **Prevents:** une fonction AWS qui surveille les comptes, pour deux personnes.
- **Rule:** Le « compte désactivé » d'E05-REQ-34 est un profil suspendu dans NestorIA. Le hub révoque tous ses téléphones et toutes ses sessions, puis refuse à son nom toute nouvelle session, tout appairage et toute association d'un compte Google (AD-50, AD-55).
- **Rule:** « Rouvrir » permet de se reconnecter et d'appairer de nouveau. Tout jeton ou session d'avant la réouverture reste refusé, accès provisoires compris.
- **Rule:** Le dernier administrateur qui a un accès distant ne peut pas être suspendu : 409 `dernier_administrateur`. Aujourd'hui, c'est le profil `adulte-v`. Le profil de la tablette (AD-56), sans compte Google, ne compte pas.
- **Limite :** désactiver un compte directement dans la console de Cognito coupe l'accès distant en 1 h au plus, mais pas les téléphones de la maison. Le geste à faire est donc celui de NestorIA.

### AD-64 — Ce que devient une révocation après une panne
- **Binds:** INV-3, E01 AD-38
- **Prevents:** un téléphone révoqué qui revient avec une sauvegarde.
- **Rule:** `acces.json` entre dans la sauvegarde quotidienne, sans secret. `sauvegarde restaurer` y pose `refuserAvant` à l'heure de la restauration : chacun se reconnecte une fois avec Google.
- **Rule:** `appareils.json` n'est pas dans la sauvegarde (story 4) : une restauration ne ranime aucun téléphone. Après une perte de la carte SD, ils sont appairés de nouveau, comme le veut la nouvelle clé (ADR-0005).
- **Rule:** `acces.json` illisible : il est mis de côté, toute session antérieure est refusée et les logs disent de refaire les suspensions.

### AD-65 — Un ancien jeton rejoué révoque le téléphone et prévient
- **Binds:** E05-REQ-35, 66, INV-6
- **Prevents:** un jeton copié qui servirait en silence à côté du vrai téléphone.
- **Rule:** Quand un téléphone a utilisé son nouveau jeton, l'ancien n'est plus attendu. S'il revient, le hub applique AD-60 et ouvre l'alerte `jeton_rejoue`, de gravité « erreur », notifiée aux administrateurs.
- **Rule:** Un renouvellement dont la réponse s'est perdue n'est pas un rejeu : l'ancien jeton reste admis tant que le nouveau n'a pas servi, puis 1 minute pour les requêtes déjà parties (story 4).
- **Rule:** Le message ne nomme personne : « Un ancien accès a été présenté : le téléphone est révoqué. » L'alerte se ferme seule après 7 jours, ou quand la personne appaire de nouveau un téléphone.
- **Rule:** Au journal : une ligne par révocation, fermeture, suspension et réouverture, avec son auteur et son origine. Pour les requêtes d'un accès révoqué, une ligne par heure et par accès.

### AD-66 — Maison hors ligne : le dire, ne rien garder dans AWS
- **Binds:** E05-REQ-33, 64, AD-1
- **Prevents:** un écran qui annonce « révoqué » alors que rien n'est fait.
- **Rule:** Hub non connecté : l'API distante répond `hub_injoignable`, comme pour toute demande. L'application affiche « Pas encore révoqué », et l'administrateur recommence au retour de la maison.
- **Why:** tant que la maison est hors ligne, le téléphone perdu ne peut rien commander à distance. Il ne resterait que votre Wi-Fi, donc un téléphone présent chez vous.
- **Change E05-REQ-33**, qui demandait de garder la révocation jusqu'à la reconnexion. Choix de VinZ & Caro, 25/12/2026.

| Critère | **A. Refuser et recommencer (retenu)** | B. Garder la demande dans AWS |
| --- | --- | --- |
| Risque pendant la coupure | Téléphone perdu sur votre Wi-Fi seulement | Le même |
| Après la coupure | Un geste à refaire | Rien à faire |
| Liste des téléphones, maison hors ligne | Non affichée | À copier dans AWS |
| Nouveaux droits et messages dans AWS | Aucun | Message conservé, abonnement du hub, accusé |

### AD-67 — Le hub d'abord, AWS ensuite
- **Binds:** INV-7, E05-REQ-43
- **Prevents:** un accès à distance coupé entre deux déploiements.
- **Rule:** La CI met à jour le hub avant AWS. Le nouveau hub accepte un message sans `session` ; seule l'API distante écrit ces messages, un téléphone ne peut donc pas l'omettre.
- **Rule:** Livraison en une PR, après la story 4. Les écrans viennent avec la story 4 d'E06 ; d'ici là, Bruno suffit pour révoquer.
- **Retour arrière :** annuler la PR. Les téléphones révoqués le restent ; les sessions fermées et les suspensions ne sont plus appliquées tant que la PR est annulée.
- **Étapes humaines :** aucune. Coût AWS : inchangé.

### Partage avec les stories voisines

| Sujet | Story 4 d'E05 | Cette story | Story 4 d'E06 |
| --- | --- | --- | --- |
| Registre, appairage, renouvellement, liste des téléphones | Oui | — | — |
| Révocation, rejeu, sessions, suspension | — | Oui | — |
| Écrans, confirmation, effacement des accès dans un téléphone révoqué | — | — | Oui |
| Fin de l'accès provisoire par `jeton emettre` | Oui | — | Côté application |

Points convenus avec la conception de la story 4, validée le même jour : un jeton de téléphone absent du registre est refusé ; un compte Google associé donne le `sujet` du profil, et un compte inconnu est refusé par le hub.

**Limite jusqu'à la story 4 d'E06 :** les téléphones reliés aujourd'hui par l'accès provisoire ne sont pas au registre et ne se révoquent pas un par un sur le Wi-Fi. D'ici là, suspendre puis rouvrir la personne coupe aussi ces accès (AD-63). Pour l'unique administrateur, qui ne peut pas être suspendu, il faut encore recréer la clé du hub, comme aujourd'hui.

### Tests et recette de la story 5

- **Unitaires :** téléphone révoqué, session liée, notifications effacées ; ancien jeton avant et après le premier usage du nouveau ; dernier administrateur ; `refuserAvant` ; fichier illisible.
- **Intégration :** chaque route avec les trois rôles, en local et par le canal distant ; lien refusé vers le téléphone d'une autre personne ; relecture après redémarrage ; une ligne de journal par heure.
- **API distante :** `origin_jti` et `auth_time` transmis, jamais dans ses journaux ; jeton sans ces champs refusé.
- **Playwright :** par l'API, deux sessions d'une même personne ; l'une est fermée, l'autre continue.
- **Bruno :** une requête par route.
- **Réel :** un téléphone en 4G est révoqué depuis un ordinateur ; sa commande suivante est refusée, puis aussi sur le Wi-Fi.

### À vérifier au début du build de la story 5

- `origin_jti` reste le même après un renouvellement tournant. AWS l'écrit pour le renouvellement classique ; la page du renouvellement tournant dit seulement que le champ est ajouté. S'il changeait, le lien serait refait à chaque renouvellement et la conception serait à revoir.
- La passerelle AWS transmet bien `origin_jti` et `auth_time` à la fonction.
- L'APK en service, devant un 401 `acces_revoque` : il ne doit pas renouveler son jeton en boucle.

Sources lues le 25/12/2026 : [fin de session et révocation](https://docs.aws.amazon.com/cognito/latest/developerguide/token-revocation.html), [renouvellement tournant](https://docs.aws.amazon.com/cognito/latest/developerguide/amazon-cognito-user-pools-using-the-refresh-token.html), [`origin_jti`](https://repost.aws/knowledge-center/cognito-revoke-refresh-tokens).

### Vérification de conception de la story 5

- `architecture-hub` : un module `acces` (sessions et suspensions), appelé par `api` ; la révocation d'un téléphone reste dans le module de la story 4. À déclarer au build.
- `erd-modele` : les entités « session distante » et « suspension ».
- `architecture-globale` : rien de nouveau.
- Contrôle d'écart non lancé : aucun code n'est modifié.
- Au build : `openapi.yaml`, `contrat-distant.yaml`, `docs/hub/api.md`, `docs/hub/modele-donnees.md`, `docs/architecture/architecture.md` §7, wiki (« Téléphone perdu »).

### Questions de la story 5, tranchées par la validation du 25/12/2026

| Question | Décidé |
| --- | --- |
| Révoquer coupe-t-il aussi la session Google et les notifications ? | Oui, en un geste (AD-60) |
| Maison hors ligne : garder la demande dans AWS, ou recommencer ? | Recommencer (AD-66) |
| Qui peut révoquer ? | L'administrateur seul (AD-60) |

## Story 6 : conserver l'historique des mesures

> **Conception validée par VinZ & Caro le 25/12/2026.** Aucun code écrit. Leurs choix : MongoDB Atlas, écrit et lu par le hub, tout garder (pour l'IA notamment), lecture sur le web et la tablette seulement, rien pour les invités, pas de reprise de Domoticz. Décisions AD-70 à AD-78, [ADR-0025](../../../../../docs/architecture/adr/0025-historique-mongodb-atlas-tenu-par-le-hub.md). Fiche : [Conserver l'historique des mesures dans le cloud](../tickets/story-conserver-l-historique-des-mesures-dans-le-cloud.md), E05-REQ-36 à 38 et 70 à 77. Les graphes sont dans la story 7 d'E06.

### Ce que l'existant impose

| Constat (commit `fe6aa13`, compte Atlas lu le 25/12/2026) | Conséquence |
| --- | --- |
| Le hub ne garde que le dernier état connu (`etats.json`) | Rien à reprendre : l'historique commence à la mise en service |
| Les rôles vivent dans le hub (ADR-0021) ; AWS sait seulement qui peut entrer | Le hub décide qui lit l'historique (AD-70) |
| `ouvertures` relit l'état des capteurs chaque seconde, sans toucher aux passerelles | L'historique fait de même : aucune passerelle à modifier (AD-72) |
| Le compte Atlas a deux projets, chacun avec un cluster gratuit pour d'autres applications ; Atlas n'en permet qu'un par projet | Un nouveau projet Atlas « NestorIA », avec ses propres accès (AD-71) |
| Le cluster gratuit offre 0,5 Go, index compris, données comptées sans compression | Un document par jour et par mesure, pas un par point (AD-71) |
| Il n'a ni lien privé, ni sauvegarde garantie | Accès limité à l'adresse de la maison (AD-77) ; perte possible assumée (AD-71) |

### Vue d'ensemble

```mermaid
flowchart LR
  W[Web et tablette]
  subgraph AWS["AWS, sans changement"]
    L[API distante]
  end
  subgraph Maison
    R[Routes de l'API locale<br/>rôle vérifié ici]
    H[Paquet historique<br/>relève, garde, envoie, résume]
  end
  M[(MongoDB Atlas<br/>projet NestorIA)]
  W --> L -->|relais existant| R --> H
  W -.->|accès local, à venir| R
  H ==>|connexion sortante chiffrée| M
```

Aucun port ouvert, aucune ressource AWS de plus : le hub ouvre lui-même la connexion vers Atlas.

```mermaid
sequenceDiagram
  participant H as Hub
  participant M as MongoDB Atlas
  loop toutes les 5 minutes
    H->>M: points relevés
    M-->>H: écriture confirmée
    H->>H: ces points peuvent être oubliés
  end
  Note over H,M: internet coupé : le hub garde les points
  H->>M: au retour, les points en attente, par paquets
```

### Contrat de lecture

Une seule route, `GET /api/v1/historique`, servie par le hub en local et relayée à distance comme les autres (AD-19).

```http
GET /api/v1/historique?series=01a29939-….temperature,01a29940-….temperature&periode=semaine&date=2026-12-24
```

```json
{ "periode": "semaine", "de": "2026-12-20T23:00:00Z", "a": "2026-12-27T23:00:00Z", "pas": "PT1H",
  "debuts": ["2026-12-20T23:00:00Z", "2026-12-21T00:00:00Z", "2026-12-21T01:00:00Z"],
  "series": [ { "serie": "01a29939-….temperature", "unite": "celsius", "premiere": "2026-12-21T00:02:00Z",
                "moy": [null, 19.4, 19.3], "min": [null, 19.2, 19.2], "max": [null, 19.7, 19.4] } ] }
```

| Champ | Valeurs possibles |
| --- | --- |
| `series` (demande) | 1 à 8 séries, séparées par des virgules (le chemin relayé est limité à 512 caractères) |
| `<uuid>.<capacite>` | `temperature`, `humidite`, `consigne`, `marche`, `niveau`, `position` (volet), `ouvert` (volet, capteur d'ouverture) |
| `raspberry_pi.<champ>` | `temperatureC`, `processeurPct`, `memoirePct`, `disquePct` |
| `periode` | `jour`, `semaine` (du lundi au dimanche), `mois`, `annee` |
| `date` | `AAAA-MM-JJ`, un jour quelconque de la période, à l'heure de Paris |
| `de`, `a` | Bornes calendaires de la période, en UTC, même si elle est en cours |
| `pas` | `PT10M` (jour), `PT1H` (semaine), `PT3H` (mois), `P1D` (année). Facultatif dans la demande : seul `PT10M` avec `semaine` est admis, pour 4 séries au plus ; la réponse n'a alors ni `min` ni `max` |
| `debuts` | Début de chaque intervalle, en UTC ; s'arrête à maintenant pour une période en cours |
| `unite` | `celsius`, `pourcent`, `proportion` (booléens) |
| `premiere` | Première mesure connue de la série ; `null` si aucune |
| `moy`, `min`, `max` | Même longueur que `debuts`. `null` : pas de donnée. Pour un booléen, `moy` est la part du temps ouvert ou allumé, de 0 à 1 |
| `nombre` | Séries `marche` et `ouvert` seulement : passages de 0 à 1 dans l'intervalle ; `null` sans donnée. Les répétitions horaires ne comptent pas |

| Statut | `motif` | Cas |
| --- | --- | --- |
| 400 | `requete_invalide` | Période, date ou forme illisible ; date future ; plus de 8 séries ; `pas` non admis |
| 403 | `role_insuffisant` | Invité ; ou série `raspberry_pi` pour un utilisateur |
| 422 | `serie_inconnue` | Équipement ou capacité absents de la configuration |
| 503 | `historique_injoignable` | Atlas injoignable, muet depuis 6 s, ou historique non réglé |

### Données

Un document par mesure et par jour (UTC), dans la collection `mesures` de la base `nestor-ia` :

```json
{ "_id": "01a29939-….temperature|2026-12-25",
  "jour": "2026-12-25T00:00:00Z",
  "p": { "0": 19.4, "300000": 19.3, "7200000": null } }
```

| Champ | Valeurs possibles |
| --- | --- |
| `_id` | Série et jour, unique ; sert aussi à lire une période dans l'ordre |
| `jour` | Date, support de l'effacement automatique |
| `p` | Un champ par point : millisecondes depuis minuit UTC. Nombre ; 0 ou 1 pour un booléen ; `null` : mesure inconnue à partir de là |

| Objet | Changement |
| --- | --- |
| Projet Atlas « NestorIA » | Cluster gratuit en Europe ; utilisateur `hub`, lecture et écriture sur la seule base `nestor-ia` |
| Variable Portainer `NESTOR_IA_HISTORIQUE_URL` | Adresse Atlas avec le mot de passe. **Secret.** Vide : pas d'historique ; illisible : le hub refuse de démarrer |
| `/donnees/historique.jsonl`, droits 0600 | Points pas encore acceptés par Atlas ; 30 jours au plus, environ 10 Mo. Hors de la sauvegarde du NAS |
| Mesure technique `historique` | `normale`, `injoignable` ; absente si l'historique n'est pas réglé |
| Alerte `historique_en_retard` | Gravité `alerte`, `cible` : `{ genre: mesure, id: historique }` |
| `config/*.yaml`, `deploy/aws/` | Aucun changement |

Retour arrière : une version antérieure du hub ignore le fichier, la variable, la mesure et l'alerte. Les données restent dans Atlas.

### AD-70 — Le hub écrit et lit l'historique lui-même
- **Binds:** E05-REQ-37, 72, 76, ADR-0021, [ADR-0025](../../../../../docs/architecture/adr/0025-historique-mongodb-atlas-tenu-par-le-hub.md)
- **Prevents:** une base ouverte à tout internet, et des rôles recopiés dans AWS.
- **Rule:** L'application ne connaît que la route du hub. Le hub vérifie le rôle, lit Atlas et rend la courbe. L'API distante relaie sans connaître la route (AD-19).
- **Rule:** Rôle minimal `utilisateur` ; les séries `raspberry_pi` sont réservées à l'administrateur ; rien pour un invité. La route est ouverte à distance.
- **Rule:** « Web et tablette seulement » est tenu par l'application, qui n'a pas l'écran sur téléphone (E06, story 7). Le hub ne distingue pas un téléphone d'une tablette.

| Critère | **A. Le hub parle à Atlas** | B. Une fonction AWS parle à Atlas |
| --- | --- | --- |
| Adresses admises par Atlas | Celle de la maison | Toutes : une fonction n'a pas d'adresse fixe |
| Pièces à ajouter | Un paquet du hub | Fonction, règle, droits AWS et un paquet du hub |
| Rôles | Ceux du hub | À recopier dans AWS |
| AWS en panne | L'historique s'écrit | Rien ne s'écrit |
| Maison hors ligne | Illisible | Lisible |

- **Limite:** une bibliothèque de plus dans le hub, le pilote officiel `go.mongodb.org/mongo-driver/v2` (v2.11.0). Sa mémoire sur le Raspberry Pi 3 est à mesurer.

### AD-71 — Un cluster gratuit, un document par jour
- **Binds:** E05-REQ-36, 74, contre-mesure de coût
- **Prevents:** les 0,5 Go gratuits remplis en deux ou trois ans.
- **Rule:** Un nouveau projet Atlas, séparé de ceux qui servent à vos autres applications : ni les mêmes accès, ni la même place.
- **Rule:** Le hub ajoute ses points au document du jour. Renvoyer un point réécrit le même champ : aucun doublon.

| Critère | **A. Un document par jour** | B. Un document par point | C. Collection « time series » |
| --- | --- | --- | --- |
| Place par an (calcul, hypothèse haute) | environ 45 Mo | environ 200 Mo | Non mesurée |
| Renvoi sans doublon | Oui | Oui | Non : ni mise à jour d'un point, ni « upsert » |
| Lire un an d'une mesure | 366 documents | Environ 50 000 | Environ 50 000 |

- **Limite:** Atlas ne garantit aucune sauvegarde sur l'offre gratuite. Un cluster perdu, c'est l'historique perdu ; la maison, elle, continue de marcher.
- **Limite:** Atlas met en pause un cluster gratuit resté 30 jours sans connexion. Le hub, connecté en permanence, l'évite.

### AD-72 — Ce qui est gardé
- **Binds:** E05-REQ-36, 12
- **Prevents:** des milliers de points inutiles, ou une ouverture brève manquée.
- **Rule:** Le hub lit les états chaque seconde. Lumières, volets, ouvertures et consigne : un point à chaque changement, un volet seulement une fois arrêté.
- **Rule:** Température, humidité et Raspberry Pi : un point toutes les 5 minutes au plus, s'il a changé.
- **Rule:** Ni présence, ni mode, ni phase, ni auteur d'une commande. Atlas reçoit l'identifiant des équipements, jamais leur nom.
- **À savoir :** l'heure des ouvertures et des lumières, gardée des années, dit quand la maison est occupée. C'est la première donnée de la maison conservée hors de chez vous.
- **Pour l'IA (E10) :** qui a agi, habitant ou scénario, est déjà dans le journal du hub, sauvegardé sur le NAS. Rien n'est perdu à ne pas le copier ici.
- **Écarté pour l'instant :** le régime du thermostat et la disponibilité des appareils du réseau, qui ne sont pas des nombres ; Linky, qui viendra avec E08 dans la même base.
- **Rule:** Tant que l'horloge du Pi n'est pas sûre, rien n'est relevé : un point mal daté fausserait la courbe pour toujours.

### AD-73 — Un trou se voit, une valeur stable aussi
- **Binds:** E05-REQ-70, 73, E06-REQ-34
- **Prevents:** une ligne droite trompeuse pendant que le hub était arrêté.
- **Rule:** Une valeur qui ne change pas est répétée toutes les heures. Un équipement devenu injoignable donne tout de suite un point `null`.
- **Rule:** À la lecture, un point vaut jusqu'au suivant, 2 heures au plus. Au-delà, l'intervalle est `null`.
- **Rule:** Un capteur de climat muet depuis 3 heures compte comme sans donnée. L'alerte `equipement_muet` garde son propre délai de 24 heures.
- **Limite:** un arrêt du hub de moins de 2 heures ne se voit pas : la dernière valeur est prolongée.

### AD-74 — Le hub garde chaque point jusqu'à la confirmation d'Atlas
- **Binds:** E05-REQ-38, 74, INV-1
- **Prevents:** un trou parce qu'internet ou Atlas a manqué quelques minutes.
- **Rule:** Le hub envoie ses points toutes les 5 minutes et ne les oublie qu'une fois l'écriture confirmée par la majorité des serveurs du cluster. En cas d'échec, il réessaie avec un délai croissant, 1 heure au plus.
- **Rule:** En temps normal, tout reste en mémoire. Un point non confirmé depuis 15 minutes est écrit sur la carte SD, par paquets. À l'arrêt du hub, tout ce qui attend est écrit.
- **Rule:** Au-delà de 30 jours d'attente, les points les plus anciens sont abandonnés, avec une ligne d'erreur dans les logs.
- **Rule:** L'historique ne retarde jamais une commande ni le démarrage du hub. Au rattrapage : un paquet à la fois, un par seconde au plus, sous la limite d'Atlas (100 opérations par seconde).
- **Limite:** une coupure de courant brutale peut perdre 15 minutes au plus.

### AD-75 — Le hub résume, l'écran dessine
- **Binds:** E05-REQ-37, 71
- **Prevents:** une année de points bruts envoyée à une tablette.
- **Rule:** Le hub calcule moyenne, minimum et maximum par intervalle. La moyenne compte la durée de chaque valeur, car les points ne sont pas réguliers.
- **Rule:** Les jours, semaines et mois suivent l'heure de Paris, prise dans `phases.yaml`. Les intervalles se comptent depuis minuit : un jour de changement d'heure a 23 ou 25 heures.
- **Rule:** La réponse reste sous les 100 ko de la liaison distante : 8 séries d'un an font environ 50 ko, 4 séries d'une semaine par 10 minutes environ 65 ko (calcul).
- **Rule:** Une seule lecture d'historique à la fois sur le Pi ; les autres attendent leur tour, dans la limite de 6 s.
- **Risque :** une année de 8 séries demande près de 3 000 documents, soit 10 Mo environ à lire par le Raspberry Pi 3. À mesurer au début du build ; au-delà de 3 s, le hub écrira aussi un résumé dans le document de chaque jour.

### AD-76 — Cinq ans, puis effacement automatique
- **Binds:** E05-REQ-75
- **Prevents:** les habitudes de la maison gardées sans fin.
- **Rule:** Un index sur `jour` fait effacer par Atlas chaque document de plus de 5 ans.
- **Why:** cinq hivers à comparer, et des années de données pour l'IA, dans environ 230 Mo sur 500 (calcul).
- **À savoir :** la durée se change d'un seul réglage de l'index, dans les deux sens. L'effacement, lui, est définitif.

### AD-77 — Facultatif, et fermé au reste du monde
- **Binds:** INV-2, INV-3, E05-REQ-12
- **Prevents:** les habitudes de la maison lisibles avec un mot de passe volé.
- **Rule:** Atlas n'admet que l'adresse internet de la maison. Jamais `0.0.0.0/0`.
- **Rule:** L'adresse d'Atlas et son mot de passe sont dans Portainer seulement ; ni les logs, ni une erreur, ni l'API ne les citent.
- **Rule:** Sans la variable, le hub fonctionne comme aujourd'hui. La PR peut donc être fusionnée avant qu'Atlas soit prêt.
- **Limite:** si l'adresse de la maison change, l'écriture s'arrête. Le hub garde 30 jours de points et l'alerte d'AD-78 le signale.
- **Pour plus tard :** l'IA lira par son propre compte Atlas, en lecture seule, à concevoir avec E10.

### AD-78 — L'historique se surveille lui-même
- **Binds:** E05-REQ-77, E01 AD-39
- **Prevents:** découvrir dans six mois que rien n'était gardé.
- **Rule:** La mesure `historique` est `injoignable` quand un point attend depuis plus de 15 minutes.
- **Rule:** L'alerte `historique_en_retard` s'ouvre après 24 heures d'attente si internet marche, et se résout quand tout est envoyé. Internet coupé, `internet_coupe` suffit.

### Coût et place

**0 $ par mois** : le cluster gratuit suffit, et AWS ne reçoit rien de plus que les lectures à distance, soit quelques centimes. Hypothèse haute, non mesurée : 40 séries et 5 000 points par jour.

| Limite du cluster gratuit | Usage prévu |
| --- | --- |
| 0,5 Go, index compris | environ 45 Mo par an, 230 Mo après 5 ans |
| 100 opérations par seconde | 40 toutes les 5 minutes, au plus |
| 10 Go lus par semaine | environ 10 Mo pour le plus gros graphe |

La place réelle sera relevée après une semaine. Au-delà de 400 Mo, on raccourcit la durée ou on passe à une offre payante : ce sera votre choix.

### Livraison et étapes humaines

1. Une seule PR, dans le hub : le Pi se met à jour seul, sans effet tant que la variable est vide.
2. **VinZ, dans Atlas**, quand vous voulez : créer le projet « NestorIA », un cluster gratuit en Europe (vos deux clusters sont à Francfort), l'utilisateur `hub` limité à la base `nestor-ia`, et admettre l'adresse internet de la maison.
3. **VinZ, dans Portainer :** régler `NESTOR_IA_HISTORIQUE_URL`, redéployer. L'historique commence là.
4. Wiki : ces étapes, la durée de conservation, comment effacer.

Une session d'agent ne crée rien dans Atlas et ne manipule pas ce mot de passe.

### Tests et recette de la story 6

- **Go, hub :** un point par changement, cadence de 5 minutes, répétition d'une heure, point `null`, horloge non synchronisée ; coupure, redémarrage pendant la coupure, renvoi des mêmes points, limite de 30 jours ; rôles et refus de la route.
- **Go, résumés :** moyenne pondérée, trous, jours de 23 et 25 heures, booléens, nombre de passages.
- **Secret :** l'adresse d'Atlas n'apparaît dans aucun log ni aucune erreur.
- **Pile sans internet :** un vrai serveur MongoDB, image officielle épinglée, dans la pile de tests seulement. Route dans `openapi.yaml`, Bruno, test d'intégration ; Playwright avec les écrans d'E06.
- **Recette :** une semaine de température du salon, avec une coupure d'internet provoquée de 2 heures et un redémarrage du hub pendant cette coupure ; comparaison avec la courbe de Domoticz.

### Vérification de conception de la story 6

- Archify, à modifier après validation. `architecture-hub` : un module `historique`, vers `modele` et `alertes`, et l'acteur externe MongoDB Atlas ; `api` lit par une fonction donnée par le programme principal ; aucun lien vers `distant`. `architecture-globale` : Atlas. `erd-modele` : le document d'historique, une mesure et une alerte.
- Contrôle d'écart non lancé : aucun code n'est modifié.

### À vérifier au début du build

- Mémoire du hub avec le pilote MongoDB, et délai d'une lecture d'un an, 8 séries, sur le Pi.
- L'adresse internet de la maison est fixe.
- Fréquence réelle des capteurs de climat : le délai de 3 heures d'AD-73 en dépend.

Sources lues le 25/12/2026 : [limites du cluster gratuit](https://www.mongodb.com/docs/atlas/reference/free-shared-limitations/), [limites des collections « time series »](https://www.mongodb.com/docs/manual/core/timeseries/timeseries-limitations/).

## Story 7 : présence par les téléphones appairés, adresse Google affichée

> **Conception validée par VinZ & Caro le 28/12/2026.** Décisions AD-80 à AD-84, [ADR-0027](../../../../../docs/architecture/adr/0027-presence-par-les-telephones-appaires.md).

**En bref.** Appairer un téléphone suffit pour qu'il compte dans la présence : `NESTOR_IA_TELEPHONES` disparaît. La Freebox reste le détecteur (Wi-Fi). La liste des téléphones montre l'adresse Google de la personne à la place de l'alias du profil.

```mermaid
sequenceDiagram
  participant T as Téléphone appairé
  participant H as Hub
  participant F as Freebox
  T->>H: échange ou renouvellement (HTTPS, Wi-Fi)
  H->>F: quelle adresse MAC porte cette IP ?
  F-->>H: adresse MAC
  H->>H: garde l'empreinte, rien d'autre
  loop toutes les 10 s
    H->>F: appareils en Wi-Fi
    H->>H: compare les empreintes, présents ou absents
  end
```

### AD-80 — Les téléphones de la présence sont ceux qui sont appairés
- **Binds:** E05-REQ-80, E01 AD-24, AD-25
- **Rule:** Comptent les téléphones reliés, non révoqués, d'un profil autre que la tablette. Ni la tablette, ni un navigateur, ni un invité.
- **Rule:** `NESTOR_IA_TELEPHONES` est retirée du code, de la pile et de la documentation, sans secours (choix de VinZ & Caro, 27/12/2026).
- **Écart temporaire :** tant que la variable reste déclarée, elle remplace les téléphones appairés. À retirer une fois ceux-ci reconnus.

### AD-81 — L'adresse MAC se relève sans action de la personne
- **Binds:** E05-REQ-81
- **Rule:** À l'échange du code, puis au plus une fois par jour à l'ouverture de l'application sur le Wi-Fi, le hub prend l'adresse IP de la requête du téléphone et lit son adresse MAC dans la Freebox (`lan/browser/pub`). Un téléphone déjà appairé n'est pas à refaire.
- **Rule:** Le hub ne garde qu'une empreinte HMAC-SHA-256, avec une clé tirée de `NESTOR_IA_CHIFFREMENT_CLE`, dans `appareils.json`, qui reste hors de la sauvegarde (AD-51) : après une restauration, les téléphones s'appairent de nouveau. Jamais l'adresse dans un fichier, l'API, le journal ou les logs. Accord de VinZ & Caro le 27/12/2026.
- **Rule:** Android garde la même adresse aléatoire pour un même réseau. Si elle change (réseau oublié, téléphone réinitialisé), le relevé suivant la remplace.
- **À prouver avant le reste :** derrière Docker, le hub voit bien l'adresse du téléphone, pas celle du pont. Sinon, l'application envoie son adresse Wi-Fi dans la requête.

### AD-82 — Sans certitude, la maison n'est pas « Absents »
- **Binds:** E05-REQ-82
- **Rule:** « Présents » dès qu'un téléphone compté est en Wi-Fi. « Absents » seulement si chaque profil adulte a au moins un téléphone compté avec une empreinte, et qu'aucun n'est en Wi-Fi. Sinon « inconnue », comme aujourd'hui sans liste.
- **Rule:** Les délais actuels (deux relevés) et la présence d'un invité ne changent pas.
- **Effet :** tant qu'un adulte n'est pas appairé, aucune automatisation d'absence ne part ; les Réglages disent qui manque.

| Critère | **A. « inconnue » tant qu'un adulte manque (retenu)** | B. Compter seulement les téléphones appairés |
| --- | --- | --- |
| Second adulte pas encore appairé, seul à la maison | Rien ne s'éteint ni ne baisse | La maison passe en « Absents » avec lui dedans |
| Maison vide pendant la transition | Pas détectée | Détectée si l'adulte appairé est parti |

### AD-83 — L'adresse Google à la place de l'alias
- **Binds:** E05-REQ-83
- **Rule:** Un appareil connecté à Google envoie son adresse au hub (`PUT /api/v1/profil/courriel`, local ou distant). Le hub la garde par personne dans `comptes.json`, donc dans la sauvegarde chiffrée. Jamais dans le journal ni les logs.
- **Rule:** `GET /appareils` et `GET /profils`, réservés à l'administrateur, la rendent ; l'application l'affiche à la place de l'alias, et l'alias tant qu'elle est inconnue.
- **Rule:** L'adresse est déclarée par l'application : elle ne sert qu'à l'affichage, jamais aux droits.
- **Change :** `comptes.json` disait « ni nom ni adresse ».

### AD-84 — Une livraison, dans l'ordre
- **Rule:** PR 1, hub et API distante : met à jour le Pi seule, rien à faire dans la console AWS. Avant sa fusion, appairer chaque téléphone adulte. PR 2, application : envoi de l'adresse et affichage, nouvel APK.
- **Retour arrière :** annuler la PR 1 et remettre la variable dans Portainer.

### Tests et recette de la story 7

- Unitaires : empreinte, IP inconnue de la Freebox, profil adulte sans téléphone, tablette exclue, révoqué exclu.
- Intégration, Bruno, Playwright : relevé avec la fausse Freebox (IP et MAC), route du courriel par rôle.
- Réel : les deux téléphones partis, la maison passe en « Absents » ; un seul rentre, « Présents ».

## Spine impact and deferred

Mis à jour au build, pas dans cette PR : `docs/hub/api.md`, `docs/hub/modele-donnees.md`, `docs/exploitation/deploiement.md`, `openapi.yaml` (nouvelles valeurs de mesure et d'alerte), `AGENTS.md`, l'index des ADR, `tickets.toml` de l'initiative si besoin, les diagrammes et le wiki.

Points partagés avec les autres stories en conception :

- Le paquet `commandes` (AD-4) servira aux scénarios d'E03 et aux volets d'E02. La première story qui en a besoin le crée ; les autres le réutilisent.
- La story 1.7 (PR 52, fusionnée) touche la confirmation deCONZ : la 5.1 part de ce code.

Suite de l'epic, à concevoir le moment venu : Google (2), état et groupes à distance (3), appairage et HTTPS local (4), révocation (5).

Supervision d'AWS, pour le synoptique technique demandé par VinZ & Caro le 22/12/2026. Validé le même jour : la story 1 ne change pas, la story 3 ajoute le reste (E05-REQ-39, 40), à concevoir avec elle. Tout rejoint la supervision technique commune : mêmes `mesures-techniques` et `alertes` du hub, même synoptique (E01 AD-42) :

| Composant | Story 1 | Story 3 |
| --- | --- | --- |
| Liaison du hub avec AWS | Mesure `acces_distant`, alerte `acces_distant_coupe` | — |
| API distante (API Gateway et Lambda) | — | Mesure et alerte sur ses erreurs |
| Connexion des comptes (Cognito) | — | Mesure et alerte si la connexion ne répond plus |
| Hub muet, vu d'AWS (report de la story 1.4) | — | Alerte envoyée par AWS, à étudier |
| Coût | Courriel du budget AWS | Affichage dans le synoptique, à étudier |

Contraintes pour la story 3 : forme commune d'E01 AD-39, aucun coût fixe, aucun port ouvert.

Laissé à `bmad-build` : noms des fichiers et des types, découpage des commits, format exact des logs.

## Assumptions

- Délai total sous 1 s au p95, démarrage à froid compris ; à mesurer.
- `SendDirectMessage` fonctionne à Paris : AWS l'annonce dans toutes les régions d'IoT Core et y publie un prix, mais l'outil de disponibilité régionale ne le connaît pas. À vérifier au premier déploiement.
- Le client Paho reçoit un message direct sans abonnement, par son gestionnaire par défaut ; à prouver par un test au début du build.
- 1 000 commandes par mois.

## Open questions

Tranchées par la validation du 22/12/2026, qui et par les réponses de VinZ & Caro du même jour.

| Question | Retenu |
| --- | --- |
| Avez-vous déjà un compte AWS à utiliser, avec d'autres projets dedans ? | Oui, région Paris ; le budget ne suit que NestorIA |
| Google dès la story 1, ou en story 2 ? | Story 2 : la 1 prouve d'abord la liaison et le délai |
| Quoi commander à distance pour commencer ? | Les lumières seulement ; les volets par une story, après E02 |
| Comment déclencher un déploiement AWS ? | À chaque fusion, avec le hub, seulement si la partie AWS a changé ; ni tag ni approbation (AD-9) |
| Les noms d'équipements et de pièces peuvent-ils passer par AWS ? | Oui. Aucun en story 1 ; utiles dès la story 3, pour afficher la maison de loin |
