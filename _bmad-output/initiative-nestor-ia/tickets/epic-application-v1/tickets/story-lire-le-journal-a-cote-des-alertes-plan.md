---
title: 'Journal du hub à côté des alertes'
type: feature
ticket: '10'
created: '2026-12-25'
status: done
baseline_revision: '8453098'
route: full
route_source: auto
risk: low
context: [_bmad-output/initiative-nestor-ia/tickets/epic-application-v1/arch-epic-application-v1/arch-epic-application-v1.md, _bmad-output/initiative-nestor-ia/tickets/epic-application-v1/ux-epic-application-v1/EXPERIENCE.md, docs/hub/api.md]
---

## Intent

**Traces:** E06-REQ-97 à E06-REQ-100 ; INV-3, INV-6 ; OKR-5. Conception validée par VinZ & Caro (carte du 25/12/2026).

**Problem:** le journal du hub n'est montré nulle part, et il est fermé à distance alors que le site web passe par AWS.

**Approach:** ouvrir `GET /journal` sous l'interrupteur des vues techniques, sans adresse ni compte, et l'afficher en phrases à droite des alertes.

## Code Map

- `composants/hub/internal/api/journal.go` : alias de l'auteur, masquage à distance.
- `composants/app/src/domaine/journal.ts` : phrases, regroupement, filtres.
- `composants/app/src/ui/Journal.tsx`, `app/alertes.tsx` : panneau de droite.
- `composants/app/src/donnees/technique.ts` : condition commune avec l'onglet État, sortie de `app/etat.tsx`.

## Vérification de conception

- Archify, avant et après : 0 erreur, 0 arête non déclarée, 7 modules hors diagramme. Aucun écart nouveau.
- `erd-modele` : inchangé, `auteur.alias` est calculé à la lecture.
- Graphe mis à jour.

## Verification

- Go : `internal/api`, `internal/integration` (mode interne), `cmd`, `commandes`, `distant`, `journal` réussis.
- Application : types et tests unitaires réussis.
- Playwright, sur une maison simulée lancée sans Docker : `application-journal`, `-profils`, `-web`, `-distante`, `-laisser-ouvert` réussis. La pile Docker complète tourne dans la CI.
- Recette : essai fait par VinZ & Caro le 25/12/2026 sur le site, hub du Pi à jour : « Je vois le journal ».
