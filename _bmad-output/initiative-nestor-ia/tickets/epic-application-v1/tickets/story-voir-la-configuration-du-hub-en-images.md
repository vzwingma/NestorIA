---
id: 13
type: story
title: "Voir la configuration du hub en images"
parent: epic-application-v1
covers: [E06-REQ-121, E06-REQ-122, E06-REQ-123, E06-REQ-124, E06-REQ-125]
okrs: [OKR-4]
invariants: [INV-3]
context: [_bmad-output/initiative-nestor-ia/tickets/epic-application-v1/epic-application-v1.md, _bmad-output/initiative-nestor-ia/tickets/epic-application-v1/arch-epic-application-v1/arch-epic-application-v1.md, _bmad-output/initiative-nestor-ia/tickets/epic-application-v1/ux-epic-application-v1/EXPERIENCE.md]
after: [2, 9]
refined: true
hitl: false
risk: low
---

# Voir la configuration du hub en images

> **Conception validée par VinZ & Caro le 31/12/2026** (AD-99 à AD-102). Construction demandée, après la version 1.0.0.

## Description

L'écran « Configuration du hub » dessine chacun des neuf éléments de la configuration au lieu d'en montrer le fichier YAML. Le fichier reste à un appui.

## Requirements

- **E06-REQ-121 — Configuration en image :** WHEN un administrateur ouvre un élément de la configuration, l'application shall le dessiner dans la forme retenue pour cet élément (AD-101).
- **E06-REQ-122 — Fichier à portée :** WHEN un administrateur choisit « Fichier », l'application shall afficher le texte de l'élément, tel que reçu du hub.
- **E06-REQ-123 — Noms de la maison :** L'application shall écrire dans la vue visuelle les noms des pièces, équipements et groupes, jamais leurs identifiants.
- **E06-REQ-124 — Élément illisible :** IF un élément ne peut pas être dessiné, THEN l'application shall le dire et afficher son texte.
- **E06-REQ-125 — Réglage non reconnu :** IF un élément contient un réglage que l'application ne connaît pas, THEN l'application shall le signaler et renvoyer à « Fichier ».

## Invariants & Boundaries

- Binding invariants : `INV-3` (identité obligatoire)
- Must not change : le hub, l'API, les fichiers `config/*.yaml` ; qui voit l'écran (administrateur, tablette et ordinateur, E06 AD-26, AD-29, AD-64) ; le masquage à distance (AD-30).
- Non-goal : modifier la configuration depuis l'application.
- Non-goal : montrer l'état actuel des équipements ou des scénarios ; les onglets Maison, État et Scénarios le font.

## Verification

| Case / ID | Input / Condition | Expected Observable Output | Check Method |
| --- | --- | --- | --- |
| E06-REQ-121, 123 | Les neuf fichiers du dépôt | Chaque écran se dessine, sans UUID visible | Tests unitaires sur `config/`, Playwright, captures |
| E06-REQ-122 | Appui sur « Fichier » | Texte identique à la réponse du hub | Playwright |
| E06-REQ-121 | Adresses et `sujet` « masqué » (à distance) | Mêmes dessins | Test unitaire |
| E06-REQ-124 | Fichier absent, YAML cassé ou champ obligatoire manquant | Message, puis texte du fichier | Test unitaire |
| E06-REQ-125 | Champ, déclencheur ou type inconnu ; fichier nouveau | « Un réglage n'est pas dessiné ici » | Test unitaire |

## References

- maquettes — https://claude.ai/artifact/WPG4EsvMBS9LyxGVdoMBnk et ux-epic-application-v1/mockups/configuration-*.png
- conception — _bmad-output/initiative-nestor-ia/tickets/epic-application-v1/arch-epic-application-v1/arch-epic-application-v1.md, section Story 13 (AD-99 à AD-102)

## Notes

- Decision: 2026-12-31 (VinZ & Caro, sur carte) — équipements en tableau par pièce, plutôt que sur le plan.
- Decision: 2026-12-31 (VinZ & Caro, sur carte) — scénarios en grille de la journée, plutôt qu'en phrases « quand, seulement si, alors ». La grille porte le nom des scénarios et les protections des volets.
- Decision: 2026-12-31 (VinZ & Caro) — les sept autres écrans conviennent.
- Decision: 2026-12-31 (VinZ & Caro, sur carte) — conception validée, à construire après la version 1.0.0.
