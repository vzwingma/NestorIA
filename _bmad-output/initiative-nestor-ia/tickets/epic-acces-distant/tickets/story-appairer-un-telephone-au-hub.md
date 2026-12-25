---
id: 4
type: story
title: "Appairer un téléphone au hub, en local et en HTTPS"
parent: epic-acces-distant
covers: [E05-REQ-26, E05-REQ-27, E05-REQ-28, E05-REQ-29, E05-REQ-30, E05-REQ-31, E05-REQ-41, E05-REQ-42, E05-REQ-50, E05-REQ-51, E05-REQ-52, E05-REQ-53, E05-REQ-54]
okrs: []
invariants: [INV-1, INV-3, INV-6]
context: [_bmad-output/initiative-nestor-ia/tickets/epic-acces-distant/epic-acces-distant.md, _bmad-output/initiative-nestor-ia/tickets/epic-acces-distant/arch-epic-acces-distant/arch-epic-acces-distant.md, docs/architecture/adr/0005-jetons-identite-emis-par-le-hub.md, docs/architecture/adr/0021-role-porte-par-le-profil.md, docs/architecture/adr/0022-pass-invite-verifie-par-le-cloud-et-le-hub.md, docs/architecture/adr/0023-appairage-par-code-et-comptes-associes-sur-le-hub.md, docs/hub/api.md, docs/hub/modele-donnees.md, docs/exploitation/deploiement.md, deploy/aws/distant.yaml, deploy/aws/amorce.yaml]
after: [1, 2, 3, "6.9", "7.1"]
refined: true
hitl: true
risk: high
---

# Appairer un téléphone au hub, en local et en HTTPS

> **Conception validée par VinZ & Caro le 25/12/2026.**

## Description

Un téléphone appairé une fois pilote la maison en local et en HTTPS, même sans internet, et son accès se renouvelle seul. Le hub fournit le code que le web ou la tablette affiche en QR code. Un compte Google peut ensuite être associé depuis le téléphone, pour l'accès distant. Une personne met à jour la pile d'amorçage AWS et copie un certificat dans GitHub. Les écrans sont dans la story 4 d'E06.

## Requirements

E05-REQ-26 à 31, 41, 42 et 50 à 54, dans la [fiche de l'epic](../epic-acces-distant.md#requirements).

## Invariants & Boundaries

- Binding invariants : `INV-1` (local d'abord), `INV-3` (identité obligatoire), `INV-6` (journal complet)
- Must not change : l'application installée et ses accès provisoires, jusqu'à la livraison de la story 4 d'E06.
- Must not change : le premier compte Google et son `sujet` ; les invités et leurs pass ; la clé des jetons, hors de la sauvegarde.
- Non-goal : écrans et APK (story 4 d'E06) ; révocation et alerte de rejeu (story 5) ; accès local du site sur la tablette (story 3 d'E06, étape C).

## Verification

| Case / ID | Input / Condition | Expected Observable Output | Check Method |
| --- | --- | --- | --- |
| E05-REQ-26 | Compte connecté à distance, code demandé pour soi, échangé en local | Jeton du même profil | Test d'intégration |
| E05-REQ-27 | Internet coupé, code du Pi échangé en HTTPS | Jeton délivré ; une lampe commandée | Parcours dans la pile sans internet |
| E05-REQ-28 | Code réutilisé, vieux de 5 min 1 s, falsifié | `code_invalide`, aucun jeton | Test négatif |
| E05-REQ-29 | Connexion au port 8443 avec l'autorité NestorIA, puis sans elle | Acceptée, puis refusée par le client | Test d'intégration |
| E05-REQ-29 | Certificat de service à 29 jours de sa fin | Nouveau certificat servi sans redémarrage | Test unitaire |
| E05-REQ-30 | Jeton à 29 jours, puis à 31 jours de sa fin | Nouveau jeton, puis 204 | Test unitaire |
| E05-REQ-31 | Horloge non synchronisée | `horloge_non_synchronisee` pour un code et un échange ; un jeton existant marche | Test d'intégration |
| E05-REQ-41 | Code demandé par AWS, puis liste relue après l'échange | `attendu`, puis `relie` | Test d'intégration |
| E05-REQ-42 | Compte Google inconnu associé avec un ticket, puis commande distante | Même `sujet` au journal qu'en local | Test d'intégration, puis recette |
| E05-REQ-42 | Compte Google inconnu sans ticket en cours, ou hub muet | Refus du portier, aucun compte créé | Test unitaire, puis recette |
| E05-REQ-50 | Code demandé pour un autre profil par un `utilisateur` | 403 `role_insuffisant` | Test négatif |
| E05-REQ-51 | Jeton de téléphone présenté en HTTP | `https_obligatoire`, rien d'exécuté | Test négatif |
| E05-REQ-52 | Réponse du renouvellement perdue, ancien jeton réutilisé | Requête acceptée, nouveau renouvellement possible | Test unitaire |
| E05-REQ-53 | Compte sans profil sur chaque route distante | `compte_sans_profil` | Test d'intégration |
| E05-REQ-54 | Liste lue par chaque rôle | Administrateur seulement ; ni code ni jeton | Test d'intégration |
| AD-50 | Échange ou renouvellement par le canal distant | `hors_perimetre_distant` | Test négatif |

Verify: internet coupé, un client appairé par code commande une lumière en HTTPS ; le même code est refusé ensuite ; un second compte Google associé depuis son téléphone commande en 4G sous le même auteur.

## References

- parent — _bmad-output/initiative-nestor-ia/tickets/epic-acces-distant/epic-acces-distant.md, section Requirements
- conception — _bmad-output/initiative-nestor-ia/tickets/epic-acces-distant/arch-epic-acces-distant/arch-epic-acces-distant.md, section Story 4 (AD-50 à AD-57)
- adr — docs/architecture/adr/0023-appairage-par-code-et-comptes-associes-sur-le-hub.md

## Notes

- Decision: 2026-12-23 (VinZ & Caro) — QR code affiché par le web ou la tablette, puis compte Google proposé ; le second compte s'enrôle ainsi.
- Decision: 2026-12-25 (VinZ & Caro) — conception validée ; compte Google associé depuis le téléphone (AD-55) ; la tablette a son propre profil, administrateur (AD-56).
- Assumption: Android admet l'autorité privée pour une adresse IP ; à prouver avant le reste du build.
