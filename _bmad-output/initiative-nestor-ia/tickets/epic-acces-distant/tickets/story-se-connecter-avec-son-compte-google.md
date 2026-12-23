---
id: 2
type: story
title: "Se connecter avec son compte Google"
parent: epic-acces-distant
covers: [E05-REQ-20, E05-REQ-21, E05-REQ-22]
okrs: []
invariants: [INV-3, INV-6]
context: [_bmad-output/initiative-nestor-ia/tickets/epic-acces-distant/epic-acces-distant.md, _bmad-output/initiative-nestor-ia/tickets/epic-acces-distant/arch-epic-acces-distant/arch-epic-acces-distant.md, docs/architecture/adr/0005-jetons-identite-emis-par-le-hub.md, docs/architecture/adr/0013-connexion-google-comptes-rattaches.md, docs/hub/api.md, docs/exploitation/deploiement.md, deploy/aws/distant.yaml, deploy/aws/amorce.yaml]
after: [1]
refined: true
hitl: true
risk: medium
---

# Se connecter avec son compte Google

> Conception validée par VinZ & Caro le 23/12/2026. À construire après la fusion de la PR 83.

## Description

Les deux administrateurs se connectent à l'accès distant avec leur compte Google, et le journal montre toujours la même personne. Une personne crée l'identifiant d'application chez Google.

## Requirements

- **E05-REQ-20 — Connexion Google :** WHEN un administrateur se connecte avec son compte Google, NestorIA shall lui donner accès sans mot de passe propre à NestorIA.
- **E05-REQ-21 — Compte Google inconnu :** IF un compte Google non déclaré se connecte, THEN NestorIA shall lui refuser tout accès.
- **E05-REQ-22 — Même personne :** Le journal shall montrer le même auteur quel que soit le moyen de connexion et le lieu de la commande.

## Invariants & Boundaries

- Binding invariants : `INV-3` (identité obligatoire), `INV-6` (journal complet)
- Must not change : l'API distante, les messages entre AWS et le hub, le code du hub.
- Must not change : le `sujet` du premier compte ; sa connexion par mot de passe, tant que Google n'est pas réglé.
- Must not change : l'accès local, qui ne dépend pas de Google.
- Must not change : les ressources AWS des autres projets du compte.
- Non-goal : écran de connexion (E06) ; pass invité (E07) ; révocation d'un téléphone (story 5) ; accès au calendrier Google (E10).

## Verification

| Case / ID | Input / Condition | Expected Observable Output | Check Method |
| --- | --- | --- | --- |
| E05-REQ-20 | Chaque administrateur se connecte avec Google | Jeton reçu sans mot de passe NestorIA ; une lumière s'allume | Requête Bruno à la recette |
| E05-REQ-20 | Google réglé, connexion par mot de passe | Refusée | Contrôle à la recette |
| E05-REQ-21 | Un troisième compte Google se connecte | Aucun jeton, aucun profil créé dans l'annuaire ; une ligne de refus, adresse masquée | Contrôle à la recette |
| E05-REQ-21 | Portier appelé avec chaque origine, dont une inconnue | Seule la création par un administrateur passe | Test unitaire |
| E05-REQ-21 | Compte sans le groupe `administrateurs` | 403 `role_insuffisant` | Test existant |
| E05-REQ-22 | Le premier compte commande par mot de passe avant le réglage de Google, puis par Google, puis en local | Trois lignes de journal avec le même `sujet` | Relecture du journal à la recette |
| AD-16 | Variable ou secret Google absent | Déploiement réussi, sans Google | `cfn-lint`, contrôle CI |
| AD-17 | Action de la CI sur un annuaire sans l'étiquette `projet: nestor-ia` | Refus | Simulateur de droits IAM, par une personne |
| AD-17 | Mise à jour de la pile en service | Même annuaire, mêmes comptes, même `sujet` | Contrôle à la recette |

Verify: sur le réseau mobile, chaque administrateur se connecte avec Google et commande une lumière ; un troisième compte Google n'obtient aucun jeton ; le journal du hub montre un seul `sujet` par personne.

## References

- parent — _bmad-output/initiative-nestor-ia/tickets/epic-acces-distant/epic-acces-distant.md, section Requirements
- architecture — _bmad-output/initiative-nestor-ia/tickets/epic-acces-distant/arch-epic-acces-distant/arch-epic-acces-distant.md, section Story 2 (AD-12 à AD-18)
- adr — docs/architecture/adr/0013-connexion-google-comptes-rattaches.md

## Notes

- Assumption: à construire après la fusion de la PR 83, qui modifie aussi `deploy/aws/amorce.yaml`.
- Decision: 2026-12-23 (VinZ & Caro) — Google seul, sans mot de passe de secours ; l'accès local n'en dépend pas (AD-15).
- Decision: 2026-12-23 (VinZ & Caro) — recette réussie avec un seul compte ; le second compte est enrôlé par QR code et Google en story 4, qui reprend sa part de E05-REQ-20 et 22.
