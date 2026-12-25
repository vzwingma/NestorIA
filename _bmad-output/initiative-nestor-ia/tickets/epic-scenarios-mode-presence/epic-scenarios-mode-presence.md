---
type: epic
title: "La maison suit la journée, le mode et la présence"
parent: initiative-nestor-ia
covers: [E03, CAP-3, CAP-4]
okrs: [OKR-1, OKR-2]
invariants: [INV-1, INV-3, INV-6, INV-11]
sources:
  - _bmad-output/initiative-nestor-ia/initiative-nestor-ia.md
  - _bmad-output/initiative-nestor-ia/prd-nestor-ia/prd-nestor-ia.md
  - _bmad-output/initiative-nestor-ia/prd-nestor-ia/inventaire-parite.md
companions: [arch-epic-scenarios-mode-presence/arch-epic-scenarios-mode-presence.md]
after: []
refined: true
risk: medium
---

# La maison suit la journée, le mode et la présence

## Description

Le hub connaît la phase de la journée et le mode du domicile, puis exécute les scénarios et règles aujourd'hui écrits en dzVents : lumières, ouvertures oubliées, volets et chauffage. La présence vient de l'epic E01 ; cet epic s'en sert ([PRD, Parcours UJ-1 à UJ-4 et UJ-6](../../prd-nestor-ia/prd-nestor-ia.md#parcours)).

## Outcome

La famille retrouve les automatismes de Domoticz dans NestorIA, exécutés à l'heure sans internet (OKR-2, au moins 99,5 % à ±30 s) et testés script par script (OKR-1).

## OKRs

| ID | Measure | Baseline | Passable | Good | Excellent | How Measured | Owning Stories |
| --- | --- | --- | --- | --- | --- | --- | --- |
| OKR-1 | Part des équipements, groupes et règles Domoticz reproduits et testés | 0 % | 100 % | Passable + 0 régression | Bien + simplification IA | Inventaire coché : phases, présence et mode, éclairage, ouvertures | S1, S2, S3, S4, S5 |
| OKR-2 | Déclenchements exécutés à l'heure (±30 s), sans erreur | Inconnu | ≥ 99 % | ≥ 99,5 % | ≥ 99,9 % | Journal du hub, bilan hebdomadaire | S2, S4 |

## Invariants

- **INV-1 — Local d'abord :** Le hub shall exécuter chaque commande locale, chaque règle et chaque scénario sans accès à internet.
- **INV-3 — Identité obligatoire :** IF une requête arrive au hub sans identité valide, THEN le hub shall refuser la requête.
- **INV-6 — Journal complet :** Le hub shall journaliser chaque commande avec son auteur, son origine et sa nature (humain ou IA).
- **INV-11 — Règles critiques déterministes :** Le hub shall exécuter les règles et scénarios sans dépendre d'une décision de l'agent IA.

## Requirements

Phase de la journée :

- **E03-REQ-01 — Phase publiée :** Le hub shall publier la phase en cours : Petit matin, Réveil, Journée, Soirée ou Nuit.
- **E03-REQ-02 — Passage à l'heure :** WHEN l'heure locale atteint l'horaire déclaré d'une phase, le hub shall passer à cette phase sous 30 s.
- **E03-REQ-03 — Jours de repos :** WHILE le jour est un samedi, un dimanche ou un jour férié, le hub shall appliquer les horaires de repos.
- **E03-REQ-04 — Jours fériés :** Le hub shall déterminer les jours fériés de métropole sans accès à internet.
- **E03-REQ-47 — Fériés consultables :** Le hub shall publier la date et le nom des jours fériés de l'année demandée.
- **E03-REQ-05 — Soirée :** WHEN le coucher du soleil plus son décalage est atteint, au plus tard 15 minutes avant la Nuit, le hub shall passer à la Soirée.
- **E03-REQ-06 — Journée plus tardive :** WHILE le mode est Vacances ou l'Été est actif, le hub shall commencer la Journée à l'horaire déclaré pour ce cas.
- **E03-REQ-07 — Pas de retour en arrière :** WHEN le mode ou l'Été change, le hub shall ne pas revenir à une phase antérieure du même cycle.
- **E03-REQ-08 — Phase suivante :** Le hub shall publier la phase suivante et son heure prévue.
- **E03-REQ-09 — Redémarrage :** WHEN le hub redémarre, le hub shall publier la phase en cours sans envoyer de commande aux équipements.
- **E03-REQ-10 — Horloge non synchronisée :** WHILE l'horloge n'a pas été synchronisée depuis le démarrage, le hub shall publier la phase « inconnue ».
- **E03-REQ-11 — Changement d'heure :** Le hub shall appliquer les horaires en heure locale les deux jours de changement d'heure.
- **E03-REQ-12 — Horaires invalides :** IF les horaires déclarés sont invalides, THEN le hub shall refuser de démarrer en nommant l'erreur.

Mode du domicile :

- **E03-REQ-13 — Mode publié :** Le hub shall publier un seul mode à la fois : Normal ou Vacances.
- **E03-REQ-48 — Été publié :** Le hub shall publier le réglage Été, actif ou inactif, indépendant du mode.
- **E03-REQ-14 — Choix du mode :** WHEN un administrateur choisit un mode, le hub shall l'appliquer et le publier.
- **E03-REQ-49 — Choix de l'Été :** WHEN un administrateur active ou désactive l'Été, le hub shall appliquer et publier ce réglage.
- **E03-REQ-15 — Rôle insuffisant :** IF un invité change le mode ou l'Été, THEN le hub shall refuser la demande.
- **E03-REQ-16 — Valeur inconnue :** IF la valeur demandée pour le mode ou l'Été n'existe pas, THEN le hub shall refuser la demande avec son motif.
- **E03-REQ-17 — Journal du mode :** WHEN le hub traite une demande de mode ou d'Été, le hub shall journaliser l'heure, l'auteur, l'origine et le résultat.
- **E03-REQ-18 — Mode conservé :** WHEN le hub redémarre, le hub shall restaurer le dernier mode choisi et le réglage Été.

Éclairage :

- **E03-REQ-19 — Scénarios déclarés :** Le hub shall charger les scénarios, les règles et leurs paramètres depuis des fichiers de configuration versionnés.
- **E03-REQ-20 — Lampes du soir :** WHEN la Soirée commence avec la présence Présents, le hub shall allumer les lampes du salon au niveau déclaré.
- **E03-REQ-21 — Extinction du matin :** WHEN 30 minutes se sont écoulées depuis le lever du soleil, le hub shall éteindre toutes les lumières.
- **E03-REQ-56 — Extinction du soir :** WHEN la Nuit commence, le hub shall éteindre toutes les lumières, quelle que soit la présence.
- **E03-REQ-22 — Extinction à 1 h :** WHEN il est 1 h du matin, le hub shall éteindre toutes les lumières.
- **E03-REQ-23 — Vérification à 3 h :** WHEN il est 3 h du matin, le hub shall éteindre chaque lumière encore allumée et journaliser le résultat.
- **E03-REQ-24 — Départ :** WHEN la présence passe à Absents, le hub shall éteindre toutes les lumières.
- **E03-REQ-25 — Retour le soir :** WHEN la présence passe à Présents entre le début de la Soirée et 1 h, le hub shall allumer les lampes du salon au niveau déclaré.
- **E03-REQ-26 — Commande manuelle :** WHEN une personne commande un équipement, le hub shall conserver cet état jusqu'au prochain scénario qui vise cet équipement.
- **E03-REQ-27 — Horaires suspendus :** WHILE la phase est « inconnue », le hub shall ne lancer aucun scénario qui dépend de l'heure ou de la phase.
- **E03-REQ-28 — Équipement en échec :** IF un équipement d'un scénario ne confirme pas, THEN le hub shall exécuter les autres actions et journaliser l'échec.
- **E03-REQ-29 (OKR-2) — Exécution mesurée :** WHEN un scénario s'exécute, le hub shall journaliser l'heure prévue, l'heure réelle et le résultat.
- **E03-REQ-30 (OKR-1) — Parité tracée :** WHEN le hub reproduit un script dzVents, la suite de tests shall contenir un test qui cite ce script.
- **E03-REQ-50 — Scénarios consultables :** Le hub shall publier chaque scénario avec ses déclencheurs, ses conditions, ses actions, son état, sa prochaine heure prévue et son dernier résultat.
- **E03-REQ-51 — Choix de l'état :** WHEN un administrateur active ou désactive un scénario, le hub shall appliquer, conserver et journaliser ce choix.
- **E03-REQ-52 — Scénario inactif :** WHILE un scénario est inactif, le hub shall ne pas l'exécuter.
- **E03-REQ-53 — Droit de choisir :** IF un invité active ou désactive un scénario, THEN le hub shall refuser la demande.
- **E03-REQ-54 — Déclenchement manqué :** IF le hub est arrêté à l'heure prévue d'un scénario, THEN le hub shall journaliser le déclenchement manqué sans l'exécuter.
- **E03-REQ-55 — Scénario invalide :** IF un scénario déclaré est invalide, THEN le hub shall refuser de démarrer en nommant le fichier, la ligne et l'erreur.
- **E03-REQ-57 — Phases du cycle :** Le hub shall publier les cinq phases du cycle en cours avec leur heure prévue.

Ouvertures oubliées :

- **E03-REQ-31 — Ouverture oubliée :** IF une ouverture surveillée reste ouverte pendant son délai déclaré, THEN le hub shall ouvrir une alerte.
- **E03-REQ-32 — Rappels espacés :** WHILE l'ouverture reste ouverte, le hub shall émettre un rappel à chaque délai de rappel déclaré, puis cesser.
- **E03-REQ-33 — Laisser ouvert :** WHEN un administrateur demande « laisser ouvert », le hub shall arrêter les rappels de cette ouverture.
- **E03-REQ-34 — Fermeture :** WHEN l'ouverture se ferme, le hub shall passer l'alerte à résolue.
- **E03-REQ-70 — Ouvertures déclarées :** Le hub shall charger les ouvertures surveillées et leurs délais depuis un fichier de configuration versionné.
- **E03-REQ-71 — Droit de laisser ouvert :** IF un invité demande « laisser ouvert », THEN le hub shall refuser la demande.
- **E03-REQ-72 — Journal de « laisser ouvert » :** WHEN le hub traite une demande « laisser ouvert », le hub shall journaliser l'heure, l'auteur, l'origine et le résultat.
- **E03-REQ-73 — Reprise au redémarrage :** WHEN le hub redémarre, le hub shall reprendre l'alerte et l'arrêt des rappels, sans émettre plus d'un rappel échu.
- **E03-REQ-74 — Capteur indisponible :** WHILE un capteur d'ouverture n'est pas disponible, le hub shall n'ouvrir, ne rappeler et ne résoudre aucune alerte d'ouverture oubliée pour lui.
- **E03-REQ-75 — Suivi publié :** Le hub shall publier, avec l'alerte, l'heure d'ouverture, le nombre de rappels, le prochain rappel et l'arrêt des rappels.
- **E03-REQ-76 — Alerte sans rappel :** IF « laisser ouvert » vise une alerte résolue ou d'un autre type, THEN le hub shall refuser la demande avec son motif.
- **E03-REQ-77 — Délais invalides :** IF une ouverture déclarée est invalide, THEN le hub shall refuser de démarrer en nommant le fichier, la ligne et l'erreur.
- **E03-REQ-78 — Nouvelle ouverture :** WHEN une ouverture se rouvre après une fermeture, le hub shall la surveiller à nouveau depuis le début.
- **E03-REQ-79 — Passage maison vide :** WHILE la présence est Absents, WHEN une ouverture surveillée s'ouvre ou se ferme, le hub shall prévenir les téléphones, après l'attente de retour déclarée.
- **E03-REQ-80 — Retour à la maison :** IF la présence passe à Présents pendant l'attente de retour, THEN le hub shall ne rien signaler.
- **E03-REQ-81 — Passage consultable :** WHEN le hub signale une ouverture maison vide, le hub shall ouvrir une alerte et la résoudre à la fermeture.
- **E03-REQ-82 — Passage bref ou coupure :** IF l'ouverture se referme avant l'envoi, THEN le hub shall envoyer une seule notification avec les deux heures.
- **E03-REQ-83 — Texte neutre :** Le hub shall n'écrire dans la notification ni la présence ni que la maison est vide.
- **E03-REQ-84 — Présence non établie :** WHILE la présence est Présents ou inconnue, le hub shall ne signaler aucun passage.

Volets et chauffage :

- **E03-REQ-35 — Préparation du chauffage :** WHEN le Petit matin commence avec l'Été inactif, le hub shall appliquer la consigne du matin propre à la présence.
- **E03-REQ-36 — Préparation en été :** WHEN le Petit matin commence avec l'Été actif, le hub shall ne pas modifier la consigne du thermostat.
- **E03-REQ-37 — Réveil :** WHEN le Réveil commence avec Présents, hors mode Vacances, le hub shall pré-ouvrir les volets des deux chambres, sans refermer un volet plus ouvert.
- **E03-REQ-38 — Journée :** WHEN la Journée commence, le hub shall placer les volets du salon et des chambres au niveau du mode, de l'Été et de la présence.
- **E03-REQ-42 — Fermeture du soir :** WHEN la Soirée commence, le hub shall fermer chaque volet au niveau du soir sans en rouvrir aucun.
- **E03-REQ-43 — Consigne de nuit :** WHEN la Nuit commence, le hub shall appliquer la consigne du soir propre à la présence.
- **E03-REQ-44 — Rejeu sur la présence :** WHEN la présence change, le hub shall appliquer les valeurs de la phase en cours qui changent avec elle.
- **E03-REQ-45 — Rejeu au changement de réglage :** WHEN le mode ou l'Été change, le hub shall appliquer les valeurs de la phase en cours qui changent avec lui.
- **E03-REQ-46 — Variante absente :** IF un paramètre n'a pas de variante pour le mode, l'Été ou la présence, THEN le hub shall utiliser sa valeur de base.
- **E03-REQ-58 — Réglage manuel gardé :** IF un changement de présence, de mode ou d'Été laisse la valeur d'une action identique, THEN le hub shall ne pas commander l'équipement.
- **E03-REQ-59 — Hors gel :** WHILE le mode est Vacances et la présence Absents, le hub shall appliquer la consigne hors gel aux phases qui règlent le chauffage.
- **E03-REQ-60 — Chauffage arrêté :** IF le thermostat est arrêté hors du hub, THEN le hub shall ne pas envoyer la consigne d'un scénario et journaliser le refus.
- **E03-REQ-61 — Valeur retenue :** Le hub shall publier, pour chaque action de volet ou de chauffage, la valeur retenue pour la présence, le mode et l'Été du moment.

## Story Coverage Matrix

| Story | Chunky Vertical Slice | Requirements Covered | Binding Invariants | OKRs Moved |
| --- | --- | --- | --- | --- |
| **S1** | Connaître la phase de la journée et choisir le mode du domicile et l'Été, sans commander d'équipement | E03-REQ-01 à 18, 47 à 49 | INV-1, INV-3, INV-6, INV-11 | OKR-1 |
| **S2** | Éclairer selon la phase et la présence, premier usage du moteur de scénarios | E03-REQ-19 à 30, 50 à 57 | INV-1, INV-3, INV-6, INV-11 | OKR-1, OKR-2 |
| **S3** | Être alerté d'une ouverture oubliée | E03-REQ-30 à 34, 70 à 78 | INV-1, INV-3, INV-6, INV-11 | OKR-1 |
| **S4** | Piloter les volets et le chauffage selon la phase, le mode et la présence | E03-REQ-26, 29, 30, 35 à 38, 42 à 46, 58 à 61 | INV-1, INV-6, INV-11 | OKR-1, OKR-2 |
| **S5** | Être prévenu d'une ouverture quand la maison est vide | E03-REQ-30, 79 à 84 | INV-1, INV-11 | OKR-1 |

## Done when

- Pendant une semaine, internet coupé un jour, chaque phase commence à l'heure prévue à ±30 s (OKR-2, INV-1).
- Le bilan hebdomadaire du journal donne au moins 99 % de déclenchements à l'heure et sans erreur (OKR-2, Passable).
- Chaque script dzVents des blocs Phases, Présence et mode, Éclairage et Ouvertures est cité par un test vert (OKR-1).
- Départ, retour, passage en Vacances puis retour en Normal donnent les actions du PRD (UJ-2, UJ-3).
- Un redémarrage du hub en pleine Soirée n'envoie aucune commande.

## Boundaries

- Non-goal : déduire la présence des téléphones (E01, story 1.3) et la présence d'un invité (INV-10, E07).
- Non-goal : proposer un mode par l'IA (E10) ; envoyer les alertes par notification ou Signal (E06, E11).
- Non-goal : exécuter une règle à la fois dans Domoticz et dans NestorIA ; chaque story qui commande des équipements dit quel script est coupé.
- Touch point : volets et thermostat ; owner : epic-tydom-natif.
- Touch point : écran des modes, de l'Été et des jours fériés, et synoptique web des phases, scénarios et actions, pour suivre et activer ou désactiver un scénario ; owner : epic-application-v1.

## References

- parent — _bmad-output/initiative-nestor-ia/initiative-nestor-ia.md, sections Capabilities, Invariants
- prd — _bmad-output/initiative-nestor-ia/prd-nestor-ia/prd-nestor-ia.md, sections Parcours (UJ-1 à UJ-4, UJ-6), Décisions reportées et risques (OQ-2, 4, 11, 13, 15)
- prd — _bmad-output/initiative-nestor-ia/prd-nestor-ia/inventaire-parite.md, section Règles et scénarios à reproduire
- existant — https://github.com/vzwingma/domotique/tree/master/domoticz/scripts/dzVents

## Notes

- Decision: 2026-12-22 — pas d'epic PRD séparé : usage familial, le PRD et ses parcours suffisent (Sofia, comme pour E01).
- Decision: 2026-12-22 (VinZ & Caro) — conception de la story 1 et découpage en 4 stories validés. L'éclairage passe avant les volets, car il n'attend pas Tydom (E02) ; seule la story 4 l'attend.
- Decision: 2026-12-19 (PRD, OQ-13) — une commande manuelle ou IA tient jusqu'à la phase planifiée suivante. « Vacances prime sur Été » est remplacé le 2026-12-22.
- Open question: OQ-2, valeurs des paramètres (niveaux, consignes) : proposées dans l'arch-epic, section Story 4, à valider par VinZ & Caro. L'éclairage (story 2) est tranché le 2026-12-23.
- Decision: 2026-12-22 (VinZ & Caro) — « 23h et 23h59 le weekend pour le chauffage. et 1h pour les lumières. Et une vérification à 3h pour vérifier que tout est bien coupé ». La phase Nuit commence donc à 23 h, ou 23 h 59 les jours de repos, et règle le chauffage ; les lumières s'éteignent à 1 h et sont vérifiées à 3 h, tous les jours. Remplace les 1 h et 3 h du PRD pour la phase Nuit.
- Assumption: la vérification de 3 h porte sur les lumières et l'emporte sur une commande manuelle, comme l'extinction de 1 h (exception à OQ-13).
- Decision: 2026-12-23 (VinZ & Caro) — story 2 : un retour entre 23 h et 1 h allume les lampes du salon (E03-REQ-25), contrairement à Domoticz.
- Decision: 2026-12-23 (VinZ & Caro) — story 2 : la veilleuse de l'enfant s'éteint avec le reste, à 1 h et à 3 h. La lampe TV G. s'allume à 20 % le soir (OQ-2, éclairage).
- Decision: 2026-12-23 (VinZ & Caro) — « Si on est présents alors on éteint tout à 23h (ou 23h59) comme pour Domoticz » ; absents, l'extinction part aussi. « Si on est absent et qu'on revient présent à 00h45 par exemple, alors on allume les 2 lumières TV G et TV D (…) et quoiqu'il en soit : on éteint à 1h et enfin, on vérifie à 3h ». Précise la décision du 2026-12-22, lue à tort comme « rien avant 1 h » (E03-REQ-56).
- Decision: 2026-12-23 (VinZ & Caro) — un scénario se désactive à chaud (E03-REQ-51). « Il faudra avoir un synoptique clair dans l'IHM web, des scénarios, des phases et des actions correspondantes afin de pouvoir suivre et/ou activer/désactiver un scénario » : l'écran revient à E06, les données à la story 2 (E03-REQ-50 et 57).
- Proposal: 2026-12-23 (Sofia, REPLAN de la story 2) — E03-REQ-26 parle du prochain scénario qui vise l'équipement, car l'éclairage a ses propres heures en plus des phases. E03-REQ-27 couvre aussi les scénarios à heure fixe. E03-REQ-50 à 57 s'ajoutent.
- Proposal: 2026-12-23 — ADR-0011 : scénarios déclarés dans la configuration, et reprise des règles de Domoticz story par story. Il remplace, sur ce point, la phrase d'ADR-0006 « le hub ne porte aucune règle avant l'arrêt de Domoticz ».
- Decision: 2026-12-23 (VinZ & Caro) — chauffe-eau piloté plus tard, hors d'E03 et d'E02 (backlog de l'initiative).
- Decision: 2026-12-22 (VinZ & Caro) — les jours fériés sont calculés par le hub depuis la date de Pâques, sans appel réseau, et consultables (arch-epic, AD-3). Remplace le chargement à l'avance prévu par OQ-15.
- Decision: 2026-12-22 (VinZ & Caro) — Soirée dès le coucher du soleil en hiver, 45 min après en été, à ajuster à l'usage. Le décalage varie peu à peu entre les deux (arch-epic, AD-4). Précise OQ-4.
- Decision: 2026-12-22 (VinZ & Caro) — « Séparer Été du mode ». Le mode vaut Normal ou Vacances ; l'Été est un réglage à part, qui se cumule. Remplace « Vacances prime sur Été » (OQ-13).
- Decision: 2026-12-22 (VinZ & Caro) — une phase précède le Réveil « pour chauffer la maison en hiver, avant que les gens se lèvent », sous un autre nom que « Préparation chauffage ». Le Réveil commence à 7 h 45, ou 10 h le week-end, « pour ouvrir les volets ».
- Decision: 2026-12-22 (VinZ & Caro) — « le volet bébé s'ouvre maintenant comme les autres (contrairement à domoticz) ». E03-REQ-39 à 41, propres à ce volet, sont retirées ; leurs numéros ne sont pas réutilisés.
- Decision: 2026-12-22 (VinZ & Caro) — cette phase s'appelle « Petit matin ». La Journée commence à 10 h 20 les jours de repos, pour rester 20 minutes après le Réveil, comme en semaine.
- Decision: 2026-12-22 (VinZ & Caro) — au Réveil, « on préouvre les volets des 2 chambres », avec les règles de `Scene_1_Reveil` : Présents seulement, pas en Vacances, y compris en Été, et jamais plus bas que la position en cours (5 % dans Domoticz, valeur à fixer avec OQ-2).
- Proposal: 2026-12-23 — story 4, Vacances et Été ensemble : le niveau de l'Été l'emporte pour les volets (OQ-2). À valider.
- Idée pour plus tard (VinZ & Caro, 2026-12-22) : caler la Soirée sur la luminosité réelle, avec un capteur Zigbee.
- Decision: 2026-12-23 (VinZ & Caro) — « dans ce cas, il faudrait faire la story 3.4 avant » : la story 4 passe avant la bascule Zigbee2MQTT (E04), donc avant la story 3. La story 3 numérote à partir d'E03-REQ-62 et d'AD-26.
- Decision: 2026-12-23 (VinZ & Caro) — hors gel par une consigne de 10 °C, minimum du thermostat, « notamment en Vacances & Absents » (E03-REQ-59).
- Proposal: 2026-12-23 (Sofia, REPLAN de la story 4) — E03-REQ-44 et 45 reformulées : le hub n'applique que les valeurs qui changent, pour ne pas défaire un réglage manuel. E03-REQ-45 vaut aussi à l'activation de Vacances et de l'Été. E03-REQ-58 à 61 s'ajoutent. À valider.
- Decision: 2026-12-23 (VinZ & Caro) — story 4 : un retour pendant la Soirée applique la consigne du soir, 19 °C, comme Domoticz.
- Decision: 2026-12-23 (VinZ & Caro) — story 4 : 17 °C en simple absence ; 10 °C seulement en Vacances, maison vide.
- Decision: 2026-12-23 (VinZ & Caro) — story 4 : activer ou désactiver Vacances ou l'Été prend effet tout de suite (E03-REQ-45).
- Proposal: 2026-12-24 (Sofia, REPLAN de la story 3) — E03-REQ-31 et 32 reformulées : les délais viennent de la configuration, par ouverture. E03-REQ-70 à 78 s'ajoutent.
- Decision: 2026-12-24 (VinZ & Caro) — story 3 : balcons et fenêtre de l'enfant alertent après 15 min, avec rappels à 45 min et 2 h. La porte garde 30 s, 5 min et 30 min (OQ-15).
- Decision: 2026-12-25 (VinZ & Caro) — « A + C » : présents, seules les ouvertures oubliées préviennent ; maison vide, chaque ouverture et fermeture prévient. Le second cas devient la story 5 (E03-REQ-79), à concevoir.
- Proposal: 2026-12-24 — story 3 : `Devices_Ouvertures.lua` garde sa surveillance de la durée jusqu'aux notifications d'E06 (story 5), et son message à chaque ouverture jusqu'à la story 5 d'E03.
- Note: 2026-12-24 — la story 3 numérote à partir d'AD-40 et d'E03-REQ-70, pour ne pas croiser les conceptions menées en parallèle. Remplace AD-26 et E03-REQ-62.
- Proposal: 2026-12-25 (Sofia, REPLAN de la story 5) — E03-REQ-79 reformulée : la porte attend le retour d'un téléphone avant de signaler ; balcons et fenêtre préviennent aussitôt. E03-REQ-80 à 84 s'ajoutent.
- Decision: 2026-12-25 (VinZ & Caro) — story 5 validée : « la porte attend 5 mins avant de sonner pour limiter les latences de connexion wifi ».
