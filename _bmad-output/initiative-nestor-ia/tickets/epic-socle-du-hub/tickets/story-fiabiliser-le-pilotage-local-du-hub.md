---
id: 6
type: story
title: "Fiabiliser le pilotage local du hub"
parent: epic-socle-du-hub
covers: [E01-REQ-57, E01-REQ-58, E01-REQ-59, E01-REQ-60, E01-REQ-61, E01-REQ-62, E01-REQ-63, E01-REQ-64, E01-REQ-65, E01-REQ-66, E01-REQ-67, E01-REQ-68, E01-REQ-69, E01-REQ-70, E01-REQ-71, E01-REQ-72, E01-REQ-73, E01-REQ-74, E01-REQ-75, E01-REQ-76]
okrs: [OKR-3]
invariants: [INV-1, INV-3, INV-6, INV-7]
context: [_bmad-output/initiative-nestor-ia/tickets/epic-socle-du-hub/epic-socle-du-hub.md, _bmad-output/initiative-nestor-ia/tickets/epic-socle-du-hub/tickets/story-piloter-en-local-un-equipement-simule.md, docs/architecture/architecture.md, docs/architecture/adr/0005-jetons-identite-emis-par-le-hub.md, docs/hub/api.md]
after: [1]
refined: true
hitl: false
risk: medium
---

# Fiabiliser le pilotage local du hub

## Description

Le hub s'arrête proprement, retrouve ses équipements après une coupure du broker, journalise sans risque et refuse proprement les requêtes mal formées. Le dépôt n'a plus qu'un contrat OpenAPI et épingle ses actions par empreinte.

## Requirements

- **E01-REQ-57 — Arrêt propre :** WHEN le hub reçoit un signal d'arrêt, le hub shall terminer les commandes en cours et journaliser leur résultat avant de fermer.
- **E01-REQ-58 — Retour du broker :** WHEN la connexion au broker MQTT revient, le hub shall reprendre la disponibilité de chaque équipement à son prochain message.
- **E01-REQ-59 — Broker absent :** IF le broker MQTT est déconnecté, THEN le hub shall refuser la commande avec le motif « injoignable » sans la publier.
- **E01-REQ-60 — Abonnement non confirmé :** IF le broker ne confirme pas l'abonnement dans le délai, THEN le hub shall consigner une erreur.
- **E01-REQ-61 — Accusé daté :** Le hub shall n'accepter comme accusé qu'un état reçu après la publication de la commande.
- **E01-REQ-62 — Horloge en retard :** WHILE l'horloge du Raspberry Pi retarde de moins de 5 minutes sur l'émission du jeton, le hub shall accepter ce jeton.
- **E01-REQ-63 — Journal borné :** Le hub shall tronquer à 200 caractères le chemin, l'action et le motif qu'il journalise.
- **E01-REQ-64 — Journal tronqué :** WHEN le hub ouvre un journal dont la dernière ligne est incomplète, le hub shall ignorer cette ligne et écrire sur une ligne neuve.
- **E01-REQ-65 — Journal avant commande :** IF le hub ne peut pas écrire au journal, THEN le hub shall refuser la commande sans l'exécuter.
- **E01-REQ-66 — Clé de jetons atomique :** IF l'écriture de la clé de jetons échoue, THEN le hub shall supprimer le fichier partiel et refuser de démarrer.
- **E01-REQ-67 — Délai d'accusé invalide :** IF le délai d'accusé n'est pas une durée positive inférieure à 15 s, THEN le hub shall refuser de démarrer.
- **E01-REQ-68 — Validité négative :** IF la validité demandée pour un jeton est négative, THEN le hub shall refuser de l'émettre.
- **E01-REQ-69 — Méthode non prévue :** IF une requête authentifiée vise une route existante avec une méthode non prévue, THEN le hub shall répondre 405 avec l'en-tête Allow.
- **E01-REQ-70 — Corps trop grand :** IF le corps d'une commande dépasse sa taille maximale, THEN le hub shall répondre 413.
- **E01-REQ-71 — Corps avec reste :** IF le corps d'une commande contient des données après l'objet JSON, THEN le hub shall refuser la commande.
- **E01-REQ-72 — Équipements invalides :** IF la configuration ne déclare aucun équipement ou deux équipements de même nom, THEN le hub shall refuser de démarrer.
- **E01-REQ-73 — Contrat unique :** Le dépôt shall contenir un seul document OpenAPI de l'API locale.
- **E01-REQ-74 — Actions épinglées :** Le dépôt shall n'utiliser dans ses workflows que des actions épinglées par empreinte.
- **E01-REQ-75 — Arrêt répété du simulateur :** WHEN le simulateur reçoit un second ordre d'arrêt, le simulateur shall l'ignorer sans panique.
- **E01-REQ-76 — Aide :** WHEN un administrateur demande l'aide d'une sous-commande, le hub shall l'afficher et terminer avec le code 0.

## Invariants & Boundaries

- Livrables de test (E01-REQ-46 à 48) : chaque route dont le comportement change (405, 413, refus de commande) a sa requête Bruno, ses tests d'intégration d'API et son parcours Playwright.
- Binding invariants : `INV-1` (local d'abord), `INV-3` (identité obligatoire), `INV-6` (journal complet), `INV-7` (déploiement industrialisé)
- Must not change : les commandes, les motifs de refus et le format du journal de la story 1 ; les jetons déjà émis restent valides.
- Must not change : aucune route sans jeton (INV-3) ; la vivacité du hub, l'authentification de Mosquitto, la rotation du journal et le rôle `enfant` relèvent d'E05.
- Assumption: tolérance d'horloge de 5 minutes (E01-REQ-62) et troncature à 200 caractères (E01-REQ-63), à confirmer pendant la story.
- Assumption: un journal injoignable refuse la commande (E01-REQ-65) plutôt que de l'exécuter sans trace, d'après INV-6 ; à confirmer pendant la story.

## Verification

| Case / ID | Input / Condition | Expected Observable Output | Check Method |
| --- | --- | --- | --- |
| E01-REQ-57 | SIGTERM pendant une commande en attente d'accusé | Résultat journalisé, puis arrêt sans erreur de fichier fermé | Test d'intégration |
| E01-REQ-58 | Mosquitto redémarré sans état conservé | Les équipements simulés redeviennent disponibles au message suivant | Test d'intégration |
| E01-REQ-59 | Broker coupé, commande d'une lumière | 503 « injoignable » ; rien publié à la reprise | Test d'intégration |
| E01-REQ-60 | Abonnement sans réponse dans le délai | Erreur consignée | Test unitaire |
| E01-REQ-61 | État conforme reçu avant la publication | Accusé refusé ; commande en 504 « sans_accuse » | Test d'intégration |
| E01-REQ-62 | Jeton émis 3 min dans le futur ; jeton émis 10 min dans le futur | Accepté ; refusé | Test unitaire |
| E01-REQ-63 | Chemin de 5 000 caractères sans jeton | Entrée journalisée tronquée à 200 caractères | Test unitaire |
| E01-REQ-64 | Journal terminé par une ligne coupée, puis une commande | Ligne coupée ignorée ; nouvelle entrée relue intacte | Test unitaire |
| E01-REQ-65 | Journal en erreur d'écriture, commande | Commande refusée ; aucune publication | Test négatif |
| E01-REQ-66 | Écriture de la clé impossible | Fichier partiel supprimé ; démarrage refusé | Test unitaire |
| E01-REQ-67 | Délai d'accusé « 2 », « 0s », « 20s » | Démarrage refusé, variable nommée | Test négatif |
| E01-REQ-68 | `jeton emettre` avec validité négative | Émission refusée | Test négatif |
| E01-REQ-69 | `POST /api/v1/pieces` avec jeton | 405 et en-tête Allow | Test d'intégration |
| E01-REQ-70 | Corps de commande de 5 Ko | 413 | Test d'intégration |
| E01-REQ-71 | Corps `{…}{…}` | Commande refusée, rien publié | Test négatif |
| E01-REQ-72 | `equipements.yaml` vide ; nom dupliqué | Démarrage refusé, fichier et nom cités | Test négatif |
| E01-REQ-73 | Dépôt après la story | Un seul `openapi.yaml` ; CI verte | Contrôle CI |
| E01-REQ-74 | Workflows du dépôt | Chaque `uses:` porte une empreinte de 40 caractères | Contrôle CI |
| E01-REQ-75 | Deux appels à `Arreter` | Aucune panique | Test unitaire |
| E01-REQ-76 | `nestor-ia-hub jeton emettre -h` | Aide affichée, code de sortie 0 | Test unitaire |
| Trous de la revue | `Verifier` : jeton sans sujet, sans appareil, rôle inconnu ; 504 `sans_accuse` ; 503 `annulee` ; compaction du journal au-delà de 2 × capacité ; sous-commandes de `cmd\nestor-ia-hub` | Chaque cas est couvert par un test qui échoue si le contrôle est retiré | Tests ajoutés |

Verify: Mosquitto est redémarré pendant que le hub tourne avec le simulateur : les équipements redeviennent disponibles et une commande aboutit sans redémarrer le hub ; un SIGTERM envoyé pendant une commande laisse son résultat au journal.

## References

- parent — _bmad-output/initiative-nestor-ia/tickets/epic-socle-du-hub/epic-socle-du-hub.md, sections Requirements (REQ-57 à 76) et Notes (Decision du 2026-12-20)
- adr — docs/architecture/adr/0005-jetons-identite-emis-par-le-hub.md
- story — _bmad-output/initiative-nestor-ia/tickets/epic-socle-du-hub/tickets/story-piloter-en-local-un-equipement-simule.md (livrée ; revue du 2026-12-20 à l'origine de cette story)

## Notes

- Decision: 2026-12-20 (VinZ) — story construite avant la story 2 ; les stories 3 et 5, qui touchent le même pilote MQTT, restent `after: [1]`.
- Risque moyen : en plus des critères, relancer les parcours de bout en bout dans la pile Docker sans internet après les changements d'arrêt et de journal.
- Decision: 2026-12-21 (VinZ & Caro) — conception validée (arch-epic, AD-11 à AD-17) : tolérance d'horloge de 5 minutes, troncature à 200 caractères et refus de commande si le journal est indisponible confirmés ; format du journal inchangé, contrôle avant l'envoi. Limite acceptée : une panne entre le contrôle et l'écriture laisse passer une commande (AD-14).
