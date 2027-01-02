---
name: NestorIA
status: accepted
sources:
  - DESIGN.md
  - ../epic-application-v1.md
updated: 2026-12-23
---

# NestorIA — Expérience

## Foundation

Application Android en portrait, utilisée debout, d'une main, souvent le soir. Une version web reprend les mêmes écrans (story 3). L'identité visuelle est dans [DESIGN.md](DESIGN.md).

## Écran large en paysage (web et tablette)

Décision de VinZ & Caro, 24/12/2026. À partir de 900 px de large, en paysage : le bandeau reste en haut, le plan occupe les deux tiers à gauche, et un panneau à droite porte la pièce choisie (détails, commandes, groupes). Sans pièce choisie, le panneau invite à en toucher une et montre les groupes de la maison. Le panneau défile seul. La mire de connexion et le panneau de réglage restent étroits et centrés. Le téléphone ne change pas.

Retours du 25/12/2026, sur tous les écrans : le bandeau est le panneau de statut (phase, lumières, volets, présence) ; le statut d'une pièce (température, humidité, ouvertures) est regroupé ; « Groupes de la pièce » a la même taille que « Autres groupes de la maison » ; un volet en mouvement affiche seulement « Vers N % ». L'icône d'un volet a trois lattes, comme dans Domoticz Mobile : pleines quand il est fermé, vides quand il est ouvert, et elles descendent ou remontent une à une pendant le mouvement. Sur écran large seulement : « Tout éteindre » et « Fermer les volets » rejoignent les groupes de la maison dans le panneau, qui a le même haut et le même bas que le plan. Sur téléphone, ces deux boutons restent dans le bandeau.

Boutons (25/12/2026) : survolé ou appuyé, un bouton prend la couleur du profil et une tuile son contour ; un arrêt garde son rouge. La confirmation « Fermer tous les volets ? » partage sa largeur entre les deux choix. « Tout éteindre » et « Fermer les volets » sont grisés quand il n'y a rien à faire.

## Information Architecture

| Écran | Accès | Contenu, de haut en bas |
| --- | --- | --- |
| Maison | Onglet, ouverture | Bandeau de la phase : phase, résumé, « Tout éteindre », « Fermer les volets » ; plan de l'appartement avec son contour de présence ; pièce choisie, ses tuiles et ses groupes ; les autres groupes de la maison dans un cadre |
| Réglage d'une lumière | Appui long | Nom, état ; si la lumière a une intensité, une ampoule qui se remplit (tirée ou touchée à la hauteur voulue, grise quand la lumière est éteinte) et les raccourcis 10, 50 et 100 % ; Éteindre, Allumer |
| Réglage d'un volet | Appui long | Nom, position, volet dessiné à tirer, puis Fermer, Entrouvrir (10 %), Ouvrir à largeur égale |
| Températures (story 6) | Onglet, ou appui sur la tuile du thermostat | Cadran de l'application actuelle : arc et curseur à glisser, consigne au centre, boutons − et + d'un demi-degré ; mesure ; état de la demande ; « Hors gel, 10° » ; bornes de 10 à 30 °C (story 2.2) ; puis température et humidité de chaque pièce |
| Alertes | Onglet | Nombre d'alertes en cours, sans sous-titre ; trois filtres à cocher ensemble, « erreurs », « alertes », « terminées », le nombre en grand au-dessus du nom ; au départ erreurs et alertes ; les terminées, estompées. Pour l'administrateur sur écran large, le journal du hub à droite ([maquette](mockups/alertes-et-journal.png)) : une phrase par demande, son auteur, trois filtres « Commandes », « Scénarios », « Refus » (story 10) |
| Réglages | Onglet | Synthèse de NestorIA : en ligne ou hors ligne, version du hub, durée de la dernière réponse ; puis des catégories, chacune avec son titre et sa carte : « Maison » (mode, Été), « Ce téléphone », en dernier sur le téléphone (version de l’application, puis notifications, puis accès). Une nouvelle catégorie s'ajoute à la suite. Sur grand écran, les catégories se partagent toute la largeur : « Maison » et « Accès » à la même hauteur, « Invités » au moins aussi haute, qui grandit avec sa liste ; un invité retiré n'y reste que le temps de confirmer le geste ; filtres du journal et vues de l'État de même largeur ; pour un invité, Mode et Été sur deux lignes alignées, avec une icône et la valeur à droite |
| Relier ce téléphone | Premier lancement | Explication, Scanner le code, Coller le code à la main |

Sur le plan, une pièce montre son nom, sa température, ses lumières allumées et ses volets, en toutes lettres. Aucune n’est ouverte au départ ; touchée, elle montre sous le plan, dans un cadre, son nom, ses ouvertures, sa température et son humidité, puis ses tuiles de même taille : lumières et volets ; puis les groupes dont au moins un membre est dans la pièce. Les capteurs et les boutons n'ont pas de tuile. Le couloir, les WC et les rangements, absents de la configuration, ne sont pas dessinés.

## Onglet État (story 2, proposé le 24/12/2026, à valider)

Un onglet de plus, « État » ; sa place est fixée avec celle des autres onglets (E06 AD-57). Alertes dit ce qui s'est passé, dans l'ordre du temps ; État dit où se trouve le problème et ce qui marche encore. Aucune commande de la maison n'y est possible.

**Qui voit quoi** (VinZ & Caro, 25/12/2026) : le téléphone ne montre que la vue Maison, sans boutons de vue. Technique, Zigbee et Configuration n'apparaissent que sur la tablette et l'ordinateur (version web), à la maison comme à distance tant que l'interrupteur du hub est activé (E06 AD-29). Ces trois vues sont réservées à l'administrateur ; les profils sont conçus à part. Interrupteur coupé, à distance : la vue Maison seule, sans message. À distance, les adresses et identifiants de la configuration s'affichent « masqué ».

| Vue | Contenu, de haut en bas | Image |
| --- | --- | --- |
| Maison, à l'ouverture, partout | Bilan ; plan, chaque pièce avec son état ; « Ce qui ne va pas », ou les équipements de la pièce touchée ; télévision (Player Freebox) | [plan](mockups/etat-maison.png), [écran large](mockups/etat-maison-large.png), [pièce](mockups/etat-piece.png), [passerelle en panne](mockups/etat-passerelle.png) |
| Technique (web et tablette) | Bilan ; schéma des composants et de leurs liaisons ; « Ce qui ne va pas », ou le détail du composant touché ; « Configuration du hub » | [schéma](mockups/etat-technique.png), [avec Mosquitto](mockups/etat-technique-mosquitto.png) |
| Zigbee (web et tablette) | Nombre d'équipements qui répondent ; plan avec les équipements et leurs liens ; détail de la pièce touchée ; heure du relevé, « Refaire le relevé » | [carte](mockups/etat-zigbee-large.png) |
| Configuration du hub (web et tablette) | Un élément par ligne à gauche, avec un nom clair ; un appui le montre à droite ; aucune modification. [En images](#configuration-en-images-story-13) depuis la story 13, le texte à un appui | [texte](mockups/etat-configuration.png) |

| État d'un équipement ou d'un composant | Affichage | Compté |
| --- | --- | --- |
| Alerte ouverte de gravité `erreur` | Rouge sombre, message du hub et heure | Panne |
| Injoignable, sans alerte ouverte | Rouge sombre, « Injoignable, pas encore d'alerte » | Panne |
| Alerte ouverte de gravité `alerte` | Jaune, message du hub et heure | À surveiller |
| Passerelle injoignable | Gris pointillé, « Sans nouvelles » | Non : seule la passerelle compte |
| Lumière coupée au mur | Gris, « Coupée au mur » | Non |
| Jamais lu depuis le démarrage du hub | Gris, « Pas encore de nouvelles » | Non |
| Player inactif | Gris, « Éteint ou en veille » | Non |
| Le reste | « Répond » | Non |

- Une pièce prend l'état le plus grave de ses équipements et l'écrit : « 1 panne, 1 à surveiller », « Tout va bien ».
- Un bouton de vue porte le nombre de ses pannes et de ses points à surveiller. L'onglet n'a pas de pastille : celle d'Alertes suffit.
- Sur la carte Zigbee, un trait relie chaque équipement à son meilleur lien. Toucher un équipement, sur le plan ou dans la liste de sa pièce, montre tous ses liens et leur qualité sur 255.
- La carte dit « liens relevés », jamais « chemin suivi » : le hub ne connaît pas le trajet des messages.
- Un capteur à pile peut n'avoir aucun lien relevé tout en marchant. C'est écrit « Aucun lien relevé », sans couleur de panne.
- Sur téléphone, pas d'onglet Alertes : la liste et ses filtres sont sous le plan, et le bilan compte toutes les alertes, NAS et Raspberry Pi compris (E06 AD-91). À distance sur tablette, interrupteur coupé, une panne du NAS ou du Raspberry Pi se lit dans Alertes. Une passerelle en panne reste visible dans la vue Maison.
- Une fenêtre ouverte maison vide et restée ouverte fait une ligne et un point : « ouverte maison vide, restée ouverte », depuis l'heure de l'ouverture, avec « Laisser ouvert » dans la liste des alertes (E06 AD-105).
- Écran large : plan ou schéma aux deux tiers à gauche, détail à droite, comme l'accueil.
- Maison injoignable : même voile et même panneau que l'accueil, avec les dernières valeurs lues.
- TalkBack lit le plan et le schéma comme une liste : « Chambre A, 1 panne, 1 à surveiller, bouton », « NAS, injoignable depuis 21 h 35, bouton ».

### Places sur la carte Zigbee

Données par VinZ & Caro le 25/12/2026. En % de la pièce, depuis son coin haut gauche.

| Pièce | Équipement | Place | x, y |
| --- | --- | --- | --- |
| Salon | Prise TV D. | À gauche, au-dessus de TV G. | 17, 42 |
| Salon | TV G. | À gauche, sous la prise | 17, 73 |
| Salon | Lumière Salon | Au centre | 50, 51 |
| Salon | Balcon G | En haut, à gauche de Balcon D, les deux centrés | 33, 22 |
| Salon | Balcon D | En haut, à droite de Balcon G | 67, 22 |
| Salon | Temp Salon | En bas à droite | 86, 80 |
| Chambre A | Fenêtre | En haut, au milieu | 50, 22 |
| Chambre A | Veilleuse | En haut à gauche | 20, 22 |
| Chambre A | Temp A | En haut à droite | 80, 22 |
| Chambre A | Lumière A | Au centre | 50, 51 |
| Chambre A | Interrupteur | En bas à droite | 80, 80 |
| Chambre Nous | Lumière Nous | Au centre | 50, 51 |
| Chambre Nous | Temp Nous | En bas à gauche | 19, 83 |
| Cuisine | Lumière Cuisine | Au centre | 50, 41 |
| Cuisine | Temp Cuisine | En bas, au milieu | 50, 79 |
| Entrée | ConBee | À gauche, à mi-hauteur | 15, 50 |
| Entrée | Porte | En bas, au milieu | 50, 79 |
| Salle de bain | Temp Sdb | Inchangée | 49, 51 |

La pièce « Chambre Bébé » devient « Chambre A » partout, comme les noms de ses équipements (VinZ & Caro, 25/12/2026) : changement de la configuration et de l'application, dans une PR à part.

## Configuration en images (story 13)

Écrans validés par VinZ & Caro le 31/12/2026. « Visuel » à l'ouverture, « Fichier » pour le texte ; lecture seule.

| Élément | Ce qu'on voit | Image |
| --- | --- | --- |
| Pièces | Plan de l'appartement, ordre des pièces, nombre d'équipements par type | [image](mockups/configuration-pieces.png) |
| Équipements | Tableau : pièces en lignes, rôles en colonnes ; bleu pour Zigbee, orange pour Tydom ; signe des lumières coupées au mur | [image](mockups/configuration-equipements.png) |
| Groupes | Cadres emboîtés : chacun commande ce qu'il contient | [image](mockups/configuration-groupes.png) |
| Scénarios | Grille de la journée : phases en colonnes ; lumières, volets, chauffage en lignes ; départ et retour dessous | [image](mockups/configuration-scenarios.png) |
| Phases de la journée | Quatre barres de 24 h : jour ouvré et de repos, en hiver et en été | [image](mockups/configuration-phases.png) |
| Supervision et sauvegarde | Jauges, zone d'alerte en rouge ; étapes des ouvertures oubliées ; heure de sauvegarde | [image](mockups/configuration-supervision.png) |
| Appareils du réseau | Nom dans Freebox OS, relié au nom dans NestorIA | [image](mockups/configuration-mesures.png) |
| Profils | Une carte par profil, à sa couleur ; tableau des droits par rôle | [image](mockups/configuration-profils.png) |
| Tarif de l'électricité | Prix en cours, abonnement, courbe du prix, liste des tarifs | [image](mockups/configuration-energie.png) |

La couleur ne porte jamais seule une information : la légende nomme Zigbee et Tydom, et chaque jauge écrit son seuil.

## Températures, chauffage et ouverture oubliée (story 6)

Validé par VinZ & Caro le 25/12/2026. Images : [onglet Températures](mockups/onglet-temperatures.png), [états du cadran](mockups/chauffage-etats.png), dessinés avant l'onglet et inchangés.

| Élément | Règle |
| --- | --- |
| Onglet « Températures » | Téléphone : le thermostat, puis trois tuiles par ligne, une par pièce mesurée. Écran large : plan avec température et humidité à gauche, thermostat dans le panneau à droite. Les mesures se lisent, sans appui |
| Mesure peu fiable | Capteur injoignable ou muet : valeur estompée avec une petite icône d'horloge, partout ; son âge se lit dans l'onglet État (VinZ & Caro, 27/12/2026). Jamais reçue : « Inconnu ». Sans capteur : pas de tuile, le nom seul sur le plan |
| Tuile du thermostat, dans le Salon | « Chauffage, 21° ». En attente : « 21°, 19,5° demandés ». Régime arrêté : « Arrêté ». Un appui ouvre l'onglet « Températures » |
| Cadran | Dans l'onglet, sur les deux formats. Seul le curseur glisse ; « − » et « + » changent d'un pas. Départ au doigt levé, ou 1 s après le dernier appui |
| Titre du cadran | « À envoyer », « Demandée » ou « Consigne » |
| Sous le cadran | « Consigne confirmée par le thermostat », ou « En attente du thermostat, réglé sur 21°. Cela peut prendre quelques minutes. », ou « Le thermostat n'a pas confirmé 19,5°. Il reste réglé sur 21°. » |
| Prochain réglage | « Réglage automatique à 23:00 : 19° » ; le lendemain : « demain à 05:30 ». Absent si aucun n'est connu |
| Hors gel | Bouton « Hors gel, 10° », sans confirmation. Déjà en place : « Hors gel actif », bloqué. Si un réglage automatique doit l'enlever : « Pour garder le hors gel en votre absence, passez la maison en Vacances. » |
| Chauffage arrêté ailleurs | « Chauffage arrêté depuis l'application Tydom. Une consigne peut rester sans effet. » Le cadran reste utilisable |
| Ouverture oubliée | Bouton « Laisser ouvert » sur l'alerte, et sous l'ouverture dans sa pièce. Ensuite : « Rappels arrêtés jusqu'à la fermeture ». L'alerte reste en cours |

TalkBack lit « Consigne, 21 degrés, réglable » ; les gestes de volume changent d'un pas.

## Historique en graphes (story 7)

> Validé par VinZ & Caro le 25/12/2026. Web et tablette seulement, pas sur le téléphone (VinZ & Caro, 25/12/2026). Images, valeurs inventées : [une pièce](mockups/historique-piece.png), [semaine et mois](mockups/historique-semaine-et-mois.png), [toute la maison](mockups/historique-maison.png).

| Élément | Règle |
| --- | --- |
| Accès | Onglet « Températures » : appui sur une pièce, marquée d'une petite courbe ; « Voir l'historique » sous le cadran. Raspberry Pi : détail du composant, vue Technique |
| Haut de l'écran | Flèche de retour ; « Toute la maison », une puce par pièce, puis « Chauffage » ; Jour, Semaine, Mois, Année ; « précédent », la période en toutes lettres, « suivant » |
| Graphes | Température à gauche, humidité à droite. Mois et Année : moyenne de chaque jour et bande claire du minimum au maximum |
| Toucher un graphe | Un trait vertical ; l'heure et la valeur s'écrivent en haut à droite, sur les deux graphes |
| Résumé | « Min 18,8° à 0:30 », « Moy. 20,6° », « Max 21,7° à 16:40 » |
| Sans donnée | Courbe coupée, zone hachurée, « Pas de donnée » ; avant la première mesure, « Pas encore de mesure » |
| Comparer | « Comparer aux autres pièces » : les autres en gris, la pièce choisie à la couleur d'accent |
| Lumières, volets, ouvertures | Jour : une bande par équipement, sa hauteur suit l'intensité ou la position. Semaine : une carte par équipement, une ligne par jour. Mois et Année : des barres, heures par jour. À droite : « Allumée 5 h 20 », « Ouverte 4 fois, 20 min », « Pas ouverte » |
| Toute la maison | Toutes les bandes d'un jour, pièce par pièce ; les autres périodes sont grisées |
| Chauffage | Consigne en marches pointillées, mesure en trait plein, avec leur légende |
| Chargement | Ancien graphe estompé ; au premier, cadre vide |
| Historique injoignable | « L'historique ne répond pas. », « Réessayer » ; le reste de l'écran marche |
| Téléphone, écran étroit, invité | Pièces sans appui ni petite courbe, pas d'historique |

Un lecteur d'écran lit « Température du Salon, jeudi 24 décembre, minimum 18,8, moyenne 20,6, maximum 21,7 degrés, réglable » ; les flèches du clavier avancent d'un point.

## Écran des scénarios (story 8)

> Validé par VinZ & Caro le 25/12/2026. Exigences E06-REQ-32, 38, 39 et 57 à 59.

Onglet « Scénarios », juste avant Réglages, sur le web et, depuis le 25/12/2026, dans l'application du téléphone ; les phases y sont l'une sous l'autre. Ordre des onglets : celui d’E06 AD-57, Maison, Températures, Scénarios, État, Alertes, Réglages ; sur téléphone, Alertes est réuni à État (AD-91).

| Zone | Contenu |
| --- | --- |
| Bandeau | Couleur de la phase, « Prochain : Extinction du soir, à 23 h 00 », nombre de scénarios désactivés |
| Cinq colonnes | Une par phase, à sa couleur, avec son heure ; contour blanc et « en cours » pour la phase actuelle ; « Rien de prévu » si elle est vide |
| Carte | Heure, nom, actions en clair, état avec icône et texte |
| Quand quelque chose change | Scénarios lancés par un départ, un retour ou un bouton |
| Détail, au toucher d'une carte | Quand, conditions, actions et variantes, dernier, prochain, puis « Désactiver » ou « Réactiver » |

| État | Ce que montre l'écran |
| --- | --- |
| Désactivé | Carte sans fond, contour pointillé, « Désactivé » |
| Échec ou manqué | Carte rouge sombre, avec la cause |
| Choix en attente | Bouton bloqué avec un indicateur, ancien état conservé |
| Réactivé | « Prochain : demain à 1 h 00 » ; rien n'est rattrapé |
| Phase inconnue | Une seule liste, « Le hub ne connaît pas encore l'heure : les horaires sont suspendus. » |
| Maison injoignable | Dernière lecture grisée et bouton bloqué, ou panneau seul si rien n'a été lu |

- Les phases autres que l'actuelle sont estompées, en-tête et cartes, à 40 % d'opacité (VinZ & Caro, 25/12/2026). Une carte en échec ou manquée garde sa pleine couleur. Le texte secondaire y prend la couleur `ink`, pour rester déchiffrable ; le contraste y passe sous 4,5:1, le détail au toucher reste en pleine couleur. Phase inconnue : rien n'est estompé.
- Retours après essai (VinZ & Caro, 25/12/2026) : sur une carte, le délai accompagne l'heure (« dans 6 h 38 », « il y a 3 h 02 ») ; un trait sépare l'heure du nom ; les actions sont en liste à puces ; les autres déclencheurs (« Aussi au retour ») sont à part, en italique avec une icône ; l'état est une pastille de couleur (bleu Prévu, vert Fait, jaune Désactivé, rouge en échec, gris sinon). Le voile du panneau de détail couvre tout l'écran.
- Sur écran large, une carte de « Quand quelque chose change » a la même largeur qu'une carte de phase (VinZ & Caro, 25/12/2026).
- Les cartes montrent les ordres envoyés (passé) ou prévus (à venir), « Aucune action » quand rien n'est envoyé, « Rien ne partira : » et la cause, et chaque équipement qui n'a pas suivi ; le détail garde la règle (E03 AD-51 à 53, VinZ & Caro, 27/12/2026).
- Moins de 900 px de large ou en portrait : les colonnes s'empilent dans l'ordre du jour.
- Les phases reprennent les couleurs `phase-…` de [DESIGN.md](DESIGN.md), réservées jusqu'ici au bandeau : ici aussi, elles désignent une phase.
- Une carte se lit d'un bloc par un lecteur d'écran : « 1 h 00, Extinction de 1 h, désactivé, bouton ».

## Ce que voit chaque profil (story 9)

Le rôle vient du hub (E06 AD-61). Un écran interdit n'apparaît pas : ni onglet grisé, ni message.

| Écran | Administrateur | Utilisateur | Invité |
| --- | --- | --- | --- |
| Maison | Complet | Complet | Complet, sans « Laisser ouvert » ni rappel d'ouverture oubliée ; une ouverture ouverte reste visible |
| Températures | Mesures et cadran | Mesures et cadran | Mesures et cadran |
| Alertes | Oui ; sur téléphone, dans État | Oui ; sur téléphone, dans État | Pas d'onglet |
| État | Maison ; Technique, Zigbee et Configuration sur tablette et ordinateur | Maison | Pas d'onglet |
| Scénarios | Suivre, activer, désactiver | Suivre, activer, désactiver | Suivre la phase en cours et la suivante ; l'état est écrit, sans bouton |
| Réglages | Mode et Été réglables ; notifications | Mode et Été réglables ; notifications | Mode et Été écrits, sans bouton ; pas de notifications |

Réglages affiche aussi le profil de la personne, sous l'état de NestorIA : « Administrateur », « Utilisateur » ou « Invité ».

## Voice and Tone

| Écrire | Ne pas écrire |
| --- | --- |
| « Soirée », « Absents » | « Phase : soiree / Présence : presents » |
| « La lumière n'a pas répondu. Elle est peut-être coupée. » | « Erreur 504 sans_accuse » |
| « La maison ne répond pas » | « Network request failed » |
| « 2 volets sur 4 n'ont pas suivi » | « Succès partiel (207) » |
| « Coupée au mur » | « Unreachable » |

Les noms des pièces, équipements et groupes viennent du hub, sans être modifiés.

## Component Patterns

| Élément | Règle |
| --- | --- |
| Plan | Un appui sur une pièce la choisit ; il ne commande rien. Un second appui la referme ; à l’ouverture, aucune n’est ouverte. |
| Pièce du plan | Fond à la couleur d'accent si une lumière y est allumée. Une barre en haut, côté fenêtre, par volet : claire pour la part ouverte, grise pour la part fermée. La pièce choisie a un contour blanc, doublé d'un trait sombre. La température est mise en avant ; les pannes ne sont pas écrites sur le plan. |
| Contour de présence | Vert et continu : présents. Gris, pointillé, avec le mot « Absents » : maison vide. Gris et continu : maison injoignable. |
| Filtre des alertes | Un seul choix à la fois, « Toutes » à l'ouverture. Le filtre choisi prend la couleur d'accent. Une erreur a une carte rouge sombre, une alerte une carte bleu nuit à icône jaune ; l'icône et le texte disent toujours le problème sans la couleur (E06 AD-12). |
| Tuile de lumière | Un appui allume ou éteint. Un appui long ouvre le réglage, avec l'ampoule à régler seulement si la lumière a un `niveau`. |
| Tuile de volet | Un appui ouvre un volet fermé, ou ferme un volet ouvert. Pendant un mouvement, un appui ouvre le réglage. |
| Tuile de groupe | Même règle que son type, avec une icône par volet. Un groupe mixte est écrit « Mixte » et un appui ouvre son panneau sans rien commander. |
| Tuile « Tous les volets » | Groupe `tous-volets`, toujours parmi les groupes de la maison, jamais dans une pièce (VinZ & Caro, 02/01/2027). Un appui qui ferme pose la question de « Fermer les volets ». « Toutes lumières » n'a pas de tuile. |
| Panneau de groupe | Appui long. Nombre de membres pilotés et état de chacun, puis la commande d'un équipement seul appliquée au groupe, et « Tout fermer », « Tout entrouvrir », « Tout ouvrir » ou « Tout éteindre », « Tout allumer ». Sans confirmation (E06 AD-92 à 95). |
| Tout éteindre | Commande le groupe `toutes-lumieres`. Pas de confirmation. Sans lumière allumée, un appui ne fait rien. |
| Fermer les volets | Commande le groupe `tous-volets`. Demande confirmation : « Fermer tous les volets ? », « 2 volets sont ouverts. Vérifiez que personne n'est sur le balcon. », Annuler, Fermer. Volets tous fermés : aucune question, aucune commande. |
| Curseur | La commande part quand le doigt se lève, pas pendant le geste. |
| Volet dessiné | Volet sombre, jour clair derrière, barre à la couleur du profil. Le dessin est à l'échelle ; on le tire depuis n'importe quel point, un appui sans bouger ne change rien. Sous 25 %, il avance deux fois moins vite que le doigt et se règle au pour cent près ; au-dessus, il s'arrête tous les 5 %. |
| Bandeau | Sa couleur suit la phase publiée par le hub, jamais l'heure du téléphone. Il nomme la phase en cours, sans fil des phases : elle est calculée et ne se change pas ici. |
| Accent | Jaune ou bleu, selon le profil de la personne dans le hub. L'application ne propose pas d'en changer. Sans profil : jaune. |
| Bouton absent | Si le groupe n'existe pas dans la configuration, le bouton n'apparaît pas. |

## State Patterns

| État | Ce que montre l'écran |
| --- | --- |
| Premier chargement | Plan gris, sans fausse valeur |
| Mise à jour en cours, à l'ouverture ou au retour dans l'application | Dernier état connu, sans voile ; au bas de l'écran, sur chaque onglet, une pastille avec un indicateur et « Mise à jour… État de 08:32 » (le jour en plus s'il est passé). Dans Réglages, « Mise à jour… » à la place de « En ligne ». Rien sous 0,3 s. Elle disparaît à la première réponse, ou laisse la place au panneau « La maison ne répond pas » (VinZ & Caro, 31/12/2026) |
| Commande en attente | Ancien état, avec un indicateur d'attente sur la tuile ; un second appui est ignoré |
| Commande confirmée | Nouvel état |
| Volet en mouvement | « Vers 40 % », dernière position reçue, jusqu'à l'arrivée ou 90 s |
| Commande refusée ou sans réponse | Ancien état relu sur le hub, et une phrase au bas de l'écran pendant 6 s |
| Équipement injoignable | Tuile rouge sombre, « Injoignable », sans commande |
| Lumière coupée au mur | Tuile neutre, « Coupée au mur », sans commande ni alerte |
| Valeur jamais reçue | « Inconnu », jamais « Éteinte » ni « Fermé » |
| Groupe mixte | « Mixte : 2 allumées sur 4 », « Mixte : 1 ouvert sur 2 », « Mixte : de 10 à 90 % » |
| Groupe partiellement suivi | « 2 volets sur 4 n'ont pas suivi », avec leurs noms |
| Maison injoignable | Accueil grisé sous un voile, encore lisible : c'est le dernier état connu. Un panneau rouge sombre au bas de l'écran donne la cause, l'heure et « Réessayer maintenant ». Il ne se ferme pas à la main ; il disparaît quand le hub répond. Les onglets restent utilisables. Dans Réglages : synthèse « Hors ligne », catégorie « Maison » grisée et bloquée |
| Réseau local interdit à l'application | « Autorisez l'accès au réseau local », avec un bouton vers les réglages Android |
| Accès refusé ou expiré | Écran « Relier ce téléphone », avec la raison |
| Présence inconnue | Contour gris continu, avec « Présence inconnue » |
| Pièce sans position | Listée sous le plan, avec les mêmes règles. Sans aucune position, l'accueil est une liste des pièces |
| Phase inconnue | Bandeau aux couleurs du fond nuit, « Phase inconnue » |
| Aucune alerte | « Rien à signaler. » |

Commande d'une lumière, étape par étape :

1. K0 : « Éteinte », tuile neutre.
2. K1 : appui ; vibration courte, indicateur d'attente. La tuile reste neutre.
3. K2 : le hub confirme ; « Allumée, 60 % », tuile à la couleur d'accent. Ou refus : retour à K0 et phrase au bas de l'écran.

## Interaction Primitives

- Appui : commander. Appui long : régler. Tirer vers le bas : relire la maison.
- L'appui long s'apprend : « Appui long sur une tuile pour régler » s'affiche sous les tuiles jusqu'à la première utilisation. TalkBack propose l'action « Régler ».
- Le retour Android ferme un réglage sans annuler une commande partie.

## Accessibility Floor

- Zone d'appui de 48 dp au moins.
- Un état se lit toujours en toutes lettres, jamais par la couleur seule.
- La taille de texte d'Android est respectée ; les tuiles s'agrandissent au lieu de couper le nom.
- TalkBack lit « Lumière Salon, éteinte, bouton », et sur le plan « Salon, 21,5 degrés, 2 lumières allumées, choisi ». Il lit la présence avant le plan.

## Key Flows

**1. Caro relie son téléphone** (E06-REQ-13, 14)

1. VinZ lance la commande d'accès sur le hub ; un QR code s'affiche à l'écran de l'ordinateur.
2. Caro ouvre l'application, touche « Scanner le code » et vise l'écran.
3. L'accueil s'affiche avec la vraie maison, déjà à la couleur de son profil.

Échecs : code étranger, « Ce code ne vient pas de NestorIA. » ; hub injoignable, l'accès n'est pas gardé et l'écran propose de réessayer.

**2. VinZ éteint une lumière oubliée** (E06-REQ-01, 03, 07)

1. L'accueil montre « 1 lumière allumée ».
2. VinZ touche la pièce colorée du plan, puis la tuile colorée. Elle passe à « Éteinte » dès la confirmation.

Échec : la lumière ne répond pas ; la tuile reste colorée et une phrase l'explique.

**3. Caro ferme la maison le soir** (E06-REQ-05, 06)

1. Caro touche « Fermer les volets » et confirme.
2. Chaque tuile de volet montre « Vers 0 % », puis « Fermé ».

Échec : un volet ne suit pas ; l'écran le nomme.

**4. VinZ ouvre l'application au bureau** (E06-REQ-09)

1. Le panneau « La maison ne répond pas » s'affiche sur l'accueil grisé, avec l'heure du dernier état connu.
2. Aucune commande n'est possible. La story 3 apportera l'accès distant ; ses textes sont dans l'[arch-epic, AD-20](../arch-epic-application-v1/arch-epic-application-v1.md#ad-20--ce-que-lécran-dit-de-laccès).

**5. Caro appaire un nouveau téléphone** (story 4, E06-REQ-26, 36, 37 ; à détailler avec la story 5.4)

1. Sur la tablette ou le web, Caro ouvre Réglages et touche « Ajouter un téléphone ».
2. Un QR code s'affiche, avec le temps restant.
3. Sur le Wi-Fi de la maison, le nouveau téléphone scanne le code. L'écran d'origine confirme : « Téléphone ajouté ».
4. Le téléphone propose « Associer un compte Google pour l'utiliser hors de la maison », avec « Plus tard ».

Échecs : code expiré, un bouton en affiche un nouveau ; téléphone hors du Wi-Fi, une phrase le demande ; compte Google refusé, l'accès à la maison reste actif.
