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

- [Analyse critique et alternatives](#analyse-critique-et-alternatives) : autres systèmes, fragilités, options A, B et C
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
3. **Une phase ne peut pas donner toutes les heures.** Décision du 22/12/2026 : chauffage à 23 h, lumières à 1 h et 3 h. Une règle doit donc pouvoir partir d'une phase, d'une heure, du soleil ou d'un changement de présence. À concevoir en story 2, quelle que soit l'option.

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

### Horaires proposés

| Phase | Jour ouvré | Jour de repos | Origine |
| --- | --- | --- | --- |
| Petit matin | 7 h 00 | 8 h 00 | Domoticz (« Préparation chauffage ») |
| Réveil | 7 h 45 | 10 h 00 | **Décision** de VinZ & Caro, 22/12/2026 |
| Journée | 8 h 05 | 10 h 20 | Domoticz ; **proposition** de 10 h 20 pour rester après le Réveil de 10 h |
| Journée, en Vacances ou avec l'Été actif | 10 h 00 | 10 h 20 | Domoticz ; même proposition |
| Soirée | Coucher du soleil + 0 min au cœur de l'hiver, + 45 min au cœur de l'été | Idem | **Décision** de VinZ & Caro, 22/12/2026, à ajuster à l'usage |
| Nuit | 23 h 00 | 23 h 59 | **Décision** de VinZ & Caro, 22/12/2026 |

Jour de repos : samedi, dimanche et jour férié. Il se juge à la date du jour : la Nuit commence à 23 h le vendredi, à 23 h 59 le samedi et le dimanche.

Le Petit matin précède le Réveil : le chauffage part avant que la famille se lève, sauf avec l'Été actif. Le Réveil pré-ouvre les volets des deux chambres, avec les règles de `Scene_1_Reveil` ; la Journée ouvre tous les volets. Le volet de la chambre de l'enfant suit les mêmes règles que les autres, contrairement à Domoticz (VinZ & Caro, 22/12/2026). Ces actions relèvent de la story 4 (E03-REQ-35 à 38).

La phase Nuit règle le chauffage. Les lumières ont leurs propres horaires, tous les jours : extinction à 1 h, puis vérification à 3 h. Ce ne sont pas des phases : ils seront déclarés avec les scénarios de la story 2 (E03-REQ-22 et 23).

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
| `NESTOR_IA_POSITION` | Latitude et longitude arrondies au dixième de degré, par exemple `48.9,2.3` | Centre de la France, avec un avertissement dans les logs. L'heure de la Soirée peut se décaler d'une demi-heure environ |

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
- **Rule:** La position vient seulement de `NESTOR_IA_POSITION`, arrondie au dixième de degré. Le hub ne l'écrit ni dans l'API ni dans les logs.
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
- **Why:** mêmes règles que la conception de la story 1.4 ([PR 61](https://github.com/vzwingma/NestorIA/pull/61), E01 AD-39, pas encore validée). La première story construite rend `telephones` facultatif et déplace le type `Statut` dans `modele` ; la seconde ajoute seulement ses clés. Aucune n'attend l'autre.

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

## Spine impact and deferred

Pas d'`arch-spine`, pas d'ADR : ces choix se défont sans migration. Au build, la story met à jour `openapi.yaml`, [docs/hub/api.md](../../../../../docs/hub/api.md), [docs/hub/modele-donnees.md](../../../../../docs/hub/modele-donnees.md), la pile `deploy/pi/docker-compose.yml` et, dans le wiki, la page Déploiement.

Laissé à `bmad-build` : noms des fichiers et fonctions, valeurs de référence des tests, découpage des commits.

Laissé aux stories suivantes : actions sur les équipements, rejeu de la phase, lever du soleil + 30 min, paramètres des scénarios (OQ-2), notifications.

À traiter en story 4 : les niveaux de volets quand Vacances et Été se cumulent.

## Assumptions

- Les horaires de la documentation Domoticz sont ceux du planificateur en service.
- Le Petit matin et le Réveil gardent leurs horaires habituels en Vacances et en Été, comme dans Domoticz.
- Un férié suit les horaires de repos pour toutes les phases, Nuit comprise (PRD).

## Open questions

Aucune pour la story 3.1.
