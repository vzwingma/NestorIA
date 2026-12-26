---
id: 9
type: story
title: "Voir et faire selon son profil"
parent: epic-application-v1
covers: [E06-REQ-87, E06-REQ-88, E06-REQ-89, E06-REQ-90, E06-REQ-91, E06-REQ-92, E06-REQ-93, E06-REQ-94]
okrs: [OKR-4]
invariants: [INV-3, INV-6]
context: [_bmad-output/initiative-nestor-ia/tickets/epic-application-v1/epic-application-v1.md, _bmad-output/initiative-nestor-ia/tickets/epic-application-v1/arch-epic-application-v1/arch-epic-application-v1.md, _bmad-output/initiative-nestor-ia/tickets/epic-application-v1/ux-epic-application-v1/EXPERIENCE.md, docs/architecture/adr/0021-role-porte-par-le-profil.md, docs/hub/api.md, docs/hub/modele-donnees.md]
after: [2, 5]
refined: true
hitl: true
risk: medium
---

# Voir et faire selon son profil

> **Conception validée par VinZ & Caro le 25/12/2026**, chauffage compris pour l'invité.

## Description

Chaque personne a un profil dans la configuration du hub : administrateur, utilisateur ou invité. L'administrateur voit tout, vues techniques, configuration et journal compris. L'utilisateur garde les écrans de la maison tels qu'ils sont. L'invité voit la maison et commande les équipements, sans alertes ; il lit les scénarios et les modes sans pouvoir les changer. Une personne installe le nouvel APK.

## Requirements

- **E06-REQ-87 — Rôle du profil :** WHEN une personne identifiée envoie une requête, le hub shall appliquer le rôle de son profil, à la maison comme à distance.
- **E06-REQ-88 — Personne sans profil :** IF le sujet d'une requête n'a pas de profil, THEN le hub shall lui appliquer le rôle invité.
- **E06-REQ-89 — Technique réservée :** IF une personne qui n'est pas administrateur demande la carte Zigbee, la configuration ou le journal, THEN le hub shall refuser la demande.
- **E06-REQ-90 — Droits de l'utilisateur :** WHEN un utilisateur commande un équipement, change le mode, l'Été ou un scénario, ou arrête les rappels d'une ouverture, le hub shall appliquer sa demande.
- **E06-REQ-91 — Commandes de l'invité :** WHEN un invité commande un équipement ou un groupe, le hub shall exécuter la commande.
- **E06-REQ-92 — Réglages fermés à l'invité :** IF un invité change le mode, l'Été, l'état d'un scénario ou les rappels d'une ouverture, THEN le hub shall refuser la demande.
- **E06-REQ-93 — Pas d'alerte pour l'invité :** Le hub shall n'envoyer à un invité ni alerte ni notification.
- **E06-REQ-94 — Écrans selon le profil :** L'application shall proposer seulement les écrans et les réglages permis par le rôle de la personne.

## Invariants & Boundaries

- Binding invariants : `INV-3` (identité obligatoire), `INV-6` (journal complet)
- Must not change : AWS, les accès déjà installés sur les téléphones, les écrans de l'utilisateur.
- Must not change : la liste des routes ouvertes à distance.
- Non-goal : lien ou QR code temporaire, durée et présence d'un invité, périmètre par pièce ; owner: epic-pass-invite.
- Non-goal : changer un rôle depuis l'application.
- Non-goal : profil propre à la tablette (story 5.4).
- Touch point : vues Technique, Zigbee et Configuration (story 2, lot 2) ; notifications (story 5).

## Verification

| Case / ID | Input / Condition | Expected Observable Output | Check Method |
| --- | --- | --- | --- |
| E06-REQ-87 | Même personne, jeton local puis canal distant | Même rôle dans `GET /profil` et au journal | Test d'intégration |
| E06-REQ-87 | Jeton `admin` avec profil `utilisateur` ; jeton `invite` avec profil `administrateur` | Utilisateur ; invité | Test unitaire |
| E06-REQ-87 | Profil sans rôle, rôle inconnu, aucun administrateur | `config verifier` échoue avec le fichier et la ligne | Test unitaire, CI |
| E06-REQ-88 | Sujet absent de `profils.yaml` | Droits d'un invité | Test d'intégration |
| E06-REQ-89 | Routes techniques, les trois rôles | Réponse pour l'administrateur ; 403 `role_insuffisant` sinon | Test négatif |
| E06-REQ-90 | Utilisateur : mode, Été, scénario, rappels, commande | Demande appliquée, auteur et rôle au journal | Test d'intégration |
| E06-REQ-91 | Invité : lumière, volet, thermostat, groupe | Commande confirmée, rôle `invite` au journal | Test d'intégration, Playwright |
| E06-REQ-92 | Invité : mode, Été, scénario, rappels | 403, rien ne change, refus au journal | Test négatif |
| E06-REQ-93 | Invité, une alerte ouverte | `GET /alertes` et inscription aux notifications refusées ; liste `alertes` vide dans `GET /maison` | Test d'intégration |
| E06-REQ-94 | Ouverture avec chaque profil, en étroit et en large | Écrans du tableau d'EXPERIENCE.md ; aucune requête refusée | Playwright |
| E06-REQ-94 | Rôle abaissé pendant qu'une vue technique est ouverte | Retour à la vue Maison | Playwright |
| AD-63 | Table des routes et `openapi.yaml` | Même rôle minimal pour chaque route | Test de contrat |

Verify: sur le Pi, l'administrateur ouvre la configuration sur la tablette ; l'utilisateur change le mode mais ne voit pas les vues techniques ; un accès d'invité allume une lampe et ne peut pas changer le mode.

## References

- parent — _bmad-output/initiative-nestor-ia/tickets/epic-application-v1/epic-application-v1.md, section Requirements
- conception — _bmad-output/initiative-nestor-ia/tickets/epic-application-v1/arch-epic-application-v1/arch-epic-application-v1.md, section Story 9 (AD-61 à AD-66)
- ergonomie — _bmad-output/initiative-nestor-ia/tickets/epic-application-v1/ux-epic-application-v1/EXPERIENCE.md, section Ce que voit chaque profil
- adr — docs/architecture/adr/0021-role-porte-par-le-profil.md

## Notes

- Decision: 2026-12-25 (VinZ & Caro) — trois profils et ce que chacun voit, dans leur message du jour.
- Decision: 2026-12-25 (VinZ & Caro) — le profil `adulte-c` est l'utilisateur.
- Decision: 2026-12-25 (VinZ & Caro) — « les vues actuelles suffisent » laisse à l'utilisateur le mode, l'Été, les scénarios, « Laisser ouvert », les alertes et les notifications.
- Decision: 2026-12-25 (VinZ & Caro) — « activer les devices » comprend les volets et le chauffage pour l'invité.
- Decision: 2026-12-25 (VinZ & Caro) — la tablette suit le compte connecté (AD-66).
- Decision: 2026-12-25 (VinZ & Caro), après livraison — l'invité n'a pas l'onglet État ; dans Scénarios, seulement la phase en cours et la suivante ; sur un écran étroit, les blocs « Quand quelque chose change » prennent toute la largeur, pour tous.
