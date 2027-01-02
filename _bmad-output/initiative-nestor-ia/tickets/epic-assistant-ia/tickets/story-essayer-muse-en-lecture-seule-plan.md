---
title: 'Essayer Muse en lecture seule'
type: feature
ticket: '4'
created: '2027-01-01'
status: built
baseline_revision: '6a9dfa7'
route: 'full'
route_source: 'auto'
risk: 'medium'
review: 'quick'
review_source: 'auto'
lenses_ran: ['quick', 'ecart-conception']
review_loop_iteration: 0
context:
  - '_bmad-output/initiative-nestor-ia/tickets/epic-assistant-ia/tickets/story-essayer-muse-en-lecture-seule.md'
  - '_bmad-output/initiative-nestor-ia/tickets/epic-assistant-ia/arch-epic-essai-muse/arch-epic-essai-muse.md'
---

<frozen-after-approval reason="human-owned intent — do not modify unless human renegotiates">

## Intent

**Traces:** E09-REQ-14 à E09-REQ-19, INV-2, INV-3, INV-4, INV-6, OKR-6

**Problem:** VinZ & Caro veulent savoir si Muse, dans WhatsApp, peut répondre sur la maison, avant de construire Signal et Claude Haiku.

**Approach:** Une fonction AWS sert un MCP à un seul outil de lecture, derrière sa propre API et un client Cognito réservé (conception E09 AD-13 à AD-20, validée le 01/01/2027).

## Boundaries & Constraints

**Always:** un seul chemin lu dans le hub, `GET /api/v1/maison` ; liste de champs admis ; compte du groupe des adultes ; une trace par lecture, sans la question ni la réponse.

**Never:** commande ; électricité, humidité, présence, mode, état technique, alerte « maison vide » ; changement du hub, de l'application ou de leur API.

</frozen-after-approval>

## Code Map

- `composants/cloud/internal/muse/` -- porte MCP, filtre, tests
- `composants/cloud/internal/api/api.go` -- `Admis` et `Lire`, pour une fonction autre que le relais
- `composants/cloud/cmd/mcp/` -- la fonction Lambda
- `deploy/aws/distant.yaml` -- client, API, fonction et rôle, sous la condition `MuseActif`
- `.github/workflows/hub.yml` -- variable `NESTOR_IA_MUSE`, construction, résumé

## Tasks & Acceptance

**Execution:**
- [x] Porte MCP et filtre, avec leurs tests
- [x] Fonction Lambda et partie AWS, coupées par défaut
- [x] Workflow et documentation de déploiement
- [ ] Activation par VinZ & Caro, puis connexion réelle de Muse
- [ ] Une semaine d'essai

## Implementation Notes

- `/mcp` accepte toute méthode : la fonction répond 405 à GET et DELETE, attendu d'un serveur MCP sans session.
- Le droit `nestor-ia/lire` reste déclaré sans Muse : le retirer en même temps que son client pourrait bloquer la mise à jour de la pile.
- Une lumière coupée à l'interrupteur est signalée comme telle, pour que Muse n'y voie pas une panne.

## Vérification de conception

- `composants/hub` n'est pas modifié : aucun écart possible au diagramme du hub ni au modèle de données.
- `docs/graphify/` mis à jour.
- Modèle AWS traduit avec l'interrupteur à « oui » : toutes les ressources de Muse portent la condition, et l'API de l'application n'en contient aucune.

## Verification

- `go test -race ./...` dans `composants/cloud`, avec le client du SDK MCP officiel.
- `cfn-lint` sur `distant.yaml` et traduction SAM.
- Reste à prouver en réel : la connexion de Muse à Cognito, et la réponse dans WhatsApp.

### Rôle plafonné, côté hub (02/01/2027)

Contrôle d'écart Archify sur `composants/hub` : 0 arête non déclarée, aucun module ajouté (8 modules non cartographiés, tous antérieurs).
