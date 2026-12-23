---
type: epic
title: "Le hub pilote les volets et le chauffage par la box Tydom"
parent: initiative-nestor-ia
covers: [E02, CAP-1, CAP-2]
okrs: [OKR-1]
invariants: [INV-1, INV-2, INV-3, INV-6, INV-7]
sources:
  - _bmad-output/initiative-nestor-ia/initiative-nestor-ia.md
  - _bmad-output/initiative-nestor-ia/prd-nestor-ia/prd-nestor-ia.md
  - _bmad-output/initiative-nestor-ia/prd-nestor-ia/inventaire-parite.md
  - docs/architecture/architecture.md
  - docs/hub/modele-donnees.md
companions: [arch-epic-tydom-natif/arch-epic-tydom-natif.md]
after: [epic-socle-du-hub]
refined: true
risk: high
---

# Le hub pilote les volets et le chauffage par la box Tydom

## Description

Le hub parle directement à la box Tydom de Delta Dore, sur le réseau de la maison et sans internet : il commande les 4 volets, leurs groupes et le thermostat, et suit leur état. Il reprend ce que font aujourd'hui le bridge Node.js et les scripts `Tydom_*` et `Groupes_Volets` de Domoticz. Découpage et conception validés par VinZ & Caro le 22/12/2026, isolation du chiffrement (E02-REQ-26) comprise.

## Outcome

Les administrateurs pilotent les volets et le chauffage depuis le hub, sans le bridge Node.js, avec 100 % des équipements et groupes Tydom de Domoticz reproduits et testés (OKR-1, Passable).

## OKRs

| ID | Measure | Baseline | Passable | Good | Excellent | How Measured | Owning Stories |
| --- | --- | --- | --- | --- | --- | --- | --- |
| OKR-1 | Part des équipements, groupes et règles Domoticz reproduits et testés | 0 % | 100 % | Passable + 0 régression | Bien + simplification IA | Inventaire coché ; E02 couvre les familles Volets et Chauffage, et 3 groupes | S1, S2 |

## Invariants

- **INV-1 — Local d'abord :** Le hub shall exécuter chaque commande locale, chaque règle et chaque scénario sans accès à internet.
- **INV-2 — Aucun port entrant :** Le domicile shall n'exposer aucun port entrant sur internet.
- **INV-3 — Identité obligatoire :** IF une requête arrive au hub sans identité valide, THEN le hub shall refuser la requête.
- **INV-6 — Journal complet :** Le hub shall journaliser chaque commande avec son auteur, son origine et sa nature (humain ou IA).
- **INV-7 — Déploiement industrialisé :** Le hub shall exécuter uniquement des versions construites, testées et signées par la CI.

## Requirements

Volets :

- **E02-REQ-01 — Position :** WHEN un client commande la position d'un volet, le hub shall transmettre cette position à la box Tydom.
- **E02-REQ-02 — Fermer :** WHEN un client ferme un volet, le hub shall commander la position 0 en gardant la position mémorisée.
- **E02-REQ-03 — Ouvrir :** WHEN un client ouvre un volet, le hub shall commander la position mémorisée, ou 100 % si aucune ne l'est.
- **E02-REQ-04 — Volet en mouvement :** WHEN la box Tydom accepte une commande, le hub shall répondre avec la position visée par le volet.
- **E02-REQ-05 — Arrivée :** WHEN la box Tydom publie la position visée, le hub shall publier le volet arrêté à cette position.
- **E02-REQ-06 — Volet non arrivé :** IF un volet n'atteint pas la position visée en 90 s, THEN le hub shall publier sa dernière position reçue, sans mouvement.
- **E02-REQ-07 — Changement d'avis :** WHILE un volet est en mouvement, WHEN un client envoie une autre commande, le hub shall transmettre la nouvelle position visée.
- **E02-REQ-08 — Commande sans réponse :** IF la box Tydom ne répond pas à une commande en 5 s, THEN le hub shall signaler la commande sans accusé.
- **E02-REQ-09 — Commande extérieure :** WHEN un volet est commandé hors du hub, le hub shall publier sa nouvelle position.
- **E02-REQ-10 — Groupes de volets :** WHEN un client commande un groupe de volets, le hub shall commander chaque volet du groupe, groupes imbriqués compris.
- **E02-REQ-11 — État d'un groupe de volets :** Le hub shall publier l'ouverture et la position d'un groupe, communes ou mixtes, d'après ses volets disponibles.

Connexion à la box :

- **E02-REQ-12 — Accès conservé :** WHEN la box Tydom accepte les identifiants saisis par un administrateur, le hub shall les conserver dans un fichier chiffré.
- **E02-REQ-13 — Box reconnue :** IF le certificat de la box diffère de celui enregistré, THEN le hub shall refuser la connexion sans envoyer d'identifiant.
- **E02-REQ-26 — Chiffrement ancien isolé :** Le hub shall limiter le chiffrement ancien à la seule connexion vers la box Tydom.
- **E02-REQ-14 — Accès refusé :** IF l'accès à la box est absent, illisible ou refusé, THEN le hub shall ouvrir une alerte d'autorisation.
- **E02-REQ-15 — Box muette :** IF la box Tydom ne répond plus depuis 5 min, THEN le hub shall ouvrir une alerte.
- **E02-REQ-16 — Volets injoignables :** IF la connexion à la box est perdue, THEN le hub shall marquer ses équipements injoignables.
- **E02-REQ-17 — Retour de la box :** WHEN la connexion à la box revient, le hub shall relire les états avant de rétablir la disponibilité.
- **E02-REQ-18 — Box supervisée :** Le hub shall publier la box Tydom comme mesure technique, normale ou injoignable.
- **E02-REQ-19 — Box inchangée :** Le hub shall utiliser la box sans modifier sa configuration, ses scénarios ni ses associations.
- **E02-REQ-20 — Inventaire Tydom :** Le hub shall publier hors inventaire chaque équipement de la box absent de la configuration.
- **E02-REQ-21 (OKR-1) — Parité tracée :** WHEN le hub reproduit un script Tydom de Domoticz, la suite de tests shall contenir un test qui cite ce script.

Chauffage :

- **E02-REQ-22 — Consigne :** WHEN un client commande une consigne, le hub shall transmettre cette température au thermostat par la box.
- **E02-REQ-23 — Température :** WHEN la box publie la température mesurée par le thermostat, le hub shall mettre à jour cette mesure.
- **E02-REQ-24 — Consigne extérieure :** WHEN la consigne change hors du hub, le hub shall publier la nouvelle consigne.
- **E02-REQ-25 — Hors gel :** WHEN un client demande le hors gel, le hub shall envoyer une consigne de 10 °C au thermostat.
- **E02-REQ-28 — Demande en attente :** WHEN la box accepte une commande du thermostat, le hub shall répondre avec la valeur demandée.
- **E02-REQ-29 — Demande sans suite :** IF le thermostat ne confirme pas une demande en 5 min, THEN le hub shall publier ses dernières valeurs reçues.
- **E02-REQ-30 — Thermostat muet :** IF aucune température à jour n'arrive depuis 24 h, THEN le hub shall ouvrir une alerte.
- **E02-REQ-31 — Régime extérieur :** WHEN le régime du thermostat change hors du hub, le hub shall publier le nouveau régime.

## Story Coverage Matrix

| Story | Chunky Vertical Slice | Requirements Covered | Binding Invariants | OKRs Moved |
| --- | --- | --- | --- | --- |
| **S1** | Piloter les volets et leurs groupes par la box Tydom, box supervisée | E02-REQ-01 à 21, 26 | INV-1, INV-2, INV-3, INV-6, INV-7 | OKR-1 |
| **S2** | Piloter le chauffage par la box Tydom | E02-REQ-21 à 25, 28 à 31 | INV-1, INV-3, INV-6 | OKR-1 |

## Done when

- Internet coupé, les 4 volets, les 3 groupes de volets et la consigne du thermostat se commandent depuis le hub (INV-1).
- Le bridge Node.js arrêté pendant l'essai, le hub continue de piloter les volets et le thermostat.
- Un volet et une consigne changés avec les télécommandes de la maison apparaissent dans le hub.
- La box débranchée ouvre une alerte, puis la résout une fois rebranchée.
- L'inventaire de parité est coché pour les familles Volets et Chauffage, avec un test par script repris (OKR-1, Passable).

## Boundaries

- Non-goal : horaires, scénarios, niveaux réveil, matin et soir, et ordre de fermeture du soir (E03) ; Domoticz reste seul à automatiser d'ici là.
- Non-goal : arrêt définitif du bridge Node.js, dont Domoticz a besoin jusqu'à son propre arrêt (E12).
- Non-goal : bouton « stop », positions favorites et défauts moteur des volets ; Domoticz ne les propose pas.
- Non-goal : accès par le cloud Delta Dore ; autres équipements Tydom (alarme, portail, éclairage).
- Touch point : alertes et mesures techniques ; owner: epic-socle-du-hub.
- Touch point : écran des volets et du chauffage ; owner: epic-application-v1.

## References

- parent — _bmad-output/initiative-nestor-ia/initiative-nestor-ia.md, sections Capabilities, Invariants
- prd — _bmad-output/initiative-nestor-ia/prd-nestor-ia/prd-nestor-ia.md, sections Carte des epics, Parcours (UJ-1, UJ-5)
- prd — _bmad-output/initiative-nestor-ia/prd-nestor-ia/inventaire-parite.md, familles 1 et 2, groupes
- architecture — docs/architecture/architecture.md, sections 2 et 4
- architecture — _bmad-output/initiative-nestor-ia/tickets/epic-tydom-natif/arch-epic-tydom-natif/arch-epic-tydom-natif.md
- adr — docs/architecture/adr/0007-tydom-natif-tls-ancien.md
- existant — https://github.com/vzwingma/domotique/tree/master/tydom-bridge
- existant — https://github.com/vzwingma/domotique/blob/master/domoticz/scripts/dzVents/Groupes_Volets.lua

## Notes

- Decision: 2026-12-22 (VinZ & Caro) — découpage en 2 stories. Les groupes de volets sont dans la story 1 : le moteur de groupes existe déjà (story 1.2), il ne manque que la famille `volets`.
- Assumption: volets d'abord, car 4 volets et 3 groupes sur 5 en dépendent, et la connexion à la box, partie la plus risquée, est ainsi prouvée en premier.
- Decision: 2026-12-19 (VinZ & Caro) — ouvrir ramène à la position mémorisée, fermer la garde, une nouvelle commande remplace l'ancienne ; un groupe mixte ouvert ramène chaque volet à sa position.
- Decision: 2026-12-23 (VinZ & Caro) — hors gel (S2) par une consigne de 5 °C, utilisée notamment en Vacances quand la maison est vide (automatisme : story 3.4) ; arch-epic, AD-13. E02-REQ-27, proposé puis retiré, n'est pas réutilisé. Conception validée le même jour, avec E02-REQ-25 et 28 à 31.
- Decision: 2026-12-23 (VinZ & Caro) — le thermostat ne descend pas sous 10 °C : hors gel par une consigne de 10 °C, qui remplace la précédente.
- Decision: 2026-12-23 (VinZ & Caro) — chauffe-eau piloté plus tard, hors d'E02. Le PRD (OQ-4) prévoit « chauffe-eau seul en mode Été », mais ni l'inventaire ni Domoticz ne connaissent de chauffe-eau. La box n'en expose aucun (liste de `tydom autoriser`, 22/12/2026).
