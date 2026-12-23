---
name: NestorIA
description: Ambiance « fond nuit, accent jaune », proposée et reprise de l'application actuelle.
status: draft
updated: 2026-12-23
colors:
  background: '#0B1326'
  header: '#182033'
  surface: '#222A3D'
  surface-control: '#2D3449'
  ink: '#ECEDEE'
  ink-muted: '#AEB6C2'
  light-on: '#F5C727'
  light-on-ink: '#1A1503'
  shutter-open: '#2F5F86'
  shutter-open-ink: '#FFFFFF'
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
    background: '{colors.light-on}'
    color: '{colors.light-on-ink}'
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

> Proposé. Ces valeurs suivent l'ambiance 1 ; elles changent si vous choisissez l'ambiance 2 ou 3.

## Brand & Style

Une maison le soir : fond sombre, et la lumière là où une lampe est allumée. L'écran est calme quand tout va bien.

## Colors

- `{colors.light-on}` veut dire « lumière allumée ». Il sert aussi à l'action principale et à l'onglet actif.
- `{colors.shutter-open}` veut dire « volet ouvert, même en partie ».
- `{colors.fault}` est réservé aux pannes et à la maison injoignable. Une lumière coupée au mur garde `{colors.surface}`.

## Typography

Roboto, la police d'Android, déjà sur le téléphone. Cinq rôles suffisent.

## Layout & Spacing

Trois tuiles par ligne à 390 px de large, séparées par `{spacing.tile-gap}` ; deux si le texte est agrandi, davantage sur une tablette.

## Components

`{components.tile}` porte une icône, un nom et un état. Son fond change avec l'état, son texte aussi.

## Do's and Don'ts

- Mettre la couleur au service d'un état. Ne pas décorer avec le jaune.
- Garder les mêmes couleurs d'état sur tous les écrans, synoptiques compris.
