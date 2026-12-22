# Graph Report - nestoria  (2026-12-22)

## Corpus Check
- 222 files · ~177,928 words
- Verdict: corpus is large enough that graph structure adds value.
- Unclassified: 55 file(s) not represented in the graph (top: .bru 43, .toml 5, (none) 4)

## Summary
- 2367 nodes · 6765 edges · 129 communities (119 shown, 10 thin omitted)
- Extraction: 86% EXTRACTED · 14% INFERRED · 0% AMBIGUOUS · INFERRED: 971 edges (avg confidence: 0.84)
- Token cost: 415,041 input · 0 output

## Graph Freshness
- Built from commit: `2b410342`
- Run `git rev-parse HEAD` and compare to check if the graph is stale.
- Run `graphify update .` after code changes (no API cost).

## Community Hubs (Navigation)
- harnais_test.go
- perimetre
- Serveur
- Charger
- fusionner
- Hub NestorIA (README)
- Journal
- Invariants and decisions
- api/api_test.go
- mesure_latence_domoticz.py
- with
- updates
- Adaptateur
- overrides
- log/slog.Logger
- Equipement
- ADR-0005 : Jetons d'identité émis et vérifiés par le hub
- API locale du hub
- Story 3 : Connaître la présence et la connexion par la Freebox
- steps
- attente
- Déploiement du hub sur le Raspberry Pi
- hub.yml
- deconz/deconz_test.go
- equipements
- E05 : Accès distant sécurisé
- time.Duration
- environment
- docker-compose.e2e.yml
- appeler
- publication
- Simulateur
- Conception technique de l'epic E05 : accès distant
- groupes
- groupes
- context.Context
- Epic E01 : Le hub pilote en local des équipements simulés et la Freebox
- lancer
- jobs
- pieces
- testing.T
- Conception technique de l'epic E03 : scénarios, mode et présence
- .lire
- forcer
- Moniteur
- emetteur
- parcours.sh
- github.com/vzwingma/NestorIA/composants/hub
- moteur_test.go
- plan-1-5-corrections-revue.md
- TestCoupureEtRetourDuBroker
- Adaptateur
- story-superviser-les-equipements-la-carte-zigbee-et-le-raspberry-pi-plan.md
- story-connaitre-la-presence-et-la-connexion-par-la-freebox-plan.md
- Statut
- TestPresenceMesuresEtAlertes
- deconz
- sim
- services
- freebox
- tests
- Capacite
- fauxAWS
- mesures
- mesures
- servir
- integration/groupes_test.go
- Equipement
- Fiabiliser la confirmation des commandes deCONZ
- Moteur
- .HorsInventaire
- soleil.go
- Erreur
- supervision/supervision_test.go
- .Etat
- zigbee
- zigbee
- time.Time
- Client
- La maison suit la journée, le mode et la présence
- Le hub pilote les volets et le chauffage par la box Tydom
- Calendrier
- phases
- phases
- arch-epic-tydom-natif.md
- Connaître la phase de la journée et le mode du domicile
- Piloter les volets par Tydom
- NestorIA : cahier des besoins (PRD)
- Parameters
- Outputs
- Resources
- Properties
- monter
- Budget
- Properties
- Properties
- Statement
- Cle
- Properties
- PasswordPolicy
- env
- Liaison
- sync.Mutex
- Les administrateurs pilotent la maison de l'extérieur, sans port ouvert
- story-fiabiliser-la-confirmation-des-commandes-deconz-plan.md
- Conception technique de l'epic E02 : Tydom natif
- commander
- CreerFournisseur
- story-fiabiliser-le-pilotage-local-du-hub-plan.md
- amorce.yaml
- Commander une lumière à distance
- Properties
- Properties
- Fournisseur
- aws
- Resources
- Statement
- Properties
- aws
- Rules
- PublicAccessBlockConfiguration
- Properties
- Properties
- Story seam contracts
- github.com/vzwingma/NestorIA/composants/cloud

## God Nodes (most connected - your core abstractions)
1. `Serveur` - 46 edges
2. `Adaptateur` - 44 edges
3. `appeler()` - 41 edges
4. `Capacite` - 40 edges
5. `Equipement` - 39 edges
6. `with` - 37 edges
7. `Charger()` - 32 edges
8. `Etat` - 30 edges
9. `Adaptateur` - 29 edges
10. `attendreDispo()` - 28 edges

## Surprising Connections (you probably didn't know these)
- `Vérification de conception` --references--> `Diffuser()`  [INFERRED]
  _bmad-output/initiative-nestor-ia/tickets/epic-acces-distant/arch-epic-acces-distant/arch-epic-acces-distant.md → composants/hub/internal/pilotage/groupe.go
- `AD-8 — Statuts : une forme commune, compatible avec la story 1.4` --references--> `Statut`  [INFERRED]
  _bmad-output/initiative-nestor-ia/tickets/epic-scenarios-mode-presence/arch-epic-scenarios-mode-presence/arch-epic-scenarios-mode-presence.md → composants/hub/internal/modele/statut.go
- `Codebase grounding` --references--> `Statut`  [INFERRED]
  _bmad-output/initiative-nestor-ia/tickets/epic-scenarios-mode-presence/arch-epic-scenarios-mode-presence/arch-epic-scenarios-mode-presence.md → composants/hub/internal/modele/statut.go
- `Code Map` --references--> `servir()`  [INFERRED]
  _bmad-output/initiative-nestor-ia/tickets/epic-socle-du-hub/tickets/story-fiabiliser-le-pilotage-local-du-hub-plan.md → composants/hub/cmd/nestor-ia-hub/main.go
- `Vérification de conception` --references--> `demarrerPasserelles()`  [INFERRED]
  _bmad-output/initiative-nestor-ia/plan-1-5-corrections-revue.md → composants/hub/cmd/nestor-ia-hub/main.go

## Import Cycles
- 2-file cycle: `composants/hub/internal/distant/distant_test.go -> composants/hub/internal/distant/messages_test.go -> composants/hub/internal/distant/distant_test.go`

## Hyperedges (group relationships)
- **Identité locale hors ligne du hub** — docs_architecture_adr_0005_jetons_identite_emis_par_le_hub_clé_ed25519_du_hub, docs_architecture_adr_0005_jetons_identite_emis_par_le_hub_appairage, docs_architecture_adr_0005_jetons_identite_emis_par_le_hub_jeton_d_appareil, docs_architecture_adr_0005_jetons_identite_emis_par_le_hub_registre_des_appareils, docs_architecture_adr_0005_jetons_identite_emis_par_le_hub_révocation, docs_architecture_adr_0005_jetons_identite_emis_par_le_hub_borne_basse_de_l_heure [EXTRACTED 1.00]
- **Pilotage deCONZ derrière une interface de passerelle** — bmad_output_initiative_nestor_ia_tickets_epic_socle_du_hub_arch_epic_socle_du_hub_arch_epic_socle_du_hub_ad_1, bmad_output_initiative_nestor_ia_tickets_epic_socle_du_hub_arch_epic_socle_du_hub_arch_epic_socle_du_hub_ad_3, bmad_output_initiative_nestor_ia_tickets_epic_socle_du_hub_arch_epic_socle_du_hub_arch_epic_socle_du_hub_ad_4, bmad_output_initiative_nestor_ia_tickets_epic_socle_du_hub_arch_epic_socle_du_hub_arch_epic_socle_du_hub_ad_10, api_pilote, pilotage_multi, deconz_adaptateur [EXTRACTED 1.00]
- **Transition Zigbee de deCONZ vers Zigbee2MQTT** — docs_architecture_adr_0006_deconz_transitoire_deconz, docs_architecture_adr_0006_deconz_transitoire_adaptateur_deconz, docs_architecture_adr_0002_zigbee2mqtt_bascule_unique_bascule_unique, docs_architecture_adr_0002_zigbee2mqtt_bascule_unique_zigbee2mqtt, docs_architecture_adr_0002_zigbee2mqtt_bascule_unique_retour_arrière_deconz, docs_architecture_adr_0002_zigbee2mqtt_bascule_unique_conbee_iii [EXTRACTED 1.00]
- **Transition Zigbee : deCONZ, bascule Zigbee2MQTT et repli** — bmad_output_initiative_nestor_ia_prd_nestor_ia_prd_nestor_ia_oq_9, bmad_output_initiative_nestor_ia_prd_nestor_ia_prd_nestor_ia_e04, bmad_output_initiative_nestor_ia_prd_nestor_ia_prd_nestor_ia_deconz, bmad_output_initiative_nestor_ia_prd_nestor_ia_prd_nestor_ia_zigbee2mqtt, bmad_output_initiative_nestor_ia_tickets_epic_socle_du_hub_tickets_story_piloter_les_vrais_equipements_zigbee_par_deconz [EXTRACTED 1.00]
- **Garde-fous de l'IA** — bmad_output_initiative_nestor_ia_prd_nestor_ia_prd_nestor_ia_inv_4, bmad_output_initiative_nestor_ia_prd_nestor_ia_prd_nestor_ia_inv_5, bmad_output_initiative_nestor_ia_prd_nestor_ia_prd_nestor_ia_inv_11, bmad_output_initiative_nestor_ia_prd_nestor_ia_prd_nestor_ia_e09, bmad_output_initiative_nestor_ia_prd_nestor_ia_prd_nestor_ia_e10 [INFERRED 0.85]

## Communities (129 total, 10 thin omitted)

### Community 0 - "harnais_test.go"
Cohesion: 0.07
Nodes (16): cleRecu, demandeValeur, premiereErreur(), TestValiderAdresse(), estDeconz(), TestIsolation(), ChargerAutorite(), ValiderAdresse() (+8 more)

### Community 1 - "perimetre"
Cohesion: 0.33
Nodes (6): perimetre, publier, if, name, outputs, runs-on

### Community 2 - "Serveur"
Cohesion: 0.06
Nodes (45): demandeCommande, Route, Serveur, Supervision, Surveillance, vueGroupe, vueMesure, vuePiece (+37 more)

### Community 3 - "Charger"
Cohesion: 0.08
Nodes (36): Implementation Notes, enregistrerProtocoles(), main(), TestMain(), Charger(), EnregistrerProtocole(), lireAdresse(), nomsProtocoles() (+28 more)

### Community 4 - "fusionner"
Cohesion: 0.06
Nodes (36): BRANCHE, GH_TOKEN, PR, SHA, concurrency, if, name, permissions (+28 more)

### Community 5 - "Hub NestorIA (README)"
Cohesion: 0.12
Nodes (20): AGENTS.md : consignes du projet NestorIA, Méthode BMAD, CLAUDE.md : règles Graphify, Graphify, Hub NestorIA (README), Adaptateur Zigbee2MQTT, Faux deCONZ, Simulateur Zigbee2MQTT (+12 more)

### Community 6 - "Journal"
Cohesion: 0.06
Nodes (42): Boundaries & Constraints, I/O & Edge-Case Matrix, Implementation Notes, Intent, Plan Change Log, Review Triage Log, Tasks & Acceptance, Verification (+34 more)

### Community 7 - "Invariants and decisions"
Cohesion: 0.17
Nodes (12): AD-10 — Supervision commune, dans les deux ordres de build, AD-11 — Box traitée comme non sûre, AD-1 — Adaptateur natif, essayé d'abord sur la vraie box, AD-2 — Chiffrement ancien enfermé dans un relais, AD-3 — Box en lecture et position seulement, AD-4 — Accès saisi une fois, chiffré, AD-5 — Réponse dès que la box accepte, AD-6 — Fin du mouvement (+4 more)

### Community 8 - "api/api_test.go"
Cohesion: 0.10
Nodes (24): demande, Handler, refus, main(), auteur(), Canal, lire(), millisecondes() (+16 more)

### Community 9 - "mesure_latence_domoticz.py"
Cohesion: 0.16
Nodes (8): appel(), etat(), main(), commander(), main(), p95(), hote_local(), _hote_local()

### Community 10 - "with"
Cohesion: 0.06
Nodes (31): with, aws-region, build-args, cache, cache-dependency-path, check-latest, context, exit-code (+23 more)

### Community 11 - "updates"
Cohesion: 0.07
Nodes (26): update-types, update-types, prefix, update-types, update-types, actions-mineures, cloud-mineures, docker-mineures (+18 more)

### Community 12 - "Adaptateur"
Cohesion: 0.13
Nodes (15): adresseDe(), heureDeconz(), rattachee(), TestRattachement(), Nouveau(), numero(), TestRestaurer(), Adaptateur (+7 more)

### Community 13 - "overrides"
Cohesion: 0.07
Nodes (21): @playwright/test, @usebruno/cli, description, devDependencies, @playwright/test@1.66.1, @usebruno/cli@4.4.0, name, overrides (+13 more)

### Community 14 - "log/slog.Logger"
Cohesion: 0.14
Nodes (26): demarrerSurveillance(), enregistrerEtats(), etatsConserves(), TestEtatsConserves(), normaliser(), Ouvrir(), TestFichierIllisible(), TestRelecture() (+18 more)

### Community 15 - "Equipement"
Cohesion: 0.14
Nodes (24): depuisDeconz(), joignable(), TestConversions(), versDeconz(), versLuminosite(), versNiveau(), equipement(), CapacitesDe() (+16 more)

### Community 16 - "ADR-0005 : Jetons d'identité émis et vérifiés par le hub"
Cohesion: 0.08
Nodes (30): OQ-10 : Identité hors ligne, ADR-0001 : Go pour le hub et les services cloud, Go, Rust (alternative écartée), TypeScript (React Native / Expo), ADR-0004 : Hub local + AWS comme plan de contrôle, AWS IoT Core, Cognito (+22 more)

### Community 17 - "API locale du hub"
Cohesion: 0.09
Nodes (29): uniqueid, equipements, adresse, alias, id, murale, nom, pieceId (+21 more)

### Community 18 - "Story 3 : Connaître la présence et la connexion par la Freebox"
Cohesion: 0.24
Nodes (8): Alerte, Freebox OS, OQ-11 : Présence fiable, Présence (Présents / Absents), UJ-2 : Départ et retour, UJ-5 : Panne d'un équipement, Exigences : Freebox et présence (E01-REQ-16 à 24, 49, 50, 54), Story 3 : Connaître la présence et la connexion par la Freebox

### Community 19 - "steps"
Cohesion: 0.23
Nodes (18): steps, steps, if, name, needs, runs-on, steps, e2e (+10 more)

### Community 20 - "attente"
Cohesion: 0.24
Nodes (6): satisfait(), MemeValeur(), attente, identiteLumiere, incertitude, preuveReprise

### Community 21 - "Déploiement du hub sur le Raspberry Pi"
Cohesion: 0.07
Nodes (33): NESTOR_IA_CHIFFREMENT_CLE, NESTOR_IA_DECONZ_CLE, NESTOR_IA_DECONZ_URL, NESTOR_IA_DISTANT_CERTIFICAT, NESTOR_IA_DISTANT_URL, NESTOR_IA_FREEBOX_URL, NESTOR_IA_HUB_ID, NESTOR_IA_POS_LONG_LAT (+25 more)

### Community 22 - "hub.yml"
Cohesion: 0.25
Nodes (7): concurrency, cancel-in-progress, group, env, CHEMINS_PUBLICATION, IMAGE_HUB, name

### Community 23 - "deconz/deconz_test.go"
Cohesion: 0.10
Nodes (51): attendre(), commanderEnFond(), connecter(), demarrer(), demarrerSur(), evenementLumiere(), non(), oui() (+43 more)

### Community 24 - "equipements"
Cohesion: 0.17
Nodes (11): nom, uniqueid, equipements, adresse, alias, id, murale, nom (+3 more)

### Community 25 - "E05 : Accès distant sécurisé"
Cohesion: 0.14
Nodes (20): CAP-10 : Messagerie Signal, CAP-4 : Scénarios et règles, CAP-6 : Accès distant et identités, CAP-7 : Application, CAP-8 : Historique et énergie, CAP-9 : Assistant IA, E03 : Scénarios, mode et présence, E05 : Accès distant sécurisé (+12 more)

### Community 26 - "time.Duration"
Cohesion: 0.12
Nodes (9): attendre(), reste(), SujetReponse(), attendreAbonnement(), Options, Canal, clientAbonnement, jetonAbonnement (+1 more)

### Community 27 - "environment"
Cohesion: 0.12
Nodes (20): CI, NESTOR_IA_BIN, NESTOR_IA_BROKER, NESTOR_IA_CHIFFREMENT_CLE, NESTOR_IA_CONFIG, NESTOR_IA_DECONZ_URL, NESTOR_IA_DISTANT_AUTORITE, NESTOR_IA_DISTANT_CERTIFICAT (+12 more)

### Community 28 - "docker-compose.e2e.yml"
Cohesion: 0.29
Nodes (6): configs, mosquitto, content, internal, networks, nestor-ia

### Community 29 - "appeler"
Cohesion: 0.14
Nodes (45): Code Map, attendreMesureMQTT(), commander(), etatDe(), mesuresParPiece(), TestAllumerLumiere(), TestCapaciteAbsente(), TestCapteurOuverture() (+37 more)

### Community 30 - "publication"
Cohesion: 0.22
Nodes (10): permissions, publication, permissions, contents, id-token, if, name, needs (+2 more)

### Community 31 - "Simulateur"
Cohesion: 0.18
Nodes (10): SujetCommandes(), SujetReponses(), arrondi(), borne(), Demarrer(), etatInitial(), TestArretRepete(), appareil (+2 more)

### Community 33 - "Conception technique de l'epic E05 : accès distant"
Cohesion: 0.07
Nodes (30): AD-10 — Dépense bornée, AD-11 — Liaison suivie comme une mesure, AD-1 — Message direct, jamais mis en attente, AD-2 — La fonction attend la réponse elle-même, AD-3 — Une commande vit 4 secondes, AD-4 — Un seul chemin de commande dans le hub, AD-5 — Le hub décide de ce qui est permis à distance, AD-6 — Comptes Cognito, Google ensuite, même identité (+22 more)

### Community 34 - "groupes"
Cohesion: 0.25
Nodes (7): groupes, alias, famille, id, membres, nom, pieceId

### Community 35 - "groupes"
Cohesion: 0.25
Nodes (7): groupes, alias, famille, id, membres, nom, pieceId

### Community 36 - "context.Context"
Cohesion: 0.10
Nodes (20): ignoree(), surveiller(), Pilote, meilleursLiens(), Nouveau(), prochain(), ressource, Lien (+12 more)

### Community 37 - "Epic E01 : Le hub pilote en local des équipements simulés et la Freebox"
Cohesion: 0.09
Nodes (38): Travaux reportés (deferred-work), Inventaire de parité Domoticz (OQ-7), Script dzVents global_data.lua, Script dzVents Zigbee_health, Script dzVents Zigbee_map, Box Tydom (Delta Dore), CAP-1 : Modèle d'équipement et groupes, CAP-2 : Intégrations locales (+30 more)

### Community 38 - "lancer"
Cohesion: 0.16
Nodes (19): Code Map, preparerDistant(), chargerOuCreerCle(), drapeaux(), emettreJeton(), env(), lancer(), autoriserFreebox() (+11 more)

### Community 39 - "jobs"
Cohesion: 0.13
Nodes (16): defaults, name, runs-on, run, jobs, cloud, qualite, tests (+8 more)

### Community 40 - "pieces"
Cohesion: 0.33
Nodes (5): pieces, alias, id, nom, ordre

### Community 41 - "testing.T"
Cohesion: 0.09
Nodes (42): Review Triage Log, TestExemples(), executer(), adresseLibre(), configuration(), ecrireConfiguration(), phasesTest(), TestAide() (+34 more)

### Community 42 - "Conception technique de l'epic E03 : scénarios, mode et présence"
Cohesion: 0.08
Nodes (24): AD-1 — La phase se calcule, AD-2 — Un cycle avance, il ne recule pas, AD-3 — Jours fériés calculés, sans internet, AD-4 — Coucher du soleil calculé dans le hub, AD-5 — Pas de phase sans horloge sûre, AD-6 — Le mode et l'Été sont deux valeurs indépendantes, changées par un administrateur, AD-7 — Un paquet `phases`, sans lien vers le pilotage, AD-8 — Statuts : une forme commune, compatible avec la story 1.4 (+16 more)

### Community 43 - ".lire"
Cohesion: 0.50
Nodes (3): succesDeconz(), TestCleMasquee(), client

### Community 44 - "forcer"
Cohesion: 0.20
Nodes (10): default, description, type, forcer, on, pull_request, push, workflow_dispatch (+2 more)

### Community 45 - "Moniteur"
Cohesion: 0.16
Nodes (11): instant(), majeure(), nouveau(), TestAlertes(), TestPlayer(), TestPresence(), TestRedemarrage(), Releve (+3 more)

### Community 46 - "emetteur"
Cohesion: 0.18
Nodes (9): emetteur(), revOK(), signer(), TestEmettreRefuse(), TestEmettreVerifier(), TestJetonsRefuses(), TestRevendicationsObligatoires(), TestToleranceHorloge() (+1 more)

### Community 49 - "moteur_test.go"
Cohesion: 0.29
Nodes (14): calendrierMaison(), nouvelleMaison(), TestAnneeEntiere(), TestChangementDHeure(), TestDecalageSoiree(), TestEtePasDeRetourEnArriereScene2bLua(), TestHorlogeNonSynchronisee(), TestJourneeAussitotScene2aLua() (+6 more)

### Community 50 - "plan-1-5-corrections-revue.md"
Cohesion: 0.18
Nodes (10): Boundaries & Constraints, Code Map, Design Notes, I/O & Edge-Case Matrix, Implementation Notes, Intent, Plan Change Log, Review Triage Log (+2 more)

### Community 51 - "TestCoupureEtRetourDuBroker"
Cohesion: 0.39
Nodes (6): adresseLibre(), attendreQue(), demarrerBroker(), equipementReel(), TestCoupureEtRetourDuBroker(), TestEtatAnterieurSansAccuse()

### Community 52 - "Adaptateur"
Cohesion: 0.19
Nodes (10): TestAbonnementNonConfirme(), TestAccusePosterieurALEnvoi(), TestPerteSignaleeApresReconnexion(), TestRestaurer(), copie(), lireDispo(), Nouveau(), nouvelAdaptateur() (+2 more)

### Community 53 - "story-superviser-les-equipements-la-carte-zigbee-et-le-raspberry-pi-plan.md"
Cohesion: 0.25
Nodes (7): Boundaries & Constraints, Code Map, Intent, Tasks & Acceptance, Verification, Vérification de conception, Étapes humaines

### Community 54 - "story-connaitre-la-presence-et-la-connexion-par-la-freebox-plan.md"
Cohesion: 0.18
Nodes (10): Boundaries & Constraints, Code Map, I/O & Edge-Case Matrix, Implementation Notes, Intent, Plan Change Log, Review Triage Log, Tasks & Acceptance (+2 more)

### Community 55 - "Statut"
Cohesion: 0.14
Nodes (15): Boundaries & Constraints, Code Map, Design Notes, Implementation Notes, Intent, Plan Change Log, Review Triage Log, Tasks & Acceptance (+7 more)

### Community 56 - "TestPresenceMesuresEtAlertes"
Cohesion: 0.29
Nodes (7): TestCarteZigbee(), alerte(), attendre(), mesureVaut(), presenceVaut(), simulerFreebox(), TestPresenceMesuresEtAlertes()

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
Cohesion: 0.25
Nodes (7): vueEquipement, copie(), piloteLent, piloteTemoin, Capacite, definition, Etat

### Community 63 - "fauxAWS"
Cohesion: 0.20
Nodes (12): fauxAWS(), preparerFauxAWS(), attendreArret(), env(), fausseFreebox(), fauxDeconz(), main(), simulateurZ2M() (+4 more)

### Community 64 - "mesures"
Cohesion: 0.40
Nodes (4): mesures, cle, nom, nomFreebox

### Community 65 - "mesures"
Cohesion: 0.40
Nodes (4): mesures, cle, nom, nomFreebox

### Community 66 - "servir"
Cohesion: 0.09
Nodes (22): Vérification de conception, Boundaries & Constraints, Code Map, Design Notes, I/O & Edge-Case Matrix, Implementation Notes, Intent, Plan Change Log (+14 more)

### Community 67 - "integration/groupes_test.go"
Cohesion: 0.42
Nodes (12): attendreGroupeDisponible(), commanderGroupe(), couper(), resultats(), TestCommandeDeGroupe(), TestEtatDeGroupe(), TestLumiereCoupeeAuMur(), TestMembreEnEchec() (+4 more)

### Community 68 - "Equipement"
Cohesion: 0.40
Nodes (4): Equipement, Reponse, CarteEquipement, CartePiece

### Community 69 - "Fiabiliser la confirmation des commandes deCONZ"
Cohesion: 0.25
Nodes (7): Description, Fiabiliser la confirmation des commandes deCONZ, Invariants & Boundaries, Notes, References, Requirements, Verification

### Community 70 - "Moteur"
Cohesion: 0.30
Nodes (4): instant(), Nouveau(), Moteur, Options

### Community 71 - ".HorsInventaire"
Cohesion: 0.28
Nodes (4): Pilote, TestAiguillageParProtocole(), TestProtocoleSansAdaptateur(), fausse

### Community 72 - "soleil.go"
Cohesion: 0.33
Nodes (11): lirePosition(), LirePosition(), coucher(), deg(), demiJour(), dureeDuJour(), partDeLEte(), rad() (+3 more)

### Community 74 - "supervision/supervision_test.go"
Cohesion: 0.16
Nodes (21): Alerte, Cible, Registre, meme(), Nouveau(), TestElagage(), TestUneAlerteParCondition(), Surveiller() (+13 more)

### Community 76 - "zigbee"
Cohesion: 0.14
Nodes (13): raspberryPi, disquePct, memoirePct, processeurPct, temperatureC, sauvegarde, heureUtc, zigbee (+5 more)

### Community 77 - "zigbee"
Cohesion: 0.14
Nodes (13): raspberryPi, disquePct, memoirePct, processeurPct, temperatureC, sauvegarde, heureUtc, zigbee (+5 more)

### Community 78 - "time.Time"
Cohesion: 0.22
Nodes (9): deRepos(), JoursFeries(), paques(), TestJoursFeriesJoursFeriesAPILua(), Commande, calendrier, cycle, JourFerie (+1 more)

### Community 79 - "Client"
Cohesion: 0.14
Nodes (10): code(), Nouveau(), TestAutorisationEtReleve(), TestCertificats(), ValiderURL(), Source, source, Generer() (+2 more)

### Community 80 - "La maison suit la journée, le mode et la présence"
Cohesion: 0.18
Nodes (11): Boundaries, Description, Done when, Invariants, La maison suit la journée, le mode et la présence, Notes, OKRs, Outcome (+3 more)

### Community 81 - "Le hub pilote les volets et le chauffage par la box Tydom"
Cohesion: 0.18
Nodes (11): Boundaries, Description, Done when, Invariants, Le hub pilote les volets et le chauffage par la box Tydom, Notes, OKRs, Outcome (+3 more)

### Community 82 - "Calendrier"
Cohesion: 0.29
Nodes (9): lireHeure(), lirePhase(), lireSoiree(), TestPhasesDuDepot(), fichierPhases, phaseYAML, Calendrier, Heure (+1 more)

### Community 83 - "phases"
Cohesion: 0.18
Nodes (10): ete, hiver, fuseau, phases, cle, coucher, ete, ouvre (+2 more)

### Community 84 - "phases"
Cohesion: 0.18
Nodes (10): ete, hiver, fuseau, phases, cle, coucher, ete, ouvre (+2 more)

### Community 85 - "arch-epic-tydom-natif.md"
Cohesion: 0.22
Nodes (5): ADR-0007 : connexion native à la box Tydom, chiffrement ancien isolé dans un relais, Alternatives, Conséquences, Contexte, Décision

### Community 86 - "Connaître la phase de la journée et le mode du domicile"
Cohesion: 0.25
Nodes (7): Connaître la phase de la journée et le mode du domicile, Description, Invariants & Boundaries, Notes, References, Requirements, Verification

### Community 87 - "Piloter les volets par Tydom"
Cohesion: 0.29
Nodes (7): Description, Invariants & Boundaries, Notes, Piloter les volets par Tydom, References, Requirements, Verification

### Community 88 - "NestorIA : cahier des besoins (PRD)"
Cohesion: 0.13
Nodes (17): Initiative : NestorIA remplace Domoticz sans regret, Mémoire de l'initiative NestorIA (.memlog), NestorIA : cahier des besoins (PRD), CAP-11 : Exploitation, Domoticz (existant), E12 : Exploitation et arrêt de Domoticz, OKR-2 : Fiabilité des automatisations, Exigences : modèle d'équipement et commande locale (E01-REQ-01 à 11, 44 à 48) (+9 more)

### Community 91 - "Parameters"
Cohesion: 0.08
Nodes (26): Description, NoEcho, Type, Description, Type, Description, Type, Description (+18 more)

### Community 92 - "Outputs"
Cohesion: 0.10
Nodes (20): Value, Description, Value, AWSTemplateFormatVersion, Description, Value, Value, Value (+12 more)

### Community 93 - "Resources"
Cohesion: 0.10
Nodes (21): Properties, Type, DependsOn, Type, Properties, Type, Properties, Type (+13 more)

### Community 94 - "Properties"
Cohesion: 0.10
Nodes (20): Properties, Type, Authorizers, Cognito, IdentitySource, JwtConfiguration, Properties, Type (+12 more)

### Community 95 - "monter"
Cohesion: 0.24
Nodes (15): attendre(), commande(), monter(), TestCertificatOuAutoriteInconnus(), TestCommandeDistanteConfirmeeEtJournalisee(), TestCommandeDistanteRefusee(), TestEchecDEquipement(), TestHubArreteNAttendRien() (+7 more)

### Community 96 - "Budget"
Cohesion: 0.11
Nodes (18): BudgetLimit, BudgetName, BudgetType, CostFilters, Properties, TimeUnit, Type, Amount (+10 more)

### Community 97 - "Properties"
Cohesion: 0.11
Nodes (18): Properties, AccessTokenValidity, AllowedOAuthFlows, AllowedOAuthFlowsUserPoolClient, AllowedOAuthScopes, CallbackURLs, ClientName, EnableTokenRevocation (+10 more)

### Community 98 - "Properties"
Cohesion: 0.11
Nodes (18): Variables, Properties, Type, LogGroup, Architectures, CodeUri, Environment, FunctionName (+10 more)

### Community 99 - "Statement"
Cohesion: 0.13
Nodes (17): Statement, Properties, Type, PolicyDocument, Statement, Version, PolicyDocument, PolicyName (+9 more)

### Community 100 - "Cle"
Cohesion: 0.24
Nodes (10): configurerDistant(), lireCle(), Preparer(), TestPreparerGardeLaCle(), EcrireAtomique(), Lire(), TestChiffrement(), TestCleInvalide() (+2 more)

### Community 101 - "Properties"
Cohesion: 0.14
Nodes (14): AllowAdminCreateUserOnly, DeletionPolicy, Properties, Type, AdminCreateUserConfig, AutoVerifiedAttributes, EnabledMfas, MfaConfiguration (+6 more)

### Community 102 - "PasswordPolicy"
Cohesion: 0.14
Nodes (14): Version, MinimumLength, RequireLowercase, RequireNumbers, RequireUppercase, PasswordPolicy, PolicyName, AssumeRolePolicyDocument (+6 more)

### Community 103 - "env"
Cohesion: 0.15
Nodes (14): env, AWS_REGION, COURRIEL_ALERTES, DEMANDE_CERTIFICAT, EMPREINTE, FORCER, HUB, HUB_ID (+6 more)

### Community 104 - "Liaison"
Cohesion: 0.27
Nodes (4): demarrerDistant(), Nouvelle(), Liaison, Options

### Community 106 - "Les administrateurs pilotent la maison de l'extérieur, sans port ouvert"
Cohesion: 0.18
Nodes (11): Boundaries, Description, Done when, Invariants, Les administrateurs pilotent la maison de l'extérieur, sans port ouvert, Notes, OKRs, Outcome (+3 more)

### Community 107 - "story-fiabiliser-la-confirmation-des-commandes-deconz-plan.md"
Cohesion: 0.18
Nodes (10): Boundaries & Constraints, Design Notes, I/O & Edge-Case Matrix, Implementation Notes, Intent, Plan Change Log, Review Triage Log, Tasks & Acceptance (+2 more)

### Community 108 - "Conception technique de l'epic E02 : Tydom natif"
Cohesion: 0.20
Nodes (10): Assumptions, Component and state flows, Conception technique de l'epic E02 : Tydom natif, Context and inherited spine, Data schema and migrations, Open questions, Recette, Spine impact and deferred (+2 more)

### Community 109 - "commander"
Cohesion: 0.31
Nodes (8): commander(), demarrer(), TestCommandeEtReponse(), TestHubAbsent(), TestHubMuet(), TestIoTInjoignable(), TestSansAccuse(), faux

### Community 110 - "CreerFournisseur"
Cohesion: 0.20
Nodes (10): AllowedValues, Default, Description, Type, Default, Description, Type, Parameters (+2 more)

### Community 111 - "story-fiabiliser-le-pilotage-local-du-hub-plan.md"
Cohesion: 0.22
Nodes (8): Boundaries & Constraints, I/O & Edge-Case Matrix, Implementation Notes, Intent, Plan Change Log, Tasks & Acceptance, Verification, Vérification de conception

### Community 112 - "amorce.yaml"
Cohesion: 0.22
Nodes (8): AWSTemplateFormatVersion, Conditions, CreerFournisseur, Description, Outputs, RoleDeDeploiement, Description, Value

### Community 113 - "Commander une lumière à distance"
Cohesion: 0.25
Nodes (7): Commander une lumière à distance, Description, Invariants & Boundaries, Notes, References, Requirements, Verification

### Community 114 - "Properties"
Cohesion: 0.25
Nodes (8): Properties, ServerSideEncryptionConfiguration, BucketEncryption, BucketName, Tags, ServerSideEncryptionByDefault, Key, Value

### Community 115 - "Properties"
Cohesion: 0.25
Nodes (8): Version, Properties, PolicyDocument, PolicyName, AssumeRolePolicyDocument, MaxSessionDuration, Policies, RoleName

### Community 116 - "Fournisseur"
Cohesion: 0.25
Nodes (8): Condition, DeletionPolicy, Properties, Type, UpdateReplacePolicy, ClientIdList, Url, Fournisseur

### Community 117 - "aws"
Cohesion: 0.25
Nodes (8): cap_drop, command, image, networks, read_only, security_opt, volumes, aws

### Community 118 - "Resources"
Cohesion: 0.29
Nodes (7): DeletionPolicy, Type, UpdateReplacePolicy, Type, Resources, Artefacts, Deploiement

### Community 119 - "Statement"
Cohesion: 0.33
Nodes (7): Statement, Statement, Action, Condition, Effect, Principal, Resource

### Community 120 - "Properties"
Cohesion: 0.33
Nodes (6): Properties, Type, Version, ManagedPolicyName, PolicyDocument, Limite

### Community 121 - "aws"
Cohesion: 0.33
Nodes (6): environment, if, name, needs, runs-on, aws

### Community 122 - "Rules"
Cohesion: 0.40
Nodes (5): Rules, LifecycleConfiguration, ExpirationInDays, Id, Status

### Community 123 - "PublicAccessBlockConfiguration"
Cohesion: 0.40
Nodes (5): PublicAccessBlockConfiguration, BlockPublicAcls, BlockPublicPolicy, IgnorePublicAcls, RestrictPublicBuckets

### Community 124 - "Properties"
Cohesion: 0.40
Nodes (5): Properties, Type, CertificateSigningRequest, Status, CertificatHub

### Community 125 - "Properties"
Cohesion: 0.40
Nodes (5): Properties, Type, LogGroupName, RetentionInDays, Journaux

### Community 126 - "Story seam contracts"
Cohesion: 0.50
Nodes (4): API locale, Commande en ligne, Story seam contracts, Échanges avec la box

## Knowledge Gaps
- **8 isolated node(s):** `github.com/vzwingma/NestorIA/composants/cloud`, `github.com/vzwingma/NestorIA/composants/hub`, `OQ-10 : Identité hors ligne`, `Rust (alternative écartée)`, `CallMeBot (écarté)` (+3 more)
  These have ≤1 connection - possible missing edges or undocumented components. (Counts symbols only; 729 node(s) total have ≤1 connection when file, concept and rationale nodes are included.)
- **10 thin communities (<3 nodes) omitted from report** — run `graphify query` to explore isolated nodes.

## Suggested Questions
_Questions this graph is uniquely positioned to answer:_

- **Why does `Conception technique de l'epic E01 : socle du hub` connect `Epic E01 : Le hub pilote en local des équipements simulés et la Freebox` to `harnais_test.go`, `API locale du hub`, `Déploiement du hub sur le Raspberry Pi`, `deconz/deconz_test.go`, `.HorsInventaire`, `arch-epic-tydom-natif.md`, `NestorIA : cahier des besoins (PRD)`?**
  _High betweenness centrality (0.065) - this node is a cross-community bridge._
- **What connects `github.com/vzwingma/NestorIA/composants/cloud`, `github.com/vzwingma/NestorIA/composants/hub`, `OQ-10 : Identité hors ligne` to the rest of the system?**
  _8 weakly-connected nodes found - possible documentation gaps or missing edges._
- **Should `harnais_test.go` be split into smaller, more focused modules?**
  _Cohesion score 0.06691542288557215 - nodes in this community are weakly interconnected._
- **Why does `Plan de build de la story 5 : équipements Zigbee par deCONZ` connect `Epic E01 : Le hub pilote en local des équipements simulés et la Freebox` to `harnais_test.go`, `Hub NestorIA (README)`, `Equipement`, `API locale du hub`, `Déploiement du hub sur le Raspberry Pi`, `docker-compose.e2e.yml`?**
  _High betweenness centrality (0.057) - this node is a cross-community bridge._
- **Should `Serveur` be split into smaller, more focused modules?**
  _Cohesion score 0.06013048845000882 - nodes in this community are weakly interconnected._
- **Why does `API locale du hub` connect `API locale du hub` to `Hub NestorIA (README)`, `ADR-0005 : Jetons d'identité émis et vérifiés par le hub`, `Epic E01 : Le hub pilote en local des équipements simulés et la Freebox`, `arch-epic-tydom-natif.md`, `NestorIA : cahier des besoins (PRD)`?**
  _High betweenness centrality (0.028) - this node is a cross-community bridge._
- **Should `Charger` be split into smaller, more focused modules?**
  _Cohesion score 0.07965860597439545 - nodes in this community are weakly interconnected._