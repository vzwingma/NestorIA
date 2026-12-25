---
title: "NestorIA : cahier des besoins (PRD)"
template: prd
status: review
stakes: usage personnel / familial
created: "2026-12-19"
updated: "2026-12-19"
review: revue bmad-review du 2026-12-19 appliquée (éditorial) ; questions de fond OQ-7 à OQ-16
sources:
  - docs/architecture/architecture.md
  - docs/architecture/adr/0001-langage-go.md
  - docs/architecture/adr/0002-zigbee2mqtt-bascule-unique.md
  - docs/architecture/adr/0003-signal-bidirectionnel-signal-cli.md
  - docs/architecture/adr/0004-hub-local-et-plan-de-controle-aws.md
  - https://github.com/vzwingma/domotique (existant, source de vérité)
---

# NestorIA : cahier des besoins (PRD)

> Relu le 19/12/2026 : prêt à découper en epics **après** arbitrage des questions OQ-7 à OQ-16 qui touchent E01, E03, E04 et E05. Les décisions reportées sont listées en fin de document.

## Table des matières

- [Problème et utilisateurs](#problème-et-utilisateurs)
- [OKR](#okr)
- [Périmètre et non-objectifs](#périmètre-et-non-objectifs)
- [Invariants](#invariants)
- [Noms partagés et interfaces](#noms-partagés-et-interfaces)
- [Parcours](#parcours)
- [Matrice des capacités](#matrice-des-capacités)
- [Carte des epics](#carte-des-epics)
- [Décisions reportées et risques](#décisions-reportées-et-risques)

## Problème et utilisateurs
**Lecteurs** : la famille (décisions produit), les agents BMAD (architecte, PO, développeurs) qui découperont ce document en epics et stories. Il s'appuie sur l'[architecture cible](../../../docs/architecture/architecture.md) et ses [ADR](../../../docs/architecture/adr/README.md), et sur l'existant documenté dans [vzwingma/domotique](https://github.com/vzwingma/domotique).

**Problème** : la maison est pilotée par Domoticz et 5 briques sur 3 machines (~20 équipements, 56 métriques, 32 scripts dzVents). C'est trop de composants, une ergonomie médiocre sur mobile, des scripts Lua difficiles à maintenir, des groupes simulés par des dispositifs virtuels, un port ouvert sur la Freebox, et aucune IA.

**Ce qu'est NestorIA** : l'application domotique familiale qui remplace Domoticz : un hub local en Go, un plan de contrôle AWS, une application Android et web, une IA (Claude) et Signal. Projet personnel, open source par commodité, pas un produit.

**Pour qui** :

| Qui | Ce qu'il fait avec NestorIA |
|---|---|
| 2 adultes, un administrateur et un utilisateur (Android chacun) | Piloter, être alertés, régler scénarios et règles, parler à l'IA, inviter ; vues techniques, configuration et journal pour l'administrateur seul |
| Invité (pass temporaire, QR code) | Voir la maison et commander ses équipements, sans compte ni installation ; compte comme présent si l'administrateur le dit |
| Enfant | Aucune interaction pour l'instant ; rôle prévu, inactif |

**Non-utilisateurs** : personne hors du foyer et de ses invités ; pas de multi-logement.

## OKR

**Critère de réussite (mots de VinZ)** : « que je ne regrette pas la bascule » : les mêmes fonctionnalités utilisées dans Domoticz, tous les équipements pilotés avec les mêmes règles ; en plus, une nouvelle ergonomie limitée aux fonctions strictement nécessaires, augmentée par l'IA. **Juges** : vous deux et l'usage au quotidien.

Passable = seuil minimal pour basculer (en dessous, on garde Domoticz) ; Bien = cible de cette livraison ; Excellent = horizon long ; il oriente l'architecture sans engager la livraison.

**Objectif 1 : basculer sans regret.**

| OKR | Mesure | Aujourd'hui | Passable | Bien | Excellent | Comment, quand | Epics |
|---|---|---|---|---|---|---|---|
| **OKR-1 — Parité fonctionnelle** | Part des équipements, groupes et règles Domoticz utilisés, reproduits et testés dans le hub | 0 % | 100 % des équipements et des règles des 9 familles | Passable + aucune régression signalée pendant les 2 semaines d'observation | Bien + scénarios simplifiés après analyse de l'usage par l'IA | Liste d'inventaire cochée ; relue à la bascule Zigbee puis à l'arrêt de Domoticz | E01 à E04 |
| **OKR-2 — Fiabilité des automatisations** | Part des déclenchements de règles et scénarios exécutés à l'heure prévue (tolérance ±30 s), sans erreur | Inconnu | ≥ 99 % | ≥ 99,5 % | ≥ 99,9 % | Journal du hub, bilan hebdomadaire | E03, E12 |
| **OKR-3 — Réactivité** | Délai entre l'appui et l'action (95e centile), en local / à distance | Local : médiane 110 ms, 95e centile 161 ms (Domoticz, lampe Zigbee, 20 essais le 19/12/2026) ; à distance : non mesuré | < 500 ms / < 2 s | ≤ 160 ms (jamais plus lent que Domoticz) / < 1 s | < 150 ms / < 500 ms | Horodatage commande → accusé de l'équipement, relevé mensuel | E01, E05, E06 |

**Objectif 2 : une maison plus lisible au quotidien.**

| OKR | Mesure | Aujourd'hui | Passable | Bien | Excellent | Comment, quand | Epics |
|---|---|---|---|---|---|---|---|
| **OKR-4 — Adoption** | Nombre de fois où vous rouvrez Domoticz après la bascule | — | ≤ 2 fois en 2 semaines | 0 fois | Domoticz supprimé du NAS 1 mois après la bascule | Constat de la famille à la fin de l'observation | E06, E12 |
| **OKR-5 — Supervision des équipements** | Délai de signalement d'un équipement muet, injoignable, à pile faible ou à lien faible | Contrôles dzVents (Zigbee_health, 1 fois par jour) | 100 % signalés sous 24 h | 100 % signalés sous 1 h | Pile faible annoncée avant 20 % ; lien faible signalé avant la perte | Pannes provoquées en test, puis journal des alertes | E01, E04, E06 |

**Objectif 3 : une maison augmentée par l'IA.**

| OKR | Mesure | Aujourd'hui | Passable | Bien | Excellent | Comment, quand | Epics |
|---|---|---|---|---|---|---|---|
| **OKR-6 — Commandes en langage naturel** | Part des demandes comprises et exécutées sans reformulation | — | ≥ 85 % | ≥ 95 % | ≥ 98 % | Journal des échanges IA, relu chaque mois | E09, E11 |
| **OKR-7 — Suggestions utiles** | Suggestions de règles acceptées par mois | — | ≥ 1 acceptée sur les 3 premiers mois | ≥ 1 par mois | Anticipation (préchauffage, volets) active et jamais annulée à la main sur un mois | Registre des suggestions | E10 |

**Contre-mesures** (pour garder les OKR honnêtes) :
- **Coût mensuel AWS + IA** ≤ 5 € (protège OKR-3, OKR-6) ; relevé sur la facture.
- **Bruit des notifications** ≤ 3 notifications non sollicitées par jour en moyenne (protège OKR-5, OKR-7).
- **Actions IA annulées à la main** ≤ 5 % (garde OKR-6).

Seuils validés par VinZ & Caro le 19/12/2026 ; cible locale d'OKR-3 (Bien) ramenée à 160 ms le 19/12/2026, d'après la mesure de Domoticz (OQ-8).

## Périmètre et non-objectifs
**Dans le périmètre** :
- Les types d'équipements actuels, sans extension : volets, lumières, thermostats, capteurs de température et d'humidité, capteurs d'ouverture.
- Tous les scénarios actuels continuent de vivre ; ils pourront être adaptés, voire modifiés, après analyse de l'usage par l'IA.
- Supervision renforcée des équipements « techniques » et de l'état des capteurs eux-mêmes (disponibilité, pile, qualité de lien), à partir de la carte Zigbee par pièce et de la carte Zigbee technique (maillage) actuelles, et de l'écran des mesures ; plus la supervision de la connexion de la Freebox, de la TV, du Raspberry Pi et de la box Tydom.
- Tableau de bord amélioré et rendu par pièce.
- Puis application, accès distant, pass invité, Linky, IA et Signal, selon la [feuille de route](../../../docs/architecture/architecture.md#10-feuille-de-route).

**Plus tard** : nouveaux types d'équipements (ce qui les fera entrer : un besoin concret après la bascule) ; rôle enfant actif ; iOS.

**Jamais** (confirmé, OQ-6) : produit pour d'autres foyers ou multi-logement ; plateforme domotique généraliste.

**Ce qui change par rapport à Domoticz** :

- **Reste** : équipements Zigbee, box Tydom, Freebox, Linky (Conso API).
- **Change** : deCONZ → Zigbee2MQTT ; scripts Lua → règles déclarées ; groupes virtuels → groupes natifs ; CallMeBot → Signal ; cartes Zigbee (par pièce, technique) → supervision intégrée.
- **Arrive** : application Android/web avec tableau de bord par pièce, IA, pass invité, accès distant sans port ouvert.
- **Ne doit pas changer** : les fonctionnalités utilisées et les règles de pilotage de tous les équipements.

## Invariants
Règles absolues du foyer : « même sans internet, cela doit fonctionner en local » ; « jamais de possibilité d'attaque cyber » ; « une industrialisation du développement / déploiement et surtout gestion d'obsolescence ». Traduites en règles vérifiables (validées le 19/12/2026) :

- **INV-1 — Local d'abord :** Le hub doit exécuter chaque commande locale, chaque règle et chaque scénario sans accès à internet.
- **INV-2 — Aucun port entrant :** Le domicile ne doit exposer aucun port entrant sur internet.
- **INV-3 — Identité obligatoire :** IF une requête arrive au hub ou au cloud sans identité valide, THEN NestorIA doit refuser la requête.
- **INV-4 — IA sous contrôle :** L'agent IA doit agir uniquement par les outils du hub.
- **INV-5 — Confirmation des décisions de l'IA :** IF l'agent IA décide seul d'une action active (suggestion, mode proposé, anticipation), THEN le hub doit attendre la confirmation d'un administrateur ; sans réponse dans le délai fixé, l'action est refusée. Une commande directe d'un administrateur, même formulée en langage naturel, vaut confirmation et s'exécute. L'IA lit états, mesures, alertes et historique sans confirmation (délai : OQ-12).
- **INV-6 — Journal complet :** Le hub doit journaliser chaque commande avec son auteur, son origine et sa nature (humain ou IA).
- **INV-7 — Déploiement industrialisé :** Le hub doit exécuter uniquement des versions construites, testées et signées par la CI.
- **INV-8 — Retour arrière :** IF une nouvelle version échoue à son contrôle de démarrage, THEN le hub doit revenir à la version précédente.
- **INV-9 — Gestion de l'obsolescence :** IF un composant (système, Zigbee2MQTT, firmware, bibliothèque) a une vulnérabilité connue ou n'est plus maintenu, THEN NestorIA doit le signaler aux administrateurs sous 7 jours (source de veille et critère de fin de maintenance : OQ-14).
- **INV-10 — Invité présent :** WHILE un pass invité déclaré « reste à la maison » est actif, le hub doit refuser le passage en mode Absent.
- **INV-11 — Règles critiques déterministes :** Le hub doit exécuter les règles et scénarios sans dépendre d'une décision de l'agent IA.

## Noms partagés et interfaces
Les notions que plusieurs epics manipulent. Le **hub** détient l'état de référence ; le cloud en garde une copie et l'historique.

| Nom | Ce que c'est | États principaux | Détenu par |
|---|---|---|---|
| **Équipement** | Objet de domotique : lumière, prise, volet, thermostat, capteur (température et humidité, ouverture) | Disponible, injoignable, muet, pile faible, lien faible | Hub |
| **Mesure technique** | Mesure d'un système, pas d'un objet domotique : température, CPU, mémoire du Raspberry Pi ; connexion de la Freebox, de la TV, de la box Tydom, du NAS | Normale, dégradée, injoignable | Hub |
| **Statut** | Information calculée par le hub : présence, mode, phase, nombre d'équipements connectés (dispositifs dans Domoticz par limitation de l'outil, pas ici) | — | Hub |
| **Mesure de pièce** | Température et humidité d'une pièce, déduites de deux mesures Zigbee distinctes d'un même capteur, regroupées par le hub | — | Hub |
| **Capacité** | Ce qu'un équipement sait faire ou mesurer : marche/arrêt, niveau, position, consigne, température, humidité, ouverture | — | Hub |
| **Pièce** | Lieu qui regroupe des équipements ; base du tableau de bord et de la carte | — | Hub |
| **Groupe** | Ensemble d'équipements ou de groupes piloté d'un coup (« volets du salon ») | — | Hub |
| **Présence** | La maison est-elle occupée (téléphones, invités) | Présents, Absents | Hub |
| **Mode du domicile** | Contexte choisi par un administrateur | Normal, Vacances | Hub |
| **Été** | Réglage de forte chaleur, choisi par un administrateur et cumulable avec le mode | Actif, inactif | Hub |
| **Phase de la journée** | Étape du cycle quotidien | Petit matin, Réveil, Journée, Soirée, Nuit | Hub |
| **Scénario** | Actions d'une phase selon présence, mode et saison | Actif, inactif | Hub (fichiers versionnés) |
| **Règle** | Automatisme déclenché par un événement (ouverture, départ, heure) | Active, suspendue, proposée par l'IA | Hub |
| **Paramètre** | Valeur réglable d'un scénario ou d'une règle (niveau de volet, consigne, horaire) | — | Hub |
| **Alerte** | Signalement d'un problème (ouverture oubliée, panne, obsolescence) | Ouverte, acquittée, résolue | Hub, relayée par le cloud |
| **Commande** | Demande d'action, avec auteur, origine, nature (humain, IA, règle) | Demandée, à confirmer, exécutée, refusée | Hub (journal) |
| **Utilisateur** | Personne et son rôle | Administrateur, invité, enfant (inactif) | Cloud (Cognito) |
| **Pass invité** | Accès temporaire par QR code | Attendu, actif, terminé, retiré | Hub |
| **Suggestion** | Règle proposée par l'IA | Proposée, acceptée, refusée | Cloud, puis hub une fois acceptée |


**Interfaces externes** :

| Système | Ce qui transite | Qui gère l'autre côté |
|---|---|---|
| Zigbee2MQTT (+ ConBee III) | États, commandes, disponibilité, piles, carte du réseau | Projet Zigbee2MQTT (logiciel libre) |
| Box Tydom (Delta Dore) | Volets, thermostats, consignes | Delta Dore (protocole non officiel) |
| Freebox OS | Appareils connectés (présence), état de la connexion internet, joignabilité de la TV | Free |
| Conso API (Enedis) | Consommation et production à J-1, 3 appels par jour | Conso API, Enedis |
| API Anthropic | Requêtes de l'agent IA | Anthropic |
| Signal (signal-cli) | Messages entrants et sortants | Projet signal-cli (non officiel) |
| calendrier.api.gouv.fr | Jours fériés | État |
| Service météo | Prévisions et alertes de canicule, lues par l'IA pour proposer le mode Été | OpenWeatherMap (OQ-17) |
| Google Calendar (« Famille ») | Événements (vacances, absences) lus par l'IA pour proposer un mode | Google (OQ-5) |
| AWS (IoT Core, Cognito, S3) | État, commandes distantes, identités, historique | AWS |

## Parcours
Tirés des scripts dzVents (lecture validée par VinZ & Caro le 19/12/2026) et de [docs/ARCHITECTURE.md](https://github.com/vzwingma/domotique/blob/master/docs/ARCHITECTURE.md#3-orchestration-des-scènes--cycle-journalier) du dépôt domotique, **à valider**. Trois états pilotent tout : la **présence** (Présents / Absents, d'après les téléphones sur la Freebox) et le **mode du domicile** (Normal / Vacances) et le réglage **Été** (actif / inactif), choisis par un administrateur. Les niveaux de volets et consignes sont des paramètres par combinaison (ex. consigne matin « présent » ou « absent »).

```mermaid
flowchart LR
  P0["Préparation chauffage<br/>7h00 / 8h00"] --> P1["Réveil<br/>7h45 / 9h50"] --> P2["Journée<br/>8h05 / 10h00<br/>(Été, Vacances : 10h00)"] --> P3["Soirée<br/>coucher du soleil + 45 min"] --> P4["Nuit<br/>1h00 / 3h00"]
```
_Horaires actuels : semaine / week-end et jours fériés._ Décisions du 22/12/2026 pour NestorIA : Nuit à 23h00 / 23h59, qui règle le chauffage et éteint les lumières (précisé le 23/12/2026) ; lumières éteintes de nouveau à 1h, puis vérifiées à 3h ; la phase « Préparation chauffage » s'appelle « Petit matin » ; Réveil à 7h45 / 10h00 ; le volet de la chambre de l'enfant suit les mêmes règles que les autres ([epic E03](../tickets/epic-scenarios-mode-presence/epic-scenarios-mode-presence.md#notes)).

**Ce qui doit évoluer** (mots de VinZ & Caro) : les horaires actuels sont liés aux limites de Domoticz ; « après le lever du soleil » n'est « pas toujours très adapté suivant si on est en été ou en hiver ». La préparation chauffage doit s'adapter : « en été c'est surtout pour être prêt pour le chauffe-eau de la douche (donc pas forcément besoin de toucher au thermostat) ; alors qu'en hiver c'est important de chauffer l'appartement pour le matin ». La « Nuit 2 » était une seconde passe : la fonctionnalité à garder est « être sûr que tout est éteint à partir de 1h ».

**UJ-1 — Journée ordinaire, présents, mode Normal** (E03) :
1. Petit matin : consigne « matin ».
2. Réveil : volets des chambres entrouverts (niveau réveil, sans refermer un volet plus ouvert).
3. Journée : volets du salon et des chambres ouverts au niveau matin ; consigne journée.
4. 30 min après le lever du soleil : toutes les lumières s'éteignent.
5. Soirée : volets fermés au plus au niveau soir, un par un, sans jamais en rouvrir un ; lampes du salon (TV) allumées.
6. Nuit : consigne nuit, toutes les lumières éteintes ; à partir de 1h, tout est garanti éteint.
Les jours fériés suivent les horaires du week-end (calculés par le hub).

**UJ-2 — Départ et retour** (E01, E03) :
1. Le dernier téléphone quitte le Wi-Fi : la maison passe en Absents.
2. Toutes les lumières s'éteignent ; la phase en cours est rejouée avec les paramètres « absent » (consigne, volets) ; notification.
3. Un téléphone revient : retour en Présents, la phase en cours est rejouée ; si c'est la soirée, les lampes du salon s'allument.

```mermaid
stateDiagram-v2
  [*] --> Présents
  Présents --> Absents: dernier téléphone parti, aucun invité présent actif
  Absents --> Présents: un téléphone ou un invité revient
  note right of Absents: chaque changement rejoue la phase en cours
```

**UJ-3 — Vacances et été** (E03, E06) :
1. Un administrateur passe en mode Vacances ou active l'Été ; notification. Plus tard, l'IA peut le proposer d'après le calendrier (Vacances) ou la météo (Été, en cas de canicule), avec confirmation : « Vacances scolaires » au calendrier ne veut pas dire vacances à la maison (une semaine peut rester normale, travail compris).
2. Vacances, absents : volets du salon et des chambres ouverts à 10h (10h20 les jours de repos) au niveau vacances. Présents : comme en mode Normal.
3. Été : ouverture limitée (chaleur) ; fermeture du soir au niveau été.
4. Vacances et Été se cumulent (décision du 22/12/2026, qui remplace « Vacances prime sur Été »). Retour en Normal ou fin de l'Été : la phase en cours est rejouée, consigne journée.

**UJ-4 — Ouverture oubliée** (E03, E06, E11) : la porte, un balcon ou la fenêtre de la chambre de l'enfant reste ouvert plus de 30 s : alerte, puis rappels de plus en plus espacés jusqu'à la fermeture.

**UJ-5 — Panne d'un équipement** (E01, E04, E06) : un capteur devient muet, injoignable, à pile faible ou à lien faible ; ou la Freebox perd internet, la TV, le Raspberry Pi ou la box Tydom ne répond plus : alerte, et l'équipement apparaît sur la carte par pièce et la carte technique.

**UJ-6 — Redémarrage** (E01, E03) : après une coupure, le hub retrouve la phase en cours et l'état présence / mode, sans rejouer d'action inutile.

**UJ-7 — Commande à distance en langage naturel** (E05, E09, E11) : depuis l'application ou Signal, « ferme tous les volets sauf la chambre » : l'IA traduit, le hub exécute sans autre confirmation (la commande directe de l'administrateur en tient lieu), la réponse confirme. Une question (« quelle température au salon ? ») est lue de même. Seule une décision prise par l'IA elle-même demande confirmation (UJ-9).

**UJ-8 — Invité** (E07) : un administrateur crée un invité depuis le web ou la tablette ; l'invité scanne le QR code et pilote la maison dans une page web ; s'il reste à la maison, elle ne passe pas en Absents tant que son accès dure.

**UJ-9 — Suggestion de l'IA** (E10) : « vous fermez les volets vers 21 h chaque soir : je l'automatise ? » ; l'administrateur accepte, la règle entre dans le hub.

## Matrice des capacités
| ID | Capacité | Epics | OKR |
|---|---|---|---|
| CAP-1 | **Modèle d'équipement et groupes** : un seul modèle pour tous les équipements, pièces et groupes natifs | E01, E02, E04 | OKR-1, OKR-3 |
| CAP-2 | **Intégrations locales** : Zigbee2MQTT, Tydom, Freebox | E01, E02, E04 | OKR-1 |
| CAP-3 | **Présence et mode** : présence par téléphones et invités, mode du domicile, rejeu de la phase | E01, E03, E07 | OKR-1, OKR-2 |
| CAP-4 | **Scénarios et règles** : phases de la journée, saisons, alertes d'ouverture, garantie « tout éteint » la nuit | E03, E10 | OKR-1, OKR-2, OKR-7 |
| CAP-5 | **Supervision** : capteurs (disponibilité, pile, lien), équipements techniques, cartes par pièce et technique | E01, E04, E06, E12 | OKR-5 |
| CAP-6 | **Accès distant et identités** : sans port ouvert, comptes, rôles, pass invité | E05, E07 | OKR-3 |
| CAP-7 | **Application** : tableau de bord par pièce, commandes, réglages, notifications | E06 | OKR-3, OKR-4 |
| CAP-8 | **Historique et énergie** : mesures dans le temps, graphes d'historique consultables comme dans Domoticz (équipements, mesures techniques, Linky) | E05, E06, E08 | OKR-1, OKR-7 |
| CAP-9 | **Assistant IA** : langage naturel, questions, suggestions, anticipation | E09, E10 | OKR-6, OKR-7 |
| CAP-10 | **Messagerie Signal** : notifications, commandes, conversation | E11 | OKR-6 |
| CAP-11 | **Exploitation** : CI signée, retour arrière, sauvegardes, suivi de l'obsolescence | E01, E12 | OKR-2 |

## Carte des epics
Découpage validé par VinZ & Caro le 19/12/2026. **Premier epic : E01, le socle du hub**, car tous les autres en dépendent ; il mesure aussi la mémoire du Raspberry Pi 3. **Epic le moins sûr : E10, suggestions et anticipation** : à garder fin jusqu'à son lancement, et à démarrer par une expérience courte.

| Epic | Ce qu'on peut voir marcher à la fin | Dépend de (proposition) |
|---|---|---|
| E01 : Socle du hub | Le hub pilote en local quelques équipements simulés et la Freebox, avec le modèle d'équipement unifié et des groupes natifs | — |
| E02 : Tydom natif | Volets et thermostats pilotés par le hub, sans le bridge Node.js | E01 |
| E03 : Scénarios, mode et présence | Les phases de la journée, le mode du domicile et la présence reproduisent les scripts dzVents, avec tests | E01 (E02, E04 pour les équipements réels) |
| E04 : Bascule Zigbee2MQTT | Tous les équipements Zigbee réappairés et pilotés par le hub (jour J) | E01 |
| E05 : Accès distant sécurisé | Commande depuis l'extérieur via AWS, sans port ouvert, avec comptes et journal ; émission des jetons d'identité par le hub et autorité de certification privée ([ADR-0005](../../../docs/architecture/adr/0005-jetons-identite-emis-par-le-hub.md)) | E01 |
| E06 : Application v1 | Tableau de bord, commandes, scénarios, notifications push et graphes d'historique des mesures sur Android et web | E01, E05 |
| E07 : Pass invité | Un invité pilote la maison depuis une page web ouverte par un QR code ; le pass est émis par le hub, accès par le cloud | E05, E06 |
| E08 : Énergie Linky | Historique de consommation et production consultable dans l'application | E05 |
| E09 : Assistant IA | Questions et commandes directes en langage naturel exécutées par le hub ; toute décision prise par l'IA seule attend la confirmation d'un administrateur | E05, E06 |
| E10 : Suggestions et anticipation | L'IA propose des règles à partir des habitudes, et le mode Été en cas de canicule annoncée ; l'humain valide | E03, E09 |
| E11 : Signal | Notifications, commandes et conversation IA par Signal | E09 |
| E12 : Exploitation et arrêt de Domoticz | Déploiement signé, sauvegardes, supervision ; Domoticz arrêté | E01 à E04 (sauvegardes et signature dès E01) |

**À reprendre dans les epics** (détail déjà dans §Périmètre et §Parcours) :
- E04 / E06 : supervision des équipements techniques et du statut des capteurs, écran des mesures, tableau de bord par pièce.
- E03 : horaires et actions saisonniers ; garantie « tout éteint » dès 1h ; scénarios amenés à évoluer après analyse de l'usage par l'IA.
- E10 : mode Vacances / Été proposé par l'IA d'après le calendrier, toujours confirmé (« Vacances scolaires » ≠ vacances à la maison).

## Décisions reportées et risques
| Id | Question | Qui tranche | Pour quand |
|---|---|---|---|
| OQ-1 | **Numéro Signal** : numéro dédié au compte maison | VinZ & Caro | Avant E11 |
| OQ-2 | **Paramètres des scénarios** : les valeurs relevées dans Domoticz le 19/12/2026 ([inventaire-parite.md](inventaire-parite.md#paramètres-actuels-des-scénarios)) ne sont que des **exemples** ; une passe dédiée doit définir les variables nécessaires à NestorIA et leurs valeurs applicables, cas par cas (y compris les variantes absentes de Domoticz) | VinZ & Caro, E03 | Avant E03 |
| OQ-3 | **Autres usages de l'API Freebox** (au-delà de la présence, de la connexion et de la TV joignable) : **laissé ouvert à dessein** (19/12/2026), à reprendre après E06 | E12 ou après la bascule | Après E06 |
| OQ-4 | **Règle de saisonnalité** : **tranché le 19/12/2026** : volets et lumières se calent sur le lever et le coucher du soleil calculés en local, avec un **décalage propre à l'été et à l'hiver** (la luminosité varie au-delà de l'heure officielle) ; **les décalages partent de 0 et s'ajustent à l'usage** (précisé le 22/12/2026 : 0 min en hiver, 45 min en été, avec un passage progressif) ; préparation chauffage : chauffe-eau seul en mode Été, chauffage et chauffe-eau en mode Normal ; le mode Été reste choisi par un administrateur ou proposé par l'IA sur canicule, sans bascule automatique par date | VinZ & Caro | Fait |
| OQ-5 | **Calendrier familial** : **tranché le 19/12/2026** : Google Calendar, calendrier « Famille » ; l'IA le lit et propose le mode Vacances, qu'un administrateur confirme | VinZ & Caro | Fait |
| OQ-6 | **Non-objectifs définitifs** : **confirmé le 19/12/2026** : jamais multi-logement ni plateforme généraliste | VinZ & Caro | Fait |
| OQ-7 | **Inventaire de parité** : **validé le 19/12/2026** (voir [inventaire-parite.md](inventaire-parite.md)) ; historique des 56 métriques conservé, avec graphes d'historique comme dans Domoticz (E05 pour le stockage, E06 pour l'affichage) | VinZ & Caro | Fait |
| OQ-8 | **Référence de latence** : **clos le 19/12/2026** : Domoticz, lampe Zigbee, 20 essais, 0 échec : médiane 110 ms, 95e centile 161 ms (borne basse, jusqu'à l'état rapporté par Domoticz) ; tolérance d'« à l'heure » d'OKR-2 fixée à ±30 s ; la latence à distance sera mesurée à la recette d'E05 | VinZ | Fait |
| OQ-9 | **Retour arrière de la bascule Zigbee** : **tranché le 19/12/2026** : un retour est acceptable si la bascule échoue (réappairage sous deCONZ) ; dans ce cas le hub pilote les équipements par l'API REST de deCONZ, sans repasser par Domoticz ; deCONZ, sa configuration et sa base sont conservés jusqu'à l'arrêt de Domoticz (1 mois après la bascule) ; « rouvrir Domoticz » (OKR-4) = l'ouvrir pour commander ou consulter quoi que ce soit. À reporter dans ADR-0002 | VinZ & Caro | Fait |
| OQ-10 | **Identité hors ligne** : **tranché le 19/12/2026** : le hub émet et vérifie lui-même des jetons, chaque téléphone étant appairé une fois (QR code en local possible) ; la révocation passe par le cloud quand il est joignable. ADR rédigé : [ADR-0005](../../../docs/architecture/adr/0005-jetons-identite-emis-par-le-hub.md) (le format exact du jeton reste à confirmer) | ARCos, ADR-0005 | Fait |
| OQ-11 | **Présence fiable** : **tranché le 19/12/2026** : présence = connexions Wi-Fi vues par la Freebox ; passage en Absents quasi immédiat, sur le statut de connexion Freebox (30 s) ; si la Freebox est injoignable, le hub garde l'état courant ; pas de bouton manuel, car l'enfant n'est jamais seul (invité présent, INV-10) ; à l'expiration d'un pass invité, le hub réévalue la présence et passe en Absents s'il ne reste aucun téléphone, avec notification | E03 | Avant E03 |
| OQ-12 | **Actions IA** : **tranché le 19/12/2026** : une commande directe d'un administrateur vaut confirmation ; la confirmation ne vaut que pour ce que l'IA décide seule ; les lectures se font sans confirmation ; délais avant refus : 15 min pour une action en temps réel, 24 h pour une suggestion de règle ou de mode (puis elle expire sans effet) | VinZ & Caro, avec E09 | Fait |
| OQ-13 | **Arbitrage des commandes** : **tranché le 19/12/2026** : une commande manuelle ou IA tient jusqu'à la phase planifiée suivante ; Vacances et Été se cumulent (22/12/2026, remplace « Vacances prime sur Été ») | E03 | Avant E03 |
| OQ-17 | **Météo** : **tranché le 19/12/2026** : OpenWeatherMap ; l'IA propose le mode Été quand la température maximale prévue atteint 30 °C ou plus trois jours de suite, et le retour en Normal de la même façon ; hors ligne, pas de proposition | VinZ & Caro, avec E10 | Fait |
| OQ-14 | **Obsolescence (INV-9)** : **tranché le 19/12/2026** : Renovate et un contrôle de vulnérabilités en CI pour le code du hub ; mises à jour de sécurité automatiques de l'OS ; suivi des versions de Zigbee2MQTT et de signal-cli ; un composant est « non maintenu » s'il est archivé, sans version depuis 12 mois ou en fin de vie sur endoflife.date | E12 | Fait |
| OQ-15 | **Temps et alertes hors ligne** : **tranché le 19/12/2026** : le hub s'appuie sur l'horloge Linux synchronisée (pas de module RTC) ; si l'horloge n'est pas synchronisée au démarrage, il ne rejoue aucune phase et alerte ; horaires en heure locale, testés aux deux changements d'heure ; jours fériés : fériés fixes calculés en local, fériés mobiles calculés aussi en local depuis le 22/12/2026, et consultables ; sans internet, courriel d'AWS et rattrapage à la reconnexion (révisé le 25/12/2026, E06 AD-48 ; Signal jamais seul) ; rappels d'ouverture : 3 rappels espacés (30 s, 5 min, 30 min), puis arrêt, avec bouton « laisser ouvert » | E01, E03, E06 | Avant E03 |
| OQ-16 | **Vie privée et budget** : **tranché le 19/12/2026** : seuls l'état des équipements et les alertes partent vers AWS ; le texte des alertes passe aussi par Google pour les notifications (25/12/2026, E06 AD-45) ; l'IA ne reçoit que ce qu'une requête demande ; jamais de noms, de numéros de téléphone, d'adresses MAC, de mots de passe ni de jetons (les identifiants techniques, sujet Cognito et identifiant d'appareil, sans nom ni adresse MAC, peuvent être synchronisés pour la révocation) ; budget ≤ 5 €/mois avec plafond d'appels IA par jour, **hypothèse provisoire de 100 appels/jour**, à réévaluer sur le coût réel ; au plafond, l'IA se coupe et le hub continue | VinZ & Caro, ARCos | Hypothèse à revoir après E09 |

**Risques pour l'ensemble** :

| Risque | Parade |
|---|---|
| Bascule Zigbee en une fois sans seconde clé : tout le risque le jour J | Préparation vérifiée avant (ADR-0002) : compatibilité, fiches d'appairage, hub testé |
| Raspberry Pi 3, 1 Go de RAM, pour le hub, Mosquitto et Zigbee2MQTT | Mesure dès E01 ; repli : Raspberry plus récent |
| Protocoles non officiels (Tydom, signal-cli) cassés par une mise à jour du fournisseur | Suivi de l'obsolescence (INV-9) ; Signal jamais seul canal d'alerte |
| Hub unique (Raspberry Pi 3) en panne : carte SD, restauration, pilotage de repli | Sauvegarde de configuration et signature dès E01 ; interrupteurs physiques conservés ; repli sur Raspberry plus récent |
| Régression invisible de comportement par rapport à Domoticz | Les règles actuelles deviennent des tests (OKR-1) ; 2 semaines d'observation avant l'arrêt de Domoticz |
