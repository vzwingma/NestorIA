# NestorIA, le gardien de votre nid

<img src="img/nestor-ia.webp" alt="Nestor, le gardien de votre nid" width="300">

NestorIA est l'application domotique familiale qui remplace Domoticz : un **hub local en Go** pilote la maison sans internet, **AWS** ajoute l'accès distant, l'application mobile, l'IA (Claude) et Signal. Projet personnel, open source par commodité, pas un produit.

> **Qui fait foi ?** Les pages [Déploiement](Deploiement), [Exploitation](Exploitation) et [Obsolescence](Obsolescence) vivent ici : ce wiki est leur seule source. Architecture, modèle de données et API sont des résumés du dépôt [vzwingma/NestorIA](https://github.com/vzwingma/NestorIA), qui prime en cas d'écart.

## Où en est le projet

Seul le socle du hub est construit (epic E01) : pilotage local avec accusé, jetons d'identité, journal, API OpenAPI, images Docker signées, pilotage des vrais équipements Zigbee par deCONZ, et groupes de lumières (story 1.2 ; vérification sur le Pi : [Exploitation](Exploitation)). Tout le reste (Freebox, supervision, Tydom, cloud, application, IA, Signal) est planifié. Les décisions d'architecture (ADR), la vision, la feuille de route et le guide de développement restent dans le dépôt.

## Sommaire

| Page | Contenu |
|---|---|
| [Architecture](Architecture) | Diagramme interactif de l'architecture du hub |
| [Modèle de données](Modele-de-donnees) | Diagramme interactif du modèle (pièces, équipements, groupes) |
| [API locale](API-locale) | Routes, commandes, erreurs, journal |
| [Déploiement](Deploiement) | Images signées, pile Portainer sur le Raspberry Pi |
| [Exploitation](Exploitation) | Jetons, vérifications, mesures de latence, supervision, CI |
| [Obsolescence](Obsolescence) | Mises à jour automatiques, contrôles de vulnérabilités |
| [Diagrammes](Diagrammes) | Pages interactives (GitHub Pages) ; l'analyse de code n'a pas été régénérée pour le commit `570678d` |

## Conventions du projet

- Documentation, commentaires, commits et identifiants du domaine en **français** (`equipements`, `capacite`, `commandes`).
- Pièces, équipements et groupes sont identifiés par **UUID**, avec un alias facultatif ; jamais par nom ni slug.
- Nommage : `NestorIA` quand la casse compte, `nestor-ia` en minuscules (images, conteneurs, volumes, dossiers), `NESTOR_IA_*` pour les variables d'environnement. Jamais `nestoria`.
- Aucune poussée sur `main` : une branche et une PR par changement.
- Aucun script d'installation `.sh` ni service systemd : le déploiement passe uniquement par les images Docker Hub et la pile Portainer.
- L'espace Docker Hub est `vzwingmann` (deux « n »), pas `vzwingma` comme GitHub.

