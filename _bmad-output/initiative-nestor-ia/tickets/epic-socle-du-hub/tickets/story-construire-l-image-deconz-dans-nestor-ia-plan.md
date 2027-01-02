---
title: "Construire l'image deCONZ dans NestorIA"
type: feature
created: 2027-01-02
status: in-progress
baseline_revision: 3841059039146b2fedba78b28e9a5bb15dba8b91
context: [_bmad-output/initiative-nestor-ia/tickets/epic-socle-du-hub/arch-epic-socle-du-hub/story-11-image-deconz.md, composants/deconz/README.md]
---

# Plan

- [x] Fork : version stable 2.33.2 et `/topology`, essai à chaque PR, montée de version du lundi, release ([PR 7](https://github.com/vzwingma/deCONZ-rest-plugin/pull/7), release v2.33.2-nestor-ia.1).
- [x] NestorIA : `composants/deconz/` et workflow `deconz.yml`.
- [ ] CI verte sur la PR : construction, essai, Trivy.
- [ ] Première image publiée et signée.
- [ ] Après la bascule (story 10), avec VinZ & Caro sur place : PR qui remplace l'image du service `deconz` par `vzwingmann/nestor-ia-deconz`, puis constat des 17 équipements et de la carte.
- [ ] Désactiver `build-deconz.yml` dans `domotique` (VinZ & Caro).

## Vérifications

- Montée de version simulée dans le fork sur le code actuel d'origine : seuls nos fichiers diffèrent.
- L'essai refuse le plugin d'origine, sans `/topology`, et accepte celui du fork (CI ARM64).
- `hub.yml`, la pile et le code du hub ne changent pas : la fusion ne redémarre rien sur le Pi.

## Vérification de conception

Aucun module Go, route ni donnée modifié : aucun écart de conception côté hub.
