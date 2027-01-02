# API locale du hub

API REST JSON servie par le hub sur le réseau de la maison, sans internet, en HTTP (port 8080) et en HTTPS (port 8443, [autorité propre à la maison](#appareils)). Contrat de référence : [`composants/hub/internal/api/openapi.yaml`](../../composants/hub/internal/api/openapi.yaml), publié par le hub (`GET /api/v1/openapi.yaml`) et vérifié par la CI. Modèle et valeurs possibles : [modele-donnees.md](modele-donnees.md). Description validée par VinZ & Caro le 19/12/2026.

## Principes

- Préfixe versionné `/api/v1` ; une rupture de contrat crée `/api/v2`, jamais une modification silencieuse.
- Chaque requête, sauf l'échange d'un code d'appairage, porte `Authorization: Bearer <jeton>` : jeton d'appareil JWT signé EdDSA par le hub ([ADR-0005](../architecture/adr/0005-jetons-identite-emis-par-le-hub.md)). Sans jeton valide : 401, aucune action, refus journalisé.
- Ressources et champs en français, en camelCase (`pieceId`, `delaiMs`), identifiants UUID.
- Une route existante appelée avec une méthode non prévue répond 405 avec l'en-tête `Allow` (401 sans jeton).
- Une commande de lumière est synchrone : la réponse 200 arrive quand l'équipement a confirmé le nouvel état, au plus tard après 2 s. Un volet met plusieurs secondes à arriver : la réponse 202 arrive quand la box Tydom accepte la commande, au plus tard après 5 s (E02 AD-5).
- Erreurs au format RFC 9457 (`application/problem+json`) avec un champ `motif` stable.
- Chaque route a sa requête Bruno ([`tests/bruno`](../../tests/bruno)), son test d'intégration et un parcours Playwright ([`tests/playwright`](../../tests/playwright)) ; la CI échoue sinon.
- Les requêtes Bruno visent le hub de l'environnement choisi : `local` (pile de tests, maison simulée) ou `pi` (vrai hub du Pi, `http://192.168.1.83:8080`). Les pièces et équipements sont des variables d'environnement (`lumiere`, `pieceSalon`, `lumiereDeconz`, `climatDeconz`, `volet`, `thermostat`, `groupe_volets_salon`, `groupe_lumieres_salon`), jamais écrits dans les requêtes : la même collection sert aux tests (faux deCONZ et simulateur) et à la recette sur les vrais équipements. Avec `pi`, `lumiere` est la Lumière TV G., `lumiereDeconz` la Lumière Salon `climatDeconz` le capteur du salon, `volet` le Volet Salon G et `groupe_volets_salon` Volets Salon : le dossier `tydom` déplace de vrais volets (`bru run --env pi --env-var jeton=<jeton>`). Un nouvel équipement visé par une requête = une variable dans les deux environnements.
- Aucune route n'écrit la configuration : les YAML restent la source de vérité.

## Routes

| Méthode | Route | Rôle | Réponses | Story |
|---|---|---|---|---|
| GET | `/api/v1/hub` | Version du hub en service | 200, 401 | 6.1 |
| GET | `/api/v1/profil` | Profil de l'appelant : `{ "id", "alias", "couleur": "jaune"\|"bleu", "role" }`, retrouvé par le sujet du jeton ; `role`, le rôle appliqué, est toujours présent, et seul sans profil | 200, 401 | 6.1 |
| PUT | `/api/v1/profil/courriel` | `{ "courriel" }` : adresse Google de l'appelant, 254 caractères au plus, gardée par personne (rôle `utilisateur`, local ou distant). Pour l'affichage seulement, jamais les droits ; ni au journal ni dans les logs, seul un changement est journalisé, sans elle | 204, 400, 401, 403, 413, 500, 503 | 5.7 |
| GET | `/api/v1/maison` | Tout l'accueil en une lecture : `version`, `statuts`, `pieces`, `equipements`, `groupes`, `alertes` (50 dernières ouvertes ; vide pour un invité), dans la forme des routes séparées, et `coupeesAuMur` (lumières coupées au mur), `techniqueADistance` (vues techniques ouvertes à distance) | 200, 401 | 5.3 |
| GET | `/api/v1/pieces` | Liste des pièces, avec la `mesure` de leur capteur climat (1.5) | 200, 401 | 1.1 |
| GET | `/api/v1/equipements` | Équipements avec état et disponibilité ; filtre `?pieceId=` | 200, 400, 401 | 1.1 |
| GET | `/api/v1/equipements/hors-inventaire` | Équipements vus par une passerelle sans entrée dans la configuration ; aucune commande possible | 200, 401 | 1.5 |
| GET | `/api/v1/equipements/{id}` | Un équipement | 200, 401, 404 | 1.1 |
| POST | `/api/v1/equipements/{id}/commandes` | Commander une capacité ; réponse = état confirmé, ou mouvement d'un volet (2.1) | 200, 202, 400, 401, 404, 409, 413, 422, 503, 504 | 1.1 |
| GET | `/api/v1/configuration` | Fichiers YAML chargés et leur empreinte, pour l'écran technique | 200, 401 | 1.1 |
| GET | `/api/v1/journal` | Dernières entrées, la plus récente d'abord ; `?limite=` 1 à 500, 50 par défaut ; `?type=` `commande`, `securite` ou `scenario` (3.2) | 200, 400, 401 | 1.1 |
| GET | `/api/v1/openapi.yaml` | Le contrat de cette version | 200, 401 | 1.1 |
| GET | `/api/v1/groupes` | Groupes, membres et état (commun ou mixte) | 200, 401 | 1.2 |
| GET | `/api/v1/groupes/{id}` | Un groupe | 200, 401, 404 | 1.2 |
| POST | `/api/v1/groupes/{id}/commandes` | Commander les équipements finals ; résultat par membre | 200, 202, 207, 400, 401, 404, 413, 422, 503 | 1.2 |
| GET | `/api/v1/statuts` | Présence, mode, réglage Été et phase de la journée | 200, 401 | 1.3, 3.1 |
| PUT | `/api/v1/statuts/mode` | Choisir le mode (rôle `utilisateur`) | 200, 400, 401, 403, 413, 422, 503 | 3.1 |
| PUT | `/api/v1/statuts/ete` | Activer ou désactiver l'Été (rôle `utilisateur`) | 200, 400, 401, 403, 413, 422, 503 | 3.1 |
| GET | `/api/v1/configuration/jours-feries` | Jours fériés de métropole ; `?annee=` 2000 à 2099, l'année en cours sans lui | 200, 401, 422 | 3.1 |
| GET | `/api/v1/scenarios` | Phases du cycle et scénarios, avec leur état et leurs déclenchements | 200, 401 | 3.2 |
| PUT | `/api/v1/scenarios/{id}/etat` | Activer ou désactiver un scénario (rôle `utilisateur`) | 200, 400, 401, 403, 404, 413, 422, 503 | 3.2 |
| GET | `/api/v1/notifications` | Envoi réglé ou non, et téléphones inscrits sans leur adresse (rôle `utilisateur`) | 200, 401, 403 | 6.5 |
| PUT | `/api/v1/notifications/appareils/{id}` | Inscrire un téléphone, renouveler son adresse ou le couper : `{ "adresse", "actives" }` (rôle `utilisateur`, journalisé) | 200, 400, 401, 403, 413, 500, 503 | 6.5 |
| POST | `/api/v1/notifications/appareils/{id}/essai` | Envoyer une notification d'essai (rôle `utilisateur`) ; `notifications_non_reglees`, `introuvable`, `envoi_refuse` | 200, 401, 403, 404, 502, 503 | 6.5 |
| GET | `/api/v1/historique` | Mesures d'une période, résumées ; `?series=`, `?periode=`, `?date=`, `?pas=` (rôle `utilisateur`) | 200, 400, 401, 403, 422, 503 | 5.6 |
| GET | `/api/v1/energie` | Électricité consommée sur une période, en Wh et en euros ; `?periode=`, `?date=` (rôle `utilisateur`) | 200, 400, 401, 403, 503 | 8.1 |
| GET | `/api/v1/supervision/zigbee` | Carte par pièce, et maillage s'il est connu | 200, 401 | 1.4 |
| POST | `/api/v1/supervision/zigbee/maillage` | Demander un relevé du maillage, sans corps et sans attendre | 202, 401, 409, 503 | 1.4 |

## Équipement renvoyé

```json
{
  "id": "01a28e1d-9f6a-7b74-b2cd-02d7616c5602",
  "alias": "lumiere-salon",
  "nom": "Lumière du salon",
  "pieceId": "01a28e1d-9f65-79de-990e-9a89139f2dbb",
  "type": "lumiere",
  "protocole": "zigbee2mqtt",
  "capacites": ["marche", "niveau"],
  "disponibilite": "disponible",
  "etat": { "marche": false, "niveau": 40 },
  "misAJour": "2026-12-19T10:42:07Z"
}
```

`etat` ne contient que les capacités dont une valeur a été reçue ; `niveau` reste en mémoire quand la lumière est éteinte. `misAJour` est l'heure du dernier message de l'équipement ; pour Zigbee2MQTT, celle de sa dernière émission (`last_seen`), même si le hub la reçoit plus tard. `protocole` vaut `zigbee2mqtt`, `deconz` (transitoire, ADR-0006) ou `tydom` (volets et thermostat, ADR-0007) : il ne change rien d'autre à l'API.

## Pièce et mesure

```json
{
  "id": "01a28e1d-9f65-79de-990e-9a89139f2dbb",
  "alias": "salon",
  "nom": "Salon",
  "ordre": 1,
  "mesure": { "equipementId": "01a29939-761d-75c7-a18f-a6a37fdc401f", "temperature": 21.5, "humidite": 48, "misAJour": "2026-12-19T10:00:00Z" }
}
```

`mesure` n'est présente que si la pièce a un `capteur_climat` ; `temperature` et `humidite` en sont absentes tant qu'aucune valeur n'a été reçue (E01-REQ-51).

## Hors inventaire

`GET /api/v1/equipements/hors-inventaire` → `{ "elements": [{ "protocole": "deconz", "uniqueid": "00:15:8d:00:07:b7:f6:fc-01", "nomPasserelle": "Interrupteur Veilleuse Bébé", "modele": "…", "fabricant": "…", "vuLe": "2026-12-21T08:00:00Z" }] }` : un élément par adresse, à déclarer dans `equipements.yaml` pour le piloter (E01-REQ-39). Pour Tydom, `uniqueid` vaut `<appareil>/<endpoint>` ; pour Zigbee2MQTT, le nom de l'équipement, son adresse IEEE par défaut. Détail : [modele-donnees.md](modele-donnees.md#hors-inventaire).

## Commander

```http
POST /api/v1/equipements/01a28e1d-9f6a-7b74-b2cd-02d7616c5602/commandes
{ "capacite": "niveau", "valeur": 40 }
```

Réponse 200 : `{ "equipement": { … état confirmé … }, "delaiMs": 4.2 }`. `delaiMs` est le délai entre la réception de la commande et l'accusé de l'équipement (OKR-3, cible ≤ 160 ms).

Accusé selon la passerelle : Zigbee2MQTT, le message d'état qui suit `/set` (jamais un message retenu) ; deCONZ, un `PUT /lights/<id>/state` réussi et les valeurs demandées confirmées par le flux WebSocket après le début de l'envoi (AD-3 et AD-13).

deCONZ n'émet rien quand l'état ne change pas. Le succès du `PUT` suffit si l'état était fiable et toutes les valeurs demandées étaient déjà atteintes au début de l'envoi, sans observation contraire depuis. Si un envoi précédent a rendu l'état incertain, la commande doit recevoir toutes les valeurs demandées par le flux après le début de son envoi. Une relecture peut rétablir la confiance pour les commandes suivantes, mais ne confirme pas la commande en cours.

Valeurs : booléen pour `marche` et `ouvert`, entier 0 à 100 pour `niveau` et `position`, nombre 10 à 30 par pas de 0,5 pour `consigne`. Règle de la mémoire : [modele-donnees.md](modele-donnees.md#état-binaire-et-niveau-mémorisé).

### Volets

`{ "capacite": "position", "valeur": 40 }` ou `{ "capacite": "ouvert", "valeur": false }`. Réponse 202 quand le volet part :

```json
{ "equipement": { "nom": "Volet Bébé", "type": "volet", "etat": { "ouvert": true, "position": 100 },
  "mouvement": { "cible": 40, "depuis": "2026-12-22T07:30:00Z" } }, "delaiMs": 180.5 }
```

`etat` garde la dernière position reçue de la box, `mouvement.cible` dit où va le volet. `mouvement` est présent sur chaque lecture jusqu'à l'arrivée (à 1 % près), 90 s au plus. Un volet déjà en place répond 200, sans mouvement. Le journal note le succès à l'acceptation, pas à l'arrivée : la box ne garantit pas que le moteur bouge.

### Chauffage

Le thermostat (`type: thermostat`) donne `etat.consigne`, `etat.temperature` (°C) et `etat.regime` (`normal`, `hors_gel`, `arret`), qui signale un mode choisi depuis l'application Tydom.

Seule la consigne se commande : `{ "capacite": "consigne", "valeur": 19.5 }`, de 10 à 30 °C par pas de 0,5. Le hors gel est une consigne de 10 °C. Réponse 202 avec `demande` (`capacite`, `valeur`, `depuis`) dès que la box accepte ; `etat.consigne` change à la confirmation du thermostat, et `demande` disparaît (au plus tard après 5 min). 200 si la consigne est déjà en place. Le thermostat porte `limites` dans `GET /equipements`, `GET /equipements/{id}` et `GET /maison` : `{ "consigne": { "min": 10, "max": 30, "pas": 0.5, "horsGel": 10 } }`, les bornes du contrôle des commandes (E06 AD-54).

## Groupes

`Groupe` : `id`, `alias`, `nom`, `famille`, `pieceId`, `membres` (tels que déclarés), `equipementIds` (finals, sans doublon), `capacites`, `etat` et `indisponibles`. Exemple d'`etat` : `{ "marche": { "valeur": true, "mixte": true }, "niveau": { "mixte": true, "min": 20, "max": 80 } }` ; `ouvert` et `position`, de même forme, pour les volets.

`POST /api/v1/groupes/{id}/commandes`, même corps que pour un équipement. Réponse :

```json
{ "commandeId": "…", "groupe": { … }, "resultats": [ { "equipementId": "…", "resultat": "succes", "delaiMs": 41.2 }, { "equipementId": "…", "resultat": "refus", "motif": "coupee_au_mur" } ], "delaiMs": 63.4 }
```

200 : chaque équipement a confirmé, ou est une lumière murale coupée au mur. 202 : tous les volets ont accepté et au moins un part ; chaque résultat porte son `mouvement`. 207 : au moins un en échec (`injoignable`, `sans_accuse`, `remplacee`). Règles : [modele-donnees.md](modele-donnees.md#groupes-groupesyaml).

## Rôles

Chaque route a un rôle minimal, `x-role-minimal` dans `openapi.yaml`, comparé par un test à la table du hub ; le hub le vérifie en un seul endroit, à la maison comme à distance ([ADR-0021](../architecture/adr/0021-role-porte-par-le-profil.md)). Le rôle appliqué est le plus bas entre celui du jeton et celui du [profil](modele-donnees.md#profils-profilsyaml) ; sans profil, c'est `invite` sur le Wi-Fi ; à distance, le compte est refusé (`compte_sans_profil`).

| Rôle minimal | Routes |
|---|---|
| `invite` | lire `hub`, `profil`, `maison`, `pieces`, `equipements`, `groupes`, `statuts`, `scenarios`, `mesures-techniques`, jours fériés ; commander équipements et groupes |
| `utilisateur` | `historique` (séries du Raspberry Pi : `admin`), `energie`, `alertes` et « laisser ouvert », mode, Été, état d'un scénario, `notifications` |
| `admin` (administrateur) | `configuration`, `supervision/zigbee` et son relevé, `journal`, `equipements/hors-inventaire`, `openapi.yaml`, `invites` |

## Invités

Un invité entre par un QR code, sans compte ([ADR-0022](../architecture/adr/0022-pass-invite-verifie-par-le-cloud-et-le-hub.md)). Champs et durées : [modele-donnees.md](modele-donnees.md#invités-invitesjson).

| Méthode | Route | Usage |
|---|---|---|
| GET | `/api/v1/invites` | Liste, du plus récent au plus ancien |
| POST | `/api/v1/invites` | `{ "jours": 1, "present": true, "repere": "…" }` → 201, l'invité, son code et `codeFinLe` |
| POST | `/api/v1/invites/{id}/code` | `{}` → nouveau code ; l'ancien ne sert plus, les téléphones reliés gardent leur accès |
| PUT | `/api/v1/invites/{id}/etat` | `{ "etat": "retire" }` ; définitif |
| POST | `/api/v1/invites/echange` | `{ "code": "…" }` → `{ "pass": "…", "finLe": "…" }`, une seule fois |
| GET | `/api/v1/invites/cle` | Clé publique, lue par l'API distante |

- Les quatre premières sont réservées à l'administrateur. Le QR code porte `https://<site>/invitation#<code>`.
- Un pass n'est accepté qu'à distance, sous `/invite/api/v1/…` de l'API distante, avec le rôle `invite`. Sur le Wi-Fi, seul un jeton d'appareil ouvre l'API.
- Créer, recoder, relier et retirer s'écrivent au journal (`invite_cree`, `invite_code`, `invite_relie`, `invite_retire`), jamais le code ni le pass.

## Appareils

Un téléphone appairé a son propre jeton, que le hub connaît, liste et renouvelle ([ADR-0023](../architecture/adr/0023-appairage-par-code-et-comptes-associes-sur-le-hub.md)). Champs : [modele-donnees.md](modele-donnees.md#appareils-appareilsjson).

| Méthode | Route | Usage |
|---|---|---|
| GET | `/api/v1/profils` | Personnes à choisir : `id`, `alias`, `couleur`, `role`, et `courriel` quand il est connu (administrateur) |
| GET | `/api/v1/appareils` | Liste, `etat` : `attendu`, `relie`, `expire` (administrateur) |
| POST | `/api/v1/appareils` | `{}` pour soi, ou `{ "profilId": "…" }` → 201, l'appareil, son `code` et `codeFinLe` (utilisateur ; pour autrui, administrateur) |
| POST | `/api/v1/appareils/echange` | `{ "code": "…", "nom": "Pixel 10" }` → `{ "jeton", "id", "finLe" }`, une seule fois ; sans jeton, en HTTPS, jamais à distance |
| POST | `/api/v1/appareils/moi/jeton` | `{}` → nouveau jeton s'il reste moins de 30 jours, sinon 204 ; jamais à distance |
| POST | `/api/v1/appareils/moi/association` | `{}` → 201 `{ "ticket", "finLe" }` ; téléphone appairé seulement (utilisateur), jamais à distance |
| POST | `/api/v1/comptes/association` | `{ "ticket": "…" }` → 201 `{ "profilId" }` ; le ticket fait foi, **à distance seulement** (`x-distante: seulement`) ; `code_invalide`, `compte_deja_rattache` |

**Présence** (E05 AD-80 à AD-83) : à l'échange du code, puis au plus une fois par jour quand le téléphone fait une requête en HTTPS sur le Wi-Fi, le hub lit son adresse MAC dans la Freebox et n'en garde qu'une empreinte à clé ; jamais l'adresse dans un fichier, l'API, le journal ou les logs. Adresse IP inconnue ou Freebox injoignable : la requête réussit, une ligne de log le dit, et le hub réessaie à la requête suivante, au plus une fois par minute. `GET /api/v1/appareils` (administrateur) rend aussi le `courriel` de la personne.

**Associer un compte Google** (E05 AD-55) : le téléphone appairé demande un ticket (10 minutes, une fois, le dernier seul vaut), se connecte à Google, puis présente le ticket. Tant qu'un ticket est en cours, AWS laisse créer un compte Google inconnu, sans aucun droit. Ensuite, le compte et la personne ne font qu'un : droits, journal et notifications. Une nouvelle association remplace la précédente. Un compte sans profil ni association ne reçoit que 403 `compte_sans_profil` à distance.

- Le QR code contient `nestor-ia:2:<code>` : code signé par le hub, 5 minutes, usage unique. Secours sans site ni internet, sur le Pi : `docker exec -it nestor-ia-hub /nestor-ia-hub appareil inviter --profil <alias> --qr`.
- Le jeton vaut 90 jours. Après un renouvellement, l'ancien reste admis tant que le nouveau n'a pas servi, puis 1 minute ; une réponse perdue se redemande.
- HTTPS : le hub crée son autorité (10 ans, limitée à `192.168.0.0/16`) et un certificat de service pour `NESTOR_IA_HTTPS_ADRESSE` (1 an, renouvelé seul). Il faut `NESTOR_IA_CHIFFREMENT_CLE`. Le certificat public de l'autorité est écrit dans les logs à sa création et dans `/donnees/autorite.pem`.
- Code créé, appareil relié, jeton renouvelé et refus s'écrivent au journal (`appareil_code`, `appareil_relie`, `appareil_jeton`), jamais le code ni le jeton.

## Assistant

Muse agit au nom d'un adulte, avec au plus le rôle `utilisateur` et les droits `lumieres` et `volets` que la personne lui a accordés ([ADR-0033](../architecture/adr/0033-muse-commande-lumieres-et-volets.md)). Il n'a que ces routes, à distance ; tout le reste répond `hors_perimetre_distant`.

| Méthode | Route | Usage |
|---|---|---|
| GET | `/api/v1/maison` | Lecture |
| POST | `/api/v1/equipements/{id}/commandes`, `/api/v1/groupes/{id}/commandes` | Lumières seulement, droit `lumieres`, exécutées tout de suite |
| POST | `/api/v1/assistant/volets` | `{ "cibleId": "…", "position": 0 }` → 202 `{ "id", "expireLe", "volets" }` ; rien ne bouge, un code part sur les téléphones de la personne |
| POST | `/api/v1/assistant/volets/confirmation` | `{ "code": "…" }` → 202, ou 207 si un volet n'a pas suivi |

- Le code a 4 chiffres et vaut 15 minutes, une fois, pour la personne qui a demandé. Il n'est ni dans la réponse, ni au journal, ni dans les logs.
- Une demande par personne : la nouvelle remplace l'ancienne. Un redémarrage du hub l'annule.
- Chaque action est annoncée sur les téléphones des adultes. Au journal, `origine.canal` et `nature` valent `ia` ; une demande a l'action `demande_volets` et le même `commandeId` que la commande qui la suit.

## Erreurs

| Statut | `motif` | Cas |
|---|---|---|
| 400 | `requete_invalide` | corps illisible ou suivi d'autres données, capacité inconnue, paramètre hors bornes |
| 401 | `non_authentifie` | jeton absent, expiré, `kid` inconnu, algorithme autre qu'EdDSA |
| 401 | `code_invalide` | code d'invité ou d'appairage faux, déjà utilisé ou de plus de 5 minutes, sans dire lequel |
| 401 | `pass_termine` | à distance : pass d'invité faux, terminé ou retiré |
| 403 | `https_obligatoire` | jeton ou code d'un téléphone présenté en HTTP ; rien n'est exécuté |
| 403 | `role_insuffisant` | rôle inférieur à celui de la route ([Rôles](#rôles)) ; une écriture refusée est journalisée, une lecture refusée n'est que dans les logs |
| 404 | `introuvable` | équipement ou route inconnus |
| 405 | `methode_non_prevue` | route existante, méthode non prévue ; non journalisé |
| 409 | `alerte_resolue` | « laisser ouvert » sur une ouverture refermée entre-temps |
| 409 | `trop_d_invites` | déjà 20 invités en cours |
| 409 | `trop_d_appareils` | déjà 20 appareils attendus ou reliés |
| 403 | `compte_sans_profil` | à distance : compte ni déclaré ni associé |
| 403 | `a_distance_seulement` | `comptes/association` appelée sur le Wi-Fi |
| 409 | `compte_deja_rattache` | le compte est déjà celui d'une personne (`config/profils.yaml`) |
| 409 | `releve_en_cours` | un relevé du maillage est déjà en cours |
| 409 | `remplacee` | une commande plus récente sur le même équipement a remplacé celle-ci |
| 403 | `assistant_seulement` | route d'assistant appelée par un appareil ou l'application |
| 404 | `demande_absente` | aucune demande de volets en attente : expirée, annulée ou déjà exécutée |
| 422 | `code_faux` | code d'une demande de volets faux ; le troisième l'annule |
| 429 | `trop_de_commandes` | plus de 20 commandes d'assistant en 10 minutes |
| 503 | `notification_impossible` | aucun téléphone de la personne n'a reçu le code |
| 413 | `corps_trop_grand` | corps de commande ou de réglage de plus de 4 096 octets |
| 422 | `capacite_absente` | l'équipement n'a pas cette capacité, ou elle est en lecture seule |
| 422 | `valeur_invalide` | valeur hors de ses valeurs possibles |
| 422 | `sans_rappel` | « laisser ouvert » sur une alerte d'un autre type |
| 503 | `injoignable` | équipement hors ligne, broker MQTT ou flux deCONZ perdus, erreur renvoyée par deCONZ, box Tydom perdue ou qui refuse la commande |
| 503 | `journal_indisponible` | le journal ne peut pas être écrit (fichier, moins de 1 Mio libre, entrée précédente en échec) ; rien n'est envoyé à l'équipement, et ce refus n'est que dans les logs du conteneur (AD-14) |
| 503 | `horloge_non_synchronisee` | le hub n'est pas à l'heure : aucun code, jeton ni pass n'est émis |
| 503 | `annulee` | le client a abandonné la requête avant l'accusé |
| 504 | `sans_accuse` | aucune confirmation de l'équipement en 2 s, ou aucune réponse de la box Tydom en 5 s |

## Configuration (écran technique)

`GET /api/v1/configuration` → `{ "empreinte": "<sha256>", "fichiers": [{ "nom": "pieces.yaml", "contenu": "…" }, { "nom": "equipements.yaml", "contenu": "…" }, { "nom": "groupes.yaml", "contenu": "…" }, { "nom": "mesures.yaml", "contenu": "…" }, { "nom": "profils.yaml", "contenu": "…" }, { "nom": "phases.yaml", "contenu": "…" }, { "nom": "supervision.yaml", "contenu": "…" }, { "nom": "scenarios.yaml", "contenu": "…" }] }`, en lecture seule. À distance, les adresses MAC et les `sujet` de `profils.yaml` sont remplacés par « masqué » (E06 AD-30) ; à la maison, les fichiers sont rendus tels quels.

`GET /api/v1/configuration/jours-feries?annee=2027` → `{ "annee": 2027, "joursFeries": [{ "date": "2027-01-01", "nom": "Jour de l'an" }, …] }` : les 11 fériés calculés par le hub, sans internet.

## Phase, mode et Été

Valeurs et règles : [modele-donnees.md](modele-donnees.md#phases-mode-et-été). Aucun équipement n'est commandé.

```http
PUT /api/v1/statuts/mode
{ "valeur": "vacances" }
```

Réponse 200 : le statut, `{ "cle": "mode", "nom": "Mode", "valeur": "vacances", "depuis": "…" }`. `PUT /api/v1/statuts/ete` suit la même forme avec `actif` ou `inactif`. Redemander la valeur en cours répond 200 sans changer `depuis`. Chaque demande est journalisée (`action` `mode` ou `ete`), refus compris ; journal non inscriptible : 503, rien ne change.

## Scénarios

Champs du fichier et règles : [modele-donnees.md](modele-donnees.md#scénarios-scenariosyaml).

`GET /api/v1/scenarios` → `{ "phases": [{ "valeur": "petit_matin", "debut": "…" }, …], "scenarios": [ … ] }`. `phases` donne les cinq phases du cycle en cours ; elle est vide tant que la phase est `inconnue`. Chaque scénario porte `id`, `alias`, `nom`, `etat`, `quand`, `rejeu`, `si`, `actions` (mêmes noms que le fichier). Une action de volet ou de chauffage porte en plus `valeurRetenue`, la valeur que donnent la présence, le mode et l'Été du moment ; elle est absente si les conditions du scénario sont fausses (par exemple `100`, puis `20` en Vacances, maison vide, pour « Volets du jour »). Puis :

- `prochaine` (`declencheur`, `prevueLe`) : prochain déclenchement horaire, sans présumer des conditions ; absente pour un scénario de présence seule, inactif, ou sans heure sûre ;
- `derniere` (`declencheur`, `prevueLe`, `heure`, `resultat`, `motif`) : absente tant qu'il n'a jamais été déclenché. Un retour en pleine journée, conditions fausses, ne la modifie pas.

`PUT /api/v1/scenarios/{id}/etat` avec `{ "valeur": "inactif" }` ou `actif` répond le scénario. La demande est journalisée (`action` `etat_scenario`), refus compris ; journal non inscriptible : 503, rien ne change. Réactiver ne rejoue rien.

## Présence, mesures techniques et alertes

En lecture, sauf « laisser ouvert » (plus bas) ; les valeurs possibles sont dans [modele-donnees.md](modele-donnees.md#présence-mesures-techniques-et-alertes).

- `GET /api/v1/statuts` → `{ "statuts": [{ "cle": "presence", "nom": "Présence", "valeur": "presents", "depuis": "…", "misAJour": "…", "telephones": { "declares": 2, "connectes": 1 } }, { "cle": "mode", "nom": "Mode", "valeur": "normal" }, { "cle": "ete", "nom": "Été", "valeur": "inactif" }, { "cle": "phase", "nom": "Phase", "valeur": "soiree", "depuis": "…", "misAJour": "…", "prochaine": { "valeur": "nuit", "prevueLe": "…" } }] }`. `telephones.declares` : les téléphones appairés reconnus ; `connectes` : ceux en Wi-Fi. Jamais quels téléphones. `depuis` est absent pour un mode ou un Été jamais choisi ; `prochaine` est absente quand la phase vaut `inconnue`.
- `GET /api/v1/mesures-techniques` → `{ "mesures": [{ "cle": "freebox", "nom": "Freebox", "etat": "normale", "connexion": "up", "versionApi": "16.1", "depuis": "…", "misAJour": "…" }, …] }` ; `etat` et `misAJour` absents si jamais lue.
- `GET /api/v1/alertes?etat=ouverte|resolue&limite=1..200` (50 par défaut) → `{ "alertes": [{ "id", "type", "cible": { "genre": "mesure", "id": "freebox" }, "etat", "message", "ouverteLe", "resolueLe", "gravite" }] }`, la plus récente d'abord ; `gravite` vaut `erreur` (quelque chose ne marche plus) ou `alerte` (à surveiller), déduite du `type` ; `cible` absente si l'alerte concerne le hub ; `genre` vaut `mesure` ou `equipement` (l'`id` est alors l'UUID de l'équipement). Une `ouverture_oubliee` porte en plus `depuis` (heure de l'ouverture ; `ouverteLe` reste celle de l'alerte) et `rappels` : `{ "nombre", "dernierLe", "prochainLe", "arretesLe" }`. Une `ouverture_maison_vide` porte `depuis` (absent pour une fermeture seule) et `refermeeLe` ; elle est `resolue` à la fermeture et n'a pas de rappel.
- `PUT /api/v1/alertes/{id}/rappels` avec `{ "valeur": "arretes" }` : « laisser ouvert » (rôle `utilisateur`, ouverte à distance). Répond 200 et l'alerte, qui reste ouverte jusqu'à la fermeture, sans plus de rappel ; un second appel ne change pas `arretesLe`. Refus : 400, 403, 404, 409 `alerte_resolue`, 413, 422 `sans_rappel` ou `valeur_invalide`. Chaque demande est journalisée (`action` `laisser_ouvert`), refus compris ; journal non inscriptible : 503, les rappels continuent.
- `statuts` porte aussi `{ "cle": "equipements_connectes", "valeur": "14", "equipements": { "declares": 17, "connectes": 14, "coupesAuMur": 3 } }`.
- `mesures-techniques` rend dans l'ordre `freebox`, les appareils de `mesures.yaml` (`player`, `nas`), `deconz` (`normale`, `injoignable`, si un équipement l'utilise), `tydom`, `mosquitto`, `zigbee2mqtt` (mêmes valeurs, même condition) puis `raspberry_pi` (`normale`, `degradee`), avec `"pi": { "memoirePct": 50, "memoireDisponibleMo": 461, "memoireDisponibleMinMo": 440, "processeurPct": 12, "temperatureC": 48.3, "disquePct": 42 }`. `acces_distant` (`normale`, `injoignable`) vient en dernier, si l'accès distant est réglé. `notifications`, `historique` puis `linky` (`normale`, `en_retard`, `refuse`) suivent, s'ils sont réglés. La mesure `historique` porte `enAttente`, les points pas encore confirmés par la base, et `"base": { "utiliseOctets": 460225, "offertsOctets": 536870912, "releveLe": "…" }`, la place prise dans MongoDB (données non compressées et index), relevée au plus une fois par heure et absente avant le premier relevé. La mesure `nas` porte `sauvegardeLe`, la dernière sauvegarde réussie, dès qu'il y en a une.

## Historique

`GET /api/v1/historique?series=<uuid>.temperature,<uuid>.marche&periode=jour&date=2026-12-25`, 1 à 8 séries ; format des séries : [modele-donnees.md](modele-donnees.md#historique-des-mesures-e05-ad-70-à-ad-78).

| `periode` | Intervalle (`pas`) |
|---|---|
| `jour` | 10 min |
| `semaine` (dès le lundi) | 1 h, ou 10 min avec `pas=PT10M` : 4 séries au plus, sans `min` ni `max` |
| `mois` | 3 h |
| `annee` | 1 jour |

```json
{ "periode": "jour", "de": "2026-12-24T23:00:00Z", "a": "2026-12-25T23:00:00Z", "pas": "PT10M",
  "debuts": ["2026-12-24T23:00:00Z", "…"],
  "series": [ { "serie": "….marche", "unite": "proportion", "premiere": "2026-12-20T08:00:00Z",
                "moy": [0.25, null], "min": [0, null], "max": [1, null], "nombre": [1, null] } ] }
```

Les bornes suivent l'heure de Paris. `moy` est pondérée par la durée ; `null` = pas de donnée. Pour `marche` et `ouvert`, `moy` est la part du temps allumé ou ouvert, et `nombre` compte les allumages ou ouvertures. Refus : 400 `requete_invalide`, 403 `role_insuffisant`, 422 `serie_inconnue`, 503 `historique_injoignable` (non réglé, ou sans réponse en 6 s ; les lectures passent une par une).

## Consommation d'électricité

`GET /api/v1/energie?periode=mois&date=2026-11-01` : énergie et coût d'une période, relevés du Linky (E08). Enedis publie le lendemain : la journée en cours n'est jamais connue.

| `periode` | Intervalle (`pas`) |
|---|---|
| `jour` | `PT1H` |
| `semaine` (dès le lundi), `mois` | `P1D` |
| `annee` | `P1M` |

```json
{ "periode": "mois", "de": "2026-10-31T23:00:00Z", "a": "2026-11-30T23:00:00Z", "pas": "P1D",
  "debuts": ["2026-10-31T23:00:00Z", "…"], "wh": [5248, null], "eur": [1.1997, null],
  "total": { "wh": 188000, "eur": 42.98, "abonnementEur": 15.38, "joursConnus": 28, "jours": 30 },
  "premiere": "2023-12-31", "derniere": "2026-12-30", "detailDepuis": "2026-12-28" }
```

- Les bornes suivent l'heure de Paris ; `debuts` s'arrête à maintenant.
- `wh` : `null` sans aucune donnée ; une heure ou un mois incomplets donnent la somme de ce qui est connu ; un jour incomplet n'a pas de total (`null`), ses heures se lisent avec `periode=jour`. `total.wh` additionne les jours au total connu, même sans détail par heure ; `jours` compte les jours finis.
- `eur` : coût TTC hors abonnement, chaque jour à son [tarif](modele-donnees.md#tarif-de-lélectricité-energieyaml). `null` dès qu'un jour connu de l'intervalle est sans tarif : une somme partielle passerait pour le coût de la période.
- `abonnementEur` : au prorata des jours finis, pour un mois ou une année ; `null` si l'abonnement d'un de ces jours n'est pas connu.
- Refus : 400 `requete_invalide`, 403 `role_insuffisant`, 503 `historique_injoignable` (base non réglée, ou sans réponse en 6 s).

## Supervision Zigbee

```json
{ "releveLe": "2026-12-22T08:10:00Z",
  "pieces": [ { "pieceId": "…", "equipements": [
    { "equipementId": "…", "disponibilite": "injoignable", "coupeAuMur": false, "pile": 38,
      "derniereEmission": "2026-11-15T12:46:00Z", "meilleurLien": 142, "anomalies": ["injoignable"] } ] } ],
  "maillage": { "releveLe": "2026-12-22T03:00:00Z",
    "noeuds": [ { "id": "00:21:2e:ff:ff:06:4c:fd", "genre": "coordinateur" } ],
    "liens": [ { "source": "…", "cible": "…", "lqi": 187 } ] } }
```

`anomalies` reprend les alertes ouvertes : `muet`, `injoignable`, `pile_faible`, `lien_faible`. `pile`, `derniereEmission` et `meilleurLien` sont absents si la passerelle ne les donne pas. `genre` : `coordinateur`, `equipement`, `inconnu`. `maillage` est absent si deCONZ ne fournit pas la topologie. La carte porte aussi la place du `coordinateur` (`pieceId`, `plan`) et le `plan` de chaque équipement, s'ils sont déclarés (E06 AD-25). À distance, les identifiants des nœuds qui sont des adresses MAC sont remplacés par des jetons (E06 AD-30).

## API distante (AWS)

L'API distante transmet au hub les requêtes de l'API locale : mêmes chemins, mêmes corps, mêmes réponses ([ADR-0015](../architecture/adr/0015-api-locale-relayee-a-distance.md)). La fonction [`composants/cloud`](../../composants/cloud) ne connaît pas les routes : le hub seul décide lesquelles sont ouvertes à distance. Contrat : [`contrat-distant.yaml`](../../composants/cloud/contrat-distant.yaml).

Le jeton est un jeton d'accès Cognito (scope `nestor-ia/commander`, groupe `administrateurs`). Une fois Google réglé, c'est la seule façon de se connecter à distance ([ADR-0013](../architecture/adr/0013-connexion-google-comptes-rattaches.md)) : un compte Google non rattaché n'obtient aucun jeton. L'auteur au journal reste le `sub` du compte Cognito, que les jetons locaux doivent aussi porter en `sujet`. Recette avec Bruno : [`tests/bruno-distant`](../../tests/bruno-distant), sur le vrai compte, hors CI.

Motifs propres au canal distant :

| Statut | `motif` | Cas | La maison a pu changer ? |
|---|---|---|---|
| 403 | `hors_perimetre_distant` | route ou équipement fermé à distance | non |
| 403 | `compte_sans_profil` | compte sans profil ni association | non |
| 403 | `a_distance_seulement` | route d'un compte appelée sur le Wi-Fi | — |
| 503 | `hub_injoignable` | hub non connecté à AWS | non |
| 503 | `hub_a_mettre_a_jour` | hub qui ne connaît pas encore les messages version 2 | non |
| 502 | `reponse_trop_grande` | réponse du hub de plus de 100 ko | oui pour une commande |
| 504 | `expiree` | demande arrivée après son échéance de 4 s | non |
| 504 | `sans_reponse` | aucune réponse en 10 s | oui pour une commande, état inconnu |

Le hub et la fonction échangent par IoT Core : `nestor-ia/{hubId}/commandes` (message direct, jamais mis en attente) et `nestor-ia/{hubId}/reponses/{commandeId}`. Exemples de messages : [`composants/cloud/testdata/messages`](../../composants/cloud/testdata/messages).

Un assistant (Muse) écrit sur `nestor-ia/{hubId}/assistant`. Le hub y applique au plus le rôle `utilisateur` et n'accepte que `GET /api/v1/maison` ; le journal note le canal `ia` (E09 AD-21, AD-22).

Ouvert à distance (`x-distante: true` dans `openapi.yaml`, comparé par un test à la table du hub ; une route sans cette marque est fermée) :

| Ouvert | Fermé |
|---|---|
| Lire `maison`, `hub`, `profil`, `pieces`, `equipements`, `groupes`, `statuts`, `scenarios`, `mesures-techniques`, `historique`, `energie`, `alertes`, jours fériés | `equipements/hors-inventaire`, `openapi.yaml` |
| Commander équipements et groupes, volets compris ; régler mode, Été, état d'un scénario ; les trois routes `notifications` ; « laisser ouvert » | |

Selon le réglage `NESTOR_IA_DISTANT_TECHNIQUE` du hub (`x-distante: reglage`, E06 AD-29) : `configuration`, `journal`, `supervision/zigbee` et son relevé de maillage. `oui` les ouvre ; absente ou autre, elles répondent 403 `hors_perimetre_distant`.

L'identité vient du message (`sujet` Cognito, rôle toujours `admin`), jamais d'un en-tête ; le hub applique ensuite le rôle du profil ; le journal porte l'origine `distante` et le `commandeId` d'AWS. Le hub accepte encore les commandes de lumière de la version 1.

## Entrée du journal

Les textes venus d'un client (`action`, `motif`, `equipementId`, `scenarioId`, `capacite`, `valeur` textuelle) sont coupés à 200 caractères. Une entrée dont l'écriture échoue est gardée en mémoire et réécrite avant les suivantes ; pendant une panne, au-delà de 1 000 entrées gardées, les refus ne le sont plus, les commandes envoyées toujours.

| Champ | Valeurs possibles |
|---|---|
| `heure` | date ISO 8601 UTC |
| `type` | `commande`, `securite`, `scenario` |
| `auteur` | `{ sujet, alias, role }`, absent pour un refus d'identité ; `alias` vient du profil, à la lecture, s'il est déclaré |
| `origine` | `canal` : `locale`, `distante`, `ia`, `signal`, `regle` ; plus `appareil` et `adresse` en local |
| `nature` | `humain`, `ia`, `regle` |
| `action` | `commande`, `commande_groupe`, `releve_maillage`, `mode`, `ete`, `etat_scenario`, `execution` (ligne `scenario`), ou `requete_refusee <méthode> <chemin>` |
| `equipementId`, `capacite`, `valeur` | la commande demandée ; pour un membre d'un groupe, celle réellement envoyée |
| `groupeId` | ligne d'un groupe (`action` `commande_groupe`) |
| `commandeId` | commande de groupe exécutée : le même sur ses lignes de membres et de groupe ; commande distante : celui reçu d'AWS |
| `scenarioId` | scénario qui a produit la ligne (ses commandes comprises), ou visé par la demande |
| `declencheur`, `prevueLe` | ligne `scenario` : `phase:<cle>`, `heure:HH:MM`, `lever`, `presence:<valeur>`, `rejeu:presence`, `rejeu:mode` ou `rejeu:ete`, et son heure prévue ; `heure` moins `prevueLe` donne le retard, `valeur` le nombre d'équipements commandés |
| `resultat` | `succes`, `refus`, `echec` |
| `motif` | un motif d'erreur ci-dessus, `coupee_au_mur` ou `membres_en_echec` ; ligne `scenario` : `manque`, `conditions_non_remplies`, `membres_en_echec`, `thermostat_arrete` (chauffage arrêté hors du hub), `journal_indisponible`, `annulee` (arrêt du hub entre deux actions) |
| `delaiMs` | délai jusqu'à l'accusé, pour un succès |

Lu par AWS, le journal n'a ni `auteur.sujet`, ni `origine.appareil`, ni `origine.adresse` ; un téléphone ou un invité cité dans `action` devient `masqué`, et les lignes `invite_*` n'ont pas de `valeur` (E06 AD-73).
