---
id: 1
type: story
title: "Piloter les volets par Tydom"
parent: epic-tydom-natif
covers: [E02-REQ-01, E02-REQ-02, E02-REQ-03, E02-REQ-04, E02-REQ-05, E02-REQ-06, E02-REQ-07, E02-REQ-08, E02-REQ-09, E02-REQ-10, E02-REQ-11, E02-REQ-12, E02-REQ-13, E02-REQ-14, E02-REQ-15, E02-REQ-16, E02-REQ-17, E02-REQ-18, E02-REQ-19, E02-REQ-20, E02-REQ-21, E02-REQ-26]
okrs: [OKR-1]
invariants: [INV-1, INV-2, INV-3, INV-6, INV-7]
context: [_bmad-output/initiative-nestor-ia/tickets/epic-tydom-natif/epic-tydom-natif.md, _bmad-output/initiative-nestor-ia/tickets/epic-tydom-natif/arch-epic-tydom-natif/arch-epic-tydom-natif.md, docs/architecture/architecture.md]
after: ["1.2", "1.3"]
refined: true
hitl: true
risk: high
---

# Piloter les volets par Tydom

## Description

Un administrateur ouvre, ferme ou place les 4 volets et leurs 3 groupes depuis le hub, connecté directement à la box Tydom. La story reprend les scripts Tydom_volets_setPosition, Tydom_volets_getPosition, Tydom_refresh_values et Groupes_Volets. Étape humaine : saisir une fois l'adresse, l'identifiant et le mot de passe de la box. Conception : arch-epic d'E02, AD-1 à AD-11.

## Requirements

- **E02-REQ-01 — Position :** WHEN un client commande la position d'un volet, le hub shall transmettre cette position à la box Tydom.
- **E02-REQ-02 — Fermer :** WHEN un client ferme un volet, le hub shall commander la position 0 en gardant la position mémorisée.
- **E02-REQ-03 — Ouvrir :** WHEN un client ouvre un volet, le hub shall commander la position mémorisée, ou 100 % si aucune ne l'est.
- **E02-REQ-04 — Volet en mouvement :** WHEN la box Tydom accepte une commande, le hub shall répondre avec la position visée par le volet.
- **E02-REQ-05 — Arrivée :** WHEN la box Tydom publie la position visée, le hub shall publier le volet arrêté à cette position.
- **E02-REQ-06 — Volet non arrivé :** IF un volet n'atteint pas la position visée en 90 s, THEN le hub shall publier sa dernière position reçue, sans mouvement.
- **E02-REQ-07 — Changement d'avis :** WHILE un volet est en mouvement, WHEN un client envoie une autre commande, le hub shall transmettre la nouvelle position visée.
- **E02-REQ-08 — Commande sans réponse :** IF la box Tydom ne répond pas à une commande en 5 s, THEN le hub shall signaler la commande sans accusé.
- **E02-REQ-09 — Commande extérieure :** WHEN un volet est commandé hors du hub, le hub shall publier sa nouvelle position.
- **E02-REQ-10 — Groupes de volets :** WHEN un client commande un groupe de volets, le hub shall commander chaque volet du groupe, groupes imbriqués compris.
- **E02-REQ-11 — État d'un groupe de volets :** Le hub shall publier l'ouverture et la position d'un groupe, communes ou mixtes, d'après ses volets disponibles.
- **E02-REQ-12 — Accès conservé :** WHEN la box Tydom accepte les identifiants saisis par un administrateur, le hub shall les conserver dans un fichier chiffré.
- **E02-REQ-13 — Box reconnue :** IF le certificat de la box diffère de celui enregistré, THEN le hub shall refuser la connexion sans envoyer d'identifiant.
- **E02-REQ-26 — Chiffrement ancien isolé :** Le hub shall limiter le chiffrement ancien à la seule connexion vers la box Tydom.
- **E02-REQ-14 — Accès refusé :** IF l'accès à la box est absent, illisible ou refusé, THEN le hub shall ouvrir une alerte d'autorisation.
- **E02-REQ-15 — Box muette :** IF la box Tydom ne répond plus depuis 5 min, THEN le hub shall ouvrir une alerte.
- **E02-REQ-16 — Volets injoignables :** IF la connexion à la box est perdue, THEN le hub shall marquer ses équipements injoignables.
- **E02-REQ-17 — Retour de la box :** WHEN la connexion à la box revient, le hub shall relire les états avant de rétablir la disponibilité.
- **E02-REQ-18 — Box supervisée :** Le hub shall publier la box Tydom comme mesure technique, normale ou injoignable.
- **E02-REQ-19 — Box inchangée :** Le hub shall utiliser la box sans modifier sa configuration, ses scénarios ni ses associations.
- **E02-REQ-20 — Inventaire Tydom :** Le hub shall publier hors inventaire chaque équipement de la box absent de la configuration.
- **E02-REQ-21 (OKR-1) — Parité tracée :** WHEN le hub reproduit un script Tydom de Domoticz, la suite de tests shall contenir un test qui cite ce script.

## Invariants & Boundaries

- Binding invariants : `INV-1` (local d'abord), `INV-2` (aucun port entrant : le hub appelle la box), `INV-3` (identité obligatoire), `INV-6` (journal complet), `INV-7` (déploiement industrialisé)
- Livrables de test (E01-REQ-46 à 48) : chaque route changée a sa requête Bruno, ses tests d'intégration d'API et un parcours Playwright.
- Must not change : Domoticz et le bridge Node.js continuent de tourner ; aucune automatisation des volets par le hub (E03) ; le comportement des lumières et de leurs groupes.
- Must not change : le mot de passe de la box n'apparaît ni dans le dépôt, ni dans l'API, ni dans les logs.

## Verification

| Case / ID | Input / Condition | Expected Observable Output | Check Method |
| --- | --- | --- | --- |
| E02-REQ-01, 04, 05 | Position 40 sur un volet à 100 | Réponse 202 avec cible 40, puis volet arrêté à 40 | Test sur fausse box |
| E02-REQ-02, 03 | Volet à 50 : fermer, puis ouvrir | 0 envoyé, mémoire 50 ; puis 50 envoyé | Test citant Tydom_volets_setPosition |
| E02-REQ-03 | Ouvrir un volet sans position mémorisée | 100 envoyé | Test |
| E02-REQ-06 | Volet bloqué à 60 pour une cible 0 | Après 90 s, position 60, plus de mouvement | Test, horloge injectée |
| E02-REQ-07 | Cible 0, puis cible 80 pendant la descente | Dernière cible 80, volet arrêté à 80 | Test sur fausse box |
| E02-REQ-08 | Box connectée qui ne répond pas à la commande | 504 `sans_accuse` après 5 s | Test négatif |
| E02-REQ-09 | Fermeture à la télécommande depuis 100, par étapes | Volet fermé, position mémorisée toujours à 100 | Test citant Tydom_volets_getPosition |
| E02-REQ-10, 11 | « Tous Volets », un volet injoignable | 207 ; 3 volets commandés ; état mixte juste | Test citant Groupes_Volets |
| E02-REQ-12 | `tydom autoriser` avec un bon mot de passe | Fichier présent, mot de passe illisible en clair | Manuel + test |
| E02-REQ-13, 14 | Autre certificat ; mauvais mot de passe | Connexion refusée, `tydom_non_autorisee` ouverte | Test négatif |
| E02-REQ-26 | Hub sans relais face à une clé de 512 bits ; hub par le relais | Refus en direct ; connexion par le relais, dont l'environnement est vide | Test négatif + test en CI sur les deux programmes |
| E02-REQ-15, 16, 17, 18 | Box coupée 6 min, puis rétablie | Volets injoignables, alerte ouverte puis résolue | Test, horloge injectée |
| E02-REQ-19 | Journal de la fausse box en fin de tests | Seuls les appels permis par AD-3 | Test |
| E02-REQ-20 | Équipement de la box non déclaré | Présent hors inventaire, non commandable | Test d'intégration |

Verify: internet et bridge Node.js coupés, « Tous Volets » se ferme depuis le hub puis chaque volet revient à sa position ; un volet bougé à la télécommande est mis à jour dans le hub ; la box débranchée ouvre une alerte, puis la résout.

## References

- parent — _bmad-output/initiative-nestor-ia/tickets/epic-tydom-natif/epic-tydom-natif.md, section Requirements
- architecture — _bmad-output/initiative-nestor-ia/tickets/epic-tydom-natif/arch-epic-tydom-natif/arch-epic-tydom-natif.md (AD-1 à AD-11)
- adr — docs/architecture/adr/0007-tydom-natif-tls-ancien.md
- existant — https://github.com/vzwingma/domotique/blob/master/domoticz/scripts/dzVents/Tydom_volets_setPosition.lua
- existant — https://github.com/vzwingma/domotique/blob/master/domoticz/scripts/dzVents/Tydom_volets_getPosition.lua
- existant — https://github.com/vzwingma/domotique/blob/master/domoticz/scripts/dzVents/Groupes_Volets.lua

## Notes

- Decision: 2026-12-26 (VinZ & Caro) — les volets ouverts en grand s'arrêtent à 99 % : 99 % ou plus vaut 100 % (AD-7).
- Conception validée par VinZ & Caro le 22/12/2026 : hub relié directement à la box. Isolation du chiffrement (E02-REQ-26, AD-2, AD-11) ajoutée à leur demande et validée le même jour.
- Risque élevé : contrôle en plus des critères, essai de connexion du hub à la vraie box au tout début du build, avant d'écrire le reste. S'il échoue, retour à la conception.
- Assumption: délais de 90 s (mouvement) et de 5 s (réponse de la box) ; à ajuster sur la vraie box.
