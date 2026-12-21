# Graph Report - NestorIA  (2026-12-21)

## Corpus Check
- 69 files · ~85,853 words
- Verdict: corpus is large enough that graph structure adds value.
- Unclassified: 33 file(s) not represented in the graph (top: .bru 25, (none) 4, .toml 2)
- WARNING: 33 of 136 files seen (24%) have no supported extractor and are missing from this graph entirely. It may look complete while representing only part of the codebase.

## Summary
- 1062 nodes · 2899 edges · 45 communities (38 shown, 7 thin omitted)
- Extraction: 88% EXTRACTED · 12% INFERRED · 0% AMBIGUOUS · INFERRED: 339 edges (avg confidence: 0.84)
- Token cost: 415,041 input · 0 output

## Graph Freshness
- Built from commit: `0a11ef36`
- Run `git rev-parse HEAD` and compare to check if the graph is stale.
- Run `graphify update .` after code changes (no API cost).

## Community Hubs (Navigation)
- BMAD Template Listing
- Hub Go Packages & Imports
- BMAD Config Utilities
- Charger
- BMAD Config Resolution
- BMAD Module Table Parsing
- Adaptateur
- Hub API Server & Fake deCONZ
- BMAD Spec Linting
- BMAD Ticket Tree Loading
- Hub API Integration Tests
- E2E Docker Compose Stack
- time.Time
- Hub Configuration Loading
- Hub Tokens & Startup
- deconz/deconz_test.go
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
- .session
- Playwright Test Package
- Future Epics & Capabilities
- modele.Equipement
- Erreur
- ADR-0002 : Zigbee2MQTT, bascule en une fois sur la ConBee III
- Skill Render Context
- Ticket Move & Frontmatter Edit
- Skill Render Tables
- Zigbee2MQTT Value Conversion
- deCONZ Transitional Design
- Ticket Status Views
- BMAD Frontmatter Helpers
- Skill Directory Resolution
- Zigbee2MQTT Adapter

## God Nodes (most connected - your core abstractions)
1. `Adaptateur` - 38 edges
2. `Epic E01 : Le hub pilote en local des équipements simulés et la Freebox` - 36 edges
3. `NestorIA : cahier des besoins (PRD)` - 31 edges
4. `with` - 30 edges
5. `Adaptateur` - 28 edges
6. `appeler()` - 26 edges
7. `Conception technique de l'epic E01 : socle du hub` - 25 edges
8. `NestorIA : architecture cible` - 24 edges
9. `Serveur` - 23 edges
10. `attendreDispo()` - 23 edges

## Surprising Connections (you probably didn't know these)
- `Code Map` --references--> `Ouvrir()`  [INFERRED]
  _bmad-output/initiative-nestor-ia/tickets/epic-socle-du-hub/tickets/story-fiabiliser-le-pilotage-local-du-hub-plan.md → composants/hub/internal/journal/journal.go
- `Équipement` --references--> `murale`  [EXTRACTED]
  docs/hub/modele-donnees.md → config/equipements.yaml
- `Équipement` --references--> `protocole`  [EXTRACTED]
  docs/hub/modele-donnees.md → config/equipements.yaml
- `AD-1 : Une passerelle, un adaptateur` --references--> `Pilote`  [EXTRACTED]
  _bmad-output/initiative-nestor-ia/tickets/epic-socle-du-hub/arch-epic-socle-du-hub/arch-epic-socle-du-hub.md → composants/hub/internal/api/api.go
- `Registre de protocoles` --references--> `Protocole`  [EXTRACTED]
  _bmad-output/initiative-nestor-ia/tickets/epic-socle-du-hub/tickets/story-piloter-les-vrais-equipements-zigbee-par-deconz-plan.md → composants/hub/internal/config/config.go

## Import Cycles
- None detected.

## Hyperedges (group relationships)
- **Identité locale hors ligne du hub** — docs_architecture_adr_0005_jetons_identite_emis_par_le_hub_clé_ed25519_du_hub, docs_architecture_adr_0005_jetons_identite_emis_par_le_hub_appairage, docs_architecture_adr_0005_jetons_identite_emis_par_le_hub_jeton_d_appareil, docs_architecture_adr_0005_jetons_identite_emis_par_le_hub_registre_des_appareils, docs_architecture_adr_0005_jetons_identite_emis_par_le_hub_révocation, docs_architecture_adr_0005_jetons_identite_emis_par_le_hub_borne_basse_de_l_heure [EXTRACTED 1.00]
- **Pilotage deCONZ derrière une interface de passerelle** — bmad_output_initiative_nestor_ia_tickets_epic_socle_du_hub_arch_epic_socle_du_hub_arch_epic_socle_du_hub_ad_1, bmad_output_initiative_nestor_ia_tickets_epic_socle_du_hub_arch_epic_socle_du_hub_arch_epic_socle_du_hub_ad_3, bmad_output_initiative_nestor_ia_tickets_epic_socle_du_hub_arch_epic_socle_du_hub_arch_epic_socle_du_hub_ad_4, bmad_output_initiative_nestor_ia_tickets_epic_socle_du_hub_arch_epic_socle_du_hub_arch_epic_socle_du_hub_ad_10, api_pilote, pilotage_multi, deconz_adaptateur [EXTRACTED 1.00]
- **Transition Zigbee de deCONZ vers Zigbee2MQTT** — docs_architecture_adr_0006_deconz_transitoire_deconz, docs_architecture_adr_0006_deconz_transitoire_adaptateur_deconz, docs_architecture_adr_0002_zigbee2mqtt_bascule_unique_bascule_unique, docs_architecture_adr_0002_zigbee2mqtt_bascule_unique_zigbee2mqtt, docs_architecture_adr_0002_zigbee2mqtt_bascule_unique_retour_arrière_deconz, docs_architecture_adr_0002_zigbee2mqtt_bascule_unique_conbee_iii [EXTRACTED 1.00]
- **Transition Zigbee : deCONZ, bascule Zigbee2MQTT et repli** — bmad_output_initiative_nestor_ia_prd_nestor_ia_prd_nestor_ia_oq_9, bmad_output_initiative_nestor_ia_prd_nestor_ia_prd_nestor_ia_e04, bmad_output_initiative_nestor_ia_prd_nestor_ia_prd_nestor_ia_deconz, bmad_output_initiative_nestor_ia_prd_nestor_ia_prd_nestor_ia_zigbee2mqtt, bmad_output_initiative_nestor_ia_tickets_epic_socle_du_hub_tickets_story_piloter_les_vrais_equipements_zigbee_par_deconz [EXTRACTED 1.00]
- **Garde-fous de l'IA** — bmad_output_initiative_nestor_ia_prd_nestor_ia_prd_nestor_ia_inv_4, bmad_output_initiative_nestor_ia_prd_nestor_ia_prd_nestor_ia_inv_5, bmad_output_initiative_nestor_ia_prd_nestor_ia_prd_nestor_ia_inv_11, bmad_output_initiative_nestor_ia_prd_nestor_ia_prd_nestor_ia_e09, bmad_output_initiative_nestor_ia_prd_nestor_ia_prd_nestor_ia_e10 [INFERRED 0.85]

## Communities (45 total, 7 thin omitted)

### Community 0 - "BMAD Template Listing"
Cohesion: 0.08
Nodes (12): cleRecu, premiereErreur(), ignoree(), TestValiderAdresse(), ValiderAdresse(), estDeconz(), TestIsolation(), fichierEquipements (+4 more)

### Community 1 - "Hub Go Packages & Imports"
Cohesion: 0.07
Nodes (73): executer(), adresseLibre(), configuration(), ecrireConfiguration(), TestAide(), TestArretPendantUneCommande(), TestDelaiAccuseInvalide(), TestDemarrageDeconzSansMQTT() (+65 more)

### Community 2 - "BMAD Config Utilities"
Cohesion: 0.11
Nodes (16): Route, Serveur, vueMesure, vuePiece, ecrireJSON(), lireDemande(), methodeNonPrevue(), origine() (+8 more)

### Community 3 - "Charger"
Cohesion: 0.07
Nodes (34): enregistrerProtocoles(), main(), TestMain(), attendreArret(), env(), fauxDeconz(), main(), simulateurZ2M() (+26 more)

### Community 4 - "BMAD Config Resolution"
Cohesion: 0.06
Nodes (36): BRANCHE, GH_TOKEN, PR, SHA, concurrency, if, name, permissions (+28 more)

### Community 5 - "BMAD Module Table Parsing"
Cohesion: 0.12
Nodes (26): Plan de build de la story 5 : équipements Zigbee par deCONZ, Hub NestorIA (README), Adaptateur Zigbee2MQTT, Faux deCONZ, ADR-0006 : Pilotage transitoire des équipements Zigbee par l'API REST de deCONZ, Adaptateur deCONZ transitoire, Carte du maillage Zigbee, deCONZ (+18 more)

### Community 6 - "Adaptateur"
Cohesion: 0.05
Nodes (30): servirJusquALArret(), demarrerDeconz(), arrondi(), borne(), Demarrer(), TestArretRepete(), adresseLibre(), attendreQue() (+22 more)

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

### Community 12 - "time.Time"
Cohesion: 0.16
Nodes (13): adresseDe(), heureDeconz(), joignable(), rattachee(), satisfait(), TestRattachement(), numero(), MemeValeur() (+5 more)

### Community 13 - "Hub Configuration Loading"
Cohesion: 0.09
Nodes (20): @playwright/test, @usebruno/cli, description, devDependencies, @playwright/test@1.66.1, @usebruno/cli@4.4.0, name, overrides (+12 more)

### Community 14 - "Hub Tokens & Startup"
Cohesion: 0.12
Nodes (19): Pilote, hubIsole(), TestCommandeAnnulee(), finitSansSaut(), Ouvrir(), TestFichierEtRelecture(), tronquer(), actions() (+11 more)

### Community 15 - "deconz/deconz_test.go"
Cohesion: 0.15
Nodes (33): attendre(), commanderEnFond(), connecter(), demarrer(), demarrerSur(), non(), oui(), ouvrir() (+25 more)

### Community 16 - "Ticket Trace & Metadata Views"
Cohesion: 0.23
Nodes (12): CAP-10 : Messagerie Signal, CAP-4 : Scénarios et règles, CAP-9 : Assistant IA, E03 : Scénarios, mode et présence, E09 : Assistant IA, E10 : Suggestions et anticipation, E11 : Signal, Mode du domicile (Normal / Été / Vacances) (+4 more)

### Community 17 - "PRD, Architecture & ADRs"
Cohesion: 0.17
Nodes (12): cap_drop, container_name, image, networks, ports, read_only, restart, security_opt (+4 more)

### Community 18 - "deCONZ Adapter Tests"
Cohesion: 0.15
Nodes (14): Script dzVents Zigbee_health, Script dzVents Zigbee_map, Alerte, Freebox OS, OKR-5 : Supervision des équipements, OQ-11 : Présence fiable, Présence (Présents / Absents), Raspberry Pi 3 (1 Go de RAM) (+6 more)

### Community 19 - "Dependency Auto-merge Workflow"
Cohesion: 0.18
Nodes (16): steps, HUB, NESTOR_IA_BIN_TESTS, PILE, SIM, SONAR_TOKEN, steps, steps (+8 more)

### Community 21 - "Ticket Script Core Helpers"
Cohesion: 0.13
Nodes (18): Zigbee2MQTT (+ ConBee III), Exigences : industrialisation, images signées cosign et parité tracée (E01-REQ-32 à 34), Story 1 : Piloter en local un équipement simulé, NESTOR_IA_CONFIG, NESTOR_IA_DECONZ_URL, NESTOR_IA_HUB_ID, environment, name (+10 more)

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
Cohesion: 0.13
Nodes (23): Box Tydom (Delta Dore), CAP-1 : Modèle d'équipement et groupes, CAP-11 : Exploitation, CAP-2 : Intégrations locales, CAP-3 : Présence et mode, CAP-5 : Supervision, CAP-6 : Accès distant et identités, CAP-7 : Application (+15 more)

### Community 26 - "Adaptateur"
Cohesion: 0.17
Nodes (7): copie(), Nouveau(), TestOptionsInvalides(), Adaptateur, attente, Options, suiviRessource

### Community 27 - "BMAD Customization Resolution"
Cohesion: 0.05
Nodes (44): source, target, cap_drop, command, environment, image, networks, read_only (+36 more)

### Community 28 - "BMAD Agent Roster"
Cohesion: 0.47
Nodes (3): succesDeconz(), TestCleMasquee(), client

### Community 30 - "Playwright Test Package"
Cohesion: 0.22
Nodes (9): publication, permissions, contents, id-token, if, name, needs, permissions (+1 more)

### Community 33 - "modele.Equipement"
Cohesion: 0.12
Nodes (27): demandeCommande, vueEquipement, depuisDeconz(), TestConversions(), versDeconz(), versLuminosite(), versNiveau(), equipement() (+19 more)

### Community 35 - "ADR-0002 : Zigbee2MQTT, bascule en une fois sur la ConBee III"
Cohesion: 0.47
Nodes (4): ADR-0002 : Zigbee2MQTT, bascule en une fois sur la ConBee III, Clé ConBee III, Zigbee2MQTT, Feuille de route en quatre phases

### Community 37 - "Skill Render Context"
Cohesion: 0.13
Nodes (16): Inventaire de parité Domoticz (OQ-7), Script dzVents global_data.lua, deCONZ, Groupe natif, Mesure de pièce, OQ-9 : Retour arrière de la bascule Zigbee par deCONZ, Conception technique de l'epic E01 : socle du hub, Exigences : équipements Zigbee réels par deCONZ (E01-REQ-35, 36, 38, 39, 51, 52) (+8 more)

### Community 38 - "Ticket Move & Frontmatter Edit"
Cohesion: 0.08
Nodes (33): Boundaries & Constraints, Code Map, I/O & Edge-Case Matrix, Implementation Notes, Intent, Plan Change Log, Review Triage Log, Tasks & Acceptance (+25 more)

### Community 39 - "Skill Render Tables"
Cohesion: 0.33
Nodes (6): run, tests, working-directory, defaults, name, runs-on

### Community 40 - "Zigbee2MQTT Value Conversion"
Cohesion: 0.33
Nodes (5): pieces, alias, id, nom, ordre

### Community 42 - "deCONZ Transitional Design"
Cohesion: 0.40
Nodes (5): pieces, alias, id, nom, ordre

### Community 43 - "Ticket Status Views"
Cohesion: 0.40
Nodes (5): qualite, if, name, needs, runs-on

### Community 44 - "BMAD Frontmatter Helpers"
Cohesion: 0.40
Nodes (5): on, pull_request, push, workflow_dispatch, branches

## Knowledge Gaps
- **7 isolated node(s):** `github.com/vzwingma/NestorIA/composants/hub`, `UJ-5 : Panne d'un équipement`, `Box Tydom (Delta Dore)`, `OQ-10 : Identité hors ligne`, `Rust (alternative écartée)` (+2 more)
  These have ≤1 connection - possible missing edges or undocumented components. (Counts symbols only; 249 node(s) total have ≤1 connection when file, concept and rationale nodes are included.)
- **7 thin communities (<3 nodes) omitted from report** — run `graphify query` to explore isolated nodes.

## Suggested Questions
_Questions this graph is uniquely positioned to answer:_

- **Why does `Plan de build de la story 5 : équipements Zigbee par deCONZ` connect `BMAD Module Table Parsing` to `BMAD Template Listing`, `modele.Equipement`, `Skill Render Context`, `BMAD Spec Linting`, `Ticket Script Core Helpers`?**
  _High betweenness centrality (0.094) - this node is a cross-community bridge._
- **What connects `github.com/vzwingma/NestorIA/composants/hub`, `UJ-5 : Panne d'un équipement`, `Box Tydom (Delta Dore)` to the rest of the system?**
  _7 weakly-connected nodes found - possible documentation gaps or missing edges._
- **Should `BMAD Template Listing` be split into smaller, more focused modules?**
  _Cohesion score 0.08134302526825891 - nodes in this community are weakly interconnected._
- **Why does `Conception technique de l'epic E01 : socle du hub` connect `Skill Render Context` to `BMAD Template Listing`, `Charger`, `BMAD Module Table Parsing`, `Hub API Server & Fake deCONZ`, `deCONZ Adapter Tests`, `Ticket Script Core Helpers`, `Epic E01 : Le hub pilote en local des équipements simulés et la Freebox`, `Future Epics & Capabilities`?**
  _High betweenness centrality (0.076) - this node is a cross-community bridge._
- **Should `Hub Go Packages & Imports` be split into smaller, more focused modules?**
  _Cohesion score 0.07468354430379746 - nodes in this community are weakly interconnected._
- **Why does `Epic E01 : Le hub pilote en local des équipements simulés et la Freebox` connect `Epic E01 : Le hub pilote en local des équipements simulés et la Freebox` to `ADR-0002 : Zigbee2MQTT, bascule en une fois sur la ConBee III`, `Skill Render Context`, `BMAD Module Table Parsing`, `Hub API Server & Fake deCONZ`, `Ticket Trace & Metadata Views`, `deCONZ Adapter Tests`, `Ticket Script Core Helpers`?**
  _High betweenness centrality (0.051) - this node is a cross-community bridge._
- **Should `BMAD Config Utilities` be split into smaller, more focused modules?**
  _Cohesion score 0.10935143288084465 - nodes in this community are weakly interconnected._