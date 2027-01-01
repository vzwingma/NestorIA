# NestorIA : architecture cible

> Statut : **référence** (validée le 18 décembre 2026). Document d'entrée pour la méthode BMAD (brief, PRD, architecture).
> Décisions structurantes : voir [docs/adr](adr/README.md).

NestorIA, le gardien de votre nid (Nestor + nest + IA) : l'application domotique familiale qui remplace Domoticz. Projet personnel, publié en open source sur GitHub par commodité, pas comme produit.

## 1. Résumé et recommandation

Un **hub local unique** pilote directement les équipements, doublé d'un **plan de contrôle sur AWS** pour l'accès distant, l'application mobile et l'IA. Le hub et les services cloud sont écrits en **Go** ; l'application mobile et web en **TypeScript (React Native / Expo)**.

- La maison continue de fonctionner sans internet : automatisations, groupes et commandes locales tournent sur le hub.
- Domoticz, les dispositifs virtuels et les scripts Lua disparaissent : groupes et règles deviennent des objets déclarés du hub, testables.
- Le Tydom Bridge Node.js est porté en module du hub ; la clé ConBee III reste pilotée par deCONZ ([ADR-0031](adr/0031-deconz-conserve-bascule-suspendue.md)).
- Aucun port ouvert à la maison : le hub ouvre une connexion sortante chiffrée vers AWS.
- L'IA (Claude) agit uniquement via des outils exposés par le hub, avec confirmation pour les actions sensibles.

Rien n'est déployé à ce stade.

## 2. Existant et problèmes

L'installation actuelle compte 5 briques sur 3 machines pour environ 20 équipements et 56 métriques ; elle est documentée dans le dépôt [vzwingma/domotique](https://github.com/vzwingma/domotique) et son [wiki](https://github.com/vzwingma/domotique/wiki).

| Brique | Où | Rôle | Devenir cible |
|---|---|---|---|
| Domoticz (Docker) | NAS | Orchestration, UI, dispositifs virtuels, scripts dzVents ; accès externe par un proxy Apache (port ouvert sur la Freebox, certificat auto-signé) | Remplacé par le hub et l'application |
| deCONZ + clé ConBee | Raspberry | Passerelle Zigbee (lumières, prises, capteurs) | Conservé, piloté par le hub ; bascule Zigbee2MQTT suspendue ([ADR-0031](adr/0031-deconz-conserve-bascule-suspendue.md)) |
| Tydom Bridge (Node.js) | Docker sur le NAS | Pilote la box Delta Dore Tydom (volets, thermostats) | Porté en module natif du hub : protocole de la bibliothèque tydom-client réimplémenté en Go (rétroconception déjà documentée) |
| Suivi Linky | Plugin Python Domoticz (fork maintenu de DomoticzLinky, v3.1.0) | Consommation (pas de 15 min) et production (pas de 30 min) via Conso API, à J-1 | Relevé par le hub, consommation seule ([ADR-0026](adr/0026-releve-linky-par-le-hub.md)) |
| Freebox | Box internet | Présence via téléphones connectés | Connecteur local du hub (API Freebox OS) |

Problèmes à résoudre : trop de composants, Domoticz surchargé, ergonomie médiocre, scripts Lua difficiles à maintenir, groupes simulés par des dispositifs virtuels.

**Linky** : le plugin actuel ([vzwingma/DomoticzLinky](https://github.com/vzwingma/DomoticzLinky)) interroge [Conso API](https://conso.boris.sh) (API Enedis « Mesure synchrone V2 », jeton personnel valable 3 ans), dans la limite de 3 requêtes par jour et par compteur. Les données arrivent avec un jour de décalage : Linky sert à l'historique et aux analyses de l'IA, pas au temps réel. Pas de module sur la prise TIC. Le hub reprend le budget d'appels et les en-têtes obligatoires, au tarif de base.

**Automatisations actuelles** : 32 scripts dzVents, environ 2 900 lignes ([domoticz/scripts/dzVents](https://github.com/vzwingma/domotique/tree/master/domoticz/scripts/dzVents)), rangés en 9 familles qui deviennent toutes des briques natives du hub.

| Famille | Scripts | Ce qu'ils font | Devenir dans le hub |
|---|---|---|---|
| Scénarios de la journée | 7 (Scene_0 à Scene_4, avec 3 variantes de journée) | Préparation du chauffage, réveil, journée (normale, été, vacances), soirée, nuit ; horaires différents en semaine, le week-end et les jours fériés | Moteur de scénarios déclaratif : phase de la journée × mode du domicile × présence |
| Mode et présence | 4 (Device_Mode_Domicile, Device_Presence_Domicile, Devices_Telephones, Device_Label_Scene_Phase) | Présence d'après les téléphones, anti faux positifs, rejeu des scénarios jusqu'à la phase en cours, restauration au redémarrage | États natifs « présence » et « mode », invités compris, avec rejeu automatique |
| Groupes | 3 (Groupes_Lampes, Groupes_Volets, Devices_Lampes_Groupe) | Appliquer un niveau à un groupe, groupes de groupes, réalignement du groupe quand un élément change | Groupes natifs, sans dispositif virtuel |
| Lampes et ouvertures | 2 (Devices_Lampes, Devices_Ouvertures) | Extinction en absence, la nuit et après le lever du soleil ; alerte si une porte ou une fenêtre reste ouverte | Règles du hub, alertes vers l'application et Signal |
| Capteurs | 1 (Devices_TempHumidity) | Fusion des capteurs Xiaomi température / humidité en un dispositif par pièce | Disparaît : le modèle d'équipement unifié porte les deux mesures |
| Tydom | 5 (Tydom_*) | Températures (toutes les heures), rafraîchissement (12 min), positions des volets (30 min, avec reprises), consignes et commandes | Module Tydom du hub, à l'écoute des événements plutôt qu'en interrogation périodique si la box le permet |
| Freebox | 3 (Freebox_login, Freebox_LAN_statuts, Freebox_statut) | Session API Freebox, téléphones connectés, état de la connexion internet | Connecteur Freebox du hub |
| Zigbee | 2 (Zigbee_health, Zigbee_map) | Équipements injoignables ou muets, piles faibles, carte du réseau | Supervision intégrée, alimentée par deCONZ (disponibilité, piles, carte) |
| Système | 5 (Config_check, Health_check_dzVents, global_data, global_HTTP_response, JoursFeries_API) | Contrôles au démarrage, bilan de santé quotidien, configuration, erreurs HTTP, jours fériés | Configuration, supervision et calendrier du hub |

Les paramètres des scénarios (niveaux de volets, consignes, horaires) seront repris un par un lors de la thématique Inventaire.

## 3. Exigences et principes

1. **Local d'abord** : une commande ou une automatisation ne dépend jamais d'internet. Le cloud ajoute des services, il n'est pas sur le chemin critique.
2. **Un seul modèle d'équipement** : chaque lumière, prise, volet, thermostat ou capteur expose les mêmes capacités (on/off, niveau, position, consigne, mesure), quel que soit le protocole. Les groupes (« tous les volets ») sont des objets natifs, pas des dispositifs virtuels.
3. **Automatisations déclarées et testées** : les règles remplacent les scripts Lua, s'écrivent en fichiers versionnés (YAML ou code) et ont des tests.
4. **Sécurité par défaut** : aucun port entrant à la maison, authentification forte, journal de toutes les actions, y compris celles de l'IA.
5. **IA-native** : l'IA est un client comme les autres, qui passe par les mêmes outils que l'application ; le code est produit par des agents IA, guidé par des spécifications et des tests.

Cible de performance (hypothèse à valider) : moins de 300 ms entre l'appui dans l'application et l'action sur l'équipement en local, moins de 1 s depuis l'extérieur.

## 4. Solution cible

Version interactive (Archify) : [architecture globale](https://vzwingma.github.io/NestorIA/architecture-globale.html), source `docs/.archify/architecture-globale/candidate.json`, à mettre à jour avec le schéma ci-dessous.

```mermaid
flowchart TB
  subgraph Clients
    APP[Application Android]
    WEB[Web, pass invité QR]
    SIG[Signal, 2 admins]
  end
  subgraph AWS
    API[API + Cognito<br/>admins, invités, enfant]
    SITE[Version web<br/>S3 + CloudFront]
    AGENT[Agent IA Go<br/>Claude, outils du hub]
    SCLI[signal-cli<br/>petite instance ARM]
    IOT[AWS IoT Core<br/>MQTT, certificat client]
    %% Le Linky est relevé par le hub, plus bas (ADR-0026)
  end
  subgraph Maison["Maison, en local"]
    subgraph RPI["Raspberry Pi 3"]
      HUB[Hub Go<br/>équipements, groupes, scénarios,<br/>présence, outils IA]
      DCZ[deCONZ + ConBee III]
      %% Zigbee2MQTT et Mosquitto : bascule suspendue (ADR-0031)
    end
    TYDOM[Box Tydom<br/>volets, thermostats]
    FBX[Freebox<br/>présence, invités Wi-Fi]
    NAS[NAS : sauvegardes]
  end
  APP --> API
  WEB --> API
  SITE -->|page, sans donnée| WEB
  SIG <--> SCLI
  SCLI --> AGENT
  API --> AGENT
  API --> IOT
  AGENT --> IOT
  HUB <-->|mesures, relecture| HIST[MongoDB Atlas<br/>historique]
  HUB -->|3 requêtes par jour au plus| LINKY[Conso API<br/>relevés Linky d'Enedis]
  IOT <-->|connexion sortante chiffrée, aucun port ouvert| HUB
  HUB <-->|API REST, événements| DCZ
  %% Zigbee par deCONZ (ADR-0031)
  HUB <--> TYDOM
  HUB --> FBX
  APP -.->|en local, sans internet| HUB
  HUB -->|HTTPS sortant| FCM[Firebase, Google]
  FCM -->|notifications| APP
```

**Hub local** (Raspberry Pi 3) : un hub en Go intègre deCONZ (API REST et flux d'événements), Tydom et Freebox, porte le modèle d'équipements, les groupes et les règles. Il publie l'état vers AWS IoT Core (MQTT sur TLS, certificat client) et reçoit les commandes distantes par ce même canal sortant.

**Plan de contrôle AWS** : API de l'application, authentification, agent IA et client Signal, et un courriel quand la maison se tait. Les notifications des téléphones partent du hub, par Firebase ([ADR-0019](adr/0019-notifications-envoyees-par-le-hub-firebase.md)) ; l'historique aussi, vers MongoDB Atlas ([ADR-0025](adr/0025-historique-mongodb-atlas-tenu-par-le-hub.md)). Le hub relève aussi le Linky chez Conso API ([ADR-0026](adr/0026-releve-linky-par-le-hub.md)).

En local, l'application parle directement au hub ; depuis l'extérieur, l'application, le web et Signal passent par AWS, qui joint le hub par la connexion que celui-ci a ouverte.

### Options écartées

| Critère | **A. Hub local + AWS (retenue)** | B. Cloud d'abord | C. Home Assistant + couche maison |
|---|---|---|---|
| Fonctionne sans internet | Oui, complet | Non | Oui |
| Latence d'une commande locale (estimée) | ~10 à 50 ms | ~100 à 300 ms | ~50 à 100 ms |
| Composants à la maison | 1 hub + deCONZ | 3 agents minces + deCONZ | HA + deCONZ ou ZHA |
| Maîtrise et ergonomie | Totale | Totale | Partielle, limitée par HA |
| Effort de construction | Moyen à élevé | Moyen | Faible |
| Coût AWS mensuel | Faible (quelques euros) | Plus élevé (calcul permanent) | Faible |
| Surface d'attaque | Faible, aucun port entrant | Faible, mais tout est dans le cloud | Moyenne, HA exposé ou relayé |
| Intégration IA | Native, outils du hub | Native | Via l'API ou le serveur MCP de HA |

Voir [ADR-0004](adr/0004-hub-local-et-plan-de-controle-aws.md).

## 5. Langages

Go pour le hub et les services cloud ([ADR-0001](adr/0001-langage-go.md)). Application : React Native avec Expo, qui produit l'application Android et l'interface web depuis le même code (iOS possible plus tard), avec notifications push et widgets.

## 6. Couche IA

L'IA est un agent Claude (API Anthropic, facturée à l'usage) qui n'agit qu'au travers d'outils exposés par le hub, sous forme de serveur MCP. Elle ne touche jamais directement un équipement.

| Capacité | Exemple | Fonctionnement |
|---|---|---|
| Commande en langage naturel | « Ferme tous les volets sauf la chambre » | L'agent traduit en appels d'outils (`list_devices`, `set_state`, `run_group`) |
| Questions sur l'état | « Il fait combien dans le salon ? » | Lecture d'état et d'historique |
| Notifications contextuelles | Fenêtre ouverte + chauffage actif ; tout le monde est parti et une lumière reste allumée | Règles déterministes du hub, message rédigé par l'IA |
| Suggestions | « Tu fermes les volets vers 21 h chaque soir : je l'automatise ? » | Analyse périodique de l'historique, proposition de règle à valider |
| Anticipation | Préchauffer avant le retour, d'après la présence Freebox et les habitudes | Règle proposée par l'IA, exécutée par le hub une fois validée |

**Garde-fous** : les règles critiques restent déterministes sur le hub ; l'IA propose, l'humain valide ; les actions sensibles (tout ouvrir en absence, couper le chauffage) demandent une confirmation ; chaque action IA est journalisée.

**Coût** : l'abonnement Claude Pro ne couvre pas les appels d'une application ; le hub utilise une clé API Anthropic. Estimation à vérifier : Haiku 5.5 pour les commandes (~50/jour, ~0,70 $/mois), Sonnet 5.5 pour une analyse hebdomadaire (~0,50 $/mois), soit ~1 à 2 $/mois. Côté AWS, quelques euros par mois ; le poste principal est le conteneur permanent signal-cli (~3 à 4 $/mois, estimé).

**Canaux** : application (texte et voix), puis Signal en client bidirectionnel ([ADR-0003](adr/0003-signal-bidirectionnel-signal-cli.md)).

## 7. Sécurité et accès distant

Aucun port n'est ouvert sur la Freebox : tout l'accès distant passe par le canal sortant du hub vers AWS IoT Core. Le port ouvert aujourd'hui pour le proxy Apache de Domoticz sera fermé à la bascule.

- **Hub ↔ AWS** : MQTT sur TLS avec certificat client propre au hub, politique IoT limitée à ses propres sujets.
- **Application ↔ AWS** : Cognito (passkeys ou mot de passe + second facteur), un compte par personne, jetons courts. Rôles : 2 administrateurs (un Android chacun) ; invité, limité dans le temps et à un périmètre choisi, sans règles ni IA ; enfant prévu, inactif pour l'instant.
- **Accès invité** : un administrateur crée un invité depuis la version web ; un QR code de 5 minutes, à usage unique, ouvre la page web reliée avec le rôle `invite`, sans installation ni compte. Le hub signe le code et le pass et tient la liste ; AWS n'en garde rien et écarte les fausses signatures. Accès de 1 jour à 1 mois, retiré à tout moment. Un invité déclaré « reste à la maison » empêche le passage en Absents jusqu'à la fin de son accès. Détails : [ADR-0022](adr/0022-pass-invite-verifie-par-le-cloud-et-le-hub.md).
- **En local** : l'application parle directement au hub (TLS, même identité), sans internet. Identité locale : le hub émet et vérifie lui-même des jetons Ed25519 (90 jours, renouvelés en local), chaque téléphone étant appairé une fois ; un téléphone appairé peut associer un compte Google à sa personne (ticket du hub : le portier n'admet la création du compte que pendant sa validité, et le hub garde l'association) ; le pass invité est émis par le hub et accepté à distance seulement. TLS local : autorité de certification privée NestorIA, limitée aux adresses privées et embarquée dans l'application Android ; le hub renouvelle seul son certificat de service (port 8443 ; le HTTP du port 8080 reste jusqu'à ce que chaque téléphone soit appairé). Détails et limites : [ADR-0005](adr/0005-jetons-identite-emis-par-le-hub.md).
- **Secrets** (Tydom, Freebox, clé IA) : AWS Secrets Manager côté cloud, fichier chiffré côté hub, jamais dans le code. Jeton et numéro de compteur du Linky : variables de la pile Portainer.
- **Traçabilité** : journal horodaté de chaque commande (qui, quoi, depuis où, humain ou IA).
- **Mises à jour** : images signées, construites par CI, déployées sur le hub avec retour arrière possible.

## 8. Matériel et hébergement

| Machine | Caractéristiques | Rôle cible |
|---|---|---|
| Raspberry Pi 3 | Raspberry Pi OS Lite 64 bits (ARM64), 1 Go de RAM, clé ConBee III | Hub Go, deCONZ |
| NAS Asustor AS1102T | ARM64, 1 Go de RAM | Domoticz pendant la migration, puis sauvegardes |
| Téléphones | Android uniquement | Application, widgets, notifications push |

Point de vigilance : 1 Go de RAM suffit pour ces deux services (545 Mo disponibles au minimum, mesurés en décembre 2026). Un Raspberry Pi plus récent reste l'option de repli.

## 9. Migration Zigbee2MQTT

**Suspendue** le 1er janvier 2027 : on reste sur deCONZ pour l'instant ([ADR-0031](adr/0031-deconz-conserve-bascule-suspendue.md), qui dit aussi quand rouvrir la question). Le plan prévu, en une fois sur la ConBee III actuelle, reste dans l'[ADR-0002](adr/0002-zigbee2mqtt-bascule-unique.md).

## 10. Feuille de route

Quatre phases, chacune livrable seule ; Domoticz reste en service jusqu'à la dernière. Chaque porte est un critère vérifiable avant de passer à la phase suivante.

| Phase | Contenu | Porte de sortie |
|---|---|---|
| 1. Inventaire et socle | Inventaire des équipements, groupes et scripts Lua ; hub Go : modèle d'équipements, Freebox, Zigbee2MQTT préparé | Tous les équipements Zigbee compatibles, hub testé |
| 2. Hub complet | Portage du Tydom Bridge en Go ; groupes et règles natives | Toutes les règles Lua reproduites et testées |
| 3. Cloud et application | AWS IoT Core, API, Cognito, historique (MongoDB Atlas) ; application mobile et web v1, notifications push | Pilotage depuis l'extérieur sans port ouvert |
| 4. IA et bascule | Agent Claude avec les outils du hub, suggestions ; messagerie, puis arrêt de Domoticz | — |

Construction IA-native : spécifications et tests écrits d'abord, code produit par agents, revue humaine à chaque porte.

## 11. Thématiques à approfondir (entrées BMAD)

Chaque thématique sera creusée une par une (fonctionnalités, ergonomie, design, implémentation), dans cet ordre :

1. **Inventaire et modèle d'équipements** : liste exacte des équipements, métriques, groupes et scripts Lua ; capacités communes.
2. **Hub et intégrations** : Zigbee par deCONZ, portage Tydom, Freebox, Linky ; règles et groupes natifs.
3. **Application mobile et web** : parcours, écrans, ergonomie, design, widgets, notifications.
4. **Cloud et sécurité** : IoT Core, API, comptes et droits, historique, coûts.
5. **IA** : commandes en langage naturel, notifications, suggestions, anticipation, garde-fous.
6. **Messagerie** : client Signal bidirectionnel (signal-cli).
7. **Exploitation** : déploiement, mises à jour, supervision, sauvegardes, bascule depuis Domoticz.

Implémentation avec la BMAD Method : ce document et les approfondissements servent d'entrées (brief, PRD, architecture), découpés ensuite en epics et stories réalisées par les agents BMAD, avec revue humaine à chaque porte.

## 12. Questions ouvertes

- Signal : numéro de téléphone dédié au compte maison, à fournir.
- Liste des dispositifs virtuels Domoticz et paramètres des scénarios, à relever lors de l'inventaire.
