---
id: 1
type: story
title: "Piloter en local un équipement simulé"
parent: epic-socle-du-hub
covers: [E01-REQ-01, E01-REQ-02, E01-REQ-03, E01-REQ-04, E01-REQ-05, E01-REQ-06, E01-REQ-07, E01-REQ-08, E01-REQ-09, E01-REQ-10, E01-REQ-11, E01-REQ-32, E01-REQ-33, E01-REQ-34, E01-REQ-44, E01-REQ-45, E01-REQ-46, E01-REQ-47, E01-REQ-48]
okrs: [OKR-1, OKR-3]
invariants: [INV-1, INV-3, INV-6, INV-7]
context: [_bmad-output/initiative-nestor-ia/tickets/epic-socle-du-hub/epic-socle-du-hub.md, docs/architecture/architecture.md, docs/architecture/adr/0001-langage-go.md, docs/architecture/adr/0005-jetons-identite-emis-par-le-hub.md, docs/hub/modele-donnees.md, docs/hub/api.md, docs/exploitation/deploiement.md]
after: []
refined: true
hitl: true
risk: high
---

# Piloter en local un équipement simulé

## Description

Première tranche de bout en bout : un administrateur allume une lumière simulée depuis l'API locale du hub, sur le Raspberry Pi et sans internet ; la commande est journalisée et l'API est décrite en OpenAPI. Elle pose le dépôt Go, la CI qui publie des images Docker signées, Mosquitto et le simulateur. Étape humaine : créer la pile Portainer sur le Pi et les secrets Docker Hub de la CI (avec le constructeur).

## Requirements

- **E01-REQ-01 — Configuration déclarée :** WHEN le hub démarre, le hub shall charger les pièces et les équipements depuis les fichiers de configuration du dépôt.
- **E01-REQ-02 — Configuration invalide :** IF un fichier de configuration est invalide, THEN le hub shall refuser de démarrer en nommant le fichier et l'erreur.
- **E01-REQ-03 — Modèle unifié :** Le hub shall renvoyer pour chaque équipement son identifiant, son nom, sa pièce, son type, ses capacités et sa disponibilité.
- **E01-REQ-04 — Capacités communes :** Le hub shall exposer marche/arrêt, niveau, position, consigne, température, humidité et ouverture sous les mêmes noms, quel que soit le protocole.
- **E01-REQ-05 — Commande locale :** WHEN un administrateur identifié commande une capacité, le hub shall renvoyer l'état confirmé par l'équipement.
- **E01-REQ-06 — Commande impossible :** IF une commande vise une capacité absente, THEN le hub shall refuser la commande avec le motif « capacité absente ».
- **E01-REQ-06 — Équipement injoignable :** IF une commande vise un équipement injoignable, THEN le hub shall refuser la commande avec le motif « injoignable ».
- **E01-REQ-07 — Requête sans identité :** IF une requête locale arrive sans jeton valide, THEN le hub shall la refuser sans exécuter d'action.
- **E01-REQ-07 — Algorithme imposé :** IF un jeton porte un algorithme autre qu'EdDSA, ou `none`, THEN le hub shall le refuser.
- **E01-REQ-08 — Journal des commandes :** WHEN le hub traite une commande, le hub shall journaliser l'heure, l'auteur, l'origine, la nature et le résultat.
- **E01-REQ-09 (OKR-3) — Latence locale :** WHEN l'équipement accuse une commande, le hub shall enregistrer le délai entre la réception et l'accusé.
- **E01-REQ-10 — Équipements simulés :** Le simulateur shall publier sur Mosquitto, au format Zigbee2MQTT, une lumière, une prise, un capteur température/humidité et un capteur d'ouverture.
- **E01-REQ-11 — Sans internet :** WHILE l'accès à internet est coupé, le hub shall exécuter les commandes locales.
- **E01-REQ-44 — Contrat OpenAPI :** Le hub shall publier avec chaque version un document OpenAPI couvrant chaque route de l'API locale.
- **E01-REQ-45 — Contrat respecté :** IF une réponse de l'API locale s'écarte du document OpenAPI, THEN la CI shall échouer.
- **E01-REQ-46 — Requêtes Bruno :** Le dépôt shall contenir une collection Bruno avec une requête `.bru` exécutable pour chaque route de l'API locale.
- **E01-REQ-47 — Tests d'intégration d'API :** WHEN la CI construit le hub, la CI shall exécuter les tests d'intégration de chaque route contre un hub démarré avec le simulateur.
- **E01-REQ-48 — Parcours Playwright :** WHEN la CI construit le hub, la CI shall exécuter les parcours Playwright de bout en bout contre l'API locale.
- **E01-REQ-32 — Version signée :** WHEN une modification arrive sur main, la CI shall construire, tester et signer (cosign) les images Docker ARM64 du hub et du simulateur.
- **E01-REQ-33 — Version non signée :** IF une image n'a pas de signature valide de la CI, THEN la CI shall refuser d'écrire son empreinte dans `deploy/pi/docker-compose.yml`, la pile que Portainer déploie sur le Pi.
- **E01-REQ-34 (OKR-1) — Parité tracée :** WHEN un test reproduit le comportement d'un script dzVents, le test shall citer ce script dans son nom ou sa description.

## Invariants & Boundaries

- Binding invariants : `INV-1` (local d'abord), `INV-3` (identité obligatoire), `INV-6` (journal complet), `INV-7` (déploiement industrialisé)
- Must not change : deCONZ, Domoticz et la clé ConBee restent intacts.

## Verification

| Case / ID | Input / Condition | Expected Observable Output | Check Method |
| --- | --- | --- | --- |
| E01-REQ-01, 03 | Configuration avec 2 pièces, 4 équipements simulés | `GET` des équipements renvoie les 4 avec pièce, type, capacités, disponibilité | Test d'intégration |
| E01-REQ-02 | Pièce inconnue référencée par un équipement | Démarrage refusé, message nommant le fichier et l'erreur | Test négatif |
| E01-REQ-05, 09 | Allumer la lumière simulée | État « allumé » confirmé ; délai enregistré | Test d'intégration |
| E01-REQ-06 | Consigne sur la lumière ; commande sur équipement simulé coupé | Refus « capacité absente » ; refus « injoignable » | Tests négatifs |
| E01-REQ-07 | Requête sans jeton, jeton expiré, `kid` inconnu, `alg: none` ou HS256 | 401, aucun message MQTT émis, refus journalisé | Tests négatifs |
| E01-REQ-08 | Une commande acceptée, une refusée | 2 lignes de journal avec heure, auteur, origine, nature, résultat | Test d'intégration |
| E01-REQ-44, 45 | Route ajoutée sans mise à jour du document OpenAPI | CI en échec | Test de contrat en CI |
| E01-REQ-46 | Collection Bruno lancée avec la CLI Bruno contre le hub démarré | Chaque requête répond avec le statut attendu | CLI Bruno |
| E01-REQ-47, 48 | Une route sans test d'intégration ; un parcours Playwright en échec | CI en échec dans les deux cas | CI |
| E01-REQ-32, 33 | Image publiée par la CI ; signature absente ou d'une autre identité | La première est vérifiée par `cosign verify` et son empreinte écrite dans la pile ; la seconde bloque la publication | CI, puis `cosign verify` (docs/exploitation/deploiement.md) |
| E01-REQ-11, 09 (OKR-3) | Pi sans route internet, 100 commandes | 100 confirmations, p95 ≤ 160 ms | Relevé sur le Pi |

Verify: sur le Raspberry Pi, câble internet de la Freebox débranché, 100 commandes sur la lumière simulée sont confirmées avec un p95 ≤ 160 ms, et une requête sans jeton est refusée.

## References

- parent — _bmad-output/initiative-nestor-ia/tickets/epic-socle-du-hub/epic-socle-du-hub.md, section Requirements
- architecture — docs/architecture/architecture.md, sections 3, 4, 7
- adr — docs/architecture/adr/0001-langage-go.md
- adr — docs/architecture/adr/0005-jetons-identite-emis-par-le-hub.md, sections Jeton d'appareil, Appairage (voie c), Mise en œuvre
- modèle et API — docs/hub/modele-donnees.md, docs/hub/api.md (identifiants UUID et alias, revus avec VinZ & Caro)
- déploiement — docs/exploitation/deploiement.md

## Notes

- Decision: 2026-12-19 — jetons au format de l'ADR-0005 (JWT EdDSA, `kid`, clé Ed25519 propre au hub, lisible par le seul service) émis par une commande sur le hub ; le reste du module d'identité (appairage, renouvellement, registre et rejeu, révocation, TLS local) est construit en E05.
- Decision: 2026-12-19 (VinZ & Caro, revue de la PR 4 ; REPLAN Sofia) — images Docker Hub signées par cosign et pile Portainer à la place du binaire signé, du script d'installation et de systemd ; identifiants UUID avec alias facultatif ; modèle, API et déploiement documentés dans docs/. E01-REQ-32 et 33 réécrits, identifiants conservés.
- Decision: 2026-12-19 (VinZ & Caro) — story terminée : déployée sur le Pi par Portainer, 100 commandes sur 100 confirmées, p95 14 ms côté client (cible ≤ 160 ms).
