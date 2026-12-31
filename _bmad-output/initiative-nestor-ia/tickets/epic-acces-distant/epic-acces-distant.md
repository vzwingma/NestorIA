---
type: epic
title: "Les administrateurs pilotent la maison de l'extérieur, sans port ouvert"
parent: initiative-nestor-ia
covers: [E05, CAP-6, CAP-8]
okrs: [OKR-3]
invariants: [INV-1, INV-2, INV-3, INV-6, INV-7]
sources:
  - _bmad-output/initiative-nestor-ia/initiative-nestor-ia.md
  - _bmad-output/initiative-nestor-ia/prd-nestor-ia/prd-nestor-ia.md
  - docs/architecture/architecture.md
  - docs/architecture/adr/0004-hub-local-et-plan-de-controle-aws.md
  - docs/architecture/adr/0005-jetons-identite-emis-par-le-hub.md
companions:
  - arch-epic-acces-distant/arch-epic-acces-distant.md
  - arch-epic-acces-distant/contract.yaml
after: []
refined: true
risk: high
---

# Les administrateurs pilotent la maison de l'extérieur, sans port ouvert

> Validé par VinZ & Caro le 22/12/2026, avec la conception de la première story.

## Description

Le hub ouvre une connexion chiffrée vers AWS et reçoit par elle les commandes données de l'extérieur ([ADR-0004](../../../../docs/architecture/adr/0004-hub-local-et-plan-de-controle-aws.md)). Chaque administrateur se connecte avec son compte Google. À la maison, son téléphone est appairé une fois et parle au hub sans internet ([ADR-0005](../../../../docs/architecture/adr/0005-jetons-identite-emis-par-le-hub.md)). L'historique des mesures est gardé dans le cloud.

## Outcome

Les deux administrateurs commandent et consultent la maison d'où qu'ils soient, en moins d'une seconde au 95e centile (OKR-3, Bien), sans port ouvert sur la Freebox.

## OKRs

| ID | Measure | Baseline | Passable | Good | Excellent | How Measured | Owning Stories |
| --- | --- | --- | --- | --- | --- | --- | --- |
| OKR-3 | Délai appui → action à distance (p95) | Non mesuré | < 2 s | < 1 s | < 500 ms | Délai de chaque commande relevé par l'API distante, 100 commandes à la recette, puis relevé mensuel | S1 |

Contre-mesure : coût AWS et IA ≤ 5 € par mois pour toute l'initiative ; cet epic vise moins de 0,50 €.

## Invariants

- **INV-1 — Local d'abord :** Le hub shall exécuter chaque commande locale, chaque règle et chaque scénario sans accès à internet.
- **INV-2 — Aucun port entrant :** Le domicile shall n'exposer aucun port entrant sur internet.
- **INV-3 — Identité obligatoire :** IF une requête arrive au hub ou au cloud sans identité valide, THEN NestorIA shall refuser la requête.
- **INV-6 — Journal complet :** Le hub shall journaliser chaque commande avec son auteur, son origine et sa nature (humain ou IA).
- **INV-7 — Déploiement industrialisé :** Le hub shall exécuter uniquement des versions construites, testées et signées par la CI.

## Requirements

Commande à distance :

- **E05-REQ-01 — Commande distante :** WHEN un administrateur identifié commande une lumière par l'API distante, le hub shall exécuter la commande.
- **E05-REQ-02 — Résultat confirmé :** WHEN le hub a traité une commande distante, l'API distante shall renvoyer le résultat et l'état confirmé par l'équipement.
- **E05-REQ-03 — Connexion sortante :** Le hub shall joindre AWS par une connexion sortante chiffrée, authentifiée par un certificat qui lui est propre.
- **E05-REQ-04 — Reconnexion :** WHEN AWS redevient joignable, le hub shall rétablir sa connexion sans être redémarré.
- **E05-REQ-05 — Requête sans identité :** IF une requête arrive sans jeton d'accès valide, THEN l'API distante shall la refuser.
- **E05-REQ-06 — Compte sans droit :** IF le compte n'est pas administrateur, THEN l'API distante shall refuser la commande.
- **E05-REQ-07 — Hub hors ligne :** IF le hub n'est pas connecté à AWS, THEN l'API distante shall refuser la commande avec le motif « hub_injoignable ».
- **E05-REQ-08 — Commande périmée :** IF une commande distante atteint le hub après son échéance, THEN le hub shall la refuser sans l'exécuter.
- **E05-REQ-09 — Périmètre distant :** IF une commande distante vise un équipement hors du périmètre distant, THEN le hub shall la refuser.
- **E05-REQ-10 — Journal distant :** WHEN le hub traite une commande distante, le hub shall la journaliser avec son auteur et l'origine « distante ».
- **E05-REQ-11 — AWS absent :** WHILE AWS est injoignable, le hub shall exécuter les commandes locales.
- **E05-REQ-12 — Vie privée :** NestorIA shall n'envoyer à AWS aucun jeton du hub, numéro de téléphone ni adresse MAC.
- **E05-REQ-13 (OKR-3) — Latence distante :** WHEN l'API distante répond à une commande, l'API distante shall enregistrer le délai total et le délai du hub.
- **E05-REQ-14 — Débit limité :** IF les requêtes dépassent le débit autorisé, THEN l'API distante shall refuser les requêtes en trop.
- **E05-REQ-15 — Alerte de coût :** IF le coût AWS mensuel prévu dépasse le seuil fixé, THEN AWS shall prévenir les administrateurs par courriel.
- **E05-REQ-16 — Infrastructure déclarée :** Le dépôt shall décrire chaque ressource AWS de l'accès distant.
- **E05-REQ-17 — Déploiement sans clé :** WHEN une fusion sur `main` change la partie AWS, la CI shall la déployer avec le hub, sans clé AWS permanente.
- **E05-REQ-18 — État de la liaison :** Le hub shall publier l'état de sa liaison avec AWS comme mesure technique.
- **E05-REQ-19 — Liaison perdue :** IF la liaison avec AWS reste coupée alors qu'internet fonctionne, THEN le hub shall ouvrir une alerte.

Comptes :

- **E05-REQ-20 — Connexion Google :** WHEN un administrateur se connecte avec son compte Google, NestorIA shall lui donner accès sans mot de passe propre à NestorIA.
- **E05-REQ-21 — Compte Google inconnu :** IF un compte Google non déclaré se connecte, THEN NestorIA shall lui refuser tout accès.
- **E05-REQ-22 — Même personne :** Le journal shall montrer le même auteur quel que soit le moyen de connexion et le lieu de la commande.

Toute la maison à distance :

- **E05-REQ-23 — État distant :** WHEN un administrateur consulte la maison à distance, l'API distante shall renvoyer l'état des équipements, des groupes et des mesures.
- **E05-REQ-24 — Alertes distantes :** WHEN un administrateur consulte les alertes à distance, l'API distante shall renvoyer les alertes du hub.
- **E05-REQ-25 — Groupes à distance :** WHEN un administrateur commande un groupe à distance, le hub shall appliquer la commande à chaque membre du périmètre distant.
- **E05-REQ-39 — État des services AWS :** Le hub shall publier l'état de l'API distante et de la connexion aux comptes comme mesures techniques.
- **E05-REQ-40 — Service AWS en panne :** IF l'API distante ou la connexion aux comptes est en panne alors que la liaison avec AWS fonctionne, THEN le hub shall ouvrir une alerte.
- **E05-REQ-43 — Hub trop ancien :** IF le hub ne sait pas traiter une demande distante, THEN l'API distante shall répondre « hub_a_mettre_a_jour » sans rien exécuter.

Téléphones à la maison :

- **E05-REQ-26 — Appairage en ligne :** WHEN un administrateur connecté appaire son téléphone sur le Wi-Fi de la maison, le hub shall lui délivrer un jeton d'appareil.
- **E05-REQ-27 — Appairage hors ligne :** WHEN un nouveau téléphone présente un code d'appairage valide, le hub shall lui délivrer un jeton d'appareil sans internet.
- **E05-REQ-28 — Code périmé :** IF un code d'appairage a déjà servi ou a plus de 5 minutes, THEN le hub shall le refuser.
- **E05-REQ-29 — Chiffrement local :** Le hub shall servir son API locale en HTTPS avec un certificat signé par l'autorité privée NestorIA.
- **E05-REQ-30 — Renouvellement :** WHEN un téléphone appairé se connecte à moins de 30 jours de l'expiration, le hub shall renouveler son jeton.
- **E05-REQ-31 — Heure incertaine :** WHILE l'horloge n'est pas synchronisée, le hub shall refuser d'émettre un jeton ou un code d'appairage.
- **E05-REQ-41 — Code demandé depuis un écran :** WHEN un administrateur ajoute un téléphone depuis l'interface web ou la tablette, le hub shall fournir le code d'appairage à afficher en QR code.
- **E05-REQ-42 — Compte Google associé :** WHEN un administrateur associe un compte Google après l'appairage, NestorIA shall lui ouvrir l'accès distant sous la même identité.
- **E05-REQ-50 — Personne du téléphone :** WHEN un administrateur demande un code pour une personne, le hub shall donner au téléphone les droits de cette personne.
- **E05-REQ-51 — Jeton jamais en clair :** IF le jeton d'un téléphone arrive en HTTP, THEN le hub shall refuser la requête.
- **E05-REQ-52 — Renouvellement interrompu :** IF la réponse d'un renouvellement se perd, THEN le hub shall continuer d'accepter le téléphone.
- **E05-REQ-53 — Compte sans profil :** IF un compte sans profil ni association commande à distance, THEN le hub shall refuser la requête.
- **E05-REQ-54 — Liste des appareils :** WHEN un administrateur consulte les appareils, le hub shall donner leur personne, leur état et leur dernier usage.

Révocation :

- **E05-REQ-32 — Révocation locale :** WHEN un administrateur révoque un téléphone en local, le hub shall refuser aussitôt ses requêtes.
- **E05-REQ-33 — Révocation distante :** WHEN un administrateur révoque un téléphone à distance, le hub shall appliquer la révocation aussitôt.
- **E05-REQ-34 — Compte désactivé :** WHEN un compte est désactivé, le hub shall révoquer tous ses téléphones.
- **E05-REQ-35 — Jeton rejoué :** IF un ancien jeton renouvelé est présenté, THEN le hub shall révoquer le téléphone et ouvrir une alerte.
- **E05-REQ-60 — Accès distant du téléphone :** WHEN un administrateur révoque un téléphone, le hub shall refuser aussi ses requêtes distantes, dès la suivante.
- **E05-REQ-61 — Sessions visibles :** WHEN un administrateur demande les accès, le hub shall lister les sessions distantes, avec leur personne, leur téléphone ou repère et leur dernier passage.
- **E05-REQ-62 — Session fermée :** WHEN un administrateur ferme une session distante, le hub shall la refuser sans toucher aux autres.
- **E05-REQ-63 — Notifications coupées :** WHEN un téléphone est révoqué, le hub shall ne plus lui envoyer de notification.
- **E05-REQ-64 — Révocation, hub hors ligne :** IF le hub n'est pas connecté à AWS, THEN l'API distante shall répondre « hub_injoignable » sans annoncer la révocation.
- **E05-REQ-65 — Accès rouvert :** WHEN un administrateur rouvre l'accès d'une personne suspendue, le hub shall accepter ses nouvelles connexions, sans rendre les anciennes.
- **E05-REQ-66 — Journal des révocations :** Le hub shall journaliser chaque révocation, fermeture, suspension et réouverture avec son auteur, et une fois par heure au plus les requêtes d'un accès révoqué.

Historique :

- **E05-REQ-36 — Historique conservé :** WHEN une mesure change, NestorIA shall la conserver dans l'historique du cloud.
- **E05-REQ-37 — Historique consultable :** WHEN un habitant demande une période, à la maison ou à distance, le hub shall renvoyer les mesures de cette période.
- **E05-REQ-38 — Coupure rattrapée :** WHEN internet revient, le hub shall envoyer les mesures relevées pendant la coupure.
- **E05-REQ-70 — Trou visible :** IF aucune mesure n'est connue sur un intervalle, THEN NestorIA shall le signaler comme sans donnée.
- **E05-REQ-71 — Résumé par intervalle :** WHEN un habitant demande une période, NestorIA shall renvoyer la moyenne, le minimum et le maximum de chaque intervalle.
- **E05-REQ-72 — Droits de lecture :** IF un invité demande l'historique, ou un utilisateur celui des mesures techniques, THEN le hub shall refuser la demande.
- **E05-REQ-73 — Équipement muet :** WHEN un équipement devient injoignable, le hub shall marquer sa mesure comme inconnue à partir de cette heure.
- **E05-REQ-74 — Envoi sans doublon :** WHEN le hub renvoie une mesure déjà conservée, NestorIA shall n'en garder qu'une.
- **E05-REQ-75 — Durée de conservation :** WHEN une mesure atteint 5 ans, NestorIA shall l'effacer.
- **E05-REQ-76 — Historique injoignable :** IF la base de l'historique est injoignable, THEN le hub shall refuser la lecture avec le motif « historique_injoignable ».
- **E05-REQ-77 — Retard signalé :** IF des mesures attendent depuis 24 heures alors qu'internet fonctionne, THEN le hub shall ouvrir une alerte.

Présence et personnes (story 7, proposées) :

- **E05-REQ-80 — Téléphones comptés :** WHEN un téléphone est appairé, NestorIA shall le compter dans la présence sans réglage.
- **E05-REQ-81 — Adresses protégées :** NestorIA shall ne garder des adresses MAC qu'une empreinte à clé.
- **E05-REQ-82 — Absence sûre :** IF un profil adulte n'a aucun téléphone reconnu, THEN le hub shall ne pas déclarer la maison « Absents ».
- **E05-REQ-83 — Adresse affichée :** WHERE l'adresse Google d'une personne est connue, l'application shall l'afficher à la place de l'alias de son profil, pour un administrateur.

## Story Coverage Matrix

| Story | Chunky Vertical Slice | Requirements Covered | Binding Invariants | OKRs Moved |
| --- | --- | --- | --- | --- |
| **S1** | Commander une lumière à distance, de l'API AWS à l'ampoule et retour, avec un premier compte administrateur | E05-REQ-01 à 19 | INV-1, INV-2, INV-3, INV-6, INV-7 | OKR-3 |
| **S2** | Se connecter avec son compte Google, pour les deux administrateurs | E05-REQ-20 à 22 | INV-3, INV-6 | — |
| **S3** | Consulter et piloter toute la maison à distance | E05-REQ-23 à 25, 39, 40, 43 | INV-1, INV-3, INV-6 | OKR-3 |
| **S4** | Appairer un téléphone au hub, en local et en HTTPS | E05-REQ-26 à 31, 41, 42, 50 à 54 | INV-1, INV-3, INV-6 | — |
| **S5** | Révoquer un téléphone perdu, même de loin | E05-REQ-32 à 35, 60 à 66 | INV-3, INV-6 | — |
| **S6** | Conserver l'historique des mesures dans le cloud | E05-REQ-36 à 38, 70 à 77 | INV-1, INV-3 | — |

## Done when

- Depuis le réseau mobile, 100 commandes d'une vraie lumière sont confirmées avec un p95 < 1 s (OKR-3, Bien) ; le journal du hub montre l'auteur et l'origine « distante ».
- Les deux administrateurs se connectent avec leur compte Google ; un autre compte Google n'obtient rien (INV-3).
- Internet coupé, un téléphone appairé pilote la maison en HTTPS (INV-1) ; révoqué, il est refusé.
- Un scan externe de la Freebox ne montre aucun port ouvert par NestorIA (INV-2).
- La facture AWS d'un mois complet reste sous 0,50 € pour cet epic.
- L'historique d'une semaine, coupure d'internet comprise, se relit sans trou.

## Boundaries

- Non-goal : écrans et notifications push ; owner: epic-application-v1. D'ici là, l'accès distant se vérifie avec Bruno.
- Non-goal : agent IA et Signal, qui réutiliseront le canal distant ; owner: epic-assistant-ia, epic-signal.
- Non-goal : fermeture du port ouvert aujourd'hui pour Domoticz ; owner: epic-exploitation-arret-domoticz.
- Touch point : pass invité, vérifié par le cloud avec la clé publique du hub ; owner: epic-pass-invite.
- Touch point : volets et thermostats à distance, une fois pilotés par le hub ; owner: epic-tydom-natif.
- Touch point : affichage des graphes d'historique ; owner: epic-application-v1.

## References

- parent — _bmad-output/initiative-nestor-ia/initiative-nestor-ia.md, sections Capabilities, Invariants
- prd — _bmad-output/initiative-nestor-ia/prd-nestor-ia/prd-nestor-ia.md, sections Carte des epics, Décisions reportées et risques (OQ-7, 8, 10, 16)
- architecture — docs/architecture/architecture.md, sections 4 et 7
- adr — docs/architecture/adr/0004-hub-local-et-plan-de-controle-aws.md
- adr — docs/architecture/adr/0005-jetons-identite-emis-par-le-hub.md
- conception — _bmad-output/initiative-nestor-ia/tickets/epic-acces-distant/arch-epic-acces-distant/arch-epic-acces-distant.md

## Notes

- Decision: 2026-12-19 (VinZ & Caro) — se connecter avec son compte Google à l'application mobile et web ; rattaché à cet epic.
- Assumption: découpage en six stories et leur ordre, proposés par Sofia et validés par VinZ & Caro le 22/12/2026 ; connexion Google en story 2. S1 prouve le chemin le plus risqué : la liaison AWS et le délai.
- Assumption: Google arrive en S2 et non en S1. S1 a déjà deux étapes humaines sur AWS ; S2 ajoute celles de Google sans toucher à la liaison avec le hub.
- Decision: 2026-12-23 (VinZ & Caro) — l'appairage doit être ergonomique : l'interface web ou la tablette affiche un QR code, puis propose d'associer un compte Google pour l'accès distant (E05-REQ-41, 42, story 4).
- Decision: 2026-12-23 (VinZ & Caro) — le second compte administrateur n'est pas créé à la main en story 2 : la story 4 l'enrôle par QR code et connexion Google. À sa conception, revoir le rattachement manuel (AD-13).
- Decision: partage avec E06 — S4 livre le code, son état, les routes du hub et du cloud, et l'association du compte Google ; les écrans, le parcours et les textes sont dans la story 4 d'E06, construite après.
- Decision: 2026-12-25 (VinZ & Caro) — conception de S4 validée, compte Google associé depuis le téléphone (AD-50 à AD-57, ADR-0023). Elle répond aux questions laissées ici : association du compte Google, code demandé à distance, état du code, tablette partagée.
- Decision: 2026-12-25 (VinZ & Caro) — conception de S5 validée : E05-REQ-33 ne garde plus la révocation demandée quand la maison est hors ligne (E05-REQ-64, AD-66), et E05-REQ-60 à 66 s'ajoutent.
- Assumption: S2 à S6 restent des entrées courtes. Chacune reçoit sa fiche et sa conception avant d'être construite.
- Assumption: S1 à S3 n'attendent aucune autre story d'E01 à l'état planifié. S6 profite des mesures de la supervision (1.4) si elles existent.
- Parked: reports d'E01 vers E05 (décision du 20/12/2026). Repris ici : jetons sans révocation (S5), API locale en HTTP (S4). Proposés ailleurs : authentification de Mosquitto, retiré du Pi jusqu'à la bascule Zigbee (E04) ; rotation du journal, avec son déplacement (E12) ; images publiées identiques aux images testées, fusion automatique Dependabot et sonde de santé (E12) ; rôle `enfant` sans effet, avec les écrans (E06). À valider.
- Decision: 2026-12-22 (VinZ & Caro) — les noms d'équipements et de pièces peuvent passer par AWS, ce qui précise OQ-16 du PRD : l'interdiction vise les noms de personnes. S1 n'en envoie aucun ; S3 en a besoin pour afficher la maison.
- Decision: 2026-12-22 (VinZ & Caro) — la partie AWS se déploie avec le hub, à chaque fusion sur `main`, seulement si elle a changé, sans tag ni approbation. Remplace le déploiement par tag envisagé le même jour.
- Decision: 2026-12-22 (VinZ & Caro) — les services AWS au-delà de la liaison sont suivis en S3 (E05-REQ-39, 40) ; S1 ne change pas. Ils rejoignent la supervision technique commune et son synoptique (E01 AD-42).
- Decision: 2026-12-24 (VinZ & Caro) — travail à distance, Pi inaccessible de l'extérieur ; priorité aux applications mobile et web, donc à S3.
- Decision: 2026-12-24 (VinZ & Caro) — conception de S3 validée : l'API locale est relayée à distance (AD-19, ADR-0015), en trois étapes dont une seule met à jour le hub pendant l'absence (AD-24). E05-REQ-43 ajoutée.
- Decision: 2026-12-25 (VinZ & Caro) — conception de S6 validée (AD-70 à AD-78, ADR-0025) : historique écrit et lu par le hub, gardé 5 ans dans MongoDB Atlas (choix de VinZ & Caro du 25/12/2026). E05-REQ-70 à 77 ajoutées, E05-REQ-37 élargie à tout habitant.
