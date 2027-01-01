---
type: epic
title: "La famille voit et pilote la maison depuis l'application NestorIA"
parent: initiative-nestor-ia
covers: [E06, CAP-5, CAP-7, CAP-8]
okrs: [OKR-3, OKR-4, OKR-5]
invariants: [INV-1, INV-2, INV-3, INV-6]
sources:
  - _bmad-output/initiative-nestor-ia/initiative-nestor-ia.md
  - _bmad-output/initiative-nestor-ia/prd-nestor-ia/prd-nestor-ia.md
  - docs/hub/api.md
  - docs/architecture/adr/0005-jetons-identite-emis-par-le-hub.md
companions:
  - ux-epic-application-v1/ux-epic-application-v1.md
  - ux-epic-application-v1/EXPERIENCE.md
  - ux-epic-application-v1/DESIGN.md
  - arch-epic-application-v1/arch-epic-application-v1.md
after: []
refined: true
risk: medium
---

# La famille voit et pilote la maison depuis l'application NestorIA

> **Conception validée** (VinZ & Caro, 23/12/2026). Aucun code écrit : le build attend leur demande.

## Description

Les deux administrateurs ouvrent l'application sur leur téléphone Android et voient le plan de la maison : lumières, volets, températures, ouvertures, alertes. Ils commandent d'un appui et l'écran montre l'état confirmé par le hub. L'application remplace celle de Domoticz, d'abord sur le Wi-Fi de la maison, puis de l'extérieur et sur le web.

## Outcome

Les deux administrateurs n'ouvrent plus Domoticz pour voir ou commander la maison (OKR-4, Bien : 0 réouverture en 2 semaines après la bascule).

## OKRs

| ID | Measure | Baseline | Passable | Good | Excellent | How Measured | Owning Stories |
| --- | --- | --- | --- | --- | --- | --- | --- |
| OKR-3 | Délai appui → action (p95), local / distant | 161 ms local avec Domoticz | < 500 ms / < 2 s | ≤ 160 ms / < 1 s | < 150 ms / < 500 ms | `delaiMs` du hub, et délai appui → état affiché relevé par l'application, 100 commandes à la recette | S1, S3 |
| OKR-4 | Réouvertures de Domoticz après la bascule | — | ≤ 2 en 2 semaines | 0 | Domoticz supprimé 1 mois après | Constat de la famille | S1, S6, S7, S8 |
| OKR-5 | Délai de signalement d'une panne d'équipement | Contrôle quotidien | 100 % sous 24 h | 100 % sous 1 h | Annoncée avant la panne | Pannes provoquées, heure de la notification | S2, S5 |

Contre-mesure : au plus 3 notifications non sollicitées par jour en moyenne.

## Invariants

- **INV-1 — Local d'abord :** Le hub shall exécuter chaque commande locale, chaque règle et chaque scénario sans accès à internet.
- **INV-2 — Aucun port entrant :** Le domicile shall n'exposer aucun port entrant sur internet.
- **INV-3 — Identité obligatoire :** IF une requête arrive au hub ou au cloud sans identité valide, THEN NestorIA shall refuser la requête.
- **INV-6 — Journal complet :** Le hub shall journaliser chaque commande avec son auteur, son origine et sa nature (humain ou IA).

## Requirements

Voir et piloter la maison :

- **E06-REQ-01 — Plan de la maison :** WHEN un administrateur ouvre l'application, l'application shall afficher le plan de l'appartement et, pour la pièce choisie, ses lumières, volets, ouvertures, température et humidité.
- **E06-REQ-02 — Nouvelle valeur visible :** WHILE l'application est à l'écran et le hub joignable, l'application shall afficher un changement d'état en 6 secondes au plus.
- **E06-REQ-03 — Commander une lumière :** WHEN un administrateur appuie sur une lumière, l'application shall envoyer la commande au hub et afficher l'état confirmé.
- **E06-REQ-04 — Régler l'intensité :** WHEN un administrateur règle une lumière à intensité variable, l'application shall envoyer un niveau de 0 à 100 %.
- **E06-REQ-05 — Piloter un volet :** WHEN un administrateur ouvre, ferme ou place un volet, l'application shall afficher sa cible et sa dernière position reçue jusqu'à la fin du mouvement.
- **E06-REQ-06 — Piloter un groupe :** WHEN un administrateur commande un groupe du hub, l'application shall afficher le nombre d'équipements qui n'ont pas suivi.
- **E06-REQ-40 — Toute la maison d'un coup :** WHEN un administrateur choisit « Tout éteindre » ou « Fermer les volets » sur l'accueil, l'application shall commander le groupe du hub qui réunit ces équipements.
- **E06-REQ-07 — Commande non confirmée :** IF le hub ne confirme pas une commande, THEN l'application shall afficher la cause et ne pas afficher l'état demandé comme acquis.
- **E06-REQ-08 — Équipement indisponible :** WHILE un équipement est injoignable ou coupé au mur, l'application shall l'indiquer et bloquer sa commande individuelle.
- **E06-REQ-09 — Maison injoignable :** WHILE le hub est injoignable, l'application shall afficher le dernier état connu avec son heure et bloquer les commandes.
- **E06-REQ-117 — Mise à jour en cours :** WHILE l'état affiché est le dernier connu et que sa relecture dure plus de 0,3 s, l'application shall indiquer sur chaque onglet que la mise à jour est en cours, avec l'heure de cet état.
- **E06-REQ-10 — Phase et présence :** L'application shall afficher la phase de la journée dans son bandeau et la présence, présents ou absents, par le contour du plan.
- **E06-REQ-11 — Mode et Été :** WHEN un administrateur change le mode ou l'Été, l'application shall l'enregistrer par le hub et afficher la valeur confirmée.
- **E06-REQ-12 — Alertes lisibles :** L'application shall afficher les alertes ouvertes et résolues avec leur équipement et leur heure.
- **E06-REQ-43 — Filtrer les alertes :** WHEN un administrateur choisit un filtre, l'application shall afficher seulement les erreurs, les alertes ou les alertes terminées, avec leur nombre.
- **E06-REQ-44 — État de NestorIA :** L'application shall afficher en haut des réglages si le hub répond, sa version et la durée de sa dernière réponse.
- **E06-REQ-45 — Icône du profil :** WHEN l'application apprend la couleur du profil de la personne, l'application shall prendre l'icône et le portrait de NestorIA de cette couleur.
- **E06-REQ-13 — Connexion du téléphone :** WHEN un administrateur scanne le QR code d'accès affiché par le hub, l'application shall enregistrer l'accès de façon chiffrée.
- **E06-REQ-14 — Accès refusé :** IF le hub refuse l'accès du téléphone, THEN l'application shall effacer l'accès enregistré et demander un nouveau QR code.
- **E06-REQ-15 — Sans internet :** WHILE internet est coupé, l'application shall fonctionner sur le Wi-Fi de la maison.
- **E06-REQ-16 — Interface testée :** La CI shall vérifier chaque parcours de l'application avec Playwright contre la maison simulée.
- **E06-REQ-17 — Application installable :** Le projet shall produire un APK signé, avec sa version visible dans l'application.
- **E06-REQ-18 (OKR-3) — Délai ressenti :** L'application shall relever le délai entre l'appui et l'état confirmé affiché.
- **E06-REQ-35 — Couleurs de l'écran :** L'application shall colorer son bandeau selon la phase et son accent selon la couleur du profil de la personne dans le hub.

Supervision :

- **E06-REQ-19 — Synoptique maison :** L'application shall montrer l'état des équipements Zigbee et Tydom et du Player Freebox sur un même écran.
- **E06-REQ-20 — Synoptique technique :** L'application shall montrer l'état des composants de NestorIA, du NAS, de la Freebox et des services AWS supervisés.
- **E06-REQ-21 — Cartes Zigbee :** L'application shall afficher la carte par pièce et le maillage avec la qualité des liens.
- **E06-REQ-22 — Configuration en lecture seule :** L'application shall afficher les fichiers de configuration chargés par le hub sans permettre de les modifier.
- **E06-REQ-47 — Bilan en tête :** L'application shall afficher en tête de chaque synoptique le nombre de pannes et de points à surveiller.
- **E06-REQ-48 — Une seule cause :** WHILE une passerelle est injoignable, l'application shall signaler cette panne une fois et montrer ses équipements « Sans nouvelles ».
- **E06-REQ-49 — Relevé à la demande :** WHEN un administrateur demande un relevé du maillage, l'application shall le demander au hub et afficher son heure.
- **E06-REQ-50 — Écrans techniques :** WHILE l'accès local ou l'accès distant technique est actif, la version web sur tablette ou ordinateur shall proposer à l'administrateur Technique, Zigbee et Configuration.
- **E06-REQ-51 — Interrupteur :** WHERE l'accès distant aux écrans techniques est désactivé, le hub shall refuser à distance la carte Zigbee, le relevé du maillage et la configuration.
- **E06-REQ-52 — Rien de sensible par AWS :** WHEN la carte Zigbee ou la configuration est lue à distance, le hub shall ne renvoyer ni adresse matérielle ni identifiant de compte.
- **E06-REQ-128 — Un point par ouverture :** WHILE une même ouverture a une alerte « maison vide » et une alerte « restée ouverte », l'application shall les montrer et les compter comme un seul point, depuis l'heure de l'ouverture.

De l'extérieur et sur le web :

- **E06-REQ-23 — À la maison ou dehors :** WHEN le hub n'est pas joignable en local, l'application shall utiliser l'accès distant sans demander de choix.
- **E06-REQ-24 — Compte Google :** WHEN un administrateur se connecte pour l'accès distant, l'application shall utiliser son compte Google dans le navigateur du téléphone.
- **E06-REQ-25 — Version web :** WHEN un administrateur ouvre la version web, NestorIA shall lui donner les écrans de l'application par l'accès distant.
- **E06-REQ-41 — Tablette :** WHEN un administrateur installe la version web sur la tablette, la version web shall s'ouvrir en plein écran, comme une application.
- **E06-REQ-42 — Tablette, en local ou à distance :** WHILE la tablette est sur le Wi-Fi de la maison, la version web shall utiliser l'accès local, et sinon l'accès distant, sans demander de choix.
- **E06-REQ-46 — Accès visible :** L'application shall indiquer quand elle passe par l'accès distant et, IF la maison ne répond pas, THEN la cause connue.

Téléphones :

- **E06-REQ-26 — Appairage :** WHEN un téléphone scanne le QR code d'appairage, l'application shall l'appairer au hub en HTTPS, à la place de l'accès provisoire.
- **E06-REQ-36 — QR code à l'écran :** WHEN un administrateur choisit d'ajouter un téléphone sur le web ou sur la tablette, l'application shall afficher un QR code d'appairage et son temps restant.
- **E06-REQ-37 — Compte Google proposé :** WHEN un téléphone vient d'être appairé, l'application shall proposer d'y associer un compte Google pour l'accès distant, sans l'imposer.
- **E06-REQ-27 — Téléphones autorisés :** L'application shall lister les téléphones autorisés et permettre à un administrateur d'en révoquer un.

Notifications :

- **E06-REQ-28 — Notification d'alerte :** WHEN le hub ouvre une alerte à notifier, NestorIA shall prévenir les téléphones des administrateurs.
- **E06-REQ-29 — Notifications regroupées :** NestorIA shall envoyer une seule notification par alerte ouverte, hors rappels d'ouverture oubliée.
- **E06-REQ-30 — Alertes sans internet :** WHILE internet est coupé, l'application ouverte sur le Wi-Fi de la maison shall afficher les alertes en cours.
- **E06-REQ-67 — Appui sur une notification :** WHEN un administrateur appuie sur une notification, l'application shall ouvrir l'alerte concernée.
- **E06-REQ-68 — Choix par téléphone :** WHEN un administrateur active ou coupe les notifications d'un téléphone, NestorIA shall appliquer ce choix à ce seul téléphone.
- **E06-REQ-69 — Résumé quotidien :** WHILE des alertes à surveiller n'ont pas été signalées, NestorIA shall les réunir en une notification silencieuse par jour.
- **E06-REQ-70 — Fin d'alerte :** WHEN une alerte notifiée se termine, NestorIA shall remplacer sa notification par une notification silencieuse « Terminé ».
- **E06-REQ-71 — Rattrapage :** WHEN internet revient, NestorIA shall notifier les alertes encore ouvertes qui n'ont pas pu l'être.
- **E06-REQ-72 — Maison muette :** IF la maison ne donne plus signe de vie à AWS pendant 15 minutes, THEN AWS shall prévenir les administrateurs par courriel.
- **E06-REQ-73 — Envoi en panne :** IF les notifications ne partent plus depuis 1 heure alors qu'internet marche, THEN le hub shall ouvrir une alerte.
- **E06-REQ-74 — Essai :** WHEN un administrateur demande un essai, NestorIA shall envoyer une notification à ce téléphone.
- **E06-REQ-75 — Rappel d'ouverture :** WHEN le hub émet un rappel d'ouverture oubliée, NestorIA shall le notifier à la place de la notification précédente.

Scénarios :

- **E06-REQ-32 — Synoptique des scénarios :** L'application web shall montrer sur un même écran les phases du jour, les scénarios et les actions de chacun.
- **E06-REQ-38 — Suivre un scénario :** L'application shall afficher pour chaque scénario son état, son prochain déclenchement et le résultat du dernier.
- **E06-REQ-39 — Activer ou désactiver :** WHEN un administrateur active ou désactive un scénario, l'application shall l'enregistrer par le hub et afficher l'état confirmé.
- **E06-REQ-57 — Désactivation visible :** WHILE au moins un scénario est désactivé, l'écran des scénarios shall afficher leur nombre dans son bandeau.
- **E06-REQ-58 — Scénario non reconnu :** IF l'application ne reconnaît pas une partie d'un scénario, THEN l'application shall la signaler et permettre de le désactiver.
- **E06-REQ-59 — Phase inconnue :** WHILE la phase est inconnue, l'application shall lister les scénarios sans heure et dire que les horaires sont suspendus.

Chauffage et historique :

- **E06-REQ-31 — Chauffage :** WHEN un administrateur règle la consigne ou le hors gel, l'application shall afficher la valeur confirmée par le hub.
- **E06-REQ-33 — Laisser ouvert :** WHEN un administrateur choisit « Laisser ouvert » sur une ouverture oubliée, l'application shall faire taire ses rappels.
- **E06-REQ-77 — Un réglage, une commande :** WHEN un administrateur termine un réglage de la consigne, l'application shall envoyer une seule commande, avec la dernière valeur choisie.
- **E06-REQ-78 — Demande en attente :** WHILE le thermostat n'a pas confirmé une consigne, l'application shall afficher la valeur demandée et la valeur en place.
- **E06-REQ-79 — Demande sans suite :** IF le thermostat ne confirme pas une demande affichée, THEN l'application shall le dire et donner la consigne en place.
- **E06-REQ-80 — Limites du hub :** L'application shall régler la consigne entre les limites, au pas et au hors gel publiés par le hub.
- **E06-REQ-81 — Prochain réglage :** WHERE un scénario actif règle le chauffage, l'application shall afficher l'heure et la valeur du prochain réglage automatique.
- **E06-REQ-82 — Chauffage arrêté :** WHILE le thermostat est arrêté hors du hub, l'application shall avertir qu'une consigne peut rester sans effet.
- **E06-REQ-83 — Rappels arrêtés :** WHILE les rappels d'une ouverture sont arrêtés, l'application shall l'indiquer à la place du bouton.
- **E06-REQ-84 — Onglet Températures :** WHEN un administrateur ouvre l'onglet « Températures », l'application shall afficher le thermostat, puis la température et l'humidité de chaque pièce mesurée.
- **E06-REQ-85 — Températures sur le plan :** WHERE l'écran est large et en paysage, l'onglet « Températures » shall afficher les mesures sur le plan et le thermostat à droite.
- **E06-REQ-86 — Mesure ancienne :** IF un capteur est injoignable ou muet, THEN l'application shall estomper ses mesures et les marquer d'une icône, sur tous les écrans.
- **E06-REQ-34 — Graphes :** WHEN un administrateur choisit une mesure et une période, l'application shall afficher son historique et signaler les périodes sans donnée.
- **E06-REQ-101 — Ouvrir l'historique :** WHERE l'écran est large et en paysage, WHEN un administrateur ou un utilisateur appuie sur une pièce de l'onglet « Températures », l'application shall ouvrir ses graphes du jour.
- **E06-REQ-102 — Remonter le temps :** WHEN une personne choisit « précédent », l'application shall afficher la période d'avant, jusqu'à la première mesure conservée.
- **E06-REQ-103 — Lire une valeur :** WHEN une personne touche un graphe, l'application shall écrire l'heure et la valeur de ce point.
- **E06-REQ-104 — Résumé :** L'application shall écrire sous chaque graphe le minimum, la moyenne et le maximum de la période.
- **E06-REQ-105 — Comparer :** WHEN une personne active la comparaison, l'application shall ajouter les courbes des autres pièces, chacune de sa couleur.
- **E06-REQ-106 — Chauffage :** WHEN une personne choisit le chauffage, l'application shall afficher la consigne et la température mesurée sur le même graphe.
- **E06-REQ-107 — Raspberry Pi :** WHERE les écrans techniques sont proposés, l'application shall donner à l'administrateur les graphes de température, processeur, mémoire et disque du Raspberry Pi.
- **E06-REQ-108 — Historique injoignable :** IF l'historique ne peut pas être lu, THEN l'application shall le dire à la place du graphe et garder le reste de l'écran utilisable.
- **E06-REQ-109 — Allumé, ouvert :** WHEN une personne choisit une pièce et une période, l'application shall montrer quand ses lumières, volets et ouvertures ont été allumés ou ouverts, et combien de temps.
- **E06-REQ-110 — Toute la maison :** WHEN une personne choisit « Toute la maison », l'application shall montrer sur une page les lumières, volets et ouvertures d'un jour, pièce par pièce.
- **E06-REQ-118 — Depuis la maison :** WHERE l'historique est proposé, l'application shall l'ouvrir depuis une pièce de l'onglet « Maison » et, pour toute la maison, depuis ses groupes ; « Retour » shall revenir à l'écran précédent, quelle que soit l'entrée.
- **E06-REQ-119 — Plein écran :** WHEN une personne agrandit un graphe, l'application shall l'afficher seul en plein écran, et permettre de revenir.
- **E06-REQ-120 — Valeurs au curseur :** WHEN une personne pointe un graphe, l'application shall écrire les valeurs dans une infobulle près du curseur ; en comparaison, shall nommer chaque pièce avec sa couleur, sa valeur et sa moyenne.
- **E06-REQ-126 — Boutons de l'historique :** L'application shall donner une même largeur aux boutons d'une même rangée (sujets, périodes), colorer « Chauffage » et « Électricité » pour les distinguer des pièces, et placer sous les groupes les boutons d'historique de l'onglet « Maison ».
- **E06-REQ-127 — Place prise par l'historique :** WHEN un administrateur ouvre le composant « Historique », l'application shall montrer la place utilisée dans MongoDB et la place offerte, le dernier envoi et les mesures en attente.
- **E06-REQ-111 — Chaque volet sur la tuile :** WHERE une tuile représente un groupe de volets, l'application shall montrer l'icône d'état de chacun de ses volets.
- **E06-REQ-112 — Groupe mixte écrit :** WHILE les membres disponibles d'un groupe diffèrent (ouverture, position ou allumage), l'application shall écrire « Mixte » sur sa tuile.
- **E06-REQ-113 — Piloter un groupe comme une unité :** WHEN une personne fait un appui long sur un groupe, l'application shall ouvrir son panneau et envoyer la valeur choisie à tout le groupe.
- **E06-REQ-114 — Membres visibles :** WHILE le panneau d'un groupe est ouvert, l'application shall afficher au-dessus de la commande le nombre de membres pilotés et l'état de chacun.
- **E06-REQ-115 — Actions sur tout le groupe :** Le panneau d'un groupe shall proposer « Tout fermer », « Tout entrouvrir » et « Tout ouvrir » pour des volets, « Tout éteindre » et « Tout allumer » pour des lumières.
- **E06-REQ-116 — Pas de devinette :** WHEN une personne fait un appui simple sur un groupe mixte, l'application shall ouvrir son panneau sans rien commander.

Profils :

- **E06-REQ-87 — Rôle du profil :** WHEN une personne identifiée envoie une requête, le hub shall appliquer le rôle de son profil, à la maison comme à distance.
- **E06-REQ-88 — Personne sans profil :** IF le sujet d'une requête n'a pas de profil, THEN le hub shall lui appliquer le rôle invité.
- **E06-REQ-89 — Technique réservée :** IF une personne qui n'est pas administrateur demande la carte Zigbee, la configuration ou le journal, THEN le hub shall refuser la demande.
- **E06-REQ-90 — Droits de l'utilisateur :** WHEN un utilisateur commande un équipement, change le mode, l'Été ou un scénario, ou arrête les rappels d'une ouverture, le hub shall appliquer sa demande.
- **E06-REQ-91 — Commandes de l'invité :** WHEN un invité commande un équipement ou un groupe, le hub shall exécuter la commande.
- **E06-REQ-92 — Réglages fermés à l'invité :** IF un invité change le mode, l'Été, l'état d'un scénario ou les rappels d'une ouverture, THEN le hub shall refuser la demande.
- **E06-REQ-93 — Pas d'alerte pour l'invité :** Le hub shall n'envoyer à un invité ni alerte ni notification.
- **E06-REQ-94 — Écrans selon le profil :** L'application shall proposer seulement les écrans et les réglages permis par le rôle de la personne.

Journal :

- **E06-REQ-97 — Journal à côté des alertes :** WHERE l'écran est large et en paysage, WHEN un administrateur ouvre l'onglet « Alertes », l'application shall afficher les alertes à gauche et le journal du hub à droite.
- **E06-REQ-98 — Une ligne lisible :** L'application shall écrire pour chaque ligne du journal l'heure, ce qui a été demandé, le résultat et qui l'a demandé, avec les noms de la maison.
- **E06-REQ-99 — Journal sans adresse ni compte à distance :** WHEN le journal est lu par AWS, le hub shall en retirer les adresses, les identifiants d'appareil et les identifiants de compte.
- **E06-REQ-100 — Journal illisible :** IF le journal ne peut pas être lu, THEN l'application shall le dire dans le panneau de droite et garder les alertes à gauche.

Configuration :

- **E06-REQ-121 — Configuration en image :** WHEN un administrateur ouvre un élément de la configuration, l'application shall le dessiner dans la forme retenue pour cet élément (AD-101).
- **E06-REQ-122 — Fichier à portée :** WHEN un administrateur choisit « Fichier », l'application shall afficher le texte de l'élément, tel que reçu du hub.
- **E06-REQ-123 — Noms de la maison :** L'application shall écrire dans la vue visuelle les noms des pièces, équipements et groupes, jamais leurs identifiants.
- **E06-REQ-124 — Élément illisible :** IF un élément ne peut pas être dessiné, THEN l'application shall le dire et afficher son texte.
- **E06-REQ-125 — Réglage non reconnu :** IF un élément contient un réglage que l'application ne connaît pas, THEN l'application shall le signaler et renvoyer à « Fichier ».

## Story Coverage Matrix

| Story | Chunky Vertical Slice | Requirements Covered | Binding Invariants | OKRs Moved |
| --- | --- | --- | --- | --- |
| **S1** | Voir et piloter la maison depuis son téléphone, sur le Wi-Fi | E06-REQ-01 à 18, 35, 40, 43, 44, 45, 117 | INV-1, INV-3, INV-6 | OKR-3, OKR-4 |
| **S2** | Voir ce qui ne va pas : synoptiques, cartes Zigbee, configuration | E06-REQ-19 à 22, 47 à 52, 127, 128 | INV-3 | OKR-5 |
| **S3** | Piloter la maison de l'extérieur, sur téléphone et sur le web | E06-REQ-23 à 25, 41, 42, 46 | INV-2, INV-3, INV-6 | OKR-3 |
| **S4** | Appairer son téléphone et voir les téléphones autorisés | E06-REQ-26, 27 (liste), 36, 37 | INV-1, INV-3 | — |
| **S11** | Révoquer un téléphone perdu et fermer l'accès provisoire (après la story 5.5) | E06-REQ-27 (révocation) | INV-1, INV-3 | — |
| **S8** | Suivre les scénarios et les activer ou désactiver | E06-REQ-32, 38, 39, 57 à 59 | INV-3, INV-6 | OKR-4 |
| **S5** | Être prévenu d'une alerte sur son téléphone | E06-REQ-28 à 30, 67 à 75 | INV-1, INV-2, INV-3, INV-6 | OKR-5 |
| **S6** | Régler le chauffage et faire taire une ouverture oubliée | E06-REQ-31, 33, 77 à 86 | INV-1, INV-6 | OKR-4 |
| **S7** | Consulter l'historique des mesures en graphes | E06-REQ-34, 101 à 110 | INV-3 | OKR-4 |
| **S9** | Voir et faire selon son profil : administrateur, utilisateur, invité | E06-REQ-87 à 94 | INV-3, INV-6 | OKR-4 |
| **S10** | Lire le journal à côté des alertes | E06-REQ-97 à 100 | INV-3, INV-6 | OKR-5 |
| **S13** | Voir la configuration du hub en images | E06-REQ-121 à 125 | INV-3 | OKR-4 |

## Done when

- Internet coupé, les deux téléphones voient et commandent toute la maison sur le Wi-Fi (INV-1).
- Depuis le réseau mobile, les deux administrateurs voient et commandent la maison sur téléphone et sur le web.
- 100 commandes de lumière à la recette : état confirmé affiché avec un p95 < 500 ms en local (OKR-3, Passable au minimum).
- Une panne provoquée sur chaque type d'équipement arrive en notification sous 1 h (OKR-5, Bien).
- Un téléphone révoqué ne voit et ne commande plus rien (INV-3).
- Pendant 2 semaines, personne n'ouvre Domoticz pour consulter ou commander (OKR-4), constat fait avec E12.

## Boundaries

- Non-goal : modifier la configuration, les pièces ou les groupes depuis l'application ; les fichiers YAML restent la source de vérité.
- Non-goal : iPhone. Android et web seulement.
- Non-goal : publication sur le Play Store.
- Non-goal : écran d'ajout d'un équipement Zigbee, à étudier à la conception d'E04 ; owner: epic-bascule-zigbee2mqtt.
- Touch point : moteur de scénarios et « laisser ouvert » ; owner: epic-scenarios-mode-presence.
- Touch point : appairage, révocation, historique et accès distant côté hub et AWS ; owner: epic-acces-distant.
- Touch point : interface du pass invité ; owner: epic-pass-invite. Graphes Linky ; owner: epic-energie-linky.

## References

- parent — _bmad-output/initiative-nestor-ia/initiative-nestor-ia.md, sections Capabilities, Invariants
- prd — _bmad-output/initiative-nestor-ia/prd-nestor-ia/prd-nestor-ia.md, parcours UJ-3 à UJ-5, OQ-7, OQ-15
- ergonomie — ux-epic-application-v1/ux-epic-application-v1.md
- conception — arch-epic-application-v1/arch-epic-application-v1.md
- adr — docs/architecture/adr/0014-application-expo-react-native.md

## Notes

- Decision: 2026-12-22 (VinZ & Caro) — deux synoptiques, « maison » et « technique » (S2).
- Decision: 2026-12-23 (VinZ & Caro) — bandeau coloré selon la phase, reste en fond nuit, accent jaune ou bleu selon la personne connectée.
- Decision: 2026-12-23 (VinZ & Caro) — accueil : le plan de la maison, agencé comme le vrai appartement, avec « Tout éteindre » et « Fermer les volets » au-dessus ; un contour global montre présents ou absents, sans le texte « vous êtes là ». Première connexion et réglage d'un volet validés.
- Decision: 2026-12-23 (VinZ & Caro) — plan tourné de 180° et simplifié en deux rangées alignées : Salon, Chambre Bébé, Chambre Nous ; puis Cuisine, Entrée, Salle de bain. Position des pièces dans la configuration du hub. Pas de fil des phases sur l'accueil. Confirmation avant « Fermer les volets », aucune avant « Tout éteindre ».
- Decision: 2026-12-23 (VinZ & Caro) — réglage des lumières validé pour la v1 : allumer, éteindre, intensité. Le thermostat reprend le cadran de l'application actuelle.
- Parked: 2026-12-23 (VinZ & Caro) — modifier aussi la chaleur du blanc (Lumière Salon, Cuisine, Chambre Nous) ou la couleur (Lumière TV G.), selon la lumière. Au backlog de l'initiative ; suppose d'abord de nouvelles capacités dans le hub.
- Assumption: consigne de 10 à 30 °C et hors gel à 10 °C, valeurs retenues par la story 2.2 : le vrai thermostat ne descend pas plus bas.
- Decision: 2026-12-25 (VinZ & Caro) — conception de S6 validée (E06 AD-51 à AD-57, E06-REQ-77 à 86), avec un onglet « Températures » : thermostat et mesures de chaque pièce. Elle demande un ajout au hub, les limites du thermostat, et le contrat des rappels de la story 3 d'E03.
- Decision: 2026-12-23 (VinZ & Caro) — appairage ergonomique : l'interface web ou tablette affiche le QR code et propose d'associer un compte Google pour l'accès distant. Écrans en S4 ; code et rattachement côté hub et AWS en story 5.4.
- Decision: 2026-12-23 (VinZ & Caro) — sur la tablette (Android 12), pas d'APK : la version web installée en mode « application », comme leur application de budget. Elle arrive avec S3. Les deux téléphones sont sous Android 17.
- Decision: 2026-12-23 (VinZ & Caro) — la tablette peut avoir besoin d'internet, mais dispose des mêmes accès local et distant que les téléphones.
- Question: un navigateur limite l'appel d'une page HTTPS vers le hub en HTTP. À essayer à la conception de S3 : autorisation « réseau local » du navigateur, ou accès local de la tablette livré avec le HTTPS du hub (story 5.4).
- Decision: 2026-12-23 (VinZ & Caro) — la couleur de chacun n'est pas un choix de l'application : elle est affectée dans la configuration du hub, associée à un profil.
- Question: la tablette est partagée. À qui appartient son accès, et quel auteur montre le journal ? À trancher avec la story 5.4.
- Decision: 2026-12-23 (VinZ & Caro) — un synoptique clair, dans l'interface web, des scénarios, des phases et des actions, pour suivre un scénario et l'activer ou le désactiver. Story à part (S8), placée avant S5 : elle n'attend que l'éclairage (story 3.2) et le web (S3), pas les volets ni le chauffage.
- Assumption: aucun lancement manuel d'un scénario ; la conception d'E03 (PR 86) n'en prévoit pas la route.
- Assumption: découpage en huit stories proposé par Sofia, validé par VinZ & Caro le 23/12/2026. S1 n'attend que des stories déjà construites. S2 vient ensuite car elle ne dépend de rien d'autre ; les autres suivent l'ordre où E02, E03 et E05 livrent.
- Assumption: S2 à S8 restent des entrées courtes. Chacune reçoit sa fiche et sa conception avant d'être construite.
- Decision: 2026-12-23 (VinZ & Caro) — S1 commence avec un QR code provisoire, sans attendre l'appairage (story 5.4). S4 le remplace : écart temporaire avec l'ADR-0005.
- Parked: rôle `enfant`, reporté d'E01 : aucun écran dédié tant que l'enfant n'utilise pas l'application.
- Decision: 2026-12-25 (VinZ & Caro) — trois profils : l'administrateur voit tout, vues techniques comprises ; l'utilisateur garde les écrans actuels, sans technique, configuration ni logs ; l'invité voit la maison et commande les équipements, sans alertes, avec les scénarios et les modes en lecture seule. Conception validée le même jour : S9, E06 AD-61 à AD-66, ADR-0021.
- Assumption: dans les exigences de cet epic écrites avant S9, « administrateur » désigne l'administrateur et l'utilisateur, sauf pour les vues techniques et la configuration (E06-REQ-20 à 22, 49, 50).
- Decision: 2026-12-24 (VinZ & Caro) — S3 passe avant S2, car la famille est hors de la maison. Conception validée (E06 AD-15 à AD-20) ; E06-REQ-46 ajoutée.
- Decision: 2026-12-25 (VinZ & Caro) — conception de S5 validée (E06 AD-41 à AD-50) ; E06-REQ-67 à 75 ajoutées. E06-REQ-30 réécrite : sans internet, un courriel d'AWS et un rattrapage remplacent la notification sur le Wi-Fi (AD-48).
- Decision: 2026-12-25 (VinZ & Caro) — pour l'instant, sur téléphone, l'onglet « État » ne montre que la vue Maison ; Technique, Zigbee et Configuration seulement sur le web et la tablette, en Wi-Fi. Conception de S2 ajustée (E06 AD-21 à AD-28, E06-REQ-47 à 50) ; ces trois écrans attendent l'étape C de S3.
- Decision: 2026-12-25 (VinZ & Caro) — les vues techniques sont réservées à la tablette et à l'ordinateur, et visibles aussi à distance pour l'instant, avec un interrupteur et sans code mort. Proposé, à valider : E06 AD-26, AD-29, AD-30 et E06-REQ-51, 52.
- Decision: 2026-12-31 (VinZ & Caro) — la configuration du hub se lit en images (S13) : les neuf écrans sont validés sur maquettes, avec les équipements en tableau par pièce et les scénarios en grille de la journée. « Fichier » garde le YAML à côté ; lecture seule. Conception validée le même jour : E06 AD-99 à AD-102.
- Decision: 2026-12-25 (VinZ & Caro) — historique lu sur le web et la tablette seulement, pas sur le téléphone, rien pour l'invité ; toutes les mesures gardées, dans MongoDB Atlas (story 5.6) ; pas de reprise de Domoticz.
- Decision: 2026-12-25 (VinZ & Caro, sur carte) — conception de S7 validée (E06 AD-81 à AD-89, E06-REQ-101 à 110), avec toutes les mesures : lumières, volets et ouvertures s'ajoutent au climat, au chauffage et au Raspberry Pi. Build non demandé.
- Decision: 2027-01-01 (VinZ & Caro, sur carte) — « Regrouper à l'écran » : une ouverture maison vide qui reste ouverte ne fait qu'une ligne et un point dans l'application ; le hub et les deux notifications ne changent pas (E06 AD-105, E06-REQ-128).
