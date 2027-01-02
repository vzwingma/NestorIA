---
title: "Conception technique des commandes par Muse : lumières et volets (E09, story 5)"
template: arch-epic
status: accepted
created: "2027-01-02"
updated: "2027-01-02"
sources:
  - _bmad-output/initiative-nestor-ia/tickets/epic-assistant-ia/epic-assistant-ia.md
  - _bmad-output/initiative-nestor-ia/tickets/epic-assistant-ia/arch-epic-essai-muse/arch-epic-essai-muse.md
  - docs/architecture/adr/0033-muse-commande-lumieres-et-volets.md
  - composants/hub
  - composants/cloud
---

# Conception des commandes par Muse : lumières et volets

> **Validé par VinZ & Caro le 02/01/2027**, avec un code notifié pour les volets à la place d'un écran de l'application.

**En bref.** Muse allume et éteint les lumières tout de suite. Pour les volets, il annonce les changements, NestorIA envoie un code sur votre téléphone, vous le tapez dans Muse et les volets bougent. Chaque action est journalisée et annoncée aux deux adultes. Aucun APK.

## Vue d'ensemble

```mermaid
sequenceDiagram
  actor V as Vous
  participant M as Muse
  participant H as Hub
  V->>M: Ferme les volets du salon
  M->>H: demander_volets
  H-->>V: Notification : Code 4821
  H-->>M: Volet D de 20 % à fermé (sans le code)
  M-->>V: Résumé, « quel est le code ? »
  V->>M: 4821
  M->>H: confirmer_volets
  H->>H: Code juste : les volets bougent
  H-->>V: Annonce aux deux adultes
```

## Constats

| Constat | Conséquence |
| --- | --- |
| `commandes` est déjà le chemin unique, avec journal et refus | Muse passe par lui (AD-26) |
| Le hub n'ouvre à l'assistant que la lecture (AD-22) et refuse tout champ inconnu | Le hub apprend les droits avant AWS (AD-32) |
| `lire_maison` ne donne que des noms | Il doit donner aussi les identifiants des lumières, volets et groupes (AD-27) |
| Une notification sans alerte s'affiche déjà dans l'application installée | Le code passe par elle, sans APK (AD-29) |
| Les téléphones inscrits aux notifications sont rattachés à une personne | Le code ne part qu'à l'auteur de la demande |

## Décisions

### AD-25 — Un droit par famille
- **Binds:** E09-REQ-21, 22, INV-4

| Droit Cognito | Outil | Effet |
| --- | --- | --- |
| `nestor-ia/lumieres` | `commander_lumieres` | Allumer, éteindre, régler l'intensité d'une lumière ou d'un groupe de lumières |
| `nestor-ia/volets` | `demander_volets`, `confirmer_volets` | Demander une position pour un volet ou un groupe de volets, puis donner le code |

- **Rule:** La fonction ne propose que les outils des droits présents dans le jeton. Elle transmet ces droits au hub avec la demande.
- **Rule:** Prises, chauffage, mode, Été, scénarios, invités et configuration restent fermés.

### AD-26 — Le hub vérifie la cible, puis passe par `commandes`
- **Binds:** E09-REQ-22, INV-3, INV-4
- **Prevents:** qu'une prise ou le thermostat soit commandé sous le droit « lumières ».
- **Rule:** Par le sujet assistant, le hub n'accepte que la lecture de la maison, les routes de commandes pour les lumières, et les deux routes de demande de volets.
- **Rule:** Le type de l'équipement, ou la famille du groupe, doit correspondre au droit. Un volet se demande par sa `position`. Le hub décide seul.
- **Rule:** Le rôle reste « utilisateur » au plus (AD-22).
- **Rule:** 20 commandes par tranche de 10 minutes au plus, pour borner un message piégé.

### AD-27 — Muse désigne par identifiant
- **Binds:** E09-REQ-23
- **Rule:** `lire_maison` ajoute l'identifiant des lumières, des volets et de leurs groupes, quand le droit correspondant est accordé. Un identifiant inconnu est refusé par le hub.
- **Change :** E09-REQ-17 excluait les identifiants de compte ; ceux des équipements sont des UUID sans information sur la maison.

### AD-28 — Les lumières partent tout de suite
- **Binds:** E09-REQ-02, 24
- **Rule:** La réponse à Muse donne l'état confirmé par chaque équipement, ou son échec. Muse ne peut donc pas annoncer une action qui n'a pas eu lieu.

### AD-29 — Les volets attendent un code
- **Binds:** E09-REQ-03, 04, 25, INV-5
- **Prevents:** que Muse confirme lui-même, ou qu'un « oui » écrit dans WhatsApp suffise.
- **Rule:** `POST /api/v1/assistant/volets` fige la demande (volets, position, auteur) et rend la position actuelle et demandée de chaque volet. Rien ne bouge.
- **Rule:** Un code de 4 chiffres part en notification sonore sur les téléphones de l'auteur. Il n'est ni dans la réponse à Muse, ni au journal, ni dans les logs. Si aucun téléphone ne le reçoit, il n'y a pas de demande.
- **Rule:** `POST /api/v1/assistant/volets/confirmation` exécute la demande figée, une seule fois, pour son auteur seulement. Trois codes faux l'annulent.
- **Rule:** 15 minutes, puis la demande expire. Une nouvelle demande de la même personne remplace l'ancienne. Un redémarrage du hub l'annule.
- **Rule:** Ces deux routes sont fermées à l'application et au Wi-Fi.

### AD-30 — Tout est tracé et annoncé
- **Binds:** E09-REQ-05, 06, 26, INV-6
- **Rule:** Journal : canal et nature `ia`, la personne, le rôle appliqué, et un même `commandeId` qui relie demande, confirmation et commandes. Propositions, refus et expirations compris.
- **Rule:** Après chaque action faite ou en échec, les deux adultes reçoivent une notification silencieuse : « Muse, à votre demande : … » pour l'auteur, « Muse, à la demande de l'autre adulte : … » pour l'autre. Elle utilise le canal « À surveiller », donc sans nouvel APK.
- **Rule:** Notification impossible : l'action a quand même lieu, et le journal le garde.

### AD-31 — Un interrupteur pour les commandes
- **Binds:** E09-REQ-27
- **Rule:** La variable GitHub `NESTOR_IA_MUSE_COMMANDES` vaut `oui` ou rien. Sans elle, ni droits, ni outils de commande : Muse reste en lecture.

### AD-32 — Un seul lot, le hub d'abord
- **Rule:** Le hub est livré et vérifié sur le Pi avant AWS : il refuse tout champ qu'il ne connaît pas.
- **Rule:** Ensuite, VinZ & Caro mettent la variable à `oui` et reconnectent chaque Muse pour accorder les deux droits.

## Tests

- **Droits :** sans le droit, mauvaise famille, prise sous « lumières », volet par la route ordinaire, identifiant inconnu, limite de débit, toutes les autres routes.
- **Code :** donné par l'autre adulte, faux trois fois, après expiration, deux fois, après remplacement, aucun téléphone joint.
- **Trace :** chaque cas au journal, sans le code ; annonce aux deux adultes.
- **Routes nouvelles :** OpenAPI, Bruno, intégration et Playwright.

## Risques

| Risque | Parade |
| --- | --- |
| Un message piégé fait allumer ou éteindre des lumières, chambre A comprise | Notification aux deux adultes, limite de débit, interrupteur |
| Compte Meta volé | Mêmes parades ; les volets demandent votre téléphone |
| Muse devine le code | 3 essais par demande, 20 demandes par 10 minutes, et chaque demande sonne sur votre téléphone |
| Muse résume mal la demande | La notification du code dit elle-même quels volets, et quelle position |

**Coût :** 0 € de plus attendu.

## Vérification de conception

- Les demandes vivent en mémoire, dans le paquet `api` : ni module ni donnée enregistrée en plus, `architecture-hub` et `erd-modele` ne changent pas. Résultat du contrôle : plan de la story 5.
