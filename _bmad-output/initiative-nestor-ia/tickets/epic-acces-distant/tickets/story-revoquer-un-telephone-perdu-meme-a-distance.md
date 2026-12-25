---
id: 5
type: story
title: "Révoquer un téléphone perdu, même à distance"
parent: epic-acces-distant
covers: [E05-REQ-32, E05-REQ-33, E05-REQ-34, E05-REQ-35, E05-REQ-60, E05-REQ-61, E05-REQ-62, E05-REQ-63, E05-REQ-64, E05-REQ-65, E05-REQ-66]
invariants: [INV-3, INV-6]
context: [_bmad-output/initiative-nestor-ia/tickets/epic-acces-distant/epic-acces-distant.md, _bmad-output/initiative-nestor-ia/tickets/epic-acces-distant/arch-epic-acces-distant/arch-epic-acces-distant.md, docs/architecture/adr/0024-le-hub-refuse-les-sessions-distantes.md, docs/architecture/adr/0005-jetons-identite-emis-par-le-hub.md, docs/hub/api.md, docs/hub/modele-donnees.md]
after: [1, 4]
refined: false
hitl: false
risk: high
---

# Révoquer un téléphone perdu, même à distance

> **Conception proposée le 25/12/2026, à valider par VinZ & Caro avant tout code.**

## Description

Un administrateur révoque un téléphone perdu, depuis la maison ou n'importe quel navigateur. Le hub refuse aussitôt ce téléphone, sur le Wi-Fi comme à distance, et ne lui envoie plus d'alerte. L'administrateur peut aussi fermer la session d'un navigateur ou suspendre une personne.

## Requirements

E05-REQ-32 à 35 et 60 à 66, dans la [fiche de l'epic](../epic-acces-distant.md#requirements).

## Invariants & Boundaries

- Binding invariants : `INV-3` (identité obligatoire), `INV-6` (journal complet)
- Must not change : l'accès des invités et leur retrait (E07) ; Cognito, le portier et les droits de la CI ; les rôles de `config/profils.yaml`.
- Non-goal : écrans et textes (story 4 d'E06) ; appairage, renouvellement et registre des téléphones (story 4) ; effacer à distance les données du téléphone ; demande gardée par AWS quand la maison est hors ligne (AD-66).

## Verification

| Case / ID | Input / Condition | Expected Observable Output | Check Method |
| --- | --- | --- | --- |
| E05-REQ-32 | Téléphone révoqué, puis commande sur le Wi-Fi | 401 `acces_revoque`, rien d'exécuté | Test d'intégration |
| E05-REQ-33, 60 | Téléphone révoqué par le canal distant, jeton Cognito encore valable | Requête distante suivante refusée | Test d'intégration |
| E05-REQ-34, 65 | Personne suspendue, puis rouverte | Téléphones et sessions refusés, nouvelle session refusée ; après réouverture, seule une nouvelle connexion passe | Test d'intégration |
| E05-REQ-34 | Suspension du dernier administrateur | 409 `dernier_administrateur` | Test négatif |
| E05-REQ-35 | Ancien jeton après l'usage du nouveau | Téléphone révoqué, alerte `jeton_rejoue` | Test d'intégration |
| E05-REQ-35 | Ancien jeton avant l'usage du nouveau | Accepté, aucune alerte | Test d'intégration |
| E05-REQ-61, 62 | Deux sessions d'une personne, l'une fermée | L'autre continue | Playwright, par l'API |
| E05-REQ-62 | Routes de révocation par un utilisateur, puis un invité | 403 `role_insuffisant` | Test négatif |
| E05-REQ-63 | Alerte ouverte après une révocation | Aucun envoi au téléphone révoqué | Test d'intégration, faux Firebase |
| E05-REQ-64 | Hub non connecté | 503 `hub_injoignable` ; téléphone inchangé au retour | Test de l'API distante |
| E05-REQ-66 | 100 requêtes d'un accès révoqué en une heure | Une ligne au journal | Test unitaire |
| AD-62 | Session liée au téléphone d'une autre personne | Refus | Test négatif |
| AD-64 | Restauration d'une sauvegarde antérieure à une révocation | Ancienne session refusée | Test d'intégration |
| AD-61 | Journaux d'AWS et du hub | Aucun `origin_jti` | Test |

Verify: un téléphone en 4G est révoqué depuis un ordinateur ; sa commande suivante est refusée, puis aussi sur le Wi-Fi, et il ne reçoit plus d'alerte.

## References

- conception — _bmad-output/initiative-nestor-ia/tickets/epic-acces-distant/arch-epic-acces-distant/arch-epic-acces-distant.md, AD-60 à AD-67
- adr — docs/architecture/adr/0024-le-hub-refuse-les-sessions-distantes.md

## Notes

- Decision: 2026-12-25 (VinZ & Caro) — conception demandée, sans code avant leur accord.
- Open question: E05-REQ-33 change si AD-66 est validé : la demande n'est pas gardée quand la maison est hors ligne.
