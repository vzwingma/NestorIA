---
title: "Conception technique de l'epic E03 : scénarios, mode et présence (stories 3.1 et 3.2)"
template: arch-epic
status: accepted
created: "2026-12-22"
updated: "2026-12-23"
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

- **[Story 3.1](../tickets/story-connaitre-la-phase-de-la-journee-et-le-mode-du-domicile.md), phase et mode : validée par VinZ & Caro le 22/12/2026**, livrée. Elle ne commande aucun équipement. Les sections jusqu'à « Recette sur le Pi » la décrivent.
- **[Story 3.2](../tickets/story-eclairer-la-maison-selon-la-phase-et-la-presence.md), éclairage et moteur de scénarios : relue par VinZ & Caro le 23/12/2026, corrections intégrées ; la fusion de la PR 86 vaut validation.** Elle a sa propre section, [Story 2](#story-2--éclairage-et-moteur-de-scénarios).
- Les stories 3 et 4 recevront leur section avant leur build.

## Table of Contents

- [Analyse critique et alternatives](#analyse-critique-et-alternatives) : autres systèmes, fragilités, options A, B et C
- [Context and inherited spine](#context-and-inherited-spine) : epic, invariants, décisions d'E01 réutilisées
- [Codebase grounding](#codebase-grounding) : ce qui existe dans le hub et dans Domoticz
- [Story seam contracts](#story-seam-contracts) : horaires, routes, journal
- [Data schema and migrations](#data-schema-and-migrations) : `phases.yaml`, statuts, `etats.json`, déploiement
- [Component and state flows](#component-and-state-flows) : cycle des phases, choix du mode
- [Invariants and decisions](#invariants-and-decisions) : AD-1 à AD-8
- [Recette sur le Pi](#recette-sur-le-pi)
- [Vérification de conception](#vérification-de-conception)
- [Story 2 : éclairage et moteur de scénarios](#story-2--éclairage-et-moteur-de-scénarios) : options, `scenarios.yaml`, routes, journal, AD-9 à AD-18, passage de Domoticz à NestorIA
- [Spine impact and deferred](#spine-impact-and-deferred)
- [Assumptions](#assumptions)
- [Open questions](#open-questions)

## Analyse critique et alternatives

Demandée par VinZ & Caro le 22/12/2026. **Option B choisie par VinZ & Caro le 22/12/2026** ; les sections suivantes la décrivent.

**Ce qui tient.** Présence, mode et phase répondent à trois questions : qui est là, dans quelle période, à quel moment. Les garder séparés est le bon choix.

| Système | Ce qu'il fait | Leçon |
| --- | --- | --- |
| Hubitat | Un seul « mode » global porte à la fois le moment et la présence. Des utilisateurs [s'en plaignent](https://community.hubitat.com/t/sleep-awake-should-be-untethered-from-modes/165704) et ajoutent des interrupteurs virtuels pour séparer les deux | Ne pas fusionner présence, mode et phase |
| openHAB | Le modèle communautaire [« Time of Day »](https://community.openhab.org/t/design-pattern-simple-state-machine-e-g-time-of-day/15407) publie un état du moment, que les autres règles lisent ; la présence est un autre état | Même principe que notre phase. Un état peut être sauté si le soleil passe avant l'heure fixe : AD-2 traite ce cas pour la Soirée |
| Home Assistant | Pour le crépuscule, [conseille la hauteur du soleil](https://www.home-assistant.io/docs/automation/trigger/) plutôt qu'un décalage fixe, car la durée du crépuscule varie | Un décalage unique toute l'année est à éviter (AD-4) |
| Jeedom | Le [plugin Mode](https://doc.jeedom.com/en_US/plugins/organization/mode) exécute des actions à l'entrée et à la sortie d'un mode | Proche des scènes Domoticz ; un changement manqué laisse un état faux (AD-1) |

**Ce qui était fragile dans l'option A.**

1. **Été et Vacances s'excluent.** Vacances prime sur Été. En vacances à la maison pendant une canicule, la maison suit donc les réglages normaux : volets ouverts à 100 % le matin au lieu de 10 % ([paramètres actuels](../../../prd-nestor-ia/inventaire-parite.md#paramètres-actuels-des-scénarios)). « Il fait chaud » et « nous sommes en vacances » sont deux informations indépendantes.
2. **« Préparation chauffage » n'est pas un moment de la journée.** C'est une action, à lancer au début d'une phase. La phase d'avant le Réveil reste utile, mais prend le nom d'un moment.
3. **Une phase ne peut pas donner toutes les heures.** Décision du 22/12/2026 : chauffage à 23 h, lumières à 1 h et 3 h (précisé le 23/12/2026 : les lumières s'éteignent aussi à 23 h). Une règle doit donc pouvoir partir d'une phase, d'une heure, du soleil ou d'un changement de présence. À concevoir en story 2, quelle que soit l'option.

| Option | Contenu | Pour | Contre |
| --- | --- | --- | --- |
| A — Comme Domoticz | 5 phases ; mode Normal, Été ou Vacances | Conception prête, parité directe | Garde les fragilités 1 et 2 |
| **B — Trois informations, mieux découpées (choisie)** | 5 phases : Petit matin, Réveil, Journée, Soirée, Nuit. Mode Normal ou Vacances. Réglage « Été » à part, activé ou non. La préparation du chauffage devient l'action de début du Petit matin (story 4) | Vacances et canicule se cumulent ; phases claires | Revient sur « Vacances prime sur Été » ; un réglage de plus à changer ; niveaux « vacances + été » à définir (OQ-2) |
| C — Sans phase | Un planning par équipement | Souplesse totale | Heures répétées partout ; plus de « phase en cours » à rejouer au retour |

B coûte peu, car rien n'est codé. Après la mise en service, il aurait fallu changer l'API, le fichier d'horaires et les scénarios.

## Context and inherited spine

- Epic : [La maison suit la journée, le mode et la présence](../epic-scenarios-mode-presence.md) (E03). Exigences de la story : E03-REQ-01 à 18 et 47 à 49.
- OKR : parité avec Domoticz (OKR-1). La tolérance de ±30 s d'OKR-2 borne le retard d'un changement de phase.
- Invariants : local d'abord (INV-1), identité obligatoire (INV-3), journal complet (INV-6), règles déterministes (INV-11).
- Pas d'`arch-spine` parent. Les `AD-n` repartent à AD-1 et se citent « E03 AD-1 » hors de ce document. Ceux du [socle du hub](../../epic-socle-du-hub/arch-epic-socle-du-hub/arch-epic-socle-du-hub.md) se citent « E01 AD-n ».
- Décisions d'E01 réutilisées : journal contrôlé avant l'action (E01 AD-14), données privées dans Portainer (E01 AD-25), états conservés dans un fichier (E01 AD-27), alerte d'horloge (E01 AD-28).

## Codebase grounding

**Dans le hub**, relevé au commit `7224336` :

| Module | Aujourd'hui | Ce que la story en fait |
| --- | --- | --- |
| `presence` | Définit `Statut`, avec `telephones` obligatoire, et publie la présence | `Statut` passe dans `modele` ; `telephones` devient facultatif (AD-8) |
| `api` | `GET /statuts` lit la présence seule | Réunit présence, phase, mode et Été ; une route d'écriture pour le mode, une pour l'Été |
| `etats` | Conserve présence, mesures, alertes et équipements | Trois valeurs de plus : phase, mode et Été |
| `horloge` | Lit la synchronisation, ouvre l'alerte | Inchangé ; la phase lit la même information |
| `config` | Quatre fichiers YAML | Un cinquième : `phases.yaml` |
| `jeton` | Rôles `admin` et `enfant`, sans différence d'effet | Premier contrôle de rôle du hub (AD-6) |

**Dans Domoticz** :

| Constat | Source | Conséquence |
| --- | --- | --- |
| La phase est posée par chaque scène, au moment où elle s'exécute | `Scene_*.lua`, `Device_Label_Scene_Phase.lua` | Une scène manquée laisse une phase fausse. Le hub calcule la phase (AD-1) |
| Les horaires sont dans le planificateur, pas dans les scripts | [ARCHITECTURE.md §2.4](https://github.com/vzwingma/domotique/blob/master/docs/ARCHITECTURE.md) | Horaires repris de la documentation, à confirmer |
| « Journée » a trois variantes : normale, été, vacances | `Scene_2a`, `2b`, `2c` | Une seule phase `journee` ; le mode et l'Été sont deux statuts à part |
| Un jour ouvré, passer d'Été à Normal entre 8 h 05 et 10 h fait sauter la Journée | `Scene_2a` ignore le créneau de 10 h, `2b` s'arrête hors mode Été | Écart voulu : la Journée commence aussitôt (AD-2) |
| Les fériés viennent d'une API internet. Liste vide : jour ouvré | `JoursFeries_API.lua`, `isJourFerie` | Calcul local (AD-3) |
| La scène `Nuit 2` a été retirée le 7/12/2026, jugée inutile | Commit `d32126e` | Une seule phase `nuit` |
| La `Nuit` commence à 23 h, ou 23 h 59 le week-end, dans le schéma ; le PRD lui donne 1 h et 3 h | `scenarios.puml`, PRD | Tranché le 22/12/2026 : la phase suit le schéma ; 1 h et 3 h deviennent deux horaires des lumières (story 2) |

## Story seam contracts

### Horaires

| Phase | Jour ouvré | Jour de repos | Origine |
| --- | --- | --- | --- |
| Petit matin | 7 h 00 | 8 h 00 | Domoticz (« Préparation chauffage ») |
| Réveil | 7 h 45 | 10 h 00 | **Décision** de VinZ & Caro, 22/12/2026 |
| Journée | 8 h 05 | 10 h 20 | Domoticz ; 10 h 20 validé par VinZ & Caro le 22/12/2026, pour rester après le Réveil de 10 h |
| Journée, en Vacances ou avec l'Été actif | 10 h 00 | 10 h 20 | Domoticz ; même décision |
| Soirée | Coucher du soleil + 0 min au cœur de l'hiver, + 45 min au cœur de l'été | Idem | **Décision** de VinZ & Caro, 22/12/2026, à ajuster à l'usage |
| Nuit | 23 h 00 | 23 h 59 | **Décision** de VinZ & Caro, 22/12/2026 |

Jour de repos : samedi, dimanche et jour férié. Il se juge à la date du jour : la Nuit commence à 23 h le vendredi, à 23 h 59 le samedi et le dimanche.

Le Petit matin précède le Réveil : le chauffage part avant que la famille se lève, sauf avec l'Été actif. Le Réveil pré-ouvre les volets des deux chambres, avec les règles de `Scene_1_Reveil` ; la Journée ouvre tous les volets. Le volet de la chambre de l'enfant suit les mêmes règles que les autres, contrairement à Domoticz (VinZ & Caro, 22/12/2026). Ces actions relèvent de la story 4 (E03-REQ-35 à 38).

La phase Nuit règle le chauffage et éteint les lumières (précisé le 23/12/2026, E03-REQ-56). Les lumières ont en plus deux horaires, tous les jours : extinction à 1 h, puis vérification à 3 h. Ce ne sont pas des phases : ils sont déclarés avec les scénarios de la story 2 (E03-REQ-22 et 23).

### API

| Méthode | Route | Contrat | Réponses |
| --- | --- | --- | --- |
| GET | `/api/v1/statuts` | Existante : `mode`, `ete` et `phase` s'ajoutent à la liste | 200, 401 |
| GET | `/api/v1/configuration/jours-feries?annee=2027` | **Nouvelle** : jours fériés calculés ; sans `annee`, l'année en cours. De 2000 à 2099, sinon 422 `valeur_invalide` | 200, 401, 422 |
| PUT | `/api/v1/statuts/mode` | Corps `{ "valeur": "vacances" }` ; `normal` ou `vacances` ; réponse : le statut `mode` | 200, 400, 401, 403, 413, 422, 503 |
| PUT | `/api/v1/statuts/ete` | Corps `{ "valeur": "actif" }`, `actif` ou `inactif` ; réponse : le statut `ete` | Les mêmes |

```json
{ "statuts": [
  { "cle": "presence", "nom": "Présence", "valeur": "presents",
    "depuis": "2026-12-22T16:42:10Z", "misAJour": "2026-12-22T17:40:00Z",
    "telephones": { "declares": 2, "connectes": 1 } },
  { "cle": "mode", "nom": "Mode", "valeur": "normal",
    "depuis": "2026-12-20T09:00:00Z" },
  { "cle": "ete", "nom": "Été", "valeur": "inactif",
    "depuis": "2026-09-20T09:00:00Z" },
  { "cle": "phase", "nom": "Phase", "valeur": "soiree",
    "depuis": "2026-12-22T16:42:00Z", "misAJour": "2026-12-22T17:40:00Z",
    "prochaine": { "valeur": "nuit", "prevueLe": "2026-12-22T22:00:00Z" } } ] }
```

```json
{ "annee": 2027, "joursFeries": [
  { "date": "2027-01-01", "nom": "Jour de l'an" },
  { "date": "2027-03-29", "nom": "Lundi de Pâques" } ] }
```

Réponses de `PUT /api/v1/statuts/mode` et de `PUT /api/v1/statuts/ete` :

| Statut | `motif` | Cas | Journalisé |
| --- | --- | --- | --- |
| 200 | | Valeur appliquée. Redemander la valeur en cours répond aussi 200 et ne change pas `depuis` | Oui |
| 400 | `requete_invalide` | Corps illisible ou suivi d'autres données | Oui, refus |
| 403 | `role_insuffisant` (**nouveau**) | Jeton valide, rôle autre que `admin` | Oui, refus |
| 413 | `corps_trop_grand` | Plus de 4 096 octets | Oui, refus |
| 422 | `valeur_invalide` | Valeur inconnue | Oui, refus |
| 503 | `journal_indisponible` | Journal non inscriptible ; la valeur ne change pas | Non, logs seulement |

**Journal** : format inchangé. Une demande de mode donne une ligne `type: commande`, `action: mode`, `valeur: vacances`, sans `equipementId` ; une demande d'Été, `action: ete`, `valeur: actif`. Un changement de phase n'est pas une commande : il va dans les logs du hub, avec l'heure prévue et l'heure réelle.

## Data schema and migrations

**`config/phases.yaml`**, nouveau fichier obligatoire, repris dans l'empreinte et dans `GET /api/v1/configuration` :

```yaml
fuseau: Europe/Paris
phases:
  - cle: petit_matin
    ouvre: "07:00"
    repos: "08:00"
  - cle: reveil
    ouvre: "07:45"
    repos: "10:00"
  - cle: journee
    ouvre: "08:05"
    repos: "10:20"
    vacances: "10:00"                            # au plus tôt, en mode Vacances
    ete: "10:00"                                 # au plus tôt, avec l'Été actif
  - cle: soiree
    coucher: { hiver: 0, ete: 45 }               # minutes après le coucher, aux deux solstices
  - cle: nuit
    ouvre: "23:00"
    repos: "23:59"
```

| Champ | Valeurs possibles |
| --- | --- |
| `fuseau` | Nom de fuseau connu |
| `cle` | Les cinq phases, toutes présentes, dans cet ordre |
| `ouvre`, `repos` | `HH:MM`, hors de 02:00 à 02:59 (heure absente ou double aux changements d'heure). Pour `nuit` : de 22:00 à 23:59 |
| `vacances`, `ete` | `HH:MM` ; phase `journee` seulement. Entre l'horaire du jour (`ouvre` ou `repos`) et ceux-ci, le plus tardif l'emporte |
| `coucher` | −120 à 120 minutes ; phase `soiree` seulement. `hiver` vaut au jour le plus court, `ete` au jour le plus long ; entre les deux, le décalage suit la durée du jour. Sans lien avec le réglage Été |

Refus au démarrage, avec fichier et ligne : phase absente, en double ou dans le désordre, horaires non croissants de `petit_matin` à `journee`, valeur hors bornes.

**Statuts** :

| `cle` | Valeurs possibles | Règle |
| --- | --- | --- |
| `phase` | `petit_matin`, `reveil`, `journee`, `soiree`, `nuit`, `inconnue` | `inconnue` tant que l'horloge n'a pas été synchronisée depuis le démarrage ; `prochaine` est alors absente |
| `mode` | `normal`, `vacances` | `normal` au premier démarrage |
| `ete` | `actif`, `inactif` | `inactif` au premier démarrage. Se cumule avec les deux modes |

**`etats.json`** : trois champs, `phase`, `mode` et `ete`, de la même forme que `presence`. Le paquet `phases` n'écrit que ces trois champs, et aucun autre producteur ne les écrit. La présence remplace aujourd'hui toute la table `mesures` à chaque changement ; ces trois champs sont hors de cette table et ne risquent donc rien.

Aucune migration : un ancien fichier se lit tel quel. Retour arrière : l'ancienne version ignore ces champs et les perd à sa première écriture ; le mode repart alors à `normal` et l'Été à `inactif`.

**Déploiement** : une variable Portainer, sans nouveau port, image ni conteneur.

| Variable | Valeur | Si elle manque |
| --- | --- | --- |
| `NESTOR_IA_POS_LONG_LAT` | Longitude puis latitude, arrondies au dixième de degré, par exemple `2.3,48.9` | Centre de la France, avec un avertissement dans les logs. L'heure de la Soirée peut se décaler d'une demi-heure environ |

Une valeur illisible ou hors de la métropole fait refuser le démarrage, en nommant la variable.

## Component and state flows

```mermaid
stateDiagram-v2
  [*] --> Inconnue: démarrage
  Inconnue --> PhaseEnCours: horloge synchronisée
  state PhaseEnCours {
    PetitMatin --> Reveil: 7 h 45 ou 10 h
    Reveil --> Journee: 8 h 05, 10 h ou 10 h 20
    Journee --> Soiree: coucher + 0 à 45 min
    Soiree --> Nuit: 23 h ou 23 h 59
    Nuit --> PetitMatin: 7 h ou 8 h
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

`PUT /statuts/ete` suit le même chemin.

## Invariants and decisions

### AD-1 — La phase se calcule
- **Binds:** E03-REQ-01, 02, 08, 09, 11, INV-1, INV-11
- **Prevents:** une phase fausse après une coupure à l'heure d'un changement.
- **Rule:** La phase est le résultat d'un calcul sur l'heure, les horaires, le mode, l'Été et la position. Le hub la recalcule toutes les 10 s et après chaque changement de mode ou d'Été.
- **Rule:** Les horaires s'appliquent en heure locale du `fuseau`, dont les règles sont embarquées dans le binaire. Le fuseau du conteneur ne compte pas.
- **Why:** 10 s tiennent dans la tolérance de ±30 s et suivent un recalage de l'horloge, ce qu'une minuterie longue ne fait pas.

### AD-2 — Un cycle avance, il ne recule pas
- **Binds:** E03-REQ-05, 06, 07
- **Prevents:** un Réveil rejoué à 9 h parce que quelqu'un active l'Été.
- **Rule:** Un cycle va d'un Petit matin au suivant. La phase est la plus avancée du cycle dont l'heure est passée, ou celle déjà atteinte si elle est plus avancée.
- **Rule:** `depuis` donne l'heure prévue du changement, ou l'heure du changement de mode ou d'Été si c'est lui qui fait avancer la phase.
- **Rule:** La Soirée commence au plus tard 15 minutes avant la Nuit, même si le coucher du soleil et son décalage donnent une heure plus tardive.
- **Why:** avec une Nuit à 23 h, la Soirée de fin juin tomberait vers 22 h 43 à Paris et vers 23 h 08 à Brest. Sans cette limite, elle serait sautée, et les volets ne se fermeraient pas.
- **Why:** la phase atteinte est conservée dans `etats.json` pour tenir cette règle après un redémarrage.

### AD-3 — Jours fériés calculés, sans internet
- **Binds:** E03-REQ-03, 04, 47, INV-1, OQ-15
- **Prevents:** un jour férié traité comme un jour ouvré parce qu'une API n'a pas répondu.
- **Rule:** Le hub calcule les 11 jours fériés de métropole : 8 dates fixes, et 3 dates déduites de Pâques (lundi de Pâques, Ascension, lundi de Pentecôte). Il n'appelle aucun service.
- **Why:** calcul validé par VinZ & Caro le 22/12/2026. C'est un écart avec OQ-15, qui chargeait les fériés mobiles un an à l'avance. Un essai du calcul donne les bonnes dates pour 2026, 2027 et 2028 ([calendrier de contrôle](https://icalendrier.fr/feries/)).
- **Rule:** `GET /api/v1/configuration/jours-feries` donne la date et le nom de chaque férié, pour les relire. L'écran de configuration de l'application (E06) les affichera ; d'ici là, la requête Bruno suffit.
- **Limite:** un férié ajouté ou retiré par la loi demande une nouvelle version du hub.

### AD-4 — Coucher du soleil calculé dans le hub
- **Binds:** E03-REQ-05, INV-1, INV-9, OQ-4, OQ-16
- **Prevents:** un appel à une API météo, une dépendance abandonnée, ou l'adresse de la maison publiée sur GitHub.
- **Rule:** Le hub calcule le coucher du soleil avec les formules de la NOAA, sans dépendance. Les tests le comparent à des valeurs de référence, à 2 minutes près.
- **Rule:** La position vient seulement de `NESTOR_IA_POS_LONG_LAT`, arrondie au dixième de degré. Le hub ne l'écrit ni dans l'API ni dans les logs.
- **Rule:** Le décalage suit la durée du jour entre les deux valeurs déclarées, sans saut d'un jour à l'autre. Autour de Paris : 16 h 55 le 21 décembre (+ 0), 19 h 24 le 20 mars (+ 22), 22 h 42 le 21 juin (+ 45).
- **Why:** changer de décalage au passage à l'heure d'été ferait sauter la Soirée de 45 min d'un coup. Une hauteur de soleil unique, comme dans Home Assistant, ne convient pas non plus : le souhait vaut 0° environ en hiver et −6° en été.
- **Luminosité réelle :** aucun des 16 équipements ne la mesure. Un capteur Zigbee comme l'[Aqara T1](https://www.zigbee2mqtt.io/devices/GZCGQ11LM.html) la donnerait, en lux. Il pourrait avancer la Soirée par temps sombre, dans une plage autour du coucher, et le calcul resterait le repli si le capteur se tait. Une météo en ligne est écartée : elle demande internet (INV-1). Hors de cette story.
- **Why:** la bibliothèque Go candidate, `go-sunrise` v1.1.0, n'a pas eu de version depuis août 2022 : notre règle d'obsolescence (OQ-14) la classe « non maintenue ». L'arrondi change l'heure d'une trentaine de secondes au plus, dans un essai fait autour de Paris.

### AD-5 — Pas de phase sans horloge sûre
- **Binds:** E03-REQ-10, OQ-15
- **Prevents:** une phase fausse après une coupure de courant, le Pi n'ayant pas d'horloge sauvegardée.
- **Rule:** La phase vaut `inconnue` jusqu'à la première synchronisation constatée depuis le démarrage du hub. Une désynchronisation plus tardive ne l'efface pas. L'alerte existante (E01 AD-28) prévient.
- **Limite:** si le courant et internet tombent ensemble, la phase reste `inconnue` jusqu'au retour d'internet. Sans effet en story 3.1, mais les scénarios s'arrêteraient. Piste pour la story 2 : prendre aussi l'heure sur le NAS.

### AD-6 — Le mode et l'Été sont deux valeurs indépendantes, changées par un administrateur
- **Binds:** E03-REQ-13 à 17, 48, 49, INV-3, INV-6
- **Prevents:** une canicule ignorée parce que la famille est en vacances, ou un réglage changé par un rôle qui n'en a pas le droit.
- **Rule:** `PUT /api/v1/statuts/mode` remplace le mode, `PUT /api/v1/statuts/ete` active ou désactive l'Été. Changer l'un ne change jamais l'autre.
- **Rule:** Seul le rôle `admin` peut écrire. Tout autre rôle reçoit 403 `role_insuffisant`. Les droits des routes existantes ne changent pas.
- **Why:** décision de VinZ & Caro du 22/12/2026, qui remplace « Vacances prime sur Été » (OQ-13).
- **Why:** `PUT` et non `POST …/commandes` : aucun équipement ne confirme, et répéter la demande ne change rien. L'IA (E10) passera par la confirmation d'INV-5 avant d'utiliser ces routes.

### AD-7 — Un paquet `phases`, sans lien vers le pilotage
- **Binds:** E03-REQ-09, limite « aucun équipement commandé »
- **Prevents:** une commande envoyée par la story 3.1, ou un moteur de scénarios mêlé au calendrier.
- **Rule:** Le paquet `phases` contient le calendrier, le soleil, le calcul, la valeur du mode et celle de l'Été. Il n'importe ni `pilotage`, ni `z2m`, ni `deconz`. Un test d'architecture le vérifie.
- **Rule:** Il reçoit l'heure et l'état de synchronisation par des fonctions, pour que les tests rejouent une année entière.

### AD-8 — Statuts : une forme commune, compatible avec la story 1.4
- **Binds:** E01-REQ-50, E03-REQ-01, 13, 18, 48
- **Prevents:** deux formes de statut selon la story construite en premier, ou un producteur qui écrase les valeurs d'un autre.
- **Rule:** `cle`, `nom`, `valeur` (texte), `depuis` et `misAJour` sont communs. Le détail propre à une clé va dans un champ facultatif : `telephones` pour `presence`, `prochaine` pour `phase`.
- **Rule:** La réponse pour `presence` reste identique. Dans `openapi.yaml`, `telephones` quitte la liste des champs obligatoires.
- **Rule:** Chaque producteur n'écrit que ses propres clés dans `etats.json`.
- **Why:** mêmes règles que la conception de la story 1.4 ([PR 61](https://github.com/vzwingma/NestorIA/pull/61), E01 AD-39, validée). La première story construite rend `telephones` facultatif et déplace le type `Statut` dans `modele` ; la seconde ajoute seulement ses clés. Aucune n'attend l'autre.

Vérification : le pire retard d'un changement de phase est de 10 s, sous les ±30 s d'OKR-2. Aucun AD n'ouvre de port ni ne dépend de l'IA. La phase demande une horloge synchronisée une fois depuis le démarrage (AD-5, choix d'OQ-15) ; le reste fonctionne sans internet.

## Recette sur le Pi

| Vérification | Attendu |
| --- | --- |
| Deux jours de suite, dont un jour de repos | Chaque phase à son heure, à 30 s près, dans les logs |
| Heure de la Soirée comparée au coucher du soleil officiel | Coucher + décalage du jour, à 3 minutes près |
| Passage en Vacances, Été activé, puis redémarrage du hub | Les deux conservés, deux lignes au journal, aucun équipement commandé |
| Internet coupé une soirée, hub en marche | La phase change normalement |

Pendant la cohabitation, le mode de Domoticz et celui de NestorIA sont indépendants : changer l'un ne change pas l'autre. Le mode et l'Été de NestorIA n'ont pas d'effet sur la maison avant les stories suivantes.

## Vérification de conception

- Archify, `architecture-hub`, à mettre à jour au build : module `phases` ; liens `api` → `phases` (statuts, mode, Été), `phases` → `etats` (conserve), `phases` → `modele` (types). `config` lit un fichier de plus, sans lien nouveau. La route des fériés passe par `api` → `phases`.
- Archify, `erd-modele` : `statut` gagne `prochaine` ; entité `phase` (`cle`, `ouvre`, `repos`, `vacances`, `ete`, `coucher`).
- Le contrôle d'écart n'a pas été lancé : aucun code n'est modifié.

## Story 2 : éclairage et moteur de scénarios

**Proposée puis relue par VinZ & Caro le 23/12/2026, corrections intégrées. La fusion de la PR 86 vaut validation ; aucun code avant.** Exigences : E03-REQ-19 à 30 et 50 à 57. Le moteur servira aussi aux volets et au chauffage (story 4), qui ne sont pas conçus ici.

**En bref.** Un nouveau fichier, `config/scenarios.yaml`, déclare six scénarios d'éclairage. Un nouveau paquet, `scenarios`, les lance à l'heure et passe par le chemin de commande existant. Un administrateur peut désactiver un scénario sans nouvelle version du hub. Domoticz garde les volets et le chauffage jusqu'à la story 4.

### Points tranchés

Réponses de VinZ & Caro le 23/12/2026.

| Question | Décision |
| --- | --- |
| Extinction du soir | Tout s'éteint au début de la Nuit, 23 h ou 23 h 59, comme dans Domoticz, que la famille soit là ou non. Remplace la lecture du 22/12/2026, qui n'éteignait qu'à 1 h |
| Retour à la maison entre le début de la Nuit et 1 h | TV G. et TV D. s'allument dès qu'un téléphone est connecté au Wi-Fi. Écart voulu avec Domoticz, qui n'allume qu'en Soirée |
| 1 h | Tout s'éteint, quoi qu'il en soit |
| 3 h | Vérification que tout est éteint |
| Veilleuse de l'enfant à 1 h et à 3 h | Éteinte avec le reste, aux deux passages |
| Niveau de la lampe TV G. | 20 %, comme dans Domoticz |
| Désactiver un scénario à chaud | Oui, avec un synoptique clair des phases, scénarios et actions dans l'application web (E06, AD-18) |

### Constats dans l'existant

| Constat | Source | Conséquence |
| --- | --- | --- |
| Domoticz éteint tout au début de la Nuit : 23 h, ou 23 h 59 les jours de repos | `Scene_4_Nuit.lua`, événement `Scenario Nuit` | Repris (E03-REQ-56) |
| Il éteint aussi tout 30 min après le lever du soleil et au départ du dernier téléphone | `Devices_Lampes.lua` | Repris. Autour de Paris : 9 h 11 fin décembre, 6 h 16 fin juin |
| Il allume TV G. à 20 % et TV D. au début de la Soirée si quelqu'un est là, et au retour pendant la Soirée | `Scene_3_Soiree.lua`, `Devices_Lampes.lua` | Repris dans un seul scénario à deux déclencheurs |
| « Lampes du salon » désigne ici TV G. et TV D., pas le groupe « Lumières Salon », qui contient aussi la cuisine et le plafonnier | Mêmes scripts | Le scénario vise les deux lampes, pas le groupe |
| TV D. est une prise : elle n'a pas de niveau | `config/equipements.yaml` | `marche: true` pour elle, `niveau: 20` pour TV G. |
| « Toutes lumières » comprend la lampe et la veilleuse de l'enfant | `Groupes_Lampes.lua`, `config/groupes.yaml` | Elles s'éteignent avec le reste (décision du 23/12/2026) |
| `Scene_3_Soiree.lua` allume les lampes **et** ferme les volets | Script | Il ne peut pas être coupé en entier avant la story 4 (AD-17) |
| Le journal connaît déjà la nature et le canal `regle` | `journal.go`, `openapi.yaml` | Rien à inventer pour l'auteur : une règle n'en a pas |
| `commandes.Service` est le chemin unique d'une commande : contrôle, journal, envoi, résultat par membre | `commandes.go` (E05 AD-4) | Le moteur l'appelle, sans deuxième chemin |
| `phases` calcule le coucher du soleil, pas le lever | `soleil.go` | Le lever s'y ajoute, avec les mêmes formules |

### Options pour le moteur

| Option | Pour | Contre |
| --- | --- | --- |
| **A. Scénarios déclarés en YAML, vocabulaire fermé (recommandée)** | Lisible sans connaître Go ; validé au démarrage et par la CI ; l'IA pourra proposer une règle que l'on relit (E10) | Un besoin hors du vocabulaire demande du code |
| B. Une fonction Go par scénario | Aucune limite, moins de code au départ | Chaque réglage est du code ; l'IA devrait écrire du Go pour proposer une règle |
| C. Langage embarqué (Lua, expressions) | Souplesse de Domoticz | Une erreur ne se voit qu'à l'exécution : c'est ce que l'on quitte |

A reprend la forme éprouvée de Home Assistant : déclencheur, condition, action. Décision consignée dans l'[ADR-0011](../../../../../docs/architecture/adr/0011-scenarios-declares-dans-la-configuration.md), proposé.

### Modèle de données

**`config/scenarios.yaml`**, nouveau fichier obligatoire (`scenarios: []` si aucun). Il entre dans l'empreinte et dans `GET /api/v1/configuration`.

```yaml
scenarios:
  - id: 01a2a039-1c7b-7ba9-b385-e6f803a7f6f4
    alias: lampes-du-soir
    nom: Lampes du soir
    quand:
      - { phase: soiree }                              # début de la Soirée
      - { presence: presents }                         # retour à la maison
    si: { presence: presents, phases: [soiree, nuit], avant: "01:00" }
    actions:
      - { equipementId: 01a29939-1fb5-70e7-9123-6dc433b1ca2f, niveau: 20 }    # Lumière TV G.
      - { equipementId: 01a29939-2004-7478-96f6-7f44d47eda0f, marche: true }  # Prise Lumière TV D.
  - id: 01a2a039-1ce0-7ad1-88c0-e4802691daa5
    alias: extinction-du-matin
    nom: Extinction du matin
    quand:
      - { lever: { hiver: 30, ete: 30 } }              # minutes après le lever du soleil
    actions:
      - { groupeId: 01a29a8d-3214-7493-a25f-c2b0016f1578, marche: false }     # Toutes lumières
  - id: 01a2a253-27ef-7a81-8c55-c064f4688f1e
    alias: extinction-du-soir
    nom: Extinction du soir
    quand:
      - { phase: nuit }                                # 23 h, ou 23 h 59 les jours de repos
    actions:
      - { groupeId: 01a29a8d-3214-7493-a25f-c2b0016f1578, marche: false }
  - id: 01a2a039-1d2f-73fa-812e-1070de6531c2
    alias: extinction-de-1h
    nom: Extinction de 1 h
    quand:
      - { heure: "01:00" }
    actions:
      - { groupeId: 01a29a8d-3214-7493-a25f-c2b0016f1578, marche: false }
  - id: 01a2a039-1d79-719f-90e9-a09497b4723f
    alias: verification-de-la-nuit
    nom: Vérification de la nuit
    quand:
      - { heure: "03:00" }
    actions:
      - { groupeId: 01a29a8d-3214-7493-a25f-c2b0016f1578, marche: false, seulementAllumees: true }
  - id: 01a2a039-1dc1-7119-bd62-f37fc609538d
    alias: extinction-au-depart
    nom: Extinction au départ
    quand:
      - { presence: absents }
    actions:
      - { groupeId: 01a29a8d-3214-7493-a25f-c2b0016f1578, marche: false }
```

| Champ | Obligatoire | Valeurs possibles |
| --- | --- | --- |
| `id` | oui | UUID, unique parmi tous les objets |
| `alias` | non | unique parmi tous les objets |
| `nom` | oui | 1 à 64 caractères, unique parmi les scénarios |
| `quand` | oui | Au moins un déclencheur. Un seul suffit à lancer le scénario |
| `si` | non | Toutes les conditions présentes doivent être vraies au moment du lancement |
| `actions` | oui | Au moins une, exécutées dans l'ordre |

| Déclencheur | Valeurs | Se produit |
| --- | --- | --- |
| `phase` | une des cinq phases | au début de cette phase |
| `heure` | `"HH:MM"`, hors de 02:00 à 02:59 | tous les jours à cette heure locale |
| `lever` | `{ hiver, ete }`, de −120 à 120 minutes | après le lever du soleil ; même règle progressive que `coucher` (AD-4) |
| `presence` | `presents`, `absents` | quand la présence change et prend cette valeur |

| Condition | Valeurs | Vraie si |
| --- | --- | --- |
| `presence` | `presents`, `absents` | la présence publiée a cette valeur |
| `phases` | liste de phases | la phase en cours est dans la liste |
| `avant` | `"HH:MM"`, hors de 02:00 à 02:59 | cette heure n'est pas encore passée dans le cycle en cours, qui va d'un Petit matin au suivant |

| Action | Valeurs | Règle |
| --- | --- | --- |
| `equipementId` ou `groupeId` | un seul des deux | Lumière, ou groupe de la famille `lumieres`. Les autres types sont refusés jusqu'à la story 4 |
| `marche` ou `niveau` | un seul des deux | Capacité que la cible sait commander ; mêmes bornes que l'API |
| `seulementAllumees` | `true` | Avec `marche: false` seulement : ne commande que les lumières qui ne sont pas connues éteintes (AD-13) |

Refus au démarrage, avec fichier et ligne : champ inconnu, déclencheur ou condition hors de ces listes, cible inconnue, capacité absente, valeur hors bornes, scénario sans déclencheur ni action.

**`etats.json`** : une table `scenarios`, par identifiant, écrite seulement par le paquet `scenarios` (AD-8). Elle garde l'état `actif` ou `inactif` et le dernier déclenchement : heure prévue, heure réelle, résultat, motif. Aucune migration : un ancien fichier se lit tel quel, et chaque scénario commence `actif`. Retour arrière : l'ancienne version ignore la table et la perd à sa première écriture. Écritures sur la carte SD : une par déclenchement, soit six à dix par jour.

### API

| Méthode | Route | Contrat | Réponses |
| --- | --- | --- | --- |
| GET | `/api/v1/scenarios` | **Nouvelle** : phases du cycle et scénarios, avec leur définition, leur état, leur prochain et leur dernier déclenchement | 200, 401 |
| PUT | `/api/v1/scenarios/{id}/etat` | **Nouvelle** : corps `{ "valeur": "inactif" }`, `actif` ou `inactif` ; réponse : le scénario | 200, 400, 401, 403, 404, 413, 422, 503 |
| GET | `/api/v1/journal?type=scenario` | Existante : filtre facultatif `type`, `commande`, `securite` ou `scenario` | 200, 400, 401 |

```json
{ "phases": [
  { "valeur": "petit_matin", "debut": "2026-12-23T06:00:00Z" },
  { "valeur": "reveil", "debut": "2026-12-23T06:45:00Z" },
  { "valeur": "journee", "debut": "2026-12-23T07:05:00Z" },
  { "valeur": "soiree", "debut": "2026-12-23T15:57:00Z" },
  { "valeur": "nuit", "debut": "2026-12-23T22:00:00Z" } ],
  "scenarios": [
  { "id": "01a2a039-1c7b-7ba9-b385-e6f803a7f6f4", "alias": "lampes-du-soir", "nom": "Lampes du soir",
    "etat": "actif",
    "quand": [ { "phase": "soiree" }, { "presence": "presents" } ],
    "si": { "presence": "presents", "phases": ["soiree", "nuit"], "avant": "01:00" },
    "actions": [ { "equipementId": "01a29939-1fb5-70e7-9123-6dc433b1ca2f", "niveau": 20 },
                 { "equipementId": "01a29939-2004-7478-96f6-7f44d47eda0f", "marche": true } ],
    "prochaine": { "declencheur": "phase:soiree", "prevueLe": "2026-12-23T15:57:00Z" },
    "derniere": { "declencheur": "phase:soiree", "prevueLe": "2026-12-22T15:57:00Z",
                  "heure": "2026-12-22T15:57:01Z", "resultat": "succes" } } ] }
```

- `phases` donne les cinq phases du cycle en cours et leur heure, avec le mode et l'Été du moment. Elle est vide si la phase est `inconnue`. La phase en cours se lit dans `GET /api/v1/statuts`.
- `quand`, `si` et `actions` reprennent le fichier, avec les mêmes noms de champs.
- `prochaine` est le prochain déclenchement planifié, sans présumer des conditions. Elle est absente si le scénario ne dépend que de la présence, s'il est inactif ou si la phase est `inconnue`.
- `derniere` est absente tant que le scénario n'a jamais été déclenché. Elle porte `resultat` (`succes`, `echec` ou `refus`) et, sauf succès, `motif`, avec les valeurs du tableau [Journal](#journal). Un retour en pleine journée, conditions fausses, ne la modifie pas.
- Le `PUT` suit les règles du mode (AD-6) : rôle `admin`, motifs identiques, demande journalisée (`action: etat_scenario`).
- Pas de route pour lancer un scénario à la main ni pour en modifier le contenu : le fichier reste la source de vérité.

### Journal

Chaque déclenchement planifié, et chaque exécution due à la présence, donne une ligne de type `scenario`. Les commandes envoyées gardent leurs lignes habituelles et portent en plus `scenarioId`.

```json
{ "heure": "2026-12-23T00:00:00.4Z", "type": "scenario", "origine": { "canal": "regle" }, "nature": "regle",
  "action": "execution", "scenarioId": "01a2a039-1d2f-73fa-812e-1070de6531c2", "declencheur": "heure:01:00",
  "prevueLe": "2026-12-23T00:00:00Z", "valeur": 7, "resultat": "succes", "delaiMs": 310.2 }
```

`heure` est l'heure réelle, `delaiMs` la durée d'exécution, `valeur` le nombre d'équipements commandés. À 3 h, `valeur: 0` veut dire que tout était déjà éteint.

| `resultat` | `motif` | Cas | Compte dans OKR-2 |
| --- | --- | --- | --- |
| `succes` | | Chaque équipement a confirmé, ou est une lumière coupée au mur (E01 AD-21) | Oui, réussi si l'écart est de 30 s au plus |
| `echec` | `membres_en_echec` | Au moins un équipement n'a pas suivi ; le détail est sur sa ligne | Oui, raté |
| `echec` | `manque` | Hub arrêté à l'heure prévue, ou plus de 5 min de retard | Oui, raté |
| `echec` | `journal_indisponible` | Journal non inscriptible : rien n'est envoyé (E01 AD-14). La ligne est écrite dès que possible | Oui, raté |
| `refus` | `conditions_non_remplies` | Heure atteinte, mais personne n'est là par exemple | Non |

Un déclenchement par la présence dont les conditions sont fausses (retour en pleine journée) ne va que dans les logs du hub. Un scénario inactif n'écrit rien.

**Bilan hebdomadaire d'OKR-2** : `GET /api/v1/journal?type=scenario&limite=500` couvre une semaine avec environ six lignes par jour, tant que les 1 000 entrées gardées en mémoire remontent assez loin. Le fichier `journal.jsonl` garde tout.

### Déroulement

```mermaid
sequenceDiagram
  participant P as Phases et présence
  participant S as Scénarios
  participant D as etats.json
  participant C as Commandes
  participant J as Journal
  loop chaque seconde
    S->>P: heure sûre, phase, horaires, présence
  end
  Note over S: un déclencheur est atteint, scénario actif
  S->>D: déclenchement noté, jamais relancé
  alt conditions vraies
    loop chaque action, dans l'ordre
      S->>C: commande de nature « regle »
      C->>J: contrôle préalable, puis une ligne par équipement
      C-->>S: résultats, échecs compris
    end
    S->>J: ligne scenario, succes ou echec
  else conditions fausses
    S->>J: ligne scenario, refus
  end
```

| Situation | Ce que fait le hub |
| --- | --- |
| Soirée, personne à la maison | Rien ; les lampes s'allument au retour, jusqu'à 1 h |
| Lampe réglée à 60 % à 21 h | Elle reste à 60 % jusqu'à la Nuit, puis s'éteint |
| Début de la Nuit, présents ou absents | Tout s'éteint |
| Absents, puis retour à 0 h 45 | TV G. et TV D. s'allument dès la connexion d'un téléphone au Wi-Fi (E01 AD-24), puis s'éteignent à 1 h |
| L'un est déjà là, l'autre rentre à 0 h 45 | Rien : la présence ne change pas |
| Lumière rallumée à la main à 23 h 30 | Elle reste allumée jusqu'à 1 h |
| Lumière allumée à 2 h | Éteinte à 3 h |
| Lumière allumée à 3 h 30 | Éteinte 30 min après le lever du soleil, ou au départ |
| Hub redémarré à 21 h | Aucune commande |
| Hub arrêté de 0 h 55 à 1 h 05 | Extinction de 1 h manquée et journalisée ; la vérification de 3 h éteint tout |
| Freebox injoignable | La présence garde sa valeur (E01 AD-24) ; les horaires continuent |
| Courant et internet coupés ensemble | Pas d'heure sûre : seule l'extinction au départ fonctionne (AD-16) |
| Départ et retour en une minute, en Soirée | Extinction, puis lampes du soir : un scénario à la fois, dans l'ordre |

### Décisions de la story 2

#### AD-9 — Un scénario se déclare, avec un vocabulaire fermé
- **Binds:** E03-REQ-19, 55, INV-11, ADR-0011
- **Prevents:** un réglage caché dans le code, ou une règle dont l'erreur n'apparaît qu'à l'heure de s'exécuter.
- **Rule:** Un scénario se compose de déclencheurs, de conditions et d'actions des tableaux ci-dessus. Le hub refuse tout autre champ au démarrage.
- **Rule:** Les paramètres d'un scénario sont ses valeurs dans le fichier. Aucune valeur d'éclairage n'est écrite dans le code.
- **Rule:** La story 4 étend ce vocabulaire (volets, consigne, variantes par mode, Été et présence, rejeu) sans changer le sens des champs existants.

#### AD-10 — Un paquet `scenarios`, un seul chemin de commande
- **Binds:** E03-REQ-20 à 25, 28, INV-1, INV-6
- **Prevents:** un deuxième chemin de commande sans journal, ou `phases` qui se met à commander (AD-7).
- **Rule:** Le paquet `scenarios` appelle `commandes` pour toute commande. Il n'importe ni `phases`, ni `presence`, ni `freebox`, ni un adaptateur : `cmd/` lui fournit l'heure, la phase, les horaires et la présence par des fonctions.
- **Rule:** `phases` calcule tous les instants, lever compris. Aucun autre paquet ne calcule d'heure solaire ni de fuseau.
- **Rule:** Une action en échec n'arrête pas les suivantes. Le hub ne la relance pas ; la vérification de 3 h est la relance de la nuit.

#### AD-11 — Un déclenchement part une fois, jamais en rattrapage
- **Binds:** E03-REQ-09, 29, 54, OKR-2
- **Prevents:** des lampes qui s'allument à 22 h après une mise à jour du hub, ou un scénario joué deux fois.
- **Rule:** Le moteur regarde chaque seconde les déclencheurs atteints. Il exécute un seul scénario à la fois, dans l'ordre des heures prévues. Deux déclencheurs du même scénario au même instant donnent une seule exécution.
- **Rule:** Au démarrage, le moteur prend la phase, l'heure et la présence publiées comme point de départ. Les heures passées pendant l'arrêt sont journalisées `manque`, sans exécution.
- **Rule:** Hub en marche, un retard de 5 min au plus est rattrapé ; au-delà, le déclenchement est `manque`.
- **Rule:** Une première présence connue n'est pas un changement. Un vrai changement constaté après le redémarrage en est un.
- **Rule:** À l'arrêt du hub, la commande en cours se termine et aucune action ne commence (E01 AD-11).
- **Why:** Home Assistant ne rattrape pas non plus les heures manquées pendant un redémarrage ([discussion](https://community.home-assistant.io/t/catch-up-on-missed-triggers-following-a-restart/103999)). Ici, chaque extinction est suivie d'une autre, qui corrige l'oubli.

#### AD-12 — Un scénario agit, puis laisse la main
- **Binds:** E03-REQ-26, OQ-13
- **Prevents:** une lampe réglée à la main que le hub remet sans cesse à son niveau.
- **Rule:** Le hub ne commande une lumière qu'au moment d'un déclenchement. Entre deux, il ne corrige rien.
- **Rule:** Un déclenchement qui vise la lumière l'emporte sur une commande manuelle plus ancienne.
- **Écart avec OQ-13 :** l'état manuel tient jusqu'au prochain scénario qui vise la lumière, et non jusqu'à la phase suivante. L'extinction du matin, celle de 1 h et la vérification de 3 h ne sont pas des phases.

#### AD-13 — La vérification de 3 h se fie au dernier état connu
- **Binds:** E03-REQ-23
- **Prevents:** une lumière oubliée parce que son état était incertain.
- **Rule:** `seulementAllumees` commande toute lumière dont le dernier état connu n'est pas « éteinte », y compris injoignable ou sans état.
- **Rule:** Une lumière murale injoignable est notée « coupée au mur », sans échec (E01 AD-21).
- **Limite:** une lumière qui refuse de s'éteindre à 3 h n'ouvre pas d'alerte ; l'échec est au journal. Une notification attend l'application (E06).

#### AD-14 — Un administrateur désactive un scénario sans mise à jour
- **Binds:** E03-REQ-50 à 53, INV-3, INV-6
- **Prevents:** une nouvelle image à construire pour arrêter un scénario gênant.
- **Rule:** L'état `actif` ou `inactif` est une donnée du hub, conservée au redémarrage. Un scénario nouveau commence `actif`.
- **Rule:** Réactiver un scénario ne rejoue rien.
- **Why:** le glossaire du PRD donne ces deux états à un scénario. C'est aussi le retour arrière le plus rapide (AD-17).
- **Limite:** un scénario désactivé le reste jusqu'à ce qu'on le réactive. Un arrêt « pour ce soir seulement » est laissé à E06.

#### AD-15 — L'exécution se mesure dans le journal
- **Binds:** E03-REQ-29, INV-6, OKR-2
- **Prevents:** un taux de réussite qui ignore les scénarios qui ne sont pas partis.
- **Rule:** Chaque déclenchement planifié d'un scénario actif donne exactement une ligne `scenario`, manqué compris.
- **Rule:** `heure` moins `prevueLe` donne le retard. Un déclenchement par la présence a pour `prevueLe` l'heure du changement constaté.

#### AD-16 — Sans heure sûre, seule la présence compte
- **Binds:** E03-REQ-24, 27, OQ-15
- **Prevents:** des lumières éteintes en plein dîner parce que l'horloge du Pi est fausse.
- **Rule:** Tant que la phase vaut `inconnue`, aucun déclencheur `phase`, `heure` ou `lever` ne part, et une condition `phases` ou `avant` est fausse.
- **Rule:** L'extinction au départ n'a pas de condition d'heure : elle part quand même.
- **Écarté :** demander l'heure au NAS depuis le hub (piste d'AD-5). C'est le rôle de Linux : un second serveur de temps se règle sur le Pi, sans code. À étudier avec E12.

#### AD-17 — Domoticz cède l'éclairage, et lui seul
- **Binds:** limite « jamais une règle à la fois dans Domoticz et dans NestorIA », ADR-0011
- **Prevents:** Domoticz et NestorIA qui commandent la même lampe, ou Domoticz qui rallume une lampe d'un scénario désactivé dans NestorIA.
- **Rule:** L'éclairage automatique de Domoticz est coupé avant le déploiement de cette story. Ses scènes, ses volets, son chauffage et ses commandes manuelles continuent.
- **Why:** ADR-0006 réservait toutes les règles à Domoticz jusqu'à son arrêt. Le découpage d'E03, validé le 22/12/2026, les reprend story par story ; l'ADR-0011 l'écrit.

#### AD-18 — Une lecture suffit au synoptique
- **Binds:** E03-REQ-50, 57, demande de VinZ & Caro du 23/12/2026
- **Prevents:** une application qui relit les fichiers YAML ou recalcule les horaires pour dessiner la journée.
- **Rule:** `GET /api/v1/scenarios` donne les phases du cycle, puis chaque scénario avec ses déclencheurs, ses conditions, ses actions, son état et ses déclenchements. L'application n'y ajoute que les noms des équipements et des groupes.
- **Rule:** Le `PUT …/etat` est la seule écriture. L'écran est conçu et construit en E06.
- **Why:** le paquet `scenarios` ignore `phases` (AD-10) ; c'est `api` qui réunit les deux.

Vérification : retard d'environ 1 s pour un déclenchement seul, sous les ±30 s d'OKR-2. Aucun AD n'ouvre de port, n'appelle internet ni ne dépend de l'IA (INV-1, INV-11).

### Mise en service

Aucune variable, aucun port ni conteneur de plus. Dans le dépôt [domotique](https://github.com/vzwingma/domotique), sur une branche :

| Fichier | Modification | Effet |
| --- | --- | --- |
| `Devices_Lampes.lua` | `active = false` ([option de dzVents](https://github.com/dannybloe/dzVents)) | Plus d'extinction au lever, au départ et à 23 h, ni d'allumage au retour |
| `Scene_3_Soiree.lua` | Retirer l'appel à `activationLampeSalon` | La Soirée ne fait plus que fermer les volets |
| `Groupes_Lampes.lua`, `Devices_Lampes_Groupe.lua` | Aucune | Les groupes de Domoticz restent utilisables à la main |

1. VinZ & Caro publient ces deux changements dans Domoticz.
2. Ils déploient la nouvelle version du hub par Portainer.
3. `GET /api/v1/scenarios` montre les six scénarios `actif` et leur prochaine heure.

**Retour arrière** : passer les six scénarios à `inactif`, puis annuler les deux changements dans Domoticz. Aucune nouvelle image n'est nécessaire.

### Recette sur le Pi de la story 2

| Vérification | Attendu |
| --- | --- |
| Un soir, présents, puis un départ et un retour | Lampes allumées au début de la Soirée, tout éteint au départ, lampes rallumées au retour |
| Une lampe réglée à 60 % en Soirée | Elle garde 60 % jusqu'au début de la Nuit, puis s'éteint |
| Un soir en semaine et un soir de repos | Tout éteint à 23 h, puis à 23 h 59 |
| Retour après 23 h, maison vide | TV G. et TV D. allumées, puis éteintes à 1 h |
| Une lumière rallumée à 1 h 30 | Éteinte à 3 h, `valeur: 1` au journal |
| Redémarrage du hub en Soirée | Aucune commande au journal |
| Un scénario désactivé un soir, puis réactivé | Il ne part pas ; le choix survit à un redémarrage |
| Internet coupé une soirée | Rien ne change |
| Une semaine | Au moins 99 % de lignes `scenario` à l'heure et réussies (OKR-2) |

### Ce que la story 4 y ajoutera

Prévu sans être conçu : autres familles et capacités, variantes de valeur par mode, Été et présence avec repli sur la valeur de base (E03-REQ-46), position bornée par la position en cours (E03-REQ-37, 42), rejeu de la phase (E03-REQ-44, 45). Le moteur, le journal, l'API et le fichier restent les mêmes.

Le rejeu ne devra pas rallumer une lampe réglée à la main : à traiter en story 4 avec AD-12.

### Vérification de conception de la story 2

- Archify, `architecture-hub`, à mettre à jour au build : module `scenarios` ; liens `api` → `phases` (existant, étendu), `scenarios` → `commandes`, `scenarios` → `etats`, `scenarios` → `modele`, `scenarios` → `journal`, `api` → `scenarios`. `config` lit un fichier de plus, sans lien nouveau.
- Archify, `erd-modele` : entité `scenario`, avec ses déclencheurs, conditions et actions ; l'action vise un équipement ou un groupe.
- Documents mis à jour au build seulement : `openapi.yaml`, [docs/hub/api.md](../../../../../docs/hub/api.md), [docs/hub/modele-donnees.md](../../../../../docs/hub/modele-donnees.md), index des ADR, pages Exploitation et Déploiement du wiki.
- `tests/config/scenarios.yaml` ne vise que des lumières simulées qu'aucun autre parcours ne vérifie, pour ne pas les rendre instables.
- Le contrôle d'écart n'a pas été lancé : aucun code n'est modifié.

## Spine impact and deferred

Pas d'`arch-spine`. Story 3.1 : pas d'ADR, car ces choix se défont sans migration. Story 3.2 : [ADR-0011](../../../../../docs/architecture/adr/0011-scenarios-declares-dans-la-configuration.md), proposé, car le format des scénarios engage les stories suivantes et l'IA (E10). Au build, la story 3.1 a mis à jour `openapi.yaml`, [docs/hub/api.md](../../../../../docs/hub/api.md), [docs/hub/modele-donnees.md](../../../../../docs/hub/modele-donnees.md), la pile `deploy/pi/docker-compose.yml` et, dans le wiki, la page Déploiement.

Laissé à `bmad-build` : noms des fichiers et fonctions, valeurs de référence des tests, découpage des commits.

Laissé aux stories suivantes : actions sur les équipements, rejeu de la phase, lever du soleil + 30 min, paramètres des scénarios (OQ-2), notifications.

À traiter en story 4 : les niveaux de volets quand Vacances et Été se cumulent.

## Assumptions

- Les horaires de la documentation Domoticz sont ceux du planificateur en service.
- Le Petit matin et le Réveil gardent leurs horaires habituels en Vacances et en Été, comme dans Domoticz.
- Un férié suit les horaires de repos pour toutes les phases, Nuit comprise (PRD).

## Open questions

Aucune pour la story 3.1. Aucune pour la story 3.2 : voir [Points tranchés](#points-tranchés).
