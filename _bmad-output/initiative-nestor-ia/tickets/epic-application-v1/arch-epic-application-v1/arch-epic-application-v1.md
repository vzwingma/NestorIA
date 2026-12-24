---
title: "Conception technique de l'epic E06 : application v1 (story 1 d'abord)"
template: arch-epic
status: accepted
created: "2026-12-23"
updated: "2026-12-23"
sources:
  - _bmad-output/initiative-nestor-ia/tickets/epic-application-v1/epic-application-v1.md
  - _bmad-output/initiative-nestor-ia/tickets/epic-application-v1/ux-epic-application-v1/EXPERIENCE.md
  - docs/architecture/architecture.md
  - docs/architecture/adr/0005-jetons-identite-emis-par-le-hub.md
  - docs/hub/api.md
  - composants/hub/internal/api/openapi.yaml
  - https://github.com/vzwingma/domotique-mobile
  - https://expo.dev/changelog/sdk-58
  - https://expo.dev/pricing
  - https://developer.android.com/privacy-and-security/local-network-permission
---

# Conception technique de l'epic E06 : application v1

> **Conception validée** (VinZ & Caro, 23/12/2026). Aucun code écrit : le build attend leur demande.

## Table of Contents

- [Context and inherited spine](#context-and-inherited-spine)
- [Codebase grounding](#codebase-grounding)
- [Vue d'ensemble](#vue-densemble)
- [Story seam contracts](#story-seam-contracts)
- [Data schema and migrations](#data-schema-and-migrations)
- [Component and state flows](#component-and-state-flows)
- [Invariants and decisions](#invariants-and-decisions) : AD-1 à AD-13
- [Déploiement](#déploiement)
- [Tests et recette](#tests-et-recette)
- [Stack](#stack)
- [Vérification de conception](#vérification-de-conception)
- [Spine impact and deferred](#spine-impact-and-deferred)
- [Assumptions](#assumptions)
- [Questions tranchées par la validation du 23/12/2026](#questions-tranchées-par-la-validation-du-23122026)

## Context and inherited spine

- Epic : [La famille voit et pilote la maison](../epic-application-v1.md) (E06, CAP-5, CAP-7, CAP-8). Story détaillée : [Voir et piloter la maison sur le Wi-Fi](../tickets/story-voir-et-piloter-la-maison-sur-le-wifi.md), E06-REQ-01 à 18, 35 et 40. Les stories 2 à 8 auront leur section avant leur build.
- Ergonomie : [EXPERIENCE.md](../ux-epic-application-v1/EXPERIENCE.md) et [DESIGN.md](../ux-epic-application-v1/DESIGN.md).
- Invariants : local d'abord (INV-1), identité obligatoire (INV-3), journal complet (INV-6).
- Les décisions se citent « E06 AD-1 ». Celles du hub se citent « E01 AD-n ».

## Codebase grounding

| Constat | Conséquence |
| --- | --- |
| L'API locale donne déjà pièces, équipements, groupes, statuts, mesures techniques, alertes, supervision et configuration | La story 1 ajoute deux routes, le profil (AD-10) et la version du hub (AD-13), un champ aux pièces (AD-11) et un champ aux alertes (AD-12) |
| Une alerte a un `type` et un `etat`, sans gravité | Le hub ajoute `gravite` (AD-12) |
| Le hub connaît sa version, mais aucune route ne la donne | Le hub ajoute `GET /api/v1/hub` (AD-13) |
| Une pièce a un `ordre`, aucune position ; un champ inconnu dans `pieces.yaml` fait refuser la configuration | Le champ `plan` s'ajoute au hub avant la configuration (AD-11) |
| Le contrat `openapi.yaml` est vérifié par la CI | Les types de l'application en sont générés (AD-2) |
| Une commande de lumière répond quand l'état est confirmé, celle d'un volet quand il part, avec `mouvement` | L'écran n'a pas à deviner un état (AD-4) |
| Le hub n'a pas de flux d'événements pour un client | L'application interroge le hub (AD-3) |
| « Coupée au mur » n'est donné que par `/api/v1/supervision/zigbee` | L'application le lit là (AD-3) |
| Un refus 401 est écrit au journal, sur la carte SD | L'application arrête d'interroger après un 401 (AD-5) |
| `nestor-ia-hub jeton emettre` crée un jeton de 90 jours, sans registre d'appareils | Base de l'accès provisoire, non révocable seul (AD-5) |
| L'API locale est en HTTP jusqu'à la story 5.4 | HTTP permis vers le hub seulement (AD-6) |
| `domotique-mobile` est en Expo, avec volets par paliers, tablette et EAS | Même famille technique (AD-1) ; ses réglages utiles sont repris, pas son lien avec Domoticz |

## Vue d'ensemble

```mermaid
flowchart LR
  subgraph Tel["Téléphone Android"]
    E[Écrans]
    C[Client de l'API<br/>types générés]
    S[Accès chiffré<br/>Keystore Android]
    D[Dernier état connu]
  end
  H[Hub<br/>API locale]
  E --> C
  C --> S
  C --> D
  C -->|Wi-Fi, HTTP + jeton| H
```

L'application ne parle qu'au hub. Elle ne contient ni règle de la maison, ni liste d'équipements, ni accès à deCONZ ou à Tydom.

## Story seam contracts

### Ce que l'application lit et envoie

| Route | Quand | Délai au plus |
| --- | --- | --- |
| `GET /equipements`, `/groupes`, `/pieces`, `/statuts`, `/alertes?etat=ouverte` | Ouverture, puis toutes les 5 s à l'écran | 3 s |
| `GET /equipements` | Chaque seconde pendant un `mouvement` de volet | 3 s |
| `GET /profil` | Ouverture | 3 s |
| `GET /hub` | Ouverture, puis à chaque retour en ligne | 3 s |
| `GET /supervision/zigbee` | Ouverture, puis toutes les 30 s | 3 s |
| `GET /alertes?etat=resolue` | Ouverture de l'onglet Alertes | 3 s |
| `POST /equipements/{id}/commandes`, `POST /groupes/{id}/commandes` | Un appui | 8 s |
| `PUT /statuts/mode`, `PUT /statuts/ete` | Un choix dans Réglages | 3 s |

Les 8 s couvrent les 5 s laissées à la box Tydom (E02 AD-5). Rien n'est demandé quand l'application est en arrière-plan.

### QR code d'accès provisoire

`nestor-ia-hub jeton emettre … --qr` affiche dans le terminal le jeton sous forme de QR code. Contenu : `nestor-ia:1:<jeton>`. Tout autre contenu est refusé. Sans `--qr`, la commande garde sa sortie actuelle, que l'on peut coller à la main.

### Refus traduits à l'écran

| Réponse | Ce que fait l'application |
| --- | --- |
| 401 | Efface l'accès, arrête toute requête, affiche « Relier ce téléphone » |
| 403 `role_insuffisant` | Phrase « Ce compte ne peut pas changer ce réglage. » |
| 409 `remplacee` | Relit l'état, sans message : une commande plus récente a gagné |
| 503, 504 | Relit l'état, affiche la cause |
| 207 | Affiche les membres qui n'ont pas suivi |
| Aucune réponse à une commande | Relit l'état ; dit que l'effet n'est pas connu |
| Deux lectures de suite sans réponse | État « maison injoignable » |

Un `motif` inconnu s'affiche avec une phrase générale. L'application accepte un champ nouveau, un type d'équipement nouveau et une valeur nouvelle sans planter.

## Data schema and migrations

| Donnée sur le téléphone | Où | Durée |
| --- | --- | --- |
| Jeton d'accès | Stockage chiffré par le Keystore Android (`expo-secure-store`) | Jusqu'à 90 jours, ou un 401 |
| Dernier état connu et son heure | Fichier privé de l'application | Remplacé à chaque lecture |
| Dernière couleur reçue du hub, `jaune` ou `bleu` | Fichier privé de l'application | Remplacée à chaque lecture du profil |
| 100 derniers délais mesurés | Fichier privé de l'application | Glissant |

Aucune donnée ne part vers un tiers : ni statistiques, ni rapport de plantage. La sauvegarde Android est désactivée pour l'application.

Côté hub, deux évolutions : la position des pièces et les profils.

| Champ de `pieces.yaml` et de `GET /pieces` | Valeurs | Obligatoire |
| --- | --- | --- |
| `plan.x`, `plan.y` | Coin haut gauche, entier de 0 à 100, en % de la largeur et de la hauteur du plan | Non, mais les quatre ensemble |
| `plan.largeur`, `plan.hauteur` | Entier de 1 à 100 ; la pièce ne sort pas du plan | Idem |

Valeurs de la maison, validées par VinZ & Caro le 23/12/2026 :

| Pièce | `x` | `y` | `largeur` | `hauteur` |
| --- | --- | --- | --- | --- |
| Salon | 0 | 0 | 42 | 59 |
| Chambre Bébé | 42 | 0 | 28 | 59 |
| Chambre Nous | 70 | 0 | 30 | 59 |
| Cuisine | 0 | 59 | 34 | 41 |
| Entrée | 34 | 59 | 31 | 41 |
| Salle de bain | 65 | 59 | 35 | 41 |

| Champ de `profils.yaml` | Valeurs | Obligatoire |
| --- | --- | --- |
| `id` | UUID | Oui |
| `alias` | Neutre, par exemple `adulte-v` | Non |
| `sujet` | Sujet des jetons de la personne, unique dans le fichier | Oui |
| `couleur` | `jaune` ou `bleu` | Oui |

Réponse de `GET /api/v1/profil` : `{ "id": "…", "alias": "adulte-v", "couleur": "bleu" }`. Fichier absent : aucun profil, le hub démarre. Aucune donnée en base, aucune migration.

## Component and state flows

```mermaid
stateDiagram-v2
  [*] --> SansAcces
  SansAcces --> Lecture: code scanné
  Lecture --> Connectee: réponse du hub
  Lecture --> Injoignable: pas de réponse
  Connectee --> Injoignable: 2 lectures sans réponse
  Injoignable --> Connectee: une lecture réussit
  Connectee --> SansAcces: 401
  Lecture --> SansAcces: 401
```

Une commande : appui, attente affichée, réponse du hub, état confirmé affiché. Une lecture partie avant la commande et arrivée après elle est ignorée, pour ne pas réafficher l'ancien état.

## Invariants and decisions

### AD-1 — Expo et React Native, pour Android et le web
- **Binds:** E06-REQ-01, 17, 25
- **Prevents:** deux applications à écrire et à maintenir, une par support.
- **Rule:** Une seule base TypeScript, dans `composants/app/`, produit l'APK et la version web.

| Critère | **A. Expo / React Native** | B. Site web installable (PWA) | C. Kotlin natif + site web |
| --- | --- | --- | --- |
| Android et web | Une base | Une base | Deux bases |
| HTTP vers le hub sur le Wi-Fi | Oui | Bloqué depuis un site en HTTPS | Oui |
| Jeton chiffré par Android | Oui | Non | Oui |
| Notifications (story 5) | Oui | Oui, moins maîtrisées | Oui |
| Déjà connu de vous | Oui, `domotique-mobile` | Non | Non |
| Entretien | Une montée de version Expo par an au moins | Faible | Fort |

Détail : [ADR-0014](../../../../../docs/architecture/adr/0014-application-expo-react-native.md).

### AD-2 — Le contrat du hub est la seule source des types
- **Binds:** E06-REQ-01, 16
- **Prevents:** une application qui casse sans bruit quand l'API change.
- **Rule:** Les types sont générés depuis `composants/hub/internal/api/openapi.yaml` et versionnés. La CI les régénère et échoue s'ils diffèrent.
- **Rule:** Aucune règle de la maison dans l'application. « Tout éteindre » et « Fermer les volets » sont les groupes d'alias `toutes-lumieres` et `tous-volets`. Sans le groupe, pas de bouton.

### AD-3 — Interroger le hub, pas de flux permanent
- **Binds:** E06-REQ-02, 05, 09
- **Prevents:** un nouveau canal à sécuriser et à maintenir dans le hub pour deux téléphones.
- **Rule:** Le rythme est celui du tableau ci-dessus. Une seule lecture de chaque route à la fois.
- **Limite:** un changement fait ailleurs se voit en 6 s au plus, pas à l'instant. Un flux d'événements reste possible plus tard, sans refaire les écrans.
- **Limite:** une lumière qui vient d'être coupée au mur peut s'afficher « Injoignable » 30 s avant « Coupée au mur ».

### AD-4 — Ne montrer que ce que le hub confirme
- **Binds:** E06-REQ-03, 05, 06, 07, 18, OKR-3
- **Prevents:** une tuile « éteinte » alors que la lampe est restée allumée.
- **Rule:** Pas d'affichage anticipé. Pendant l'attente, la tuile garde l'ancien état avec un indicateur.
- **Rule:** L'application ne renvoie jamais une commande d'elle-même.
- **Why:** la confirmation prend 18 ms au p95 sur le Pi : l'attente ne se voit pas dans le cas normal.

### AD-5 — Accès provisoire par QR code (validé par VinZ & Caro le 23/12/2026)
- **Binds:** E06-REQ-13, 14, INV-3
- **Prevents:** attendre la story 5.4 pour essayer l'application chez vous.
- **Rule:** Une personne lance `jeton emettre --qr` sur le hub, une fois par téléphone et par période de 90 jours. Le QR code ne s'affiche que dans ce terminal, jamais dans un journal.
- **Rule:** L'application n'enregistre l'accès qu'après une lecture réussie du hub. Après un 401, elle n'envoie plus rien avant un nouveau code.
- **Écart avec l'ADR-0005 :** ni registre d'appareils, ni renouvellement automatique, ni révocation d'un seul téléphone. Un téléphone perdu oblige à recréer la clé du hub, puis à relier les deux téléphones.
- **Fin :** la story 4 (après 5.4 et 5.5) supprime ce chemin de l'application.

| Critère | **A. QR code provisoire (retenu)** | B. Attendre l'appairage (5.4) |
| --- | --- | --- |
| Premier essai chez vous | Dès cette story | Après la conception et la construction de 5.4 |
| Échanges sur le Wi-Fi | En clair, comme l'API locale aujourd'hui | Chiffrés |
| Téléphone perdu | Nouvelle clé pour tous | Un seul téléphone retiré, après 5.5 |
| Travail jeté | Écran de scan gardé ; option `--qr` et règle HTTP retirées | Aucun |

### AD-6 — HTTP permis vers le hub, et vers lui seul
- **Binds:** E06-REQ-13, 15, INV-3
- **Prevents:** un jeton envoyé en clair à une autre adresse.
- **Rule:** L'adresse du hub est fixée à la construction de l'APK. La configuration réseau d'Android n'autorise le HTTP que vers cette adresse. Le QR code ne contient pas d'adresse et ne peut pas en changer.
- **Rule:** Sur Android 17, l'application demande l'accès au réseau local avant la première requête. Un refus a son propre message, distinct de « maison injoignable ».
- **Limite:** si l'adresse du hub change, il faut un nouvel APK. Elle doit donc être réservée dans la Freebox.
- **Limite:** quelqu'un déjà connecté à votre Wi-Fi pourrait lire le jeton. Même risque qu'aujourd'hui avec l'API locale ; la story 5.4 le supprime.

### AD-7 — Aucune dépendance à internet pour fonctionner
- **Binds:** E06-REQ-15, INV-1
- **Prevents:** un écran blanc quand la box perd internet.
- **Rule:** L'APK embarque tout : code, icônes, polices. Pas de mise à jour du code à distance (EAS Update) : une version installée est exactement celle qui a été construite.

### AD-8 — L'interface est testée dans un navigateur, contre la maison simulée
- **Binds:** E06-REQ-16
- **Prevents:** un parcours cassé découvert sur le téléphone.
- **Rule:** La CI exporte la version web et la sert dans la pile sans internet, avec un relais de `/api` vers le hub. Playwright y joue chaque parcours. Le hub n'autorise aucune autre origine.
- **Rule:** Ce relais et cette version web ne sont pas publiés en story 1.
- **Limite:** le scan, le Keystore, la règle HTTP et l'accès au réseau local n'existent pas dans un navigateur. Ils se vérifient sur un vrai téléphone, à la recette.

### AD-9 — APK construit par GitHub Actions, à la demande (révisé le 23/12/2026)
- **Binds:** E06-REQ-17
- **Prevents:** une construction bloquée par le quota d'un service tiers.
- **Rule:** Un workflow GitHub lancé à la main sur `main` construit l'APK avec Gradle et le joint à l'exécution. Aucun appel au service de construction d'Expo.
- **Rule:** La clé de signature vit dans les secrets GitHub ; sans secret, l'APK est signé avec la clé de test d'Android.
- **Rule:** L'identifiant Android est `io.github.vzwingma.nestor.ia`, différent de l'application actuelle : les deux cohabitent. Il ne change plus ensuite.
- **Alternative écartée :** EAS, choisi d'abord, puis abandonné faute de crédit (VinZ & Caro, 23/12/2026).

### AD-10 — La couleur appartient au profil, dans la configuration du hub (demandé par VinZ & Caro le 23/12/2026)
- **Binds:** E06-REQ-35, INV-3
- **Prevents:** une couleur à choisir sur chaque appareil, et différente d'un appareil à l'autre pour la même personne.
- **Rule:** `config/profils.yaml` associe un profil à une couleur. Le hub retrouve le profil par le sujet du jeton, qui désigne la personne (ADR-0005).
- **Rule:** `GET /api/v1/profil` renvoie le profil de l'appelant, jamais celui d'un autre. L'application la lit à l'ouverture et garde la dernière couleur reçue pour l'écran hors ligne.
- **Rule:** Sans profil pour ce sujet, le hub répond 200 sans couleur et l'application prend le jaune. Un profil ne donne aucun droit : le rôle reste dans le jeton.
- **Rule:** Le dépôt est public : le fichier ne contient ni nom, ni courriel, seulement un UUID, un alias neutre, un sujet opaque et une couleur.
- **Rule:** La couleur du bandeau vient de la phase lue dans `/api/v1/statuts`.
- **Limite:** changer de couleur demande une PR de configuration et une nouvelle image du hub.

### AD-11 — Le plan de l'appartement vient de la configuration du hub (validé par VinZ & Caro le 23/12/2026)
- **Binds:** E06-REQ-01, 16
- **Prevents:** un plan écrit dans l'application, à reconstruire et réinstaller sur chaque téléphone pour déplacer une pièce.
- **Rule:** La position de chaque pièce est dans `config/pieces.yaml`, champ facultatif `plan`. `GET /api/v1/pieces` la renvoie. L'application dessine des rectangles ; elle n'embarque ni image, ni nom de pièce.
- **Rule:** Le champ est un ajout : un client qui l'ignore marche comme avant. Le hub refuse au démarrage une position incomplète ou hors du plan.
- **Rule:** Une pièce sans `plan` reste visible, sous le plan.

| Critère | **A. Dans `config/pieces.yaml` (retenu)** | B. Écrit dans l'application | C. Image du plan |
| --- | --- | --- | --- |
| Déplacer une pièce | Une PR de configuration | Un nouvel APK par téléphone | Une nouvelle image et ses zones d'appui |
| Changement du hub | Un champ facultatif | Aucun | Aucun |
| Pièces colorées selon l'état | Oui | Oui | Difficile |
| Version web et synoptique « maison » | Même plan | À recopier | À recopier |

- **À savoir :** le dépôt est public, donc l'agencement des pièces le devient aussi, sans adresse ni dimension. La vue 3D de l'appartement est déjà publique dans le wiki domotique.
- **Limite :** des rectangles seulement ; le couloir et les rangements ne sont pas dessinés.

### AD-12 — Le hub donne la gravité de chaque alerte (filtre et classement validés par VinZ & Caro le 23/12/2026)
- **Binds:** E06-REQ-12, 43
- **Prevents:** un classement écrit dans l'application, à reprendre pour les notifications (story 5).
- **Rule:** Le hub déduit `gravite` du `type` et l'ajoute à chaque alerte de `GET /api/v1/alertes`, ouverte ou résolue. Rien n'est enregistré en plus.
- **Rule:** « Terminées » n'est pas une gravité : c'est l'`etat` `resolue`, déjà donné par l'API.
- **Rule:** Le filtre se fait dans l'application, sur les alertes déjà lues. Une gravité absente ou inconnue s'affiche comme une erreur.

| `gravite` | Sens | Types |
| --- | --- | --- |
| `erreur` | Quelque chose ne marche plus | `internet_coupe`, `freebox_muette`, `freebox_non_autorisee`, `passerelle_muette`, `tydom_non_autorisee`, `equipement_muet`, `equipement_injoignable`, `nas_injoignable`, `acces_distant_coupe`, `sauvegarde_en_echec` |
| `alerte` | Tout marche encore, à surveiller | `pile_faible`, `lien_faible`, `horloge_non_synchronisee`, `pi_memoire`, `pi_processeur`, `pi_temperature`, `pi_disque` |

### AD-13 — Le hub donne sa version par l'API (validé par VinZ & Caro le 23/12/2026)
- **Binds:** E06-REQ-17, 44
- **Prevents:** une version du hub devinée ou recopiée à la main dans l'application.
- **Rule:** `GET /api/v1/hub` renvoie `{ "version": "0.1.0-20261223-a0f63a65" }`, la version de l'image en service. La route demande un accès, comme les autres.
- **Rule:** L'application l'affiche sous la forme « Hub 0.1.0 du 23/12/2026 ». Une version d'une autre forme, comme `dev`, s'affiche telle quelle.
- **Rule:** « En ligne » ou « Hors ligne » vient des lectures de l'application (AD-3), jamais d'un champ du hub. La durée affichée est celle de la dernière lecture réussie.

### AD-14 — L'icône suit le profil (validé par VinZ & Caro le 23/12/2026)
- **Binds:** E06-REQ-45
- **Prevents:** deux applications à construire et à installer, une par couleur.
- **Rule:** Un seul APK embarque les deux icônes adaptatives, gilet jaune et gilet bleu. Le jaune est l'icône de départ : à l'installation, le téléphone ne connaît pas encore le profil.
- **Rule:** L'application change d'icône seulement quand la couleur reçue par AD-10 diffère de l'icône active, jamais à chaque ouverture. Un échec est sans effet sur le reste et ne s'affiche pas.
- **Rule:** Le portrait de la première connexion est jaune. Celui des réglages suit le profil.
- **Rule:** La version web garde l'icône jaune : une icône installée par le navigateur ne se change pas à coup sûr. Son portrait, lui, suit le profil.
- **Limite:** Android passe par un alias d'activité. Selon le lanceur, l'icône met quelques secondes à changer, et un raccourci déjà posé sur l'écran d'accueil peut être à replacer. À essayer sur les deux Samsung au début du build ; si le résultat est mauvais, une seule icône et le portrait par profil.
- **Module envisagé:** `expo-alternate-app-icons` 11.0.0 (Expo 53 ou plus, icônes adaptatives Android). Il ne parle pas de l'icône monochrome.

## Déploiement

| Emplacement | Contenu |
| --- | --- |
| `composants/app/` | Application Expo |
| `composants/hub/cmd/nestor-ia-hub/` | Option `--qr` de `jeton emettre` |
| `composants/hub/internal/`, `config/pieces.yaml`, `tests/config/` | Champ `plan` : lecture, contrôle, `GET /pieces`, `openapi.yaml`, Bruno, test d'intégration |
| `config/profils.yaml`, `tests/config/profils.yaml`, `composants/hub/internal/` | Profils et `GET /api/v1/profil`, avec les mêmes contrôles |
| `composants/hub/internal/api/` | `GET /api/v1/hub` : `openapi.yaml`, Bruno, test d'intégration |
| `composants/hub/internal/alertes/`, `internal/api/` | Champ `gravite` des alertes : `openapi.yaml`, Bruno, test d'intégration |
| `tests/playwright/` | Parcours de l'interface et relais de test |
| `.github/workflows/hub.yml` | Contrôles de l'application à chaque PR |
| `.github/workflows/application.yml` | Construction de l'APK, à la main |

**Étapes humaines**, à écrire dans le wiki au build :

1. Facultatif : créer une clé de signature et la mettre dans les secrets GitHub, avant la première installation.
2. Dans la Freebox : réserver l'adresse du Pi, si ce n'est pas fait.
3. Lancer le workflow Application, puis installer l'APK sur chaque téléphone.
4. Sur le Pi : lancer `jeton emettre --qr` avec le sujet de la personne, le même que dans `profils.yaml`, et scanner le code, une fois par téléphone.

Coût : 0 € (dépôt public). Retour arrière : installer l'APK précédent, ou rouvrir l'application actuelle.

## Tests et recette

- **Unitaires :** traduction des refus, paliers du curseur de volet, lecture du QR code, lecture tardive ignorée, champs inconnus acceptés.
- **Playwright :** les cas de la [fiche](../tickets/story-voir-et-piloter-la-maison-sur-le-wifi.md#verification), contre la maison simulée.
- **CI :** format, types, tests, vulnérabilités npm, types de l'API à jour. Sonar et Dependabot s'étendent à `composants/app`.
- **Recette sur les deux téléphones :** scan, internet coupé, Wi-Fi coupé, refus de l'accès au réseau local, 100 commandes mesurées.

## Stack

| Nom | Version (npm, 23/12/2026) | Usage |
| --- | --- | --- |
| `expo` | 58.1.5, React Native 0.88 | Base |
| `expo-router` | 58.1.2 | Écrans et onglets |
| `@tanstack/react-query` | 5.108.9 | Lecture périodique, une requête à la fois |
| `expo-secure-store` | 58.0.4 | Jeton chiffré |
| `expo-camera` | 58.0.15 | Scan du QR code |
| `react-native-svg` | 15.16.2 | Icônes |
| `expo-alternate-app-icons` | 11.0.0 | Icône selon le profil (AD-14) |
| `openapi-typescript` | 7.13.0 | Types de l'API, à la construction |

Versions React Native et modules : celles qu'Expo SDK 58 impose, à vérifier au début du build. Bibliothèque Go du QR code : à choisir au build, une seule, sans dépendance.

## Vérification de conception

- Archify, à modifier après validation : `architecture-globale` montre déjà l'application cible ; y préciser le lien local en HTTP provisoire. `architecture-hub` : aucun changement, l'option `--qr` reste dans la commande. `erd-modele` : champ `plan` à ajouter à la pièce, le profil, et la gravité de l'alerte.
- Graphify : `composants/app` entre dans le graphe au build.
- Contrôle d'écart non lancé : aucun code n'est modifié.

## Spine impact and deferred

Mis à jour au build, pas dans cette PR : `docs/architecture/architecture.md`, l'index des ADR, `docs/exploitation/deploiement.md`, `AGENTS.md` (commandes de `composants/app`, déploiement de l'APK), `sonar-project.properties`, `dependabot.yml`, les diagrammes et le wiki. Le `tickets.toml` de l'initiative doit aussi dire qu'E06 attend E02 (volets, chauffage) et E03 (phase, scénarios).

| Story | Point à concevoir |
| --- | --- |
| 2 | Formes des deux synoptiques ; le synoptique « maison » reprend le plan de l'accueil (AD-11) |
| 3 | Tablette : version web installée en plein écran (E06-REQ-41), avec les mêmes accès local et distant que les téléphones (E06-REQ-42 ; internet peut lui être nécessaire). À essayer : appel du hub depuis une page HTTPS, origine web à autoriser dans le hub, certificat du hub sur la tablette après la story 5.4. Son accès partagé, avec peut-être son propre profil ; bascule entre local et distant ; hébergement du web sur AWS ; connexion Google (E05, story 5.2) ; adresses de retour à déclarer |
| 4 | QR code demandé au hub par le web ou la tablette, échangé sur le Wi-Fi ; compte Google facultatif (routes conçues en story 5.4) ; certificat de l'autorité privée NestorIA dans l'application (ADR-0005) |
| 5 | Envoi par Firebase ou par le service d'Expo ; notification sans internet ; tri des alertes à notifier |
| 6 | Réglage de la consigne et du hors gel (E02, story 2.2 ; maquette dessinée) ; consigne de 10 à 30 °C, hors gel à 10 °C : valeurs à lire dans le hub, jamais écrites dans l'application ; « Laisser ouvert » (E03) |
| 8 | Frise des phases, scénarios et actions, sur grand écran d'abord ; routes `scenarios` d'E03, livrées par la story 3.2 ; leur passage par l'accès distant (E05, story 5.3) pour le web |
| 7 | Bibliothèque de graphes ; périodes et résumés de l'historique |

## Assumptions

- Versions d'Android compatibles : téléphones en 17, pour un minimum de 7 imposé par React Native 0.88. La tablette, en 12, n'a pas l'APK.
- Les deux téléphones acceptent un APK installé hors du Play Store, comme aujourd'hui.
- Interroger le hub toutes les 5 s depuis deux téléphones ne gêne pas le Pi 3 ; à mesurer à la recette.
- L'export web d'Expo rend les écrans de la même façon que sur Android, à quelques détails près.

## Questions tranchées par la validation du 23/12/2026

| Question | Retenu |
| --- | --- |
| Construire l'APK chez Expo (EAS) ou dans GitHub ? | GitHub Actions, sans quota d'Expo (AD-9) |
| Garder l'application dans ce dépôt ? | Oui, `composants/app/` : l'API et l'application changent dans la même PR |
