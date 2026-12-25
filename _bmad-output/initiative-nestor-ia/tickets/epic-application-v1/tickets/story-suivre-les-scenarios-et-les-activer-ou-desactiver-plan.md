---
title: 'Suivre les scénarios et les activer ou désactiver'
type: feature
ticket: '8'
created: '2026-12-24'
status: done
baseline_revision: '3eaa9368760741051a4b6dea5f3866873cda2872'
route: full
route_source: auto
risk: low
review: quick
review_source: pinned
lenses_ran: [quick, ecart-conception]
review_loop_iteration: 0
context:
  - _bmad-output/initiative-nestor-ia/tickets/epic-application-v1/tickets/story-suivre-les-scenarios-et-les-activer-ou-desactiver.md
  - _bmad-output/initiative-nestor-ia/tickets/epic-application-v1/arch-epic-application-v1/arch-epic-application-v1.md
  - _bmad-output/initiative-nestor-ia/tickets/epic-application-v1/ux-epic-application-v1/EXPERIENCE.md
---

<frozen-after-approval reason="human-owned intent — do not modify unless human renegotiates">

## Intent

**Traces:** E06-REQ-32, E06-REQ-38, E06-REQ-39, E06-REQ-57, E06-REQ-58, E06-REQ-59, INV-3, INV-6, OKR-4

**Problem:** Les scénarios ne se voient et ne se désactivent qu'à travers l'API du hub.

**Approach:** Un onglet « Scénarios » dans la version web seulement, sur les deux routes existantes (AD-31 à AD-35).

## Boundaries & Constraints

**Always:** `INV-3` (identité obligatoire), `INV-6` (journal complet). Aucune condition évaluée ni horaire calculé par l'application (AD-31). Pas d'affichage anticipé ni de nouvel envoi automatique (AD-35).

**Never:** toucher au hub, à `openapi.yaml`, à `config/` ; l'onglet dans l'APK ; lancement manuel, historique, désactivation temporaire.

## I/O & Edge-Case Matrix

| ID | Scenario | Input / State | Expected Output / Behavior | Error Handling |
|----|----------|--------------|---------------------------|----------------|
| E06-REQ-32 | Synoptique | Phases connues | Cinq colonnes, chaque scénario une seule fois, noms des équipements | — |
| E06-REQ-38 | États | Réussi, échec, manqué, non lancé, à venir | Cinq textes différents | — |
| E06-REQ-38 | Lundi plus tôt | Dimanche 20 h, `prochaine` du Petit matin hors cycle | Reste « Fait » | — |
| E06-REQ-39 | Choix refusé | Hub absent, réponse perdue, 403 | État relu, phrase, aucun second envoi | Message |
| E06-REQ-57 | Désactivé | 1 inactif | « 1 scénario désactivé » | — |
| E06-REQ-58 | Inconnu | Action d'un type inconnu | « Action non reconnue », bouton présent | — |
| E06-REQ-59 | Phase inconnue | `phases` vide | Liste sans heure, phrase | — |

</frozen-after-approval>

## Code Map

- `composants/app/app/_layout.tsx` -- `ONGLETS` ; ajouter « Scénarios » avant Réglages, web seulement. Les stories 6.2 et 6.6, en cours ailleurs, ajoutent aussi des onglets : changement minimal.
- `composants/app/src/donnees/maison.tsx` -- `ecrire` (attente, message, refus), `lireRoute`, `periode` ; ajouter la lecture et le choix d'état.
- `composants/app/src/domaine/affichage.ts` -- `nomPhase`, `heure`, `pluriel`, `estLumiere` ; `domaine/refus.ts` couvre déjà 403 et réponse perdue.
- `composants/app/src/ui/base.tsx` (`Feuille`, `Bouton`, `Icone`), `ui/ecran.ts` (`ecranLarge`), `theme.ts` (`phases`).
- `composants/app/src/api/schema.d.ts` -- `Scenario` sans les champs de la 3.4 (PR 108) : type local complémentaire.
- `tests/playwright/tests/application-web.spec.ts`, `application-distante.spec.ts`, `relais.mjs` -- parcours web.

## Tasks & Acceptance

**Execution:**
- [x] `composants/app/src/domaine/scenarios.ts` -- place (AD-32), état (AD-33), textes des déclencheurs, conditions et actions, vocabulaire inconnu.
- [x] `composants/app/tests/scenarios.test.ts` -- la matrice, cas par cas.
- [x] `composants/app/src/donnees/maison.tsx` -- `lireScenarios`, `choisirEtat`.
- [x] `composants/app/app/scenarios.tsx` -- bandeau, cinq colonnes, « Quand quelque chose change », détail, estompage (40 %, sauf échec, aucun si phase inconnue).
- [x] `composants/app/app/_layout.tsx` -- onglet web.
- [x] `tests/playwright/tests/application-web.spec.ts`, `application-distante.spec.ts` -- désactiver et réactiver, refus, bandeau, aucune lecture hors de l'onglet.
- [x] `composants/app/README.md` -- l'écran.

**Acceptance Criteria:**
- AD-34: WHILE un autre onglet est affiché, the application shall ne pas lire `/scenarios`.
- AD-34: WHILE l'écran est affiché, the application shall relire toutes les 30 s, 60 s à distance après 10 minutes sans geste.
- AD-31: the PR shall ne modifier aucun fichier de `CHEMINS_PUBLICATION`.
- E06-REQ-39: WHEN une carte est touchée, the application shall ouvrir son détail sans rien changer.

## Implementation Notes

- Développé directement, sans sous-agent. Parcours joués en local contre un hub simulé : seuls ceux de la story (les autres demandent Mosquitto, joués par la CI).
- Identifiant de test `bandeau-scenarios` : `bandeau` existe déjà sur l'écran Maison, qui reste monté.

## Plan Change Log

## Review Triage Log

Revue rapide, 25/12/2026 : 0 haut, 3 moyens, 6 bas, 0 faux.

| Constat | Verdict | Suite |
| --- | --- | --- |
| Heures affichées quand la phase est inconnue | low | corrigé |
| Bouton débloqué avant la relecture ; échec de relecture muet | medium | corrigé |
| Maison injoignable sans cause ni reprise | medium | corrigé (cause, Google, Réessayer) |
| Valeur inconnue d'une condition ou d'une variante non signalée | low | corrigé |
| Détail sans défilement | low | corrigé |
| Phase déplacée après un changement de mode : « Fait » perdu (AD-33) | medium | reporté (deferred-work) |
| Test sans les 11 scénarios réels (la 3.4 n'est pas fusionnée) | low | rejeté : cas couverts un par un |
| Parcours : AD-34 après avoir quitté l'onglet | low | ajouté ; hub absent, réponse perdue et journal restent couverts par les parcours existants et `ecrire` |
| Graphe non mis à jour | low | corrigé |

## Vérification de conception

Aucun écart : le diff ne touche ni `composants/hub`, ni `config/`, ni le schéma ; le contrôle Archify du hub est donc identique à la base et n'a pas été relancé.
Graphe mis à jour ; les seuls appelants hors diff de `maison.tsx` sont les écrans, qui ne lisent aucun champ modifié.

Recette : essai fait par VinZ & Caro le 25/12/2026 sur le site publié, « la page scénario fonctionne ».

## Verification

**Commands:**
- `cd composants/app && npm test && npm run types && npm run web` -- expected: succès
- `npx playwright test application-web application-distante` contre un hub simulé local -- expected: succès

**Manual checks:**
- Captures de l'écran large et étroit, comparées aux maquettes.
