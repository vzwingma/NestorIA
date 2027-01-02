---
title: "Conception technique de l'epic E06 : application v1 (story 1 d'abord)"
template: arch-epic
status: accepted
created: "2026-12-23"
updated: "2026-12-24"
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

> **Story 1 : conception validée** (VinZ & Caro, 23/12/2026) et construite. **Story 3 : [conception validée le 24/12/2026](#story-3--lapplication-hors-de-la-maison-et-sur-le-web).** **Story 5 : [conception validée le 25/12/2026](#story-5--être-prévenu-dune-alerte-sur-son-téléphone).**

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
- [Story 2 : voir ce qui ne va pas](#story-2--voir-ce-qui-ne-va-pas) : AD-21 à AD-28, ajustées le 25/12/2026, et AD-105
- [Story 3 : l'application hors de la maison et sur le web](#story-3--lapplication-hors-de-la-maison-et-sur-le-web) : AD-15 à AD-20
- [Story 5 : être prévenu d'une alerte sur son téléphone](#story-5--être-prévenu-dune-alerte-sur-son-téléphone) : AD-41 à AD-50
- [Story 6 : régler le chauffage et faire taire une ouverture oubliée](#story-6--régler-le-chauffage-et-faire-taire-une-ouverture-oubliée) : AD-51 à AD-57
- [Story 7 : l'historique des mesures en graphes](#story-7--lhistorique-des-mesures-en-graphes) : AD-81 à AD-89, AD-96 à AD-98, AD-103
- [Story 8 : suivre et activer les scénarios](#story-8--suivre-et-activer-les-scénarios) : AD-31 à AD-35
- [Story 9 : trois profils, trois niveaux de droits](#story-9--trois-profils-trois-niveaux-de-droits) : AD-61 à AD-66
- [Story 10 : le journal à côté des alertes](#story-10--le-journal-à-côté-des-alertes) : AD-71 à AD-74
- [Story 13 : la configuration en images](#story-13--la-configuration-en-images) : AD-99 à AD-102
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
| `GET /equipements` | Chaque seconde pendant un `mouvement` de volet ou une `demande` du thermostat | 3 s |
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
| 403 `role_insuffisant` | Phrase « Votre profil ne permet pas ce réglage. » |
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

### AD-9 — APK d'essai par GitHub Actions, versions par Expo (révisé les 23 et 31/12/2026)
- **Binds:** E06-REQ-17
- **Prevents:** des essais bloqués par le quota d'un service tiers.
- **Rule:** APK d'essai : un workflow GitHub lancé à la main sur `main` le construit avec Gradle et le joint à l'exécution, sans le service d'Expo. Sur une PR, il n'est construit d'office que si la partie native change.
- **Rule:** Versions taguées : le workflow Release écrit la version dans le hub et l'application, pose le tag, puis fait construire l'APK par Expo (EAS) avec les mêmes réglages (VinZ & Caro, 31/12/2026).
- **Rule:** Une seule clé de signature, celle de VinZ & Caro, dans les secrets GitHub, pour les deux constructions : elles se remplacent sans désinstaller. Sans secret, l'APK d'essai est signé avec la clé de test d'Android.
- **Rule:** L'identifiant Android est `io.github.vzwingma.nestor.ia`, différent de l'application actuelle : les deux cohabitent. Il ne change plus ensuite.
- **Alternatives écartées :** EAS pour tous les APK, abandonné faute de crédit (VinZ & Caro, 23/12/2026) ; une clé créée et gardée par Expo, car un APK d'essai et une version ne se remplaceraient plus.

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
- **Rule:** L'application l'affiche sous la forme « Hub 0.1.0 du 23/12/2026 ». Sur le web, l'administrateur voit en plus le commit de l'image, « (a0f63a65) », pour distinguer deux images du même jour (VinZ & Caro, 25/12/2026). Une version d'une autre forme, comme `dev`, s'affiche telle quelle.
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

- **Unitaires :** traduction des refus, geste du volet dessiné, lecture du QR code, lecture tardive ignorée, champs inconnus acceptés.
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

## Story 2 : voir ce qui ne va pas

> **Conception proposée le 24/12/2026, ajustée le 25/12/2026 à la demande de VinZ & Caro.** Lot 1 (vue Maison) validé et livré. **Ajustement du lot 2 proposé le 25/12/2026, à valider** (la fusion de sa PR vaut validation) : Technique, Zigbee et Configuration deviennent visibles à distance sur la tablette et l'ordinateur, avec un interrupteur (AD-26, AD-28 à AD-30). Décisions AD-21 à AD-30. Fiche : [Voir ce qui ne va pas dans la maison](../tickets/story-voir-ce-qui-ne-va-pas-dans-la-maison.md), E06-REQ-19 à 22 et 47 à 52. Écrans : [EXPERIENCE.md](../ux-epic-application-v1/EXPERIENCE.md#onglet-état-story-2-proposé-le-24122026-à-valider) et [maquettes](https://claude.ai/artifact/4qqDTq7y9zHxzMGSSf7LtU).

### Ce que le hub donne déjà

| Constat | Conséquence |
| --- | --- |
| `GET /maison` porte équipements, disponibilité, lumières coupées au mur et alertes ouvertes, avec leur gravité et leur cible | Le synoptique « maison » n'ajoute que la mesure `player` |
| `GET /mesures-techniques` donne Freebox, Player, NAS, passerelles, Pi, liaison AWS, et l'heure de la dernière sauvegarde ; il est ouvert à distance | Le synoptique « technique » n'attend rien du hub |
| Le `protocole` d'un équipement est la clé de la mesure de sa passerelle (`deconz`, `tydom`, `zigbee2mqtt`) | L'application peut rattacher une panne à sa cause (AD-23) |
| `GET /supervision/zigbee` et `GET /configuration` existent, mais sont fermés à distance (E05 AD-20) | Ils s'ouvrent sur interrupteur (AD-29), sans adresse matérielle ni identifiant de compte (AD-30) |
| La version web passe toujours par AWS, même à la maison, jusqu'à l'étape C de la story 3 (AD-19) | Sans ouverture à distance, personne ne verrait les écrans techniques avant cette étape |
| Relevé réel du 22/12/2026 : 57 liens entre 12 équipements et la ConBee ; 5 capteurs à pile sans aucun lien | Tout tracer est illisible ; l'absence de lien n'est pas une panne (AD-25) |

Aucune route et aucune donnée enregistrée ne s'ajoutent. S'ajoutent la place des équipements sur la carte Zigbee (AD-25), un réglage du hub et un champ de `GET /maison` (AD-29).

```mermaid
flowchart LR
  M["GET /maison<br/>équipements, alertes"] --> VM[Vue Maison]
  T["GET /mesures-techniques"] --> VM
  T --> VT[Vue Technique]
  M --> VT
  L{Tablette ou ordinateur, et accès local<br/>ou interrupteur activé ?} -->|oui| VT & VZ & VC
  Z["GET /supervision/zigbee"] --> VZ[Vue Zigbee]
  C["GET /configuration"] --> VC[Configuration du hub]
```

### AD-21 — Un onglet « État »
- **Binds:** E06-REQ-19 à 22, 47
- **Prevents:** des pannes remises sur l'accueil, d'où VinZ & Caro les ont retirées le 23/12/2026.
- **Rule:** L'onglet « État » a trois vues : Maison, Technique, Zigbee. La configuration du hub s'ouvre depuis Technique.
- **Rule:** Le tableau suivant dit qui voit quoi (VinZ & Caro, 25/12/2026). Avec la seule vue Maison, aucun bouton de vue n'est affiché.

| Appareil | Sur le Wi-Fi, accès local | À distance, interrupteur activé | À distance, interrupteur coupé |
| --- | --- | --- | --- |
| Téléphone : APK, ou navigateur | Maison | Maison | Maison |
| Tablette et ordinateur : version web | Maison, Technique, Zigbee, Configuration | Maison, Technique, Zigbee, Configuration | Maison |

- **Rule:** « Tablette ou ordinateur » veut dire : version web, sur un écran dont le plus petit côté fait au moins 600 px. C'est l'écran de l'appareil qui compte, pas la fenêtre. « Sur le Wi-Fi » veut dire : accès local en service (AD-15), pas la présence d'un Wi-Fi quelconque.
- **Rule:** Si une vue technique cesse d'être proposée pendant qu'elle est ouverte (accès local perdu ou interrupteur coupé), l'application revient à la vue Maison.
- **Rule:** L'onglet ne commande rien dans la maison. Sa seule action est le relevé du maillage.
- **Rule:** Sa place parmi les onglets est celle d'AD-57. Les maquettes montrent une barre plus ancienne, sans « Températures » ni « Scénarios ».

| Critère | **A. Onglet « État » (proposé)** | B. Dans l'onglet Alertes | C. Dans Réglages |
| --- | --- | --- | --- |
| Trouver une panne | 1 appui | 2 appuis | 2 appuis et un défilement |
| Voir ce qui marche encore | Oui | Mélangé à la liste du temps | Oui |
| Onglet de plus | Oui | Non | Non |

### AD-22 — L'application n'invente aucun état
- **Binds:** E06-REQ-19, 20, 47
- **Prevents:** un écran qui contredit l'onglet Alertes ou l'accueil, ou un seuil recopié dans l'application.
- **Rule:** L'état affiché suit cet ordre : passerelle injoignable, lumière coupée au mur, alerte `erreur`, `injoignable`, alerte `alerte`, disponibilité `inconnue`, puis « Répond ». Le premier qui convient gagne ; les autres alertes ouvertes restent listées et comptées, sauf sous une passerelle injoignable.
- **Rule:** Les messages et les heures sont ceux des alertes du hub. Aucun seuil (pile, lien, température) n'est écrit dans l'application.
- **Rule:** Une alerte sans cible se rattache au composant « Hub NestorIA » ; une cible inconnue s'affiche dans « Ce qui ne va pas ». Aucune alerte ouverte ne reste sans place dans l'onglet complet.
- **Rule:** Le bilan de la vue Maison ne compte que la maison et ses passerelles. Là où la vue Technique n'est pas proposée, une panne du NAS ou du Raspberry Pi se lit dans l'onglet Alertes ; sur téléphone, voir AD-91.
- **Limite:** un équipement injoignable compte comme une panne avant que le hub n'ouvre son alerte (jusqu'à 24 h pour une prise). État peut donc en compter une de plus qu'Alertes ; il écrit « pas encore d'alerte ».

### AD-23 — Une panne de passerelle, une seule cause
- **Binds:** E06-REQ-48
- **Prevents:** 17 pannes affichées parce que deCONZ s'est arrêté.
- **Rule:** Quand la mesure d'une passerelle vaut `injoignable`, ses équipements passent à « Sans nouvelles » et ne comptent pas. La passerelle compte une fois dans chaque vue, y compris sur un téléphone.
- **Rule:** Même règle pour ce que la Freebox observe : Freebox `injoignable`, le NAS et le Player sont « Sans nouvelles ». Même règle pour Zigbee2MQTT quand Mosquitto est `injoignable`.
- **Limite:** le hub attend 5 minutes avant de déclarer une passerelle injoignable. Pendant ce temps, ses équipements peuvent apparaître un par un en panne.

### AD-24 — Un schéma technique aux places fixes
- **Binds:** E06-REQ-20, E01 AD-42
- **Prevents:** un composant ajouté au hub mais invisible dans l'application installée.
- **Rule:** L'application connaît la place de chaque clé : en haut les services en ligne (accès distant AWS, puis Firebase et MongoDB Atlas, chacun relié à la Freebox ; VinZ & Caro, 26/12/2026), Freebox, puis Raspberry Pi avec le hub et les passerelles Zigbee, le NAS, la box Tydom. Une mesure absente n'est pas dessinée.
- **Rule:** Une clé inconnue s'affiche sous le schéma, dans « Autres composants », avec son nom et son état.
- **Rule:** Le détail d'une passerelle (deCONZ, Zigbee2MQTT, box Tydom) liste ses équipements avec leur statut, ceux qui ne vont pas d'abord, selon les états de la vue Maison (AD-22, AD-23) ; un équipement qui répond y ajoute sa dernière valeur (VinZ & Caro, 28/12/2026).
- **Rule:** Chaque composant connu porte sa technique (MongoDB Atlas, AWS IoT Core, Docker…), son icône et une couleur proche de sa marque (VinZ & Caro, 26/12/2026). La couleur ne dit jamais l'état : il reste donné par l'icône à droite, le fond et le texte.
- **Rule:** Le composant « Hub NestorIA » vient de la version du hub et des alertes sans cible. S'il ne répond pas, tout l'onglet suit la règle « maison injoignable ».
- **Rule:** Mosquitto a sa place dans le cadre du Raspberry Pi, entre le hub et Zigbee2MQTT (VinZ & Caro, 25/12/2026). Le hub donne déjà la mesure `mosquitto`, mais seulement si un équipement passe par Zigbee2MQTT. Mosquitto apparaît donc le jour de la bascule (E04), quand Zigbee2MQTT remplace deCONZ, sans nouvelle version de l'application.
- **Rule:** Les places de `zigbee2mqtt`, `api_distante` et `comptes_distants` sont prévues dès maintenant. Le contrat n'est pas modifié pour elles.

### AD-25 — Une carte Zigbee, avec le meilleur lien de chacun
- **Binds:** E06-REQ-21, 49, E06 AD-11
- **Prevents:** 57 traits croisés sur le plan.
- **Rule:** Le plan de l'accueil porte les équipements Zigbee dans leur pièce, à la place donnée par VinZ & Caro le 25/12/2026 ([tableau](../ux-epic-application-v1/EXPERIENCE.md#places-sur-la-carte-zigbee)).
- **Rule:** Cette place est dans la configuration du hub, comme celle des pièces (AD-11) : champ facultatif `plan: {x, y}` de `config/equipements.yaml`, en % de la pièce. `GET /supervision/zigbee` la renvoie. Le hub refuse au démarrage une valeur hors de 0 à 100.
- **Rule:** Un équipement sans `plan` est placé par l'application dans un espace libre de sa pièce.
- **Rule:** Au repos, un seul trait par équipement : son lien de plus forte qualité, dans un sens ou dans l'autre. Un équipement choisi montre tous les siens.
- **Rule:** Un trait qui passerait sur un autre équipement est courbé, pour ne pas le faire croire relié.
- **Rule:** L'épaisseur suit la qualité. Un trait n'est coloré comme faible que si le hub a ouvert `lien_faible` pour cet équipement.
- **Rule:** La ConBee est dans l'Entrée : `config/supervision.yaml` porte `zigbee.coordinateur` (`pieceId`, `plan`), facultatif et renvoyé par la même route. Sans lui, elle n'est pas dessinée. Les nœuds inconnus du hub sont listés sous la carte.
- **Rule:** « Refaire le relevé » appelle la route existante, puis relit la carte toutes les 5 s, pendant 3 minutes au plus, jusqu'à une nouvelle heure de relevé.

| Critère | **A. Plan et liens sur une carte (proposé)** | B. Liste par pièce et graphe séparés | C. Tous les liens, toujours |
| --- | --- | --- | --- |
| Lisible sur la tablette | Oui | Graphe peu lisible | Non |
| Voir quelle pièce capte mal | Oui | Deux écrans à comparer | Difficile |
| Voir tous les liens | Un équipement à la fois | Oui | Oui |

### AD-26 — Les écrans techniques à distance, sur interrupteur
- **Binds:** E06-REQ-50, INV-3, E05 AD-20
- **Prevents:** des écrans que personne ne peut ouvrir avant l'étape C de la story 3, ou un accès à distance qu'on ne saurait pas refermer.
- **Rule:** `GET /supervision/zigbee`, `POST /supervision/zigbee/maillage` et `GET /configuration` sont ouverts à distance quand l'interrupteur est activé, fermés sinon (AD-29). `journal` et `equipements/hors-inventaire` restent fermés.
- **Rule:** `GET /mesures-techniques` reste ouverte à distance, comme aujourd'hui.
- **Rule:** Technique, Zigbee et Configuration sont réservées à l'administrateur, à la maison comme à distance (VinZ & Caro, 25/12/2026). C'est le hub qui le contrôle, pas seulement l'application. Les profils (administrateur, utilisateur, invité) et leur contrôle font l'objet d'une conception à part ; le lot 2 s'appuie dessus.
- **Rule:** Les mêmes écrans et les mêmes routes servent à la maison et à distance. Interrupteur coupé, rien n'est à retirer du code.
- **Remplace :** la règle « écrans techniques seulement sur le Wi-Fi » (VinZ & Caro, 25/12/2026, matin), à leur demande le même jour.

### AD-29 — Un seul interrupteur, tenu par le hub
- **Binds:** E06-REQ-51, E05 AD-20, AD-22
- **Prevents:** des vues seulement masquées par l'application, alors que les routes répondraient encore.
- **Rule:** Variable `NESTOR_IA_DISTANT_TECHNIQUE` du hub. `oui` ouvre les trois routes ; absente ou autre valeur, elles sont fermées, et le hub refuse par `hors_perimetre_distant`.
- **Rule:** `deploy/pi/docker-compose.yml` écrit `${NESTOR_IA_DISTANT_TECHNIQUE:-oui}` : ouvert sans rien faire. Pour couper, mettre `non` dans les variables de la pile Portainer, puis redéployer.
- **Rule:** `GET /maison` porte `techniqueADistance` (booléen). L'application ne propose les vues à distance que s'il vaut vrai ; absent (hub ancien), il vaut faux.
- **Rule:** Dans la table des routes et dans `openapi.yaml`, ces trois routes sont marquées « selon le réglage » (`x-distante: reglage`). Le test qui compare les deux reste.

| Critère | **A. Variable Portainer (proposé)** | B. Fichier de `config/` | C. Bouton dans Réglages |
| --- | --- | --- | --- |
| Basculer | 1 minute, dans Portainer (VPN si dehors) | Une PR, environ 10 minutes | 1 appui |
| Trace du changement | Journal de Portainer | Git | Journal du hub |
| Changeable à distance par qui contrôle un compte Google | Non | Non | Oui, à éviter |
| Code | Faible | Faible | Route, écran, donnée enregistrée |

### AD-30 — Ni adresse matérielle ni identifiant de compte par AWS
- **Binds:** E05-REQ-12, E06-REQ-52
- **Prevents:** les adresses Zigbee et les identifiants Cognito envoyés à AWS avec la carte ou la configuration.
- **Rule:** Pour une requête venue d'AWS, `GET /supervision/zigbee` remplace l'identifiant de chaque nœud (son adresse) par l'`equipementId`, ou par `inconnu-1`, `inconnu-2`… ; les liens suivent.
- **Rule:** Pour une requête venue d'AWS, `GET /configuration` remplace par « masqué » chaque adresse matérielle du texte et chaque valeur `sujet` des profils.
- **Rule:** Sur le Wi-Fi, les réponses ne changent pas.
- **Limite:** la tablette ne montre ces valeurs qu'après l'étape C. Les fichiers restent lisibles dans le dépôt.
- **Taille:** configuration 14 ko et relevé du maillage 8 ko aujourd'hui, pour une limite de 100 ko par réponse.

### AD-27 — Lire seulement ce qui est à l'écran
- **Binds:** E06 AD-3, AD-16
- **Prevents:** des requêtes et un coût AWS pour un onglet fermé.

| Lecture | Quand | Rythme |
| --- | --- | --- |
| `GET /mesures-techniques` | Vues Maison et Technique à l'écran | 30 s ; 60 s après 10 minutes sans geste à distance |
| `GET /supervision/zigbee` | Vue Zigbee à l'écran, quand elle est proposée | Comme aujourd'hui pour les lumières coupées au mur |
| `GET /configuration` | Ouverture de l'écran, quand il est proposé | Une fois |

- **Rule:** L'application n'appelle jamais à distance une route fermée : chaque refus s'écrirait sur la carte SD du Pi.
- **Rule:** Ces lectures ne sont pas gardées sur l'appareil. Maison injoignable avant toute lecture : « Pas encore lu ».

### AD-105 — Une ouverture, un seul point (REPLAN du 01/01/2027)
- **Binds:** E06-REQ-47, 128, E03 AD-42, AD-47
- **Prevents:** « 2 points à surveiller » pour une seule fenêtre, avec deux heures différentes.
- **Rule:** À la lecture de la maison, l'application réunit `ouverture_maison_vide` et `ouverture_oubliee` en cours pour la même cible. Tous les écrans et tous les comptes lisent cette liste. La fermeture résout les deux : elles parlent donc de la même ouverture.
- **Rule:** L'alerte réunie garde l'identifiant et les rappels de l'ouverture oubliée, donc « Laisser ouvert ». Elle dit « ouverte maison vide, restée ouverte », depuis la plus ancienne des deux heures. La notification de l'une ou de l'autre la met en évidence.
- **Rule:** Exception à AD-22 : ce message est écrit par l'application, à partir des types du hub. « État » donne l'heure de l'ouverture (`depuis`), comme la liste des alertes.
- **Limite:** le hub garde deux alertes : deux notifications, et deux lignes une fois terminées.

### AD-28 — Deux livraisons
- **Binds:** AD-19, INV-1
- **Prevents:** les écrans techniques liés à un accès local qui n'existe pas encore.

| Lot | Contenu | Quand | Le Pi est-il mis à jour ? |
| --- | --- | --- | --- |
| **1. Maison** | Onglet « État » et vue Maison, sur téléphone, web et tablette | Livré (PR 133) | Non |
| **2. Technique** | Vues Technique et Zigbee, configuration, sur web et tablette ; places de la carte, interrupteur et masquage dans le hub | Après les PR de code des stories 6 et 5 | Oui, par Portainer |

- **Rule:** Le lot 2 n'attend plus l'étape C de la story 3. Celle-ci reste nécessaire pour voir ces écrans en local, interrupteur coupé ; elle doit couvrir aussi l'ordinateur et les trois routes d'AD-26.
- **Rule:** Le lot 2 ne change rien sur le téléphone.

### Tests et recette

- **Unitaires :** ordre des états (AD-22), regroupement par cause (AD-23), clé et cible inconnues, meilleur lien, équipement sans lien, équipement sans place.
- **Hub :** places lues, renvoyées, absentes, hors limites ; contrat, Bruno et test d'intégration de `GET /supervision/zigbee`.
- **Vues proposées :** chaque cas du tableau d'AD-21, et le retour à Maison quand une vue cesse d'être proposée.
- **Interrupteur et masquage :** routes ouvertes, puis refusées ; aucune adresse ni `sujet` dans une réponse à distance ; réponses locales inchangées.
- **Playwright :** les cas de la [fiche](../tickets/story-voir-ce-qui-ne-va-pas-dans-la-maison.md#verification), en local et par le canal distant, aux tailles d'un téléphone, d'une tablette et d'un ordinateur.
- **À distance :** la vue Maison comparée à Domoticz Ext et à l'onglet Alertes.
- **À distance, sur la vraie tablette :** vues Technique et Zigbee, configuration ; relevé à la demande ; interrupteur coupé puis réactivé.
- **Au retour :** NAS éteint 5 minutes ; deCONZ arrêté 6 minutes ; mêmes vues en local après l'étape C.

### Vérification de conception

- Archify : aucun composant ni dépendance de plus. `erd-modele` et `docs/hub/modele-donnees.md` : ajouter au build `plan` de l'équipement et `zigbee.coordinateur`.
- Contrôle d'écart non lancé : aucun code n'est modifié.
- Aucun ADR : le relais d'ADR-0015 ne change pas, seul le périmètre ouvert évolue (AD-26, AD-29, AD-30). ADR-0016 reste libre.

### AD-104 — La place prise dans MongoDB, lue par le hub (REPLAN du 01/01/2027)
- **Binds:** E06-REQ-127, E05 AD-71, AD-77
- **Prevents:** un accès à Atlas depuis l'application, ou une base pleine sans que personne ne le voie.
- **Rule:** Le hub lit `dbStats` par sa connexion existante, après un envoi réussi, au plus une fois par heure, et garde le résultat en mémoire. Un échec est noté au journal technique sans changer l'état de la mesure ni ouvrir d'alerte ; le dernier relevé reste, avec son heure.
- **Rule:** La mesure `historique` de `GET /mesures-techniques` porte `enAttente` (points pas encore confirmés) et `base` (`utiliseOctets`, `offertsOctets`, `releveLe`). Aucune route, aucun droit et aucun réglage de plus.
- **Rule:** La place utilisée est celle que compte l'offre gratuite, données non compressées et index ; la place offerte, 512 Mo, est une constante du hub.
- **Rule:** VinZ & Caro ont choisi la place seule (01/01/2027) : ni détail par collection, ni rythme de croissance.

![Détail « Historique »](../ux-epic-application-v1/mockups/etat-technique-mongodb.png)

## Story 3 : l'application hors de la maison et sur le web

> **Conception validée par VinZ & Caro le 24/12/2026**, mise à jour du hub pendant l'absence comprise. Décisions AD-15 à AD-20. Fiche : [Piloter la maison de l'extérieur, sur téléphone et sur le web](../tickets/story-piloter-la-maison-de-l-exterieur-sur-telephone-et-sur-le-web.md), E06-REQ-23 à 25, 41, 42 et 46. Elle s'appuie sur la [story 3 d'E05](../../epic-acces-distant/arch-epic-acces-distant/arch-epic-acces-distant.md#story-3--consulter-et-piloter-toute-la-maison-à-distance), qui fixe aussi les étapes A, B et C.

### Ce qu'exige la connexion depuis l'extérieur

| Constat | Conséquence |
| --- | --- |
| Le QR code donne un jeton signé par le hub, que seul le hub vérifie, sur le Wi-Fi | **Il ne sert à rien dehors.** L'accès distant demande une connexion Google, une fois par appareil |
| Aujourd'hui, sans QR code, l'application ne dépasse pas l'écran « Relier ce téléphone » | Un téléphone qui n'a pas été relié à la maison pourra se connecter par Google seul |
| Cognito accepte une adresse de retour d'application (`nestor-ia://…`) et répond aux pages web d'une autre origine (vérifié sur votre page de connexion le 24/12/2026) | Ni serveur de plus, ni secret, pour le téléphone comme pour le web |
| L'application appelle le hub à une adresse privée (`192.168.1.83`) avec le jeton dans la requête | Sur un autre Wi-Fi, un appareil inconnu peut porter la même adresse et **recevoir ce jeton**. À corriger avant de voyager (AD-15) |
| Le hub répond 404 à une requête sans jeton sur `/`, sans rien écrire au journal (essayé) | On peut reconnaître la maison sans envoyer le jeton, avec le hub en service |
| Un seul compte Google est rattaché | L'autre personne n'a pas encore d'accès distant ([E05, droits et étapes humaines](../../epic-acces-distant/arch-epic-acces-distant/arch-epic-acces-distant.md#droits-et-étapes-humaines)) |

```mermaid
flowchart TB
  O[Ouverture, retour à l'écran<br/>ou perte de réponse] --> W{Version web ?}
  W -->|oui| G{Connecté à Google ?}
  W -->|non| S{Le hub répond<br/>sans jeton, en 1 s ?}
  S -->|oui, et accès maison enregistré| L[Accès local, sans internet]
  S -->|non| G
  G -->|oui| D[Accès distant par AWS]
  G -->|non| C[Proposer la connexion Google]
```

### AD-15 — Local d'abord, choisi sans rien demander
- **Binds:** E06-REQ-23, 42, INV-1, INV-3
- **Prevents:** un détour par internet à la maison, ou un jeton envoyé à un inconnu sur le Wi-Fi d'un hôtel.
- **Rule:** L'application interroge `/` sur l'adresse du hub, sans jeton, pendant 1 s au plus. Elle n'envoie le jeton que si la réponse est celle de NestorIA (404, `motif` `introuvable`).
- **Rule:** Le test a lieu à l'ouverture, au retour à l'écran, après deux lectures locales sans réponse, et toutes les 30 s tant que l'accès est distant.
- **Rule:** Une commande partie par un chemin n'est jamais renvoyée par l'autre.
- **Rule:** Les deux accès sont indépendants : un refus de l'un n'efface pas l'autre. Couper internet ne change rien à l'accès local.
- **Limite:** ce test évite l'envoi accidentel, pas une imitation volontaire. Seul le certificat du hub la bloquera (story 5.4). Un jeton volé ainsi n'ouvre rien sans être sur votre Wi-Fi.

### AD-16 — Un rythme plus lent à distance
- **Binds:** E06-REQ-02, 09, coût d'E05
- **Prevents:** une facture qui monte avec un écran oublié.
- **Rule:** L'accueil lit `GET /api/v1/maison`, en local comme à distance, au lieu de six requêtes.

| | À la maison | À distance |
| --- | --- | --- |
| Lecture normale | 5 s | 10 s |
| Volet en mouvement, consigne à confirmer | 1 s | 2 s |
| Après 10 minutes sans geste | 5 s | 60 s |
| Écran éteint, onglet caché | Aucune | Aucune |

- **Écart avec E06-REQ-02 :** le délai de 6 s pour voir un changement vaut à la maison ; à distance, 12 s. L'état après votre propre commande reste immédiat.

### AD-17 — Connexion Google dans le navigateur, une fois par mois
- **Binds:** E06-REQ-24, 25, E05 AD-18
- **Prevents:** un mot de passe ou un secret dans l'application.
- **Rule:** Code d'autorisation avec PKCE et `state`, droit vers Google. Téléphone : onglet du navigateur, retour par `nestor-ia://connexion`. Web : même page, retour à l'adresse du site.
- **Rule:** Le jeton d'accès (1 h) reste en mémoire. Le jeton de renouvellement est chiffré par le Keystore sur le téléphone. Sur le web, il est dans le stockage du navigateur, qui n'est pas chiffré.
- **Rule:** Cognito remplace le jeton de renouvellement à chaque usage (`RefreshTokenRotation`, 60 s de tolérance). `ALLOW_REFRESH_TOKEN_AUTH` disparaît, car les deux sont incompatibles.
- **Rule:** « Se déconnecter » révoque le jeton, l'efface et ferme la session Cognito. L'accès local reste.
- **Limite:** 30 jours après la connexion, il faut repasser par Google. Cognito compte depuis la première connexion, pas depuis le dernier usage.

| Critère | **A. Stockage du navigateur, renouvelé à chaque usage** | B. Cookie posé par un serveur NestorIA | C. Mémoire seulement |
| --- | --- | --- | --- |
| Rester connecté sur la tablette | 30 jours | 30 jours | Google à chaque ouverture |
| Script malveillant dans la page | Peut voler le jeton ; bloqué par AD-18 | Peut agir, pas voler | Peut agir une heure |
| Serveur et stockage de plus | Aucun | Oui | Aucun |

### AD-18 — La version web est un site statique sur AWS
- **Binds:** E06-REQ-25, 41, INV-2, INV-7
- **Prevents:** un serveur à entretenir, ou un site qui partage son origine avec d'autres pages.
- **Rule:** L'export web d'Expo est servi par CloudFront depuis un stockage S3 privé, à une adresse `https://….cloudfront.net`. Pas de nom de domaine, comme décidé le 23/12/2026.
- **Rule:** Le site ne contient aucune donnée de la maison ni aucun secret. L'adresse de l'API, celle de la page de connexion et l'identifiant du client sont publics par nature.
- **Rule:** En-têtes : seuls les scripts du site s'exécutent (`Content-Security-Policy`) ; il n'appelle que l'API distante et Cognito ; il ne peut pas être affiché dans une autre page.
- **Rule:** L'API distante n'accepte que cette origine web. Le hub n'en accepte aucune avant l'étape C.
- **Rule:** Les ressources sont dans `distant.yaml`. Un nouveau workflow, `web.yml`, construit et envoie le site à chaque fusion sur `main` qui touche `composants/app`, dans l'environnement GitHub `aws`. `hub.yml` ne change pas : le modifier mettrait à jour le Pi.
- **Rule:** La CI ne reçoit de droits que sur le stockage `nestor-ia-web-*` et sur les ressources CloudFront étiquetées `projet: nestor-ia`. Deux types de ressources CloudFront (contrôle d'accès au stockage, en-têtes) n'acceptent pas d'étiquette : le droit de les créer vaut pour tout le compte.

| Critère | **A. CloudFront et S3** | B. GitHub Pages | C. Servi par le hub |
| --- | --- | --- | --- |
| Marche hors de la maison | Oui | Oui | Non, sans port ouvert |
| Origine réservée à NestorIA | Oui | **Non** : partagée avec vos autres pages `vzwingma.github.io`, qui pourraient lire le jeton | Oui |
| En-têtes de sécurité | Oui | Non | Oui |
| Coût | 0 $ à votre usage | 0 $ | 0 $ |
| À mettre en place | Droits de la CI, une fois | Rien | — |

### AD-19 — La tablette : à distance d'abord, en local au retour
- **Binds:** E06-REQ-41, 42
- **Prevents:** un accès local livré sans avoir été essayé sur la vraie tablette.
- **Rule:** Le site porte un manifeste d'installation (nom, icône jaune, plein écran). Il n'a pas de mode hors ligne.
- **Rule:** En étapes A et B, la tablette passe par AWS, même à la maison.
- **Étape C :** Chrome 142 et suivants, Android compris, laisse une page HTTPS appeler une adresse privée en HTTP si l'utilisateur l'autorise. Il faut alors que le hub accepte l'origine du site, et que la tablette reçoive un accès local. À essayer sur la tablette ; en cas d'échec, attendre le HTTPS du hub (story 5.4).
- **Compte :** la tablette porte le compte de la personne qui s'y connecte, et le journal montre ce nom d'auteur. Un accès propre à la tablette reste une question de la story 5.4.

### AD-20 — Ce que l'écran dit de l'accès
- **Binds:** E06-REQ-09, 23, 46
- **Prevents:** « La maison ne répond pas » pour cinq causes différentes.

| Situation | Ce que montre l'application |
| --- | --- |
| Accès distant actif | Petit nuage et « À distance » dans le bandeau ; dans Réglages, « En ligne, à distance » |
| Ni accès maison, ni Google | « Relier ce téléphone » avec deux choix : « Je suis à la maison » (QR code) et « Se connecter avec Google » |
| Dehors, sans connexion Google | Accueil grisé, dernier état connu, bouton « Se connecter avec Google » |
| `hub_injoignable` | « La maison n'est pas connectée à internet. » |
| `hub_a_mettre_a_jour` | « Le hub doit être mis à jour pour l'accès à distance. », bouton « Réessayer », aucune lecture automatique |
| Aucun réseau sur l'appareil | « Pas de connexion internet. » |
| `sans_reponse` à une commande | « La maison n'a pas répondu. La commande a peut-être été exécutée. », puis relecture |
| Compte Google inconnu | « Ce compte Google n'a pas accès à NestorIA. » |

- **Rule:** « Fermer les volets » demande confirmation, à distance comme à la maison. Rien d'autre ne change dans les commandes.
- **Rule:** Réglages gagne une catégorie « Accès » : accès à la maison (oui ou non), compte Google (connecté ou non), « Se déconnecter ».

### Données gardées sur l'appareil

| Donnée | Téléphone | Web et tablette |
| --- | --- | --- |
| Jeton du hub | Chiffré, comme aujourd'hui | Aucun avant l'étape C |
| Jeton de renouvellement Google | Chiffré | Stockage du site |
| Dernier état connu | Fichier privé | Stockage du site, effacé à la déconnexion |

### Tests et recette

- **Playwright :** connexion par un faux Cognito, compte refusé, lecture et commandes par le canal distant, hub ancien, hub absent, réponse perdue, déconnexion.
- **Unitaires :** choix du chemin, y compris un appareil inconnu à l'adresse du hub, qui ne reçoit jamais le jeton ; renouvellement ; rythmes.
- **À distance, étape A :** téléphone en 4G et tablette : connexion, installation, message « hub à mettre à jour ».
- **À distance, étape B :** états comparés à Domoticz Ext pièce par pièce ; une lumière, un volet et un groupe commandés, puis revus dans Domoticz Ext ; mode Vacances, puis Normal.
- **Au retour :** passage de la 4G au Wi-Fi et inversement, internet coupé, 100 commandes mesurées, tablette en local.

### Stack

| Nom | Version pour Expo SDK 58 | Usage |
| --- | --- | --- |
| `expo-auth-session` | ~58.0.20 | Connexion Google, PKCE, renouvellement |
| `expo-crypto`, `expo-web-browser` | Celles du SDK 58 | Exigées par la première |

### Vérification de conception

- Archify, à modifier après validation : `architecture-globale` (site web, CloudFront, double accès de l'application). `architecture-hub` et `erd-modele` : aucun changement pour cette story.
- Contrôle d'écart non lancé : aucun code n'est modifié.

### À vérifier au début du build

- Le jeton de renouvellement de Cognito tient dans le stockage chiffré du téléphone (sa taille est à mesurer).
- Le retour de Google vers l'application installée sur la tablette reste en plein écran.
- `cfn-lint` et le premier déploiement valident les droits CloudFront de la CI.

Sources lues le 24/12/2026 : [adresses de retour de Cognito](https://docs.aws.amazon.com/cognito/latest/developerguide/user-pool-settings-client-apps.html), [jetons de renouvellement](https://docs.aws.amazon.com/cognito/latest/developerguide/amazon-cognito-user-pools-using-the-refresh-token.html), [droits CloudFront](https://docs.aws.amazon.com/service-authorization/latest/reference/list_cloudfront.html), [connexion avec Expo](https://docs.expo.dev/versions/v58.0.0/sdk/auth-session/), [accès au réseau local dans Chrome](https://developer.chrome.com/blog/local-network-access), [sa livraison sur Android](https://groups.google.com/a/chromium.org/g/blink-dev/c/lRnFRIfzDMU).

## Story 5 : être prévenu d'une alerte sur son téléphone

> **Conception validée par VinZ & Caro le 25/12/2026**, courriel d'AWS quand la maison se tait compris. Aucun code écrit. Décisions AD-41 à AD-50, [ADR-0019](../../../../../docs/architecture/adr/0019-notifications-envoyees-par-le-hub-firebase.md). Fiche : [Être prévenu d'une alerte sur son téléphone](../tickets/story-etre-prevenu-d-une-alerte-sur-son-telephone.md), E06-REQ-28 à 30 et 67 à 75.

### Ce que l'existant impose

| Constat (commit `94520fb`) | Conséquence |
| --- | --- |
| Le hub connaît déjà chaque alerte, son début, sa fin et sa gravité (AD-12) | Il décide seul de ce qui mérite une notification |
| Son registre signale qu'une alerte a changé, sans dire laquelle | La story 3.3 ajoute le fait précis (`ouverte`, `rappel`, `resolue`, `rappels_arretes`) ; cette story s'y abonne |
| Un seul des deux comptes Google est rattaché à l'accès distant | L'inscription d'un téléphone doit aussi marcher par le Wi-Fi, sans Google |
| L'API distante relaie toute route que le hub ouvre (E05 AD-19, 20), en `GET`, `POST` et `PUT` | Aucun code à changer dans AWS pour inscrire un téléphone ; pas de `DELETE` |
| Android n'affiche une notification, application fermée, que par le service de Google (Firebase, « FCM ») ou par un service permanent | Internet est nécessaire pour prévenir un téléphone fermé (AD-48) |
| Internet coupé, Pi éteint ou courant coupé : le hub ne peut rien envoyer | Quelqu'un d'autre doit s'en rendre compte : AWS (AD-49) |

### Vue d'ensemble

```mermaid
flowchart LR
  subgraph Maison
    AL[Alertes du hub] --> N[Paquet notifications<br/>trie, regroupe, envoie]
  end
  N -->|HTTPS sortant| F[Firebase, Google]
  F --> T1[Téléphone 1]
  F --> T2[Téléphone 2]
  N -.->|liaison existante| IOT[AWS IoT Core]
  IOT -->|15 min de silence| M[Courriel d'AWS]
  M --> T1
  M --> T2
```

```mermaid
sequenceDiagram
  participant R as Registre des alertes
  participant N as Notifications
  participant F as Firebase
  participant T as Téléphones inscrits
  R->>N: alerte ouverte
  N->>N: à notifier ? déjà prévenu ? attendre 2 min les autres pannes
  N->>F: un envoi par téléphone
  F->>T: notification, même application fermée
  T->>T: appui : l'onglet Alertes s'ouvre sur l'alerte
  R->>N: alerte résolue
  N->>F: même étiquette, sans son
  F->>T: « Terminé » remplace la notification
```

### Contrats

Trois routes de l'API locale, ouvertes aussi à distance, réservées au rôle `admin` :

| Route | Rôle |
| --- | --- |
| `GET /api/v1/notifications` | Dit si l'envoi est réglé et liste les téléphones inscrits, sans leur adresse d'envoi |
| `PUT /api/v1/notifications/appareils/{id}` | Inscrit ce téléphone, renouvelle son adresse, ou le coupe |
| `POST /api/v1/notifications/appareils/{id}/essai` | Envoie une notification d'essai à ce téléphone |

```json
{ "adresse": "<adresse donnée par Firebase>", "actives": true }
```

```json
{ "reglees": true, "appareils": [ { "id": "01a2bb10-…", "actives": true, "vuLe": "2026-12-24T10:00:00Z" } ] }
```

| Champ | Valeurs possibles |
| --- | --- |
| `{id}` | UUID tiré par l'application à la première inscription, gardé sur le téléphone |
| `adresse` | Texte opaque de 1024 caractères au plus ; jamais relu par l'API ni écrit dans les logs |
| `actives` | `true`, `false` |
| `vuLe` | Dernière inscription ou dernier renouvellement |

Refus en plus de ceux de l'[API](../../../../../docs/hub/api.md#erreurs) : 503 `notifications_non_reglees` (clé Firebase absente), 404 `introuvable` (téléphone non inscrit), 502 `envoi_refuse` (Firebase a refusé l'essai).

Message remis à Firebase, un par téléphone. Le bloc `notification` est affiché par Android lui-même, sans réveiller l'application :

```json
{ "message": {
    "token": "<adresse>",
    "notification": { "title": "Ouverture oubliée", "body": "Porte : ouverte depuis 5 minutes." },
    "data": { "alerteId": "01a2bb1f-…" },
    "android": { "priority": "high", "ttl": "86400s",
      "notification": { "channel_id": "ouvertures", "tag": "01a2bb1f-…", "visibility": "PRIVATE" } } } }
```

### Données

| Objet | Changement |
| --- | --- |
| `/donnees/notifications.json`, droits 0600 | Nouveau : téléphones inscrits (`id`, adresse, `actives`, sujet du jeton, `vuLe`) et, par alerte, ce qui a déjà été envoyé |
| Sauvegarde sur le NAS | Ce fichier n'y entre pas : chaque téléphone se réinscrit à l'ouverture de l'application |
| Mesure technique `notifications` | `normale`, `injoignable` ; absente sans clé Firebase |
| Alerte `notifications_en_echec` | Gravité `erreur`, `cible` : `{ genre: mesure, id: notifications }` |
| Variable `NESTOR_IA_NOTIFICATIONS_CLE` | Clé du compte de service Firebase, en base64, dans Portainer seulement |
| `config/*.yaml` | Aucun changement |

Retour arrière : une version antérieure du hub ignore ce fichier et cette variable.

### AD-41 — Le hub envoie lui-même, par Firebase
- **Binds:** E06-REQ-28, INV-1, INV-2, [ADR-0019](../../../../../docs/architecture/adr/0019-notifications-envoyees-par-le-hub-firebase.md)
- **Prevents:** une chaîne de services à entretenir entre l'alerte et le téléphone.
- **Rule:** Un nouveau paquet `notifications` s'abonne aux alertes, trie et appelle l'API HTTP v1 de Firebase, en HTTPS sortant. Aucune bibliothèque de plus : la signature vient de `golang-jwt`, déjà présente.
- **Rule:** Un envoi ne bloque jamais une alerte, une commande ou un scénario. Sans clé, le hub fonctionne comme aujourd'hui.
- **Rule:** L'APK utilise `expo-notifications` avec l'adresse Firebase native. Ni compte Expo, ni service d'envoi d'Expo.

| Critère | **A. Hub vers Firebase (retenu)** | B. Hub vers AWS, puis Firebase | C. Service d'envoi d'Expo | D. ntfy, sans Google |
| --- | --- | --- | --- | --- |
| Pièces à ajouter | Un paquet du hub | Fonction, table et droits AWS, plus un paquet du hub | Un paquet du hub, un compte Expo | Un serveur joignable, une seconde application |
| AWS en panne | Les notifications partent | Rien ne part | Les notifications partent | Selon le serveur |
| Téléphone sans compte Google rattaché | Inscrit sur le Wi-Fi | À concevoir | Inscrit sur le Wi-Fi | Oui |
| Qui lit le texte | Google | AWS et Google | Expo et Google | Le serveur ntfy |
| Prévient si le hub est arrêté | Non : voir AD-49 | Possible | Non | Non |
| Coût mensuel | 0 € | Quelques centimes au plus | 0 € | 0 € ou un serveur |

### AD-42 — Trois familles, trois façons de déranger
- **Binds:** E06-REQ-28, 69, contre-mesure de 3 notifications par jour
- **Prevents:** un téléphone qui sonne pour une pile à 19 %, ou une porte ouverte annoncée le lendemain.
- **Rule:** Le hub choisit la famille d'après le `type` et la `gravite` (AD-12). Un type inconnu suit sa gravité. Le tri est une table du paquet `notifications` : la story 3.5 (ouvertures et fermetures, maison vide) pourra y ajouter une notification immédiate.

| Famille (canal Android) | Alertes | Quand | Son au départ |
| --- | --- | --- | --- |
| **Ouvertures** | `ouverture_oubliee` et ses rappels (story 3.3) | Tout de suite | Oui |
| **Pannes** | Toutes les alertes de gravité `erreur`, sauf `notifications_en_echec` | Après 2 minutes, si la panne dure encore | Oui |
| **À surveiller** | Les autres alertes de gravité `alerte` : pile, lien Zigbee, horloge, Raspberry Pi | Un seul résumé par jour, à 19 h, s'il y a du nouveau | Non |

- **Rule:** Chaque famille est un canal Android : chacun règle le son, la vibration ou la coupure dans les réglages de son téléphone. La nuit relève du mode « Ne pas déranger » du téléphone ; NestorIA n'ajoute pas d'horaire.
- **Rule:** Une même condition (même type, même équipement) qui revient n'est notifiée qu'une fois par 24 h, sauf les ouvertures.
- **Limite:** pas de plafond dur à 3 par jour : il cacherait une vraie panne. Le hub compte les envois dans ses logs, et la moyenne se vérifie à la recette.

### AD-43 — Une notification par alerte, même après une coupure
- **Binds:** E06-REQ-29, 70, 71
- **Prevents:** dix notifications pour une passerelle en panne, ou les mêmes à chaque redémarrage du hub.
- **Rule:** Les pannes ouvertes pendant les 2 minutes d'attente partent ensemble : « 4 pannes dans la maison », suivi des messages.
- **Rule:** Le hub enregistre ce qu'il a envoyé, par téléphone. Un redémarrage ne renvoie rien.
- **Rule:** Quand toutes les alertes d'une notification sont résolues, un second envoi de même étiquette la remplace par « Terminé », sans son. Une alerte résolue avant son envoi n'est jamais notifiée.
- **Rule:** Un envoi échoué est retenté avec un délai croissant de 1 à 15 minutes, tant que l'alerte est ouverte. Au retour d'internet, les alertes encore ouvertes partent en une notification, avec leur heure de début.
- **Limite:** un envoi dont la réponse se perd peut arriver deux fois. L'étiquette fait que la seconde remplace la première.

### AD-44 — Les rappels d'ouverture viennent de la story 3.3
- **Binds:** E06-REQ-75, E03-REQ-31 à 34
- **Prevents:** deux horloges de rappel, une dans les scénarios et une dans les notifications.
- **Rule:** La story 3.3 décide quand rappeler. Chaque fait `ouverte` ou `rappel` donne une notification, soit 3 au plus par ouverture. La clé anti-doublon est l'alerte et le nombre de rappels.
- **Rule:** Un rappel remplace la notification précédente et sonne de nouveau. Un rappel manqué pendant une coupure n'est pas rejoué : seul l'état actuel part.
- **Rule:** « Laisser ouvert » arrête aussi les notifications. Le bouton est sur l'alerte dans l'application (story 6), pas dans la notification.
- **Délais** (VinZ & Caro, 25/12/2026, story 3.3) : la porte alerte à 30 s, puis 5 et 30 minutes ; les balcons et la fenêtre de la chambre Bébé à 15 min, puis 45 min et 2 h.
- **Domoticz :** ses alertes d'ouverture restent en service jusqu'à la recette. Une personne coupe alors, dans `Devices_Ouvertures.lua`, la seule surveillance de la durée (le SMS). Le message à chaque ouverture et fermeture y reste jusqu'à la story 3.5. D'ici à la recette, certaines alertes arrivent deux fois.
- **Dépendance:** contrat d'alerte de la story 3.3. Sans elle, cette story se livre avec les pannes et le résumé.

### AD-45 — Un texte utile, et ce que Google voit
- **Binds:** INV-3, OQ-16
- **Prevents:** une donnée privée envoyée sans décision.
- **Rule:** Le texte est le message de l'alerte : nom de l'équipement, état, durée. Il ne contient ni nom de personne, ni présence, ni adresse, ni jeton.
- **Rule:** La visibilité est `PRIVATE` : un écran verrouillé réglé pour masquer le contenu sensible n'affiche que l'application.
- **À savoir:** Firebase transporte ce texte. Google peut donc lire « Porte : ouverte depuis 5 minutes ». OQ-16 ne parlait que d'AWS : choix nouveau, validé le 25/12/2026.

| Critère | **A. Texte de l'alerte (retenu)** | B. « Nouvelle alerte dans la maison » | C. Texte chiffré pour chaque téléphone |
| --- | --- | --- | --- |
| Utile sans ouvrir l'application | Oui | Non | Oui |
| Google lit le contenu | Oui | Non | Non |
| Code propre à Android | Aucun | Aucun | Module natif à écrire et à maintenir |

### AD-46 — Chaque téléphone s'inscrit, à la maison ou dehors
- **Binds:** E06-REQ-68, 74, INV-3
- **Prevents:** une liste de téléphones tenue à la main, ou un téléphone oublié qui reçoit tout pour toujours.
- **Rule:** L'application s'inscrit par l'accès en cours, local ou distant. Elle recommence quand son adresse Firebase change, et une fois par semaine à l'ouverture.
- **Rule:** Le hub oublie un téléphone que Firebase déclare inconnu (`UNREGISTERED`), ou qui ne s'est pas réinscrit depuis 90 jours, durée de l'accès provisoire (AD-5).
- **Rule:** Seuls les administrateurs s'inscrivent. L'auteur de l'inscription est au journal (INV-6).
- **Limite:** un téléphone perdu reçoit encore les alertes jusqu'à sa coupure par `PUT … "actives": false`. La révocation (stories 4 et 5.5) devra aussi effacer son inscription.
- **Limite:** la personne sans compte Google rattaché s'inscrit la première fois sur le Wi-Fi de la maison, donc au retour.

### AD-47 — Dans l'application : demander une fois, ouvrir au bon endroit
- **Binds:** E06-REQ-67, 68, 74
- **Prevents:** une permission demandée sans explication, qu'Android ne reproposera pas.
- **Rule:** Après la première connexion réussie, une carte propose « Être prévenu des alertes », avec « Activer » et « Plus tard ». La permission Android n'est demandée qu'après « Activer ».
- **Rule:** Réglages, catégorie « Ce téléphone », gagne une ligne « Notifications » : activées, coupées ou refusées par Android ; un interrupteur ; « Envoyer un essai » ; un lien vers les réglages Android des trois familles.
- **Rule:** Un appui ouvre l'onglet Alertes sur l'alerte, mise en évidence. Si elle est terminée ou absente, l'écran le dit ; si la maison ne répond pas, le texte de la notification reste affiché.
- **Rule:** Application à l'écran, aucune notification d'alerte ne s'affiche : la pastille de l'onglet Alertes suffit. La notification d'essai, demandée par la personne, s'affiche.
- **Rule:** L'icône est une silhouette blanche de NestorIA, à dessiner et à valider au build (DESIGN.md).
- **Hors périmètre:** le web et la tablette. Leurs notifications passent par un autre mécanisme.

### AD-48 — Internet coupé : l'essentiel, sans service permanent
- **Binds:** E06-REQ-30, 71, OQ-15
- **Prevents:** une icône permanente et une batterie usée sur chaque téléphone, pour un cas rare.
- **Constat:** la tâche périodique d'Expo exige une connexion : son code Android impose `NetworkType.CONNECTED` (`expo-background-task`, lu le 24/12/2026). Elle risque donc de ne pas partir quand la box a perdu internet [À CONFIRMER sur téléphone]. Elle ne passe de toute façon qu'au mieux toutes les 15 minutes.
- **Rule:** internet coupé, un téléphone connecté au Wi-Fi montre les alertes quand l'application est ouverte, comme aujourd'hui. Le courriel d'AWS (AD-49) prévient, par le réseau mobile, que la maison est coupée. Au retour d'internet, les alertes encore ouvertes partent (AD-43).
- **Écart validé le 25/12/2026:** E06-REQ-30 et OQ-15 prévoyaient une notification sur le Wi-Fi local. Le choix retenu couvre l'information principale, « la maison est coupée », mais pas une fenêtre oubliée pendant la coupure.

| Critère | **A. Courriel, puis rattrapage (retenu)** | B. Service permanent dans l'APK | C. Lecture toutes les 15 minutes |
| --- | --- | --- | --- |
| Pi arrêté ou courant coupé | Prévenu | Détectable, à la maison seulement | Idem |
| Fenêtre oubliée pendant une coupure | Au retour d'internet | En quelques secondes, à la maison | En 15 minutes ou plus, sans garantie |
| Hors de la maison | Prévenu | Rien | Rien |
| Batterie et écran | Aucun effet | Icône permanente ; consommation à mesurer | Faible |
| Code | Modèle AWS seulement | Module Android natif | Module natif, sans la contrainte d'Expo |
| Essai possible avant le 4 janvier | Oui | Non | Non |

### AD-49 — AWS prévient quand la maison se tait
- **Binds:** E06-REQ-72, E05 AD-23 (point laissé à cette story)
- **Prevents:** une maison coupée du monde que personne ne remarque, surtout pendant une absence.
- **Rule:** Une alarme CloudWatch additionne les signes de vie (`Ping.Success`) et les réponses (`PublishIn.Success`) reçus par IoT Core. Aucun pendant 15 minutes : un courriel part par SNS. Un second part au retour.
- **Rule:** Il faut les deux mesures. Le hub n'envoie plus de signe de vie quand il répond à l'application : le 24/12 à 22 h 31 UTC, on relève 0 signe de vie et 55 réponses en 5 minutes. Avec une seule mesure, l'alarme aurait sonné à tort. Leur somme n'est jamais passée sous 5 par tranche de 5 minutes, sur 30 heures.
- **Rule:** Aucun changement dans le hub. L'absence de donnée compte comme un silence.
- **Rule:** Le texte du courriel est neutre : « La maison ne répond plus depuis 15 minutes : internet, le courant ou le hub. »
- **Limite:** l'alarme voit toutes les liaisons IoT du compte AWS. Il n'y en a qu'une aujourd'hui ; un autre projet IoT dans ce compte la fausserait.
- **Limite:** une mise à jour du Pi ne déclenche rien si elle dure moins de 15 minutes.

| Critère | **A. Alarme et courriel (retenu)** | B. Fonction AWS qui envoie aussi par Firebase |
| --- | --- | --- |
| Canal | Courriel, notifié par l'application de messagerie | Notification NestorIA |
| À garder dans AWS | Une adresse de courriel par personne | Clé Firebase et adresses des téléphones |
| Code | Aucun | Fonction, stockage, synchronisation avec le hub |
| Tombe en panne avec Firebase | Non | Oui |

### AD-50 — Le canal se surveille lui-même
- **Binds:** E06-REQ-73, E01 AD-39, AD-42
- **Prevents:** un silence pris pour « tout va bien ».
- **Rule:** La mesure `notifications` passe à `injoignable` au premier envoi refusé ou sans réponse, et revient à `normale` au premier envoi réussi. Sans envoi, le hub vérifie sa clé auprès de Google une fois par jour.
- **Rule:** L'alerte `notifications_en_echec` s'ouvre après 1 heure d'échec avec internet en marche. Elle se lit dans l'application, puisqu'elle ne peut pas être notifiée.
- **Rule:** Les logs disent la famille, le nombre de téléphones et le résultat, jamais l'adresse ni la clé.

### Android : ce qui peut encore bloquer

- Une application arrêtée par « Forcer l'arrêt » ne reçoit plus rien jusqu'à sa réouverture.
- Samsung peut mettre une application en veille. À régler sur « Jamais en veille » à la recette, si l'essai arrive en retard.
- Téléphone éteint ou sans réseau : Firebase garde le message 24 heures.

### Livraison

| Étape | Contenu | Le Pi est-il mis à jour ? | Vérifiable à distance |
| --- | --- | --- | --- |
| **1. Maison muette** | Alarme et courriel (AD-49) dans `distant.yaml` ; droits CloudWatch et SNS de la CI dans `amorce.yaml` | Non : `deploy/aws` ne fait pas partie de `CHEMINS_PUBLICATION` | Oui, par l'état de l'alarme ; la coupure réelle attend le retour |
| **2. Notifications** | Hub, application, APK | **Oui, une fois** | Oui, avec Portainer joignable : essai, puis une vraie alerte |
| **3. Au retour** | Inscription sur le Wi-Fi, internet coupé, coupure de l'alerte Domoticz, moyenne sur un mois | Non | Non |

Les deux premières étapes sont indépendantes. Elles suivent l'ordre des PR : après la story 3.3 pour les rappels.

**Étapes humaines**, à écrire dans le wiki au build :

1. **Firebase**, 10 minutes, dans un navigateur : créer un projet gratuit, sans Analytics ; y déclarer l'application Android `io.github.vzwingma.nestor.ia` ; télécharger `google-services.json`.
2. **GitHub** : mettre ce fichier dans un secret du dépôt. Il n'ouvre aucun droit d'envoi, mais le dépôt est public.
3. **Google Cloud** : créer un compte de service qui n'a que le rôle « Firebase Cloud Messaging API Admin », et sa clé. La mettre dans Portainer. Volée, elle permettrait d'envoyer de fausses notifications, et rien d'autre.
4. **AWS** : mettre à jour la pile d'amorçage avant l'étape 1, puis confirmer l'abonnement reçu par courriel, une fois par personne.
5. **Téléphones** : installer le nouvel APK, activer, envoyer un essai.

Aucune clé ne passe par une session d'agent.

### Coût

| Poste | Prix | Par mois |
| --- | --- | --- |
| Firebase Cloud Messaging | Gratuit, offre Spark, sans carte bancaire | 0 $ |
| Alarme CloudWatch, 2 mesures | 10 gratuites, puis 0,10 $ chacune ; le compte n'a aucune alarme à Paris | 0 $ |
| Courriels SNS | 1 000 gratuits, puis 2 $ les 100 000 | 0 $ |
| **Total** | | **0 $**, 0,20 $ si l'offre gratuite d'alarmes est prise ailleurs |

### Tests et recette

- **Go, hub :** tri de chaque type, attente et regroupement, une fois par 24 h, redémarrage, rattrapage, `UNREGISTERED`, clé absente ou refusée, aucune adresse ni clé dans les logs. Un faux Firebase rejoint `nestor-ia-sim`.
- **Intégration et Bruno :** les trois routes, en local et par le canal distant.
- **Playwright :** carte de proposition, ligne de Réglages, ouverture sur une alerte. Le navigateur ne reçoit pas de vraie notification.
- **AWS :** `cfn-lint`, puis alarme mise en état d'alerte à la main par une personne.
- **Recette sur les deux Samsung :** application ouverte, fermée, téléphone en veille une nuit ; appui ; panne provoquée ; porte laissée ouverte ; internet coupé 20 minutes.

### Stack

| Nom | Version | Usage |
| --- | --- | --- |
| `expo-notifications` | ~58.1.12 (Expo SDK 58) | Permission, canaux, adresse, appui |
| Firebase, API HTTP v1 | `v1/projects/{projet}/messages:send` | Envoi |

Google remplace peu à peu l'adresse `token` par un identifiant d'installation (`fid`). Pendant la transition, `token` accepte les deux : le hub garde donc une valeur opaque.

### Vérification de conception

- Archify, à modifier au build : module `notifications` dans `architecture-hub` (il dépend d'`alertes`) ; Firebase et l'alarme dans `architecture-globale` ; appareils, mesure et alerte dans `erd-modele`.
- `docs/architecture/architecture.md` place les notifications dans AWS (§4) : à corriger au build, avec l'ADR-0019.
- Contrôle d'écart non lancé : aucun code n'est modifié.

### À vérifier au début du build

- Le remplacement par étiquette change bien de canal, et n'émet aucun son pour « Terminé ».
- L'APK construit par GitHub Actions embarque `google-services.json`, avec l'icône changée par AD-14.
- L'alarme à deux mesures passe en alerte quand aucune des deux n'a de donnée.

Sources lues le 24/12/2026 : [notifications d'Expo SDK 58](https://docs.expo.dev/versions/v58.0.0/sdk/notifications.md), [envoi direct par Firebase](https://docs.expo.dev/push-notifications/sending-notifications-custom.md), [tâches en arrière-plan d'Expo](https://docs.expo.dev/versions/v58.0.0/sdk/background-task.md), [format des messages Firebase](https://firebase.google.com/docs/reference/fcm/rest/v1/projects.messages.md.txt), [compte de service](https://firebase.google.com/docs/cloud-messaging/send/v1-api.md.txt), [durée de vie des adresses](https://firebase.google.com/docs/cloud-messaging/manage-tokens), [prix de Firebase](https://firebase.google.com/pricing/?hl=fr), [mesures d'IoT Core](https://docs.aws.amazon.com/iot/latest/developerguide/metrics_dimensions.html), [prix de CloudWatch](https://aws.amazon.com/cloudwatch/pricing/). Prix de SNS à Paris et mesures d'IoT Core lus dans le compte AWS, en lecture seule.

## Story 6 : régler le chauffage et faire taire une ouverture oubliée

> **Conception validée par VinZ & Caro le 25/12/2026, avec l'onglet « Températures » qu'ils ont demandé.** Le build attend leur demande. Décisions AD-51 à AD-57. Fiche : [Régler le chauffage et faire taire une ouverture oubliée](../tickets/story-regler-le-chauffage-et-faire-taire-une-ouverture-oubliee.md), E06-REQ-31, 33 et 77 à 86.

**En bref.** L'application gagne un onglet « Températures » : le cadran validé le 23/12/2026 et les mesures de chaque pièce. Une ouverture oubliée gagne un bouton « Laisser ouvert ». Le hub reçoit un seul ajout, les limites du thermostat. Ni route, ni variable, ni ressource AWS de plus.

![États du cadran et bouton « Laisser ouvert »](../ux-epic-application-v1/mockups/chauffage-etats.png)

### Constats de la story 6

| Constat | Conséquence |
| --- | --- |
| Le hub accepte déjà une consigne, à la maison comme à distance (E02 story 2, E05 story 3) | L'écran suffit pour commander |
| Il répond 202 avec `demande`, que le thermostat confirme en quelques secondes ou minutes, 5 min au plus (E02 AD-14) | L'écran montre deux valeurs, demandée et en place (AD-53) |
| Aucune route ne donne les bornes, le pas ni la valeur du hors gel | Champ `limites` à ajouter au hub (AD-54) |
| Pendant une commande, l'application ignore un second appui sur le même équipement | Plusieurs appuis sur « + » se perdraient : à changer pour le cadran (AD-52) |
| La story 3.4 (PR 108, pas encore fusionnée) change la consigne à certaines phases et garde un réglage manuel jusque-là (E03-REQ-26) | L'écran annonce ce prochain réglage (AD-55) |
| `GET /pieces` et `GET /maison` donnent déjà température, humidité et heure de chaque pièce ; l'Entrée n'a pas de capteur | Aucun ajout au hub pour l'onglet (AD-57) |
| La story 2 ajoute « État » sur téléphone, la story 8 « Scénarios » sur le web | 5 onglets sur téléphone, 6 sur le web (AD-57) |

### Modèle et API

`Equipement` gagne `limites`, facultatif, présent pour un `thermostat` dans `GET /equipements`, `GET /equipements/{id}` et `GET /maison` :

```json
{ "nom": "Chauffage", "type": "thermostat",
  "etat": { "consigne": 21, "temperature": 21.4, "regime": "normal" },
  "limites": { "consigne": { "min": 10, "max": 30, "pas": 0.5, "horsGel": 10 } } }
```

Ces valeurs sont celles que le hub contrôle déjà (E02 AD-13, AD-15). Rien n'est enregistré ; aucune configuration ni migration.

| Route utilisée | Quand |
| --- | --- |
| `POST /equipements/{id}/commandes`, `{ "capacite": "consigne", "valeur": 19.5 }` | Un réglage terminé |
| `GET /scenarios` | À l'ouverture de l'onglet, puis chaque minute tant qu'il est affiché |
| `PUT /alertes/{id}/rappels`, `{ "valeur": "arretes" }` | « Laisser ouvert » ; route conçue par la story 3.3 d'E03 |

### Déroulé d'un réglage

```mermaid
stateDiagram-v2
  [*] --> EnPlace
  EnPlace --> AEnvoyer: curseur, − ou +
  AEnvoyer --> Envoi: doigt levé, ou 1 s sans appui
  Envoi --> Demandee: 202
  Envoi --> EnPlace: 200, déjà en place
  Envoi --> EnPlace: refus, phrase affichée
  Demandee --> EnPlace: thermostat confirme
  Demandee --> SansSuite: 5 min sans confirmation
  SansSuite --> AEnvoyer: nouveau réglage
```

### AD-51 — Un onglet « Températures », seul endroit du cadran
- **Binds:** E06-REQ-31, 78, 82, 84, 85
- **Prevents:** un cadran caché derrière une tuile du Salon, ou deux cadrans à tenir d'accord.
- **Rule:** Demande de VinZ & Caro du 25/12/2026. L'onglet se place après Maison. Sur téléphone : le thermostat, puis une tuile par pièce avec température et humidité.
- **Rule:** Sur écran large en paysage : le plan à gauche, avec température et humidité dans chaque pièce, et le thermostat dans le panneau de droite. Même seuil et mêmes proportions que l'accueil.
- **Rule:** Ce plan ne montre ni lumières ni volets. Les tuiles des pièces et le plan se lisent seulement ; un appui ne fait rien.
- **Rule:** Le Salon garde une tuile « Chauffage » sur l'accueil. Un appui ouvre l'onglet ; il ne commande rien.
- **Rule:** « Mesure du thermostat » peut différer de la température du Salon, qui vient du capteur climat.
- **Rule:** Thermostat injoignable : cadran grisé, « Injoignable », sans réglage. Régime `arret` : le cadran reste utilisable, avec un avertissement.

![Onglet « Températures », sur téléphone et sur grand écran](../ux-epic-application-v1/mockups/onglet-temperatures.png)

### AD-52 — Un réglage terminé, une seule commande
- **Binds:** E06-REQ-77, INV-6
- **Prevents:** six appuis sur « + » qui donnent six messages radio et six lignes de journal, ou dont cinq se perdent.
- **Rule:** Curseur : la commande part quand le doigt se lève. « − » et « + » : elle part 1 s après le dernier appui. « Hors gel » : tout de suite, sans confirmation.
- **Rule:** Changer d'onglet pendant cette seconde envoie la valeur affichée. Quitter l'application aussi.
- **Rule:** Si une commande est en cours, l'application garde la dernière valeur choisie et l'envoie après la réponse. Elle ne renvoie jamais une valeur d'elle-même (AD-4).
- **Rule:** Seul le curseur se fait glisser. Toucher l'arc ailleurs ne fait rien, pour ne pas passer à 30° par erreur.

### AD-53 — Montrer la demande, puis la confirmation
- **Binds:** E06-REQ-31, 78, 79, E02 AD-14, E06 AD-4
- **Prevents:** une consigne annoncée comme appliquée alors que le thermostat ne l'a pas reçue.
- **Rule:** Le titre du cadran dit d'où vient la valeur : « À envoyer », « Demandée » (`demande` du hub) ou « Consigne » (`etat.consigne`).
- **Rule:** Si la demande suivie disparaît et que la consigne en place est différente, l'application écrit « Le thermostat n'a pas confirmé 19,5°. Il reste réglé sur 21°. » jusqu'au prochain réglage ou au changement d'onglet.
- **Rule:** Ce délai n'entre pas dans le délai ressenti (E06-REQ-18), qui mesure les commandes confirmées tout de suite.
- **Limite:** onglet fermé, un échec ne se voit que par la consigne inchangée. Le hub n'ouvre pas d'alerte (E02 AD-14).

### AD-54 — Les limites viennent du hub
- **Binds:** E06-REQ-80, AD-2
- **Prevents:** un APK à réinstaller sur chaque téléphone si le thermostat ou le hors gel change.
- **Rule:** Le hub publie `limites` à partir des constantes de son contrôle des commandes. L'application n'écrit aucune de ces valeurs.
- **Rule:** Sans `limites` (hub plus ancien), l'onglet montre la consigne et les mesures, sans réglage. L'application peut donc être publiée avant la mise à jour du Pi.

| Critère | **A. Champ `limites` du hub (proposé)** | B. Écrites dans l'application |
| --- | --- | --- |
| Changer une limite | Nouvelle image du hub | Image du hub, web et APK des deux téléphones |
| Hub à mettre à jour pour cette story | Oui, une fois | Non |
| Écran et contrôle du hub | Toujours d'accord | Peuvent diverger |

### AD-55 — Le prochain réglage automatique est annoncé
- **Binds:** E06-REQ-81, E03-REQ-26, 61, E03 AD-18
- **Prevents:** « j'avais mis 22 et c'est revenu à 19 tout seul », ou un hors gel choisi à la main qui ne tient pas jusqu'au retour.
- **Rule:** L'application lit les scénarios actifs qui visent le thermostat, garde ceux qui ont `prochaine` et `valeurRetenue`, et affiche le plus proche : « Réglage automatique à 23:00 : 19° ». Elle ne calcule aucune règle.
- **Rule:** Consigne au hors gel et prochain réglage plus haut : « Pour garder le hors gel en votre absence, passez la maison en Vacances. »
- **Rule:** Sans ces champs, la ligne n'apparaît pas. Avant la PR 108, elle est donc absente et la story marche sans elle.
- **Limite:** un départ ou un retour peut changer la consigne avant cette heure (E03 AD-21). La valeur annoncée est celle de la présence et du mode du moment.
- **Limite:** jusqu'à la mise en service de la PR 108, ce sont les scènes de Domoticz qui remplacent un réglage manuel, sans que l'écran l'annonce.

### AD-56 — « Laisser ouvert » là où l'on voit l'ouverture
- **Binds:** E06-REQ-33, 83, E03-REQ-33
- **Prevents:** des rappels que l'on ne sait pas arrêter, ou un bouton sans effet.
- **Rule:** Le bouton est sur l'alerte `ouverture_oubliee`, dans l'onglet Alertes, et sous l'ouverture concernée dans sa pièce (par la `cible` de l'alerte).
- **Rule:** Il apparaît seulement si `rappels.prochainLe` existe. `rappels.arretesLe` présent : « Rappels arrêtés jusqu'à la fermeture ». Ni l'un ni l'autre : « Dernier rappel envoyé ».
- **Rule:** Pas de confirmation, et pas d'annulation (choix de la story 3.3). L'alerte reste en cours jusqu'à la fermeture.
- **Rule:** 409 `alerte_resolue` : « Déjà refermé. », puis relecture.
- **Dépendance:** contrat proposé par la story 3.3, pas encore validé. S'il change, cette décision suit. Le bouton dans une notification appartient à la story 5.

### AD-57 — Des mesures datées, et des onglets qui tiennent
- **Binds:** E06-REQ-84, 85, 86
- **Prevents:** une vieille température prise pour l'actuelle, ou un nom d'onglet coupé.
- **Rule:** Les mesures sont celles déjà lues pour l'accueil : aucune requête, aucun coût de plus.
- **Rule:** Capteur injoignable ou muet (alerte ouverte, ou 24 heures sans nouvelles pour un invité, qui ne reçoit pas les alertes) : mesure estompée avec une petite icône, sans son âge, qui se lit dans l'onglet État (VinZ & Caro, 27/12/2026). Partout : les deux plans, le panneau d'une pièce, les tuiles et la mesure du thermostat. Capteur qui n'a rien publié : « Inconnu ».
- **Rule:** Une pièce sans capteur climat n'a pas de tuile. Sur le plan, elle garde son nom seul.
- **Rule:** Ordre des onglets : Maison, Températures, Scénarios, État, Alertes, Réglages, sur le téléphone comme sur le web (VinZ & Caro, 26/12/2026). Sur téléphone, Alertes est réuni à État (AD-91). Chaque story ajoute le sien à sa place.
- **À vérifier au build :** « Températures » entier avec 5 onglets sur les deux Samsung, à la taille de texte réglée. Sinon, raccourcir en « Temp. », lu en entier par TalkBack.

### AD-91 — Sur téléphone, les alertes dans l'onglet État
- **Binds:** E06-REQ-19, 47, 73
- **Prevents:** deux onglets du téléphone qui disent presque la même chose.
- **Rule:** Sur téléphone (plus petit côté d'écran sous 600 px, AD-21), pas d'onglet Alertes : la liste des alertes et ses filtres suivent le plan de l'onglet État. La tablette et l'ordinateur gardent les deux onglets, et le journal à côté des alertes (AD-71).
- **Rule:** Rien n'est dit deux fois : « Ce qui ne va pas » ne garde que les pannes sans alerte ouverte ; une passerelle dont l'alerte est ouverte n'est dite que dans son alerte, avec le nombre d'équipements sans nouvelles.
- **Rule:** Le bilan compte aussi les alertes hors de la vue Maison (NAS, Raspberry Pi, hub), puisqu'elles sont à l'écran. Complète AD-22 sur téléphone.
- **Rule:** L'adresse `/alertes` d'une notification mène à État, l'alerte en tête et au-dessus du plan jusqu'à ce qu'on quitte l'onglet.
- **Rule:** « Laisser ouvert » suit l'alerte : c'est la seule commande de l'onglet, avec le relevé du maillage.

### Livraison de la story 6

1. Hub : `limites` (`openapi.yaml`, Bruno, test d'intégration, Playwright). Corriger au passage la borne basse de `Etat.consigne` dans le contrat, restée à 5 °C.
2. Application : onglet, cadran, mesures des pièces, « Laisser ouvert ». Une fusion publie le web ; l'APK se construit à la main (AD-9).
3. Étape humaine : mettre à jour la pile du hub dans Portainer, puis installer l'APK.

La story 3.3 doit être livrée avant. Si elle prend du retard, le chauffage peut sortir seul. Retour arrière : revert de la PR, sans migration.

### Tests et recette de la story 6

- **Unitaires :** pas et bornes du cadran, commandes groupées, valeur choisie pendant un envoi, demande sans suite, choix du prochain réglage, hub sans `limites`.
- **Playwright, maison simulée :** les cas de la [fiche](../tickets/story-regler-le-chauffage-et-faire-taire-une-ouverture-oubliee.md#verification), avec la fausse box Tydom.
- **À distance :** une consigne envoyée en 4G, revue dans Domoticz Ext, puis remise.
- **Au retour :** la même sur le Wi-Fi, internet coupé, vérifiée sur le thermostat ; une porte laissée ouverte, puis « Laisser ouvert ».

### Vérification de conception de la story 6

- Archify, au build : `erd-modele` reçoit `limites` sur l'équipement ; `architecture-hub` et `architecture-globale` ne changent pas. Documents : [docs/hub/api.md](../../../../../docs/hub/api.md), [docs/hub/modele-donnees.md](../../../../../docs/hub/modele-donnees.md).
- Pas d'ADR : ces choix se défont sans migration.
- Contrôle d'écart non lancé : aucun code n'est modifié.

## Story 7 : l'historique des mesures en graphes

> **Conception validée par VinZ & Caro le 25/12/2026, avec toutes les mesures.** Le build attend leur demande. Les détails d'AD-88 et AD-89 ont été écrits après leur choix, d'après les maquettes montrées. Décisions AD-81 à AD-89. Fiche : [Consulter l'historique des mesures en graphes](../tickets/story-consulter-l-historique-des-mesures-en-graphes.md), E06-REQ-34 et 101 à 110.

**En bref.** Sur le web et la tablette, un appui sur une pièce de l'onglet « Températures » ouvre ses graphes : jour, semaine, mois, année. Rien sur le téléphone ni pour l'invité (VinZ & Caro, 25/12/2026). La story ne touche que l'application. Les mesures et la route de lecture viennent de la story 5.6 (E05). Ni bibliothèque, ni ressource AWS de plus.

![Une pièce sur un jour, comparée, et sur un mois](../ux-epic-application-v1/mockups/historique-piece.png)

Valeurs inventées pour les images.

### Constats de la story 7

| Constat (commit `fe6aa13`) | Conséquence |
| --- | --- |
| Six onglets sur grand écran, cinq sur téléphone (AD-91) | Pas de septième onglet (AD-81) |
| Dans l'onglet « Températures », un appui sur une pièce ne fait rien (AD-51) | Ce geste est libre |
| `react-native-svg` dessine déjà le cadran sur le web | Il suffit pour les graphes (AD-85) |
| La story 5.6 fait servir l'historique par le hub, qui le demande au stockage en ligne, MongoDB Atlas | Même appel sur le Wi-Fi et dehors, sans compte Google sur le Wi-Fi ; rien sans internet (AD-86) |
| Domoticz a 56 mesures avec graphes ; cinq pièces ont un capteur climat | Le choix des mesures est en AD-82 |

### Contrat lu par l'application

Tenu par la story 5.6, validée le même jour (E05 AD-70 à AD-78). L'application n'ajoute rien au hub.

```http
GET /api/v1/historique?series=<uuid>.temperature,<uuid>.temperature&periode=semaine&date=2026-12-20
```

```json
{ "periode": "semaine", "de": "2026-12-13T23:00:00Z", "a": "2026-12-20T23:00:00Z", "pas": "…",
  "debuts": ["2026-12-13T23:00:00Z", "…"],
  "series": [{ "serie": "<uuid>.temperature", "unite": "celsius", "premiere": "2026-11-02T10:00:00Z",
    "moy": [19.4, null], "min": [19.1, null], "max": [19.8, null] }] }
```

| Point | Règle du contrat |
| --- | --- |
| Trou | `null` : pas de donnée. Une valeur inchangée est répétée ; après le dernier signe de vie, 2 h au plus : un arrêt du hub plus court ne se voit pas |
| Unité | `celsius`, `pourcent` ou `proportion` |
| Finesse | Jour : 10 min. Semaine : 1 h. Mois : 3 h. Année : 1 jour |
| Découpage | Jours et mois à l'heure de Paris, changements d'heure compris |
| Première mesure | `premiere` borne « précédent » |
| Limite | 8 séries par requête |
| Allumé, ouvert | `moy` est la part du temps, de 0 à 1 ; `nombre` compte les passages à allumé ou ouvert |
| Semaine fine | `pas=PT10M`, 4 séries au plus, sans `min` ni `max` |
| Droits | `utilisateur` ; séries `raspberry_pi` : `admin` ; l'invité est refusé |
| Refus | 400 `requete_invalide` (date future, forme illisible) ; 422 `serie_inconnue` |
| Panne | 503 `historique_injoignable` |

### Déroulé d'une lecture

```mermaid
sequenceDiagram
  participant P as Personne
  participant A as Application
  participant H as Hub
  participant C as Stockage (story 5.6)
  P->>A: Appui sur le Salon
  A->>H: GET /historique, températures du jour
  A->>H: GET /historique, humidités du jour
  H->>C: Lire la période
  alt Historique lu
    C-->>H: Moyenne, min, max, trous
    H-->>A: 200
    A-->>P: Deux graphes, trous hachurés
  else Internet coupé
    H-->>A: 503 historique_injoignable
    A-->>P: « Historique injoignable », Réessayer
  end
```

### AD-81 — Ouvert depuis la pièce, sans nouvel onglet
- **Binds:** E06-REQ-101, 108, AD-51, AD-57, AD-64
- **Prevents:** un onglet de plus, à cacher sur le téléphone.
- **Rule:** Web et tablette seulement (VinZ & Caro, 25/12/2026) : écran large et en paysage, même seuil que les vues techniques (`ecranLarge`). Ailleurs, un appui ne fait rien, comme aujourd'hui.
- **Rule:** Une pièce du plan qui a au moins une mesure, Entrée comprise, ouvre l'écran « Historique », sur toute la largeur, température à gauche et humidité à droite. La flèche ramène au plan et au cadran. « Voir l'historique », sous le cadran, ouvre celui du chauffage.
- **Limite:** c'est l'application qui ne montre pas l'écran sur un téléphone. Le hub ne distingue pas les appareils ; il ne refuse que l'invité.
- **Rule:** L'invité garde des tuiles sans appui, et l'application n'envoie aucune requête en son nom.
- **Remplace :** « un appui ne fait rien » (AD-51), pour l'administrateur et l'utilisateur.

| Critère | **A. Depuis la pièce (proposé)** | B. Onglet « Historique » | C. Dans Réglages |
| --- | --- | --- | --- |
| Appuis pour voir le Salon | 2 | 2 | 3 |
| Onglets | Inchangés | Un de plus, absent sur téléphone | Inchangés |
| Facile à trouver | Moyen : une icône de courbe sur la pièce l'indique | Oui | Non |

### AD-82 — Les mesures affichées
- **Binds:** E06-REQ-34, 106, 107, CAP-8, OQ-7
- **Rule:** Pièces : température, puis humidité, deux graphes côte à côte. Jamais deux échelles sur un même graphe.
- **Rule:** Chauffage : consigne en marches pointillées, température du thermostat en trait plein.
- **Rule:** Raspberry Pi : température, processeur, mémoire, disque. Ouverts par « Voir l'historique » dans le détail du composant, vue Technique. Mêmes conditions que cette vue (AD-26, AD-29).

- **Rule:** Lumières, volets et ouvertures : quand et combien de temps (AD-88), pour une pièce ou toute la maison (AD-89).
- **Hors de cette story :** présence, NAS, télévision, Freebox, que la story 5.6 ne garde pas ; Linky (E08). OQ-7 est couverte pour le reste.
- **Choix de VinZ & Caro, 25/12/2026 :** toutes les mesures, plutôt que le climat et le chauffage seuls, pour environ deux fois plus de travail.

### AD-83 — Quatre périodes, à l'heure de la maison
- **Binds:** E06-REQ-102
- **Prevents:** un jour décalé quand on consulte depuis un autre fuseau, ou une heure en double au changement d'heure.
- **Rule:** Jour, Semaine (du lundi au dimanche), Mois, Année ; « Jour » et la date d'aujourd'hui à l'ouverture. « Précédent » s'arrête à `premiere`, « suivant » à la période en cours. Changer de pièce garde la période.
- **Rule:** Les heures s'écrivent à l'heure de Paris, même si l'appareil est ailleurs. Une période en cours garde un axe complet ; la partie à venir reste vide, sans hachures.
- **Rule:** Mois : l'application réunit les pas de 3 h par jour, sinon la courbe devient une suite de dents. Mois et Année montrent la moyenne de chaque jour et une bande claire du minimum au maximum.

### AD-84 — Un trou se voit, une valeur stable aussi
- **Binds:** E06-REQ-34, 103, 104
- **Prevents:** une droite tracée entre deux valeurs que personne n'a mesurées.
- **Rule:** `null` coupe la courbe et hachure la zone, avec « Pas de donnée » quand la place suffit. Une valeur isolée entre deux trous est un point.
- **Rule:** Sur un mois, un trou plus court qu'un jour est hachuré à sa place exacte.
- **Rule:** Avant `premiere` : « Pas encore de mesure ». Aucune valeur du tout : la phrase remplace le graphe.
- **Rule:** La souris au-dessus, ou un doigt posé ou glissé sur le côté, montre l'heure et la valeur sur les deux graphes à la fois. Glisser vers le haut fait défiler l'écran.
- **Rule:** Le résumé vient de `min`, `moy` et `max`, trous exclus. Son heure a la finesse de la période.
- **Rule:** L'échelle s'ajuste aux valeurs, avec 4° ou 20 % d'humidité au moins : un écart de 0,2° ne ressemble pas à une chute. Processeur, mémoire et disque vont de 0 à 100 %.
- **Rule:** Un lecteur d'écran lit le résumé et la durée sans donnée ; au clavier, les flèches avancent le curseur d'un point.

### AD-85 — Dessiner avec ce que l'application a déjà
- **Binds:** E06-REQ-34, AD-1
- **Rule:** Un composant `Graphe` sur `react-native-svg`. Les calculs (échelle, trous, regroupement, résumé, dates) sont dans `src/domaine/historique.ts`, sans écran, testés seuls.

| Critère | **A. `react-native-svg`, déjà là (proposé)** | B. Bibliothèque de graphes, comme Victory Native |
| --- | --- | --- |
| Dépendance à suivre | Aucune | Une, avec Skia, son moteur de dessin |
| Version web | Comme le cadran | Moteur de dessin à charger en plus |
| Trous hachurés, bande min et max | Dessinés comme voulu | À adapter |
| Travail | Axes et curseur à écrire | Moins |
| Zoom et animations | Non | Oui |

### AD-86 — Lire à la demande, garder ce qui ne change plus
- **Binds:** E06-REQ-108, AD-16, coût d'E05
- **Prevents:** des lectures en ligne pour un écran oublié.
- **Rule:** Une requête par graphe, à l'ouverture et à chaque choix. Aucune relecture automatique ; tirer vers le bas relit.
- **Rule:** Une période terminée reste en mémoire tant que l'application est ouverte ; une période en cours, 5 min. Rien n'est écrit sur l'appareil.
- **Rule:** Une année comparée entre pièces peut prendre quelques secondes, à mesurer au build ; le délai d'attente de cette lecture est réglé à part. Pendant un chargement, l'ancien graphe reste estompé. Une réponse arrivée trop tard, pour un autre choix, est ignorée.
- **Rule:** 503 `historique_injoignable` : « L'historique ne répond pas. », avec « Réessayer ». Le motif couvre MongoDB Atlas injoignable et un historique pas encore réglé dans Portainer. Une période déjà lue reste visible. Le reste de l'onglet marche sans internet (INV-1).
- **Rule:** Hub plus ancien, sans la route (404) : « Mettez à jour le hub pour voir l'historique. »

### AD-87 — Comparer sans arc-en-ciel
- **Binds:** E06-REQ-105
- **Prevents:** cinq couleurs proches, dont certaines se confondent pour un daltonien.
- **Rule:** La pièce choisie garde l'accent de la personne ; les autres sont en gris. Pour savoir laquelle est grise, on la choisit : elle prend l'accent. Aucune couleur nouvelle dans `DESIGN.md`, sauf ce gris (`chart-other`, `#66738F`) et celui des volets (AD-88).
- **Rule:** « Comparer » est éteint à l'ouverture et absent pour le chauffage et le Raspberry Pi.
- **Vérifié :** cinq teintes ont été essayées sur ce fond ; deux sont trop proches pour un daltonien.

### AD-88 — Allumé, ouvert : des bandes, puis des heures
- **Binds:** E06-REQ-109
- **Prevents:** une courbe entre 0 et 1, illisible, ou une ouverture courte qui disparaît.

| Période | Dessin | Lu dans |
| --- | --- | --- |
| Jour | Une bande par équipement, sous les courbes | `moy`, `nombre`, pas de 10 min |
| Semaine | Une carte par équipement, une ligne par jour | `pas=PT10M`, 4 séries par requête |
| Mois | Des barres, heures par jour | `moy`, réunie par jour |
| Année | Des barres, heures par jour en moyenne, mois par mois | `moy`, réunie par mois |

- **Rule:** La hauteur d'une bande suit l'intensité (`niveau`) ou la position du volet. Le niveau n'est lu que lampe allumée : le hub le garde en mémoire quand elle est éteinte. Un volet est « ouvert » au-dessus de 0 %.
- **Rule:** La durée est la somme des parts de temps, trous exclus, arrondie à 10 min. Une ouverture courte garde un trait de 2 points au moins et s'écrit « moins de 10 min ».
- **Rule:** Le bord d'une bande est placé d'après la part du premier et du dernier pas. Une bande isolée dans un pas y est centrée : son heure est vraie à 10 min près.
- **Rule:** « 4 fois » vient de `nombre`, pour les portes et fenêtres seulement. L'application ne compte jamais les bandes.
- **Rule:** Lumière à l'accent, volet en gris-bleu (`chart-shutter`, `#8595B5`), ouverture en `ink`. Le nom de l'équipement et le texte à droite disent la même chose sans la couleur.

![Une semaine et un mois](../ux-epic-application-v1/mockups/historique-semaine-et-mois.png)

### AD-89 — Toute la maison, sur un jour
- **Binds:** E06-REQ-110
- **Prevents:** ouvrir cinq pièces pour trouver la lampe oubliée.
- **Rule:** Première puce, « Toute la maison » : chaque pièce et ses équipements, dans l'ordre du hub. Les équipements viennent de `/maison`, jamais d'une liste dans l'application.
- **Rule:** « Jour » seulement ; les autres périodes sont grisées. Un appui sur une pièce l'ouvre au même jour.
- **Rule:** Trois ou quatre requêtes de 8 séries, l'une après l'autre : le hub ne lit qu'un historique à la fois. Les lignes s'affichent au fur et à mesure. Si l'une échoue, ses lignes disent « Pas lu », les autres restent.
- **À savoir :** cette page montre les heures de lever, de coucher et d'absence. Administrateur et utilisateur la voient, l'invité jamais ; elle n'est gardée sur aucun appareil.

![Toute la maison](../ux-epic-application-v1/mockups/historique-maison.png)

### Livraison de la story 7

1. Après la 5.6 : la route doit être en service sur le Pi.
2. Deux PR, l'application seule : d'abord les courbes, puis les bandes et « Toute la maison ». Chaque fusion publie le web. Le Pi et AWS ne changent pas.
3. Aucun APK à installer : le téléphone ne change pas.

L'historique commence à la mise en service de la 5.6 : les vues Mois et Année se remplissent ensuite. Retour arrière : revert de la PR.

### Tests et recette de la story 7

- **Unitaires :** échelle, trous, point isolé, regroupement par jour, résumé, bornes des flèches, jours de 23 et 25 h, navigateur dans un autre fuseau ; bandes, durées, ouverture de 30 s, lampe éteinte qui garde son niveau.
- **Playwright, maison simulée :** les cas de la [fiche](../tickets/story-consulter-l-historique-des-mesures-en-graphes.md#verification), avec des réponses d'historique fixes.
- **Recette :** le même jour comparé à Domoticz, tant qu'il lit encore les capteurs ; geste de lecture et défilement essayés sur la tablette.

### Vérification de conception de la story 7

- Hub, `architecture-hub`, `erd-modele` : aucun changement par cette story. Pas d'ADR : ces choix se défont sans migration. L'ADR-0026 réservé reste libre.
- Contrôle d'écart non lancé : aucun code n'est modifié.

### AD-96 — Entrées depuis la maison, et retour (REPLAN du 31/12/2026)
- **Binds:** E06-REQ-118
- **Rule:** Onglet « Maison » : « Voir l'historique » dans le panneau d'une pièce, « Historique de la maison » avec les groupes. Mêmes conditions qu'AD-81. L'entrée du chauffage et celle du Raspberry Pi ne changent pas.
- **Rule:** « Retour » remonte les écrans traversés (toute la maison, puis une pièce), puis rend l'écran d'origine tel qu'il était : pièce ouverte, fiche du Raspberry Pi.

### AD-97 — Une carte et une zone communes à tous les graphes
- **Binds:** E06-REQ-119, 120
- **Prevents:** un plein écran ou une infobulle différents entre les courbes, les bandes, les barres et l'électricité (E08).
- **Rule:** `ui/Carte.tsx` donne le bouton « Agrandir » et le plein écran (Échap ou « Réduire » pour revenir) ; `ui/Zone.tsx` le curseur (doigt, souris, flèches) et l'infobulle. L'infobulle remplace la valeur écrite au-dessus du graphe (AD-84).

### AD-98 — Une couleur par pièce comparée
- **Binds:** E06-REQ-105, 120
- **Rule:** La pièce choisie garde l'accent du profil ; les autres ont une couleur fixe par pièce, choisie hors du jaune et du bleu. Une légende les nomme avec leur moyenne. Remplace le gris d'AD-87.

### AD-103 — Retouches des boutons de l'historique (REPLAN du 01/01/2027)
- **Binds:** E06-REQ-126, E08-REQ-10
- **Rule:** Largeur fixe par rangée. « Chauffage » orange, « Électricité » violet (`theme.sujets`), ni le jaune ni le bleu des accents.
- **Rule:** Sur « Maison », les boutons d'historique viennent après les groupes.
- **Rule:** L'accès direct à l'électricité est dans la fiche du Linky (vue Technique, administrateur), plus dans « Températures ». L'utilisateur y vient par la puce « Électricité » de l'historique.

## Story 8 : suivre et activer les scénarios

> **Conception validée par VinZ & Caro le 25/12/2026.** Le build attend leur demande. Décisions AD-31 à AD-35. Fiche : [Suivre les scénarios et les activer ou désactiver](../tickets/story-suivre-les-scenarios-et-les-activer-ou-desactiver.md), E06-REQ-32, 38, 39 et 57 à 59. Écran : [EXPERIENCE.md](../ux-epic-application-v1/EXPERIENCE.md#écran-des-scénarios-story-8).

**En bref.** Un écran de plus dans la version web. Il lit et règle les scénarios par deux routes que le hub a déjà, ouvertes à distance. **Rien ne change sur le Pi** : la fusion publie seulement le site.

### Constats

| Constat (commit `94520fb`) | Conséquence |
| --- | --- |
| `GET /scenarios` donne phases, scénarios, état, prochain et dernier déclenchement ; `PUT /scenarios/{id}/etat` les règle. Les deux sont `x-distante: true` | Aucune route à ajouter |
| Essayé sur un hub lancé avec votre configuration : désactiver, redemander la même chose, réactiver répondent 200, et chaque demande est au journal avec son auteur | Une demande répétée est sans danger |
| Réponse : 1,6 ko avec 6 scénarios, 3,4 ko avec les 11 de la PR 108, mesurés sans horaires | Loin de la limite de 100 ko à distance |
| Horloge non synchronisée pendant l'essai : `phases` est vide et `prochaine` absente | Ce cas a son affichage (E06-REQ-59) |
| Un scénario inactif n'a pas de `prochaine` | Sa place vient de ses déclencheurs (AD-32) |
| `derniere` ne garde qu'un déclenchement, sans la valeur envoyée ni le nom de l'équipement en échec | Limites écrites en AD-33 |
| Le journal est fermé à distance (E05 AD-20) | Pas d'historique sur cet écran |
| `web.yml` publie le site après le workflow Hub ; `composants/app` n'est pas dans `CHEMINS_PUBLICATION` | Livrable pendant l'absence |

### API et données

| Route existante | Quand | Délai au plus, local / distant |
| --- | --- | --- |
| `GET /api/v1/scenarios` | Écran affiché, puis toutes les 30 s ; après un choix | 3 s / 8 s |
| `PUT /api/v1/scenarios/{id}/etat`, corps `{ "valeur": "inactif" }` ou `actif` | Bouton du détail | 3 s / 14 s |

Les noms des équipements et des groupes, la phase en cours et la présence viennent de la lecture de la maison, déjà faite. Rien n'est enregistré sur l'appareil ; ni base, ni fichier, ni configuration, ni migration.

Valeurs possibles : celles de [modele-donnees.md](../../../../../docs/hub/modele-donnees.md#scénarios-scenariosyaml). Traduction à l'écran :

| `derniere.resultat`, `motif` | Texte |
| --- | --- |
| `succes` | Fait |
| `refus`, `conditions_non_remplies` | Pas lancé : conditions non remplies |
| `refus`, `thermostat_arrete` (PR 108) | Pas envoyé : chauffage arrêté |
| `echec`, `membres_en_echec` | Un équipement au moins n'a pas suivi |
| `echec`, `manque` | Manqué : hub arrêté ou en retard |
| `echec`, `journal_indisponible` | Rien envoyé : journal du hub indisponible |
| `echec`, `annulee` | Interrompu par l'arrêt du hub |
| Autre motif | Pas abouti |

```mermaid
sequenceDiagram
  participant V as VinZ ou Caro
  participant W as Écran Scénarios
  participant H as Hub, direct ou par AWS
  V->>W: ouvre l'écran
  W->>H: GET /scenarios
  H-->>W: phases, scénarios, états
  V->>W: touche un scénario, puis « Désactiver »
  W->>H: PUT /scenarios/{id}/etat
  alt confirmé
    H->>H: journal, puis état gardé
    H-->>W: 200, scénario inactif
    W-->>V: « Désactivé »
  else refus ou pas de réponse
    W->>H: GET /scenarios
    W-->>V: état relu et phrase
  end
```

### AD-31 — Les routes du hub, sans les toucher
- **Binds:** E06-REQ-32, 38, 39, INV-3, INV-6, E03 AD-18
- **Prevents:** une mise à jour du Pi, inaccessible jusqu'au 4 janvier, pour un écran.
- **Rule:** L'écran n'utilise que ces deux routes. La PR ne modifie aucun fichier de `CHEMINS_PUBLICATION` et le prouve par sa liste de fichiers.
- **Rule:** L'application n'évalue aucune condition et ne calcule aucun horaire à venir.

### AD-32 — Un scénario, une place : sa phase
- **Binds:** E06-REQ-32, 59
- **Prevents:** un scénario qui change de colonne, ou disparaît quand il est désactivé.
- **Rule:** Le premier déclencheur horaire donne la colonne. `phase` : cette phase. `heure` : la phase qui contient cette heure. `lever` : l'heure de `prochaine`, sinon de `derniere`, ramenée au cycle affiché.
- **Rule:** Sans déclencheur horaire, ou sans heure connue, le scénario va dans « Quand quelque chose change ».
- **Rule:** Ses autres déclencheurs s'écrivent sur sa carte ou dans son détail ; il n'est pas répété.

| Critère | **A. Cinq colonnes, une par phase (retenu)** | B. Ligne du temps à l'échelle | C. Liste avec interrupteurs |
| --- | --- | --- | --- |
| Voir le lien phase, scénario, action | Direct | Direct | À lire ligne par ligne |
| Petit matin et Réveil (45 et 20 min) | Même largeur que les autres | Illisibles : 1 à 3 % de la largeur | Sans objet |
| 11 scénarios sur un écran de 1280 px | Oui | Chevauchements à 23 h | Oui |
| Fenêtre étroite | Colonnes empilées | À refaire | Oui |

### AD-33 — « Fait », « prévu » : lu, jamais deviné
- **Binds:** E06-REQ-38
- **Prevents:** un scénario annoncé comme fait alors que le hub ne l'a pas dit.
- **Rule:** Ordre de lecture : `inactif` donne « Désactivé » ; `prochaine` dans le cycle affiché donne « Prévu » ; `derniere` dans ce cycle donne son résultat ; sinon, la date du prochain.
- **Rule:** Pour un déclencheur `phase`, « dans le cycle » veut dire égal au `debut` publié de cette phase. Le Petit matin du lundi, plus tôt que celui du dimanche, n'est donc pas pris pour celui du jour.
- **Rule:** Une carte à venir montre `valeurRetenue`, la valeur du moment. Une fois le scénario passé, si sa valeur dépend du mode, de l'Été ou de la présence, la carte ne donne plus de valeur : le hub ne dit pas laquelle il a envoyée.
- **Limite:** un volet « Fait » est accepté par la box Tydom, pas forcément arrivé (E03 AD-24).
- **Limite:** l'équipement en échec n'est pas nommé, et deux départs le même jour ne montrent que le dernier. Y remédier demanderait un changement du hub.
- **Limite:** les heures sont celles de l'appareil, comme ailleurs dans l'application. Elles se décalent dans un autre fuseau.

### AD-34 — Lire peu, et seulement à l'écran
- **Binds:** E06-REQ-38, AD-16, coût d'E05
- **Prevents:** une lecture de plus toutes les 10 s, tous écrans confondus.
- **Rule:** Lecture à l'ouverture, puis toutes les 30 s ; toutes les 60 s à distance après 10 minutes sans geste. Aucune depuis un autre onglet.
- **Coût:** une heure d'écran par jour fait 3 600 lectures par mois, le tiers de la lecture de la maison (environ 0,20 $). L'epic E05 reste sous 0,50 $.

### AD-35 — Désactiver en deux gestes, sans confirmation
- **Binds:** E06-REQ-39, 57, 58, INV-6
- **Prevents:** un scénario coupé d'un appui involontaire sur la tablette, ou oublié ensuite.
- **Rule:** Toucher une carte ouvre son détail et ne change rien. Le bouton est dans le détail. Pas de question de plus : le choix se défait de la même façon et ne bouge aucun équipement.
- **Rule:** Pas d'affichage anticipé et pas de nouvel envoi automatique (AD-4). Après un échec, l'état est relu.
- **Rule:** Le bandeau compte les scénarios désactivés.
- **Rule:** Un vocabulaire inconnu s'écrit « Déclencheur non reconnu », « Condition non reconnue » ou « Action non reconnue ». Le bouton reste.
- **Limite:** un scénario désactivé le reste jusqu'à sa réactivation. « Seulement ce soir » demanderait un changement du hub.

### Les scénarios de la story 3.4

L'écran sait afficher dès le départ `rejeu`, `mode`, `ete`, `position`, `consigne`, `variantes`, `sansRefermer`, `sansRouvrir` et `valeurRetenue`, dans la forme de la PR 108.

- PR 108 fusionnée après : l'écran montre les cinq scénarios de plus, sans nouvelle version. Les types générés n'ayant pas encore ces champs, un petit type local les complète. Il est retiré quand le contrat les porte (AD-2).
- PR 108 fusionnée avant : les types générés suffisent.

### Déploiement

| Étape | Effet |
| --- | --- |
| Fusion de la PR de build | Le workflow Hub passe ses tests sans publier d'image, puis `web.yml` met le site à jour |
| Web et tablette | Nouvel onglet à la prochaine ouverture |
| Téléphone | Rien : l'onglet n'existe que dans la version web |
| Retour arrière | Annuler la fusion ; le hub et l'état des scénarios ne sont pas touchés |

Ni variable, ni ressource AWS, ni droit de plus.

### Tests et recette de la story 8

- **Unitaires :** place, état et texte des 11 scénarios ; passage de minuit, dimanche vers lundi, phase inconnue, vocabulaire inconnu.
- **Playwright :** les cas de la [fiche](../tickets/story-suivre-les-scenarios-et-les-activer-ou-desactiver.md#verification), en local et par le faux AWS, en large et en étroit.
- **À distance, dès la publication :** désactiver « Vérification de la nuit » un soir, constater le lendemain qu'elle n'est pas partie, la réactiver.

### Vérification de conception de la story 8

- Archify : aucun changement attendu dans `architecture-globale`, `architecture-hub` et `erd-modele`.
- Pas d'ADR : ces choix se défont sans migration.
- Au build : `README.md` de l'application, page Exploitation du wiki.
- Contrôle d'écart non lancé : aucun code n'est modifié.

### Question tranchée de la story 8

Où montrer l'écran ? **Web et tablette** (VinZ & Caro, 25/12/2026). L'ajouter plus tard au téléphone ne coûte presque rien à construire, car la version étroite sert déjà au navigateur, mais demande un nouvel APK sur chaque téléphone.

## Story 9 : trois profils, trois niveaux de droits

> **Conception validée par VinZ & Caro le 25/12/2026.** Aucun code écrit. Décisions AD-61 à AD-66, [ADR-0021](../../../../../docs/architecture/adr/0021-role-porte-par-le-profil.md). Fiche : [Voir et faire selon son profil](../tickets/story-voir-et-faire-selon-son-profil.md), E06-REQ-87 à 94. Écrans : [EXPERIENCE.md](../ux-epic-application-v1/EXPERIENCE.md#ce-que-voit-chaque-profil-story-9).

**En bref.** `config/profils.yaml` donne un rôle à chaque personne : administrateur, utilisateur ou invité. Le hub l'applique à chaque requête, à la maison comme à distance. L'application ne montre que ce que le rôle permet. AWS ne change pas.

### Constats de la story 9

| Constat (commit `10fbc99`) | Conséquence |
| --- | --- |
| Le jeton local porte un rôle, `admin` ou `enfant` ; `admin` pour tous les accès créés jusqu'ici | Un rôle lu dans le jeton obligerait à recréer l'accès de chaque téléphone |
| L'API distante écrit toujours `admin` dans ses messages | Elle dit que le compte est admis, pas ce qu'il peut faire |
| Le hub retrouve déjà le profil d'une personne par son `sujet` (AD-10), le même à la maison et à distance | Le profil est le bon endroit pour le rôle |
| Seuls le mode, l'Été, l'état d'un scénario et « Laisser ouvert » vérifient le rôle | Journal, configuration et carte Zigbee sont lisibles par tout accès à la maison |
| `GET /api/v1/maison` contient les alertes ouvertes | Masquer l'onglet ne suffit pas : le hub doit les retirer pour un invité |
| À la maison, l'application lit la carte Zigbee pour savoir quelles lampes sont coupées au mur | À lire dans `GET /maison`, qui le donne déjà, sinon l'utilisateur perdrait cette information |

### Ce que chaque profil peut faire

| | Administrateur | Utilisateur | Invité |
| --- | --- | --- | --- |
| Voir la maison, les températures et l'état des équipements | Oui | Oui | Oui |
| Commander lumières, volets, chauffage et groupes | Oui | Oui | Oui |
| Voir le mode, l'Été et les scénarios | Oui | Oui | Oui |
| Changer le mode ou l'Été, activer ou désactiver un scénario | Oui | Oui | Non |
| Voir les alertes, choisir « Laisser ouvert », recevoir les notifications | Oui | Oui | Non |
| Vues Technique et Zigbee, configuration, journal | Oui | Non | Non |

Chauffage compris pour l'invité : décision de VinZ & Caro, 25/12/2026.

### Modèle et API de la story 9

`config/profils.yaml` : un champ de plus, obligatoire.

```yaml
profils:
  - id: 01a2b5c0-0000-7000-8000-000000000001
    alias: adulte-v
    sujet: a1b920de-8001-7097-94fc-c2d065e0856c
    couleur: jaune
    role: administrateur
```

| `role` | Dans le jeton | Sens |
| --- | --- | --- |
| `administrateur` | `admin`, inchangé | Tout |
| `utilisateur` | `utilisateur`, nouveau | La maison, sans la technique |
| `invite` | `invite`, nouveau | Voir et commander, sans régler |

`GET /api/v1/profil` ajoute `role`, le rôle appliqué à la requête. Il est toujours présent, même sans profil déclaré.

| Rôle minimal | Routes |
| --- | --- |
| Invité | `GET` : `hub`, `profil`, `maison`, `pieces`, `equipements`, `equipements/{id}`, `groupes`, `groupes/{id}`, `statuts`, `scenarios`, `mesures-techniques`, `configuration/jours-feries` ; `POST` : commandes d'un équipement ou d'un groupe |
| Utilisateur | `PUT` : `statuts/mode`, `statuts/ete`, `scenarios/{id}/etat`, `alertes/{id}/rappels` ; `GET alertes` ; les trois routes `notifications` de la story 5 |
| Administrateur | `equipements/hors-inventaire`, `supervision/zigbee`, `supervision/zigbee/maillage`, `configuration`, `journal`, `openapi.yaml` |

Refus : 403 `role_insuffisant`, motif existant. Pour un invité, `GET /maison` renvoie une liste `alertes` vide.

```mermaid
flowchart LR
  J[Requête à la maison<br/>jeton du hub] --> R
  D[Requête à distance<br/>compte admis par AWS] --> R
  P[config/profils.yaml] --> R{Rôle appliqué :<br/>le plus bas du jeton<br/>et du profil}
  R -->|assez élevé pour la route| O[Route exécutée]
  R -->|trop bas| X[403 role_insuffisant]
```

### AD-61 — Le rôle appartient au profil, dans la configuration du hub
- **Binds:** E06-REQ-87, INV-3, ADR-0021
- **Prevents:** deux droits différents pour une même personne selon qu'elle est chez elle ou dehors.
- **Rule:** Le hub retrouve le profil par le `sujet` et applique son `role`. Changer un rôle demande une PR de configuration, puis environ 10 minutes, sans toucher au téléphone.
- **Rule:** `role` est obligatoire dans chaque profil, et au moins un profil est `administrateur`. `config verifier` le contrôle dans la CI, avant toute image.
- **Remplace :** « un profil ne donne aucun droit » (AD-10).

| Critère | **A. Profil dans la configuration (retenu)** | B. Rôle dans le jeton | C. Groupes Cognito |
| --- | --- | --- | --- |
| Même droit à la maison et dehors | Oui | Non, le jeton ne sort pas de la maison | Non, inconnu du hub sans internet |
| Changer un rôle | Une PR | Recréer l'accès du téléphone | Console AWS |
| Trace du changement | Git | Aucune | Journal d'AWS |
| À modifier dans AWS | Rien | La fonction et les groupes | La fonction et les groupes |

### AD-62 — Le rôle le plus bas l'emporte
- **Binds:** E06-REQ-87, 88
- **Prevents:** un accès d'invité qui gagnerait des droits, ou une personne oubliée dans la configuration avec tous les droits.
- **Rule:** Le rôle appliqué est le plus bas de celui du jeton et de celui du profil. À distance, le message d'AWS compte comme un jeton `admin`.
- **Rule:** Sans profil pour ce `sujet`, le rôle est `invite`. Les accès déjà installés continuent de marcher, avec le rôle de leur profil. **Remplacé à distance (E05 AD-55, story 5.4) :** un compte sans profil ni association y est refusé (`compte_sans_profil`).
- **Rule:** Le journal écrit le rôle appliqué.
- **Rule:** Le rôle `enfant`, sans usage ni effet propre, quitte le code. S'il revient, il sera conçu avec ses droits.

### AD-63 — Un rôle minimal par route, vérifié en un seul endroit
- **Binds:** E06-REQ-89 à 93, INV-3, INV-6
- **Prevents:** un écran masqué dont la route répond encore, ou une route ajoutée un jour sans décision.
- **Rule:** La table des routes porte le rôle minimal, à côté de l'ouverture à distance (E05 AD-20). Une route sans rôle déclaré est réservée à l'administrateur.
- **Rule:** `openapi.yaml` l'indique (`x-role-minimal`) et un test compare les deux. Les contrôles écrits dans chaque route disparaissent.
- **Rule:** Le contrôle est le même pour une requête locale et distante. Une route fermée à distance le reste pour tous, administrateur compris.
- **Rule:** Une écriture refusée va au journal. Une lecture refusée va dans les logs seulement : elle peut se répéter, et chaque ligne du journal s'écrit sur la carte SD.
- **Limite :** `mesures-techniques` reste lisible par tous, car la vue Maison de l'onglet « État » en a besoin. L'application n'en montre que les passerelles et le Player.

### AD-64 — L'application suit le rôle donné par le hub
- **Binds:** E06-REQ-94
- **Prevents:** des boutons qui échouent, ou des vues techniques affichées à tort.
- **Rule:** L'application lit `role` avec la couleur, à l'ouverture et à chaque retour en ligne, et garde la dernière valeur. Rôle absent ou inconnu : écrans de l'invité, jusqu'à la réponse du hub.
- **Rule:** Les vues Technique, Zigbee et Configuration demandent le rôle `administrateur`, en plus des conditions d'AD-26 (tablette ou ordinateur).
- **Rule:** À la maison, l'application lit `GET /maison`, comme à distance. Elle ne lit la carte Zigbee que dans sa vue.
- **Rule:** L'invité n'a ni l'onglet Alertes, ni l'onglet État. Dans Scénarios, il lit la phase en cours et la suivante, puis les scénarios sans heure (VinZ & Caro, 25/12/2026).
- **Rule:** Si le rôle baisse pendant l'usage, l'application quitte l'écran devenu interdit.

### AD-65 — L'invité : les droits maintenant, le lien plus tard
- **Binds:** E06-REQ-91 à 93, E07
- **Prevents:** d'attendre le pass invité pour fixer ses droits, ou de les décider deux fois.
- **Rule:** Cette story livre les droits et les écrans de l'invité. Le lien ou QR code temporaire, sa durée et la présence de l'invité (INV-10) restent dans E07 ; il portera le rôle `invite`.
- **Rule:** D'ici là, un accès d'invité se crée comme les autres, par `jeton emettre --role invite --qr`. Il demande l'APK et le Wi-Fi, et dure 90 jours sans pouvoir être retiré avant la story 5.5 : à réserver aux essais.
- **Suite :** le périmètre par pièce ou équipement, prévu par le PRD, se décide à la conception d'E07.

### AD-66 — Un écran partagé a le rôle du compte connecté
- **Binds:** E06-REQ-87
- **Prevents:** une règle spéciale pour la tablette.
- **Rule:** La tablette suit le compte Google ouvert dessus. Avec celui de l'administrateur, elle montre les vues techniques à tous ceux qui l'utilisent.
- **Suite :** un accès propre à la tablette, avec le rôle `utilisateur`, devient possible avec l'appairage (story 5.4).

### Livraison de la story 9

| Étape | Contenu | Met à jour le Pi |
| --- | --- | --- |
| 1 | Après la 6.5 (étape 2) et la 6.2 (lot 2), qui ajoutent des routes et des vues | — |
| 2 | Une PR : hub, `config/profils.yaml`, application, tests | Oui, par Portainer |
| 3 | Une personne lance le workflow Application et installe l'APK | Non |

- Entre les étapes 2 et 3, sur le téléphone d'un utilisateur à la maison, une lampe coupée au mur s'affiche « injoignable ».
- Retour arrière : annuler la PR. Aucune donnée enregistrée ne change.
- Le second compte Google n'est pas encore rattaché (E05 AD-13) : jusque-là, le profil `adulte-c` ne sert qu'à la maison. À son rattachement, son `sujet` change aussi dans `profils.yaml`.

### Tests et recette de la story 9

- **Unitaires :** rôle appliqué pour chaque couple jeton et profil ; fichier sans rôle, rôle inconnu, aucun administrateur.
- **Intégration :** chaque route avec les trois rôles, en local et par le canal distant, comparée à la table ; `alertes` vide pour l'invité.
- **Playwright :** écrans des trois profils, en étroit et en large.
- **Réel :** chacun ouvre l'application avec son accès habituel ; un accès d'invité d'essai allume une lampe et ne peut pas changer le mode.

### Vérification de conception de la story 9

- `docs/.archify/erd-modele/candidate.json` : le profil gagne `role`. Mis à jour au build.
- Aucune arête nouvelle attendue dans `architecture-hub` ; aucun changement dans `architecture-globale`.
- Au build : E03-REQ-15, 53 et 71 (« n'est pas administrateur » devient « est un invité »), utilisateurs du PRD, `docs/hub/api.md`, `docs/hub/modele-donnees.md`, `docs/exploitation/deploiement.md`, requêtes Bruno, wiki.

## Story 10 : le journal à côté des alertes

> **Conception validée par VinZ & Caro le 25/12/2026.** Décisions AD-71 à AD-74, E06-REQ-97 à 100. Fiche : [Lire le journal à côté des alertes](../tickets/story-lire-le-journal-a-cote-des-alertes.md).

**En bref.** Sur grand écran, l'administrateur voit les alertes à gauche et le journal du hub à droite. Le hub tient déjà ce journal ; il faut l'ouvrir à distance, car le site web passe toujours par AWS.

### Constats de la story 10

| Constat (commit `3163246`) | Conséquence |
| --- | --- |
| `GET /journal` existe, réservé à l'administrateur ; aucun écran ne le montre | L'affichage est à créer |
| Cette route est fermée à distance (E05 AD-20, E06 AD-26) : ses lignes portent l'adresse IP, l'appareil et le `sub` Cognito | L'ouvrir demande un masquage |
| L'API distante relaie déjà les paramètres d'une lecture | Rien à changer dans AWS |
| Le hub garde les 1 000 dernières lignes en mémoire | Aucune lecture de la carte SD |
| Une commande de groupe écrit une ligne par membre, avec le même `commandeId` | Elles se regroupent à l'écran |
| Le journal note commandes, scénarios et refus. Il ne note ni la présence, ni la phase, ni un appui sur un interrupteur mural | Le panneau ne les montre pas |

### AD-71 — Deux panneaux, pour l'administrateur, sur grand écran
- **Binds:** E06-REQ-97, 100, AD-64
- **Rule:** Écran large et en paysage, rôle `administrateur` et journal disponible sur cette voie : alertes à gauche, journal à droite, chacun défile seul. Sinon, l'écran Alertes ne change pas : téléphone, écran étroit, utilisateur, interrupteur coupé.
- **Rule:** Les filtres et l'ouverture depuis une notification restent dans le panneau de gauche.

### AD-72 — Le journal suit l'interrupteur des écrans techniques
- **Binds:** E06-REQ-97, AD-26, AD-29, E05 AD-20
- **Rule:** `GET /journal` passe de « fermée » à « selon le réglage » (`x-distante: reglage`). `NESTOR_IA_DISTANT_TECHNIQUE` la ferme avec les autres.
- **Remplace :** « `journal` reste fermé » (AD-26), pour cette route seulement.

| Critère | **A. Journal du hub, sous l'interrupteur (proposé)** | B. Alertes terminées à droite | C. Journal seulement sur le Wi-Fi |
| --- | --- | --- | --- |
| Voir qui a commandé quoi, et ce qu'ont fait les scénarios | Oui | Non | Oui |
| Marche sur le site web aujourd'hui | Oui | Oui | Non, le site passe par AWS |
| Mise à jour du Pi | Oui | Non | Non |
| Nouvelles données par AWS | Actions de la maison, masquées | Aucune | Aucune |

### AD-73 — Ni adresse ni compte par AWS
- **Binds:** E06-REQ-99, E05-REQ-12, AD-30
- **Rule:** Pour une requête venue d'AWS, le hub retire `origine.adresse`, `origine.appareil` et `auteur.sujet`, et masque le téléphone cité dans une action. Le fichier du journal et la réponse sur le Wi-Fi gardent ces champs.
- **Rule:** Sur les deux voies, le hub ajoute `auteur.alias`, l'alias du profil dans `config/profils.yaml`. Il est absent si aucun profil ne correspond.
- **À savoir :** les habitudes de la maison (heures des commandes) passent alors par AWS à la lecture. L'API distante ne les écrit pas dans ses logs.

### AD-74 — Des phrases, pas des identifiants
- **Binds:** E06-REQ-98
- **Rule:** L'application lit 100 lignes (`?limite=100`) quand l'onglet est à l'écran, au rythme de la page, 30 s au moins entre deux lectures.
- **Rule:** Les lignes d'un même `commandeId` ne font qu'une ligne, avec le nombre d'équipements ; un membre en échec garde la sienne.
- **Rule:** L'auteur est « Vous » si l'alias est celui du profil connecté, sinon l'alias, le nom du scénario, ou « Inconnu ».
- **Rule:** Trois filtres à cocher ensemble : « Commandes », « Scénarios », « Refus ». Au départ, les deux premiers. Un échec est toujours en rouge sombre, avec le motif en clair.
- **Rule:** Une action ou un équipement inconnu de l'application s'affiche tel quel, jamais caché.

### Livraison et tests de la story 10

- Une PR : hub (route, masquage), `openapi.yaml`, Bruno, application, `docs/hub/api.md`. Elle met à jour le Pi. L'APK du téléphone n'est pas concerné.
- **Unitaires :** phrase de chaque `action`, regroupement, motif inconnu ; masquage.
- **Intégration :** journal lu à distance sans adresse ni `sujet` ; interrupteur coupé et rôle `utilisateur` : 403.
- **Playwright :** deux panneaux en large pour l'administrateur ; écran inchangé en étroit et pour l'utilisateur ; journal en échec, alertes toujours là.

### Vérification de conception de la story 10

Aucune arête nouvelle attendue dans `architecture-hub` ; `erd-modele` : `auteur.alias` est calculé à la lecture, pas enregistré.

## Story 12 : piloter un groupe

> **Conception validée par VinZ & Caro** (réponses du 28/12/2026, « construit » le 31/12/2026). Décisions AD-92 à AD-95, E06-REQ-111 à 116. Fiche : [Piloter un groupe de volets ou de lumières](../tickets/story-piloter-un-groupe-de-volets-ou-de-lumieres.md).

**En bref.** Application seule : le hub donne déjà l'état mixte d'un groupe (E01 AD-19, E02 AD-9) et sa route de commande.

### AD-92 — Un groupe non mixte garde son appui simple
- **Binds:** E06-REQ-113, E02 AD-9
- **Rule:** L'appui simple éteint ou allume, ferme ou rouvre aux positions mémorisées, comme avant. L'appui long ouvre le panneau.
- **Rule:** Pendant un mouvement de volet, l'appui simple ouvre aussi le panneau.

### AD-93 — Un groupe mixte n'est jamais commandé par un appui simple
- **Binds:** E06-REQ-112, 116
- **Rule:** Volets mixtes : pas tous ouverts ou fermés, ou positions différentes. Lumières mixtes : allumées et éteintes. L'appui simple ouvre le panneau.
- **Précision (VinZ & Caro, 02/01/2027) :** des volets dont les positions diffèrent de 1 % au plus ne sont pas mixtes. Calculé dans l'application ; le hub publie toujours l'état exact.
- **Écarté :** deviner l'action d'après la phase de la journée.
- **Remplace :** « État mixte : un appui éteint ou ferme » (EXPERIENCE.md).

### AD-94 — Le panneau du groupe
- **Binds:** E06-REQ-113 à 115
- **Rule:** En haut, le nombre de membres disponibles et l'état de chaque membre ; un membre injoignable ou coupé au mur est listé, pas compté.
- **Rule:** Dessous, la commande d'un équipement seul, appliquée au groupe : volet à tirer et « Tout fermer », « Tout entrouvrir » (10 %), « Tout ouvrir » (100 %) ; ampoule et 10, 50, 100 % si le groupe a un niveau, « Tout éteindre », « Tout allumer ».
- **Rule:** La commande part de la moyenne des membres disponibles, avec « Mixte » à la place de la valeur tant qu'on ne la touche pas.

### AD-95 — Sans confirmation
- **Binds:** E06-REQ-113
- **Rule:** Aucune commande d'un groupe depuis sa tuile ou son panneau ne demande de confirmation. « Fermer les volets », pour toute la maison, garde la sienne.

### Livraison et tests de la story 12

- Une PR, `composants/app` seul : un nouvel APK pour les téléphones, le site web se met à jour seul.
- **Unitaires :** texte d'un groupe. **Playwright :** appui long, valeur envoyée au groupe, appui sur un groupe mixte.

### Vérification de conception de la story 12

Aucune arête nouvelle ni donnée nouvelle : `architecture-hub` et `erd-modele` inchangés.

## Story 13 : la configuration en images

> **Conception validée par VinZ & Caro le 31/12/2026**, écrans et décisions AD-99 à AD-102. E06-REQ-121 à 125. Fiche : [Voir la configuration du hub en images](../tickets/story-voir-la-configuration-du-hub-en-images.md). Écrans : [EXPERIENCE.md](../ux-epic-application-v1/EXPERIENCE.md#configuration-en-images-story-13) et [maquettes](https://claude.ai/artifact/WPG4EsvMBS9LyxGVdoMBnk).

**En bref.** Application seule. `GET /configuration` donne déjà les neuf fichiers, à la maison comme à distance : l'application lit leur YAML et le dessine. Le Pi n'est pas mis à jour.

```mermaid
flowchart LR
  H["GET /configuration<br/>neuf fichiers YAML"] --> L[Lecture du YAML<br/>dans l'application]
  L -->|lu| V[Visuel]
  L -->|illisible| F[Fichier, avec un message]
  H --> F
```

### AD-99 — L'application lit le YAML, le hub ne change pas
- **Binds:** E06-REQ-121, 124
- **Prevents:** une route et un second format à tenir en phase avec `config/*.yaml`.
- **Rule:** L'application analyse le `contenu` de chaque fichier avec la bibliothèque npm `yaml`, suivie par Dependabot. L'analyse est dans `composants/app/src/domaine/configuration.ts`, sans dépendance à l'affichage.
- **Rule:** Les commentaires du YAML ne sont jamais interprétés : tout ce qui est dessiné vient d'un champ.
- **Rule:** Les valeurs « masqué » reçues à distance (AD-30) sont du YAML valide ; adresses et `sujet` ne sont pas dessinés.

| Option | Pour | Contre |
| --- | --- | --- |
| **A. Lire le YAML dans l'application (retenue)** | Pi non touché ; les fichiers restent la seule source | Une dépendance de plus dans l'application |
| B. Le hub rend la configuration en JSON | Aucune analyse dans l'application | Route ou champs à documenter, masquer et tester ; mise à jour du Pi ; deux formats à tenir |

### AD-100 — Ne jamais cacher un réglage
- **Binds:** E06-REQ-122, 124, 125
- **Prevents:** un écran qui paraît complet alors qu'un nouveau réglage n'y est pas.
- **Rule:** Chaque élément a la liste des champs qu'il sait dessiner. Un champ, un type ou un fichier hors de cette liste affiche « Un réglage n'est pas dessiné ici » avec un lien vers « Fichier ».
- **Rule:** Les champs `id`, `alias`, `adresse`, `sujet` et les places `plan` des équipements et de la ConBee (vues sur la carte Zigbee, AD-25) sont connus et volontairement absents du dessin, sans message.
- **Rule:** Un élément illisible s'ouvre sur « Fichier », avec la raison ; les autres se dessinent.
- **Rule:** Un test lit les vrais fichiers de `config/` et échoue si un champ n'est ni dessiné ni déclaré absent. Un ajout à la configuration oblige donc à compléter l'écran.

### AD-101 — Une forme par élément
- **Binds:** E06-REQ-121, 123

| Élément | Forme | Vient d'ailleurs que du fichier |
| --- | --- | --- |
| Pièces | Plan, ordre des pièces, nombre d'équipements par type | `equipements.yaml` |
| Équipements | Tableau : une ligne par pièce, une colonne par rôle ; Zigbee ou Tydom ; lumière coupée au mur possible | `pieces.yaml` |
| Groupes | Cadres emboîtés | `equipements.yaml`, `pieces.yaml` |
| Scénarios | Grille : phases en colonnes ; lumières, volets, chauffage en lignes ; départ et retour à part | Noms des équipements et groupes |
| Phases | Barres de 24 h : jour ouvré et de repos, au solstice d'hiver et d'été | Coucher du soleil donné en exemple |
| Supervision | Jauges avec zone d'alerte ; étapes des ouvertures oubliées ; sauvegarde | Noms des équipements |
| Appareils du réseau | Nom Freebox OS relié au nom NestorIA | — |
| Profils | Une carte par profil ; tableau des droits par rôle | Droits de la story 9, écrits dans l'application |
| Tarif | Prix en cours, abonnement, courbe et liste | — |

- **Rule:** La position de la maison n'est jamais publiée par le hub. Les heures de coucher du soleil sont donc celles de Paris, fixes et écrites « vers ». La Soirée est bornée à 15 minutes avant la Nuit, comme dans le hub.
- **Rule:** Un scénario lancé à une heure ou au lever du soleil se range dans la phase où tombe cette heure un jour ouvré ; le lever du soleil, en Journée.
- **Rule:** Le tarif est dessiné avec `react-native-svg`, comme les graphes de l'historique, sans bibliothèque nouvelle. Le composant `Graphe` ne convient pas : il ne connaît que des températures et des pourcentages sur un an au plus.

### AD-102 — Le visuel d'abord, le fichier à un appui
- **Binds:** E06-REQ-122
- **Rule:** L'écran s'ouvre sur « Pièces », en « Visuel ». Le choix « Visuel » ou « Fichier » vaut pour tous les éléments tant que l'écran reste ouvert.
- **Rule:** Sur un écran étroit, tableau et grille défilent sur le côté dans leur cadre ; la page ne défile pas sur le côté.
- **Rule:** L'accès ne change pas : administrateur, tablette et ordinateur, lecture à l'ouverture seulement (AD-26, AD-27, AD-29, AD-64).

### Livraison et tests de la story 13

- Une PR, `composants/app` seul : le site web se met à jour seul. L'écran n'existe pas sur téléphone : aucun APK à installer.
- **Unitaires :** lecture des neuf fichiers réels, textes, champs inconnus, YAML cassé, valeurs masquées. **Playwright :** chaque élément s'ouvre, « Fichier » montre le texte reçu.

### Vérification de conception de la story 13

Aucune arête nouvelle dans le hub ni donnée nouvelle : `architecture-hub` et `erd-modele` inchangés.

## Spine impact and deferred

Mis à jour au build, pas dans cette PR : `docs/architecture/architecture.md`, l'index des ADR, `docs/exploitation/deploiement.md`, `AGENTS.md` (commandes de `composants/app`, déploiement de l'APK), `sonar-project.properties`, `dependabot.yml`, les diagrammes et le wiki. Le `tickets.toml` de l'initiative doit aussi dire qu'E06 attend E02 (volets, chauffage) et E03 (phase, scénarios).

| Story | Point à concevoir |
| --- | --- |
| 3 | Tablette : version web installée en plein écran (E06-REQ-41), avec les mêmes accès local et distant que les téléphones (E06-REQ-42 ; internet peut lui être nécessaire). À essayer : appel du hub depuis une page HTTPS, origine web à autoriser dans le hub, certificat du hub sur la tablette après la story 5.4. Son accès partagé, avec peut-être son propre profil ; bascule entre local et distant ; hébergement du web sur AWS ; connexion Google (E05, story 5.2) ; adresses de retour à déclarer |
| 4 | QR code demandé au hub par le web ou la tablette, échangé sur le Wi-Fi ; compte Google facultatif (routes conçues en story 5.4) ; certificat de l'autorité privée NestorIA dans l'application (ADR-0005) |
| 6 | Conception validée ci-dessus (AD-51 à AD-57) |
| 8 | Frise des phases, scénarios et actions, sur grand écran d'abord ; routes `scenarios` d'E03, livrées par la story 3.2 ; leur passage par l'accès distant (E05, story 5.3) pour le web |
| 7 | Conception validée ci-dessus (AD-81 à AD-89) |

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
