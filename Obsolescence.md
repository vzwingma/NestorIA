# Obsolescence

**Cette page fait foi.** Les fichiers cités sont dans le [dépôt](https://github.com/vzwingma/NestorIA).

NestorIA doit rester à jour sans intervention (INV-9). Décidé par VinZ & Caro le 19/12/2026 : mises à jour hebdomadaires, fusion automatique quand la CI est verte.

## Ce qui tourne tout seul

| Quoi | Où | Quand |
|---|---|---|
| Mises à jour des dépendances : modules Go (`composants/hub/`, `composants/cloud/`), npm (`tests/playwright/`), images de base (`composants/hub/Dockerfile`), images tierces de la pile (`deploy/pi/`), actions GitHub | `.github/dependabot.yml` | chaque lundi à 6 h (Paris) |
| Fusion des versions mineures et correctives, puis publication de l'image (si elle change) et déploiement sur le Pi par Portainer | `.github/workflows/dependances.yml` | dès que le workflow Hub est vert sur la PR |
| Alertes et correctifs de sécurité | Dependabot security updates (réglage du dépôt) | à la publication d'une alerte |

Les versions **majeures** arrivent dans des PR séparées, sans étiquette `fusion-auto` : elles se relisent et se fusionnent à la main. Pour en fusionner une automatiquement après relecture, ajouter l'étiquette `fusion-auto` et relancer le workflow Hub sur la PR.

## Contrôles qui bloquent la publication

Une vulnérabilité fait échouer le workflow Hub, donc ni fusion automatique ni publication :

- **Go** : `govulncheck` (jobs Tests du hub et de l'API distante), toute vulnérabilité connue atteignable par le code, bibliothèque standard comprise.
- **npm** : `npm audit --audit-level=high` (job Pile Docker), niveau élevé ou critique.
- **Images** : Trivy sur les images du hub et du simulateur (job Pile Docker), niveau élevé ou critique ayant un correctif.

## Ce que Dependabot ne sait pas faire

Quand une dépendance transitive vulnérable est figée par une dépendance directe déjà à jour, Dependabot échoue (`security_update_not_possible`). On force alors la version corrigée par un `overrides` npm (ou un `replace` Go) et on le retire dès que la dépendance directe embarque le correctif. Overrides en place : `tests/playwright/package.json` (dépendances de `@usebruno/cli` 4.4.0, PR 9).

## Réglages du dépôt nécessaires

Settings → Advanced Security : *Dependabot alerts* et *Dependabot security updates* activés. Rien d'autre : les permissions sont déclarées dans chaque workflow.

Hors périmètre pour l'instant (epic exploitation) : Raspberry Pi OS, Zigbee2MQTT, deCONZ, firmwares.
