---
type: epic
title: "Le hub pilote en local des équipements simulés et la Freebox"
parent: initiative-nestor-ia
covers: [E01, CAP-1, CAP-2, CAP-3, CAP-5, CAP-11]
okrs: [OKR-1, OKR-3, OKR-5]
invariants: [INV-1, INV-2, INV-3, INV-6, INV-7, INV-11]
sources:
  - _bmad-output/initiative-nestor-ia/initiative-nestor-ia.md
  - _bmad-output/initiative-nestor-ia/prd-nestor-ia/prd-nestor-ia.md
  - docs/architecture/architecture.md
  - docs/architecture/adr/0001-langage-go.md
  - docs/architecture/adr/0002-zigbee2mqtt-bascule-unique.md
  - docs/architecture/adr/0004-hub-local-et-plan-de-controle-aws.md
companions: [arch-epic-socle-du-hub/arch-epic-socle-du-hub.md]
after: []
refined: true
risk: high
---

# Le hub pilote en local des équipements simulés et la Freebox

## Description

Premier epic de NestorIA (E01) : le hub Go tourne sur le Raspberry Pi 3, porte le modèle d'équipement unifié, les pièces et les groupes natifs, pilote des équipements Zigbee simulés par MQTT et, en transition jusqu'à la bascule E04, les vrais équipements Zigbee par l'API REST de deCONZ ([ADR-0006](../../../../docs/architecture/adr/0006-deconz-transitoire.md)), lit la Freebox (présence, connexion internet, TV) et supervise ses équipements et le Pi. Tous les autres epics en dépendent ; il lève aussi le risque mémoire du Pi 3 (1 Go) avant la bascule Zigbee ([PRD, Carte des epics](../../prd-nestor-ia/prd-nestor-ia.md#carte-des-epics), [ADR-0002, étape 3](../../../../docs/architecture/adr/0002-zigbee2mqtt-bascule-unique.md)).

## Outcome

Les administrateurs pilotent en local, sans internet, les équipements Zigbee (simulés et réels via deCONZ) et leurs groupes en au plus 160 ms, jamais plus lentement que Domoticz (OKR-3, Bien), voient la présence déduite de la Freebox et sont alertés d'une panne sous 1 h (OKR-5, Bien).

## OKRs

| ID | Measure | Baseline | Passable | Good | Excellent | How Measured | Owning Stories |
| --- | --- | --- | --- | --- | --- | --- | --- |
| OKR-1 | Part des équipements, groupes et règles Domoticz reproduits et testés | 0 % | 100 % | Passable + 0 régression | Bien + simplification IA | Inventaire coché ; E01 couvre les familles Groupes, Capteurs, Freebox, Zigbee (supervision) | S1, S2, S3, S4 |
| OKR-3 | Délai appui → action en local (p95) | Domoticz : médiane 110 ms, p95 161 ms (19/12/2026) | < 500 ms | ≤ 160 ms | < 150 ms | Horodatage commande → accusé, relevé par le hub | S1 |
| OKR-5 | Délai de signalement d'un équipement muet, injoignable, à pile ou lien faible | Contrôle quotidien (Zigbee_health, 13h50) | Sous 24 h | Sous 1 h | Pile avant 20 % | Pannes provoquées sur le simulateur et sur deCONZ, journal des alertes | S3, S4 |

## Invariants

- **INV-1 — Local d'abord :** Le hub shall exécuter chaque commande locale, chaque règle et chaque scénario sans accès à internet.
- **INV-2 — Aucun port entrant :** Le domicile shall n'exposer aucun port entrant sur internet.
- **INV-3 — Identité obligatoire :** IF une requête arrive au hub sans identité valide, THEN le hub shall refuser la requête.
- **INV-6 — Journal complet :** Le hub shall journaliser chaque commande avec son auteur, son origine et sa nature (humain ou IA).
- **INV-7 — Déploiement industrialisé :** Le hub shall exécuter uniquement des versions construites, testées et signées par la CI.
- **INV-11 — Règles critiques déterministes :** Le hub shall exécuter les règles et scénarios sans dépendre d'une décision de l'agent IA.

## Requirements

Modèle d'équipement et commande locale :

- **E01-REQ-01 — Configuration déclarée :** Le hub shall charger les pièces, les équipements et les groupes depuis des fichiers de configuration versionnés.
- **E01-REQ-02 — Configuration invalide :** IF un fichier de configuration est invalide, THEN le hub shall refuser de démarrer et nommer l'erreur.
- **E01-REQ-03 — Modèle unifié :** Le hub shall décrire chaque équipement par un identifiant, un nom, une pièce, un type, des capacités et un état de disponibilité.
- **E01-REQ-04 — Capacités communes :** Le hub shall exposer les capacités marche/arrêt, niveau, position, consigne, température, humidité et ouverture indépendamment du protocole.
- **E01-REQ-05 — Commande locale :** WHEN un client identifié commande une capacité, le hub shall appliquer la commande et renvoyer l'état confirmé par l'équipement.
- **E01-REQ-06 — Commande impossible :** IF une commande vise une capacité absente ou un équipement injoignable, THEN le hub shall refuser la commande avec son motif.
- **E01-REQ-07 — Requête sans identité :** IF une requête locale arrive sans jeton valide, THEN le hub shall refuser la requête.
- **E01-REQ-08 — Journal des commandes :** WHEN le hub traite une commande, le hub shall journaliser l'heure, l'auteur, l'origine, la nature et le résultat.
- **E01-REQ-09 (OKR-3) — Latence locale :** WHEN l'équipement accuse une commande, le hub shall enregistrer le délai entre la réception de la commande et l'accusé.
- **E01-REQ-10 — Équipements simulés :** Le simulateur shall reproduire, sur le broker MQTT local, les messages Zigbee2MQTT d'une lumière, d'une prise, d'un capteur température/humidité et d'un capteur d'ouverture.
- **E01-REQ-44 — Contrat OpenAPI :** Le hub shall publier, avec chaque version, un document OpenAPI qui décrit toute son API locale.
- **E01-REQ-45 — Contrat respecté :** IF une réponse de l'API locale s'écarte de son document OpenAPI, THEN la CI shall refuser la version.
- **E01-REQ-46 — Requêtes Bruno :** Le dépôt shall contenir une requête Bruno (`.bru`) exécutable pour chaque route de l'API locale.
- **E01-REQ-47 — Tests d'intégration d'API :** WHEN la CI construit le hub, la CI shall exécuter les tests d'intégration de chaque route contre un hub démarré avec le simulateur.
- **E01-REQ-48 — Parcours Playwright :** WHEN la CI construit le hub, la CI shall exécuter les parcours Playwright de bout en bout contre l'API locale.
- **E01-REQ-11 — Sans internet :** WHILE l'accès à internet est coupé, le hub shall exécuter les commandes locales.

Groupes natifs :

- **E01-REQ-12 — Commande de groupe :** WHEN un client commande un groupe, le hub shall appliquer la commande à chaque membre, groupes imbriqués compris.
- **E01-REQ-13 — Groupe circulaire :** IF un groupe se contient lui-même, directement ou par imbrication, THEN le hub shall refuser la configuration.
- **E01-REQ-14 — État du groupe :** WHEN l'état d'un membre change, le hub shall recalculer l'état du groupe sans commander les autres membres.
- **E01-REQ-15 — Membre en échec :** IF un membre d'un groupe ne répond pas, THEN le hub shall commander les autres membres et signaler le membre en échec.

Freebox et présence :

- **E01-REQ-16 — Autorisation Freebox :** WHEN un administrateur valide l'autorisation sur la Freebox, le hub shall conserver le jeton d'application dans un fichier chiffré.
- **E01-REQ-17 — Départ :** WHEN la Freebox ne voit plus aucun téléphone déclaré connecté au Wi-Fi, le hub shall passer la présence à Absents sous 30 s.
- **E01-REQ-18 — Retour :** WHEN un téléphone déclaré réapparaît sur le réseau, le hub shall passer la présence à Présents.
- **E01-REQ-19 — Connexion internet :** IF la Freebox signale une perte de la connexion internet, THEN le hub shall ouvrir une alerte.
- **E01-REQ-20 — Player joignable :** Le hub shall publier l'état joignable ou injoignable du Player Freebox d'après la Freebox, injoignable après 15 min d'absence continue.
- **E01-REQ-21 — Freebox muette :** IF l'API de la Freebox ne répond plus, THEN le hub shall conserver la dernière présence connue.
- **E01-REQ-22 — Alerte Freebox muette :** IF l'API de la Freebox ne répond plus, THEN le hub shall ouvrir une alerte.
- **E01-REQ-23 — Redémarrage :** WHEN le hub redémarre, le hub shall restaurer la présence et les états connus sans envoyer de commande aux équipements.
- **E01-REQ-49 — Mesures techniques :** Le hub shall décrire chaque mesure technique (Raspberry Pi, Freebox, Player Freebox, box Tydom, NAS) par un état normale, dégradée ou injoignable, distinct des équipements.
- **E01-REQ-50 — Statuts :** Le hub shall publier ses statuts calculés, dont la présence et le nombre d'équipements connectés, distincts des équipements.
- **E01-REQ-54 — Horloge non synchronisée :** IF l'horloge du Raspberry Pi n'est pas synchronisée au démarrage, THEN le hub shall ouvrir une alerte.
- **E01-REQ-24 — Fin d'alerte :** WHEN la condition d'une alerte disparaît, le hub shall passer l'alerte à résolue.

Supervision et Raspberry Pi :

- **E01-REQ-25 (OKR-5) — Équipement muet :** IF un équipement n'émet aucun message pendant sa durée de silence, THEN le hub shall le marquer muet et ouvrir une alerte.
- **E01-REQ-26 (OKR-5) — Équipement injoignable :** IF la passerelle Zigbee signale un équipement hors ligne, THEN le hub shall le marquer injoignable et ouvrir une alerte.
- **E01-REQ-27 (OKR-5) — Pile faible :** IF la pile d'un équipement passe sous le seuil, THEN le hub shall marquer l'équipement à pile faible et ouvrir une alerte. Elle est résolue à 25 % ou plus.
- **E01-REQ-28 (OKR-5) — Lien faible :** IF le meilleur lien d'un équipement dans le maillage passe sous le seuil, THEN le hub shall marquer l'équipement à lien faible et ouvrir une alerte.
- **E01-REQ-53 — NAS joignable :** Le hub shall publier l'état joignable ou injoignable du NAS.
- **E01-REQ-56 — Alerte NAS :** IF le NAS ne répond plus depuis 5 min, THEN le hub shall ouvrir une alerte.
- **E01-REQ-55 — Sauvegarde :** Le hub shall copier chaque jour vers le NAS sa configuration et ses états persistants, secrets toujours chiffrés.
- **E01-REQ-77 — Sauvegarde en échec :** IF aucune sauvegarde n'a réussi depuis 48 h, THEN le hub shall ouvrir une alerte.
- **E01-REQ-78 — Seuils configurables :** Le hub shall lire les seuils de supervision et l'heure de sauvegarde dans `config/supervision.yaml`.
- **E01-REQ-29 — Santé du Pi :** Le hub shall relever la mémoire, le processeur, la température et le disque du Raspberry Pi.
- **E01-REQ-30 — Pi saturé :** IF une mesure du Raspberry Pi dépasse son seuil, THEN le hub shall ouvrir une alerte.
- **E01-REQ-31 — Mesure mémoire :** WHEN le hub, Mosquitto et le simulateur tournent 24 h sur le Raspberry Pi, le relevé shall donner le pic de mémoire de chaque service.

- **E01-REQ-37 — deCONZ muet :** IF l'API de deCONZ ne répond plus, THEN le hub shall ouvrir une alerte.
- **E01-REQ-40 — Carte du maillage :** WHEN deCONZ fournit la topologie du réseau, le hub shall publier les liens entre équipements avec leur qualité (LQI).
- **E01-REQ-41 — Carte par pièce :** Le hub shall publier, par pièce, chaque équipement Zigbee avec sa disponibilité, sa pile et son meilleur lien.
- **E01-REQ-42 — Topologie absente :** IF deCONZ ne fournit pas la topologie, THEN le hub shall publier la carte par pièce seule.
- **E01-REQ-43 — Lumière murale :** WHILE une lumière déclarée murale est hors réseau, le hub shall l'afficher coupée au mur sans ouvrir d'alerte.

Équipements Zigbee réels par deCONZ (transitoire jusqu'à E04) :

- **E01-REQ-35 — Commande par deCONZ :** WHEN un client commande un équipement Zigbee réel, le hub shall transmettre la commande par l'API REST de deCONZ.
- **E01-REQ-36 — Événements deCONZ :** WHEN deCONZ publie un changement d'état sur son flux d'événements, le hub shall mettre à jour l'état de l'équipement.
- **E01-REQ-38 — deCONZ inchangé :** Le hub shall utiliser deCONZ sans modifier sa configuration, ses appairages ni ses groupes.
- **E01-REQ-51 — Mesure de pièce :** WHEN deCONZ publie la température et l'humidité d'un même capteur, le hub shall les regrouper en une mesure de pièce.
- **E01-REQ-52 — Pression ignorée :** Le hub shall ignorer la pression publiée par les capteurs.
- **E01-REQ-39 — Inventaire Zigbee :** Le hub shall associer chaque identifiant unique deCONZ à un équipement, une pièce et un libellé déclarés.

Fiabilité du pilotage local (revue de la story 1) :

- **E01-REQ-57 — Arrêt propre :** WHEN le hub reçoit un signal d'arrêt, le hub shall terminer les commandes en cours et journaliser leur résultat avant de fermer.
- **E01-REQ-58 — Retour du broker :** WHEN la connexion au broker MQTT revient, le hub shall reprendre la disponibilité de chaque équipement à son prochain message.
- **E01-REQ-59 — Broker absent :** IF le broker MQTT est déconnecté, THEN le hub shall refuser la commande avec le motif « injoignable » sans la publier.
- **E01-REQ-60 — Abonnement non confirmé :** IF le broker ne confirme pas l'abonnement dans le délai, THEN le hub shall consigner une erreur.
- **E01-REQ-61 — Accusé daté :** Le hub shall n'accepter comme accusé qu'un état reçu après la publication de la commande.
- **E01-REQ-62 — Horloge en retard :** WHILE l'horloge du Raspberry Pi retarde de moins de 5 minutes sur l'émission du jeton, le hub shall accepter ce jeton.
- **E01-REQ-63 — Journal borné :** Le hub shall tronquer à 200 caractères le chemin, l'action et le motif qu'il journalise.
- **E01-REQ-64 — Journal tronqué :** WHEN le hub ouvre un journal dont la dernière ligne est incomplète, le hub shall ignorer cette ligne et écrire sur une ligne neuve.
- **E01-REQ-65 — Journal avant commande :** IF le hub ne peut pas écrire au journal, THEN le hub shall refuser la commande sans l'exécuter.
- **E01-REQ-66 — Clé de jetons atomique :** IF l'écriture de la clé de jetons échoue, THEN le hub shall supprimer le fichier partiel et refuser de démarrer.
- **E01-REQ-67 — Délai d'accusé invalide :** IF le délai d'accusé n'est pas une durée positive inférieure à 15 s, THEN le hub shall refuser de démarrer.
- **E01-REQ-68 — Validité négative :** IF la validité demandée pour un jeton est négative, THEN le hub shall refuser de l'émettre.
- **E01-REQ-69 — Méthode non prévue :** IF une requête authentifiée vise une route existante avec une méthode non prévue, THEN le hub shall répondre 405 avec l'en-tête Allow.
- **E01-REQ-70 — Corps trop grand :** IF le corps d'une commande dépasse sa taille maximale, THEN le hub shall répondre 413.
- **E01-REQ-71 — Corps avec reste :** IF le corps d'une commande contient des données après l'objet JSON, THEN le hub shall refuser la commande.
- **E01-REQ-72 — Équipements invalides :** IF la configuration ne déclare aucun équipement ou deux équipements de même nom, THEN le hub shall refuser de démarrer.
- **E01-REQ-73 — Contrat unique :** Le dépôt shall contenir un seul document OpenAPI de l'API locale.
- **E01-REQ-74 — Actions épinglées :** Le dépôt shall n'utiliser dans ses workflows que des actions épinglées par empreinte.
- **E01-REQ-75 — Arrêt répété du simulateur :** WHEN le simulateur reçoit un second ordre d'arrêt, le simulateur shall l'ignorer sans panique.
- **E01-REQ-76 — Aide :** WHEN un administrateur demande l'aide d'une sous-commande, le hub shall l'afficher et terminer avec le code 0.

Logs du hub :

- **E01-REQ-79 — Ligne lisible :** Le hub shall écrire chaque log sur une seule ligne : date et heure de Paris à la milliseconde, niveau, rubrique, phrase en français.
- **E01-REQ-80 — Niveau visible :** Le hub shall écrire le niveau (`INFO`, `WARN` ou `ERROR`) sur chaque ligne de log.
- **E01-REQ-81 — Noms :** WHEN une ligne de log cite un équipement, un groupe, une mesure ou un scénario, le hub shall donner son nom déclaré, pas son identifiant.
- **E01-REQ-82 — Alertes dans les logs :** WHEN une alerte s'ouvre ou se résout, le hub shall écrire une ligne de log : `WARN` à l'ouverture, `INFO` à la résolution.
- **E01-REQ-83 — Commandes dans les logs :** WHEN le hub journalise une commande ou un scénario, le hub shall écrire une ligne de log : cible, valeur, canal et résultat.
- **E01-REQ-84 — Texte étranger sûr :** IF un texte reçu d'un équipement ou d'un client contient un saut de ligne ou un caractère de contrôle, THEN le hub shall l'échapper dans les logs.

deCONZ dans la pile du Raspberry Pi :

- **E01-REQ-85 — deCONZ dans la pile :** La pile NestorIA du Raspberry Pi shall contenir le hub et deCONZ.
- **E01-REQ-86 — Appairages conservés :** WHEN deCONZ change de pile, le déploiement shall conserver ses équipements appairés et ses clés d'accès.
- **E01-REQ-87 — Hub indépendant :** IF deCONZ ne démarre pas, THEN le hub shall continuer à piloter les volets et le chauffage.
- **E01-REQ-88 — Version voulue :** La pile shall fixer la version de deCONZ par son empreinte, changée seulement après une relecture humaine.
- **E01-REQ-89 — Domoticz servi :** WHILE Domoticz fonctionne, deCONZ shall rester joignable sur le réseau de la maison aux mêmes adresses.
- **E01-REQ-90 — Appairages sauvegardés :** WHEN le hub fait sa sauvegarde quotidienne, le hub shall y joindre la base des équipements appairés de deCONZ.
- **E01-REQ-91 — Base illisible :** IF la base de deCONZ est illisible, THEN le hub shall sauvegarder le reste et ouvrir l'alerte `sauvegarde_en_echec`.
- **E01-REQ-92 — Version stable :** L'image deCONZ shall contenir une version stable publiée de deCONZ, avec `GET /topology` pour seul ajout au code.
- **E01-REQ-93 — Nouvelle version proposée :** WHEN une nouvelle version stable de deCONZ paraît, la CI shall ouvrir une PR de montée de version en une semaine au plus.
- **E01-REQ-94 — Essai avant fusion :** La CI shall refuser une PR dont l'image ne se construit pas, ne démarre pas ou ne répond pas à `GET /topology`.
- **E01-REQ-95 — Correctifs du système :** WHEN Debian corrige un paquet de l'image, la CI shall proposer une image à jour en une semaine au plus.
- **E01-REQ-96 — Image signée :** La CI shall signer l'image deCONZ avant de proposer son empreinte à la pile.
- **E01-REQ-97 — Installation décidée :** Le Raspberry Pi shall changer d'image deCONZ seulement après la fusion, par décision humaine, de la PR qui change l'empreinte.

Industrialisation :

- **E01-REQ-32 — Version signée :** WHEN une modification arrive sur main, la CI shall construire, tester et signer les images Docker ARM64 du hub.
- **E01-REQ-33 — Version non signée :** IF une image du hub n'a pas de signature valide de la CI, THEN la CI shall refuser d'écrire son empreinte dans la pile déployée sur le Raspberry Pi.
- **E01-REQ-34 (OKR-1) — Parité tracée :** WHEN le hub reproduit le comportement d'un script dzVents, la suite de tests shall contenir un test qui cite ce script.

## Story Coverage Matrix

| Story | Chunky Vertical Slice | Requirements Covered | Binding Invariants | OKRs Moved |
| --- | --- | --- | --- | --- |
| **S1** | Piloter en local un équipement simulé, du dépôt Go signé par la CI jusqu'au Raspberry Pi | E01-REQ-01 à 11, 32 à 34, 44 à 48 | INV-1, INV-3, INV-6, INV-7 | OKR-1, OKR-3 |
| **S5** | Piloter les vrais équipements Zigbee par deCONZ, à côté de Domoticz | E01-REQ-35, 36, 38, 39, 51, 52 | INV-1, INV-3, INV-6 | OKR-1, OKR-3 |
| **S6** | Fiabiliser le pilotage local : arrêt, broker, jetons, journal, API et dépôt (suite de la revue de S1) | E01-REQ-57 à 76 | INV-1, INV-3, INV-6, INV-7 | OKR-3 |
| **S7** | Fiabiliser la confirmation des commandes deCONZ (suite de la revue de S5) | E01-REQ-35, 36, 61 | INV-1, INV-3, INV-6 | OKR-3 |
| **S2** | Piloter des groupes natifs, groupes de groupes compris | E01-REQ-12 à 15 | INV-1, INV-6 | OKR-1 |
| **S3** | Déduire la présence et l'état de la connexion depuis la Freebox, avec alertes et redémarrage | E01-REQ-16 à 24, 49, 50, 54 | INV-1, INV-2, INV-11 | OKR-1, OKR-5 |
| **S4** | Superviser les équipements, la carte Zigbee et le Raspberry Pi, et mesurer sa mémoire sur 24 h | E01-REQ-25 à 31, 37, 40 à 43, 50, 53, 55, 56, 77, 78 | INV-1, INV-7 | OKR-5 |
| **S8** | Lire les logs du hub à l'œil : pannes d'abord, puis vie de la maison | E01-REQ-79 à 84 | INV-1, INV-6 | OKR-5 |
| **S10** | Intégrer deCONZ à la pile NestorIA du Raspberry Pi, sans réappairage | E01-REQ-85 à 91 | INV-1, INV-2, INV-9 | OKR-5 |
| **S11** | Construire l'image deCONZ dans NestorIA, signée et à jour | E01-REQ-92 à 97 | INV-7, INV-9 | OKR-5 |

## Done when

- Sur le Raspberry Pi, internet coupé, une lumière simulée, une vraie lumière via deCONZ et un groupe imbriqué répondent depuis l'API locale ; p95 ≤ 160 ms sur 100 commandes, sur la lumière simulée comme sur la vraie (OKR-3, INV-1).
- Une requête sans jeton est refusée et chaque commande apparaît au journal avec auteur, origine et nature (INV-3, INV-6).
- Le téléphone d'un administrateur quitte le Wi-Fi puis revient : la présence passe à Absents puis Présents ; un redémarrage du hub la conserve.
- La carte par pièce et la carte du maillage (LQI) sont publiées par le hub d'après deCONZ.
- Une panne provoquée par type (silence, hors ligne, pile, lien, Freebox muette, deCONZ muet, NAS muet) ouvre une alerte en moins de 1 h puis se résout (OKR-5).
- Le relevé mémoire sur 24 h (hub, Mosquitto, deCONZ) est publié avec une conclusion : le Pi 3 suffit, ou le repli vers un Raspberry plus récent est décidé.
- Seule une image signée par la CI est déployée sur le Pi (INV-7) ; la sauvegarde quotidienne vers le NAS se restaure sur un Pi vierge.

## Boundaries

- Non-goal : volets, thermostats et box Tydom (E02) ; scénarios, phases, mode du domicile et rejeu de la phase (E03).
- Non-goal : Zigbee2MQTT sur la vraie ConBee III et réappairage (E04) ; la clé ConBee reste à deCONZ dans cet epic.
- Non-goal : règles et scénarios sur les vrais équipements (E03) ; Domoticz reste le seul à automatiser pendant E01.
- Touch point : affichage des cartes Zigbee (par pièce, maillage) et de l'écran des mesures ; owner: epic-application-v1.
- Non-goal : accès distant, comptes Cognito, application (E05, E06) ; l'API locale sert aux tests et à la future application.
- Non-goal : retour arrière automatique (INV-8) et suivi de l'obsolescence (INV-9), portés par E12.
- Touch point : présence des invités — états prévus, logique dans E07 ; owner: epic-pass-invite.
- Touch point : notification des alertes vers l'application et Signal ; owner: epic-application-v1, epic-signal.

## References

- parent — _bmad-output/initiative-nestor-ia/initiative-nestor-ia.md, sections Capabilities, Invariants
- prd — _bmad-output/initiative-nestor-ia/prd-nestor-ia/prd-nestor-ia.md, sections Noms partagés et interfaces, Parcours (UJ-2, UJ-5, UJ-6), Carte des epics
- architecture — docs/architecture/architecture.md, sections 2 (familles Groupes, Capteurs, Freebox, Zigbee), 4, 7, 8
- adr — docs/architecture/adr/0002-zigbee2mqtt-bascule-unique.md, Plan de migration étape 3
- adr — docs/architecture/adr/0006-deconz-transitoire.md
- adr — docs/architecture/adr/0005-jetons-identite-emis-par-le-hub.md (format des jetons)
- prd — _bmad-output/initiative-nestor-ia/prd-nestor-ia/inventaire-parite.md (équipements, groupes, lumières murales)
- existant — https://github.com/vzwingma/domotique/blob/master/domoticz/scripts/dzVents/Zigbee_health.lua (seuils de supervision)
- existant — https://github.com/vzwingma/domotique/blob/master/domoticz/scripts/dzVents/Zigbee_map.lua (carte par pièce et carte technique)
- existant — https://github.com/vzwingma/deCONZ-rest-plugin (branche deploy, GET /topology)

## Notes

- Decision: 2026-12-19 — pas d'epic PRD séparé : usage familial, le PRD et l'architecture suffisent (Sofia).
- Decision: 2026-12-19 — le hub est installé sur le Raspberry Pi dès la story 1, pour tester tôt le binaire ARM64 et la mémoire (validé par VinZ & Caro).
- Decision: 2026-12-19 — les stories 2 et 3 peuvent avancer en parallèle après la story 1 ; la story 4 attend la story 3, qui crée les alertes (proposition Sofia, à valider).
- Assumption: les équipements simulés publient au format Zigbee2MQTT sur Mosquitto, pour que la bascule E04 ne change que la source des messages.
- Decision: 2026-12-19 (revue du PRD, OQ-10, ADR-0005) — le hub émet et vérifie lui-même ses jetons. En E01, l'API locale n'est pas exposée aux téléphones : jetons au format de l'ADR-0005 (JWT `alg: EdDSA`, `kid`, clé propre au hub) émis par commande sur le hub (voie de secours de l'ADR) ; appairage Cognito et QR code, renouvellement, révocation, pass et TLS local par autorité privée viennent en E05.
- Decision: 2026-12-19 (revue du PRD, OQ-11) — passage en Absents sous 30 s sur le statut de connexion de la Freebox ; Freebox injoignable : la présence ne change pas.
- Decision: 2026-12-19 (revue du PRD) — trois catégories : équipements, mesures techniques, statuts ; température et humidité regroupées en mesure de pièce ; pression des capteurs non reprise.
- Decision: 2026-12-19 (revue du PRD, OQ-9) — si la bascule Zigbee échoue, le hub revient à deCONZ par son API REST : l'adaptateur deCONZ de la story 5 est conservé après E04.
- Decision: 2026-12-19 (VinZ & Caro) — le NAS de sauvegarde est un élément important du domicile : alerte quand il ne répond plus (E01-REQ-56).
- Decision: 2026-12-19 (VinZ & Caro) — cible locale : p95 ≤ 160 ms, jamais plus lent que Domoticz.
- Decision: 2026-12-19 (VinZ) — latence actuelle de Domoticz mesurée (OQ-8, script scripts/mesure_latence_domoticz.py) : médiane 110 ms, p95 161 ms sur une lampe Zigbee ; la même mesure sera refaite sur le hub en story 5.
- Decision: 2026-12-19 (VinZ & Caro) — découpage validé.
- Decision: 2026-12-19 (VinZ & Caro) — TV injoignable : aucune alerte, seulement un statut dans la supervision.
- Decision: 2026-12-19 (VinZ & Caro) — mémoire : hub et Mosquitto mesurés pour de vrai à côté de deCONZ ; la mémoire de deCONZ sert d'approximation de Zigbee2MQTT.
- Decision: 2026-12-19 (VinZ & Caro) — pilotage transitoire des vrais équipements Zigbee par l'API REST de deCONZ (fork vzwingma/deCONZ-rest-plugin, GET /topology), jusqu'à la bascule E04 ; story 5 ajoutée, ADR-0006 accepté.
- Decision: 2026-12-19 — seuils de supervision repris de Zigbee_health.lua : pile < 20 % ; muet 24 h (capteurs périodiques : température, humidité, pression) ou 7 j (contacts, boutons) ; lumière hors réseau 24 h ; meilleur lien LQI < 100 ; lumières murales exclues.
- Decision: 2026-12-19 (VinZ & Caro) — l'API locale permet de tout piloter « à la main » et est documentée en OpenAPI (E01-REQ-44, 45).
- Decision: 2026-12-19 (VinZ & Caro, revue de la PR 4 ; REPLAN Sofia) — déploiement par images Docker Hub signées par cosign et pile Portainer dont la CI écrit les empreintes ; binaire signé par openssl, script d'installation et systemd abandonnés. E01-REQ-32 et 33 réécrits en gardant leurs identifiants : la signature est vérifiée par la CI avant l'écriture de l'empreinte, plus par le Pi lui-même.
- Decision: 2026-12-19 (VinZ & Caro) — chaque story qui ajoute ou change une route de l'API livre, pendant le développement, sa requête Bruno, ses tests d'intégration d'API et son parcours Playwright ; la story 1 met en place les trois (E01-REQ-46 à 48).
- Decision: 2026-12-20 (VinZ ; REPLAN Sofia, revue de la story 1) — correctifs de robustesse regroupés dans la story 6, construite avant la story 2 (E01-REQ-57 à 76) ; la story 1 reste `done` et inchangée.
- Decision: 2026-12-21 (VinZ & Caro ; REPLAN Sofia, revue de la story 5) — AD-3 et AD-13 validés pour l'état deCONZ incertain. Suite dans la story 7, après les stories 5 et 6, sans bloquer les autres stories. La story 5 reste `done`.
- Decision: 2026-12-22 (VinZ & Caro ; REPLAN Sofia, revue de la story 7) — pour rétablir la confiance, le flux doit aussi observer la ressource après la fin locale des `PUT` non confirmés. Le seuil d'accusé reste le début de l'envoi courant. Aucune autre story n'est touchée.
- Decision: 2026-12-20 (VinZ) — reportés à E05 : authentification de Mosquitto et simulateur hors pile de production, rotation du journal, rôle `enfant` sans effet en E01, jetons de 90 jours sans révocation, API locale en HTTP, images publiées identiques aux images testées, fusion automatique Dependabot, healthchecks.
- Open question: vivacité du hub — une sonde de santé doit respecter INV-3 (pas de route sans jeton) ; à trancher avec Winston en E05.
- Assumption: tolérance d'horloge des jetons de 5 minutes et troncature du journal à 200 caractères (E01-REQ-62, 63), à confirmer pendant la story 6.
- Decision: 2026-12-22 (VinZ & Caro ; REPLAN Sofia) — supervision (S4) : conception validée (AD-32 à AD-42) ; les scripts dzVents n'ayant aucun seuil pour le Pi, seuils fixés et placés dans `config/supervision.yaml` ; E01-REQ-77 et 78 ajoutées.
- Decision: 2026-12-21 (VinZ & Caro) — groupes (S2) : lumière murale coupée signalée sans échec ; « Lumières Bébé » ajouté ; les prises qui alimentent une lumière sont des `lumiere_switch` ; conception arch-epic AD-18 à AD-22 validée.
- Decision: 2026-12-21 (VinZ & Caro) — le Player Freebox remplace la TV comme mesure technique : la TV est éteinte la plupart du temps (E01-REQ-20, 49 ; AD-30). Le PRD parle encore de la TV.
- Decision: 2026-12-23 (VinZ & Caro) — logs du hub à rendre lisibles : format façon Logback, pannes et alertes d'abord, puis vie de la maison ; story 8 ajoutée (E01-REQ-79 à 84). Le niveau à chaud, la collecte sur le NAS et l'harmonisation des logs AWS restent à E12. Conception proposée (AD-44 à AD-48), à valider.
- Decision: 2027-01-02 (VinZ & Caro) — deCONZ rejoint la pile NestorIA du Pi ; story 10 ajoutée (E01-REQ-85 à 91), avec la sauvegarde des appairages sur le NAS. Conception validée le 02/01/2027 (AD-49 à AD-53, qui remplacent AD-8) : sauvegarde d'abord, bascule à leur retour.
- Decision: 2027-01-02 (VinZ & Caro) — suivre les versions stables de deCONZ en gardant le fork du plugin ; story 11 ajoutée (E01-REQ-92 à 97, AD-54 à AD-59). Le plugin est compilé et essayé dans le fork, l'image est construite et signée dans NestorIA.
