---
title: 'Vue Technique : la place prise dans MongoDB'
type: feature
ticket: '2'
created: '2027-01-01'
status: built
baseline_revision: '4883a5b'
route: oneshot
route_source: pinned
risk: low
review: quick
review_source: pinned
lenses_ran: [quick, ecart-conception]
review_loop_iteration: 0
context: [_bmad-output/initiative-nestor-ia/tickets/epic-application-v1/arch-epic-application-v1/arch-epic-application-v1.md]
---

<frozen-after-approval reason="human-owned intent — do not modify unless human renegotiates">

## Intent

**Traces:** E06-REQ-127 ; E06 AD-104 ; INV-1, INV-3.

**Problem:** le détail « Historique » de la vue Technique ne dit pas quelle place l'historique prend dans MongoDB.

**Approach:** le hub relève la place au plus une fois par heure et la donne avec les mesures techniques ; l'application la montre face aux 512 Mo offerts, avec le dernier envoi et les mesures en attente. Option « Place utilisée seulement » choisie par VinZ & Caro le 01/01/2027 : ni détail par collection, ni rythme.

</frozen-after-approval>

## Implementation Notes

Parcours court : un champ de plus sur une mesure existante, conception déjà validée. Unités en Mo de 1 048 576 octets, comme l'offre d'Atlas.

## Verification

- `cd composants/hub && go vet ./... && go test ./...`
- `cd composants/app && npm run api && npm run types && npm test`
- Parcours Playwright : en CI, dans la pile Docker sans internet.

## Vérification de conception

Aucun écart de conception : Archify avant et après, 0 erreur, 0 arête non déclarée, 8 modules non cartographiés (inchangé).
Graphe Graphify mis à jour ; `Base.Taille` n'a que `Mongo` et les deux bases simulées des tests comme implémentations.
Modèle de données : un champ de réponse d'API, rien de stocké ; `docs/hub/modele-donnees.md` complété.

## Review Triage Log

- medium, corrigé : la maquette liée à AD-104 montrait l'option non retenue ; remplacée par l'écran réel.
- low, corrigé : le test sur un vrai MongoDB passait avec les index seuls ; il compare à `dbStats`.
- low, corrigé : pendant la reprise du fichier, « Aucune mesure en attente » ; `enAttente` est alors absent.
