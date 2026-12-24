---
id: 5
type: story
title: "Être prévenu d'une alerte sur son téléphone"
parent: epic-application-v1
covers: [E06-REQ-28, E06-REQ-29, E06-REQ-30, E06-REQ-67, E06-REQ-68, E06-REQ-69, E06-REQ-70, E06-REQ-71, E06-REQ-72, E06-REQ-73, E06-REQ-74, E06-REQ-75]
okrs: [OKR-5]
invariants: [INV-1, INV-2, INV-3, INV-6]
context: [_bmad-output/initiative-nestor-ia/tickets/epic-application-v1/epic-application-v1.md, _bmad-output/initiative-nestor-ia/tickets/epic-application-v1/arch-epic-application-v1/arch-epic-application-v1.md, _bmad-output/initiative-nestor-ia/tickets/epic-scenarios-mode-presence/arch-epic-scenarios-mode-presence/arch-epic-scenarios-mode-presence.md, docs/architecture/adr/0019-notifications-envoyees-par-le-hub-firebase.md, docs/exploitation/deploiement.md]
after: [1, "5.3", "3.3"]
refined: true
hitl: true
risk: medium
---

# Être prévenu d'une alerte sur son téléphone

> **Conception validée par VinZ & Caro le 25/12/2026.** Aucun code écrit : le build attend leur demande.

## Description

Les deux administrateurs reçoivent une notification quand quelque chose ne va pas dans la maison, même application fermée, à la maison comme dehors. Si la maison entière ne répond plus, un courriel les prévient. Une personne crée le projet Firebase gratuit, règle Portainer et AWS, puis installe le nouvel APK.

## Requirements

- **E06-REQ-28 — Notification d'alerte :** WHEN le hub ouvre une alerte à notifier, NestorIA shall prévenir les téléphones des administrateurs.
- **E06-REQ-29 — Notifications regroupées :** NestorIA shall envoyer une seule notification par alerte ouverte, hors rappels d'ouverture oubliée.
- **E06-REQ-30 — Alertes sans internet :** WHILE internet est coupé, l'application ouverte sur le Wi-Fi de la maison shall afficher les alertes en cours.
- **E06-REQ-67 — Appui sur une notification :** WHEN un administrateur appuie sur une notification, l'application shall ouvrir l'alerte concernée.
- **E06-REQ-68 — Choix par téléphone :** WHEN un administrateur active ou coupe les notifications d'un téléphone, NestorIA shall appliquer ce choix à ce seul téléphone.
- **E06-REQ-69 — Résumé quotidien :** WHILE des alertes à surveiller n'ont pas été signalées, NestorIA shall les réunir en une notification silencieuse par jour.
- **E06-REQ-70 — Fin d'alerte :** WHEN une alerte notifiée se termine, NestorIA shall remplacer sa notification par une notification silencieuse « Terminé ».
- **E06-REQ-71 — Rattrapage :** WHEN internet revient, NestorIA shall notifier les alertes encore ouvertes qui n'ont pas pu l'être.
- **E06-REQ-72 — Maison muette :** IF la maison ne donne plus signe de vie à AWS pendant 15 minutes, THEN AWS shall prévenir les administrateurs par courriel.
- **E06-REQ-73 — Envoi en panne :** IF les notifications ne partent plus depuis 1 heure alors qu'internet marche, THEN le hub shall ouvrir une alerte.
- **E06-REQ-74 — Essai :** WHEN un administrateur demande un essai, NestorIA shall envoyer une notification à ce téléphone.
- **E06-REQ-75 — Rappel d'ouverture :** WHEN le hub émet un rappel d'ouverture oubliée, NestorIA shall le notifier à la place de la notification précédente.

## Invariants & Boundaries

- Binding invariants : `INV-1` (local d'abord), `INV-2` (aucun port entrant), `INV-3` (identité obligatoire), `INV-6` (journal complet)
- Must not change : l'ouverture et la résolution des alertes ; le fonctionnement du hub sans clé Firebase.
- Non-goal : notifications sur le web et la tablette ; Signal (E11) ; bouton d'action dans la notification ; horaires de nuit propres à NestorIA ; révocation d'un téléphone (story 4) ; message à chaque ouverture ou fermeture, maison vide (story 3.5).

## Verification

| Case / ID | Input / Condition | Expected Observable Output | Check Method |
| --- | --- | --- | --- |
| E06-REQ-28 | Équipement simulé en panne, application fermée | Une notification sur chaque téléphone inscrit, en 3 minutes au plus | Faux Firebase, puis recette sur les deux Samsung |
| E06-REQ-29 | 4 pannes en 2 minutes ; redémarrage du hub ; même panne 3 fois en une journée | 1 notification à chaque fois, aucune au redémarrage | Tests Go avec faux Firebase |
| E06-REQ-30 | Internet coupé, application ouverte sur le Wi-Fi | Alertes visibles dans l'application | Recette au retour |
| E06-REQ-67 | Appui sur la notification, application fermée puis ouverte | Onglet Alertes, alerte mise en évidence ; alerte terminée : l'écran le dit | Playwright, puis téléphone |
| E06-REQ-68 | Un téléphone coupé, l'autre actif | Seul le second reçoit | Test d'intégration, puis téléphones |
| E06-REQ-69 | 3 piles faibles dans la journée | Un résumé silencieux à 19 h ; rien le lendemain sans nouveauté | Tests Go |
| E06-REQ-70 | Panne notifiée, puis réparée | « Terminé » remplace la notification, sans son | Téléphone |
| E06-REQ-71 | Envois impossibles, 2 alertes, dont une résolue, puis retour | Une notification pour l'alerte encore ouverte | Tests Go |
| E06-REQ-72 | Hub déconnecté 20 minutes ; hub très sollicité sans signe de vie | Un courriel, puis un au retour ; aucun courriel dans le second cas | Alarme AWS, coupure réelle au retour |
| E06-REQ-73 | Clé Firebase refusée pendant 1 heure | Mesure `injoignable`, alerte `notifications_en_echec` dans l'application | Test d'intégration |
| E06-REQ-74 | « Envoyer un essai » ; hub sans clé | Notification reçue ; phrase claire si l'envoi n'est pas réglé | Playwright, puis téléphone |
| E06-REQ-75 | Porte laissée ouverte, puis « laisser ouvert » | 3 notifications au plus, chacune remplace la précédente ; plus aucune ensuite | Tests Go, puis vraie porte |
| Contre-mesure | Un mois d'usage | 3 notifications par jour au plus, en moyenne | Compte dans les logs du hub |

Verify: une vraie panne provoquée, application fermée et téléphone en 4G, arrive en une seule notification sur chaque téléphone ; un appui ouvre l'alerte.

## References

- parent — _bmad-output/initiative-nestor-ia/tickets/epic-application-v1/epic-application-v1.md, section Requirements
- conception — _bmad-output/initiative-nestor-ia/tickets/epic-application-v1/arch-epic-application-v1/arch-epic-application-v1.md, section Story 5 (AD-41 à AD-50)
- adr — docs/architecture/adr/0019-notifications-envoyees-par-le-hub-firebase.md
- rappels — story 3.3 de l'epic E03, « Être alerté d'une ouverture oubliée »

## Notes

- Decision: 2026-12-25 (VinZ & Caro) — conception validée. Internet coupé : courriel d'AWS après 15 minutes de silence, puis rattrapage au retour ; pas de service permanent sur les téléphones (AD-48, AD-49).
- Decision: 2026-12-25 (VinZ & Caro) — le texte des alertes peut passer par Google (AD-45) ; résumé des alertes à surveiller à 19 h (AD-42).
- Assumption: les alertes d'ouverture de Domoticz restent en service jusqu'à la recette, puis une personne coupe la surveillance de la durée ; le message à chaque ouverture et fermeture reste jusqu'à la story 3.5 (AD-44).
