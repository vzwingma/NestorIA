---
id: 3
type: story
title: "Être alerté d'une ouverture oubliée"
parent: epic-scenarios-mode-presence
covers: [E03-REQ-30, E03-REQ-31, E03-REQ-32, E03-REQ-33, E03-REQ-34, E03-REQ-70, E03-REQ-71, E03-REQ-72, E03-REQ-73, E03-REQ-74, E03-REQ-75, E03-REQ-76, E03-REQ-77, E03-REQ-78]
okrs: [OKR-1]
invariants: [INV-1, INV-3, INV-6, INV-11]
context: [_bmad-output/initiative-nestor-ia/tickets/epic-scenarios-mode-presence/epic-scenarios-mode-presence.md, _bmad-output/initiative-nestor-ia/tickets/epic-scenarios-mode-presence/arch-epic-scenarios-mode-presence/arch-epic-scenarios-mode-presence.md]
after: ["1.3", "1.5"]
refined: true
hitl: false
risk: medium
---

# Être alerté d'une ouverture oubliée

## Description

La porte d'entrée, un balcon ou la fenêtre de la chambre de l'enfant reste ouvert : le hub ouvre une alerte, la rappelle deux fois, puis se tait. Un administrateur peut choisir « laisser ouvert » pour arrêter les rappels ; la fermeture résout l'alerte. L'alerte se lit dans l'application et dans l'API ; la notification sur le téléphone et le bouton viennent avec E06 (stories 5 et 6).

## Requirements

- **E03-REQ-30 (OKR-1) — Parité tracée :** WHEN le hub reproduit un script dzVents, la suite de tests shall contenir un test qui cite ce script.
- **E03-REQ-31 — Ouverture oubliée :** IF une ouverture surveillée reste ouverte pendant son délai déclaré, THEN le hub shall ouvrir une alerte.
- **E03-REQ-32 — Rappels espacés :** WHILE l'ouverture reste ouverte, le hub shall émettre un rappel à chaque délai de rappel déclaré, puis cesser.
- **E03-REQ-33 — Laisser ouvert :** WHEN un administrateur demande « laisser ouvert », le hub shall arrêter les rappels de cette ouverture.
- **E03-REQ-34 — Fermeture :** WHEN l'ouverture se ferme, le hub shall passer l'alerte à résolue.
- **E03-REQ-70 — Ouvertures déclarées :** Le hub shall charger les ouvertures surveillées et leurs délais depuis un fichier de configuration versionné.
- **E03-REQ-71 — Droit de laisser ouvert :** IF une personne qui n'est pas administrateur demande « laisser ouvert », THEN le hub shall refuser la demande.
- **E03-REQ-72 — Journal de « laisser ouvert » :** WHEN le hub traite une demande « laisser ouvert », le hub shall journaliser l'heure, l'auteur, l'origine et le résultat.
- **E03-REQ-73 — Reprise au redémarrage :** WHEN le hub redémarre, le hub shall reprendre l'alerte et l'arrêt des rappels, sans émettre plus d'un rappel échu.
- **E03-REQ-74 — Capteur indisponible :** WHILE un capteur d'ouverture n'est pas disponible, le hub shall n'ouvrir, ne rappeler et ne résoudre aucune alerte d'ouverture oubliée pour lui.
- **E03-REQ-75 — Suivi publié :** Le hub shall publier, avec l'alerte, l'heure d'ouverture, le nombre de rappels, le prochain rappel et l'arrêt des rappels.
- **E03-REQ-76 — Alerte sans rappel :** IF « laisser ouvert » vise une alerte résolue ou d'un autre type, THEN le hub shall refuser la demande avec son motif.
- **E03-REQ-77 — Délais invalides :** IF une ouverture déclarée est invalide, THEN le hub shall refuser de démarrer en nommant le fichier, la ligne et l'erreur.
- **E03-REQ-78 — Nouvelle ouverture :** WHEN une ouverture se rouvre après une fermeture, le hub shall la surveiller à nouveau depuis le début.

## Invariants & Boundaries

- Binding invariants : `INV-1` (local d'abord), `INV-3` (identité obligatoire), `INV-6` (journal complet), `INV-11` (règles déterministes)
- Must not change : les autres types d'alerte et leur forme ; `scenarios.yaml` et le moteur de scénarios ; la supervision des capteurs (pile, silence, lien).
- Must not change : aucun équipement n'est commandé.
- Non-goal : notification et écran (E06) ; coupure de `Devices_Ouvertures.lua` dans Domoticz (AD-46) ; message à chaque ouverture maison vide (story 5) ; règle propre à la nuit ; reprise des rappels après « laisser ouvert ».
- Livrables de test (E01-REQ-46 à 48) : requête Bruno, test d'intégration et parcours Playwright pour la route nouvelle et pour `GET /api/v1/alertes`.

## Verification

| Case / ID | Input / Condition | Expected Observable Output | Check Method |
| --- | --- | --- | --- |
| E03-REQ-31, 30 | Porte ouverte 29 s, puis 30 s | Aucune alerte ; une alerte `ouverture_oubliee` | Test citant `Devices_Ouvertures.lua` |
| E03-REQ-32 | Porte ouverte 24 h | Rappels à 5 et 30 min, aucun autre ; `nombre` à 2 | Test |
| E03-REQ-33, 72 | « Laisser ouvert » à 2 min, deux fois | 200 deux fois, `arretesLe` identique ; aucun rappel ; deux lignes `laisser_ouvert` | Intégration, Bruno, Playwright |
| E03-REQ-34 | Fermeture avec, puis sans arrêt des rappels | Alerte résolue dans les deux cas | Test, Playwright |
| E03-REQ-78, 30 | Ouverte 20 s, fermée 2 s, ouverte 20 s ; puis ouverte 30 s | Aucune alerte ; une alerte, sans rappel déjà compté | Test citant `Devices_Ouvertures.lua` |
| E03-REQ-70 | Deux ouvertures aux délais différents ; un capteur non déclaré | Chacune à son délai ; rien | Test |
| E03-REQ-71 | Rôle `enfant` ; sans jeton | 403 `role_insuffisant`, journalisé ; 401 | Test négatif |
| E03-REQ-73 | Redémarrage : rappels arrêtés ; puis deux rappels échus ; puis heure non sûre | Aucun rappel ; un seul rappel, `nombre` à 2 ; rappel émis à la synchronisation | Test |
| E03-REQ-73 | Ouverture retirée de la configuration, alerte ouverte | Alerte résolue au démarrage | Test |
| E03-REQ-74 | Capteur perdu à 20 s, revenu ouvert, puis revenu fermé | Aucune alerte pendant la perte ; alerte au retour ; alerte résolue | Test |
| E03-REQ-75 | Lecture de `/alertes` et `/maison` avant et après un rappel | `depuis`, `nombre`, `dernierLe`, `prochainLe` conformes ; champs absents des autres types | Test de contrat |
| E03-REQ-76 | Alerte résolue ; alerte `pile_faible` ; identifiant inconnu ; valeur `actifs` | 409 `alerte_resolue` ; 422 `sans_rappel` ; 404 ; 422 `valeur_invalide` | Tests négatifs |
| E03-REQ-77 | Équipement inconnu, d'un autre type ou en double ; rappel avant l'alerte ; 6 rappels | Démarrage refusé, fichier et ligne nommés | Tests négatifs |
| AD-41 | L'heure recule de 1 h, puis avance de 1 h, porte ouverte | Aucun effet sur l'alerte ni les rappels | Test |
| AD-41 | Imports du paquet `ouvertures` | Seulement `modele` et `alertes` | Test d'architecture |
| AD-45 | Journal non inscriptible | 503, les rappels continuent | Test négatif |
| INV-1, 11 | Pile sans internet, capteur simulé laissé ouvert | Alerte puis rappel visibles dans l'API | Playwright |

Verify: la porte reste ouverte : alerte à 30 s, rappels à 5 et 30 minutes ; « laisser ouvert » arrête les rappels ; la fermeture résout l'alerte ; tout reprend après un redémarrage.

## References

- parent — _bmad-output/initiative-nestor-ia/tickets/epic-scenarios-mode-presence/epic-scenarios-mode-presence.md, section Requirements
- architecture — _bmad-output/initiative-nestor-ia/tickets/epic-scenarios-mode-presence/arch-epic-scenarios-mode-presence/arch-epic-scenarios-mode-presence.md, section Story 3 (AD-40 à AD-46)
- prd — _bmad-output/initiative-nestor-ia/prd-nestor-ia/prd-nestor-ia.md, parcours UJ-4, OQ-15
- existant — https://github.com/vzwingma/domotique/blob/master/domoticz/scripts/dzVents/Devices_Ouvertures.lua

## Notes

- Decision: 2026-12-19 (VinZ & Caro, OQ-15) — trois signaux, 30 s, 5 min et 30 min, puis arrêt, avec « laisser ouvert ».
- Decision: 2026-12-24 (VinZ & Caro) — balcons et fenêtre de l'enfant : 15 min, 45 min et 2 h. La porte garde 30 s, 5 min et 30 min.
- Decision: 2026-12-25 (VinZ & Caro) — présents, seuls les oublis préviennent. Maison vide, chaque ouverture et fermeture prévient : story 5 (E03-REQ-79).
- La fusion de la PR vaut validation de la conception ; aucun code avant.
