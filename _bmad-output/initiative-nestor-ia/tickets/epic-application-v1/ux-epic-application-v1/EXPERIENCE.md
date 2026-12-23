---
name: NestorIA
status: draft
sources:
  - DESIGN.md
  - ../epic-application-v1.md
updated: 2026-12-23
---

# NestorIA — Expérience

## Foundation

Application Android en portrait, utilisée debout, d'une main, souvent le soir. Une version web reprend les mêmes écrans (story 3). L'identité visuelle est dans [DESIGN.md](DESIGN.md).

## Information Architecture

| Écran | Accès | Contenu, de haut en bas |
| --- | --- | --- |
| Maison | Onglet, ouverture | Bandeau de la phase : phase et présence, résumé, frise des cinq phases, « Tout éteindre », « Fermer les volets » ; pièces dans l'ordre de la configuration ; groupes sans pièce |
| Réglage d'une lumière | Appui long | Nom, état, curseur 0 à 100 %, Allumer, Éteindre |
| Réglage d'un volet | Appui long | Nom, position, curseur, Ouvrir, Mi-ouvert, Fermer |
| Alertes | Onglet | Alertes ouvertes, puis résolues |
| Réglages | Onglet | Mode, Été, votre couleur, accès de ce téléphone, version de l'application et du hub |
| Relier ce téléphone | Premier lancement | Explication, Scanner le code, Coller le code à la main |

Une pièce montre son nom, ses ouvertures, sa température et son humidité, puis ses tuiles : lumières, volets, groupes rattachés à la pièce. Les capteurs et les boutons n'ont pas de tuile. Une pièce sans rien à montrer n'apparaît pas.

## Voice and Tone

| Écrire | Ne pas écrire |
| --- | --- |
| « Soirée, vous êtes là » | « Phase : soiree / Présence : presents » |
| « La lumière n'a pas répondu. Elle est peut-être coupée. » | « Erreur 504 sans_accuse » |
| « La maison ne répond pas » | « Network request failed » |
| « 2 volets sur 4 n'ont pas suivi » | « Succès partiel (207) » |
| « Coupée au mur » | « Unreachable » |

Les noms des pièces, équipements et groupes viennent du hub, sans être modifiés.

## Component Patterns

| Élément | Règle |
| --- | --- |
| Tuile de lumière | Un appui allume ou éteint. Un appui long ouvre le réglage, seulement si la lumière a un `niveau`. |
| Tuile de volet | Un appui ouvre un volet fermé, ou ferme un volet ouvert. Pendant un mouvement, un appui ouvre le réglage. |
| Tuile de groupe | Même règle que son type. État mixte : un appui éteint ou ferme. |
| Tout éteindre | Commande le groupe `toutes-lumieres`. Pas de confirmation. |
| Fermer les volets | Commande le groupe `tous-volets`. Demande confirmation. |
| Curseur | La commande part quand le doigt se lève, pas pendant le geste. |
| Curseur de volet | Paliers 0, 10, 50 et 100 %, à distance égale, comme dans l'application actuelle. |
| Bandeau | Sa couleur suit la phase publiée par le hub, jamais l'heure du téléphone. La frise informe ; elle ne change pas la phase. |
| Votre couleur | Jaune ou bleu, choisie en reliant le téléphone. Change l'accent tout de suite, sur ce téléphone seulement. |
| Bouton absent | Si le groupe n'existe pas dans la configuration, le bouton n'apparaît pas. |

## State Patterns

| État | Ce que montre l'écran |
| --- | --- |
| Premier chargement | Emplacements gris des pièces, sans fausse valeur |
| Commande en attente | Ancien état, avec un indicateur d'attente sur la tuile ; un second appui est ignoré |
| Commande confirmée | Nouvel état |
| Volet en mouvement | « Vers 40 % », dernière position reçue, jusqu'à l'arrivée ou 90 s |
| Commande refusée ou sans réponse | Ancien état relu sur le hub, et une phrase au bas de l'écran pendant 6 s |
| Équipement injoignable | Tuile rouge sombre, « Injoignable », sans commande |
| Lumière coupée au mur | Tuile neutre, « Coupée au mur », sans commande ni alerte |
| Valeur jamais reçue | « Inconnu », jamais « Éteinte » ni « Fermé » |
| Groupe mixte | « 2 sur 4 allumées » |
| Groupe partiellement suivi | « 2 volets sur 4 n'ont pas suivi », avec leurs noms |
| Maison injoignable | Bandeau, dernier état connu grisé avec son heure, aucune commande, nouvel essai automatique |
| Réseau local interdit à l'application | « Autorisez l'accès au réseau local », avec un bouton vers les réglages Android |
| Accès refusé ou expiré | Écran « Relier ce téléphone », avec la raison |
| Phase inconnue | Bandeau aux couleurs du fond nuit, sans frise |
| Aucune alerte | « Rien à signaler. » |

Commande d'une lumière, étape par étape :

1. K0 : « Éteinte », tuile neutre.
2. K1 : appui ; vibration courte, indicateur d'attente. La tuile reste neutre.
3. K2 : le hub confirme ; « Allumée, 60 % », tuile à la couleur d'accent. Ou refus : retour à K0 et phrase au bas de l'écran.

## Interaction Primitives

- Appui : commander. Appui long : régler. Tirer vers le bas : relire la maison.
- L'appui long a un équivalent visible : le réglage s'ouvre aussi par le bouton « Régler » lu par TalkBack.
- Le retour Android ferme un réglage sans annuler une commande partie.

## Accessibility Floor

- Zone d'appui de 48 dp au moins.
- Un état se lit toujours en toutes lettres, jamais par la couleur seule.
- La taille de texte d'Android est respectée ; les tuiles s'agrandissent au lieu de couper le nom.
- TalkBack lit « Lumière Salon, éteinte, bouton ».

## Key Flows

**1. Caro relie son téléphone** (E06-REQ-13, 14)

1. VinZ lance la commande d'accès sur le hub ; un QR code s'affiche à l'écran de l'ordinateur.
2. Caro ouvre l'application, touche « Scanner le code » et vise l'écran.
3. Caro choisit sa couleur, jaune ou bleu.
4. L'accueil s'affiche avec la vraie maison.

Échecs : code étranger, « Ce code ne vient pas de NestorIA. » ; hub injoignable, l'accès n'est pas gardé et l'écran propose de réessayer.

**2. VinZ éteint une lumière oubliée** (E06-REQ-01, 03, 07)

1. L'accueil montre « 1 lumière allumée ».
2. VinZ touche la tuile colorée. Elle passe à « Éteinte » dès la confirmation.

Échec : la lumière ne répond pas ; la tuile reste colorée et une phrase l'explique.

**3. Caro ferme la maison le soir** (E06-REQ-05, 06)

1. Caro touche « Fermer les volets » et confirme.
2. Chaque tuile de volet montre « Vers 0 % », puis « Fermé ».

Échec : un volet ne suit pas ; l'écran le nomme.

**4. VinZ ouvre l'application au bureau** (E06-REQ-09)

1. Le bandeau « La maison ne répond pas » s'affiche avec le dernier état connu et son heure.
2. Aucune commande n'est possible. La story 3 apportera l'accès distant.

**5. Caro appaire un nouveau téléphone** (story 4, E06-REQ-26, 36, 37 ; à détailler avec la story 5.4)

1. Sur la tablette ou le web, Caro ouvre Réglages et touche « Ajouter un téléphone ».
2. Un QR code s'affiche, avec le temps restant.
3. Sur le Wi-Fi de la maison, le nouveau téléphone scanne le code. L'écran d'origine confirme : « Téléphone ajouté ».
4. Le téléphone propose « Associer un compte Google pour l'utiliser hors de la maison », avec « Plus tard ».

Échecs : code expiré, un bouton en affiche un nouveau ; téléphone hors du Wi-Fi, une phrase le demande ; compte Google refusé, l'accès à la maison reste actif.
