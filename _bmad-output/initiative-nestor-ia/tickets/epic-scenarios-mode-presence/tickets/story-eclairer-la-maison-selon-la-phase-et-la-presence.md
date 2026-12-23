---
id: 2
type: story
title: "Éclairer la maison selon la phase et la présence"
parent: epic-scenarios-mode-presence
covers: [E03-REQ-19, E03-REQ-20, E03-REQ-21, E03-REQ-22, E03-REQ-23, E03-REQ-24, E03-REQ-25, E03-REQ-26, E03-REQ-27, E03-REQ-28, E03-REQ-29, E03-REQ-30, E03-REQ-50, E03-REQ-51, E03-REQ-52, E03-REQ-53, E03-REQ-54, E03-REQ-55, E03-REQ-56, E03-REQ-57]
okrs: [OKR-1, OKR-2]
invariants: [INV-1, INV-3, INV-6, INV-11]
context: [_bmad-output/initiative-nestor-ia/tickets/epic-scenarios-mode-presence/epic-scenarios-mode-presence.md, _bmad-output/initiative-nestor-ia/tickets/epic-scenarios-mode-presence/arch-epic-scenarios-mode-presence/arch-epic-scenarios-mode-presence.md, docs/architecture/adr/0011-scenarios-declares-dans-la-configuration.md]
after: [1, "1.2", "1.3", "1.5"]
refined: true
hitl: true
risk: high
---

# Éclairer la maison selon la phase et la présence

## Description

Les lampes du salon s'allument le soir quand la famille est là. Tout s'éteint au départ, le matin, au début de la Nuit et à 1 h, puis le hub vérifie à 3 h. Six scénarios déclarés dans la configuration remplacent `Devices_Lampes` et la partie lampes de `Scene_3_Soiree` ; un administrateur peut les désactiver. Étape humaine : couper ces deux morceaux dans Domoticz avant le déploiement.

## Requirements

- **E03-REQ-19 — Scénarios déclarés :** Le hub shall charger les scénarios, les règles et leurs paramètres depuis des fichiers de configuration versionnés.
- **E03-REQ-20 — Lampes du soir :** WHEN la Soirée commence avec la présence Présents, le hub shall allumer les lampes du salon au niveau déclaré.
- **E03-REQ-21 — Extinction du matin :** WHEN 30 minutes se sont écoulées depuis le lever du soleil, le hub shall éteindre toutes les lumières.
- **E03-REQ-56 — Extinction du soir :** WHEN la Nuit commence, le hub shall éteindre toutes les lumières, quelle que soit la présence.
- **E03-REQ-22 — Extinction à 1 h :** WHEN il est 1 h du matin, le hub shall éteindre toutes les lumières.
- **E03-REQ-23 — Vérification à 3 h :** WHEN il est 3 h du matin, le hub shall éteindre chaque lumière encore allumée et journaliser le résultat.
- **E03-REQ-24 — Départ :** WHEN la présence passe à Absents, le hub shall éteindre toutes les lumières.
- **E03-REQ-25 — Retour le soir :** WHEN la présence passe à Présents entre le début de la Soirée et 1 h, le hub shall allumer les lampes du salon au niveau déclaré.
- **E03-REQ-26 — Commande manuelle :** WHEN une personne commande un équipement, le hub shall conserver cet état jusqu'au prochain scénario qui vise cet équipement.
- **E03-REQ-27 — Horaires suspendus :** WHILE la phase est « inconnue », le hub shall ne lancer aucun scénario qui dépend de l'heure ou de la phase.
- **E03-REQ-28 — Équipement en échec :** IF un équipement d'un scénario ne confirme pas, THEN le hub shall exécuter les autres actions et journaliser l'échec.
- **E03-REQ-29 (OKR-2) — Exécution mesurée :** WHEN un scénario s'exécute, le hub shall journaliser l'heure prévue, l'heure réelle et le résultat.
- **E03-REQ-30 (OKR-1) — Parité tracée :** WHEN le hub reproduit un script dzVents, la suite de tests shall contenir un test qui cite ce script.
- **E03-REQ-50 — Scénarios consultables :** Le hub shall publier chaque scénario avec ses déclencheurs, ses conditions, ses actions, son état, sa prochaine heure prévue et son dernier résultat.
- **E03-REQ-51 — Choix de l'état :** WHEN un administrateur active ou désactive un scénario, le hub shall appliquer, conserver et journaliser ce choix.
- **E03-REQ-52 — Scénario inactif :** WHILE un scénario est inactif, le hub shall ne pas l'exécuter.
- **E03-REQ-53 — Droit de choisir :** IF une personne qui n'est pas administrateur active ou désactive un scénario, THEN le hub shall refuser la demande.
- **E03-REQ-54 — Déclenchement manqué :** IF le hub est arrêté à l'heure prévue d'un scénario, THEN le hub shall journaliser le déclenchement manqué sans l'exécuter.
- **E03-REQ-55 — Scénario invalide :** IF un scénario déclaré est invalide, THEN le hub shall refuser de démarrer en nommant le fichier, la ligne et l'erreur.
- **E03-REQ-57 — Phases du cycle :** Le hub shall publier les cinq phases du cycle en cours avec leur heure prévue.

## Invariants & Boundaries

- Binding invariants : `INV-1` (local d'abord), `INV-3` (identité obligatoire), `INV-6` (journal complet), `INV-11` (règles déterministes)
- Must not change : volets, chauffage et scènes, qui restent à Domoticz jusqu'à la story 4. Aucun scénario ne vise autre chose qu'une lumière.
- Must not change : le calcul de la phase, le mode, l'Été et la présence ; les routes de commande existantes.
- Non-goal : le synoptique web, construit en E06 à partir de `GET /api/v1/scenarios` ; lancer un scénario à la main, le modifier par l'API, notifier un échec (E06) ; rejouer une phase (story 4).
- Livrables de test (E01-REQ-46 à 48) : requête Bruno, tests d'intégration et parcours Playwright pour chaque route ajoutée ou changée.

## Verification

| Case / ID | Input / Condition | Expected Observable Output | Check Method |
| --- | --- | --- | --- |
| E03-REQ-19, 55 | Fichier de la maison ; puis cible inconnue, volet visé, champ inconnu, heure à 02:30 | Six scénarios chargés ; démarrage refusé, fichier et ligne nommés | Test sur table, tests négatifs |
| E03-REQ-20, 30 | Début de la Soirée, Présents, puis Absents | TV G. au niveau déclaré et TV D. allumée ; aucune commande | Test citant `Scene_3_Soiree.lua` |
| E03-REQ-21, 30 | 21 décembre et 21 juin, minute par minute | Une extinction 30 min après le lever, à 2 min près | Test citant `Devices_Lampes.lua` |
| E03-REQ-56, 30 | Mardi 23 h puis samedi 23 h 59, Présents, puis Absents | Toutes les lumières éteintes dans les quatre cas | Test citant `Scene_4_Nuit.lua` |
| E03-REQ-22, 23, 30 | Nuit simulée, une lumière rallumée à 1 h 30 | Tout éteint à 1 h ; une seule lumière commandée à 3 h | Test citant `Devices_Lampes.lua` |
| E03-REQ-23 | Tout est déjà éteint à 3 h ; puis une lumière murale injoignable | Aucune commande, `valeur: 0` ; « coupée au mur », sans échec | Test |
| E03-REQ-24, 25 | Départ, puis retours à 15 h, 21 h, 0 h 45 et 1 h 30 | Extinction ; lampes allumées à 21 h et 0 h 45 seulement, éteintes à 1 h | Test citant `Devices_Lampes.lua` |
| E03-REQ-26 | Lampe à 60 % à 21 h | Aucune commande avant 23 h | Test |
| E03-REQ-27 | Horloge non synchronisée ; départ | Aucun scénario horaire ; extinction au départ exécutée | Test |
| E03-REQ-28 | Une lumière sans accusé sur sept | Six éteintes, scénario `echec`, membre nommé au journal | Intégration, faux deCONZ |
| E03-REQ-29 | Exécution, conditions fausses | Une ligne `scenario` chacune, avec heure prévue et heure réelle | Test de contrat |
| E03-REQ-50, 57 | Lecture des scénarios à midi | Six scénarios avec leur définition, prochaine heure et dernier résultat ; `phases` vide si la phase est inconnue | Intégration, Bruno, Playwright |
| E03-REQ-51, 52 | Administrateur : « inactif », redémarrage, heure atteinte, puis « actif » | Choix conservé et journalisé ; rien ne part ; aucune relance à la réactivation | Intégration, Bruno, Playwright |
| E03-REQ-53 | Jeton « enfant » ; valeur « non » ; identifiant inconnu | 403 ; 422 ; 404 ; état inchangé, refus au journal | Test négatif |
| E03-REQ-54 | Hub arrêté de 0 h 55 à 1 h 05 | Aucune commande, une ligne `manque` ; extinction à 3 h | Test d'intégration |
| INV-1, 11 | Pile sans internet | Le départ éteint les lumières simulées | Playwright |

Verify: une semaine sans l'éclairage automatique de Domoticz : lampes allumées à la Soirée, tout éteint au départ, le matin, au début de la Nuit et à 1 h, puis vérifié à 3 h ; le journal donne l'heure prévue et l'heure réelle de chaque scénario.

## References

- parent — _bmad-output/initiative-nestor-ia/tickets/epic-scenarios-mode-presence/epic-scenarios-mode-presence.md, section Requirements
- architecture — _bmad-output/initiative-nestor-ia/tickets/epic-scenarios-mode-presence/arch-epic-scenarios-mode-presence/arch-epic-scenarios-mode-presence.md, section Story 2 (AD-9 à AD-18)
- adr — docs/architecture/adr/0011-scenarios-declares-dans-la-configuration.md
- prd — _bmad-output/initiative-nestor-ia/prd-nestor-ia/prd-nestor-ia.md, sections Parcours (UJ-1, UJ-2, UJ-6), Décisions reportées et risques (OQ-2, OQ-13, OQ-15)

## Notes

- Conception relue par VinZ & Caro le 2026-12-23, corrections intégrées ; la fusion de la PR 86 vaut validation. Aucun code avant.
- Decision: 2026-12-23 (VinZ & Caro) — lampe TV G. à 20 % le soir ; retour entre 23 h et 1 h : lampes du salon allumées ; veilleuse de l'enfant éteinte à 1 h et à 3 h.
- Decision: 2026-12-23 (VinZ & Caro) — tout s'éteint au début de la Nuit (23 h ou 23 h 59), présents ou absents, comme dans Domoticz ; de nouveau à 1 h quoi qu'il en soit ; vérification à 3 h.
