---
title: "Conception technique de l'epic E08 : consommation Linky"
template: arch-epic
status: accepted
created: "2026-12-31"
updated: "2026-12-31"
sources:
  - _bmad-output/initiative-nestor-ia/tickets/epic-energie-linky/epic-energie-linky.md
  - docs/architecture/adr/0025-historique-mongodb-atlas-tenu-par-le-hub.md
  - composants/hub/internal/historique
  - https://github.com/vzwingma/DomoticzLinky
---

# Conception technique de l'epic E08 : consommation Linky

> **Conception validée par VinZ & Caro le 31/12/2026.** Aucun code écrit. Décisions AD-1 à AD-8, [ADR-0026](../../../../../docs/architecture/adr/0026-releve-linky-par-le-hub.md).

**En bref.** Chaque matin, le hub demande à Conso API la consommation des 7 derniers jours et la range dans MongoDB Atlas. Pendant les premiers jours, il reprend aussi les totaux des années passées. L'écran « Historique » du web et de la tablette gagne « Électricité », en kWh et en euros. Rien dans AWS, aucun coût.

![Un mois, un jour, une année](mockups/energie.png)

Valeurs inventées pour les images.

## Constats

| Constat (31/12/2026) | Conséquence |
| --- | --- |
| Conso API demande 2 à 3 requêtes par jour au plus, et bloque une adresse pour des mois | Budget compté sur disque (AD-2) |
| La courbe tient en 7 jours par requête, au pas de 15 min ; sa somme égale le total du jour d'Enedis (vérifié par votre plan 011) | Une seule requête par jour suffit (AD-1) |
| La veille est publiée vers 8 h, parfois 1 à 2 h plus tard | Relevé entre 8 h 30 et 10 h, une seule reprise 3 h après (AD-1) |
| Un module tiers indique 36 mois de totaux par jour et 24 mois de courbe | Reprise des totaux ; profondeur à constater (AD-3) |
| `GET /historique` rend des moyennes de points valables 2 h, sans pas de 15 min | Une route et une collection à part (AD-4, AD-5) |
| Domoticz fait déjà 2 requêtes par jour sur ce compteur | Son plugin est coupé avant (AD-7) |

## Vue d'ensemble

```mermaid
flowchart LR
  E[Enedis] --> C[Conso API]
  subgraph Maison
    H[Hub, paquet linky<br/>relève, compte, calcule le coût]
  end
  M[(MongoDB Atlas<br/>collection energie)]
  W[Web et tablette]
  H ==>|3 requêtes par jour au plus| C
  H ==>|connexion existante| M
  W -->|GET /energie, sur place ou relayé| H
```

```mermaid
sequenceDiagram
  participant H as Hub
  participant C as Conso API
  participant M as Atlas
  Note over H: entre 8 h 30 et 10 h
  H->>M: la base répond-elle ?
  H->>H: compter la requête, sur disque
  H->>C: courbe des 7 derniers jours
  alt La veille est là
    C-->>H: quarts d'heure
    H->>M: un document par jour
    opt Passé à reprendre, ou trou ancien
      H->>C: un lot
      H->>M: totaux par jour
    end
  else Pas encore publiée, ou panne
    H->>H: une seule reprise, 3 h plus tard
  end
```

## Contrat de lecture

`GET /api/v1/energie?periode=mois&date=2026-11-01`, en local et relayée à distance comme les autres routes.

```json
{ "periode": "mois", "de": "2026-10-31T23:00:00Z", "a": "2026-11-30T23:00:00Z", "pas": "P1D",
  "debuts": ["2026-10-31T23:00:00Z", "…"],
  "wh": [5248, null], "eur": [1.04, null],
  "total": { "wh": 188000, "eur": 37.32, "abonnementEur": 19.88, "joursConnus": 28, "jours": 30 },
  "premiere": "2023-12-31", "derniere": "2026-12-30", "detailDepuis": "2026-12-28" }
```

| Champ | Valeurs possibles |
| --- | --- |
| `periode` | `jour` (24 heures), `semaine`, `mois` (par jour), `annee` (par mois) |
| `date` | `AAAA-MM-JJ`, un jour de la période, à l'heure de Paris |
| `pas` | `PT1H`, `P1D`, `P1M` |
| `wh` | Énergie de l'intervalle ; `null` : aucune donnée. Un mois incomplet donne la somme des jours connus |
| `eur` | Coût TTC, hors abonnement ; `null` sans donnée ou sans tarif |
| `total` | Sommes ; `abonnementEur` : abonnement annuel au prorata des jours, `null` pour un jour ou une semaine. Total connu même sans détail par heure |
| `premiere`, `derniere` | Premier et dernier jour connus |
| `detailDepuis` | Premier jour connu heure par heure |

| Statut | `motif` | Cas |
| --- | --- | --- |
| 400 | `requete_invalide` | Période ou date illisible, date future |
| 403 | `role_insuffisant` | Invité |
| 503 | `historique_injoignable` | Atlas injoignable ou non réglé |

## Données

Un document par jour, dans la collection `energie` de la base `nestor-ia` :

```json
{ "_id": "2026-12-30", "jour": "2026-12-30T00:00:00Z", "wh": 5248, "w": [132, 128, 140] }
```

| Objet | Contenu |
| --- | --- |
| `_id` | Jour, à l'heure de Paris |
| `wh` | Total du jour ; absent si des quarts d'heure manquent |
| `w` | Puissance moyenne de chaque quart d'heure : 96 valeurs, 92 ou 100 au changement d'heure, `null` si manquante ; absent pour un jour repris du passé |
| `config/energie.yaml` | Tarifs, chacun avec sa date de début (AD-6) |
| `NESTOR_IA_LINKY_JETON`, `NESTOR_IA_LINKY_PRM` | Dans Portainer. **Secrets.** Vides : pas de relevé ; un seul des deux, ou un numéro qui n'a pas 14 chiffres : le hub refuse de démarrer |
| `/donnees/linky.json`, droits 0600 | Requêtes du jour, heure du relevé, avancement de la reprise |
| Mesure technique `linky` | `normale`, `en_retard`, `refuse` ; absente si non réglé |
| Alertes `linky_refuse`, `linky_en_retard` | Gravité `alerte` |

Place : environ 1 Ko par jour, soit moins de 1 Mo par an. Effacement après 5 ans, comme les autres mesures.

## Décisions de la story 1

### AD-1 — Une requête par jour, qui relit 7 jours
- **Binds:** E08-REQ-01, 03
- **Prevents:** un jour perdu après une panne, ou des requêtes pour rien.
- **Rule:** Le hub demande `courbe_de_charge_consommation` pour les 7 jours qui finissent hier. Une panne de 6 jours se répare donc seule.
- **Rule:** L'heure est tirée au sort une fois, entre 8 h 30 et 10 h, puis gardée : Conso API demande d'éviter les heures rondes.
- **Rule:** Veille absente ou incomplète, erreur 429 ou 5xx, délai dépassé : une seule reprise, 3 h plus tard. Erreur 400, 401 ou 403 : rien avant le lendemain.
- **Rule:** Les heures d'Enedis marquent la fin du quart d'heure, à l'heure de Paris.

### AD-2 — Trois requêtes par jour, quoi qu'il arrive
- **Binds:** E08-REQ-02
- **Prevents:** l'adresse de la maison bloquée pour des mois.
- **Rule:** Une requête est comptée sur disque avant de partir. Si le compteur ne peut pas être écrit, elle ne part pas.
- **Rule:** Relevé, reprise d'erreur et lot du passé : un de chaque par jour au plus, jamais deux à la fois. Un redémarrage ne remet rien à zéro.
- **Rule:** Le hub vérifie qu'Atlas répond avant chaque requête : une donnée qu'on ne peut pas ranger n'est pas demandée.
- **Rule:** Aucun bouton « relever maintenant ».

### AD-3 — Le passé : les totaux par jour, un lot par matin
- **Binds:** E08-REQ-04, 03
- **Rule:** Après un relevé réussi, le hub demande `consommation_quotidienne` par lots de 365 jours, du plus récent au plus ancien, jusqu'au refus d'Enedis ou à 36 mois. Il lui faut 3 ou 4 matins.
- **Rule:** Un lot n'est marqué fait qu'une fois rangé dans Atlas. Il n'écrase jamais un jour déjà connu en détail.
- **Rule:** Après une panne de plus de 7 jours, le même créneau comble les trous, 7 jours par matin.

| Critère | **A. Totaux par jour (proposé)** | B. Aussi le détail par quart d'heure | C. Rien |
| --- | --- | --- | --- |
| Requêtes | 3 ou 4 | Environ 104 de plus, pour 24 mois | 0 |
| Durée à une par jour | 3 ou 4 jours | 3 mois et demi | — |
| Comparer avec l'an dernier | Oui, par jour, mois et année | Oui | Dans un an |
| Voir un jour passé heure par heure | Non | Oui | Non |

- **Why:** Conso API déconseille d'utiliser ses requêtes pour un long historique. Le détail commence à la mise en service.

### AD-4 — Une collection à part
- **Binds:** E08-REQ-01, 06
- **Prevents:** une consommation prise pour une température : une valeur Linky vaut 15 minutes exactement et arrive le lendemain.
- **Rule:** Même base, même connexion que l'historique (ADR-0025), collection `energie`. Le numéro de compteur n'y figure pas.
- **Rule:** Relire un jour le réécrit : aucun doublon.

### AD-5 — Le hub additionne, l'écran dessine
- **Binds:** E08-REQ-06, 07
- **Rule:** Rôle minimal `utilisateur`. Ni la story 5.6 ni sa route ne changent.
- **Rule:** Pour un mois ou une année, le hub ne lit que les totaux, sans les quarts d'heure.

### AD-6 — Le tarif dans la configuration, daté
- **Binds:** E08-REQ-05
- **Prevents:** les factures passées recalculées au prix du jour.
- **Rule:** `config/energie.yaml` donne, pour chaque date de début, le prix TTC du kWh et l'abonnement TTC par an, réparti par jour. Chaque jour est compté au tarif en vigueur. Avant le premier tarif : des kWh, pas d'euros. L'abonnement est facultatif : `null` pour les périodes où il n'est pas connu.
- **Limite:** un changement de prix, une ou deux fois par an en général, passe par une PR, comme le reste de la configuration. Le dépôt est public : le prix et l'abonnement y sont lisibles, avec leur accord (VinZ & Caro, 31/12/2026).
- **Limite:** le coût est une estimation, pas votre facture.

```yaml
tarifs: # neuf prix plus anciens, donnés par VinZ & Caro le 31/12/2026, précèdent celui-ci
  - depuis: "2026-10-01"
    kwhEur: 0.22861
    abonnementAnEur: 187.12
```

### AD-7 — Domoticz d'abord coupé, puis le jeton
- **Binds:** E08-REQ-02, 08, 09
- **Rule:** Sans les deux variables, rien ne part. La PR peut donc être fusionnée avant la bascule.
- **Rule:** `linky_refuse` s'ouvre dès que le jeton est refusé (il dure 3 ans) ; `linky_en_retard` après 3 jours sans jour nouveau, si internet marche. Les deux se résolvent au relevé suivant.
- **Rule:** Le jeton et le numéro de compteur ne sortent ni dans les logs, ni dans une erreur, ni dans l'API. La requête s'identifie comme le demande Conso API, avec le nom du projet et l'adresse du dépôt.
- **Écarté :** la puissance maximale du jour, que Domoticz affiche. Elle coûterait une requête de plus ; l'heure la plus forte se lit déjà sur la courbe.

## Décision de la story 2

### AD-8 — « Électricité » dans l'écran Historique
- **Binds:** E08-REQ-10 à 12, E06 AD-81, AD-84 à AD-87
- **Rule:** Un choix « Électricité » après « Chauffage », mêmes périodes et mêmes règles que les autres graphes. La fiche du Linky, dans la vue Technique, y mène directement par un bouton « Électricité, hier : 5,2 kWh » (REPLAN du 01/01/2027, E06 AD-103 ; il était dans l'onglet « Températures »). Web et tablette seulement ; rien pour l'invité.
- **Rule:** Ouverture sur le mois en cours : la journée en cours n'existe jamais, Enedis publie le lendemain.
- **Rule:** Des barres en kWh. À côté : total, coût, abonnement et total payé pour un mois ou une année ; coût seul pour un jour ou une semaine.
- **Rule:** « Comparer à l'an dernier », pour un mois ou une année : une seconde lecture, barres grises (`chart-other`). L'écart ne porte que sur les jours connus des deux côtés.

| Critère | **A. Dans « Historique » (proposé)** | B. Un onglet « Énergie » |
| --- | --- | --- |
| Onglets | Inchangés, 6 sur grand écran | 7, dont un absent du téléphone |
| Code | Graphes et périodes de la story 6.7 repris | Écran en plus |
| Facile à trouver | Par la ligne de l'onglet « Températures » | Oui |

- **À savoir :** pour l'écart sur une année en cours, l'application a besoin des jours ; elle lit alors les mois concernés, sans calcul en plus dans le hub.

## Livraison et étapes humaines

1. **VinZ, avant le build :** un appel `consommation_quotidienne` du 01/01/2025 au 01/01/2026, depuis la collection Bruno du dépôt `domotique`, dossier « Linky ConsoAPI (boris.sh) ». Il compte dans les 3 requêtes du jour.
2. Story 1, une PR : sans effet tant que les variables sont vides.
3. **VinZ, un soir :** désactiver le matériel Linky dans Domoticz, puis régler les deux variables dans Portainer et redéployer. Le premier relevé part le lendemain matin.
4. Story 2, une PR, après la story 6.7.
5. Wiki : jeton, renouvellement, changement de tarif.

Une session d'agent ne manipule pas le jeton.

## Tests et recette

- **Faux Conso API** dans la pile sans internet, avec les réponses anonymisées de votre plugin ; horloge simulée. Aucun test n'appelle le vrai service.
- Route dans `openapi.yaml`, Bruno, test d'intégration, Playwright.
- **Recette :** 7 jours comparés au site d'Enedis, au Wh près.

## À vérifier au début du build

- Période acceptée par `consommation_quotidienne` : 365 jours, constaté le 31/12/2026 par VinZ & Caro. Profondeur réelle : à constater pendant la reprise.
- Date de fin du jeton : si elle s'y lit, prévenir 30 jours avant.
- Heure en double fin octobre : jamais observée par votre plugin.

## Vérification de conception

- Archify, à modifier après validation : `architecture-hub` (module `linky`, Conso API), `architecture-globale` (le connecteur Linky quitte AWS), `erd-modele` (document `energie`, tarif). `docs/architecture/architecture.md` : §4 et feuille de route.
- Contrôle d'écart non lancé : aucun code n'est modifié.

Sources lues le 31/12/2026 : [Conso API](https://conso.boris.sh/documentation), [règles d'usage](https://conso.boris.sh/blocage-ip), [module Node-RED pour les profondeurs](https://flows.nodered.org/node/@flecoufle/node-red-linky), [contrat constaté le 27/11/2026](https://github.com/vzwingma/domotique/blob/master/docs/plans/011_reports/PHASE_0_CONTRAT_CONSO_API_V2.md).
