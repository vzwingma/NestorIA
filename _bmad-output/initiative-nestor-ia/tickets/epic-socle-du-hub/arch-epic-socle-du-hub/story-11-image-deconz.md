---
title: "Conception : image deCONZ construite dans NestorIA, plugin dans le fork (E01, story 11)"
status: draft
created: "2027-01-02"
updated: "2027-01-02"
---

# Story 11 : image deCONZ construite dans NestorIA

Story : [Construire l'image deCONZ dans NestorIA](../tickets/story-construire-l-image-deconz-dans-nestor-ia.md), E01-REQ-92 à 97. Validée par VinZ & Caro le 02/01/2027 avec l'option B, « Garder le fork ». Elle suit la story 10, qui fixe l'image par son empreinte (AD-51) et laissait sa construction à plus tard.

## Constats du 02/01/2027

| Constat | Preuve | Conséquence |
| --- | --- | --- |
| L'image publiée le 28/12 n'est pas une 2.33.2 stable : son plugin contient du code d'origine non publié | `button_event`, postérieur à `v2.33.2`, est dans le `.so` ; la branche `deploy` du fork compte 38 changements de ce type | Construire depuis l'étiquette stable |
| La synchronisation hebdomadaire du fork échouera à la prochaine version stable | Rejeu des 44 commits sur le code actuel d'origine : arrêt au premier commit déjà présent | À remplacer ou à réparer |
| Annuler ces 38 changements sur `deploy` serait un piège | Git tient un changement fusionné puis annulé pour déjà fusionné : la fusion suivante ne le ramènerait pas | Ne pas réparer par une annulation |
| `/topology` tient en un correctif de 237 lignes ajoutées | Appliqué sans conflit sur `v2.33.2` et sur le code actuel d'origine | Correctif facile à porter |
| La PR d'origine qui propose `/topology` (#8670) est ouverte, sans relecture | GitHub | L'ajout reste à notre charge |
| Le système de l'image date de juillet 2026 | OpenSSL 3.0.20-1~deb12u2 ; Debian publie 3.0.22-1~deb12u2 | Mettre à jour les paquets à la construction |
| Deux dépendances d'origine ne sont pas figées | `deconz-lib` suit `main`, `actor_model` suit `master` | Les figer par commit |
| deCONZ démarre sans clé ConBee et répond en une seconde | Essai avec `deconzcommunity/deconz:2.33.2` : `/config` répond, `/topology` renvoie « not available » | La CI peut essayer l'image et détecter un correctif absent |
| Docker Hub étiquette les bêtas comme des versions normales | `2.33.0` et `2.33.1` y sont ; GitHub les nomme `-beta` | Dependabot proposerait des bêtas |
| L'image est fabriquée par le dépôt `domotique`, qui doit devenir privé | Provenance de l'image | Il peut continuer tant que le fork reste public, mais ses constructions entrent dans le quota gratuit de GitHub |

Limite : la compilation complète n'a pas pu être refaite ici, le réseau de la session refusant des sites nécessaires (Debian, sqlite.org, sr.ht). Elle sera le premier essai du build. La recherche du commit de `deconz-lib` par date, elle, donne bien le commit déjà figé dans le fork.

## Options

| | A. Tout dans NestorIA (proposée, écartée) | B. Garder le fork (choisie) |
| --- | --- | --- |
| Principe | NestorIA prend le code d'origine à l'étiquette stable et y applique le correctif `/topology` | Le plugin est compilé et essayé dans le fork, puis repris par NestorIA |
| Nouvelle version | Une PR change un numéro ; la CI dit si le correctif s'applique | PR dans le fork, puis PR dans NestorIA |
| À entretenir | Un Dockerfile, un correctif, un workflow | Le fork, sa règle, sa synchronisation, son jeton, et l'image dans NestorIA |
| Renovate sur le fork | Devient inutile | Reste utile pour les actions GitHub |
| Fork | Gardé en l'état, non utilisé, archivable | Source du plugin |

## Décisions

### AD-54 — Une seule branche, l'arbre stable et nos ajouts

- **Binds:** E01-REQ-92
- **Rule:** La branche `deploy` du fork contient l'arbre d'une version stable, plus `/topology`, `nestor-ia/` et nos workflows. `nestor-ia/versions.env` donne la version et les commits figés de `deconz-lib` et d'`actor_model`.
- **Rule:** Une montée de version applique nos ajouts à l'arbre de la nouvelle version. Ce n'est pas une fusion Git : elle ne ramènerait pas les changements d'origine déjà fusionnés puis retirés. Le bouton « Sync fork » ne sert plus.
- **Écart avec l'option présentée:** une seule branche au lieu d'une par version ; ni la branche par défaut, ni la règle GitHub, ni Renovate ne changent à chaque version.

### AD-55 — Plugin publié par le fork, image par NestorIA

- **Binds:** E01-REQ-92, E01-REQ-95, E01-REQ-96
- **Rule:** Après fusion, le fork publie le plugin ARM64 dans une release `v<version>-nestor-ia.<n>`.
- **Rule:** `composants/deconz/Dockerfile` part de `deconzcommunity/deconz:<version>` fixée par empreinte, met à jour les paquets Debian et y copie ce plugin, fixé par son SHA-256.
- **Rule:** L'image est `docker.io/vzwingmann/nestor-ia-deconz:<version>-<date>-<commit>`, ARM64. Signature cosign, provenance et SBOM comme le hub (INV-7).
- **Rule:** L'image démarre sans root (`NON_ROOT=1`, utilisateur 1000), ce qu'AD-52 croyait impossible. Essayé le 02/01/2027 sur un dossier neuf, sans clé Zigbee. L'accès à la ConBee passe par `group_add: dialout`, à vérifier sur le Pi.

### AD-56 — Essai dans la CI

- **Binds:** E01-REQ-94
- **Rule:** Chaque PR du fork compile le plugin sur une machine ARM64 et démarre deCONZ sans ConBee : version lue dans `/config`, clé créée, `/topology` en 200 avec une liste `links`. NestorIA refait cet essai sur l'image, avec l'analyse Trivy, seulement si `composants/deconz/` change.
- **Limite:** la CI n'a pas de réseau Zigbee : ni appairage, ni commande réelle, ni contenu de la carte. D'où AD-58.

### AD-57 — Nouvelles versions et correctifs Debian

- **Binds:** E01-REQ-93, E01-REQ-95
- **Rule:** Chaque lundi, le fork lit les étiquettes d'origine sans suffixe ; une version stable plus récente ouvre une PR, et une issue si nos ajouts ne s'appliquent plus.
- **Rule:** Chaque lundi aussi, NestorIA ouvre une PR si le fork a publié une release plus récente. Sinon, l'image est reconstruite ; elle n'est publiée que si la liste des paquets a changé. Dependabot ignore `composants/deconz/`, à cause des bêtas.

### AD-58 — Installation décidée par VinZ & Caro

- **Binds:** E01-REQ-97, précise AD-51
- **Rule:** Une image publiée ouvre une PR qui change seulement l'empreinte du service `deconz` dans `deploy/pi/docker-compose.yml`. Claude peut fusionner la PR de version si la CI est verte ; la PR d'empreinte attend l'accord de VinZ & Caro, car elle redémarre deCONZ : Zigbee coupé une à deux minutes.
- **Rule:** Retour arrière : annuler cette PR. Une montée de version peut faire évoluer la base de deCONZ : vérifier d'abord que la sauvegarde de la veille existe (AD-53).

### AD-59 — Fin de la fabrication dans `domotique`

- **Rule:** Après l'installation réussie de la première image, VinZ & Caro désactivent `build-deconz.yml` dans `domotique`. L'ancienne image reste sur Docker Hub pour le retour arrière.

## Ordre

1. Fork : version stable, essais et montée de version.
2. NestorIA : construction et essais de l'image, sans effet sur le Pi.
3. Story 10 : bascule de pile avec l'image actuelle. Un seul changement à la fois.
4. Installation de la nouvelle image, avec VinZ & Caro sur place.

## Vérification de conception

Aucun code du hub, route, test Bruno ou Playwright modifié. Diagramme global : la source de l'image deCONZ change, à reporter après validation. Un ADR n'est pas nécessaire : l'[ADR-0031](../../../../../docs/architecture/adr/0031-deconz-conserve-bascule-suspendue.md) garde le fork, dont l'entretien est désormais automatisé.
