---
title: "Conception technique de l'epic E07 : accès invité par QR code"
template: arch-epic
status: accepted
created: "2026-12-25"
updated: "2026-12-25"
sources:
  - _bmad-output/initiative-nestor-ia/tickets/epic-pass-invite/epic-pass-invite.md
  - docs/architecture/adr/0005-jetons-identite-emis-par-le-hub.md
  - docs/architecture/adr/0015-api-locale-relayee-a-distance.md
  - docs/architecture/adr/0021-role-porte-par-le-profil.md
  - deploy/aws/distant.yaml
  - composants/cloud/internal/api/api.go
---

# Conception technique de l'epic E07 : accès invité par QR code

> **Conception validée par VinZ & Caro le 25/12/2026 : QR code seul.** La story 2 (Google) se construira à leur demande. Décisions AD-1 à AD-9, [ADR-0022](../../../../../docs/architecture/adr/0022-pass-invite-verifie-par-le-cloud-et-le-hub.md).

**En bref.** L'administrateur crée un invité sur le web ; le hub fabrique un code de 5 minutes, affiché en QR code. Le téléphone de l'invité ouvre le site NestorIA et échange ce code contre un pass signé par le hub. Le pass passe par AWS, comme les accès de la famille, mais sans compte. Le hub garde la liste des invités et peut en retirer un à tout moment.

## Parcours

| Étape | Qui | Ce qui se passe |
| --- | --- | --- |
| 1 | Administrateur, web ou tablette | Réglages → Invités → « Inviter » : un repère facultatif, une durée, « reste à la maison » |
| 2 | Écran de l'administrateur | QR code et temps restant ; il devient « Relié » dès que l'invité est entré |
| 3 | Invité | Il vise le QR code avec l'appareil photo et touche le lien |
| 4 | Téléphone de l'invité | La page s'ouvre sur la maison : lumières, volets, chauffage ; en haut, la date de fin |
| 5 | Administrateur | La liste montre chaque invité, sa fin, et « Retirer » |

```mermaid
sequenceDiagram
  participant A as Administrateur (web, tablette)
  participant C as API distante (AWS)
  participant H as Hub
  participant I as Téléphone de l'invité
  A->>C: créer un invité (compte Google)
  C->>H: requête relayée
  H-->>A: code signé, 5 minutes, usage unique
  A->>A: affiche le QR code
  I->>I: scanne, ouvre le site NestorIA
  I->>C: échanger le code
  C->>C: signature et date contrôlées
  C->>H: échange
  H-->>I: pass invité, avec date de fin
  I->>C: allumer une lampe (pass)
  C->>H: requête et pass
  H->>H: pass, liste des invités, rôle
  H-->>I: état confirmé
```

## Constats

| Constat (commit `5c8675f`) | Conséquence |
| --- | --- |
| Toutes les routes d'AWS exigent un jeton Cognito du groupe `administrateurs` | L'invité, sans compte, a besoin de routes à part (AD-3) |
| Le portier refuse tout compte Google non rattaché à la main (E05 AD-14) | Le compte Google d'un invité ne passe pas par Cognito (AD-8) |
| Le hub applique déjà le rôle `invite` à chaque route (E06 AD-63) | Aucun nouveau droit à écrire |
| Le hub refuse un message qui contient un champ inconnu | Le hub est mis à jour avant AWS ; c'est l'ordre du workflow Hub |
| L'accès distant n'admet que GET, POST et PUT | « Retirer » est un `PUT`, comme l'état d'un scénario |
| `ecranLarge` ne regarde que la taille de l'écran | Il tiendra compte du rôle (AD-7) |

## Modèle et API

Le hub garde les invités dans `/donnees/invites.json` :

| Champ | Sens |
| --- | --- |
| `id` | UUID ; c'est aussi le `sujet` du pass et l'auteur au journal |
| `repere` | Facultatif, 30 caractères : « Week-end de janvier » |
| `creePar`, `creeLe` | Administrateur et date |
| `finLe` | Fin de l'accès ; absente pour un invité régulier |
| `present` | Compte comme présent à la maison (AD-6) |
| `etat` | `attendu` (code non utilisé), `actif`, `retire` ; « terminé » se déduit de `finLe` |
| `code`, `codeFinLe` | Identifiant du dernier code et sa fin ; vide une fois utilisé |
| `google` | Story 2 : identifiant Google opaque, jamais l'adresse |

| Route du hub | Rôle | Usage |
| --- | --- | --- |
| `GET /api/v1/invites` | Administrateur | Liste, avec l'état de chacun |
| `POST /api/v1/invites` | Administrateur | Crée l'invité ; rend l'`id`, le code et sa fin |
| `POST /api/v1/invites/{id}/code` | Administrateur | Nouveau code pour un invité encore actif : autre téléphone, données effacées |
| `PUT /api/v1/invites/{id}/etat` | Administrateur | `{"etat": "retire"}` |
| `POST /api/v1/invites/echange` | Aucun jeton : le code fait foi | Rend le pass |
| `GET /api/v1/invites/cle` | API distante | Clé publique du hub, pour vérifier codes et pass |

À AWS, les requêtes d'invités arrivent sous `/invite/api/v1/…`. Refus : `code_invalide` (faux, déjà utilisé ou périmé, sans dire lequel), `pass_termine`, `role_insuffisant`.

## Décisions de la story 1

### AD-1 — L'invité passe par le site en ligne, avec ou sans le Wi-Fi de la maison
- **Binds:** E07-REQ-03, INV-2
- **Prevents:** une page qui marche ou non selon le téléphone et le réseau de l'invité.
- **Rule:** Le QR code contient `https://<site>/invitation#<code>`. L'appareil photo de tout téléphone l'ouvre, sans mot de passe Wi-Fi à donner.
- **Rule:** Le code est dans la partie `#` : il n'est envoyé ni au site, ni dans ses journaux. La page l'efface de l'adresse avant de l'échanger.
- **Conséquence à connaître :** l'invité peut commander la maison d'où qu'il soit, volets et chauffage compris, jusqu'à la fin de son accès.
- **Limite :** sans internet à la maison, l'invité n'a pas accès. La famille, si.

| Critère | **A. Site en ligne (retenu)** | B. Page servie par le hub, sur le Wi-Fi |
| --- | --- | --- |
| Connexion chiffrée, sans avertissement | Oui | Non |
| Wi-Fi à donner | Non | Oui |
| Marche sans internet | Non | Oui |
| Commandes hors de la maison | Oui, jusqu'à la fin | Non |
| Compte Google ensuite (story 2) | Même page | Une seconde voie à construire |

### AD-2 — Un code court, puis un pass, tous deux signés par le hub
- **Binds:** E07-REQ-01, 03, 04, E05-REQ-31, ADR-0005
- **Prevents:** un QR code photographié qui servirait plus tard, ou à deux téléphones.
- **Rule:** Le code est un jeton Ed25519 de type `invitation`, valable 5 minutes. Le hub ne l'accepte qu'une fois : l'échange l'efface de la liste avant de rendre le pass.
- **Rule:** Le pass est un jeton de type `invite`, avec l'`id` de l'invité et sa fin. Un pass n'est jamais accepté comme jeton d'appareil, ni l'inverse, ni un code comme pass.
- **Rule:** Un nouveau code annule le précédent, pas les téléphones déjà reliés.
- **Rule:** Horloge du hub non synchronisée : aucun code ni pass n'est émis.
- **Rule:** Sur un navigateur déjà relié à la maison, la page demande avant de remplacer l'accès.

### AD-3 — Deux contrôles : AWS vérifie la signature, le hub décide
- **Binds:** E07-REQ-05, 07, 09, INV-3, E05-REQ-12, 14, ADR-0022
- **Prevents:** des inconnus qui feraient travailler le Pi, ou un accès retiré qu'AWS laisserait passer.
- **Rule:** Les routes `/invite/api/v1/` n'ont pas le contrôle Cognito. La fonction vérifie la signature, le type et la date du code ou du pass, et refuse le reste sans rien envoyer à la maison.
- **Rule:** Elle demande la clé publique du hub par le canal existant, la garde une heure et la redemande au plus une fois par minute si la clé a changé. Aucune valeur à recopier à la main.
- **Rule:** Le hub reçoit le pass et refait tout le contrôle, puis cherche l'invité dans sa liste. Il ne se fie pas à AWS pour un invité.
- **Rule:** Ces routes ont leur propre limite, 2 requêtes par seconde et 5 en pointe : une attaque ne gêne pas la famille.
- **Exception à E05-REQ-12 :** le code et le pass passent par AWS, comme prévu par l'ADR-0005. Ils n'y sont ni gardés ni journalisés. Les jetons des téléphones de la famille restent à la maison.

### AD-4 — La liste des invités vit sur le hub
- **Binds:** E07-REQ-02, 06, 07, 10, INV-6
- **Prevents:** une image du hub à publier pour chaque invité, ou des invités dans un dépôt public.
- **Rule:** `invites.json` est écrit à la création, à l'échange et au retrait, jamais à chaque requête. Il fait partie de la sauvegarde quotidienne.
- **Rule:** Retirer un invité bloque sa requête suivante. Un invité terminé ou retiré quitte la liste après 30 jours.
- **Rule:** Créer, relier, retirer : une ligne au journal, avec l'administrateur ou l'invité. 20 invités actifs au plus.
- **Vie privée :** le repère passe par AWS sans y être gardé ni journalisé. L'écran conseille un repère sans nom de personne (OQ-16).

### AD-5 — Une durée choisie à la création
- **Binds:** E07-REQ-06
- **Prevents:** un accès oublié qui resterait ouvert.
- **Rule:** Quatre durées : 1 jour (par défaut), 3 jours, 1 semaine, 1 mois. La story 2 ajoute « Régulier », sans date de fin.
- **Rule:** La durée ne se prolonge pas : on crée un nouvel invité.

### AD-6 — Un invité compte comme présent si on le dit
- **Binds:** E07-REQ-11, INV-10, OQ-11
- **Prevents:** une maison qui s'éteint alors qu'un invité y est seul, ou qui ne passe plus jamais en Absents à cause d'un invité régulier.
- **Rule:** « Reste à la maison » est coché par défaut pour 1 jour, 3 jours et 1 semaine. Coché : tant que l'accès est actif, le hub ne passe pas en Absents. À la fin ou au retrait, il réévalue la présence.
- **Rule:** Non coché par défaut pour 1 mois ; jamais proposé pour un invité régulier.
- **Précise INV-10 :** la règle vaut pour un pass « présent », non pour tout pass actif.
- **Limite :** la page passe par internet, donc le hub ne peut pas savoir si l'invité est vraiment sur place.

### AD-7 — L'invité garde les écrans du téléphone
- **Binds:** E07-REQ-08
- **Prevents:** la mise en page tablette pour un invité qui ouvre le lien sur un grand écran.
- **Rule:** Avec le rôle `invite`, la page reste sur une colonne, centrée, large de 480 points au plus.
- **Rule:** Les onglets sont ceux de l'invité (E06 story 9), sur le web : Maison, Températures, État, Scénarios en lecture seule, Réglages.
- **Rule:** « Inviter » et la liste ne s'affichent que pour un administrateur, sur le web et la tablette.

## Décisions de la story 2 : l'invité régulier et Google

### AD-8 — Google rend un pass, il ne crée pas de compte NestorIA
- **Binds:** E07-REQ-12, 13, 14, E05 AD-14
- **Prevents:** un portier assoupli, ou un invité dans le groupe des administrateurs.
- **Rule:** L'administrateur choisit « Régulier » à la création. Lui seul en décide. La page de l'invité propose alors « Garder mon accès avec Google », et on peut passer.
- **Rule:** La page demande à Google une preuve d'identité, sans passer par Cognito. L'API distante la vérifie et transmet au hub le seul identifiant Google, opaque. Ni nom ni adresse.
- **Rule:** Le hub l'attache à l'invité relié par son pass. Un identifiant ne sert qu'à un invité.
- **Rule:** Plus tard, « Je suis invité », puis Google : le hub reconnaît l'identifiant et rend un nouveau pass de 30 jours. Inconnu, retiré ou terminé : refus.
- **Rule:** Sans Google, le pass d'un invité régulier dure aussi 30 jours ; ensuite, un nouveau QR code.

| Critère | **A. Google rend un pass (retenu)** | B. Compte Cognito pour chaque invité |
| --- | --- | --- |
| Comptes de la famille et portier | Inchangés | Portier à assouplir |
| Une fonction peut créer des comptes | Non | Oui |
| Droits de l'invité | Toujours décidés par le hub | Un groupe de plus dans AWS |
| Retirer un invité | Un geste, dans NestorIA | NestorIA et Cognito |
| Écran de Google | Au nom de NestorIA | Au nom d'amazoncognito.com |

### AD-9 — Une étape humaine chez Google
- **Rule:** Une personne ajoute l'adresse du site aux adresses de retour du client OAuth, dans la console Google. C'est la seule étape à la main de l'epic.

## Livraison

| Étape | Contenu | Met à jour le Pi | À faire par VinZ & Caro |
| --- | --- | --- | --- |
| 1 | Story 1 : hub, API distante, site | Oui, seul | Rien, puis essai |
| 2 | Story 2 : Google | Oui, seul | L'adresse de retour chez Google |

- La CI met à jour le hub avant AWS et le site. Entre les deux, la page invitée répond « à mettre à jour ».
- Retour arrière : annuler la PR. Les invités créés n'ont alors plus accès ; la famille ne voit rien.
- Aucune ressource AWS nouvelle : des routes sur l'API et la fonction existantes. Une heure d'écran d'invité par jour coûterait environ 0,20 $ par mois, comme pour la famille.

## Tests et recette

- **Unitaires :** code réutilisé, périmé, falsifié ; pass présenté comme jeton d'appareil et inversement ; fin, retrait, horloge non synchronisée ; présence avec et sans « reste à la maison ».
- **Intégration :** chaque route avec les trois rôles et avec un pass, par le canal distant ; `invites.json` relu après redémarrage.
- **API distante :** signature fausse refusée sans message au hub ; clé changée ; rien du code ni du pass dans les journaux.
- **Playwright :** du bouton « Inviter » à la lampe allumée, dans deux navigateurs ; grand écran en une colonne ; second scan refusé.
- **Bruno :** une requête par route.
- **Réel :** un Android et un iPhone.

## À vérifier au début du build

- Safari peut effacer les données d'un site après 7 jours sans visite : l'invité aurait alors besoin d'un nouveau code. À essayer sur un iPhone.
- Certaines applications de scan ouvrent la page dans leur propre fenêtre, qui ne garde pas l'accès. L'appareil photo ouvre le vrai navigateur ; l'écran le conseille.
- Story 2 : preuve d'identité rendue par Google directement à la page, et sa vérification dans la fonction.

## Vérification de conception

- `architecture-hub` : un module `invites`, appelé par `api` et lu par `presence`. À déclarer au build, après cette validation.
- `erd-modele` : l'entité « invité ».
- `architecture-globale` : l'invité passe par le site et l'API distante, déjà dessiné ; à relire.
- Au build : `docs/architecture/architecture.md` §7, PRD (UJ-8, INV-10, « Pass invité »), `openapi.yaml`, `docs/hub/api.md`, `docs/hub/modele-donnees.md`, wiki.

## Questions tranchées par la validation du 25/12/2026

| Question | Décidé |
| --- | --- |
| L'invité a-t-il accès hors de la maison ? | Oui, jusqu'à la fin de son accès (AD-1) |
| Quelles durées ? | 1 jour, 3 jours, 1 semaine, 1 mois (AD-5) |
| Un invité empêche-t-il le passage en Absents ? | Oui si « reste à la maison » est coché (AD-6) |
| Qui peut enregistrer un compte Google ? | L'invité que l'administrateur a déclaré régulier (AD-8) |
