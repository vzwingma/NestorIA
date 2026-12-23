---
name: NestorIA
description: Fond nuit, bandeau coloré par la phase de la journée, accent jaune ou bleu selon la personne.
status: draft
updated: 2026-12-23
colors:
  background: '#0B1326'
  header: '#182033'
  surface: '#222A3D'
  surface-control: '#2D3449'
  ink: '#ECEDEE'
  ink-muted: '#AEB6C2'
  accent-yellow: '#F5C727'
  accent-yellow-ink: '#1A1503'
  accent-blue: '#5CB8FF'
  accent-blue-ink: '#04192B'
  phase-petit-matin: '#26315C'
  phase-petit-matin-ink: '#E6EAF8'
  phase-reveil: '#F7B98B'
  phase-reveil-ink: '#3A1C0C'
  phase-journee: '#8CCBEA'
  phase-journee-ink: '#0B2A3A'
  phase-soiree: '#5C2A4E'
  phase-soiree-ink: '#FFEFE2'
  phase-nuit: '#0E1320'
  phase-nuit-ink: '#C9CEDA'
  shutter-open: '#56647F'
  shutter-open-ink: '#FFFFFF'
  presence-home: '#7FD6A4'
  presence-away: '#7D879A'
  fault: '#382132'
  fault-ink: '#FFD7D7'
typography:
  title: { fontFamily: Roboto, fontSize: 25px, fontWeight: 700, lineHeight: 1.15 }
  section: { fontFamily: Roboto, fontSize: 18px, fontWeight: 700, lineHeight: 1.2 }
  body: { fontFamily: Roboto, fontSize: 15px, fontWeight: 400, lineHeight: 1.35 }
  tile-name: { fontFamily: Roboto, fontSize: 14px, fontWeight: 600, lineHeight: 1.2 }
  tile-state: { fontFamily: Roboto, fontSize: 13px, fontWeight: 400, lineHeight: 1.35 }
rounded:
  DEFAULT: 14px
  full: 9999px
spacing:
  tile-gap: 8px
  screen: 16px
  section: 18px
components:
  tile:
    background: '{colors.surface}'
    color: '{colors.ink}'
    rounded: '{rounded.DEFAULT}'
    minHeight: 92px
  tile-light-on:
    background: '{colors.accent-yellow}'
    color: '{colors.accent-yellow-ink}'
  tile-light-on-blue:
    background: '{colors.accent-blue}'
    color: '{colors.accent-blue-ink}'
  tile-shutter-open:
    background: '{colors.shutter-open}'
    color: '{colors.shutter-open-ink}'
  tile-fault:
    background: '{colors.fault}'
    color: '{colors.fault-ink}'
  banner-offline:
    background: '{colors.fault}'
    color: '{colors.fault-ink}'
---

# NestorIA — Design

> Principe décidé par VinZ & Caro le 23/12/2026. Les teintes exactes restent proposées.

## Brand & Style

Une maison le soir : fond sombre, et la lumière là où une lampe est allumée. Le bandeau donne le moment de la journée ; le reste ne change pas.

## Colors

- `{colors.accent-yellow}` ou `{colors.accent-blue}`, selon la personne, veut dire « lumière allumée ». Il sert aussi à l'action principale et à l'onglet actif.
- Les couleurs `phase-…` ne servent qu'au bandeau. Ses boutons inversent le fond et le texte ; de nuit, ils restent sombres.
- `{colors.shutter-open}` veut dire « volet ouvert, même en partie », pour les deux personnes.
- `{colors.presence-home}`, trait continu, et `{colors.presence-away}`, trait pointillé, ne servent qu'au contour du plan. Le mot « Absents » double la couleur.
- `{colors.fault}` est réservé aux pannes et à la maison injoignable. Une lumière coupée au mur garde `{colors.surface}`.

## Typography

Roboto, la police d'Android, déjà sur le téléphone. Cinq rôles suffisent.

## Layout & Spacing

Trois tuiles par ligne à 390 px de large, séparées par `{spacing.tile-gap}` ; deux si le texte est agrandi, davantage sur une tablette.

## Components

Le plan occupe la largeur de l'écran et garde la place des pièces, pas leurs dimensions exactes : deux rangées, chacune de hauteur égale. Une pièce fait au moins 48 dp de côté ; son nom passe à la ligne au lieu d'être coupé. Une lumière allumée colore la pièce comme sa tuile. Un trait `{colors.background}` borde les barres de volet et double le contour de la pièce choisie, pour rester lisibles sur l'accent.

`{components.tile}` porte une icône, un nom et un état. Son fond change avec l'état, son texte aussi.

## Do's and Don'ts

- Mettre la couleur au service d'un état. Ne pas décorer avec l'accent.
- Garder les mêmes couleurs d'état sur tous les écrans d'une personne, synoptiques compris.
