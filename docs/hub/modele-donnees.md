# Modèle de données

Validé par VinZ & Caro le 19/12/2026 (document de revue « NestorIA : API locale, modèle de données et déploiement »). Le hub connaît des **pièces**, des **équipements** et des **groupes**, déclarés dans des fichiers YAML versionnés dans [`config/`](../../config). Ces fichiers sont la **seule source de vérité** : l'application les affiche en lecture seule dans un écran technique (`GET /api/v1/configuration`) et ne peut pas les modifier.

Deux configurations vivent dans le dépôt et dans l'image du hub (AD-7) : [`config/`](../../config), la maison réelle (6 pièces, 17 équipements Zigbee pilotés par deCONZ, 4 volets et 1 thermostat pilotés par la box Tydom, 6 groupes, repris de `ZIGBEE_DEVICES` et `TYDOM_DEVICES` de `global_data.lua`), utilisée sur le Pi ; [`tests/config/`](../../tests/config), la maison simulée (équipements `sim_`, équipements fictifs du faux deCONZ et de la fausse box Tydom), utilisée par les tests et la pile e2e. `NESTOR_IA_CONFIG` choisit le dossier.

## Identifiants

- `id` : UUID (version 7 conseillée, horodatée et triable), en minuscules, attribué une fois à la création et **jamais modifié**. Renommer, déplacer ou changer de type un équipement ne change pas son `id`.
- Les références entre objets (`pieceId`, `membres` d'un groupe) utilisent l'UUID, jamais un nom.
- L'API, le journal et l'historique n'utilisent que l'UUID. Le `nom` est un libellé d'affichage, libre et modifiable.
- `alias` : nom court facultatif (`^[a-z0-9][a-z0-9-]{0,63}$`, unique), pour se repérer dans les fichiers et les journaux. Il n'est **jamais** une référence.
- Un UUID se génère avec `nestor-ia-hub id` (ou `docker exec nestor-ia-hub /nestor-ia-hub id`), ou n'importe quel outil. Un `id` est unique parmi tous les objets (pièces, équipements, groupes).

## Pièce (`pieces.yaml`)

| Champ | Type | Obligatoire | Valeurs possibles |
|---|---|---|---|
| `id` | UUID | oui | unique, immuable |
| `alias` | texte | non | voir Identifiants |
| `nom` | texte | oui | 1 à 64 caractères, unique parmi les pièces |
| `ordre` | entier | non | tri d'affichage, 0 par défaut |

La pièce peut porter `plan`, sa place sur le plan de l'appartement (application, E06), renvoyée par `GET /api/v1/pieces` : `x` et `y` (coin haut gauche, 0 à 100), `largeur` et `hauteur` (1 à 100), en % du plan. Les quatre valeurs vont ensemble et la pièce ne sort pas du plan. Sans `plan`, l'application liste la pièce sous le plan.

## Profils (`profils.yaml`)

Fichier obligatoire : la couleur d'accent de l'application et le rôle de chaque personne. Le dépôt est public : ni nom, ni courriel.

| Champ | Type | Obligatoire | Valeurs possibles |
|---|---|---|---|
| `id` | UUID | oui | unique, immuable |
| `alias` | texte | non | voir Identifiants |
| `sujet` | texte | oui | le `--sujet` du jeton de la personne, unique |
| `couleur` | énumération | oui | `jaune`, `bleu` |
| `role` | énumération | oui | `administrateur` (tout, vues techniques, configuration et journal compris), `utilisateur` (la maison, ses réglages et ses alertes), `invite` (voir et commander, sans alerte ni réglage) ; au moins un administrateur |

Une personne sans profil est un invité sur le Wi-Fi ; un compte sans profil ni [association](#comptes-associés-comptesjson) est refusé à distance. Dans les jetons, l'API et le journal, `administrateur` s'écrit `admin`. Droits par route : [api.md](api.md#rôles).

## Invités (`invites.json`)

Tenus par le hub dans son volume, hors du dépôt ; écrits seulement à la création, à l'échange d'un code et au retrait. 20 invités en cours au plus ; un invité terminé ou retiré quitte la liste après 30 jours.

| Champ | Type | Obligatoire | Valeurs possibles |
|---|---|---|---|
| `id` | UUID | oui | sujet du pass et auteur au journal |
| `repere` | texte | non | 30 caractères, sans nom de personne |
| `creePar`, `creeLe` | texte, date | oui | sujet de l'administrateur |
| `finLe` | date | oui | création plus 1, 3, 7 ou 30 jours ; ne se prolonge pas |
| `present` | booléen | oui | vrai : la maison reste en Présents tant que l'invité est actif (INV-10) |
| `relieLe`, `retireLe` | date | non | premier échange, retrait |
| `code`, `codeFinLe` | texte, date | non | identifiant du code en attente, 5 minutes ; effacé dès qu'il a servi |

L'état se déduit des dates : `attendu` (pas encore relié), `actif`, `termine`, `retire`.

## Appareils (`appareils.json`)

Téléphones appairés, tenus par le hub dans son volume ; droits 0600. **Pas sauvegardés** : une vieille liste rendrait l'accès à un téléphone retiré ; après une restauration, les téléphones sont à appairer de nouveau. 20 appareils attendus ou reliés au plus. Un code jamais utilisé quitte la liste après 24 heures, un appareil expiré après 30 jours. Illisible, il est renommé `appareils.json.illisible` et les téléphones sont à appairer de nouveau.

| Champ | Type | Obligatoire | Valeurs possibles |
|---|---|---|---|
| `id` | UUID | oui | porté par le code puis par le jeton |
| `sujet` | texte | oui | personne, le `sujet` de son profil |
| `nom` | texte | non | modèle donné par le téléphone, 40 caractères, jamais un nom de personne |
| `empreinte`, `releveLe` | texte, date | non | HMAC-SHA-256 de l'adresse MAC du téléphone, avec une clé dérivée de `NESTOR_IA_CHIFFREMENT_CLE`, et date de sa dernière lecture dans la Freebox ; jamais l'adresse ; la tablette n'en a pas |
| `creePar`, `creeLe` | texte, date | oui | auteur du code (`pi` pour `appareil inviter`) et date |
| `codeFinLe` | date | non | fin du code en attente, 5 minutes |
| `relieLe`, `vuLe`, `finLe` | date | non | échange, dernier usage (au jour près), fin du jeton en cours |
| `generation`, `generationEmise`, `precedenteJusqua` | entier, entier, date | non | dernière génération utilisée, dernière remise, tolérance de l'ancienne |
| `finEmise` | date | non | fin du jeton remis, pas encore utilisé |
| `revoqueLe`, `revoquePar` | date, texte | non | réservés à la révocation |

L'état se déduit des dates : `attendu`, `relie`, `expire`.

## Comptes associés (`comptes.json`)

Comptes Google associés depuis un téléphone appairé (E05 AD-55) et adresses Google déclarées (AD-83), tenus par le hub ; droits 0600, **sauvegardés** sur le NAS. Une association par personne et par compte : la nouvelle remplace l'ancienne. Une liste d'entrées : une association (`compte`, `sujet`, `associeLe`) ou un courriel (`sujet`, `courriel`, un par personne). Illisible, le fichier est renommé `comptes.json.illisible` ; on le restaure de la sauvegarde ou on associe de nouveau.

| Champ | Type | Obligatoire | Valeurs |
|---|---|---|---|
| `compte` | texte | oui | identifiant Cognito du compte (`sub`) |
| `sujet` | texte | oui | personne de [`profils.yaml`](#profils-profilsyaml) |
| `associeLe` | date | oui | date de l'association |

Ni nom ni adresse. Le ticket d'association (10 minutes, une fois) reste en mémoire : après un redémarrage, on en redemande un.

## Équipement (`equipements.yaml`)

| Champ | Type | Obligatoire | Valeurs possibles |
|---|---|---|---|
| `id` | UUID | oui | unique, immuable |
| `alias` | texte | non | voir Identifiants |
| `nom` | texte | oui | 1 à 64 caractères, unique parmi les équipements de la maison |
| `pieceId` | UUID | oui | `id` d'une pièce déclarée |
| `type` | énumération | oui | voir Types |
| `protocole` | énumération | oui | `zigbee2mqtt` (story 1.1), `deconz` (story 1.5, transitoire jusqu'à la bascule E04, puis repli, ADR-0006) ; `tydom` (volets en 2.1, thermostat en 2.2, ADR-0007) |
| `adresse` | objet | oui | dépend du protocole, voir Adresses |
| `murale` | booléen | non | `true` : lumière commandée aussi par un interrupteur mural, « coupée au mur » sans alerte (E01-REQ-43) ; `lumiere` et `lumiere_switch` seulement ; `false` par défaut |
| `plan` | objet | non | place sur la carte Zigbee, dans la pièce (E06 AD-25) : `{ x, y }`, 0 à 100, en % de la pièce depuis son coin haut gauche |

Les capacités ne se déclarent pas : elles découlent du type.

```yaml
equipements:
  - id: 01a28e1d-9f6a-7b74-b2cd-02d7616c5602
    alias: lumiere-salon
    nom: Lumière du salon
    pieceId: 01a28e1d-9f65-79de-990e-9a89139f2dbb
    type: lumiere
    protocole: zigbee2mqtt
    adresse: { nom: sim_lumiere_salon }
```

## Types et capacités

| Type | Capacités | Epic |
|---|---|---|
| `lumiere` | `marche`, `niveau` (lumière variable) | E01 |
| `lumiere_switch` | `marche` (lumière pilotée par un interrupteur, prise qui alimente une lumière comprise) | E01 |
| `prise` | `marche` | E01 |
| `capteur_climat` | `temperature`, `humidite` | E01 |
| `capteur_ouverture` | `ouvert` (lecture seule) | E01 |
| `bouton` | aucune : seulement supervisé (pile, lien, silence de 7 jours) | E01 |
| `volet` | `ouvert`, `position` | E02 |
| `thermostat` | `consigne`, `temperature`, `regime` ; seule la `consigne` se commande. L'API publie ses `limites` (`consigne` : `min` 10, `max` 30, `pas` 0,5, `horsGel` 10), non enregistrées (E06 AD-54) | E02 |

| Capacité | Valeur | Bornes et unité | Commandable | Zigbee2MQTT | deCONZ | Tydom |
|---|---|---|---|---|---|---|
| `marche` | booléen | `true` allumé, `false` éteint | oui | `state` ON / OFF | `/lights` `state.on` | — |
| `niveau` | entier | 1 à 100 %, mémorisé (commande : 0 à 100) | oui | `brightness` 0 à 254 | `/lights` `state.bri` 1 à 254 : % = arrondi(bri × 100 / 254), au moins 1 | — |
| `ouvert` | booléen | `true` ouvert, `false` fermé | volet oui, capteur non | `contact` inversé (capteur) | ZHAOpenClose `state.open` | `position` > 0 |
| `position` | entier | 0 à 100 %, mémorisée, 100 = ouvert en grand | oui | `position` | — | `position` |
| `consigne` | décimal | 10 à 30 °C, pas de 0,5 | oui | `current_heating_setpoint` | — | `setpoint` |
| `temperature` | décimal | °C | non | `temperature` | ZHATemperature `state.temperature` ÷ 100 | `temperature` |
| `humidite` | décimal | 0 à 100 % | non | `humidity` | ZHAHumidity `state.humidity` ÷ 100 | — |
| `regime` | énumération | `normal`, `hors_gel`, `arret` | non | — | — | `hvacMode` : `NORMAL`, `ANTI_FROST`, `STOP` |

La pression publiée par certains capteurs est ignorée (E01-REQ-52) : ni dans l'état, ni hors inventaire.

### Mesure de pièce

Une pièce qui a un équipement `capteur_climat` porte sa **mesure** (`GET /api/v1/pieces`, E01-REQ-51) : `equipementId`, `temperature`, `humidite`, `misAJour`, celles du premier capteur climat déclaré de la pièce qui a publié une valeur. Sous deCONZ, un même capteur expose une ressource par grandeur (`…-01-0402` température, `…-01-0405` humidité, `…-01-0403` pression) : une seule entrée YAML d'adresse `…-01` les rassemble (voir Adresses).

### État binaire et niveau mémorisé

Une lumière variable (`marche` + `niveau`) et un volet (`ouvert` + `position`) suivent la même règle, reprise de Domoticz (`getLevelFromState` dans `global_data.lua`) :

- Éteindre (`marche: false`) ou fermer (`ouvert: false`) amène l'équipement à 0 % mais **garde en mémoire** le dernier niveau ou la dernière position.
- Allumer (`marche: true`) ou ouvrir (`ouvert: true`) ramène l'équipement à la valeur mémorisée ; 100 % si rien n'est mémorisé.
- Une commande de niveau ou de position de 1 à 100 place l'équipement à cette valeur, l'allume ou l'ouvre, et la mémorise.
- Une commande à 0 vaut éteindre ou fermer : la mémoire est gardée.

Exemple : volet ouvert à 50 %. « Fermer » : position réelle 0 %, `ouvert: false`, position mémorisée 50. « Ouvrir » : retour à 50 %. « Position 80 » : 80 %, mémorisée.

Volet (E02 AD-7) : `etat.position` est la dernière position reçue, 0 quand il est fermé ; la position mémorisée est gardée à part. Une position au-dessus de 1 % est mémorisée quand elle est la cible atteinte, ou n'a pas changé depuis 10 s (télécommande). Une position de passage n'est donc jamais mémorisée. Des volets ouverts en grand s'arrêtent à 99 % : 99 % ou plus vaut 100 %.

Mouvement (E02 AD-6) : après l'accord de la box, `mouvement` porte la `cible` et l'heure `depuis` ; il disparaît à l'arrivée, à 1 % près, ou au bout de 90 s.

Une nouvelle commande sur un équipement remplace celle qui attend encore son accusé (comme Tydom) : la première reçoit `409 remplacee`.

Story 1.1 : la mémoire est celle de l'état courant tenu par le hub ; sa persistance au redémarrage arrive avec les états persistants (E01-REQ-23).

## Disponibilité

| Valeur | Sens |
|---|---|
| `disponible` | l'équipement répond (dernier message de disponibilité « en ligne » ou un état reçu) |
| `injoignable` | la passerelle le signale hors ligne (deCONZ : `reachable: false`), le hub n'a pas de connexion confirmée au broker MQTT, Zigbee2MQTT est arrêté, ou a perdu le flux d'événements de deCONZ, ou deCONZ ne présente aucune ressource à cette adresse, ou la box Tydom est perdue ou signale le volet en erreur ; toute commande est refusée |
| `inconnue` | ni disponibilité ni message en direct reçus depuis la connexion au broker ; un message retenu met l'état à jour, daté de sa dernière émission (`last_seen`), sans rendre l'équipement disponible (deCONZ : jamais joint depuis le démarrage) |

## Adresses

| Protocole | Champs de `adresse` | Exemple |
|---|---|---|
| `zigbee2mqtt` | `nom` : friendly_name Zigbee2MQTT, sans `#`, `+` ni `/`, unique ; pour un vrai équipement, son adresse IEEE, nom donné par défaut (E04 AD-2) | `{ nom: sim_lumiere_salon }` |
| `deconz` | `uniqueid` : MAC et endpoint deCONZ, **sans cluster**, en minuscules (`^([0-9a-f]{2}:){7}[0-9a-f]{2}-[0-9a-f]{2}$`), unique | `{ uniqueid: "00:15:8d:00:07:05:03:ec-01" }` |
| `tydom` | `endpoint` : `<appareil>/<endpoint>` de la box, listé par `nestor-ia-hub tydom autoriser`, unique ; types `volet` et `thermostat` | `{ endpoint: "1001/1001" }` |

`adresse` porte une seule clé, celle du protocole. Chaque protocole est enregistré par sa commande (`cmd/`) avec sa clé et sa validation : `config` ne connaît pas leurs formats (AD-10).

deCONZ : l'équipement d'adresse `A` rassemble chaque ressource `/lights` ou `/sensors` dont le `uniqueid` vaut `A` ou commence par `A-` (AD-2). Une lumière ou une prise se commande par sa ressource `/lights` ; un capteur climat rassemble ses ressources température et humidité.

Les adresses `zigbee2mqtt` commençant par `sim_` sont jouées par le simulateur `nestor-ia-sim` ; les adresses `deconz` de `tests/config/` par le faux deCONZ (`nestor-ia-sim deconz`) ; les adresses `tydom` par la fausse box (`nestor-ia-sim tydom`).

## Hors inventaire

Un équipement présenté par une passerelle sans entrée dans `equipements.yaml` est publié **hors inventaire** (`GET /api/v1/equipements/hors-inventaire`, E01-REQ-39), une fois par adresse, et ne se commande pas. Il suffit de le déclarer avec cette adresse pour le piloter.

| Champ | Valeurs possibles |
|---|---|
| `protocole` | `zigbee2mqtt`, `deconz`, `tydom` |
| `uniqueid` | adresse à déclarer (deCONZ : MAC et endpoint ; Zigbee2MQTT : friendly_name ; Tydom : `<appareil>/<endpoint>`) |
| `nomPasserelle` | nom donné dans la passerelle (Phoscon) |
| `modele`, `fabricant` | `modelid`, `manufacturername` deCONZ ; modèle et marque reconnus par Zigbee2MQTT ; s'ils sont connus |
| `vuLe` | première vue par le hub depuis son démarrage (UTC) |

Ne sont jamais hors inventaire : la pression (E01-REQ-52), la passerelle elle-même (`Configuration tool`) et les capteurs virtuels de deCONZ (`Daylight`, `CLIP…`). Zigbee2MQTT : chaque équipement appairé non déclaré, sauf le coordinateur.

## Groupes (`groupes.yaml`)

Un groupe rassemble des équipements admis par sa famille, ou d'autres groupes de la même famille, et se commande comme un équipement (E01-REQ-12 à 15). Le fichier est obligatoire ; sans groupe, il contient `groupes: []`.

| Champ | Type | Obligatoire | Valeurs possibles |
|---|---|---|---|
| `id` | UUID | oui | unique parmi tous les objets, immuable |
| `alias` | texte | non | voir Identifiants |
| `nom` | texte | oui | 1 à 64 caractères, unique parmi les groupes |
| `famille` | énumération | oui | `lumieres`, `prises`, `volets` |
| `pieceId` | UUID | non | pièce du groupe ; absent pour un groupe de plusieurs pièces |
| `membres` | liste d'UUID | oui | au moins 1, sans doublon |

| Famille | Types admis | Capacités du groupe |
|---|---|---|
| `lumieres` | `lumiere`, `lumiere_switch` | `marche` ; `niveau` si au moins un équipement final l'a |
| `prises` | `prise` | `marche` |
| `volets` | `volet` | `ouvert`, `position` |

- Une commande s'applique une fois à chaque équipement final, même atteint par deux sous-groupes, tous en même temps ; elle va à son terme même si le client abandonne.
- « Allumer » rend à chaque lumière son niveau mémorisé ; un niveau va à toutes les lumières variables, et allume (au-dessus de 0) ou éteint (0) les autres.
- Un membre qui ne répond pas est signalé (réponse 207), les autres sont commandés. Une lumière `murale` injoignable est seulement signalée « coupée au mur ».
- État, calculé à la lecture sur les équipements disponibles : `marche.valeur` vrai si au moins un est allumé, `mixte` s'ils diffèrent ; `niveau` commun, sinon `min` et `max`. Les autres sont listés dans `indisponibles` (E01-REQ-14 : aucun recalcul ne commande quoi que ce soit). Volets : `ouvert.valeur` vrai si au moins un est ouvert, `position` commune ou `min` et `max`.
- « Ouvrir » rend à chaque volet sa position mémorisée ; « fermer » ou une position vont à tous (E02 AD-9).
- Refusés au démarrage : un groupe circulaire (le cycle est nommé), un membre inconnu, en double ou d'une autre famille.

```yaml
groupes:
  - id: 0194e2b0-0001-7a00-8000-000000000001
    nom: Lumières Bébé
    famille: lumieres
    membres: [<lumière bébé>, <veilleuse bébé>]
  - id: 0194e2b0-0003-7a00-8000-000000000003
    nom: Toutes lumières
    famille: lumieres
    membres: [0194e2b0-0001-7a00-8000-000000000001, <lumière nous>]
```

## Mesures déclarées (`mesures.yaml`)

Fichier obligatoire (`mesures: []` si aucune), dans l'empreinte de la configuration. Appareils du réseau suivis par la Freebox, hors des équipements.

| Champ | Valeurs | Rôle |
| --- | --- | --- |
| `cle` | `player`, `nas` | Identifie la mesure dans l'API et les alertes |
| `nom` | 1 à 64 caractères | Nom affiché |
| `nomFreebox` | nom de l'appareil dans Freebox OS | Appareil suivi ; absent de la Freebox = injoignable |

La mesure `freebox` est toujours suivie, sans déclaration.

## Présence, mesures techniques et alertes

| Objet | Valeurs |
| --- | --- |
| Statut `presence` | `presents` (un téléphone compté en Wi-Fi, ou un invité), `absents` (chaque adulte a un téléphone reconnu et aucun n'est en Wi-Fi, sur 2 relevés complets), `inconnue` (avant le premier relevé, ou personne en Wi-Fi tant qu'un adulte n'a pas de téléphone reconnu) |
| Mesure `freebox` | `normale`, `degradee` (répond, connexion coupée), `injoignable` (aucun relevé complet depuis 30 s) |
| Mesure `player` | `normale`, `injoignable` (inactif depuis 15 min sans interruption ; jamais d'alerte). En veille avec des reprises plus rapprochées, il reste `normale` |
| Mesure `nas` | `normale`, `injoignable` ; `nas_injoignable` après 5 min, rien ne change si la Freebox ne répond plus |
| Mesure `tydom` | `normale`, `injoignable` (box muette depuis 5 min, ou accès refusé) ; absente si aucun équipement `tydom` |
| Mesures `mosquitto`, `zigbee2mqtt` | `normale`, `injoignable` (muet depuis 5 min) ; absentes si aucun équipement `zigbee2mqtt`. Mosquitto muet, seule son alerte s'ouvre |
| Mesure `raspberry_pi` | `normale`, `degradee` (une alerte `pi_*` ouverte) ; détail dans `pi` |
| Mesure `acces_distant` | `normale` (liaison AWS ouverte), `injoignable` (fermée) ; absente sans `NESTOR_IA_DISTANT_URL` |
| Mesure `historique` | `normale`, `injoignable` (des mesures attendent leur envoi depuis plus de 15 min) ; absente sans `NESTOR_IA_HISTORIQUE_URL` |
| Mesure `linky` | `normale`, `en_retard` (3 jours sans jour nouveau), `refuse` (jeton refusé) ; absente sans `NESTOR_IA_LINKY_JETON` et `NESTOR_IA_LINKY_PRM`, ou sans historique |
| Alerte `type` | `internet_coupe`, `freebox_muette`, `freebox_non_autorisee`, `horloge_non_synchronisee`, `equipement_muet`, `equipement_injoignable`, `pile_faible`, `lien_faible`, `passerelle_muette`, `nas_injoignable`, `pi_memoire`, `pi_processeur`, `pi_temperature`, `pi_disque`, `acces_distant_coupe` (liaison AWS fermée 5 min, sauf si `internet_coupe`), `notifications_en_echec` (envoi des notifications en échec depuis 1 h, internet marchant), `historique_en_retard` (gravité `alerte` : des mesures attendent leur envoi depuis 24 h, internet marchant), `linky_refuse` (gravité `alerte` : Conso API refuse le jeton ; ouverte aussitôt), `linky_en_retard` (gravité `alerte` : aucun jour nouveau depuis 3 jours, internet marchant), `sauvegarde_en_echec` (sans cible : sauvegarde sans l'archive de Zigbee2MQTT, ou aucune réussite depuis 48 h), `tydom_non_autorisee` (accès à la box absent, illisible ou refusé, ou certificat changé ; ouverte aussitôt, remplace `passerelle_muette`), `ouverture_oubliee` et `ouverture_maison_vide` (gravité `alerte` ; cible : le capteur) |
| Alerte `refermeeLe` | `ouverture_maison_vide` seulement : heure de la fermeture ; `depuis` y donne l'heure de l'ouverture, absent pour une fermeture seule |
| Alerte `depuis`, `rappels` | `ouverture_oubliee` : heure de l'ouverture ; `nombre` de rappels émis, `dernierLe`, `prochainLe` (absent s'il n'y en a plus), `arretesLe` (« laisser ouvert ») |
| Alerte `etat` | `ouverte`, `resolue` ; une seule alerte ouverte par type et cible, 200 résolues gardées |

Relevé toutes les 10 s (AD-24 ; 1 s dans la pile de tests, par `NESTOR_IA_FREEBOX_PERIODE`). Les téléphones comptés sont ceux des [appareils](#appareils-appareilsjson) reliés, non expirés ni révoqués, d'un profil autre que `tablette` (un « adulte » est tout autre profil), comparés par leur empreinte : aucune adresse dans un fichier, l'API, le journal ou les logs ([ADR-0027](../architecture/adr/0027-presence-par-les-telephones-appaires.md)).

## Notifications des téléphones (E06 AD-41 à AD-50)

| Famille (canal Android) | Alertes | Envoi |
|---|---|---|
| `ouvertures` | `ouverture_oubliee` (story 3.3) | tout de suite |
| `ouvertures` | `ouverture_maison_vide` (story 3.5) | tout de suite, même déjà refermée si elle a moins de 24 h ; la fermeture remplace la notification, avec son si la maison est toujours vide |
| `pannes` | gravité `erreur`, sauf `notifications_en_echec` | après 2 minutes, groupées |
| `a_surveiller` | gravité `alerte` | un résumé silencieux à 19 h |

Une même condition n'est notifiée qu'une fois par 24 h (sauf les ouvertures). Quand les alertes d'une notification sont résolues, « Terminé » la remplace. Mesure technique `notifications` : `normale` ou `injoignable`, absente sans clé ; l'alerte `notifications_en_echec` s'ouvre après 1 heure d'échec avec internet en marche.

## Historique des mesures (E05 AD-70 à AD-78)

Le hub écrit et relit lui-même MongoDB Atlas ([ADR-0025](../architecture/adr/0025-historique-mongodb-atlas-tenu-par-le-hub.md)) : base `nestor-ia`, collection `mesures`, un document par série et par jour UTC.

| Champ | Contenu |
| --- | --- |
| `_id` | `<série>\|AAAA-MM-JJ` : renvoyer un point déjà gardé est sans effet |
| `jour` | Minuit UTC ; un index efface le document après 5 ans |
| `p` | Les points du jour : heure en millisecondes → valeur ; `null` = plus de mesure |

Une série est `<uuid>.<capacite>` ou `raspberry_pi.<champ>` (`temperatureC`, `processeurPct`, `memoirePct`, `disquePct`) : ni nom, ni présence, ni auteur.

- Relevé chaque seconde : un point à chaque changement (au plus un par 5 min pour la température, l'humidité et le Raspberry Pi) et toutes les heures sans changement. `null` quand l'équipement est injoignable ou qu'un capteur de climat est muet depuis 3 h. Un volet compte une fois immobile 10 s. Rien avant la première synchronisation de l'horloge depuis le démarrage ; ensuite le relevé continue, même sans internet.
- Envoi toutes les 5 min ; en échec, nouvel essai après 1 min, puis de plus en plus espacé, 1 h au plus. Un point est gardé jusqu'à sa confirmation, 30 jours au plus.
- À la lecture, une valeur compte jusqu'au point suivant, 2 h au plus.
- La place prise (`dbStats` : données non compressées et index, collection `energie` comprise) est relevée après un envoi réussi, au plus une fois par heure, face aux 512 Mo de l'offre gratuite (E06 AD-104).

## Consommation d'électricité (E08 AD-1 à AD-7)

Même base et même connexion que l'historique, collection `energie` ([ADR-0026](../architecture/adr/0026-releve-linky-par-le-hub.md)), un document par jour. Le numéro de compteur n'y figure pas.

```json
{ "_id": "2026-12-30", "jour": "2026-12-30T00:00:00Z", "wh": 5248, "w": [132, 128, 140] }
```

| Champ | Valeurs possibles |
|---|---|
| `_id` | Jour `AAAA-MM-JJ`, à l'heure de Paris |
| `jour` | Le même en date, pour l'effacement après 5 ans |
| `wh` | Énergie du jour, entier ; absente si des quarts d'heure manquent |
| `w` | Puissance moyenne de chaque quart d'heure, en watts : 96 valeurs, 92 ou 100 au changement d'heure, `null` si elle manque ; absente pour un jour repris du passé |

Relire un jour le réécrit. Un total repris du passé ou un jour incomplet ne remplace jamais un jour déjà complet.

## Tarif de l'électricité (`energie.yaml`)

```yaml
tarifs:
  - { depuis: "2026-08-01", kwhEur: 0.22262 }
  - { depuis: "2026-10-01", kwhEur: 0.22861, abonnementAnEur: 187.12 }
```

| Champ | Valeurs possibles |
|---|---|
| `depuis` | Obligatoire. Premier jour du tarif, `AAAA-MM-JJ` ; du plus ancien au plus récent, sans doublon |
| `kwhEur` | Obligatoire. Prix TTC du kWh en euros, de 0 (exclu) à 2 ; option de base |
| `abonnementAnEur` | Facultatif. Abonnement TTC par an en euros, de 0 à 2000, réparti par jour |

Chaque jour est compté au tarif en vigueur ; avant le premier, des kWh sans euros. Liste obligatoire, `tarifs: []` si aucun.

## Phases, mode et Été

`phases.yaml` (obligatoire) déclare le fuseau et les cinq phases, toutes présentes, dans cet ordre :

| Champ | Valeurs possibles |
| --- | --- |
| `fuseau` | nom de fuseau connu (`Europe/Paris`), règles embarquées dans le binaire |
| `cle` | `petit_matin`, `reveil`, `journee`, `soiree`, `nuit` |
| `ouvre`, `repos` | `"HH:MM"`, hors de 02:00 à 02:59 ; toutes les phases sauf `soiree` ; croissants de `petit_matin` à `journee` ; `nuit` de 22:00 à 23:59 |
| `vacances`, `ete` | `"HH:MM"`, obligatoires, `journee` seulement : entre l'horaire du jour et ceux applicables, le plus tardif l'emporte |
| `coucher` | `{ hiver, ete }`, de −120 à 120 minutes après le coucher du soleil, `soiree` seulement ; `hiver` au jour le plus court, `ete` au plus long, proportionnel à la durée du jour entre les deux |

| Statut | Valeurs | Règle |
| --- | --- | --- |
| `phase` | `petit_matin`, `reveil`, `journee`, `soiree`, `nuit`, `inconnue` | `inconnue` tant que l'horloge n'a pas été synchronisée depuis le démarrage ; `prochaine` (`valeur`, `prevueLe`) donne la suivante |
| `mode` | `normal`, `vacances` | `normal` au premier démarrage |
| `ete` | `actif`, `inactif` | `inactif` au premier démarrage, indépendant du mode |

Jour de repos : samedi, dimanche ou jour férié de métropole (8 dates fixes, et lundi de Pâques, Ascension, lundi de Pentecôte), à la date du jour. La phase se calcule toutes les 10 s et après chaque choix de mode ou d'Été. Un cycle va d'un Petit matin au suivant : la phase avance, elle ne recule pas. La Soirée commence au plus tard 15 minutes avant la Nuit.

La position de la maison vient de `NESTOR_IA_POS_LONG_LAT` (`longitude,latitude`, métropole, arrondie à 0,1°), jamais publiée ni journalisée ; absente, le centre de la France.

## Scénarios (`scenarios.yaml`)

Fichier obligatoire (`scenarios: []` si aucun). Il déclare les règles d'éclairage, de volets et de chauffage que le hub exécute seul, sans internet ([ADR-0011](../architecture/adr/0011-scenarios-declares-dans-la-configuration.md)).

| Champ | Obligatoire | Valeurs possibles |
| --- | --- | --- |
| `id` | oui | UUID, unique parmi tous les objets |
| `alias` | non | unique parmi tous les objets |
| `nom` | oui | 1 à 64 caractères, unique parmi les scénarios |
| `quand` | oui | au moins un déclencheur, un champ chacun (`bouton` va avec `appui`) ; un seul suffit à lancer le scénario |
| `rejeu` | non | phases où un changement de présence, de mode ou d'Été réévalue le scénario ; demande un déclencheur `phase` de cette liste ; refusé si une action vise une lumière |
| `si` | non | conditions, toutes vraies au moment du lancement |
| `actions` | oui | au moins une, exécutées dans l'ordre |

| Déclencheur | Valeurs | Se produit |
| --- | --- | --- |
| `phase` | une des cinq phases | au début de cette phase |
| `heure` | `"HH:MM"`, hors de 02:00 à 02:59 | tous les jours à cette heure locale |
| `lever` | `{ hiver, ete }`, de −120 à 120 minutes | après le lever du soleil, même règle progressive que `coucher` |
| `presence` | `presents`, `absents` | quand la présence change et prend cette valeur |
| `bouton` et `appui` | UUID d'un équipement de type `bouton` ; `simple` ou `double` | à chaque appui reçu en direct de Zigbee2MQTT ; les autres appuis et un appui antérieur à la connexion sont ignorés |

| Condition | Valeurs | Vraie si |
| --- | --- | --- |
| `presence` | `presents`, `absents` | la présence publiée a cette valeur |
| `mode` | `normal`, `vacances` | le mode a cette valeur |
| `ete` | `actif`, `inactif` | le réglage Été a cette valeur |
| `phases` | liste de phases | la phase en cours est dans la liste |
| `avant` | `"HH:MM"`, hors de 02:00 à 02:59 | cette heure n'est pas passée dans le cycle en cours, d'un Petit matin au suivant |

| Action | Règle |
| --- | --- |
| `equipementId` ou `groupeId` | un seul des deux : lumière, volet ou thermostat, ou groupe de lumières ou de volets |
| `marche`, `niveau`, `inverser: true`, `position` ou `consigne` | la valeur de base, un seul champ, que la cible sait commander : `marche`, `niveau` et `inverser` (lumière ; `inverser` éteint la cible si une de ses lumières disponibles est allumée, sinon l'allume), `position` 0 à 100 (volet), `consigne` 10 à 30 °C par pas de 0,5 (thermostat) |
| `variantes` | volet ou thermostat : liste ordonnée ; chacune porte `si` (au moins `presence`, `mode` ou `ete`) et une valeur de la même capacité. La première dont toutes les conditions sont vraies l'emporte, sinon la valeur de base ; deux conditions identiques sont refusées |
| `seulementAllumees: true` | avec `marche: false` : seules les lumières qui ne sont pas connues éteintes sont commandées |
| `sansRefermer: true` | avec `position` : un volet déjà au moins aussi ouvert n'est pas commandé, ni un volet de position inconnue |
| `sansRouvrir: true` | avec `position` : un volet déjà au moins aussi fermé n'est pas commandé ; position inconnue : commandé. Exclut `sansRefermer` |

Pour un volet en mouvement, la borne compare avec la position visée.

Exécution : le hub examine les déclencheurs chaque seconde et lance un scénario à la fois. Entre deux déclenchements il ne corrige rien : une commande manuelle tient. Une heure passée pendant un arrêt, ou avec plus de 5 min de retard, est journalisée `manque` et jamais rattrapée ; au redémarrage, seules les dernières 24 h sont comptées. Un appui est traité tout de suite. Sans heure sûre, seuls les déclencheurs de présence et de bouton partent, et rien n'est rejoué. Un scénario nouveau est `actif`.

Rejeu : quand la présence, le mode ou l'Été change, le hub calcule, pour chaque action des scénarios dont `rejeu` contient la phase en cours, la valeur avant et après, conditions du scénario comprises. Il commande seulement si la valeur après existe et diffère ; un scénario que sa phase vient de lancer n'est pas rejoué. La ligne `scenario` porte `rejeu:presence`, `rejeu:mode` ou `rejeu:ete` ; un rejeu qui n'envoie rien ne va que dans les logs.

Chauffage : si le `regime` du thermostat vaut `arret`, la consigne d'un scénario n'est pas envoyée (`refus`, `thermostat_arrete`) ; une commande manuelle reste possible. Un résultat `succes` signifie que la box a accepté la commande.

## Supervision des équipements (`supervision.yaml`)

Fichier obligatoire. Tous les champs sont requis, aucun autre n'est admis.

| Champ | Valeurs | Rôle |
|---|---|---|
| `zigbee.coordinateur` | `{ pieceId, plan: { x, y } }`, facultatif (seule exception à « tous requis ») | place de la ConBee sur la carte Zigbee (E06 AD-25) |
| `zigbee.pileFaiblePct` | 1 à 99 | alerte sous cette valeur, résolue 5 points au-dessus |
| `zigbee.lienFaibleLqi` | 1 à 255 | meilleur lien du maillage, dans les deux sens |
| `zigbee.silenceClimatHeures`, `silenceOuvertureHeures` | 1 à 8760 | capteur muet |
| `zigbee.lumiereHorsReseauHeures` | 1 à 8760 | lumière ou prise non murale hors réseau |
| `raspberryPi.memoirePct`, `processeurPct`, `disquePct` | 1 à 99 | seuil du Pi : atteint sur 5 relevés d'une minute, résolu après 5 relevés à 5 points dessous |
| `raspberryPi.temperatureC` | 40 à 85 | même règle, à 5 °C dessous |
| `sauvegarde.heureUtc` | `"HH:MM"` | heure UTC de la sauvegarde quotidienne sur le NAS |
| `ouvertures` | liste, `[]` si aucune | ouvertures surveillées (voir ci-dessous) |
| `ouvertures[].equipementId` | équipement déclaré, de type `capteur_ouverture`, une seule fois | capteur surveillé |
| `ouvertures[].alerteSecondes` | 1 à 86400 | durée d'ouverture qui ouvre `ouverture_oubliee` |
| `ouvertures[].rappelsSecondes` | 0 à 5 valeurs croissantes, supérieures à `alerteSecondes`, 86400 au plus | rappels, comptés depuis l'ouverture |
| `ouvertures[].attenteRetourSecondes` | 0 à 600, facultatif (0 si absent) | maison vide : temps laissé à un téléphone pour retrouver le Wi-Fi avant de signaler |

Santé vérifiée toutes les 10 min (deCONZ lui-même chaque minute, `passerelle_muette` après 5 min, sans autre alerte pendant ce temps). Un capteur injoignable est signalé après deux contrôles de suite ; une lumière murale hors réseau n'ouvre aucune alerte. Un volet ou un thermostat injoignable suit la règle des capteurs ; un thermostat sans température à jour depuis le seuil d'un capteur climat est muet ; box muette ou non autorisée, aucune alerte par volet. Le maillage est relevé au démarrage, à 3 h UTC et à la demande. Zigbee2MQTT : 3 min d'attente au plus ; sans réponse, la carte précédente est gardée jusqu'à la nuit suivante. Mosquitto et Zigbee2MQTT ont chacun leur mesure et leur `passerelle_muette` ; Mosquitto muet, lui seul est signalé.

### Ouvertures oubliées

Chaque seconde, le hub relit les capteurs déclarés. Une ouverture qui dure ouvre une alerte, rappelée aux délais déclarés, puis plus rien ; « laisser ouvert » arrête les rappels, la fermeture résout l'alerte. Aucun équipement n'est commandé. Un capteur qui n'est pas `disponible` n'ouvre, ne rappelle et ne résout rien. Au redémarrage, une alerte ouverte est reprise ; un seul rappel part si plusieurs sont échus, et pas avant une heure sûre. Une alerte dont l'ouverture n'est plus déclarée se résout.

### Ouvertures maison vide

Quand la présence est Absents, une ouverture surveillée qui s'ouvre ou se ferme ouvre `ouverture_maison_vide` après `attenteRetourSecondes` ; un retour pendant l'attente l'annule. La fermeture résout l'alerte. Plusieurs passages pendant l'attente n'en font qu'un : première ouverture, dernière fermeture. La première lecture après un démarrage sert de référence et ne signale rien. Le texte de la notification ne dit pas que la maison est vide.

## Raspberry Pi (mesure `raspberry_pi`)

Relevé chaque minute, sans privilège. Une mesure illisible est absente et ne change aucune alerte. Les valeurs ne sont pas conservées.

| Champ de `pi` | Source | Sens |
| --- | --- | --- |
| `memoirePct`, `memoireDisponibleMo` | `/proc/meminfo` | total moins `MemAvailable` |
| `memoireDisponibleMinMo` | | plus bas depuis le démarrage du hub |
| `processeurPct` | `/proc/stat` | moyenne depuis le relevé précédent, absente au premier |
| `temperatureC` | `/sys/class/thermal/thermal_zone0/temp` | |
| `disquePct` | volume `/donnees` | comme `df` |

## Sauvegarde sur le NAS

Chaque jour à `sauvegarde.heureUtc` (au démarrage si l'heure a été manquée, puis toutes les heures après un échec), le hub envoie une archive `tar.gz` chiffrée (AES-256-GCM) : `config/*.yaml`, `etats.json`, `journal.jsonl`, `freebox.jeton`, `tydom.acces`, `invites.json`, `autorite.cle`, `comptes.json`, `zigbee2mqtt.zip` si un équipement utilise Zigbee2MQTT (base, réseau et configuration, clé réseau comprise), et `deconz-zll.db` si un équipement utilise deCONZ et que `NESTOR_IA_DECONZ_DOSSIER` est donné (équipements appairés, clés d'accès et clé réseau). S'il manque l'un de ces deux derniers, le reste est déposé pour le jour (jamais à la place de l'archive du mois), `sauvegarde_en_echec` s'ouvre et le hub réessaie une heure plus tard. Elle est déposée sous `nestor-ia-en-cours.tmp`, relue, comparée puis renommée.

| Fichier sur le NAS | Conservation |
| --- | --- |
| `nestor-ia-<jour>.sauvegarde` (`lundi` à `dimanche`) | une semaine |
| `nestor-ia-mois-<01 à 12>.sauvegarde` (première réussite du mois) | un an |

`sauvegarde restaurer` écrit dans le volume les fichiers de l'archive la plus récente, jamais les YAML : la configuration en service reste celle de l'image, les écarts sont signalés. Si la plus récente n'a pas `zigbee2mqtt.zip` ou `deconz-zll.db`, il vient de la dernière archive qui l'a. Chacun est à remettre à la main, passerelle arrêtée, puis à supprimer du volume du hub : le premier dans le volume de Zigbee2MQTT, le second dans le dossier de deCONZ sous le nom `zll.db`.

## Fichiers du volume de données

| Fichier | Contenu |
| --- | --- |
| `cle-jetons.pem`, `journal.jsonl` | Clé des jetons, journal |
| `freebox.jeton` | Jeton de la Freebox, chiffré (AES-256-GCM) avec `NESTOR_IA_CHIFFREMENT_CLE` |
| `tydom.acces` | Identifiant, mot de passe et empreinte du certificat de la box Tydom, chiffrés avec la même clé ; créé par `tydom autoriser` |
| `appareils.json` | [Appareils](#appareils-appareilsjson) ; pas sauvegardé |
| `comptes.json` | [Comptes associés](#comptes-associés-comptesjson) ; sauvegardé |
| `heure.json` | Dernière heure sûre : un jeton de téléphone ne rajeunit pas après un redémarrage sans internet |
| `autorite.cle`, `autorite.pem` | Autorité HTTPS de la maison (clé et certificat, chiffrés avec `NESTOR_IA_CHIFFREMENT_CLE`, sauvegardés) et son certificat public |
| `distant.cle` | Clé privée de la liaison AWS (P-256), créée par `distant preparer`, chiffrée avec la même clé ; non sauvegardée |
| `etats.json` | Présence, mesures, alertes, phase, mode, Été, état et dernier déclenchement des scénarios, et dernière sauvegarde (à chaque changement) et états des équipements (au plus une fois par minute et à l'arrêt) ; illisible, il est renommé `etats.json.illisible` |
| `historique.jsonl` | Mesures en attente d'envoi depuis plus de 15 minutes, ou à l'arrêt ; droits 0600, effacé une fois tout envoyé, hors de la sauvegarde du NAS |
| `invites.json` | [Invités](#invités-invitesjson) ; illisible, il est renommé `invites.json.illisible` et les invités sont à recréer ; après une restauration, un nouveau code relie chaque téléphone |
| `linky.json` | Requêtes du jour à Conso API, heure du relevé, avancement de la reprise du passé (E08 AD-2) ; droits 0600, hors de la sauvegarde du NAS. Absent ou illisible : le hub attend le lendemain, car il ne sait plus ce qui est déjà parti |
| `notifications.json` | Téléphones inscrits aux notifications (identifiant, adresse d'envoi Firebase, `actives`, sujet du jeton, dates) et ce qui leur a été envoyé ; droits 0600, hors de la sauvegarde du NAS : chaque téléphone se réinscrit |

Au redémarrage, un équipement reprend son dernier état (niveau mémorisé compris) sans qu'aucune commande soit envoyée.

## Validation

Le hub refuse de démarrer (et `nestor-ia-hub config verifier` échoue) en nommant le fichier, la ligne et l'erreur si un champ est inconnu ou manquant, si une valeur sort de ses valeurs possibles, si un `id`, un `alias`, un nom de pièce, d'équipement, de groupe ou de scénario, ou une adresse est en double, si aucune pièce ou aucun équipement n'est déclaré, ou si une référence ne renvoie à rien. Exemple :

```
configuration invalide : config/equipements.yaml, ligne 9 : équipement n°2 : pieceId "…" ne renvoie à aucune pièce
```

L'empreinte servie par `/api/v1/configuration` (SHA-256 des fichiers, dans l'ordre de lecture) identifie la configuration en service.
