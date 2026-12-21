# Graph Report - NestorIA  (2026-12-22)

## Corpus Check
- 80 files · ~99,773 words
- Verdict: corpus is large enough that graph structure adds value.
- Unclassified: 38 file(s) not represented in the graph (top: .bru 30, (none) 4, .toml 2)
- WARNING: 38 of 154 files seen (25%) have no supported extractor and are missing from this graph entirely. It may look complete while representing only part of the codebase.

## Summary
- 1145 nodes · 3296 edges · 52 communities (46 shown, 6 thin omitted)
- Extraction: 87% EXTRACTED · 13% INFERRED · 0% AMBIGUOUS · INFERRED: 413 edges (avg confidence: 0.84)
- Token cost: 415,041 input · 0 output

## Graph Freshness
- Built from commit: `085ebd39`
- Run `git rev-parse HEAD` and compare to check if the graph is stale.
- Run `graphify update .` after code changes (no API cost).

## Community Hubs (Navigation)
- BMAD Template Listing
- Hub Go Packages & Imports
- BMAD Config Utilities
- Charger
- BMAD Config Resolution
- BMAD Module Table Parsing
- Faux
- Hub API Server & Fake deCONZ
- BMAD Spec Linting
- BMAD Ticket Tree Loading
- Hub API Integration Tests
- E2E Docker Compose Stack
- Adaptateur
- Hub Configuration Loading
- journal/robustesse_test.go
- Equipement
- Ticket Trace & Metadata Views
- PRD, Architecture & ADRs
- deCONZ Adapter Tests
- Dependency Auto-merge Workflow
- context.Context
- Ticket Script Core Helpers
- Epic E01 Stories & Plans
- Raspberry Pi Deployment
- Worktree Path Resolution
- Epic E01 : Le hub pilote en local des équipements simulés et la Freebox
- Adaptateur
- BMAD Customization Resolution
- BMAD Agent Roster
- jeton.go
- Playwright Test Package
- Future Epics & Capabilities
- modele.Equipement
- Erreur
- ADR-0002 : Zigbee2MQTT, bascule en une fois sur la ConBee III
- servir
- Skill Render Context
- story-fiabiliser-le-pilotage-local-du-hub-plan.md
- Skill Render Tables
- Zigbee2MQTT Value Conversion
- Adaptateur
- deCONZ Transitional Design
- Ticket Status Views
- BMAD Frontmatter Helpers
- Erreur
- emetteur
- Skill Directory Resolution
- Zigbee2MQTT Adapter
- demarrer
- Emetteur
- Diffuser

## God Nodes (most connected - your core abstractions)
1. `Adaptateur` - 38 edges
2. `Epic E01 : Le hub pilote en local des équipements simulés et la Freebox` - 36 edges
3. `Capacite` - 34 edges
4. `Serveur` - 32 edges
5. `appeler()` - 31 edges
6. `NestorIA : cahier des besoins (PRD)` - 31 edges
7. `with` - 30 edges
8. `Equipement` - 29 edges
9. `Adaptateur` - 28 edges
10. `Charger()` - 26 edges

## Surprising Connections (you probably didn't know these)
- `Vérification de conception` --references--> `Diffuser()`  [INFERRED]
  _bmad-output/initiative-nestor-ia/tickets/epic-socle-du-hub/tickets/story-piloter-des-groupes-natifs-plan.md → composants/hub/internal/pilotage/groupe.go
- `Code Map` --references--> `drapeaux()`  [INFERRED]
  _bmad-output/initiative-nestor-ia/tickets/epic-socle-du-hub/tickets/story-fiabiliser-le-pilotage-local-du-hub-plan.md → composants/hub/cmd/nestor-ia-hub/main.go
- `Code Map` --references--> `servir()`  [INFERRED]
  _bmad-output/initiative-nestor-ia/tickets/epic-socle-du-hub/tickets/story-fiabiliser-le-pilotage-local-du-hub-plan.md → composants/hub/cmd/nestor-ia-hub/main.go
- `Code Map` --references--> `verifierIdentite()`  [INFERRED]
  _bmad-output/initiative-nestor-ia/tickets/epic-socle-du-hub/tickets/story-piloter-des-groupes-natifs-plan.md → composants/hub/internal/config/config.go
- `Code Map` --references--> `Generer()`  [INFERRED]
  _bmad-output/initiative-nestor-ia/tickets/epic-socle-du-hub/tickets/story-fiabiliser-le-pilotage-local-du-hub-plan.md → composants/hub/internal/jeton/jeton.go

## Import Cycles
- None detected.

## Hyperedges (group relationships)
- **Identité locale hors ligne du hub** — docs_architecture_adr_0005_jetons_identite_emis_par_le_hub_clé_ed25519_du_hub, docs_architecture_adr_0005_jetons_identite_emis_par_le_hub_appairage, docs_architecture_adr_0005_jetons_identite_emis_par_le_hub_jeton_d_appareil, docs_architecture_adr_0005_jetons_identite_emis_par_le_hub_registre_des_appareils, docs_architecture_adr_0005_jetons_identite_emis_par_le_hub_révocation, docs_architecture_adr_0005_jetons_identite_emis_par_le_hub_borne_basse_de_l_heure [EXTRACTED 1.00]
- **Pilotage deCONZ derrière une interface de passerelle** — bmad_output_initiative_nestor_ia_tickets_epic_socle_du_hub_arch_epic_socle_du_hub_arch_epic_socle_du_hub_ad_1, bmad_output_initiative_nestor_ia_tickets_epic_socle_du_hub_arch_epic_socle_du_hub_arch_epic_socle_du_hub_ad_3, bmad_output_initiative_nestor_ia_tickets_epic_socle_du_hub_arch_epic_socle_du_hub_arch_epic_socle_du_hub_ad_4, bmad_output_initiative_nestor_ia_tickets_epic_socle_du_hub_arch_epic_socle_du_hub_arch_epic_socle_du_hub_ad_10, api_pilote, pilotage_multi, deconz_adaptateur [EXTRACTED 1.00]
- **Transition Zigbee de deCONZ vers Zigbee2MQTT** — docs_architecture_adr_0006_deconz_transitoire_deconz, docs_architecture_adr_0006_deconz_transitoire_adaptateur_deconz, docs_architecture_adr_0002_zigbee2mqtt_bascule_unique_bascule_unique, docs_architecture_adr_0002_zigbee2mqtt_bascule_unique_zigbee2mqtt, docs_architecture_adr_0002_zigbee2mqtt_bascule_unique_retour_arrière_deconz, docs_architecture_adr_0002_zigbee2mqtt_bascule_unique_conbee_iii [EXTRACTED 1.00]
- **Transition Zigbee : deCONZ, bascule Zigbee2MQTT et repli** — bmad_output_initiative_nestor_ia_prd_nestor_ia_prd_nestor_ia_oq_9, bmad_output_initiative_nestor_ia_prd_nestor_ia_prd_nestor_ia_e04, bmad_output_initiative_nestor_ia_prd_nestor_ia_prd_nestor_ia_deconz, bmad_output_initiative_nestor_ia_prd_nestor_ia_prd_nestor_ia_zigbee2mqtt, bmad_output_initiative_nestor_ia_tickets_epic_socle_du_hub_tickets_story_piloter_les_vrais_equipements_zigbee_par_deconz [EXTRACTED 1.00]
- **Garde-fous de l'IA** — bmad_output_initiative_nestor_ia_prd_nestor_ia_prd_nestor_ia_inv_4, bmad_output_initiative_nestor_ia_prd_nestor_ia_prd_nestor_ia_inv_5, bmad_output_initiative_nestor_ia_prd_nestor_ia_prd_nestor_ia_inv_11, bmad_output_initiative_nestor_ia_prd_nestor_ia_prd_nestor_ia_e09, bmad_output_initiative_nestor_ia_prd_nestor_ia_prd_nestor_ia_e10 [INFERRED 0.85]

## Communities (52 total, 6 thin omitted)

### Community 0 - "BMAD Template Listing"
Cohesion: 0.10
Nodes (12): cleRecu, premiereErreur(), ignoree(), TestValiderAdresse(), ValiderAdresse(), estDeconz(), TestIsolation(), fichierEquipements (+4 more)

### Community 1 - "Hub Go Packages & Imports"
Cohesion: 0.05
Nodes (114): Pilote, Review Triage Log, executer(), adresseLibre(), configuration(), ecrireConfiguration(), TestAide(), TestArretPendantUneCommande() (+106 more)

### Community 2 - "BMAD Config Utilities"
Cohesion: 0.09
Nodes (31): demandeCommande, Route, Serveur, vueGroupe, vueMesure, vuePiece, vueResultat, Code Map (+23 more)

### Community 3 - "Charger"
Cohesion: 0.09
Nodes (32): enregistrerProtocoles(), main(), TestMain(), Charger(), EnregistrerProtocole(), ligne(), lire(), lireAdresse() (+24 more)

### Community 4 - "BMAD Config Resolution"
Cohesion: 0.06
Nodes (36): BRANCHE, GH_TOKEN, PR, SHA, concurrency, if, name, permissions (+28 more)

### Community 5 - "BMAD Module Table Parsing"
Cohesion: 0.10
Nodes (30): Plan de build de la story 5 : équipements Zigbee par deCONZ, Hub NestorIA (README), Adaptateur Zigbee2MQTT, Faux deCONZ, ADR-0002 : Zigbee2MQTT, bascule en une fois sur la ConBee III, Clé ConBee III, Zigbee2MQTT, ADR-0006 : Pilotage transitoire des équipements Zigbee par l'API REST de deCONZ (+22 more)

### Community 6 - "Faux"
Cohesion: 0.05
Nodes (39): servirJusquALArret(), attendreArret(), env(), fauxDeconz(), main(), simulateurZ2M(), ecrire(), erreur() (+31 more)

### Community 7 - "Hub API Server & Fake deCONZ"
Cohesion: 0.10
Nodes (35): Travaux reportés (deferred-work), Initiative : NestorIA remplace Domoticz sans regret, Mémoire de l'initiative NestorIA (.memlog), NestorIA : cahier des besoins (PRD), OQ-10 : Identité hors ligne, Plan de build de la story 1 : équipement simulé, ADR-0001 : Go pour le hub et les services cloud, Go (+27 more)

### Community 8 - "BMAD Spec Linting"
Cohesion: 0.14
Nodes (14): AGENTS.md : consignes du projet NestorIA, Méthode BMAD, CLAUDE.md : règles Graphify, Graphify, Simulateur Zigbee2MQTT, configs, mosquitto, content (+6 more)

### Community 9 - "BMAD Ticket Tree Loading"
Cohesion: 0.16
Nodes (8): appel(), etat(), main(), commander(), main(), p95(), hote_local(), _hote_local()

### Community 10 - "Hub API Integration Tests"
Cohesion: 0.07
Nodes (27): with, build-args, cache, cache-dependency-path, check-latest, context, exit-code, fetch-depth (+19 more)

### Community 11 - "E2E Docker Compose Stack"
Cohesion: 0.08
Nodes (24): update-types, prefix, update-types, update-types, actions-mineures, docker-mineures, go-mineures, npm-mineures (+16 more)

### Community 12 - "Adaptateur"
Cohesion: 0.12
Nodes (16): adresseDe(), heureDeconz(), joignable(), rattachee(), TestRattachement(), numero(), surveiller(), urlFlux() (+8 more)

### Community 13 - "Hub Configuration Loading"
Cohesion: 0.09
Nodes (20): @playwright/test, @usebruno/cli, description, devDependencies, @playwright/test@1.66.1, @usebruno/cli@4.4.0, name, overrides (+12 more)

### Community 14 - "journal/robustesse_test.go"
Cohesion: 0.42
Nodes (8): actions(), ouvrir(), TestEntreeEnEchecEcriteALaFermeture(), TestEntreeEnEchecReecrite(), TestLigneCoupeePuisEntree(), TestPlaceInsuffisante(), TestRelectureCompactee(), TestTextesBornes()

### Community 15 - "Equipement"
Cohesion: 0.18
Nodes (22): depuisDeconz(), TestConversions(), versDeconz(), versLuminosite(), versNiveau(), equipement(), CapacitesDe(), TestCapacitesParType() (+14 more)

### Community 16 - "Ticket Trace & Metadata Views"
Cohesion: 0.13
Nodes (23): Box Tydom (Delta Dore), CAP-1 : Modèle d'équipement et groupes, CAP-11 : Exploitation, CAP-2 : Intégrations locales, CAP-3 : Présence et mode, CAP-5 : Supervision, CAP-6 : Accès distant et identités, CAP-7 : Application (+15 more)

### Community 17 - "PRD, Architecture & ADRs"
Cohesion: 0.17
Nodes (12): cap_drop, container_name, image, networks, ports, read_only, restart, security_opt (+4 more)

### Community 18 - "deCONZ Adapter Tests"
Cohesion: 0.15
Nodes (14): Script dzVents Zigbee_health, Script dzVents Zigbee_map, Alerte, Freebox OS, OKR-5 : Supervision des équipements, OQ-11 : Présence fiable, Présence (Présents / Absents), Raspberry Pi 3 (1 Go de RAM) (+6 more)

### Community 19 - "Dependency Auto-merge Workflow"
Cohesion: 0.18
Nodes (16): steps, HUB, NESTOR_IA_BIN_TESTS, PILE, SIM, SONAR_TOKEN, steps, steps (+8 more)

### Community 20 - "context.Context"
Cohesion: 0.21
Nodes (10): vueEquipement, satisfait(), copie(), MemeValeur(), attente, piloteLent, piloteTemoin, Capacite (+2 more)

### Community 21 - "Ticket Script Core Helpers"
Cohesion: 0.13
Nodes (17): Zigbee2MQTT (+ ConBee III), Exigences : industrialisation, images signées cosign et parité tracée (E01-REQ-32 à 34), Story 1 : Piloter en local un équipement simulé, NESTOR_IA_DECONZ_URL, NESTOR_IA_HUB_ID, environment, name, networks (+9 more)

### Community 22 - "Epic E01 Stories & Plans"
Cohesion: 0.15
Nodes (12): concurrency, cancel-in-progress, group, name, needs, runs-on, env, IMAGE_HUB (+4 more)

### Community 23 - "Raspberry Pi Deployment"
Cohesion: 0.20
Nodes (11): uniqueid, equipements, adresse, alias, id, murale, nom, pieceId (+3 more)

### Community 24 - "Worktree Path Resolution"
Cohesion: 0.17
Nodes (11): nom, uniqueid, equipements, adresse, alias, id, murale, nom (+3 more)

### Community 25 - "Epic E01 : Le hub pilote en local des équipements simulés et la Freebox"
Cohesion: 0.23
Nodes (12): CAP-10 : Messagerie Signal, CAP-4 : Scénarios et règles, CAP-9 : Assistant IA, E03 : Scénarios, mode et présence, E09 : Assistant IA, E10 : Suggestions et anticipation, E11 : Signal, Mode du domicile (Normal / Été / Vacances) (+4 more)

### Community 27 - "BMAD Customization Resolution"
Cohesion: 0.05
Nodes (45): source, target, cap_drop, command, environment, image, networks, read_only (+37 more)

### Community 29 - "jeton.go"
Cohesion: 0.19
Nodes (8): chargerOuCreerCle(), Charger(), Generer(), KIDDe(), poser(), TestCleFichier(), TestCleAtomique(), Cle

### Community 30 - "Playwright Test Package"
Cohesion: 0.22
Nodes (9): publication, permissions, contents, id-token, if, name, needs, permissions (+1 more)

### Community 31 - "Future Epics & Capabilities"
Cohesion: 0.26
Nodes (8): Nouveau(), TestAiguillageParProtocole(), TestProtocoleSansAdaptateur(), passerelleTransitoire, Inconnu, fausse, Multi, Passerelle

### Community 33 - "modele.Equipement"
Cohesion: 0.20
Nodes (9): Boundaries & Constraints, I/O & Edge-Case Matrix, Implementation Notes, Intent, Plan Change Log, Review Triage Log, Tasks & Acceptance, Verification (+1 more)

### Community 34 - "Erreur"
Cohesion: 0.25
Nodes (7): groupes, alias, famille, id, membres, nom, pieceId

### Community 35 - "ADR-0002 : Zigbee2MQTT, bascule en une fois sur la ConBee III"
Cohesion: 0.25
Nodes (7): groupes, alias, famille, id, membres, nom, pieceId

### Community 36 - "servir"
Cohesion: 0.33
Nodes (7): demarrerPasserelles(), drapeaux(), emettreJeton(), env(), lancer(), servir(), options

### Community 37 - "Skill Render Context"
Cohesion: 0.14
Nodes (15): Inventaire de parité Domoticz (OQ-7), Script dzVents global_data.lua, deCONZ, Groupe natif, Mesure de pièce, OQ-9 : Retour arrière de la bascule Zigbee par deCONZ, Conception technique de l'epic E01 : socle du hub, Exigences : équipements Zigbee réels par deCONZ (E01-REQ-35, 36, 38, 39, 51, 52) (+7 more)

### Community 38 - "story-fiabiliser-le-pilotage-local-du-hub-plan.md"
Cohesion: 0.15
Nodes (12): Boundaries & Constraints, Code Map, I/O & Edge-Case Matrix, Implementation Notes, Intent, Plan Change Log, Tasks & Acceptance, Verification (+4 more)

### Community 39 - "Skill Render Tables"
Cohesion: 0.33
Nodes (6): run, tests, working-directory, defaults, name, runs-on

### Community 40 - "Zigbee2MQTT Value Conversion"
Cohesion: 0.33
Nodes (5): pieces, alias, id, nom, ordre

### Community 41 - "Adaptateur"
Cohesion: 0.15
Nodes (6): copie(), lireDispo(), TestDisponibilite(), Disponibilite, Adaptateur, attente

### Community 42 - "deCONZ Transitional Design"
Cohesion: 0.40
Nodes (5): pieces, alias, id, nom, ordre

### Community 43 - "Ticket Status Views"
Cohesion: 0.40
Nodes (5): qualite, if, name, needs, runs-on

### Community 44 - "BMAD Frontmatter Helpers"
Cohesion: 0.40
Nodes (5): on, pull_request, push, workflow_dispatch, branches

### Community 46 - "emetteur"
Cohesion: 0.29
Nodes (9): emetteur(), revOK(), signer(), TestEmettreRefuse(), TestEmettreVerifier(), TestJetonsRefuses(), TestRevendicationsObligatoires(), TestToleranceHorloge() (+1 more)

### Community 49 - "demarrer"
Cohesion: 0.25
Nodes (7): demarrer(), envOu(), operationsNonCouvertes(), portLibre(), TestMain(), Ouvrir(), TestFichierEtRelecture()

### Community 50 - "Emetteur"
Cohesion: 0.47
Nodes (3): TestJetonHorlogeEnRetard(), Demande, Emetteur

### Community 51 - "Diffuser"
Cohesion: 0.40
Nodes (6): Diffuser(), Ordres(), TestOrdres(), Commandeur, Ordre, Resultat

## Knowledge Gaps
- **7 isolated node(s):** `github.com/vzwingma/NestorIA/composants/hub`, `Box Tydom (Delta Dore)`, `UJ-5 : Panne d'un équipement`, `OQ-10 : Identité hors ligne`, `Rust (alternative écartée)` (+2 more)
  These have ≤1 connection - possible missing edges or undocumented components. (Counts symbols only; 269 node(s) total have ≤1 connection when file, concept and rationale nodes are included.)
- **6 thin communities (<3 nodes) omitted from report** — run `graphify query` to explore isolated nodes.

## Suggested Questions
_Questions this graph is uniquely positioned to answer:_

- **Why does `Plan de build de la story 5 : équipements Zigbee par deCONZ` connect `BMAD Module Table Parsing` to `BMAD Template Listing`, `Skill Render Context`, `BMAD Spec Linting`, `Equipement`, `Ticket Script Core Helpers`?**
  _High betweenness centrality (0.109) - this node is a cross-community bridge._
- **What connects `github.com/vzwingma/NestorIA/composants/hub`, `Box Tydom (Delta Dore)`, `UJ-5 : Panne d'un équipement` to the rest of the system?**
  _7 weakly-connected nodes found - possible documentation gaps or missing edges._
- **Should `BMAD Template Listing` be split into smaller, more focused modules?**
  _Cohesion score 0.09616038056405028 - nodes in this community are weakly interconnected._
- **Why does `Conception technique de l'epic E01 : socle du hub` connect `Skill Render Context` to `BMAD Template Listing`, `BMAD Module Table Parsing`, `Faux`, `Hub API Server & Fake deCONZ`, `Ticket Trace & Metadata Views`, `deCONZ Adapter Tests`, `Ticket Script Core Helpers`, `Future Epics & Capabilities`?**
  _High betweenness centrality (0.077) - this node is a cross-community bridge._
- **Should `Hub Go Packages & Imports` be split into smaller, more focused modules?**
  _Cohesion score 0.05341935483870968 - nodes in this community are weakly interconnected._
- **Why does `services` connect `BMAD Customization Resolution` to `BMAD Spec Linting`?**
  _High betweenness centrality (0.055) - this node is a cross-community bridge._
- **Should `BMAD Config Utilities` be split into smaller, more focused modules?**
  _Cohesion score 0.08624708624708624 - nodes in this community are weakly interconnected._