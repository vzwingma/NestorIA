---
type: epic
title: "Le hub pilote les équipements Zigbee par Zigbee2MQTT"
parent: initiative-nestor-ia
covers: [E04, CAP-1, CAP-2, CAP-5]
okrs: [OKR-1, OKR-5]
invariants: [INV-1, INV-2, INV-3, INV-6, INV-7, INV-9]
sources:
  - _bmad-output/initiative-nestor-ia/initiative-nestor-ia.md
  - _bmad-output/initiative-nestor-ia/prd-nestor-ia/prd-nestor-ia.md
  - _bmad-output/initiative-nestor-ia/prd-nestor-ia/inventaire-parite.md
  - docs/architecture/adr/0002-zigbee2mqtt-bascule-unique.md
  - docs/architecture/adr/0006-deconz-transitoire.md
companions: [arch-epic-bascule-zigbee2mqtt/arch-epic-bascule-zigbee2mqtt.md]
after: [epic-socle-du-hub]
refined: true
risk: high
---

# Le hub pilote les équipements Zigbee par Zigbee2MQTT

## Description

**Suspendu le 01/01/2027 : on reste sur deCONZ pour l'instant ([ADR-0031](../../../../docs/architecture/adr/0031-deconz-conserve-bascule-suspendue.md)).**

Les 17 équipements Zigbee passent de deCONZ à Zigbee2MQTT, en une fois, sur la clé ConBee III actuelle ([ADR-0002](../../../../docs/architecture/adr/0002-zigbee2mqtt-bascule-unique.md)). Le hub garde les mêmes équipements, groupes et scénarios, et reprend les appuis du bouton de la veilleuse. Ensuite, un équipement d'un type déjà géré s'ajoute sans deCONZ. Découpage et conception proposés le 23/12/2026, à valider par VinZ & Caro avant tout code.

## Outcome

Les équipements Zigbee de la maison répondent depuis le hub sans deCONZ, sans régression pendant 2 semaines (OKR-1, Bien), et une panne provoquée est signalée sous 24 h (OKR-5, Passable).

## OKRs

| ID | Measure | Baseline | Passable | Good | Excellent | How Measured | Owning Stories |
| --- | --- | --- | --- | --- | --- | --- | --- |
| OKR-1 | Part des équipements, groupes et règles Domoticz reproduits et testés | 0 % | 100 % | Passable + 0 régression en 2 semaines | Bien + simplification IA | Inventaire relu à la bascule ; E04 couvre les familles 3 à 6 | S1 |
| OKR-5 | Délai de signalement d'un équipement muet, injoignable, à pile ou lien faible | Contrôle quotidien | 100 % sous 24 h | 100 % sous 1 h | Pile annoncée avant 20 % | Pannes provoquées, journal des alertes | S1 |

## Invariants

- **INV-1 — Local d'abord :** Le hub shall exécuter chaque commande locale, chaque règle et chaque scénario sans accès à internet.
- **INV-2 — Aucun port entrant :** Le domicile shall n'exposer aucun port entrant sur internet.
- **INV-3 — Identité obligatoire :** IF une requête arrive au hub sans identité valide, THEN le hub shall refuser la requête.
- **INV-6 — Journal complet :** Le hub shall journaliser chaque commande avec son auteur, son origine et sa nature (humain ou IA).
- **INV-7 — Déploiement industrialisé :** Le hub shall exécuter uniquement des versions construites, testées et signées par la CI.
- **INV-9 — Gestion de l'obsolescence :** IF un composant a une vulnérabilité connue ou n'est plus maintenu, THEN NestorIA shall le signaler aux administrateurs sous 7 jours.

## Requirements

Équipements et commandes :

- **E04-REQ-01 (OKR-1) — Parité :** Le hub shall piloter ou lire par Zigbee2MQTT les 17 équipements Zigbee déclarés, sans changer leurs identifiants.
- **E04-REQ-02 — Continuité :** WHEN un équipement passe à Zigbee2MQTT, le hub shall conserver ses groupes, ses scénarios et son niveau mémorisé.
- **E04-REQ-03 — Dernier état :** WHEN le hub redémarre, le hub shall relire le dernier état conservé par le broker, avec l'heure de sa dernière émission.
- **E04-REQ-04 — Pannes séparées :** IF le broker ou Zigbee2MQTT est arrêté, THEN le hub shall démarrer et continuer de piloter les volets et le chauffage.
- **E04-REQ-05 — Reprise :** WHEN le broker revient, le hub shall rétablir la liaison sans intervention.

Bouton de la veilleuse :

- **E04-REQ-06 — Appui simple :** WHEN le bouton reçoit un appui simple, le hub shall inverser l'état de la veilleuse.
- **E04-REQ-07 — Appui double :** WHEN le bouton reçoit un appui double, le hub shall éteindre « Lumières Bébé » si une lumière du groupe est allumée, sinon les allumer toutes.
- **E04-REQ-08 — Appui unique :** IF un appui a été émis avant la connexion du hub au broker, THEN le hub shall l'ignorer.

Supervision :

- **E04-REQ-09 (OKR-5) — Santé :** Le hub shall lire la disponibilité, la pile et la dernière émission de chaque équipement par Zigbee2MQTT.
- **E04-REQ-10 — Carte :** Le hub shall relever une fois par jour la carte du réseau Zigbee.
- **E04-REQ-11 — Services supervisés :** Le hub shall publier Mosquitto et Zigbee2MQTT comme mesures techniques, normales ou injoignables.
- **E04-REQ-12 — Une seule alerte :** IF Mosquitto ou Zigbee2MQTT ne répond plus depuis 5 min, THEN le hub shall ouvrir une alerte pour ce service, sans alerte par équipement.
- **E04-REQ-13 — Hors inventaire :** Le hub shall publier hors inventaire chaque équipement appairé absent de la configuration.

Bascule et exploitation :

- **E04-REQ-14 — Accès restreint :** Le broker shall n'être joignable que par les conteneurs de la pile NestorIA.
- **E04-REQ-15 — Appairage fermé :** WHILE aucun administrateur n'a ouvert l'appairage, Zigbee2MQTT shall refuser tout nouvel équipement.
- **E04-REQ-16 — Sauvegarde :** La sauvegarde quotidienne shall contenir la base, le réseau et la configuration de Zigbee2MQTT, chiffrés.
- **E04-REQ-17 — Retour arrière :** IF la bascule échoue, THEN l'administrateur shall pouvoir revenir à deCONZ par un revert et la sauvegarde deCONZ.
- **E04-REQ-18 — Mémoire :** Le Raspberry Pi shall garder au moins 150 Mo de mémoire disponible après la bascule.

Ajout d'un équipement (story 2, à concevoir) :

- **E04-REQ-19 — Ouvrir l'appairage :** WHEN un administrateur ouvre l'appairage, le hub shall l'ouvrir pour 4 min au plus, puis le fermer.
- **E04-REQ-20 — Reconnaître :** WHEN un équipement d'un type géré s'appaire, le hub shall proposer son type et sa déclaration à recopier dans `config/`.
- **E04-REQ-21 — Type inconnu :** IF l'équipement appairé n'est pas d'un type géré, THEN le hub shall l'indiquer sans proposer de déclaration.

## Story Coverage Matrix

| Story | Chunky Vertical Slice | Requirements Covered | Binding Invariants | OKRs Moved |
| --- | --- | --- | --- | --- |
| **S1** | Basculer les 17 équipements, bouton et supervision compris | E04-REQ-01 à 18 | INV-1, INV-2, INV-3, INV-6, INV-7, INV-9 | OKR-1, OKR-5 |
| **S2** | Ajouter un équipement Zigbee sans deCONZ | E04-REQ-19 à 21 | INV-3, INV-6 | OKR-1 |

## Done when

- Internet coupé et deCONZ arrêté, les 7 lumières et prises se commandent depuis le hub, et les 5 capteurs de climat et 4 ouvertures remontent leurs mesures.
- Le bouton commande la veilleuse, puis la veilleuse et la lampe bébé.
- Zigbee2MQTT arrêté ouvre une seule alerte, et les volets restent pilotables.
- Deux semaines passent sans régression signalée (OKR-1, Bien).
- Un équipement neuf d'un type géré est ajouté sans deCONZ (story 2).

## Boundaries

- Non-goal : seconde clé Zigbee, ou cohabitation de deCONZ et Zigbee2MQTT (ADR-0002).
- Non-goal : nouveaux types d'équipements, chaleur du blanc et couleur des lumières.
- Non-goal : suppression de deCONZ et de sa sauvegarde, faite à l'arrêt de Domoticz (E12).
- Touch point : alertes d'ouverture oubliée ; owner: epic-scenarios-mode-presence (story 3).
- Touch point : écran d'ajout d'un équipement, notifications ; owner: epic-application-v1.

## References

- parent — _bmad-output/initiative-nestor-ia/initiative-nestor-ia.md, sections Capabilities, Invariants
- prd — _bmad-output/initiative-nestor-ia/prd-nestor-ia/inventaire-parite.md, familles 3 à 6
- architecture — _bmad-output/initiative-nestor-ia/tickets/epic-bascule-zigbee2mqtt/arch-epic-bascule-zigbee2mqtt/arch-epic-bascule-zigbee2mqtt.md
- adr — docs/architecture/adr/0002-zigbee2mqtt-bascule-unique.md
- adr — docs/architecture/adr/0006-deconz-transitoire.md

## Notes

- Decision: 2026-12-18 (VinZ & Caro) — pas de seconde clé, bascule en une fois ; plan de migration validé avant la bascule.
- Decision: 2026-12-23 (VinZ & Caro) — le Raspberry Pi 3 suffit : 545 Mo disponibles au minimum (story 1.4).
- Assumption: découpage en 2 stories. Un seul jour de bascule impose de livrer ensemble commandes, bouton et supervision ; l'ajout d'un équipement ne sert qu'après.
- Decision: 2026-12-23 (VinZ & Caro) — une répétition, puis le jour J une fois la story 3.4 en service et l'application 6.1 sur les téléphones.
- Open question: ajout d'un équipement par PR de configuration ; voir l'arch-epic, Open questions.
- Decision: 2027-01-01 (VinZ & Caro) — « on reste sur deCONZ pour l'instant » : bascule Zigbee2MQTT suspendue (ADR-0031), lots 2 et 3 compris. Le lot 1 reste dans le hub. La story 2 est à revoir.
