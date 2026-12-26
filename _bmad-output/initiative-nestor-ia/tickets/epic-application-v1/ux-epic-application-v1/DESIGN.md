---
name: NestorIA
description: Fond nuit, bandeau coloré par la phase de la journée, accent jaune ou bleu selon la personne.
status: accepted
updated: 2026-12-23
colors:
  background: '#0B1326'
  header: '#182033'
  surface: '#222A3D'
  surface-control: '#2D3449'
  outline: '#33405F'
  outline-control: '#3B4763'
  ink: '#ECEDEE'
  ink-muted: '#AEB6C2'
  accent-yellow: '#F5C727'
  accent-blue: '#5CB8FF'
  accent-yellow-ink: '#1A1503'
  accent-blue-ink: '#04192B'
  focus: '#FFFFFF'
  phase-petit-matin: '#26315C'
  phase-petit-matin-ink: '#E6EAF8'
  phase-petit-matin-button: '#38457A'
  phase-reveil: '#F7B98B'
  phase-reveil-ink: '#3A1C0C'
  phase-journee: '#8CCBEA'
  phase-journee-ink: '#0B2A3A'
  phase-soiree: '#5C2A4E'
  phase-soiree-ink: '#FFEFE2'
  phase-nuit: '#0E1320'
  phase-nuit-ink: '#C9CEDA'
  phase-nuit-button: '#1E2638'
  shutter-open: '#56647F'
  shutter-open-ink: '#FFFFFF'
  shutter-bar-open: '#BFE6F8'
  shutter-bar-closed: '#465069'
  presence-home: '#7FD6A4'
  presence-away: '#7D879A'
  attention: '#F5C727'
  upcoming: '#8FD0F4'
  neutral: '#C3CAD6'
  fault: '#34101A'
  fault-ink: '#FFD7D7'
  fault-icon: '#FFB4B4'
  fault-outline: '#7A3B48'
  online: '#1F6B3E'
  online-ink: '#D6FFE4'
  offline: '#7A2432'
  offline-ink: '#FFE1E1'
  chart-other: '#66738F'
  chart-shutter: '#8595B5'
  dial-track: '#1F3157'
  dial-face: '#2A3350'
  dial-face-edge: '#1A2240'
typography:
  consigne: { fontFamily: Roboto, fontSize: 80px, fontWeight: 700, lineHeight: 1 }
  state: { fontFamily: Roboto, fontSize: 34px, fontWeight: 700, lineHeight: 1.1 }
  temperature: { fontFamily: Roboto, fontSize: 19px, fontWeight: 700, lineHeight: 1.1 }
  title: { fontFamily: Roboto, fontSize: 27px, fontWeight: 700, lineHeight: 1.15 }
  title-phase: { fontFamily: Roboto, fontSize: 25px, fontWeight: 700, lineHeight: 1.15 }
  title-sheet: { fontFamily: Roboto, fontSize: 22px, fontWeight: 700, lineHeight: 1.2 }
  section: { fontFamily: Roboto, fontSize: 18px, fontWeight: 700, lineHeight: 1.2 }
  card-title: { fontFamily: Roboto, fontSize: 17px, fontWeight: 700, lineHeight: 1.35 }
  body: { fontFamily: Roboto, fontSize: 15px, fontWeight: 400, lineHeight: 1.35 }
  body-sheet: { fontFamily: Roboto, fontSize: 16px, fontWeight: 400, lineHeight: 1.35 }
  tile-name: { fontFamily: Roboto, fontSize: 14px, fontWeight: 600, lineHeight: 1.2 }
  secondary: { fontFamily: Roboto, fontSize: 14px, fontWeight: 400, lineHeight: 1.35 }
  tile-state: { fontFamily: Roboto, fontSize: 13px, fontWeight: 400, lineHeight: 1.35 }
  caption: { fontFamily: Roboto, fontSize: 12px, fontWeight: 400, lineHeight: 1.2 }
rounded:
  room: 4px
  plan: 12px
  control: 14px
  card: 20px
  sheet: 22px
  pill: 999px
spacing:
  text: 4px
  filter: 6px
  tile: 8px
  card: 14px
  screen: 16px
  section: 22px
  sheet: 24px
components:
  tile:
    background: '{colors.surface}'
    color: '{colors.ink}'
    rounded: '{rounded.control}'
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
  sheet-offline:
    background: '{colors.fault}'
    color: '{colors.fault-ink}'
---

# NestorIA — Design

> **Conception validée** (VinZ & Caro, 23/12/2026). Teintes et police comprises.
>
> Référence visuelle : [design system NestorIA](https://claude.ai/artifact/AeLsYu8mAxUdXMDkKvV2DB), avec les composants et leurs règles d'usage. Il a deux thèmes, jaune et bleu : `accent-yellow` et `accent-blue` y sont un seul jeton, `accent`. En cas d'écart de valeur, ce fichier fait foi.

## Brand & Style

Une maison le soir : fond sombre, et la lumière là où une lampe est allumée. Le bandeau donne le moment de la journée ; le reste ne change pas.

NestorIA est un majordome, gardien du nid. Il a deux versions, sur le même fond gris-bleu estompé (VinZ & Caro, 23/12/2026) : **gilet jaune** pour un profil jaune ou inconnu, **gilet bleu** pour un profil bleu. Le cadrage montre le visage, le nœud papillon, les revers et la pochette blanche. Usages :

- icône de l'application, qui suit le profil (E06 AD-14). Image carrée avec de la marge, que le téléphone découpe lui-même : carré arrondi sur les Samsung de la maison, rond ailleurs ;
- portrait rond dans la première connexion, 96 px, toujours jaune, et dans la synthèse des réglages, 56 px, selon le profil ; en gris quand la maison ne répond pas ;
- icône des notifications : Android impose une silhouette d'une seule couleur, à dessiner et à valider.

Images de référence : [gilet jaune](identite/nestor-ia-jaune.png) et [gilet bleu](identite/nestor-ia-bleu.png), aussi dans le design system. VinZ & Caro acceptent qu'elles soient dans ce dépôt public, malgré la ressemblance avec le Nestor de Tintin (23/12/2026).

## Colors

- `{colors.accent-yellow}` ou `{colors.accent-blue}`, selon la personne, veut dire « lumière allumée ». Il sert aussi à l'action principale et à l'onglet actif.
- Les couleurs `phase-…` ne servent qu'au bandeau. Ses boutons inversent le fond et le texte ; de nuit, ils restent sombres.
- `{colors.shutter-open}` veut dire « volet ouvert, même en partie », pour les deux personnes.
- `{colors.chart-other}`, autres pièces d'un graphe, et `{colors.chart-shutter}`, volet ouvert dans l'historique, ne servent qu'à l'historique (story 7).
- `{colors.presence-home}`, trait continu, et `{colors.presence-away}`, trait pointillé, ne servent qu'au contour du plan. Le mot « Absents » double la couleur.
- `{colors.fault}` est réservé aux pannes et à la maison injoignable. `{colors.attention}` signale une alerte à surveiller et reste jaune pour les deux profils. Une lumière coupée au mur garde `{colors.surface}`.

## Typography

Roboto, la police d'Android, déjà sur le téléphone (choix confirmé par VinZ & Caro le 23/12/2026). Chaque rôle a un nom et un seul usage ; pas de taille sous `{typography.caption}`.

## Layout & Spacing

Trois tuiles par ligne à 390 px de large, séparées par `{spacing.tile}` ; deux si le texte est agrandi, davantage sur une tablette.

## Components

Le plan occupe la largeur de l'écran et garde la place des pièces, pas leurs dimensions exactes : deux rangées, chacune de hauteur égale. Une pièce fait au moins 48 dp de côté ; son nom passe à la ligne au lieu d'être coupé. Une lumière allumée colore la pièce comme sa tuile. Chaque volet d'une pièce y a la même icône à trois lattes que sur sa tuile, en petit. Un trait `{colors.background}` double le contour de la pièce choisie, pour rester lisible sur l'accent.

`{components.tile}` porte une icône, un nom et un état. Son fond change avec l'état, son texte aussi.

## Do's and Don'ts

- Mettre la couleur au service d'un état. Ne pas décorer avec l'accent.
- Garder les mêmes couleurs d'état sur tous les écrans d'une personne, synoptiques compris.
