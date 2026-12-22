---
id: 1
type: story
title: "Connaître la phase de la journée et le mode du domicile"
parent: epic-scenarios-mode-presence
covers: [E03-REQ-01, E03-REQ-02, E03-REQ-03, E03-REQ-04, E03-REQ-05, E03-REQ-06, E03-REQ-07, E03-REQ-08, E03-REQ-09, E03-REQ-10, E03-REQ-11, E03-REQ-12, E03-REQ-13, E03-REQ-14, E03-REQ-15, E03-REQ-16, E03-REQ-17, E03-REQ-18, E03-REQ-47, E03-REQ-48, E03-REQ-49]
okrs: [OKR-1]
invariants: [INV-1, INV-3, INV-6, INV-11]
context: [_bmad-output/initiative-nestor-ia/tickets/epic-scenarios-mode-presence/epic-scenarios-mode-presence.md, _bmad-output/initiative-nestor-ia/tickets/epic-scenarios-mode-presence/arch-epic-scenarios-mode-presence/arch-epic-scenarios-mode-presence.md]
after: ["1.3"]
refined: false
hitl: true
risk: medium
---

# Connaître la phase de la journée et le mode du domicile

## Description

Le hub publie la phase en cours, la suivante, le mode du domicile et le réglage Été, qu'un administrateur choisit. Il reprend la planification des scènes, `Device_Mode_Domicile`, `Device_Label_Scene_Phase` et `JoursFeries_API`, sans commander d'équipement. Étape humaine : indiquer la position approximative de la maison dans Portainer.

## Requirements

- **E03-REQ-01 — Phase publiée :** Le hub shall publier la phase en cours : Petit matin, Réveil, Journée, Soirée ou Nuit.
- **E03-REQ-02 — Passage à l'heure :** WHEN l'heure locale atteint l'horaire déclaré d'une phase, le hub shall passer à cette phase sous 30 s.
- **E03-REQ-03 — Jours de repos :** WHILE le jour est un samedi, un dimanche ou un jour férié, le hub shall appliquer les horaires de repos.
- **E03-REQ-04 — Jours fériés :** Le hub shall déterminer les jours fériés de métropole sans accès à internet.
- **E03-REQ-47 — Fériés consultables :** Le hub shall publier la date et le nom des jours fériés de l'année demandée.
- **E03-REQ-05 — Soirée :** WHEN le coucher du soleil plus son décalage est atteint, au plus tard 15 minutes avant la Nuit, le hub shall passer à la Soirée.
- **E03-REQ-06 — Journée plus tardive :** WHILE le mode est Vacances ou l'Été est actif, le hub shall commencer la Journée à l'horaire déclaré pour ce cas.
- **E03-REQ-07 — Pas de retour en arrière :** WHEN le mode ou l'Été change, le hub shall ne pas revenir à une phase antérieure du même cycle.
- **E03-REQ-08 — Phase suivante :** Le hub shall publier la phase suivante et son heure prévue.
- **E03-REQ-09 — Redémarrage :** WHEN le hub redémarre, le hub shall publier la phase en cours sans envoyer de commande aux équipements.
- **E03-REQ-10 — Horloge non synchronisée :** WHILE l'horloge n'a pas été synchronisée depuis le démarrage, le hub shall publier la phase « inconnue ».
- **E03-REQ-11 — Changement d'heure :** Le hub shall appliquer les horaires en heure locale les deux jours de changement d'heure.
- **E03-REQ-12 — Horaires invalides :** IF les horaires déclarés sont invalides, THEN le hub shall refuser de démarrer en nommant l'erreur.
- **E03-REQ-13 — Mode publié :** Le hub shall publier un seul mode à la fois : Normal ou Vacances.
- **E03-REQ-48 — Été publié :** Le hub shall publier le réglage Été, actif ou inactif, indépendant du mode.
- **E03-REQ-14 — Choix du mode :** WHEN un administrateur choisit un mode, le hub shall l'appliquer et le publier.
- **E03-REQ-49 — Choix de l'Été :** WHEN un administrateur active ou désactive l'Été, le hub shall appliquer et publier ce réglage.
- **E03-REQ-15 — Rôle insuffisant :** IF une personne qui n'est pas administrateur change le mode ou l'Été, THEN le hub shall refuser la demande.
- **E03-REQ-16 — Valeur inconnue :** IF la valeur demandée pour le mode ou l'Été n'existe pas, THEN le hub shall refuser la demande avec son motif.
- **E03-REQ-17 — Journal du mode :** WHEN le hub traite une demande de mode ou d'Été, le hub shall journaliser l'heure, l'auteur, l'origine et le résultat.
- **E03-REQ-18 — Mode conservé :** WHEN le hub redémarre, le hub shall restaurer le dernier mode choisi et le réglage Été.

## Invariants & Boundaries

- Binding invariants : `INV-1` (local d'abord), `INV-3` (identité obligatoire), `INV-6` (journal complet), `INV-11` (règles déterministes)
- Must not change : aucun équipement n'est commandé, ni au changement de phase, ni au changement de mode ou d'Été. Domoticz garde son propre mode et ses scènes.
- Must not change : la présence, ses règles et ses alertes (story 1.3).
- Livrables de test (E01-REQ-46 à 48) : requête Bruno, tests d'intégration et parcours Playwright pour chaque route ajoutée ou changée.

## Verification

| Case / ID | Input / Condition | Expected Observable Output | Check Method |
| --- | --- | --- | --- |
| E03-REQ-01, 02 | Horloge simulée, un mardi ordinaire minute par minute | Cinq phases, chacune à son horaire déclaré | Test citant les scripts `Scene_*` |
| E03-REQ-03, 04 | Jeudi de l'Ascension 2027 (6 mai), samedi, dimanche | Horaires de repos | Test sur table |
| E03-REQ-04 | Onze fériés des années 2026 à 2030 | Dates du calendrier officiel | Test sur table |
| E03-REQ-47 | Fériés de 2027, puis de l'année 1900 | 11 dates nommées ; 422 | Intégration, Bruno, Playwright |
| E03-REQ-05 | 21 décembre 2026, 20 mars et 21 juin 2027 | Décalage de 0, 22 et 45 min, à 2 min près | Test sur table |
| E03-REQ-05 | Chaque jour de 2027, trois villes | Coucher à 2 min près des valeurs de référence | Test sur table |
| E03-REQ-05 | 21 juin 2027, position à la pointe de la Bretagne | Soirée à 22 h 45, puis Nuit à 23 h | Test |
| E03-REQ-06, 07 | Mardi 9 h, Été inactif puis actif | La Journée reste en cours | Test |
| E03-REQ-06 | Mardi 9 h, Été actif puis inactif | La Journée commence aussitôt | Test |
| E03-REQ-08 | Lecture des statuts à 12 h | Soirée annoncée avec son heure | Test de contrat |
| E03-REQ-09, 18 | Redémarrage en Vacances avec l'Été actif | Phase, mode et Été retrouvés ; aucun message vers les équipements | Test d'intégration |
| E03-REQ-10 | Horloge non synchronisée, puis synchronisée | « inconnue », puis la phase en cours | Test |
| E03-REQ-11 | 28 mars et 31 octobre 2027 | Horaires locaux respectés, une seule fois chacun | Test |
| E03-REQ-12 | Horaire illisible, ordre des phases faux | Démarrage refusé, fichier et ligne nommés | Test négatif |
| E03-REQ-13, 14, 17, 48, 49 | Administrateur : mode « vacances », puis Été « actif » | 200, les deux statuts cumulés, deux entrées au journal | Intégration, Bruno, Playwright |
| E03-REQ-15, 16 | Jeton « enfant » ; mode « ete », puis Été « oui » | 403 ; 422 ; mode et Été inchangés, refus au journal | Test négatif |

Verify: sur le Pi, la phase change aux horaires déclarés à 30 s près pendant deux jours, dont un jour de repos ; un administrateur passe en Vacances et active l'Été, et les deux survivent à un redémarrage.

## References

- parent — _bmad-output/initiative-nestor-ia/tickets/epic-scenarios-mode-presence/epic-scenarios-mode-presence.md, section Requirements
- architecture — _bmad-output/initiative-nestor-ia/tickets/epic-scenarios-mode-presence/arch-epic-scenarios-mode-presence/arch-epic-scenarios-mode-presence.md (AD-1 à AD-8)
- prd — _bmad-output/initiative-nestor-ia/prd-nestor-ia/prd-nestor-ia.md, sections Parcours (UJ-1, UJ-3, UJ-6), Décisions reportées et risques (OQ-4, OQ-13, OQ-15)

## Notes

- Assumption: conception et horaires proposés le 22/12/2026, à valider par VinZ & Caro avant tout code.
- Decision: 2026-12-22 (VinZ & Caro) — la Nuit commence à 23 h, ou 23 h 59 les jours de repos. L'extinction de 1 h et la vérification de 3 h concernent les lumières : story 2.
- Decision: 2026-12-22 (VinZ & Caro) — Soirée dès le coucher du soleil en hiver, 45 min après en été ; fériés calculés par le hub, et consultables.
- Decision: 2026-12-22 (VinZ & Caro) — l'Été est séparé du mode, et la phase « Préparation chauffage » devient « Petit matin ». Le Réveil commence à 7 h 45, ou 10 h les jours de repos.
- Assumption: la Journée commence à 10 h 20 les jours de repos, 20 minutes après le Réveil comme en semaine ; le nom « Petit matin » est une proposition.
