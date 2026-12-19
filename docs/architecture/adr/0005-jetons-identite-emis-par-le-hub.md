# ADR-0005 : Jetons d'identité émis et vérifiés par le hub

- Statut : Accepté (décisions et format du jeton validés par 👤 le 2026-12-19)
- Date : 2026-12-19

## Contexte

INV-3 impose de refuser toute requête sans identité valide, au hub comme au cloud. INV-1 impose au hub d'exécuter chaque commande locale sans internet. L'[ADR-0004](0004-hub-local-et-plan-de-controle-aws.md) confie les identités à Cognito (nom partagé « Utilisateur » détenu par le cloud) et prévoit qu'en local l'application parle au hub « avec la même identité », sans dire comment le hub la vérifie hors ligne. Un jeton Cognito ne se vérifie hors ligne que pendant sa durée de vie (24 h au plus) et ne se renouvelle qu'en joignant Cognito.

Contraintes :

- Raspberry Pi 3 sans RTC ni composant de sécurité (OQ-15 : horloge Linux synchronisée, alerte sinon).
- 2 administrateurs Android ; invités sans compte (E07) ; rôle enfant inactif.
- Aucun port entrant (INV-2) ; journal complet (INV-6) ; un pass invité actif interdit le mode Absent (INV-10).
- OQ-16 : aucun jeton, numéro de téléphone ni adresse MAC vers AWS.

## Décision

Le hub émet et vérifie lui-même des jetons d'identité signés Ed25519, délivrés à chaque téléphone lors d'un appairage unique et renouvelés sans action de l'utilisateur.

### Jeton d'appareil (administrateur, plus tard enfant)

- Clé Ed25519 propre au hub, privée jamais hors du hub, distincte de la clé TLS et du certificat IoT Core.
- Format JWT (JWS compact), `alg: EdDSA` seul accepté, `kid`. Contenu : émetteur (id du hub), sujet (id Cognito), type `appareil`, rôle, id d'appareil, génération, émission, expiration. Ni nom, ni numéro de téléphone, ni adresse MAC.
- Validité 90 jours. Renouvellement glissant : à l'ouverture d'une session locale, nouveau jeton (génération + 1) s'il reste moins de 30 jours selon l'horloge du hub (jamais celle du téléphone) ou si le `kid` n'est plus courant.
- Accepté seulement par l'API locale ; jamais transmis à AWS (OQ-16) ; stocké chiffré par le Keystore Android.
- Registre des appareils sur le hub (id, utilisateur, rôle, appairage, dernière utilisation, génération courante, état). Une requête est acceptée si la signature est valide, l'appareil présent, son état actif et la génération courante.
- Détection de rejeu : une génération antérieure présentée = appareil révoqué + alerte aux administrateurs.

### Appairage (une fois par téléphone)

- (a) En ligne, sur le Wi-Fi de la maison : le téléphone présente un jeton Cognito récent ; le hub le vérifie avec les clés publiques Cognito en cache et émet le jeton d'appareil. Aucun jeton ne transite par AWS ; cela fonctionne si la box n'a plus internet mais que le téléphone a obtenu son jeton Cognito par le réseau mobile.
- (b) Hors ligne : un administrateur déjà appairé demande au hub un code aléatoire à usage unique valable 5 minutes, affiché en QR code avec l'adresse locale du hub ; le nouveau téléphone l'échange contre un jeton.
- (c) Secours : code d'amorçage à usage unique généré par commande sur le hub (SSH local).
- Seul un administrateur crée un code d'appairage ou un pass invité.

### Pass invité (E07)

- Jeton signé par la même clé, type `invité`, portée (équipements ou groupes), début et fin, jamais renouvelé, jamais accepté comme jeton d'appareil et inversement, sans accès aux règles ni à l'IA.
- Le hub l'émet à la demande d'un administrateur (en local, ou à distance via cloud et IoT Core) et tient le registre des pass : il applique INV-10 même hors ligne. À l'expiration ou à la révocation, il réévalue la présence (OQ-11).
- Le cloud vérifie le pass avec la clé publique du hub publiée via IoT Core ; le hub lui transmet fins et révocations.
- Accès invité par le cloud (page web publique) en v1. PRD : « Pass invité » = détenu par le hub, copie au cloud.

### TLS local

- Autorité de certification privée NestorIA (validité 10 ans). Son certificat est embarqué dans l'application Android à la compilation par un plugin Expo, `network_security_config` limité au nom du hub (même mécanisme que `withNetworkSecurity.js` de domotique-mobile).
- Le hub signe lui-même son certificat de service (1 an) et le renouvelle automatiquement, sans rebuild de l'application.
- La clé de la CA reste sur le hub (même modèle de menace que la clé des jetons).
- Pas d'accès invité local hors ligne en v1 (alerte du navigateur).

### Révocation

- En local par un administrateur : effet immédiat, remontée au cloud à la reconnexion.
- À distance par un administrateur via le cloud : transmise par IoT Core dès que le hub est connecté, appliquée, conservée et acquittée.
- Utilisateur désactivé dans Cognito = tous ses appareils révoqués. Révocations conservées jusqu'à l'expiration des jetons concernés.
- Téléphone absent depuis plus de 90 jours : réappairage automatique par Cognito si internet, sinon par QR code ; le renouvellement ne se fait qu'en local (OQ-16).

### Heure (OQ-15, pas de RTC)

- Le hub conserve sur disque la dernière heure synchronisée (borne basse) et vérifie les expirations par rapport à la plus grande de l'horloge système et de cette borne.
- Horloge non synchronisée : jetons existants vérifiés avec la borne ; aucune émission, renouvellement, appairage ni création de pass ; entrées de journal marquées « heure non synchronisée ». Un pass reste actif tant que la borne n'a pas dépassé sa fin (choix volontaire pour INV-10).

### Clé du hub

- Fichier lisible par le seul service du hub. Aucune sauvegarde : en cas de perte ou de remplacement, nouvelle clé et nouveau `kid`, réappairage des téléphones (automatique en ligne, QR code sinon), pass réémis.
- Aucune rotation planifiée. Rotation sur incident (soupçon de fuite, carte SD perdue) : nouvelle clé, ancienne retirée, tous les téléphones se réappairent. Le `kid` dès la v1 permet une rotation douce plus tard.

### Journal (INV-6)

- Chaque commande avec auteur (sujet, rôle), origine (locale avec id d'appareil ou de pass, distante via cloud, IA, Signal, règle) et nature (humain, IA, règle).
- Événements de sécurité journalisés : appairage, renouvellement, révocation (qui, d'où), requête refusée (INV-3), rejeu détecté, rotation de clé, horloge non synchronisée.
- Le journal reste sur le hub ; ce qui remonte au cloud suit OQ-16.

### Articulation avec Cognito et AWS (ADR-0004)

- Cognito reste l'autorité des personnes (« Utilisateur ») et de l'accès distant ; hors de la maison l'application s'authentifie auprès de Cognito et ne présente jamais son jeton de hub. Le hub est l'autorité des appareils appairés, des sessions locales et des pass invités.
- Même identité : le sujet du jeton de hub est l'identifiant Cognito ; le journal montre la même personne en local et à distance.
- Commandes distantes : elles arrivent par la connexion sortante vers IoT Core (certificat client du hub, politique limitée à ses sujets) ; le cloud a vérifié l'identité Cognito et transmet l'auteur ; INV-3 côté hub repose sur la politique IoT (seuls l'API et l'agent IA publient sur le sujet des commandes).
- Cloud vers hub : utilisateurs (id, rôle, actif) et révocations. Hub vers cloud : clé publique courante, révocations locales, pass émis (id, périmètre, début, fin, état).
- Jamais envoyé à AWS : jeton de hub, numéro de téléphone, adresse MAC. Les identifiants techniques (sujet Cognito, id d'appareil) peuvent être synchronisés (OQ-16).

## Alternatives

| Critère | **A. Jetons Ed25519 émis par le hub** | B. Cognito seul | C. mTLS (un certificat par téléphone) | D. Jetons opaques + table locale | E. Confiance au réseau local |
|---|---|---|---|---|---|
| Fonctionne sans internet (INV-1) | Oui | Non au-delà de 24 h | Oui | Oui | Oui |
| Révocation hors ligne | Oui | Non | Oui, avec autorité à tenir | Oui, immédiate | Sans objet |
| Invité sans compte | Oui | Non | Impraticable sur navigateur | Oui | Oui |
| Vérifiable par le cloud | Oui (clé publique) | Oui | Difficile | Non (copie de la table) | Non |
| Effort | Moyen | Aucun | Élevé | Faible | Nul |

- **A (retenue)** : voir Décision.
- **B** : rien à construire, mais jetons ≤ 24 h, pas de révocation hors ligne, pas d'invité sans compte. Rejet : incompatible avec INV-1 (tentation d'accepter des jetons expirés).
- **C** : jeton lié à l'appareil, mais React Native/Expo gère mal les certificats clients, impraticable pour un invité sur navigateur, autorité et révocation à tenir.
- **D** : le plus simple, révocation immédiate, mais seul le hub vérifie ; le cloud ne peut pas vérifier un pass invité sans copier la table. Redeviendrait préférable pour les seuls téléphones si E07 renonçait à la vérification par le cloud.
- **E** : contraire à INV-3 et INV-6, écartée.

Pour le TLS local :

- Let's Encrypt (DNS-01) écarté : jamais opérationnel (ADR-002 de vzwingma/domotique suspendue, freeboxos.fr sans DNS-01, port 80 bloqué), domaine personnel payant, dépend d'internet pour se renouveler.
- Certificat auto-signé unique épinglé (ADR-003 de domotique) écarté : chaque changement impose un rebuild de l'application.
- Autorité privée retenue.

## Faiblesses connues et parades

1. La signature sert peu pour les seuls téléphones (le registre est nécessaire de toute façon) ; elle est justifiée par la vérification des pass par le cloud.
2. Jeton au porteur de 90 jours renouvelable : parades génération + rejeu, Keystore, usage local seulement, révocation ; liaison au téléphone reportée après la v1.
3. Révocation distante différée tant que le hub est hors ligne : révocation locale par un administrateur ; dernier recours : changer la clé Wi-Fi.
4. Clés (jetons et CA) sur carte SD sans composant de sécurité : le vol de la carte permet de forger des jetons ; parade : rotation sur incident.
5. Renouvellement uniquement en local (OQ-16) : un téléphone absent plus de 90 jours se réappaire.
6. Horloge non synchronisée : un jeton expiré pendant la coupure reste accepté jusqu'à la synchronisation (écart borné par la durée de la coupure) ; aucun pass créable après un redémarrage sans internet.
7. Pas d'accès invité local hors ligne en v1 (alerte du navigateur sur la CA privée ; Wi-Fi invité de la Freebox souvent isolé du réseau principal).
8. La CA privée est embarquée dans l'application : changer de CA impose un rebuild et un redéploiement de l'application.

## Conséquences

- Positives :
  - INV-3 tient en local sans limite de durée de coupure (INV-1).
  - Une seule identité dans le journal, en local et à distance.
  - INV-10 appliqué par le hub seul, y compris hors ligne.
  - Aucun port entrant (INV-2), aucun jeton vers AWS (OQ-16).
  - TLS local sans alerte, sans coût et sans renouvellement côté application.
- Négatives :
  - Deux clés à protéger sur un Raspberry Pi sans composant de sécurité.
  - Jeton au porteur.
  - Révocation distante effective à la reconnexion du hub.
  - Réappairage de tous les téléphones en cas de perte du hub ou de rotation sur incident.
  - Pas d'émission sans heure synchronisée.
  - Module d'identité de plus à construire et tester (effort moyen).
  - Pas d'accès invité local hors ligne en v1.
- Neutres : « Pass invité » passe au hub (copie au cloud) ; `docs/architecture/architecture.md` §7 précisé ; OQ-10 passe à « Fait ».

## Reste à décider

1. ~~Format du jeton~~ : **JWT `alg: EdDSA` en liste blanche stricte, validé par 👤 le 2026-12-19** (PASETO v4.public écarté).
2. E07 : durée maximale d'un pass ; page web invité servie par le cloud ; éventuel accès local invité plus tard.
3. Reporté après la v1 : liaison du jeton à une clé du téléphone ; heure de secours fournie par un téléphone administrateur.

## Mise en œuvre

Date d'effet : E05 (le module d'identité doit exister dès la première API locale exposée aux téléphones).

- **Hub (E05)** : clé et `kid`, émission/vérification/renouvellement, registre et rejeu, appairage (Cognito, QR code, secours), révocations locales et synchronisées, borne basse de l'heure, journal de sécurité, CA privée et renouvellement du certificat de service.
- **Cloud (E05)** : publication de la clé publique du hub, relais des révocations, révocation des appareils d'un utilisateur désactivé.
- **Application (E05, E06)** : stockage chiffré, renouvellement silencieux, écran d'appairage QR, liste et révocation des appareils, réappairage automatique, plugin Expo d'embarquement de la CA.
- **Pass invité (E07)** : émission par le hub, vérification par le cloud, INV-10.
- **Tests** : requête sans jeton (INV-3) ; jeton expiré, révoqué ou `kid` inconnu ; algorithme autre qu'EdDSA ou `none` ; pass présenté comme jeton d'appareil ; rejeu d'une génération ancienne ; renouvellement à J-30 ; horloge non synchronisée ; fin et révocation d'un pass avec la présence qui en découle (INV-10) ; renouvellement du certificat de service ; rotation sur incident ; entrées de journal.

## Références

- [ADR-0004](0004-hub-local-et-plan-de-controle-aws.md), [architecture §7](../architecture.md).
- PRD : INV-1, INV-2, INV-3, INV-6, INV-10, OQ-10, OQ-11, OQ-15, OQ-16 ; E05, E07.
- vzwingma/domotique ADR-002/003/004 ; vzwingma/domotique-mobile `plugins/withNetworkSecurity.js` (mécanisme d'ancre de confiance).
