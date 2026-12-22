---
id: 1
type: story
title: "Commander une lumière à distance"
parent: epic-acces-distant
covers: [E05-REQ-01, E05-REQ-02, E05-REQ-03, E05-REQ-04, E05-REQ-05, E05-REQ-06, E05-REQ-07, E05-REQ-08, E05-REQ-09, E05-REQ-10, E05-REQ-11, E05-REQ-12, E05-REQ-13, E05-REQ-14, E05-REQ-15, E05-REQ-16, E05-REQ-17, E05-REQ-18, E05-REQ-19]
okrs: [OKR-3]
invariants: [INV-1, INV-2, INV-3, INV-6, INV-7]
context: [_bmad-output/initiative-nestor-ia/tickets/epic-acces-distant/epic-acces-distant.md, _bmad-output/initiative-nestor-ia/tickets/epic-acces-distant/arch-epic-acces-distant/arch-epic-acces-distant.md, _bmad-output/initiative-nestor-ia/tickets/epic-acces-distant/arch-epic-acces-distant/contract.yaml, docs/architecture/adr/0004-hub-local-et-plan-de-controle-aws.md, docs/architecture/adr/0005-jetons-identite-emis-par-le-hub.md, docs/hub/api.md, docs/hub/modele-donnees.md, docs/exploitation/deploiement.md]
after: ["1.1", "1.3", "1.5", "1.6"]
refined: true
hitl: true
risk: high
---

# Commander une lumière à distance

> Conception validée par VinZ & Caro le 22/12/2026. La story 1.7 est fusionnée : elle peut être construite.

## Description

Un administrateur allume une vraie lumière depuis l'extérieur, par AWS et sans port ouvert, et reçoit l'état confirmé. Une personne prépare le compte AWS, crée le tag de version et règle le hub dans Portainer.

## Requirements

- **E05-REQ-01 — Commande distante :** WHEN un administrateur identifié commande une lumière par l'API distante, le hub shall exécuter la commande.
- **E05-REQ-02 — Résultat confirmé :** WHEN le hub a traité une commande distante, l'API distante shall renvoyer le résultat et l'état confirmé par l'équipement.
- **E05-REQ-03 — Connexion sortante :** Le hub shall joindre AWS par une connexion sortante chiffrée, authentifiée par un certificat qui lui est propre.
- **E05-REQ-04 — Reconnexion :** WHEN AWS redevient joignable, le hub shall rétablir sa connexion sans être redémarré.
- **E05-REQ-05 — Requête sans identité :** IF une requête arrive sans jeton d'accès valide, THEN l'API distante shall la refuser.
- **E05-REQ-06 — Compte sans droit :** IF le compte n'est pas administrateur, THEN l'API distante shall refuser la commande.
- **E05-REQ-07 — Hub hors ligne :** IF le hub n'est pas connecté à AWS, THEN l'API distante shall refuser la commande avec le motif « hub_injoignable ».
- **E05-REQ-08 — Commande périmée :** IF une commande distante atteint le hub après son échéance, THEN le hub shall la refuser sans l'exécuter.
- **E05-REQ-09 — Périmètre distant :** IF une commande distante vise un équipement hors du périmètre distant, THEN le hub shall la refuser.
- **E05-REQ-10 — Journal distant :** WHEN le hub traite une commande distante, le hub shall la journaliser avec son auteur et l'origine « distante ».
- **E05-REQ-11 — AWS absent :** WHILE AWS est injoignable, le hub shall exécuter les commandes locales.
- **E05-REQ-12 — Vie privée :** NestorIA shall n'envoyer à AWS aucun jeton du hub, numéro de téléphone ni adresse MAC.
- **E05-REQ-13 (OKR-3) — Latence distante :** WHEN l'API distante répond à une commande, l'API distante shall enregistrer le délai total et le délai du hub.
- **E05-REQ-14 — Débit limité :** IF les requêtes dépassent le débit autorisé, THEN l'API distante shall refuser les requêtes en trop.
- **E05-REQ-15 — Alerte de coût :** IF le coût AWS mensuel prévu dépasse le seuil fixé, THEN AWS shall prévenir les administrateurs par courriel.
- **E05-REQ-16 — Infrastructure déclarée :** Le dépôt shall décrire chaque ressource AWS de l'accès distant.
- **E05-REQ-17 — Déploiement sans clé :** WHEN un administrateur crée un tag de version `vM.m.c`, la CI shall déployer les ressources AWS sans clé AWS permanente, si elles ont changé depuis leur dernier déploiement.
- **E05-REQ-18 — État de la liaison :** Le hub shall publier l'état de sa liaison avec AWS comme mesure technique.
- **E05-REQ-19 — Liaison perdue :** IF la liaison avec AWS reste coupée alors qu'internet fonctionne, THEN le hub shall ouvrir une alerte.

## Invariants & Boundaries

- Binding invariants : `INV-1` (local d'abord), `INV-2` (aucun port entrant), `INV-3` (identité obligatoire), `INV-6` (journal complet), `INV-7` (déploiement industrialisé)
- Must not change : les réponses, les motifs et le journal des commandes locales, d'équipement comme de groupe.
- Must not change : un hub sans réglage AWS démarre et fonctionne comme aujourd'hui.
- Non-goal : groupes, lecture de l'état et alertes à distance (story 3) ; compte Google et second administrateur (story 2) ; application (E06).

## Verification

| Case / ID | Input / Condition | Expected Observable Output | Check Method |
| --- | --- | --- | --- |
| E05-REQ-01, 02 | Commande valide d'une lumière simulée par le faux AWS | Lumière allumée ; réponse avec son état confirmé | Test d'intégration, parcours de bout en bout |
| E05-REQ-03 | Certificat inconnu ; serveur d'une autre autorité | Connexion refusée dans les deux cas | Test négatif |
| E05-REQ-04 | Faux AWS arrêté 1 min, puis relancé | Liaison rétablie, commande suivante exécutée | Test d'intégration |
| E05-REQ-05 | Aucun jeton ; jeton expiré ; jeton d'identité au lieu du jeton d'accès | 401, rien envoyé au hub | Requêtes Bruno sur AWS |
| E05-REQ-06 | Compte hors du groupe `administrateurs` | 403 `role_insuffisant`, rien envoyé au hub | Test unitaire, requête Bruno |
| E05-REQ-07 | Hub arrêté proprement, commande, puis hub relancé | 503 `hub_injoignable` ; la lumière ne change pas au retour | Requête Bruno à la recette |
| E05-REQ-08 | Commande reçue après son échéance ; échéance à plus de 30 s | Refus `expiree`, rien envoyé à l'équipement | Test d'intégration |
| E05-REQ-09 | Commande d'une prise simple | 403 `hors_perimetre_distant` | Test négatif |
| E05-REQ-10 | Succès, puis refus, à distance | Deux lignes `canal: distante`, avec l'auteur et l'identifiant de commande | Test d'intégration |
| E05-REQ-11 | Faux AWS absent au démarrage, puis coupé pendant une commande locale | Commandes locales confirmées | Test d'intégration |
| E05-REQ-12 | Messages reçus par le faux AWS, journaux de l'API distante | Seulement les champs du contrat | Test d'intégration, relecture à la recette |
| E05-REQ-13 (OKR-3) | 100 commandes d'une vraie lumière depuis le réseau mobile | p95 < 1 s (Bien), < 2 s au minimum | Mesure à la recette |
| E05-REQ-14 | Rafale de 50 requêtes | Une partie en 429 | Requêtes à la recette |
| E05-REQ-15 | Budget déployé | Seuil et destinataire visibles dans la console AWS | Contrôle à la recette |
| E05-REQ-16, 17 | Fusion sur `main` sans tag ; tag sur un commit hors de `main` ; tag `v*` sur `main` ; second tag sans changement côté AWS | Rien ne change ; déploiement refusé ; ressources à jour, aucune clé AWS dans GitHub ; déploiement sauté, avec la raison affichée | Contrôle CI |
| E05-REQ-18, 19 | Liaison coupée 5 min, internet présent ; puis rétablie ; puis internet coupé | Mesure `injoignable` et alerte ; alerte résolue ; pas de seconde alerte | Test d'intégration |

Verify: Wi-Fi du téléphone ou du PC coupé, sur le réseau mobile, une requête Bruno allume une vraie lumière et reçoit son état ; hub arrêté, la même requête est refusée aussitôt et la lumière ne s'allume pas quand il revient.

## References

- parent — _bmad-output/initiative-nestor-ia/tickets/epic-acces-distant/epic-acces-distant.md, section Requirements
- architecture — _bmad-output/initiative-nestor-ia/tickets/epic-acces-distant/arch-epic-acces-distant/arch-epic-acces-distant.md (AD-1 à AD-11), contract.yaml
- adr — docs/architecture/adr/0009-canal-distant-iot-core.md
- adr — docs/architecture/adr/0005-jetons-identite-emis-par-le-hub.md, section Articulation avec Cognito et AWS

## Notes

- Risque élevé : premier accès à la maison depuis internet. En plus des critères, relire les droits AWS déployés (hub, API, CI) et scanner la Freebox de l'extérieur.
- Decision: 2026-12-22 (VinZ & Caro) — compte AWS existant ; lumières seulement ; déploiement AWS par tag `vM.m.c`, seulement si la partie AWS a changé (E05 AD-9 revu).
- Assumption: à construire à partir d'un `main` qui contient la story 1.7 (PR 52, fusionnée le 22/12/2026).
