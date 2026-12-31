---
id: 1
type: story
title: "Voir et piloter la maison depuis son téléphone, sur le Wi-Fi"
parent: epic-application-v1
covers: [E06-REQ-01, E06-REQ-02, E06-REQ-03, E06-REQ-04, E06-REQ-05, E06-REQ-06, E06-REQ-07, E06-REQ-08, E06-REQ-09, E06-REQ-10, E06-REQ-11, E06-REQ-12, E06-REQ-13, E06-REQ-14, E06-REQ-15, E06-REQ-16, E06-REQ-17, E06-REQ-18, E06-REQ-35, E06-REQ-40, E06-REQ-43, E06-REQ-44, E06-REQ-45, E06-REQ-117]
okrs: [OKR-3, OKR-4]
invariants: [INV-1, INV-3, INV-6]
context: [_bmad-output/initiative-nestor-ia/tickets/epic-application-v1/epic-application-v1.md, _bmad-output/initiative-nestor-ia/tickets/epic-application-v1/ux-epic-application-v1/EXPERIENCE.md, _bmad-output/initiative-nestor-ia/tickets/epic-application-v1/ux-epic-application-v1/DESIGN.md, _bmad-output/initiative-nestor-ia/tickets/epic-application-v1/arch-epic-application-v1/arch-epic-application-v1.md, docs/architecture/adr/0014-application-expo-react-native.md, docs/hub/api.md]
after: ["1.2", "1.3", "1.4", "1.5", "2.1", "3.1"]
refined: true
hitl: true
risk: medium
---

# Voir et piloter la maison depuis son téléphone, sur le Wi-Fi

> **Conception validée** (VinZ & Caro, 23/12/2026). Le build attend leur demande.

## Description

Les deux administrateurs voient chaque pièce et commandent lumières, volets et groupes depuis leur téléphone Android, à la maison et sans internet. Une personne crée l'accès de chaque téléphone sur le hub et installe l'APK.

## Requirements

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
- **E06-REQ-10 — Phase et présence :** L'application shall afficher la phase de la journée dans son bandeau et la présence, présents ou absents, par le contour du plan.
- **E06-REQ-11 — Mode et Été :** WHEN un administrateur change le mode ou l'Été, l'application shall l'enregistrer par le hub et afficher la valeur confirmée.
- **E06-REQ-12 — Alertes lisibles :** L'application shall afficher les alertes ouvertes et résolues avec leur équipement et leur heure.
- **E06-REQ-43 — Filtrer les alertes :** WHEN un administrateur choisit un filtre, l'application shall afficher seulement les erreurs, les alertes ou les alertes terminées, avec leur nombre.
- **E06-REQ-44 — État de NestorIA :** L'application shall afficher en haut des réglages si le hub répond, sa version et la durée de sa dernière réponse.
- **E06-REQ-45 — Icône du profil :** WHEN l'application apprend la couleur du profil de la personne, l'application shall prendre l'icône et le portrait de NestorIA de cette couleur.
- **E06-REQ-117 — Mise à jour en cours :** WHILE l'état affiché est le dernier connu et que sa relecture dure plus de 0,3 s, l'application shall indiquer sur chaque onglet que la mise à jour est en cours, avec l'heure de cet état.
- **E06-REQ-13 — Connexion du téléphone :** WHEN un administrateur scanne le QR code d'accès affiché par le hub, l'application shall enregistrer l'accès de façon chiffrée.
- **E06-REQ-14 — Accès refusé :** IF le hub refuse l'accès du téléphone, THEN l'application shall effacer l'accès enregistré et demander un nouveau QR code.
- **E06-REQ-15 — Sans internet :** WHILE internet est coupé, l'application shall fonctionner sur le Wi-Fi de la maison.
- **E06-REQ-16 — Interface testée :** La CI shall vérifier chaque parcours de l'application avec Playwright contre la maison simulée.
- **E06-REQ-17 — Application installable :** Le projet shall produire un APK signé, avec sa version visible dans l'application.
- **E06-REQ-18 (OKR-3) — Délai ressenti :** L'application shall relever le délai entre l'appui et l'état confirmé affiché.
- **E06-REQ-35 — Couleurs de l'écran :** L'application shall colorer son bandeau selon la phase et son accent selon la couleur du profil de la personne dans le hub.

## Invariants & Boundaries

- Binding invariants : `INV-1` (local d'abord), `INV-3` (identité obligatoire), `INV-6` (journal complet)
- Must not change : les routes et les réponses actuelles de l'API locale. Le hub gagne cinq ajouts : l'affichage du QR code dans `jeton emettre`, le champ facultatif `plan` des pièces (E06 AD-11), les profils avec la route `GET /api/v1/profil` (E06 AD-10), le champ `gravite` des alertes (E06 AD-12), et la version du hub par `GET /api/v1/hub` (E06 AD-13).
- Must not change : l'application actuelle et Domoticz, qui restent utilisables à côté.
- Non-goal : accès de l'extérieur et version web pour la famille (story 3) ; appairage et HTTPS (story 4) ; notifications (story 5) ; scénarios (story 8) ; chauffage (story 6).
- Non-goal : tablette. Elle aura la version web installée, en story 3.

## Verification

| Case / ID | Input / Condition | Expected Observable Output | Check Method |
| --- | --- | --- | --- |
| E06-REQ-01 | Maison simulée ; une pièce sans `plan` ; `plan` hors limites | Pièces à leur place ; pièce choisie avec ses tuiles, sa température et ses ouvertures ; pièce sans `plan` listée sous le plan ; configuration refusée avec la cause | Playwright, test du hub |
| E06-REQ-02 | Lumière allumée par l'API, sans l'application | Tuile à jour en 6 s | Playwright |
| E06-REQ-03, 04 | Appui, puis réglage à 40 % | État confirmé, puis « 40 % » ; deux lignes au journal du hub | Playwright |
| E06-REQ-05 | Volet placé à 40 % | « Vers 40 % », puis « Ouvert à 40 % » | Playwright |
| E06-REQ-06 | Groupe avec un membre en échec | Nombre et nom du membre qui n'a pas suivi | Playwright |
| E06-REQ-40 | « Tout éteindre », puis « Fermer les volets » confirmé | Groupes `toutes-lumieres` et `tous-volets` commandés une fois chacun | Playwright |
| E06-REQ-07 | Réponses 409, 503 et 504, puis réponse perdue | Ancien état relu, phrase de cause, aucun nouvel envoi | Test unitaire, Playwright |
| E06-REQ-08 | Lumière injoignable ; lumière coupée au mur | Deux libellés différents, aucune commande envoyée | Playwright |
| E06-REQ-09 | Hub coupé, puis relancé | Dernier état et son heure, commandes bloquées ; retour seul à la normale | Playwright ; Wi-Fi coupé à la recette |
| E06-REQ-10, 11 | Mode Vacances choisi, puis Normal | Valeur confirmée affichée ; phase au bandeau ; contour continu, puis pointillé avec « Absents » quand la maison simulée se vide | Playwright |
| E06-REQ-12 | Panne simulée, puis réparée | Alerte ouverte, puis résolue | Playwright |
| E06-REQ-43 | Une panne, une pile faible et une alerte résolue ; chaque filtre choisi | Seules les alertes du filtre, nombres justes | Playwright |
| E06-REQ-44 | Hub joignable, puis arrêté | « En ligne » avec version et durée ; puis « Hors ligne » avec l'heure de la dernière réponse, mode et Été bloqués | Playwright, test du hub |
| E06-REQ-45 | Profil jaune, bleu, puis aucun | Portrait et icône de la bonne couleur ; jaune sans profil ; aucun changement si la couleur est la même | Playwright pour le portrait, essai sur les deux Samsung pour l'icône |
| E06-REQ-117 | Relecture retenue au démarrage, puis reçue | « Mise à jour… État de 08:32 » sur chaque onglet, dernier état lisible, puis plus rien | Playwright |
| E06-REQ-13 | QR code du hub ; QR code étranger | Accueil affiché ; code refusé, rien d'enregistré | Test unitaire, recette sur téléphone |
| E06-REQ-14 | Jeton expiré | Écran « Relier ce téléphone », une seule requête refusée au journal | Test unitaire, Playwright |
| E06-REQ-15 | Internet coupé à la Freebox | Application ouverte à froid et commandes confirmées | Recette sur téléphone |
| E06-REQ-16 | Parcours de l'interface cassé dans une PR | CI en échec | Contrôle CI |
| E06-REQ-17 | APK installé sur les deux téléphones | Version affichée dans Réglages | Recette |
| E06-REQ-18 (OKR-3) | 100 commandes d'une vraie lumière | p95 appui → état affiché < 500 ms | Mesure à la recette |
| E06-REQ-35 | Chacune des cinq phases ; accès d'un profil jaune, d'un profil bleu, puis sans profil | Bandeau de la phase ; accent jaune, bleu, puis jaune par défaut ; aucun choix de couleur dans Réglages | Playwright, test du hub |

Verify: internet coupé, un téléphone sur le Wi-Fi allume une vraie lumière et ferme un vrai volet, et l'écran montre l'état confirmé ; Wi-Fi coupé, il montre le dernier état connu et refuse les commandes.

## References

- parent — _bmad-output/initiative-nestor-ia/tickets/epic-application-v1/epic-application-v1.md, section Requirements
- ergonomie — ux-epic-application-v1/EXPERIENCE.md, sections Component Patterns, State Patterns, Key Flows
- conception — arch-epic-application-v1/arch-epic-application-v1.md (AD-1 à AD-14)
- adr — docs/architecture/adr/0014-application-expo-react-native.md

## Notes

- Decision: 2026-12-23 (VinZ & Caro) — accès provisoire par QR code, sans attendre l'appairage (story 5.4).
- Decision: 2026-12-23 (VinZ & Caro) — accueil sur le plan réel de l'appartement, raccourcis au-dessus, contour pour la présence.
- Decision: 2026-12-23 (VinZ & Caro) — conception validée, avec AD-10 à AD-14, l'ADR-0014, l'APK construit par EAS et la police Roboto.
- Decision: 2026-12-23 (VinZ & Caro) — l'APK se construit sur GitHub Actions, sans Expo ni son quota (AD-9 révisé).
- Decision: 2026-12-23 (VinZ & Caro), après essai sur téléphone — pannes retirées du plan ; alertes terminées hors de « Toutes », estompées sous leur filtre, quatre filtres sur une ligne ; pièce : relevés, ouvertures, équipements, groupes de la pièce, puis les autres groupes dans un cadre ; boutons de même largeur ; icône recentrée sur le visage.
- Decision: 2026-12-24 (VinZ & Caro) — filtres d'alertes cumulables (terminées non cochées au départ), températures du plan alignées, relevés de la pièce réunis, un seul bouton Allumer ou Éteindre, curseurs à faire glisser.
- Decision: 2026-12-24 (VinZ & Caro) — ce qui se touche a un relief (bord et ombre) ; mesures et ouvertures sont à plat, sans fond.
- Decision: 2026-12-24 (VinZ & Caro) — une tuile coupée au mur est grisée et hachurée : pas une alerte, mais pas commandable.
- Decision: 2026-12-26 (VinZ & Caro) — réglage d'un volet : volet dessiné à tirer, plus fin dans le premier quart, à la place du curseur à paliers ; « Entrouvrir » à 10 % remplace « 5 % ».
- Decision: 2026-12-24 (VinZ & Caro) — aucune pièce ouverte au départ ; un appui l'ouvre dans un cadre au fond distinct, un second la referme.
- Assumption: le code des stories 1.4 et 2.1 est sur `main` ; leur recette sur la vraie maison peut se terminer pendant la construction de celle-ci. La 3.1 est terminée.
