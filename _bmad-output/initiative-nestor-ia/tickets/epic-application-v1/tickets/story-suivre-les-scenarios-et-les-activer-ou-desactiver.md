---
id: 8
type: story
title: "Suivre les scénarios et les activer ou désactiver"
parent: epic-application-v1
covers: [E06-REQ-32, E06-REQ-38, E06-REQ-39, E06-REQ-57, E06-REQ-58, E06-REQ-59]
okrs: [OKR-4]
invariants: [INV-3, INV-6]
context: [_bmad-output/initiative-nestor-ia/tickets/epic-application-v1/epic-application-v1.md, _bmad-output/initiative-nestor-ia/tickets/epic-application-v1/arch-epic-application-v1/arch-epic-application-v1.md, _bmad-output/initiative-nestor-ia/tickets/epic-application-v1/ux-epic-application-v1/EXPERIENCE.md, docs/hub/api.md, docs/hub/modele-donnees.md]
after: [1, 3, "3.2"]
refined: true
hitl: false
risk: low
---

# Suivre les scénarios et les activer ou désactiver

> **Conception validée par VinZ & Caro le 25/12/2026**, pour le web et la tablette. Le build attend leur demande.

## Description

Un administrateur ouvre l'écran « Scénarios » de la version web, sur un ordinateur ou sur la tablette. Il voit les cinq phases du jour, les scénarios de chacune, ce qui s'est passé et ce qui vient. Il touche un scénario pour lire son détail, le désactiver ou le réactiver.

## Requirements

- **E06-REQ-32 — Synoptique des scénarios :** L'application web shall montrer sur un même écran les phases du jour, les scénarios et les actions de chacun.
- **E06-REQ-38 — Suivre un scénario :** L'application shall afficher pour chaque scénario son état, son prochain déclenchement et le résultat du dernier.
- **E06-REQ-39 — Activer ou désactiver :** WHEN un administrateur active ou désactive un scénario, l'application shall l'enregistrer par le hub et afficher l'état confirmé.
- **E06-REQ-57 — Désactivation visible :** WHILE au moins un scénario est désactivé, l'écran des scénarios shall afficher leur nombre dans son bandeau.
- **E06-REQ-58 — Scénario non reconnu :** IF l'application ne reconnaît pas une partie d'un scénario, THEN l'application shall la signaler et permettre de le désactiver.
- **E06-REQ-59 — Phase inconnue :** WHILE la phase est inconnue, l'application shall lister les scénarios sans heure et dire que les horaires sont suspendus.

## Invariants & Boundaries

- Binding invariants : `INV-3` (identité obligatoire), `INV-6` (journal complet)
- Must not change : le hub, l'API, `config/` et `openapi.yaml`. La fusion ne met pas le Pi à jour.
- Must not change : les écrans Maison, Alertes et Réglages.
- ~~Non-goal : l'onglet « Scénarios » dans l'application du téléphone (APK).~~ Ajouté le 25/12/2026.
- Non-goal : lancer un scénario à la main, le modifier, ou le désactiver pour une durée.
- Non-goal : historique des déclenchements au-delà du dernier ; le journal reste fermé à distance (E05 AD-20).
- Touch point : volets et chauffage automatiques (story 3.4, PR 108) ; l'écran les affiche dès leur mise en service.

## Verification

| Case / ID | Input / Condition | Expected Observable Output | Check Method |
| --- | --- | --- | --- |
| E06-REQ-32 | Ouverture de l'écran | Cinq phases avec leur heure, phase en cours marquée, chaque scénario une seule fois, noms des équipements | Playwright ; test unitaire avec les 11 scénarios de la maison |
| E06-REQ-38 | Scénario réussi, en échec, manqué, non lancé, à venir | Cinq textes différents, en toutes lettres | Test unitaire |
| E06-REQ-38 | Dimanche à 20 h, Petit matin plus tôt le lundi | Le scénario du Petit matin reste « Fait » | Test unitaire |
| E06-REQ-39 | Désactiver, puis réactiver | État confirmé par le hub ; demande au journal avec son auteur | Playwright, en local et à distance |
| E06-REQ-39 | Hub absent, réponse perdue, compte non administrateur | État relu, phrase de refus, aucun second envoi | Playwright |
| E06-REQ-57 | Un scénario désactivé | « 1 scénario désactivé » dans le bandeau | Playwright |
| E06-REQ-58 | Action d'un type inconnu | Scénario affiché, « Action non reconnue », désactivation possible | Test unitaire |
| E06-REQ-59 | `phases` vide | Liste sans heure et phrase d'explication | Test unitaire |
| AD-34 | Autre onglet affiché | Aucune lecture de `/scenarios` | Playwright |

Verify: à distance, « Extinction de 1 h » désactivée ne part pas à 1 h, son résultat du jour précédent reste affiché ; réactivée, elle montre son prochain déclenchement, puis « Fait » le lendemain.

## References

- parent — _bmad-output/initiative-nestor-ia/tickets/epic-application-v1/epic-application-v1.md, section Requirements
- conception — _bmad-output/initiative-nestor-ia/tickets/epic-application-v1/arch-epic-application-v1/arch-epic-application-v1.md, section Story 8 (AD-31 à AD-35)
- ergonomie — _bmad-output/initiative-nestor-ia/tickets/epic-application-v1/ux-epic-application-v1/EXPERIENCE.md, section Écran des scénarios
- moteur — _bmad-output/initiative-nestor-ia/tickets/epic-scenarios-mode-presence/arch-epic-scenarios-mode-presence/arch-epic-scenarios-mode-presence.md, AD-9 à AD-25

## Notes

- Decision: 2026-12-23 (VinZ & Caro) — « un synoptique clair dans l'IHM web, des scénarios, des phases et des actions correspondantes afin de pouvoir suivre et/ou activer/désactiver un scénario ».
- Decision: 2026-12-25 (VinZ & Caro) — conception validée ; écran sur le web et la tablette seulement, pas dans l'application du téléphone.
- Assumption: risque ramené de moyen à faible, car le hub ne change pas.
- Decision: 2026-12-25 (VinZ & Caro), après essai — délai à côté de l'heure, à venir comme passé ; cartes aérées, actions en liste ; « Aussi au retour » à part ; état en pastille de couleur ; voile du détail sur tout l'écran.
- Decision: 2026-12-25 (VinZ & Caro), après livraison — l'onglet « Scénarios » est aussi dans l'application du téléphone ; annule le non-goal sur l'APK.
- Decision: 2026-12-27 (VinZ & Caro) — les cartes montrent les actions réalisées et prévues, « Aucune action » sinon ; le détail garde la règle. Conception : arch-epic E03, Story 6 (AD-51 à 53).
