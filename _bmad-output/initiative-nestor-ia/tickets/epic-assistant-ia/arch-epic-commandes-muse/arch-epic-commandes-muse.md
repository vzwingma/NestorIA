---
title: "Conception technique des commandes par Muse : lumières et volets (E09, stories 5 et 6)"
template: arch-epic
status: draft
created: "2027-01-02"
updated: "2027-01-02"
sources:
  - _bmad-output/initiative-nestor-ia/tickets/epic-assistant-ia/epic-assistant-ia.md
  - _bmad-output/initiative-nestor-ia/tickets/epic-assistant-ia/arch-epic-essai-muse/arch-epic-essai-muse.md
  - docs/architecture/adr/0033-muse-commande-lumieres-et-volets.md
  - composants/hub
  - composants/cloud
  - composants/app
---

# Conception des commandes par Muse : lumières et volets

> **Proposé, à valider avant tout code.** VinZ & Caro ont fixé le 02/01/2027 : concevoir maintenant, lumières sans confirmation, volets confirmés dans NestorIA, chambre A incluse.

**En bref.** Muse pourra allumer et éteindre les lumières tout de suite. Pour les volets, il ne fait que demander : rien ne bouge tant que la personne n'a pas confirmé dans NestorIA. Chaque action est journalisée et annoncée aux deux adultes. Les lumières peuvent être livrées en premier, sans nouvel APK.

## Vue d'ensemble

```mermaid
flowchart LR
  M[Muse] -->|outils| F[nestor-ia-mcp]
  F -->|sujet assistant + droits| H[Hub]
  H -->|lumières : tout de suite| E[Équipements]
  H -->|volets : demande en attente| D[(demandes)]
  D -->|notification| P[Application<br/>Confirmer / Refuser]
  P -->|oui, sous 15 min| H
  H --> J[Journal et notifications]
```

## Constats

| Constat | Conséquence |
| --- | --- |
| `commandes` est déjà le chemin unique, avec journal et refus | Muse passe par lui (AD-26) |
| Le hub n'ouvre à l'assistant que la lecture (AD-22) et refuse tout champ inconnu | Le hub apprend les droits avant AWS (AD-32) |
| `lire_maison` ne donne que des noms | Il doit donner aussi les identifiants des lumières, volets et groupes (AD-27) |
| L'application n'a aucun écran de confirmation | Les volets demandent une nouvelle version et un APK (AD-29) |
| Les téléphones inscrits aux notifications sont rattachés à une personne | La demande de confirmation ne part qu'à son auteur |

## Décisions

### AD-25 — Deux droits, deux outils
- **Binds:** E09-REQ-21, 22, INV-4

| Droit Cognito | Outil | Effet |
| --- | --- | --- |
| `nestor-ia/lumieres` | `commander_lumieres` | Allumer, éteindre, régler l'intensité d'une lumière ou d'un groupe de lumières |
| `nestor-ia/volets` | `demander_volets` | Demander une position pour un volet ou un groupe de volets |

- **Rule:** La fonction ne propose que les outils des droits présents dans le jeton. Elle transmet ces droits au hub avec la demande.
- **Rule:** Prises, chauffage, mode, Été, scénarios, invités et configuration restent fermés.

### AD-26 — Le hub vérifie la cible, puis passe par `commandes`
- **Binds:** E09-REQ-22, INV-3, INV-4
- **Prevents:** qu'une prise ou le thermostat soit commandé sous le droit « lumières ».
- **Rule:** Par le sujet assistant, le hub n'accepte que la lecture de la maison et les routes de commandes d'un équipement ou d'un groupe.
- **Rule:** Le type de l'équipement, ou la famille du groupe, doit correspondre au droit, et la capacité aussi : `marche` et `niveau` pour les lumières, `position` et `ouvert` pour les volets. Le hub décide seul.
- **Rule:** Le rôle reste « utilisateur » au plus (AD-22).
- **Rule:** 20 commandes par tranche de 10 minutes au plus, pour borner un message piégé.

### AD-27 — Muse désigne par identifiant
- **Binds:** E09-REQ-23
- **Rule:** `lire_maison` ajoute l'identifiant des lumières, des volets et de leurs groupes, quand le droit correspondant est accordé. Un identifiant inconnu est refusé par le hub.
- **Change :** E09-REQ-17 excluait les identifiants de compte ; ceux des équipements sont des UUID sans information sur la maison.

### AD-28 — Les lumières partent tout de suite
- **Binds:** E09-REQ-02, 24
- **Rule:** La réponse à Muse donne l'état confirmé par chaque équipement, ou son échec. Muse ne peut donc pas annoncer une action qui n'a pas eu lieu.

### AD-29 — Les volets attendent dans NestorIA
- **Binds:** E09-REQ-03, 04, 25, INV-5
- **Prevents:** que Muse confirme lui-même, ou qu'un « oui » écrit dans WhatsApp suffise.
- **Rule:** Le hub enregistre une demande figée (volets, position, auteur) et répond à Muse « à confirmer dans NestorIA avant HH:MM ». Rien ne bouge.
- **Rule:** Les téléphones de l'auteur reçoivent une notification sonore. L'application affiche la demande avec **Confirmer** et **Refuser**.
- **Rule:** Seul l'auteur confirme, par `PUT /api/v1/demandes/{id}`, route fermée à l'assistant. La tablette n'est pas l'auteur.
- **Rule:** 15 minutes, puis la demande expire. Une nouvelle demande de la même personne remplace l'ancienne. Un redémarrage du hub l'annule.

### AD-30 — Tout est tracé et annoncé
- **Binds:** E09-REQ-05, 06, 26, INV-6
- **Rule:** Journal : canal et nature `ia`, la personne, le rôle appliqué, et un `demandeId` qui relie demande, confirmation et commandes. Propositions, refus et expirations compris.
- **Rule:** Après chaque action faite ou en échec, les deux adultes reçoivent une notification silencieuse : « Muse, à votre demande : … » pour l'auteur, « Muse, à la demande de l'autre adulte : … » pour l'autre. Elle utilise le canal « À surveiller », donc sans nouvel APK.
- **Rule:** Notification impossible : l'action a quand même lieu, et le journal le garde.

### AD-31 — Un interrupteur pour les commandes
- **Binds:** E09-REQ-27
- **Rule:** La variable GitHub `NESTOR_IA_MUSE_COMMANDES` vaut `oui` ou rien. Sans elle, ni droits, ni outils de commande : Muse reste en lecture.

### AD-32 — Deux lots, le hub toujours d'abord

| Lot | Contenu | Il vous faudra |
| --- | --- | --- |
| **1. Lumières** | Hub (droits, cible, notifications), puis AWS (droit, outil, identifiants) | Mettre la variable à `oui`, reconnecter Muse |
| **2. Volets** | Hub (demandes, routes), application (écran de confirmation, APK), puis AWS | Installer l'APK, reconnecter Muse |

- **Rule:** La maquette de l'écran de confirmation vous est montrée avant de coder le lot 2.

## Tests

- **Droits :** sans le droit, mauvaise famille, prise ou thermostat sous « lumières », groupe mêlé, identifiant inconnu, limite de débit.
- **Confirmation :** confirmation par l'autre adulte, par l'assistant, après 15 minutes, après redémarrage, deux fois.
- **Trace :** chaque cas au journal ; notification aux deux adultes, et action maintenue si elle échoue.
- **Routes nouvelles :** OpenAPI, Bruno, intégration et Playwright.

## Risques

| Risque | Parade |
| --- | --- |
| Un message piégé fait allumer ou éteindre des lumières, chambre A comprise | Notification aux deux adultes, limite de débit, interrupteur |
| Compte Meta volé | Mêmes parades ; les volets demandent votre téléphone |
| Vous confirmez sans lire | La demande liste chaque volet et sa position |

**Coût :** 0 € de plus attendu.

## Vérification de conception

- Archify : `architecture-hub` et `erd-modele` recevront les demandes au lot 2.
- Contrôle d'écart non lancé : aucun code n'est modifié.
