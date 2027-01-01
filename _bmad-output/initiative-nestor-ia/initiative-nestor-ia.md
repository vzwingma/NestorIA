---
type: initiative
title: "NestorIA remplace Domoticz sans regret"
okrs: [OKR-1, OKR-2, OKR-3, OKR-4, OKR-5, OKR-6, OKR-7]
sources:
  - _bmad-output/initiative-nestor-ia/prd-nestor-ia/prd-nestor-ia.md
  - docs/architecture/architecture.md
companions:
  - _bmad-output/initiative-nestor-ia/prd-nestor-ia/prd-nestor-ia.md
risk: high
---

# NestorIA remplace Domoticz sans regret

## Description

NestorIA remplace Domoticz et ses 5 briques par un hub local en Go, un plan de contrôle AWS, une application Android et web, une IA (Claude) et Signal. Contrat repris du [PRD](prd-nestor-ia/prd-nestor-ia.md) (final, 19/12/2026) et de l'[architecture](../../docs/architecture/architecture.md).

## Outcome

La famille bascule de Domoticz vers NestorIA sans regret : mêmes équipements et mêmes règles, une ergonomie réduite au nécessaire, augmentée par l'IA (OKR-1 à OKR-7).

## OKRs

Seuils validés par VinZ & Caro le 19/12/2026 ; détail des mesures dans le [PRD, section OKR](prd-nestor-ia/prd-nestor-ia.md#okr).

| ID | Measure | Baseline | Passable | Good | Excellent | How Measured | Owning Children |
| --- | --- | --- | --- | --- | --- | --- | --- |
| OKR-1 | Part des équipements, groupes et règles Domoticz reproduits et testés dans le hub | 0 % | 100 % des équipements et règles des 9 familles | Passable + aucune régression en 2 semaines d'observation | Bien + scénarios simplifiés par l'IA | Inventaire coché, relu à la bascule Zigbee puis à l'arrêt de Domoticz | E01, E02, E03, E04 |
| OKR-2 | Déclenchements de règles exécutés à l'heure (tolérance ±30 s), sans erreur | Inconnu | ≥ 99 % | ≥ 99,5 % | ≥ 99,9 % | Journal du hub, bilan hebdomadaire | E03, E12 |
| OKR-3 | Délai appui → action (p95), local / distant | Local, Domoticz : médiane 110 ms, p95 161 ms (lampe Zigbee, 20 essais, 19/12/2026) ; distant : non mesuré | < 500 ms / < 2 s | ≤ 160 ms / < 1 s | < 150 ms / < 500 ms | Horodatage commande → accusé, relevé mensuel | E01, E05, E06 |
| OKR-4 | Réouvertures de Domoticz après la bascule | — | ≤ 2 en 2 semaines | 0 | Domoticz supprimé 1 mois après | Constat de la famille | E06, E12 |
| OKR-5 | Délai de signalement d'un équipement muet, injoignable, à pile ou lien faible | Contrôle dzVents quotidien | 100 % sous 24 h | 100 % sous 1 h | Pile annoncée avant 20 %, lien faible avant la perte | Pannes provoquées en test, journal des alertes | E01, E04, E06 |
| OKR-6 | Demandes en langage naturel exécutées sans reformulation | — | ≥ 85 % | ≥ 95 % | ≥ 98 % | Journal IA, relu chaque mois | E09, E11 |
| OKR-7 | Suggestions de règles acceptées | — | ≥ 1 sur 3 mois | ≥ 1 par mois | Anticipation jamais annulée sur un mois | Registre des suggestions | E10 |

Contre-mesures : coût AWS + IA ≤ 5 €/mois ; ≤ 3 notifications non sollicitées par jour ; ≤ 5 % d'actions IA annulées à la main.

## Capabilities

| ID | Capability / Workstream | Owning Children | OKRs Moved |
| --- | --- | --- | --- |
| CAP-1 | Modèle d'équipement et groupes : un seul modèle pour tous les équipements, pièces et groupes natifs | E01, E02, E04 | OKR-1, OKR-3 |
| CAP-2 | Intégrations locales : Zigbee2MQTT, Tydom, Freebox | E01, E02, E04 | OKR-1 |
| CAP-3 | Présence et mode : téléphones et invités, mode du domicile, rejeu de la phase | E01, E03, E07 | OKR-1, OKR-2 |
| CAP-4 | Scénarios et règles : phases, saisons, alertes d'ouverture, « tout éteint » la nuit | E03, E10 | OKR-1, OKR-2, OKR-7 |
| CAP-5 | Supervision : capteurs (disponibilité, pile, lien), équipements techniques, cartes | E01, E04, E06, E12 | OKR-5 |
| CAP-6 | Accès distant et identités : sans port ouvert, comptes, rôles, pass invité | E05, E07 | OKR-3 |
| CAP-7 | Application : tableau de bord par pièce, commandes, réglages, notifications | E06 | OKR-3, OKR-4 |
| CAP-8 | Historique et énergie : mesures dans le temps, graphes d'historique comme dans Domoticz (équipements, mesures techniques, Linky) | E05, E06, E08 | OKR-1, OKR-7 |
| CAP-9 | Assistant IA : langage naturel, questions, suggestions, anticipation | E09, E10 | OKR-6, OKR-7 |
| CAP-10 | Messagerie Signal : notifications, commandes, conversation | E11 | OKR-6 |
| CAP-11 | Exploitation : CI signée, retour arrière, sauvegardes, suivi de l'obsolescence | E01, E12 | OKR-2 |

## Invariants

- **INV-1 — Local d'abord :** Le hub shall exécuter chaque commande locale, chaque règle et chaque scénario sans accès à internet.
- **INV-2 — Aucun port entrant :** Le domicile shall n'exposer aucun port entrant sur internet.
- **INV-3 — Identité obligatoire :** IF une requête arrive au hub ou au cloud sans identité valide, THEN NestorIA shall refuser la requête.
- **INV-4 — IA sous contrôle :** L'agent IA shall agir uniquement par les outils du hub.
- **INV-5 — Confirmation des décisions de l'IA :** IF l'agent IA décide seul d'une action active (suggestion, mode proposé, anticipation), THEN le hub shall attendre la confirmation d'un administrateur, et refuser l'action sans réponse dans le délai fixé. Une commande directe d'un administrateur vaut confirmation ; les lectures n'en demandent pas.
- **INV-6 — Journal complet :** Le hub shall journaliser chaque commande avec son auteur, son origine et sa nature (humain ou IA).
- **INV-7 — Déploiement industrialisé :** Le hub shall exécuter uniquement des versions construites, testées et signées par la CI.
- **INV-8 — Retour arrière :** IF une nouvelle version échoue à son contrôle de démarrage, THEN le hub shall revenir à la version précédente.
- **INV-9 — Gestion de l'obsolescence :** IF un composant a une vulnérabilité connue ou n'est plus maintenu, THEN NestorIA shall le signaler aux administrateurs sous 7 jours.
- **INV-10 — Invité présent :** WHILE un pass invité déclaré « reste à la maison » est actif, le hub shall refuser le passage en mode Absent.
- **INV-11 — Règles critiques déterministes :** Le hub shall exécuter les règles et scénarios sans dépendre d'une décision de l'agent IA.

## Done when

- L'inventaire Domoticz est coché à 100 % et les 2 semaines d'observation passent sans régression (OKR-1, Bien).
- Les relevés de fiabilité et de latence atteignent au moins le seuil Passable (OKR-2, OKR-3).
- Domoticz est arrêté et n'a pas été rouvert pendant l'observation (OKR-4).
- Une panne provoquée sur chaque type d'équipement est signalée dans le délai Passable (OKR-5).
- Aucun port entrant n'est ouvert sur la Freebox (INV-2), vérifié par un scan externe.

## Boundaries

- Non-goal : nouveaux types d'équipements, rôle enfant actif, iOS (plus tard).
- Non-goal : produit pour d'autres foyers, multi-logement, plateforme domotique généraliste (confirmé le 19/12/2026, OQ-6).

## References

- prd — _bmad-output/initiative-nestor-ia/prd-nestor-ia/prd-nestor-ia.md, sections Carte des epics, Matrice des capacités
- architecture — docs/architecture/architecture.md, sections 4 et 10
- adr — docs/architecture/adr/README.md
- prd — _bmad-output/initiative-nestor-ia/prd-nestor-ia/inventaire-parite.md (liste à cocher d'OKR-1)

## Notes

- Decision: 2026-12-19 — les 12 epics et leurs dépendances sont repris tels quels de la carte des epics du PRD (colonne « Dépend de », revue du 19/12/2026).
- Decision: 2026-12-19 (revue du PRD) — OQ-4, 5, 6, 7, 9, 10, 11, 13, 14, 15, 16, 17 tranchées ; voir le PRD, section Décisions reportées et risques. Trois catégories : équipements, mesures techniques, statuts.
- Decision: 2026-12-19 (VinZ & Caro) — OQ-8 clos : Domoticz en local, médiane 110 ms, p95 161 ms ; tolérance « à l'heure » d'OKR-2 : ±30 s ; latence à distance mesurée à la recette d'E05.
- Decision: 2026-12-19 (VinZ & Caro) — cible locale d'OKR-3 (Bien) : au plus 160 ms au 95e centile, jamais plus lent que Domoticz.
- Decision: 2026-12-19 (VinZ & Caro) — besoin ajouté pour après la bascule : appairer et ajouter un nouvel équipement Zigbee sans deCONZ (auto-découverte Zigbee2MQTT et/ou écran d'administration). Rattaché à E04 (bascule Zigbee2MQTT) ; l'écran éventuel dépend de l'application (E06). Pas de nouveaux types d'équipements (non-goal inchangé) : seulement de nouveaux équipements des types gérés. D'ici là, l'inventaire reste repris de Domoticz et deCONZ.
- Open question: appairage d'un nouvel équipement (E04) : auto-découverte, écran d'administration, ou les deux ? Comment concilier un ajout depuis le hub avec `config/*.yaml`, source de vérité versionnée et copiée dans l'image (proposer une PR de config, ou un état local au hub) ? À trancher à l'inception d'E04, avec Winston.
- Decision: 2026-12-21 (VinZ & Caro) — besoin ajouté vers la fin du backlog : changer l'emplacement du journal du hub (base de données ou cloud), pour éviter de trop nombreuses écritures sur la carte SD du Raspberry Pi. Rattaché à E12 (exploitation). D'ici là, le journal reste le fichier `journal.jsonl` du hub.
- Decision: 2026-12-22 (VinZ & Caro) — besoin ajouté au backlog : changer le niveau de log du hub (INFO, DEBUG) à chaud, sans redémarrage. Rattaché à E12 (exploitation).
- Decision: 2026-12-23 (VinZ & Caro) — logs du hub lisibles : format et contenu dans la story 8 d'E01 ; le niveau à chaud reste à E12. Pistes pour E12 : collecter les logs sur le NAS (le Portainer du NAS les affiche sans les conserver ; mémoire libre du NAS à mesurer ; le hub doit fonctionner NAS éteint) et donner aux logs AWS les mêmes niveaux et rubriques.
- Decision: 2026-12-22 (VinZ & Caro) — besoin ajouté : deux synoptiques. « Maison » : équipements Zigbee et Tydom, TV comprise. « Technique » : composants de NestorIA, NAS et Freebox. Affichage rattaché à E06. Supervision technique de Mosquitto rattachée à E04, des services AWS à E05, de l'agent IA à E09 ; chaque epic livre la mesure et l'alerte de ses composants (E01 AD-42).
- Decision: 2026-12-23 (VinZ & Caro) — besoin ajouté au backlog : piloter le chauffe-eau plus tard, par exemple seul le matin en Été (OQ-4). Hors d'E02 : la box Tydom n'en expose aucun.
- Decision: 2026-12-23 (VinZ & Caro) — besoin ajouté au backlog : régler, en plus de l'intensité, la chaleur du blanc (Lumière Salon, Cuisine, Chambre Nous) ou la couleur (Lumière TV G.), selon ce que chaque lumière permet. Touche le hub (capacités des lumières, deCONZ puis Zigbee2MQTT) et l'application (E06).
- Decision: 2026-12-25 (VinZ & Caro) — besoin ajouté au backlog : une représentation plus visuelle de la configuration du hub que les fichiers YAML affichés aujourd'hui par l'écran « Configuration du hub ». Rattaché à E06 : story 13, écrans validés le 31/12/2026.
- Decision: 2026-12-31 (VinZ & Caro) — besoin ajouté au backlog : une alerte si la consommation d'électricité d'une journée sort de l'ordinaire. Rattaché à E08, story 3, après la consultation.
- Open question: couleur des lumières : avant ou après la bascule vers Zigbee2MQTT (E04) ? Dans une story d'E06 ou à part ?
- Open question: chauffe-eau : quel modèle, quel moyen de le commander, et quel epic ? À trancher avec VinZ & Caro.
- Open question: emplacement du journal (E12) : base de données (sur quelle machine, une base sur le Pi écrivant toujours sur la carte SD) ou cloud ? À concilier avec INV-1 (commandes sans internet), INV-6 (journal complet), AD-14 (aucune commande si le journal est indisponible) et OQ-16 (seuls l'état et les alertes partent vers AWS). À trancher à l'inception d'E12, avec Winston. Piste de VinZ & Caro (22/12/2026) : centraliser les logs sur le NAS plutôt que dans le cloud. Contrainte : une commande ne doit pas dépendre du NAS (INV-1, AD-14), donc une copie par lots plutôt qu'une écriture directe.
- Open question: OQ-2 (paramètres des scénarios, avant E03), OQ-1 (numéro Signal, avant E11), OQ-3 (laissé ouvert).
- Decision: 2026-12-19 (VinZ & Caro) — règle de développement pour tous les epics : l'API est documentée en OpenAPI ; chaque route a sa requête Bruno (`.bru`) écrite pendant le développement, ses tests d'intégration d'API et des parcours Playwright (API, puis interface dès E06).
- Decision: 2027-01-01 (VinZ & Caro) — « on reste sur deCONZ pour l'instant » : bascule Zigbee2MQTT suspendue (ADR-0031), lots 2 et 3 compris. Le lot 1 reste dans le hub. La story 2 est à revoir.
