# Graph Report - nestoria  (2026-12-22)

## Corpus Check
- 205 files · ~178,317 words
- Verdict: corpus is large enough that graph structure adds value.
- Unclassified: 54 file(s) not represented in the graph (top: .bru 39, (none) 7, .toml 5)
- WARNING: 54 of 259 files seen (21%) have no supported extractor and are missing from this graph entirely. It may look complete while representing only part of the codebase.

## Summary
- 1985 nodes · 6538 edges · 97 communities (89 shown, 8 thin omitted)
- Extraction: 84% EXTRACTED · 16% INFERRED · 0% AMBIGUOUS · INFERRED: 1018 edges (avg confidence: 0.85)
- Token cost: 415,041 input · 0 output

## Graph Freshness
- Built from commit: `3dd86e1e`
- Run `git rev-parse HEAD` and compare to check if the graph is stale.
- Run `graphify update .` after code changes (no API cost).

## Community Hubs (Navigation)
- harnais_test.go
- perimetre
- Serveur
- Charger
- fusionner
- API locale du hub
- Journal
- Conception technique de l'epic E02 : Tydom natif
- e2e
- mesure_latence_domoticz.py
- with
- updates
- Adaptateur
- overrides
- log/slog.Logger
- eq
- NestorIA : cahier des besoins (PRD)
- equipements
- Story 3 : Connaître la présence et la connexion par la Freebox
- steps
- nouvelleMaison
- Déploiement du hub sur le Raspberry Pi
- hub.yml
- deconz/deconz_test.go
- equipements
- E05 : Accès distant sécurisé
- time.Duration
- environment
- AGENTS.md : consignes du projet NestorIA
- Calendrier
- publication
- Simulateur
- story-piloter-des-groupes-natifs-plan.md
- groupes
- groupes
- nouveauBanc
- Epic E01 : Le hub pilote en local des équipements simulés et la Freebox
- servir
- tests
- pieces
- NAS
- story-fiabiliser-la-confirmation-des-commandes-deconz-plan.md
- Exigences : équipements Zigbee réels par deCONZ (E01-REQ-35, 36, 38, 39, 51, 52)
- forcer
- demarrerSurveillance
- soleil.go
- parcours.sh
- github.com/vzwingma/NestorIA/composants/hub
- Moteur
- plan-1-5-corrections-revue.md
- TestCoupureEtRetourDuBroker
- Adaptateur
- Sauvegarde
- story-connaitre-la-presence-et-la-connexion-par-la-freebox-plan.md
- Conception technique de l'epic E05 : accès distant
- testing.T
- deconz
- sim
- services
- freebox
- tests
- Capacite
- story-connaitre-la-phase-de-la-journee-et-le-mode-du-domicile-plan.md
- mesures
- mesures
- nas
- time.Time
- Fiabiliser la confirmation des commandes deCONZ
- Releveur
- demarrer
- Erreur
- nouveauBanc
- Instantane
- zigbee
- zigbee
- Moniteur
- Client
- La maison suit la journée, le mode et la présence
- Le hub pilote les volets et le chauffage par la box Tydom
- story-fiabiliser-la-confirmation-des-commandes-deconz-plan.md
- phases
- phases
- arch-epic-tydom-natif.md
- Connaître la phase de la journée et le mode du domicile
- Piloter les volets par Tydom
- Epic E01 : Le hub pilote en local des équipements simulés et la Freebox
- Generer
- Les administrateurs pilotent la maison de l'extérieur, sans port ouvert
- demarrerSurveillance
- story-fiabiliser-le-pilotage-local-du-hub-plan.md
- Diffuser
- Commander une lumière à distance
- ADR-0009 : Commandes distantes par message direct IoT Core

## God Nodes (most connected - your core abstractions)
1. `Serveur` - 47 edges
2. `Adaptateur` - 44 edges
3. `appeler()` - 40 edges
4. `demarrerSurveillance()` - 37 edges
5. `Charger()` - 37 edges
6. `Capacite` - 35 edges
7. `Equipement` - 33 edges
8. `with` - 31 edges
9. `Revendications` - 30 edges
10. `Adaptateur` - 29 edges

## Surprising Connections (you probably didn't know these)
- `Vérification de conception` --references--> `demarrerPasserelles()`  [INFERRED]
  _bmad-output/initiative-nestor-ia/plan-1-5-corrections-revue.md → composants/hub/cmd/nestor-ia-hub/main.go
- `Vérification de conception` --references--> `demarrerPasserelles()`  [INFERRED]
  _bmad-output/initiative-nestor-ia/tickets/epic-socle-du-hub/tickets/story-fiabiliser-la-confirmation-des-commandes-deconz-plan.md → composants/hub/cmd/nestor-ia-hub/main.go
- `Design Notes` --references--> `Valeur`  [INFERRED]
  _bmad-output/initiative-nestor-ia/tickets/epic-scenarios-mode-presence/tickets/story-connaitre-la-phase-de-la-journee-et-le-mode-du-domicile-plan.md → composants/hub/internal/etats/etats.go
- `AD-8 — Statuts : une forme commune, compatible avec la story 1.4` --references--> `Statut`  [INFERRED]
  _bmad-output/initiative-nestor-ia/tickets/epic-scenarios-mode-presence/arch-epic-scenarios-mode-presence/arch-epic-scenarios-mode-presence.md → composants/hub/internal/modele/statut.go
- `Codebase grounding` --references--> `Statut`  [INFERRED]
  _bmad-output/initiative-nestor-ia/tickets/epic-scenarios-mode-presence/arch-epic-scenarios-mode-presence/arch-epic-scenarios-mode-presence.md → composants/hub/internal/modele/statut.go

## Import Cycles
- None detected.

## Hyperedges (group relationships)
- **Identité locale hors ligne du hub** — docs_architecture_adr_0005_jetons_identite_emis_par_le_hub_clé_ed25519_du_hub, docs_architecture_adr_0005_jetons_identite_emis_par_le_hub_appairage, docs_architecture_adr_0005_jetons_identite_emis_par_le_hub_jeton_d_appareil, docs_architecture_adr_0005_jetons_identite_emis_par_le_hub_registre_des_appareils, docs_architecture_adr_0005_jetons_identite_emis_par_le_hub_révocation, docs_architecture_adr_0005_jetons_identite_emis_par_le_hub_borne_basse_de_l_heure [EXTRACTED 1.00]
- **Pilotage deCONZ derrière une interface de passerelle** — bmad_output_initiative_nestor_ia_tickets_epic_socle_du_hub_arch_epic_socle_du_hub_arch_epic_socle_du_hub_ad_1, bmad_output_initiative_nestor_ia_tickets_epic_socle_du_hub_arch_epic_socle_du_hub_arch_epic_socle_du_hub_ad_3, bmad_output_initiative_nestor_ia_tickets_epic_socle_du_hub_arch_epic_socle_du_hub_arch_epic_socle_du_hub_ad_4, bmad_output_initiative_nestor_ia_tickets_epic_socle_du_hub_arch_epic_socle_du_hub_arch_epic_socle_du_hub_ad_10, api_pilote, pilotage_multi, deconz_adaptateur [EXTRACTED 1.00]
- **Transition Zigbee de deCONZ vers Zigbee2MQTT** — docs_architecture_adr_0006_deconz_transitoire_deconz, docs_architecture_adr_0006_deconz_transitoire_adaptateur_deconz, docs_architecture_adr_0002_zigbee2mqtt_bascule_unique_bascule_unique, docs_architecture_adr_0002_zigbee2mqtt_bascule_unique_zigbee2mqtt, docs_architecture_adr_0002_zigbee2mqtt_bascule_unique_retour_arrière_deconz, docs_architecture_adr_0002_zigbee2mqtt_bascule_unique_conbee_iii [EXTRACTED 1.00]
- **Transition Zigbee : deCONZ, bascule Zigbee2MQTT et repli** — bmad_output_initiative_nestor_ia_prd_nestor_ia_prd_nestor_ia_oq_9, bmad_output_initiative_nestor_ia_prd_nestor_ia_prd_nestor_ia_e04, bmad_output_initiative_nestor_ia_prd_nestor_ia_prd_nestor_ia_deconz, bmad_output_initiative_nestor_ia_prd_nestor_ia_prd_nestor_ia_zigbee2mqtt, bmad_output_initiative_nestor_ia_tickets_epic_socle_du_hub_tickets_story_piloter_les_vrais_equipements_zigbee_par_deconz [EXTRACTED 1.00]
- **Garde-fous de l'IA** — bmad_output_initiative_nestor_ia_prd_nestor_ia_prd_nestor_ia_inv_4, bmad_output_initiative_nestor_ia_prd_nestor_ia_prd_nestor_ia_inv_5, bmad_output_initiative_nestor_ia_prd_nestor_ia_prd_nestor_ia_inv_11, bmad_output_initiative_nestor_ia_prd_nestor_ia_prd_nestor_ia_e09, bmad_output_initiative_nestor_ia_prd_nestor_ia_prd_nestor_ia_e10 [INFERRED 0.85]

## Communities (97 total, 8 thin omitted)

### Community 0 - "harnais_test.go"
Cohesion: 0.09
Nodes (8): cleRecu, demandeValeur, fichierEquipements, fichierGroupes, fichierMesures, fichierPieces, refusCommandeDeconz, Erreur

### Community 1 - "perimetre"
Cohesion: 0.33
Nodes (6): perimetre, publier, if, name, outputs, runs-on

### Community 2 - "Serveur"
Cohesion: 0.07
Nodes (42): demandeCommande, Route, Sauvegarde, Serveur, vueGroupe, vueMesure, vuePiece, vueResultat (+34 more)

### Community 3 - "Charger"
Cohesion: 0.05
Nodes (56): Boundaries & Constraints, Code Map, Implementation Notes, Intent, Tasks & Acceptance, Verification, Vérification de conception, Étapes humaines (+48 more)

### Community 4 - "fusionner"
Cohesion: 0.06
Nodes (36): BRANCHE, GH_TOKEN, PR, SHA, concurrency, if, name, permissions (+28 more)

### Community 5 - "API locale du hub"
Cohesion: 0.13
Nodes (20): AGENTS.md : consignes du projet NestorIA, Méthode BMAD, CLAUDE.md : règles Graphify, Graphify, Hub NestorIA (README), Adaptateur Zigbee2MQTT, Faux deCONZ, Simulateur Zigbee2MQTT (+12 more)

### Community 6 - "Journal"
Cohesion: 0.24
Nodes (13): finitSansSaut(), Ouvrir(), TestFichierEtRelecture(), tronquer(), actions(), ouvrir(), TestEntreeEnEchecEcriteALaFermeture(), TestEntreeEnEchecReecrite() (+5 more)

### Community 7 - "Conception technique de l'epic E02 : Tydom natif"
Cohesion: 0.08
Nodes (26): AD-10 — Supervision commune, dans les deux ordres de build, AD-11 — Box traitée comme non sûre, AD-1 — Adaptateur natif, essayé d'abord sur la vraie box, AD-2 — Chiffrement ancien enfermé dans un relais, AD-3 — Box en lecture et position seulement, AD-4 — Accès saisi une fois, chiffré, AD-5 — Réponse dès que la box accepte, AD-6 — Fin du mouvement (+18 more)

### Community 8 - "e2e"
Cohesion: 0.40
Nodes (5): if, name, needs, runs-on, e2e

### Community 9 - "mesure_latence_domoticz.py"
Cohesion: 0.16
Nodes (8): appel(), etat(), main(), commander(), main(), p95(), hote_local(), _hote_local()

### Community 10 - "with"
Cohesion: 0.07
Nodes (27): with, build-args, cache, cache-dependency-path, check-latest, context, exit-code, fetch-depth (+19 more)

### Community 11 - "updates"
Cohesion: 0.08
Nodes (24): update-types, prefix, update-types, update-types, actions-mineures, docker-mineures, go-mineures, npm-mineures (+16 more)

### Community 12 - "Adaptateur"
Cohesion: 0.05
Nodes (36): premiereErreur(), succesDeconz(), adresseDe(), heureDeconz(), ignoree(), joignable(), rattachee(), satisfait() (+28 more)

### Community 13 - "overrides"
Cohesion: 0.07
Nodes (22): @playwright/test, @usebruno/cli, description, devDependencies, @playwright/test@1.66.1, @usebruno/cli@4.4.0, name, overrides (+14 more)

### Community 14 - "log/slog.Logger"
Cohesion: 0.13
Nodes (15): demarrerPasserelles(), servirJusquALArret(), Nouveau(), TestOptionsInvalides(), TestRestaurer(), demarrerDeconz(), Pilote, Options (+7 more)

### Community 15 - "eq"
Cohesion: 0.14
Nodes (24): depuisDeconz(), TestConversions(), versDeconz(), versLuminosite(), versNiveau(), equipement(), CapacitesDe(), TestCapacitesParType() (+16 more)

### Community 16 - "NestorIA : cahier des besoins (PRD)"
Cohesion: 0.10
Nodes (34): Initiative : NestorIA remplace Domoticz sans regret, Mémoire de l'initiative NestorIA (.memlog), NestorIA : cahier des besoins (PRD), OQ-10 : Identité hors ligne, ADR-0001 : Go pour le hub et les services cloud, Go, Rust (alternative écartée), TypeScript (React Native / Expo) (+26 more)

### Community 17 - "equipements"
Cohesion: 0.20
Nodes (10): equipements, alias, id, murale, nom, pieceId, protocole, type (+2 more)

### Community 18 - "Story 3 : Connaître la présence et la connexion par la Freebox"
Cohesion: 0.24
Nodes (8): Alerte, Freebox OS, OQ-11 : Présence fiable, Présence (Présents / Absents), UJ-2 : Départ et retour, UJ-5 : Panne d'un équipement, Exigences : Freebox et présence (E01-REQ-16 à 24, 49, 50, 54), Story 3 : Connaître la présence et la connexion par la Freebox

### Community 19 - "steps"
Cohesion: 0.21
Nodes (17): steps, FORCER, HUB, NESTOR_IA_BIN_TESTS, PILE, SONAR_TOKEN, steps, steps (+9 more)

### Community 20 - "nouvelleMaison"
Cohesion: 0.29
Nodes (13): nouvelleMaison(), TestAnneeEntiere(), TestChangementDHeure(), TestDecalageSoiree(), TestEtePasDeRetourEnArriereScene2bLua(), TestHorlogeNonSynchronisee(), TestJourneeAussitotScene2aLua(), TestJoursDeReposJoursFeriesAPILua() (+5 more)

### Community 21 - "Déploiement du hub sur le Raspberry Pi"
Cohesion: 0.07
Nodes (35): NESTOR_IA_CHIFFREMENT_CLE, NESTOR_IA_DECONZ_CLE, NESTOR_IA_DECONZ_URL, NESTOR_IA_FREEBOX_URL, NESTOR_IA_HUB_ID, NESTOR_IA_POS_LONG_LAT, NESTOR_IA_SAUVEGARDE_EMPREINTE, NESTOR_IA_SAUVEGARDE_MOT_DE_PASSE (+27 more)

### Community 22 - "hub.yml"
Cohesion: 0.14
Nodes (13): concurrency, cancel-in-progress, group, env, CHEMINS_PUBLICATION, IMAGE_HUB, jobs, qualite (+5 more)

### Community 23 - "deconz/deconz_test.go"
Cohesion: 0.09
Nodes (56): attendreArret(), env(), fauxDeconz(), fauxNas(), main(), simulateurZ2M(), attendre(), commanderEnFond() (+48 more)

### Community 24 - "equipements"
Cohesion: 0.17
Nodes (11): nom, uniqueid, equipements, adresse, alias, id, murale, nom (+3 more)

### Community 25 - "E05 : Accès distant sécurisé"
Cohesion: 0.16
Nodes (18): CAP-10 : Messagerie Signal, CAP-4 : Scénarios et règles, CAP-6 : Accès distant et identités, CAP-8 : Historique et énergie, CAP-9 : Assistant IA, E03 : Scénarios, mode et présence, E05 : Accès distant sécurisé, E06 : Application v1 (+10 more)

### Community 26 - "time.Duration"
Cohesion: 0.22
Nodes (3): attendreAbonnement(), clientAbonnement, jetonAbonnement

### Community 27 - "environment"
Cohesion: 0.13
Nodes (19): CI, NESTOR_IA_BIN, NESTOR_IA_BROKER, NESTOR_IA_CHIFFREMENT_CLE, NESTOR_IA_CONFIG, NESTOR_IA_DECONZ_URL, NESTOR_IA_DONNEES, NESTOR_IA_FREEBOX_PERIODE (+11 more)

### Community 28 - "AGENTS.md : consignes du projet NestorIA"
Cohesion: 0.29
Nodes (6): configs, mosquitto, content, internal, networks, nestor-ia

### Community 29 - "Calendrier"
Cohesion: 0.21
Nodes (12): lireHeure(), lirePhase(), lireSoiree(), TestPhasesDuDepot(), calendrierMaison(), fichierPhases, phaseYAML, Calendrier (+4 more)

### Community 30 - "publication"
Cohesion: 0.22
Nodes (9): publication, permissions, contents, id-token, if, name, needs, permissions (+1 more)

### Community 31 - "Simulateur"
Cohesion: 0.30
Nodes (6): arrondi(), borne(), Demarrer(), appareil, Equipement, Simulateur

### Community 33 - "story-piloter-des-groupes-natifs-plan.md"
Cohesion: 0.22
Nodes (8): Boundaries & Constraints, I/O & Edge-Case Matrix, Implementation Notes, Intent, Plan Change Log, Review Triage Log, Tasks & Acceptance, Verification

### Community 34 - "groupes"
Cohesion: 0.25
Nodes (7): groupes, alias, famille, id, membres, nom, pieceId

### Community 35 - "groupes"
Cohesion: 0.25
Nodes (7): groupes, alias, famille, id, membres, nom, pieceId

### Community 36 - "nouveauBanc"
Cohesion: 0.23
Nodes (8): nouveauBanc(), TestCertificatEtReglages(), TestRestauration(), TestSauvegardeEnEchec(), TestSauvegardeQuotidienne(), Lire(), TestCleInvalide(), banc

### Community 37 - "Epic E01 : Le hub pilote en local des équipements simulés et la Freebox"
Cohesion: 0.09
Nodes (30): Script dzVents global_data.lua, deCONZ, OQ-9 : Retour arrière de la bascule Zigbee par deCONZ, Conception technique de l'epic E01 : socle du hub, Story 5 : Piloter les vrais équipements Zigbee par deCONZ, Plan de build de la story 5 : équipements Zigbee par deCONZ, TestValiderAdresse(), ValiderAdresse() (+22 more)

### Community 38 - "servir"
Cohesion: 0.19
Nodes (20): drapeaux(), emettreJeton(), env(), lancer(), servir(), fichiersConfig(), optionsSauvegarde(), preparerSauvegarde() (+12 more)

### Community 39 - "tests"
Cohesion: 0.33
Nodes (6): run, tests, working-directory, defaults, name, runs-on

### Community 40 - "pieces"
Cohesion: 0.33
Nodes (5): pieces, alias, id, nom, ordre

### Community 41 - "NAS"
Cohesion: 0.24
Nodes (7): configurerSauvegarde(), empreinte(), fermer(), lireEmpreinte(), Nouveau(), Acces, NAS

### Community 42 - "story-fiabiliser-la-confirmation-des-commandes-deconz-plan.md"
Cohesion: 0.08
Nodes (24): AD-1 — La phase se calcule, AD-2 — Un cycle avance, il ne recule pas, AD-3 — Jours fériés calculés, sans internet, AD-4 — Coucher du soleil calculé dans le hub, AD-5 — Pas de phase sans horloge sûre, AD-6 — Le mode et l'Été sont deux valeurs indépendantes, changées par un administrateur, AD-7 — Un paquet `phases`, sans lien vers le pilotage, AD-8 — Statuts : une forme commune, compatible avec la story 1.4 (+16 more)

### Community 43 - "Exigences : équipements Zigbee réels par deCONZ (E01-REQ-35, 36, 38, 39, 51, 52)"
Cohesion: 0.15
Nodes (7): CAP-7 : Application, Mesure de pièce, OKR-3 : Réactivité (p95 ≤ 160 ms en local), OKR-4 : Adoption, Exigences : équipements Zigbee réels par deCONZ (E01-REQ-35, 36, 38, 39, 51, 52), Exigences : fiabilité du pilotage local (E01-REQ-57 à 76), Exigences : modèle d'équipement et commande locale (E01-REQ-01 à 11, 44 à 48)

### Community 44 - "forcer"
Cohesion: 0.20
Nodes (10): default, description, type, forcer, on, pull_request, push, workflow_dispatch (+2 more)

### Community 45 - "demarrerSurveillance"
Cohesion: 0.12
Nodes (31): Alerte, Cible, Registre, demarrerSurveillance(), enregistrerEtats(), etatsConserves(), TestEtatsConserves(), meme() (+23 more)

### Community 46 - "soleil.go"
Cohesion: 0.33
Nodes (11): lirePosition(), LirePosition(), coucher(), deg(), demiJour(), dureeDuJour(), partDeLEte(), rad() (+3 more)

### Community 49 - "Moteur"
Cohesion: 0.17
Nodes (9): Code Map, instant(), Nouveau(), ComptageEquipements, Prochaine, Statut, Telephones, Moteur (+1 more)

### Community 50 - "plan-1-5-corrections-revue.md"
Cohesion: 0.17
Nodes (11): Boundaries & Constraints, Code Map, Design Notes, I/O & Edge-Case Matrix, Implementation Notes, Intent, Plan Change Log, Review Triage Log (+3 more)

### Community 51 - "TestCoupureEtRetourDuBroker"
Cohesion: 0.39
Nodes (6): adresseLibre(), attendreQue(), demarrerBroker(), equipementReel(), TestCoupureEtRetourDuBroker(), TestEtatAnterieurSansAccuse()

### Community 52 - "Adaptateur"
Cohesion: 0.17
Nodes (12): MemeValeur(), TestAbonnementNonConfirme(), TestAccusePosterieurALEnvoi(), TestPerteSignaleeApresReconnexion(), TestRestaurer(), copie(), lireDispo(), Nouveau() (+4 more)

### Community 53 - "Sauvegarde"
Cohesion: 0.22
Nodes (6): plusRecente(), Creer(), echeance(), nomJour(), nomMois(), Sauvegarde

### Community 54 - "story-connaitre-la-presence-et-la-connexion-par-la-freebox-plan.md"
Cohesion: 0.18
Nodes (10): Boundaries & Constraints, Code Map, I/O & Edge-Case Matrix, Implementation Notes, Intent, Plan Change Log, Review Triage Log, Tasks & Acceptance (+2 more)

### Community 55 - "Conception technique de l'epic E05 : accès distant"
Cohesion: 0.07
Nodes (29): AD-10 — Dépense bornée, AD-11 — Liaison suivie comme une mesure, AD-1 — Message direct, jamais mis en attente, AD-2 — La fonction attend la réponse elle-même, AD-3 — Une commande vit 4 secondes, AD-4 — Un seul chemin de commande dans le hub, AD-5 — Le hub décide de ce qui est permis à distance, AD-6 — Comptes Cognito, Google ensuite, même identité (+21 more)

### Community 56 - "testing.T"
Cohesion: 0.05
Nodes (116): Pilote, Code Map, Review Triage Log, executer(), adresseLibre(), configuration(), ecrireConfiguration(), phasesTest() (+108 more)

### Community 57 - "deconz"
Cohesion: 0.22
Nodes (9): cap_drop, command, environment, image, networks, read_only, security_opt, NESTOR_IA_DECONZ_CLE (+1 more)

### Community 58 - "sim"
Cohesion: 0.25
Nodes (8): sim, cap_drop, command, depends_on, image, networks, read_only, security_opt

### Community 59 - "services"
Cohesion: 0.18
Nodes (11): source, target, depends_on, image, ports, configs, image, networks (+3 more)

### Community 60 - "freebox"
Cohesion: 0.29
Nodes (7): cap_drop, command, image, networks, read_only, security_opt, freebox

### Community 61 - "tests"
Cohesion: 0.29
Nodes (7): tests, command, depends_on, image, networks, volumes, working_dir

### Community 62 - "Capacite"
Cohesion: 0.30
Nodes (7): vueEquipement, piloteLent, piloteTemoin, Capacite, definition, Etat, attente

### Community 63 - "story-connaitre-la-phase-de-la-journee-et-le-mode-du-domicile-plan.md"
Cohesion: 0.20
Nodes (9): Boundaries & Constraints, Design Notes, Implementation Notes, Intent, Plan Change Log, Review Triage Log, Tasks & Acceptance, Verification (+1 more)

### Community 64 - "mesures"
Cohesion: 0.40
Nodes (4): mesures, cle, nom, nomFreebox

### Community 65 - "mesures"
Cohesion: 0.40
Nodes (4): mesures, cle, nom, nomFreebox

### Community 66 - "nas"
Cohesion: 0.29
Nodes (7): cap_drop, command, image, networks, read_only, security_opt, nas

### Community 68 - "time.Time"
Cohesion: 0.11
Nodes (17): Supervision, deRepos(), JoursFeries(), paques(), TestJoursFeriesJoursFeriesAPILua(), meilleursLiens(), prochain(), Valeur (+9 more)

### Community 69 - "Fiabiliser la confirmation des commandes deCONZ"
Cohesion: 0.25
Nodes (7): Description, Fiabiliser la confirmation des commandes deCONZ, Invariants & Boundaries, Notes, References, Requirements, Verification

### Community 70 - "Releveur"
Cohesion: 0.11
Nodes (14): Machine, Surveillance, Nouveau(), pourcent(), ecrire(), releveur(), TestMesures(), TestSeuils() (+6 more)

### Community 71 - "demarrer"
Cohesion: 0.19
Nodes (12): demarrer(), envOu(), portLibre(), demarrerSupervision(), Nouveau(), TestAiguillageParProtocole(), TestProtocoleSansAdaptateur(), passerelleTransitoire (+4 more)

### Community 74 - "nouveauBanc"
Cohesion: 0.32
Nodes (10): nouveauBanc(), TestCapteurInjoignableZigbeeHealthLua(), TestCapteurMuet(), TestDemandeDeReleve(), TestLumiereHorsReseau(), TestMaillageEtLienFaible(), TestPasserelleMuette(), TestPileFaible() (+2 more)

### Community 76 - "zigbee"
Cohesion: 0.14
Nodes (13): raspberryPi, disquePct, memoirePct, processeurPct, temperatureC, sauvegarde, heureUtc, zigbee (+5 more)

### Community 77 - "zigbee"
Cohesion: 0.14
Nodes (13): raspberryPi, disquePct, memoirePct, processeurPct, temperatureC, sauvegarde, heureUtc, zigbee (+5 more)

### Community 78 - "Moniteur"
Cohesion: 0.18
Nodes (12): poser(), TestCleAtomique(), majeure(), nouveau(), TestAlertes(), TestPlayer(), TestPresence(), TestRedemarrage() (+4 more)

### Community 79 - "Client"
Cohesion: 0.20
Nodes (7): surveiller(), code(), TestAutorisationEtReleve(), Source, source, Acces, Client

### Community 80 - "La maison suit la journée, le mode et la présence"
Cohesion: 0.18
Nodes (11): Boundaries, Description, Done when, Invariants, La maison suit la journée, le mode et la présence, Notes, OKRs, Outcome (+3 more)

### Community 81 - "Le hub pilote les volets et le chauffage par la box Tydom"
Cohesion: 0.17
Nodes (11): Boundaries, Description, Done when, Invariants, Le hub pilote les volets et le chauffage par la box Tydom, Notes, OKRs, Outcome (+3 more)

### Community 82 - "story-fiabiliser-la-confirmation-des-commandes-deconz-plan.md"
Cohesion: 0.17
Nodes (11): Boundaries & Constraints, Design Notes, I/O & Edge-Case Matrix, Implementation Notes, Intent, Plan Change Log, Review Triage Log, Tasks & Acceptance (+3 more)

### Community 83 - "phases"
Cohesion: 0.18
Nodes (10): ete, hiver, fuseau, phases, cle, coucher, ete, ouvre (+2 more)

### Community 84 - "phases"
Cohesion: 0.18
Nodes (10): ete, hiver, fuseau, phases, cle, coucher, ete, ouvre (+2 more)

### Community 85 - "arch-epic-tydom-natif.md"
Cohesion: 0.40
Nodes (5): ADR-0007 : connexion native à la box Tydom, chiffrement ancien isolé dans un relais, Alternatives, Conséquences, Contexte, Décision

### Community 86 - "Connaître la phase de la journée et le mode du domicile"
Cohesion: 0.25
Nodes (7): Connaître la phase de la journée et le mode du domicile, Description, Invariants & Boundaries, Notes, References, Requirements, Verification

### Community 87 - "Piloter les volets par Tydom"
Cohesion: 0.25
Nodes (7): Description, Invariants & Boundaries, Notes, Piloter les volets par Tydom, References, Requirements, Verification

### Community 88 - "Epic E01 : Le hub pilote en local des équipements simulés et la Freebox"
Cohesion: 0.11
Nodes (30): Travaux reportés (deferred-work), Inventaire de parité Domoticz (OQ-7), Script dzVents Zigbee_health, Script dzVents Zigbee_map, Box Tydom (Delta Dore), CAP-1 : Modèle d'équipement et groupes, CAP-11 : Exploitation, CAP-2 : Intégrations locales (+22 more)

### Community 91 - "Generer"
Cohesion: 0.43
Nodes (6): chargerOuCreerCle(), Charger(), Generer(), KIDDe(), TestCleFichier(), Cle

### Community 93 - "Les administrateurs pilotent la maison de l'extérieur, sans port ouvert"
Cohesion: 0.18
Nodes (11): Boundaries, Description, Done when, Invariants, Les administrateurs pilotent la maison de l'extérieur, sans port ouvert, Notes, OKRs, Outcome (+3 more)

### Community 97 - "demarrerSurveillance"
Cohesion: 0.18
Nodes (12): Nouveau(), TestCertificats(), ValiderURL(), demarrerSurveillance(), archiver(), extraire(), Restaurer(), EcrireAtomique() (+4 more)

### Community 98 - "story-fiabiliser-le-pilotage-local-du-hub-plan.md"
Cohesion: 0.15
Nodes (12): Boundaries & Constraints, Code Map, I/O & Edge-Case Matrix, Implementation Notes, Intent, Plan Change Log, Tasks & Acceptance, Verification (+4 more)

### Community 100 - "Diffuser"
Cohesion: 0.28
Nodes (9): Vérification de conception, Vérification de conception, Codebase grounding, Diffuser(), Ordres(), TestOrdres(), Commandeur, Ordre (+1 more)

### Community 101 - "Commander une lumière à distance"
Cohesion: 0.25
Nodes (7): Commander une lumière à distance, Description, Invariants & Boundaries, Notes, References, Requirements, Verification

### Community 102 - "ADR-0009 : Commandes distantes par message direct IoT Core"
Cohesion: 0.33
Nodes (6): ADR-0009 : Commandes distantes par message direct IoT Core, Alternatives, Conséquences, Contexte, Décision, Références

## Knowledge Gaps
- **7 isolated node(s):** `github.com/vzwingma/NestorIA/composants/hub`, `UJ-5 : Panne d'un équipement`, `Box Tydom (Delta Dore)`, `OQ-10 : Identité hors ligne`, `Rust (alternative écartée)` (+2 more)
  These have ≤1 connection - possible missing edges or undocumented components. (Counts symbols only; 545 node(s) total have ≤1 connection when file, concept and rationale nodes are included.)
- **8 thin communities (<3 nodes) omitted from report** — run `graphify query` to explore isolated nodes.

## Suggested Questions
_Questions this graph is uniquely positioned to answer:_

- **Why does `Conception technique de l'epic E01 : socle du hub` connect `Epic E01 : Le hub pilote en local des équipements simulés et la Freebox` to `harnais_test.go`, `NestorIA : cahier des besoins (PRD)`, `Story 3 : Connaître la présence et la connexion par la Freebox`, `Déploiement du hub sur le Raspberry Pi`, `deconz/deconz_test.go`, `Exigences : équipements Zigbee réels par deCONZ (E01-REQ-35, 36, 38, 39, 51, 52)`, `plan-1-5-corrections-revue.md`, `demarrer`, `Epic E01 : Le hub pilote en local des équipements simulés et la Freebox`?**
  _High betweenness centrality (0.159) - this node is a cross-community bridge._
- **What connects `github.com/vzwingma/NestorIA/composants/hub`, `UJ-5 : Panne d'un équipement`, `Box Tydom (Delta Dore)` to the rest of the system?**
  _7 weakly-connected nodes found - possible documentation gaps or missing edges._
- **Should `harnais_test.go` be split into smaller, more focused modules?**
  _Cohesion score 0.09062464444191604 - nodes in this community are weakly interconnected._
- **Why does `Plan de build de la story 5 : équipements Zigbee par deCONZ` connect `Epic E01 : Le hub pilote en local des équipements simulés et la Freebox` to `harnais_test.go`, `API locale du hub`, `eq`, `Déploiement du hub sur le Raspberry Pi`, `AGENTS.md : consignes du projet NestorIA`?**
  _High betweenness centrality (0.074) - this node is a cross-community bridge._
- **Should `Serveur` be split into smaller, more focused modules?**
  _Cohesion score 0.07269752220663861 - nodes in this community are weakly interconnected._
- **Why does `services` connect `services` to `AGENTS.md : consignes du projet NestorIA`, `deconz`, `sim`, `freebox`, `tests`, `nas`?**
  _High betweenness centrality (0.038) - this node is a cross-community bridge._
- **Should `Charger` be split into smaller, more focused modules?**
  _Cohesion score 0.05499735589635114 - nodes in this community are weakly interconnected._