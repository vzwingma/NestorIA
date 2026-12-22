---
title: "Conception technique de l'epic E03 : scénarios, mode et présence (story 3.1)"
template: arch-epic
status: draft
created: "2026-12-22"
updated: "2026-12-22"
sources:
  - _bmad-output/initiative-nestor-ia/tickets/epic-scenarios-mode-presence/epic-scenarios-mode-presence.md
  - _bmad-output/initiative-nestor-ia/tickets/epic-scenarios-mode-presence/tickets/story-connaitre-la-phase-de-la-journee-et-le-mode-du-domicile.md
  - _bmad-output/initiative-nestor-ia/prd-nestor-ia/prd-nestor-ia.md
  - _bmad-output/initiative-nestor-ia/tickets/epic-socle-du-hub/arch-epic-socle-du-hub/arch-epic-socle-du-hub.md
  - docs/hub/api.md
  - docs/hub/modele-donnees.md
  - https://github.com/vzwingma/domotique/tree/master/domoticz/scripts/dzVents
  - https://github.com/vzwingma/domotique/blob/master/docs/ARCHITECTURE.md
  - https://github.com/vzwingma/domotique/blob/master/docs/scenarios.puml
---

# Conception technique de l'epic E03 : scénarios, mode et présence

**À valider par VinZ & Caro avant tout code.** Seule la [story 3.1](../tickets/story-connaitre-la-phase-de-la-journee-et-le-mode-du-domicile.md) est conçue ici : elle publie la phase et le mode, et ne commande aucun équipement. Les stories 2 à 4 recevront leur section avant leur build.

## Table of Contents

- [Context and inherited spine](#context-and-inherited-spine) : epic, invariants, décisions d'E01 réutilisées
- [Codebase grounding](#codebase-grounding) : ce qui existe dans le hub et dans Domoticz
- [Story seam contracts](#story-seam-contracts) : horaires proposés, routes, journal
- [Data schema and migrations](#data-schema-and-migrations) : `phases.yaml`, statuts, `etats.json`, déploiement
- [Component and state flows](#component-and-state-flows) : cycle des phases, choix du mode
- [Invariants and decisions](#invariants-and-decisions) : AD-1 à AD-8
- [Recette sur le Pi](#recette-sur-le-pi)
- [Vérification de conception](#vérification-de-conception)
- [Spine impact and deferred](#spine-impact-and-deferred)
- [Assumptions](#assumptions)
- [Open questions](#open-questions)

## Context and inherited spine

- Epic : [La maison suit la journée, le mode et la présence](../epic-scenarios-mode-presence.md) (E03). Exigences de la story : E03-REQ-01 à 18.
- OKR : parité avec Domoticz (OKR-1). La tolérance de ±30 s d'OKR-2 borne le retard d'un changement de phase.
- Invariants : local d'abord (INV-1), identité obligatoire (INV-3), journal complet (INV-6), règles déterministes (INV-11).
- Pas d'`arch-spine` parent. Les `AD-n` repartent à AD-1 et se citent « E03 AD-1 » hors de ce document. Ceux du [socle du hub](../../epic-socle-du-hub/arch-epic-socle-du-hub/arch-epic-socle-du-hub.md) se citent « E01 AD-n ».
- Décisions d'E01 réutilisées : journal contrôlé avant l'action (E01 AD-14), données privées dans Portainer (E01 AD-25), états conservés dans un fichier (E01 AD-27), alerte d'horloge (E01 AD-28).

## Codebase grounding

**Dans le hub**, relevé au commit `7224336` :

| Module | Aujourd'hui | Ce que la story en fait |
| --- | --- | --- |
| `presence` | Définit `Statut`, avec `telephones` obligatoire, et publie la présence | `Statut` passe dans `modele` ; `telephones` devient facultatif (AD-8) |
| `api` | `GET /statuts` lit la présence seule | Réunit présence, phase et mode ; une route d'écriture pour le mode |
| `etats` | Conserve présence, mesures, alertes et équipements | Deux valeurs de plus : phase et mode |
| `horloge` | Lit la synchronisation, ouvre l'alerte | Inchangé ; la phase lit la même information |
| `config` | Quatre fichiers YAML | Un cinquième : `phases.yaml` |
| `jeton` | Rôles `admin` et `enfant`, sans différence d'effet | Premier contrôle de rôle du hub (AD-6) |

**Dans Domoticz** :

| Constat | Source | Conséquence |
| --- | --- | --- |
| La phase est posée par chaque scène, au moment où elle s'exécute | `Scene_*.lua`, `Device_Label_Scene_Phase.lua` | Une scène manquée laisse une phase fausse. Le hub calcule la phase (AD-1) |
| Les horaires sont dans le planificateur, pas dans les scripts | [ARCHITECTURE.md §2.4](https://github.com/vzwingma/domotique/blob/master/docs/ARCHITECTURE.md) | Horaires repris de la documentation, à confirmer |
| « Journée » a trois variantes : normale, été, vacances | `Scene_2a`, `2b`, `2c` | Une seule phase `journee` ; le mode est un statut à part |
| Un jour ouvré, passer d'Été à Normal entre 8 h 05 et 10 h fait sauter la Journée | `Scene_2a` ignore le créneau de 10 h, `2b` s'arrête hors mode Été | Écart voulu : la Journée commence aussitôt (AD-2) |
| Les fériés viennent d'une API internet. Liste vide : jour ouvré | `JoursFeries_API.lua`, `isJourFerie` | Calcul local (AD-3) |
| La scène `Nuit 2` a été retirée le 7/12/2026, jugée inutile | Commit `d32126e` | Une seule phase `nuit` |
| La `Nuit` commence à 23 h, ou 23 h 59 le week-end, dans le schéma ; le PRD lui donne 1 h et 3 h | `scenarios.puml`, PRD | Tranché le 22/12/2026 : la phase suit le schéma ; 1 h et 3 h deviennent deux horaires des lumières (story 2) |

## Story seam contracts

### Horaires proposés

| Phase | Jour ouvré | Jour de repos | Origine |
| --- | --- | --- | --- |
| Préparation chauffage | 7 h 00 | 8 h 00 | Domoticz |
| Réveil | 7 h 45 | 9 h 50 | Domoticz |
| Journée, mode Normal | 8 h 05 | 10 h 00 | Domoticz |
| Journée, mode Été ou Vacances | 10 h 00 | 10 h 00 | Domoticz |
| Soirée | Coucher du soleil + 45 min | Coucher du soleil + 45 min | Domoticz |
| Nuit | 23 h 00 | 23 h 59 | **Décision** de VinZ & Caro, 22/12/2026 |

Jour de repos : samedi, dimanche et jour férié. Il se juge à la date du jour : la Nuit commence à 23 h le vendredi, à 23 h 59 le samedi et le dimanche.

La phase Nuit règle le chauffage. Les lumières ont leurs propres horaires, tous les jours : extinction à 1 h, puis vérification à 3 h. Ce ne sont pas des phases : ils seront déclarés avec les scénarios de la story 2 (E03-REQ-22 et 23).

### API

| Méthode | Route | Contrat | Réponses |
| --- | --- | --- | --- |
| GET | `/api/v1/statuts` | Existante : `mode` et `phase` s'ajoutent à la liste | 200, 401 |
| PUT | `/api/v1/statuts/mode` | Corps `{ "valeur": "vacances" }` ; réponse : le statut `mode` | 200, 400, 401, 403, 413, 422, 503 |

```json
{ "statuts": [
  { "cle": "presence", "nom": "Présence", "valeur": "presents",
    "depuis": "2026-12-22T16:42:10Z", "misAJour": "2026-12-22T17:40:00Z",
    "telephones": { "declares": 2, "connectes": 1 } },
  { "cle": "mode", "nom": "Mode", "valeur": "normal",
    "depuis": "2026-12-20T09:00:00Z" },
  { "cle": "phase", "nom": "Phase", "valeur": "soiree",
    "depuis": "2026-12-22T16:42:00Z", "misAJour": "2026-12-22T17:40:00Z",
    "prochaine": { "valeur": "nuit", "prevueLe": "2026-12-22T22:00:00Z" } } ] }
```

| Statut | `motif` | Cas | Journalisé |
| --- | --- | --- | --- |
| 200 | | Mode appliqué. Redemander le mode en cours répond aussi 200 et ne change pas `depuis` | Oui |
| 400 | `requete_invalide` | Corps illisible ou suivi d'autres données | Oui, refus |
| 403 | `role_insuffisant` (**nouveau**) | Jeton valide, rôle autre que `admin` | Oui, refus |
| 413 | `corps_trop_grand` | Plus de 4 096 octets | Oui, refus |
| 422 | `valeur_invalide` | Mode inconnu | Oui, refus |
| 503 | `journal_indisponible` | Journal non inscriptible ; le mode ne change pas | Non, logs seulement |

**Journal** : format inchangé. Une demande de mode donne une ligne `type: commande`, `action: mode`, `valeur: vacances`, sans `equipementId`. Un changement de phase n'est pas une commande : il va dans les logs du hub, avec l'heure prévue et l'heure réelle.

## Data schema and migrations

**`config/phases.yaml`**, nouveau fichier obligatoire, repris dans l'empreinte et dans `GET /api/v1/configuration` :

```yaml
fuseau: Europe/Paris
phases:
  - cle: preparation_chauffage
    ouvre: "07:00"
    repos: "08:00"
  - cle: reveil
    ouvre: "07:45"
    repos: "09:50"
  - cle: journee
    ouvre: "08:05"
    repos: "10:00"
    modes: { ete: "10:00", vacances: "10:00" }   # tous les jours dans ce mode
  - cle: soiree
    coucher: { ete: 45, hiver: 45 }              # minutes après le coucher du soleil
  - cle: nuit
    ouvre: "23:00"
    repos: "23:59"
```

| Champ | Valeurs possibles |
| --- | --- |
| `fuseau` | Nom de fuseau connu |
| `cle` | Les cinq phases, toutes présentes, dans cet ordre |
| `ouvre`, `repos` | `HH:MM`, hors de 02:00 à 02:59 (heure absente ou double aux changements d'heure). Pour `nuit` : de 22:00 à 23:59 |
| `modes` | `ete`, `vacances` ; phase `journee` seulement |
| `coucher` | −120 à 120 minutes ; phase `soiree` seulement. `ete` vaut pendant l'heure d'été, `hiver` le reste de l'année, sans lien avec le mode Été |

Refus au démarrage, avec fichier et ligne : phase absente, en double ou dans le désordre, horaires non croissants de `preparation_chauffage` à `journee`, valeur hors bornes.

**Statuts** :

| `cle` | Valeurs possibles | Règle |
| --- | --- | --- |
| `phase` | `preparation_chauffage`, `reveil`, `journee`, `soiree`, `nuit`, `inconnue` | `inconnue` tant que l'horloge n'a pas été synchronisée depuis le démarrage ; `prochaine` est alors absente |
| `mode` | `normal`, `ete`, `vacances` | `normal` au premier démarrage |

**`etats.json`** : deux champs, `phase` et `mode`, de la même forme que `presence`. Le paquet `phases` n'écrit que ces deux champs, et aucun autre producteur ne les écrit. La présence remplace aujourd'hui toute la table `mesures` à chaque changement ; `phase` et `mode` sont hors de cette table et ne risquent donc rien.

Aucune migration : un ancien fichier se lit tel quel. Retour arrière : l'ancienne version ignore ces champs et les perd à sa première écriture ; le mode repart alors à `normal`.

**Déploiement** : une variable Portainer, sans nouveau port, image ni conteneur.

| Variable | Valeur | Si elle manque |
| --- | --- | --- |
| `NESTOR_IA_POSITION` | Latitude et longitude arrondies au dixième de degré, par exemple `48.9,2.3` | Centre de la France, avec un avertissement dans les logs. L'heure de la Soirée peut se décaler d'une demi-heure environ |

Une valeur illisible ou hors de la métropole fait refuser le démarrage, en nommant la variable.

## Component and state flows

```mermaid
stateDiagram-v2
  [*] --> Inconnue: démarrage
  Inconnue --> PhaseEnCours: horloge synchronisée
  state PhaseEnCours {
    Preparation --> Reveil: 7 h 45 ou 9 h 50
    Reveil --> Journee: 8 h 05, ou 10 h
    Journee --> Soiree: coucher + 45 min
    Soiree --> Nuit: 23 h ou 23 h 59
    Nuit --> Preparation: 7 h ou 8 h
  }
  note right of PhaseEnCours: au démarrage, le hub rejoint directement la phase en cours
```

```mermaid
sequenceDiagram
  participant A as Administrateur
  participant H as API du hub
  participant J as Journal
  participant P as Phases et mode
  A->>H: PUT /statuts/mode {vacances}
  H->>H: identité, rôle, valeur
  H->>J: contrôle préalable (E01 AD-14)
  H->>P: changer le mode
  P->>P: conserver, recalculer la phase
  H->>J: ligne de résultat
  H-->>A: 200, statut mode
  Note over P: aucune commande vers un équipement
```

## Invariants and decisions

### AD-1 — La phase se calcule
- **Binds:** E03-REQ-01, 02, 08, 09, 11, INV-1, INV-11
- **Prevents:** une phase fausse après une coupure à l'heure d'un changement.
- **Rule:** La phase est le résultat d'un calcul sur l'heure, les horaires, le mode et la position. Le hub la recalcule toutes les 10 s et après chaque changement de mode.
- **Rule:** Les horaires s'appliquent en heure locale du `fuseau`, dont les règles sont embarquées dans le binaire. Le fuseau du conteneur ne compte pas.
- **Why:** 10 s tiennent dans la tolérance de ±30 s et suivent un recalage de l'horloge, ce qu'une minuterie longue ne fait pas.

### AD-2 — Un cycle avance, il ne recule pas
- **Binds:** E03-REQ-05, 06, 07
- **Prevents:** un Réveil rejoué à 9 h parce que quelqu'un passe en mode Été.
- **Rule:** Un cycle va d'une Préparation chauffage à la suivante. La phase est la plus avancée du cycle dont l'heure est passée, ou celle déjà atteinte si elle est plus avancée.
- **Rule:** `depuis` donne l'heure prévue du changement, ou l'heure du changement de mode si c'est lui qui fait avancer la phase.
- **Rule:** La Soirée commence au plus tard 15 minutes avant la Nuit, même si le coucher du soleil et son décalage donnent une heure plus tardive.
- **Why:** avec une Nuit à 23 h, la Soirée de fin juin tomberait vers 22 h 43 à Paris et vers 23 h 08 à Brest. Sans cette limite, elle serait sautée, et les volets ne se fermeraient pas.
- **Why:** la phase atteinte est conservée dans `etats.json` pour tenir cette règle après un redémarrage.

### AD-3 — Jours fériés calculés, sans internet
- **Binds:** E03-REQ-03, 04, INV-1, OQ-15
- **Prevents:** un jour férié traité comme un jour ouvré parce qu'une API n'a pas répondu.
- **Rule:** Le hub calcule les 11 jours fériés de métropole : 8 dates fixes, et 3 dates déduites de Pâques (lundi de Pâques, Ascension, lundi de Pentecôte). Il n'appelle aucun service.
- **Why:** écart avec OQ-15, qui chargeait les fériés mobiles un an à l'avance. Un essai du calcul donne les bonnes dates pour 2026, 2027 et 2028 ([calendrier de contrôle](https://icalendrier.fr/feries/)).
- **Limite:** un férié ajouté ou retiré par la loi demande une nouvelle version du hub.

### AD-4 — Coucher du soleil calculé dans le hub
- **Binds:** E03-REQ-05, INV-1, INV-9, OQ-4, OQ-16
- **Prevents:** un appel à une API météo, une dépendance abandonnée, ou l'adresse de la maison publiée sur GitHub.
- **Rule:** Le hub calcule le coucher du soleil avec les formules de la NOAA, sans dépendance. Les tests le comparent à des valeurs de référence, à 2 minutes près.
- **Rule:** La position vient seulement de `NESTOR_IA_POSITION`, arrondie au dixième de degré. Le hub ne l'écrit ni dans l'API ni dans les logs.
- **Why:** la bibliothèque Go candidate, `go-sunrise` v1.1.0, n'a pas eu de version depuis août 2022 : notre règle d'obsolescence (OQ-14) la classe « non maintenue ». L'arrondi change l'heure d'une trentaine de secondes au plus, dans un essai fait autour de Paris.

### AD-5 — Pas de phase sans horloge sûre
- **Binds:** E03-REQ-10, OQ-15
- **Prevents:** une phase fausse après une coupure de courant, le Pi n'ayant pas d'horloge sauvegardée.
- **Rule:** La phase vaut `inconnue` jusqu'à la première synchronisation constatée depuis le démarrage du hub. Une désynchronisation plus tardive ne l'efface pas. L'alerte existante (E01 AD-28) prévient.
- **Limite:** si le courant et internet tombent ensemble, la phase reste `inconnue` jusqu'au retour d'internet. Sans effet en story 3.1, mais les scénarios s'arrêteraient. Piste pour la story 2 : prendre aussi l'heure sur le NAS.

### AD-6 — Le mode est une valeur remplacée par un administrateur
- **Binds:** E03-REQ-13 à 17, INV-3, INV-6
- **Prevents:** deux modes cumulés, ou un mode changé par un rôle qui n'en a pas le droit.
- **Rule:** `PUT /api/v1/statuts/mode` remplace le mode. Une seule valeur existe, donc Vacances et Été ne se cumulent pas.
- **Rule:** Seul le rôle `admin` peut écrire. Tout autre rôle reçoit 403 `role_insuffisant`. Les droits des routes existantes ne changent pas.
- **Why:** `PUT` et non `POST …/commandes` : aucun équipement ne confirme, et répéter la demande ne change rien. L'IA (E10) passera par la confirmation d'INV-5 avant d'utiliser cette route.

### AD-7 — Un paquet `phases`, sans lien vers le pilotage
- **Binds:** E03-REQ-09, limite « aucun équipement commandé »
- **Prevents:** une commande envoyée par la story 3.1, ou un moteur de scénarios mêlé au calendrier.
- **Rule:** Le paquet `phases` contient le calendrier, le soleil, le calcul et la valeur du mode. Il n'importe ni `pilotage`, ni `z2m`, ni `deconz`. Un test d'architecture le vérifie.
- **Rule:** Il reçoit l'heure et l'état de synchronisation par des fonctions, pour que les tests rejouent une année entière.

### AD-8 — Statuts : une forme commune, compatible avec la story 1.4
- **Binds:** E01-REQ-50, E03-REQ-01, 13, 18
- **Prevents:** deux formes de statut selon la story construite en premier, ou un producteur qui écrase les valeurs d'un autre.
- **Rule:** `cle`, `nom`, `valeur` (texte), `depuis` et `misAJour` sont communs. Le détail propre à une clé va dans un champ facultatif : `telephones` pour `presence`, `prochaine` pour `phase`.
- **Rule:** La réponse pour `presence` reste identique. Dans `openapi.yaml`, `telephones` quitte la liste des champs obligatoires.
- **Rule:** Chaque producteur n'écrit que ses propres clés dans `etats.json`.
- **Why:** mêmes règles que la conception de la story 1.4 ([PR 61](https://github.com/vzwingma/NestorIA/pull/61), E01 AD-39, pas encore validée). La première story construite rend `telephones` facultatif et déplace le type `Statut` dans `modele` ; la seconde ajoute seulement ses clés. Aucune n'attend l'autre.

Vérification : le pire retard d'un changement de phase est de 10 s, sous les ±30 s d'OKR-2. Aucun AD n'ouvre de port ni ne dépend de l'IA. La phase demande une horloge synchronisée une fois depuis le démarrage (AD-5, choix d'OQ-15) ; le reste fonctionne sans internet.

## Recette sur le Pi

| Vérification | Attendu |
| --- | --- |
| Deux jours de suite, dont un jour de repos | Chaque phase à son heure, à 30 s près, dans les logs |
| Heure de la Soirée comparée à celle de Domoticz | Moins de 3 minutes d'écart |
| Passage en Vacances, puis redémarrage du hub | Mode conservé, une ligne au journal, aucun équipement commandé |
| Internet coupé une soirée, hub en marche | La phase change normalement |

Pendant la cohabitation, le mode de Domoticz et celui de NestorIA sont indépendants : changer l'un ne change pas l'autre. Celui de NestorIA n'a pas d'effet sur la maison avant les stories suivantes.

## Vérification de conception

- Archify, `architecture-hub`, à mettre à jour au build : module `phases` ; liens `api` → `phases` (statuts, mode), `phases` → `etats` (conserve), `phases` → `modele` (types). `config` lit un fichier de plus, sans lien nouveau.
- Archify, `erd-modele` : `statut` gagne `prochaine` ; entité `phase` (`cle`, `ouvre`, `repos`, `modes`, `coucher`).
- Le contrôle d'écart n'a pas été lancé : aucun code n'est modifié.

## Spine impact and deferred

Pas d'`arch-spine`, pas d'ADR : ces choix se défont sans migration. Au build, la story met à jour `openapi.yaml`, [docs/hub/api.md](../../../../../docs/hub/api.md), [docs/hub/modele-donnees.md](../../../../../docs/hub/modele-donnees.md), la pile `deploy/pi/docker-compose.yml` et, dans le wiki, la page Déploiement.

Laissé à `bmad-build` : noms des fichiers et fonctions, valeurs de référence des tests, découpage des commits.

Laissé aux stories suivantes : actions sur les équipements, rejeu de la phase, lever du soleil + 30 min, paramètres des scénarios (OQ-2), notifications.

## Assumptions

- Les horaires de la documentation Domoticz sont ceux du planificateur en service.
- Préparation et Réveil gardent leurs horaires habituels en modes Été et Vacances, comme dans Domoticz.
- Un férié suit les horaires de repos pour toutes les phases, Nuit comprise (PRD).

## Open questions

À trancher par VinZ & Caro. C'est une valeur de `phases.yaml` : elle ne change pas la conception.

1. **Décalage de la Soirée** : garder 45 min après le coucher en été comme en hiver (proposé), ou partir de 0 comme écrit dans OQ-4 ?
