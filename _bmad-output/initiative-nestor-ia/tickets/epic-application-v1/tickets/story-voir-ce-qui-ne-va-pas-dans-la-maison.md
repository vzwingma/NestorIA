---
id: 2
type: story
title: "Voir ce qui ne va pas dans la maison"
parent: epic-application-v1
covers: [E06-REQ-19, E06-REQ-20, E06-REQ-21, E06-REQ-22, E06-REQ-47, E06-REQ-48, E06-REQ-49, E06-REQ-50, E06-REQ-51, E06-REQ-52, E06-REQ-127, E06-REQ-128]
okrs: [OKR-5]
invariants: [INV-3]
context: [_bmad-output/initiative-nestor-ia/tickets/epic-application-v1/epic-application-v1.md, _bmad-output/initiative-nestor-ia/tickets/epic-application-v1/arch-epic-application-v1/arch-epic-application-v1.md, _bmad-output/initiative-nestor-ia/tickets/epic-application-v1/ux-epic-application-v1/EXPERIENCE.md, docs/hub/api.md]
after: [1, 3]
refined: false
hitl: true
risk: low
---

# Voir ce qui ne va pas dans la maison

> **Lot 1 livré (PR 133). Ajustement du lot 2 proposé le 25/12/2026**, à valider : la fusion de sa PR vaut validation ; aucun code avant.

## Description

Un administrateur ouvre l'onglet « État » et sait en un coup d'œil ce qui est en panne dans la maison, dans quelle pièce et depuis quand, chez lui comme dehors. Sur la tablette ou un ordinateur, chez lui et, tant que l'interrupteur est activé, à distance, il voit aussi les composants techniques, les liens Zigbee et la configuration chargée par le hub. Une personne installe le nouvel APK.

## Requirements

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
- **E06-REQ-127 — Place prise par l'historique :** WHEN un administrateur ouvre le composant « Historique », l'application shall montrer la place utilisée dans MongoDB et la place offerte, le dernier envoi et les mesures en attente.
- **E06-REQ-128 — Un point par ouverture :** WHILE une même ouverture a une alerte « maison vide » et une alerte « restée ouverte », l'application shall les montrer et les compter comme un seul point, depuis l'heure de l'ouverture.

## Invariants & Boundaries

- Binding invariants : `INV-3` (identité obligatoire)
- Must not change : l'accueil, sur lequel les pannes ne sont pas écrites ; l'onglet Alertes ; les règles et les seuils d'alerte du hub.
- Non-goal : modifier la configuration ou commander un équipement depuis « État » ; ajouter un équipement (E04) ; notifications (story 5) ; graphes (story 7) ; mesures `api_distante` et `comptes_distants`, livrées par E05 AD-23.

## Verification

| Case / ID | Input / Condition | Expected Observable Output | Check Method |
| --- | --- | --- | --- |
| E06-REQ-19 | Capteur simulé rendu muet ; volet simulé injoignable ; Player éteint | Pièces en panne sur le plan ; même message que l'API des alertes ; Player neutre, sans panne | Playwright |
| E06-REQ-20 | NAS simulé éteint, puis revenu | NAS en panne avec l'heure et sa dernière sauvegarde, puis normal ; les autres composants inchangés | Playwright |
| E06 AD-24 | Mesure d'une clé inconnue de l'application | Composant affiché dans « Autres composants » | Test unitaire |
| E06-REQ-21 | Maillage simulé ; équipement sans lien ; maillage absent | Équipements à leur place dans leur pièce, meilleur lien tracé ; « Aucun lien relevé » ; carte sans trait et phrase | Playwright, test unitaire |
| E06-REQ-22 | Ouverture de `supervision.yaml` | Texte identique à celui de l'API ; aucun champ modifiable | Playwright |
| E06-REQ-47 | Une panne et une pile faible, puis aucune alerte | « 1 panne, 1 point à surveiller », puis « Tout va bien » | Playwright |
| E06 AD-22 | Lumière coupée au mur ; prise injoignable sans alerte ouverte | « Coupée au mur », non comptée ; « Injoignable, pas encore d'alerte », comptée en panne | Test unitaire |
| E06-REQ-48 | deCONZ simulé arrêté plus de 5 minutes | Une panne, équipements Zigbee « Sans nouvelles », volets normaux | Playwright |
| E06-REQ-49 | Relevé demandé ; second appui pendant le relevé | Nouvelle heure affichée ; « Un relevé est déjà en cours » | Playwright |
| E06-REQ-50 | Téléphone ; web large à distance, interrupteur activé puis coupé ; web large en local | Maison seule ; trois vues et la configuration, puis Maison seule ; trois vues et la configuration. Aucune route fermée appelée | Playwright, test unitaire |
| E06-REQ-51 | Les trois routes par le canal distant, variable `oui`, `non`, absente | Réponse, puis `hors_perimetre_distant` | Test d'intégration |
| E06-REQ-52 | Carte et configuration à distance, puis en local | Aucune adresse ni `sujet` à distance ; réponses locales inchangées | Test d'intégration |
| E06-REQ-127 | Mesure `historique` avec `base`, puis sans | Place, jauge, dernier envoi et attente affichés ; sans `base`, le détail d'aujourd'hui | Test unitaire, Playwright |
| E06-REQ-127 | Vrai MongoDB des tests | `base` cohérente avec les documents écrits | Test d'intégration |
| E06-REQ-128 | Même fenêtre : alertes « maison vide » et « restée ouverte » en cours, puis une seule, ou deux équipements | Une ligne, « 1 point à surveiller », heure de l'ouverture, « Laisser ouvert » ; sinon rien n'est réuni | Playwright, test unitaire |

Verify: un équipement simulé rendu muet et un NAS éteint apparaissent en panne sur leur synoptique, avec la même alerte que dans l'API locale ; un téléphone ne montre que la vue Maison.

## References

- parent — _bmad-output/initiative-nestor-ia/tickets/epic-application-v1/epic-application-v1.md, section Requirements
- conception — _bmad-output/initiative-nestor-ia/tickets/epic-application-v1/arch-epic-application-v1/arch-epic-application-v1.md, section Story 2 (AD-21 à AD-30)
- ergonomie — _bmad-output/initiative-nestor-ia/tickets/epic-application-v1/ux-epic-application-v1/EXPERIENCE.md, section Onglet État
- données — _bmad-output/initiative-nestor-ia/tickets/epic-socle-du-hub/arch-epic-socle-du-hub/arch-epic-socle-du-hub.md, AD-42

## Notes

- Assumption: un équipement injoignable compte comme une panne même avant l'alerte du hub, pour garder le rouge de l'accueil.
- Decision: 2026-12-25 (VinZ & Caro) — pour l'instant, vue Maison seule sur téléphone ; Technique, Zigbee et Configuration sur le web et la tablette, en Wi-Fi seulement (AD-21, AD-26).
- Decision: 2026-12-25 (VinZ & Caro) — place de chaque équipement sur la carte Zigbee, dans la configuration du hub (AD-25) ; Mosquitto dans la vue Technique (AD-24) ; « Bébé » devient « A », dans une PR à part.
- Assumption: un navigateur de téléphone suit la règle du téléphone : écran dont le plus petit côté fait moins de 600 px.
- Decision: 2026-12-25 (VinZ & Caro) — vues techniques sur tablette et ordinateur seulement, visibles aussi à distance pour l'instant, avec un interrupteur et sans code mort.
- Decision: 2026-12-25 (VinZ & Caro) — vues techniques et configuration réservées à l'administrateur, contrôle par le hub ; profils conçus à part (AD-26).
- Assumption (à confirmer) : interrupteur en variable Portainer, ouvert par défaut (AD-29) ; adresses et identifiants masqués à distance (AD-30).
- Decision: 2026-12-28 (VinZ & Caro) — vue Technique : le détail de deCONZ et de la box Tydom liste leurs équipements avec leur statut (AD-24). Aucune route ni donnée de plus.
- REPLAN: 2027-01-01 (demande de VinZ & Caro) — statistiques de MongoDB dans le détail « Historique » (REQ-127, AD-104). VinZ & Caro ont choisi la place utilisée seule, sans détail par collection ni rythme (carte, 01/01/2027).
- Decision: 2027-01-01 (VinZ & Caro, sur carte) — « Regrouper à l'écran » : une ouverture maison vide qui reste ouverte ne fait qu'une ligne et un point dans l'application ; le hub et les deux notifications ne changent pas (E06 AD-105, E06-REQ-128).
