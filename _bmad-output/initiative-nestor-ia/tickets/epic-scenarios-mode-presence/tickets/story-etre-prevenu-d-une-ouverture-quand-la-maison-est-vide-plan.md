---
title: "Être prévenu d'une ouverture quand la maison est vide"
type: feature
ticket: '5'
created: '2026-12-25'
status: built
baseline_revision: 'd28246307295eeb2aaa3306704a0432ea2610e53'
route: full
route_source: auto
risk: medium
review: self
---

# Plan de build, story 3.5

Conception validée par VinZ & Caro le 25/12/2026 (PR 159), avec 5 min d'attente pour la porte : [fiche](story-etre-prevenu-d-une-ouverture-quand-la-maison-est-vide.md), arch-epic E03, section « Story 5 » (AD-47 à AD-50). Aucune question ouverte.

## Approche

- `supervision.yaml` : champ facultatif `attenteRetourSecondes`, 300 pour la porte.
- `ouvertures/passages.go` : compare chaque lecture à la précédente, attend le retour, signale. La présence arrive par une fonction de `cmd/`.
- `alertes/passages.go` : type `ouverture_maison_vide`, champ `refermeeLe`.
- `notifications/passages.go` : ouverture puis fermeture dans la même notification, texte neutre.

## Toujours, jamais

- Aucun équipement n'est commandé ; `ouverture_oubliee`, ses rappels et les autres familles de notifications ne changent pas.
- Le texte envoyé ne dit jamais que la maison est vide.

## Notes d'implémentation

- Titres « Ouverture : Porte » et « Fermeture : Porte », pour ne pas accorder un adjectif au nom de l'équipement. La conception a été alignée.
- « Sans son » veut dire canal `a_surveiller`, comme « Terminé » : Android règle le son par canal.
- Une ouverture retirée de la configuration pendant un passage se résout sans heure de fermeture.

## Journal des changements de plan

- 2026-12-25 : aucun.

## Relecture

Faite par l'agent sur le diff, sans relecteur séparé.

## Vérification de conception

- Archify `architecture-hub` : 0 erreur, 0 arête non déclarée. 7 modules non cartographiés ; ce changement n'ajoute ni paquet ni import entre paquets.
- Archify `erd-modele` : `refermeeLe` et `attenteRetourSecondes`.
- Graphify reconstruit.

## Vérification

- `go test ./...` du hub ; `-race` sur `alertes`, `ouvertures`, `notifications` ; `config verifier` sur les deux dossiers ; `npm run types` et `npm test` de l'application.
- Pile Docker sans internet (Bruno, Playwright) : par la CI.
- Reste : recette à la maison, script Domoticz à couper, wiki et pages à publier.
