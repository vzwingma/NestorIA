---
title: "Conception technique de l'essai de Muse en lecture seule (E09, story 4)"
template: arch-epic
status: accepted
created: "2027-01-01"
updated: "2027-01-02"
sources:
  - _bmad-output/initiative-nestor-ia/tickets/epic-assistant-ia/epic-assistant-ia.md
  - docs/architecture/adr/0030-muse-par-un-mcp-en-lecture-seule.md
  - deploy/aws/distant.yaml
  - composants/cloud
---

# Conception technique de l'essai de Muse en lecture seule (E09, story 4)

> **Conception validée par VinZ & Caro le 01/01/2027**, avec moins de données que proposé : ni électricité, ni états techniques, ni alerte « maison vide ». Décisions AD-13 à AD-20, [ADR-0030](../../../../../docs/architecture/adr/0030-muse-par-un-mcp-en-lecture-seule.md).

**En bref.** Vous posez une question à Muse dans WhatsApp. Muse interroge NestorIA par une nouvelle porte dans AWS, qui ne sait que lire. Chaque adulte la connecte une fois avec son compte Google. Le hub n'est pas modifié et rien ne peut bouger dans la maison. L'essai dure une semaine et ne coûte rien de plus.

## Constats

| Constat (01/01/2027) | Conséquence |
| --- | --- |
| Deux éditeurs publient l'adresse de retour de Muse, et l'un d'eux un client OAuth déclaré à l'avance | Un client Cognito réservé à Muse, sans inscription ouverte (AD-14) |
| API Gateway contrôle `aud`, ou `client_id` si `aud` est absent | Un jeton de Muse n'ouvre pas l'API de l'application, et inversement (AD-14) |
| Le SDK Go officiel de MCP accepte les versions du protocole de 2024-11-05 à 2026-07-28, sans session | Aucun état gardé dans AWS (AD-13) |
| Les droits de déploiement couvrent déjà les clients Cognito, les routes et les fonctions `nestor-ia-*` | La pile d'amorçage ne devrait pas changer |
| La coupure d'une session distante (story 5.5) n'est pas construite | Un interrupteur propre à Muse (AD-18) |

## Vue d'ensemble

```mermaid
flowchart LR
  W[WhatsApp] <--> M[Muse<br/>serveurs de Meta]
  M -->|HTTPS, jeton de la personne| G[API Gateway<br/>contrôle du jeton]
  subgraph AWS
    G --> F[Fonction nestor-ia-mcp<br/>1 lecture, filtre]
    C[Cognito<br/>client réservé à Muse]
  end
  F <-->|IoT Core, canal existant| H[Hub<br/>inchangé]
  M -.->|connexion, une fois| C
  C -.-> O[Compte Google]
```

```mermaid
sequenceDiagram
  participant P as Personne
  participant M as Muse
  participant A as NestorIA dans AWS
  participant H as Hub
  P->>M: « une fenêtre est restée ouverte ? »
  M->>A: lire_maison
  A->>A: jeton, compte admis
  A->>H: GET /api/v1/maison
  H-->>A: état de la maison
  A->>A: garde seulement les champs admis
  A-->>M: équipements et alertes de la maison
  M-->>P: « Oui, celle de la chambre A »
```

## Décisions

### AD-13 — Une porte à part, dans l'accès distant existant
- **Binds:** E09-REQ-14, 19, INV-2, ADR-0030
- **Prevents:** un port ouvert à la maison, ou une panne de Muse qui toucherait l'application.
- **Rule:** Une fonction `nestor-ia-mcp`, derrière une API réservée, sur la route `/mcp`. L'API de l'application n'est pas modifiée. La fonction a son propre rôle : parler au hub et écrire ses logs, rien d'autre.
- **Rule:** SDK Go officiel, transport HTTP sans session, réponses JSON. La fonction ne garde rien.
- **Rule:** Le hub répond sous 10 secondes, comme pour l'application. S'il est absent, Muse reçoit « la maison ne répond pas », jamais une ancienne valeur.

### AD-14 — Chacun se connecte avec son compte
- **Binds:** E09-REQ-16, INV-3, ADR-0013
- **Prevents:** une clé unique, partagée, qui ne dirait pas qui demande.
- **Rule:** Un client Cognito réservé à Muse, public, avec PKCE. Il n'accepte que les deux adresses de retour connues, `muse.ai` et `agent.meta.ai`. Aucun secret à recopier.
- **Rule:** Il ne peut demander qu'un nouveau droit, `nestor-ia/lire`. Ce droit n'ouvre que `/mcp`, et le jeton de l'application n'ouvre pas `/mcp`.
- **Rule:** Il faut être dans le groupe des adultes et avoir un profil dans le hub. Un invité n'a pas de compte, donc pas d'accès.
- **Change :** le jeton de Muse ne porte pas les groupes. La fonction les demande à Cognito à chaque requête (VinZ & Caro, 02/01/2027).
- **Rule:** La connexion dure 30 jours. Le jeton de renouvellement n'est pas changé à chaque usage, pour éviter les déconnexions constatées par d'autres.

### AD-15 — Un outil, en lecture
- **Binds:** E09-REQ-14, 15, INV-4
- **Prevents:** une action par erreur, par ruse ou par un message piégé.

| Outil | Ce qu'il rend | Lecture du hub |
| --- | --- | --- |
| `lire_maison`, sans argument | Lumières, volets, fenêtres et porte, températures, chauffage, alertes en cours de la maison | `/api/v1/maison` |

- **Rule:** Ce chemin est écrit dans la fonction, avec la seule méthode `GET`. Muse ne peut en fournir aucun autre.
- **Rule:** Trois alertes sont transmises : ouverture oubliée, équipement qui ne répond plus, pile faible. La fonction écrit elle-même la phrase, avec le nom de l'équipement.
- **Change :** VinZ & Caro ont retiré l'électricité et les états techniques (01/01/2027).
- **Rule:** L'outil est annoncé « lecture seule » à Muse, mais c'est NestorIA qui l'impose.

### AD-16 — Ce que Meta voit
- **Binds:** E09-REQ-17
- **Prevents:** de donner plus que nécessaire à un service extérieur.
- **Rule:** La fonction recopie une liste de champs admis. Un champ ajouté plus tard au hub reste caché par défaut.

| Transmis | Jamais transmis |
| --- | --- |
| Noms des pièces et des équipements, valeurs du tableau ci-dessus, heure de la dernière mesure | Électricité, humidité ; présence, mode, journal, invités, comptes, identifiants ; état du Pi, du NAS, de la Freebox et des passerelles |

- **Rule:** L'alerte d'ouverture « maison vide » n'est pas transmise : elle dirait à Meta que personne n'est là. Elle arrive toujours sur vos téléphones.
- **À savoir :** une lumière allumée ou une porte ouverte laisse parfois deviner si quelqu'un est là.
- **À savoir :** Meta garde vos échanges avec Muse. L'entraînement sur ces échanges est actif par défaut ; coupez-le avant l'essai.

### AD-17 — Chaque lecture laisse une trace
- **Binds:** E09-REQ-18, INV-6
- **Rule:** La fonction écrit l'heure, l'identifiant du compte, l'outil, le délai et le résultat, dans les logs d'AWS gardés 30 jours. Ni la question, ni la réponse n'y figurent.
- **Rule:** Aucune notification pour une lecture. L'autre adulte sera prévenu de chaque action, quand il y en aura.
- **Rule:** Les lectures ne vont pas au journal du hub, comme aujourd'hui pour l'application, pour ménager la carte SD.

### AD-18 — Un interrupteur
- **Binds:** E09-REQ-15, 16
- **Rule:** Une variable GitHub, `NESTOR_IA_MUSE`, vaut `oui` ou rien. Sans elle, ni route, ni fonction, ni client n'existent.
- **Rule:** La vider puis relancer le workflow Hub supprime tout l'accès. Retirer le connecteur dans Muse suffit pour un arrêt ordinaire.
- **Rule:** 2 demandes par seconde au plus, pour ne pas charger le hub.

### AD-19 — Une semaine, puis un choix
- **Binds:** OKR-6

| Question de l'essai | Pour continuer |
| --- | --- |
| Muse répond-il juste ? | Au moins 85 % de 20 questions réelles, sans reformuler |
| Depuis WhatsApp, et pour vous deux ? | Oui, sur les deux téléphones |
| La connexion tient-elle ? | Aucune reconnexion dans la semaine |
| Est-ce assez rapide ? | Réponse en moins de 30 secondes, le plus souvent |

- **Rule:** Si c'est concluant, les lumières font l'objet d'une nouvelle conception, puis les actions à confirmer dans l'application.
- **Rule:** Sinon, l'interrupteur est coupé et Signal avec Claude Haiku, déjà conçu, reprend.

### AD-20 — Si Muse refuse cette connexion
- **Binds:** E09-REQ-16
- **Rule:** Le premier essai réel porte sur la connexion seule. En cas d'échec, on revient vers vous avant tout autre choix.
- **Repli possible :** l'inscription automatique des clients par Cognito, ou une clé par personne saisie dans le coffre de Muse. Les deux sont moins strictes.

## Rôle plafonné de Muse (AD-21 à AD-24)

> **Validé par VinZ & Caro le 02/01/2027.** VinZ & Caro ont fixé : rôle « utilisateur », le même pour leurs deux Muse, commandes accordées par famille, obligatoire avant l'implémentation complète. [ADR-0032](../../../../../docs/architecture/adr/0032-muse-a-des-droits-plafonnes-par-le-hub.md).

**En bref.** Muse parle au hub par un sujet MQTT à lui. Tout ce qui arrive par ce sujet est traité comme un assistant : au plus « utilisateur », et seulement ce qui lui est accordé. Tablette, téléphone et web gardent leurs droits.

```mermaid
flowchart LR
  A[Application et web] --> F1[nestor-ia-api-distante] -->|sujet commandes| H[Hub<br/>rôle de la personne]
  M[Muse] --> F2[nestor-ia-mcp] -->|sujet assistant| H2[Hub<br/>plafond et droits accordés]
```

### AD-21 — Muse a son propre sujet
- **Binds:** E09-REQ-20, INV-3
- **Prevents:** qu'une erreur ou une faille de la fonction de Muse lui donne les droits de l'application.
- **Rule:** La fonction `nestor-ia-mcp` publie sur `nestor-ia/{hub}/assistant`. IAM lui interdit le sujet `commandes`.
- **Rule:** Le hub déduit « assistant » du sujet d'arrivée, jamais d'un champ du message.

### AD-22 — Le hub plafonne et n'ouvre que l'accordé
- **Binds:** E09-REQ-20
- **Rule:** Le rôle appliqué est le plus bas entre « utilisateur » et celui du profil de la personne.
- **Rule:** Le hub tient la liste des routes ouvertes à l'assistant. Aujourd'hui : `GET /api/v1/maison`, et rien d'autre, quoi que la fonction demande.
- **Rule:** Le journal note la personne, le rôle appliqué et le canal « ia », déjà connu du journal.

### AD-23 — Un droit par famille de commandes
- **Binds:** E09-REQ-21, INV-4
- **Rule:** `nestor-ia/lire` aujourd'hui. Puis `nestor-ia/lumieres`, `volets`, `chauffage`, `modes`, ajoutés chacun avec sa propre conception validée.
- **Rule:** Un droit se vérifie trois fois : Cognito le met dans le jeton, la fonction ne propose que les outils du jeton, le hub n'ouvre que les routes des droits transmis.
- **Rule:** Ajouter une famille demande de reconnecter Muse, donc un accord explicite de la personne.

### AD-24 — Livraison en deux fusions
- **Rule:** D'abord le hub, qui apprend le nouveau sujet. Puis AWS, une fois le hub à jour sur le Pi. Muse continue de lire entre les deux.
- **Rule:** La règle IoT du hub autorise le nouveau sujet ; aucune mise à jour de la pile d'amorçage.

**Limite :** le hub rend toute la maison à la fonction AWS, qui filtre (AD-16). Filtrer aussi dans le hub reste possible plus tard.

**Tests :** un compte administrateur par le sujet assistant reste « utilisateur » ; toute autre route ou méthode est refusée ; l'application n'est pas touchée ; IAM de la fonction limité au sujet assistant.

## Livraison et étapes humaines

| Étape | Qui |
| --- | --- |
| Code, tests et PR ; rien ne change tant que l'interrupteur est coupé | Claude |
| Mettre `NESTOR_IA_MUSE` à `oui` dans GitHub et relancer le workflow Hub | Vous |
| Couper l'entraînement dans les réglages de Muse | Chacun |
| Ajouter le connecteur dans Muse, avec l'adresse et l'identifiant affichés par le workflow, puis se connecter avec Google | Chacun |
| Poser une vingtaine de questions pendant une semaine, depuis WhatsApp | Vous deux |

Ajoutez le connecteur depuis le site de Muse, dans un navigateur : Google refuse souvent la connexion dans une page intégrée à une application. Tout peut se faire à distance.

## Coût

0 € de plus attendu : quelques centaines d'appels sur les services AWS déjà utilisés, et l'offre gratuite de Muse.

## Tests

- **Droits :** sans jeton, jeton de l'application sur `/mcp`, jeton de Muse sur `/api/v1`, compte hors du groupe, compte sans profil.
- **Lecture seule :** un seul outil listé ; aucune autre méthode ni autre chemin envoyés au hub, quels que soient les arguments.
- **Filtre :** une réponse complète du hub ressort sans présence, mode, alerte technique ni identifiant ; un champ inconnu est retiré.
- **Pannes :** hub absent, réponse lente ou illisible.
- **Protocole :** le client du SDK officiel liste et appelle les outils à travers la fonction.
- **Modèle AWS :** contrôle avec l'interrupteur à `oui` et vide.
- **Recette réelle :** connexion de chaque adulte, puis les questions de la semaine.

## Risques

| Risque | Parade |
| --- | --- |
| Muse n'accepte pas cette connexion, ou change d'adresse de retour | Vérifié en premier ; AD-20 |
| Un connecteur personnel ne répond pas depuis WhatsApp | Vérifié le premier jour ; un guide dit que oui, aucun texte de Meta lu |
| Un message piégé fait lire la maison à Muse et envoyer l'état ailleurs | Une lecture seulement, sans présence ; approbation à garder dans Muse pour les envois |
| Compte Meta volé | Lecture seule ; interrupteur |

## À vérifier au début du build

- Cognito, avec sa page de connexion actuelle, accepte le paramètre `resource` envoyé par les clients MCP.
- La fiche de découverte OAuth, publique et sans donnée de la maison, suffit à Muse pour trouver la page de connexion.
- La connexion Google du nouveau client passe par le portier sans changement.

## Vérification de conception

- Archify : `architecture-globale` recevra Muse et la fonction `nestor-ia-mcp` si l'essai est concluant, puisque tout peut disparaître avant. `architecture-hub` et `erd-modele` ne changent pas.
- Le contrôle d'écart porte sur `composants/hub`, que l'essai ne modifie pas.

Sources lues le 01/01/2027 : [client déclaré pour Muse (Kody)](https://kody.codes/docs/muse-chat), [adresse de retour (Nansen)](https://docs.nansen.ai/mcp/connectors/muse), [ajout depuis WhatsApp (AnythingMCP)](https://anythingmcp.com/guides/clients/muse), [réglage lecture seule (SealGate)](https://sealgate.ai/docs/connect-clients/muse), [autorisation MCP](https://modelcontextprotocol.io/specification/latest/basic/authorization), [contrôle des jetons par API Gateway](https://docs.aws.amazon.com/apigateway/latest/developerguide/http-api-jwt-authorizer.html), [SDK Go de MCP](https://github.com/modelcontextprotocol/go-sdk). Les guides sur Muse viennent d'éditeurs, pas de Meta.
