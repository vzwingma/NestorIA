# Graph Report - docs  (2026-12-21)

## Corpus Check
- cluster-only mode — file stats not available

## Summary
- 924 nodes · 2346 edges · 49 communities (43 shown, 6 thin omitted)
- Extraction: 90% EXTRACTED · 10% INFERRED · 0% AMBIGUOUS · INFERRED: 241 edges (avg confidence: 0.84)
- Token cost: 0 input · 0 output

## Graph Freshness
- Built from commit: `62c351bb`
- Run `git rev-parse HEAD` and compare to check if the graph is stale.
- Run `graphify update .` after code changes (no API cost).

## Community Hubs (Navigation)
- BMAD Template Listing
- Hub Go Packages & Imports
- BMAD Config Utilities
- BMAD Environment Detection
- BMAD Config Resolution
- BMAD Module Table Parsing
- BMAD Knowledge Index
- Hub API Server & Fake deCONZ
- BMAD Spec Linting
- BMAD Ticket Tree Loading
- Hub API Integration Tests
- E2E Docker Compose Stack
- Hub API & Data Model Docs
- Hub Configuration Loading
- Hub Tokens & Startup
- Ticket Project Root Discovery
- Ticket Trace & Metadata Views
- PRD, Architecture & ADRs
- deCONZ Adapter Tests
- Dependency Auto-merge Workflow
- Latency Scripts & Setup Check
- Ticket Script Core Helpers
- Epic E01 Stories & Plans
- Raspberry Pi Deployment
- Worktree Path Resolution
- Ticket CLI Commands
- Hub CI Action Inputs
- BMAD Customization Resolution
- BMAD Agent Roster
- Dependabot Update Groups
- Playwright Test Package
- Future Epics & Capabilities
- Skill Customization Binding
- Skill Rendering Pipeline
- Zigbee2MQTT Migration & E2E
- deCONZ Adapter Session Loop
- Device Capabilities & Commands
- Skill Render Context
- Ticket Move & Frontmatter Edit
- Skill Render Tables
- Zigbee2MQTT Value Conversion
- Device Simulator
- deCONZ Transitional Design
- Ticket Status Views
- BMAD Frontmatter Helpers
- Hub CI Job Steps
- Contract & Isolation Tests
- Skill Directory Resolution
- Zigbee2MQTT Adapter

## God Nodes (most connected - your core abstractions)
1. `Epic E01 : Le hub pilote en local des équipements simulés et la Freebox` - 36 edges
2. `NestorIA : cahier des besoins (PRD)` - 31 edges
3. `with` - 30 edges
4. `Adaptateur` - 26 edges
5. `Equipement` - 24 edges
6. `Conception technique de l'epic E01 : socle du hub` - 24 edges
7. `NestorIA : architecture cible` - 24 edges
8. `Serveur` - 23 edges
9. `Déploiement du hub sur le Raspberry Pi` - 23 edges
10. `Adaptateur` - 21 edges

## Surprising Connections (you probably didn't know these)
- `AD-9 : Faux deCONZ dans le simulateur` --references--> `Faux`  [INFERRED]
  _bmad-output/initiative-nestor-ia/tickets/epic-socle-du-hub/arch-epic-socle-du-hub/arch-epic-socle-du-hub.md → composants/hub/internal/deconz/faux/faux.go
- `Équipement` --references--> `murale`  [EXTRACTED]
  docs/hub/modele-donnees.md → config/equipements.yaml
- `Équipement` --references--> `protocole`  [EXTRACTED]
  docs/hub/modele-donnees.md → config/equipements.yaml
- `Registre de protocoles` --references--> `Protocole`  [EXTRACTED]
  _bmad-output/initiative-nestor-ia/tickets/epic-socle-du-hub/tickets/story-piloter-les-vrais-equipements-zigbee-par-deconz-plan.md → composants/hub/internal/config/config.go
- `Conception technique de l'epic E01 : socle du hub` --references--> `Inconnu`  [EXTRACTED]
  _bmad-output/initiative-nestor-ia/tickets/epic-socle-du-hub/arch-epic-socle-du-hub/arch-epic-socle-du-hub.md → composants/hub/internal/modele/pilotage.go

## Import Cycles
- None detected.

## Hyperedges (group relationships)
- **Chaîne de publication du hub (CI, signature, branche deploy, Portainer)** — docs_exploitation_deploiement_tests_de_bout_en_bout, docs_exploitation_obsolescence_contrôles_de_vulnérabilités, docs_exploitation_deploiement_images_signées_cosign, docs_exploitation_deploiement_branche_deploy, docs_exploitation_deploiement_portainer [EXTRACTED 1.00]
- **Identité locale hors ligne du hub** — docs_architecture_adr_0005_jetons_identite_emis_par_le_hub_clé_ed25519_du_hub, docs_architecture_adr_0005_jetons_identite_emis_par_le_hub_appairage, docs_architecture_adr_0005_jetons_identite_emis_par_le_hub_jeton_d_appareil, docs_architecture_adr_0005_jetons_identite_emis_par_le_hub_registre_des_appareils, docs_architecture_adr_0005_jetons_identite_emis_par_le_hub_révocation, docs_architecture_adr_0005_jetons_identite_emis_par_le_hub_borne_basse_de_l_heure [EXTRACTED 1.00]
- **Pilotage deCONZ derrière une interface de passerelle** — bmad_output_initiative_nestor_ia_tickets_epic_socle_du_hub_arch_epic_socle_du_hub_arch_epic_socle_du_hub_ad_1, bmad_output_initiative_nestor_ia_tickets_epic_socle_du_hub_arch_epic_socle_du_hub_arch_epic_socle_du_hub_ad_3, bmad_output_initiative_nestor_ia_tickets_epic_socle_du_hub_arch_epic_socle_du_hub_arch_epic_socle_du_hub_ad_4, bmad_output_initiative_nestor_ia_tickets_epic_socle_du_hub_arch_epic_socle_du_hub_arch_epic_socle_du_hub_ad_10, api_pilote, pilotage_multi, deconz_adaptateur [EXTRACTED 1.00]
- **Transition Zigbee de deCONZ vers Zigbee2MQTT** — docs_architecture_adr_0006_deconz_transitoire_deconz, docs_architecture_adr_0006_deconz_transitoire_adaptateur_deconz, docs_architecture_adr_0002_zigbee2mqtt_bascule_unique_bascule_unique, docs_architecture_adr_0002_zigbee2mqtt_bascule_unique_zigbee2mqtt, docs_architecture_adr_0002_zigbee2mqtt_bascule_unique_retour_arrière_deconz, docs_architecture_adr_0002_zigbee2mqtt_bascule_unique_conbee_iii [EXTRACTED 1.00]
- **Transition Zigbee : deCONZ, bascule Zigbee2MQTT et repli** — bmad_output_initiative_nestor_ia_prd_nestor_ia_prd_nestor_ia_oq_9, bmad_output_initiative_nestor_ia_prd_nestor_ia_prd_nestor_ia_e04, bmad_output_initiative_nestor_ia_prd_nestor_ia_prd_nestor_ia_deconz, bmad_output_initiative_nestor_ia_prd_nestor_ia_prd_nestor_ia_zigbee2mqtt, bmad_output_initiative_nestor_ia_tickets_epic_socle_du_hub_tickets_story_piloter_les_vrais_equipements_zigbee_par_deconz [EXTRACTED 1.00]
- **Garde-fous de l'IA** — bmad_output_initiative_nestor_ia_prd_nestor_ia_prd_nestor_ia_inv_4, bmad_output_initiative_nestor_ia_prd_nestor_ia_prd_nestor_ia_inv_5, bmad_output_initiative_nestor_ia_prd_nestor_ia_prd_nestor_ia_inv_11, bmad_output_initiative_nestor_ia_prd_nestor_ia_prd_nestor_ia_e09, bmad_output_initiative_nestor_ia_prd_nestor_ia_prd_nestor_ia_e10 [INFERRED 0.85]

## Communities (49 total, 6 thin omitted)

### Community 0 - "BMAD Template Listing"
Cohesion: 0.07
Nodes (17): cleRecu, premiereErreur(), ignoree(), TestValiderAdresse(), ValiderAdresse(), estDeconz(), TestIsolation(), operationsOpenAPI() (+9 more)

### Community 1 - "Hub Go Packages & Imports"
Cohesion: 0.07
Nodes (68): Nouveau(), attendre(), demarrer(), demarrerSur(), non(), oui(), TestAllumerLumiereNiveauMemorise(), TestCapteurClimat() (+60 more)

### Community 2 - "BMAD Config Utilities"
Cohesion: 0.08
Nodes (24): Route, Serveur, vueMesure, vuePiece, ecrireJSON(), origine(), probleme(), ecrire() (+16 more)

### Community 3 - "BMAD Environment Detection"
Cohesion: 0.06
Nodes (44): chargerOuCreerCle(), demarrerPasserelles(), drapeaux(), emettreJeton(), enregistrerProtocoles(), env(), executer(), main() (+36 more)

### Community 4 - "BMAD Config Resolution"
Cohesion: 0.06
Nodes (36): BRANCHE, GH_TOKEN, PR, SHA, concurrency, if, name, permissions (+28 more)

### Community 5 - "BMAD Module Table Parsing"
Cohesion: 0.12
Nodes (25): Script dzVents global_data.lua, deCONZ, OQ-9 : Retour arrière de la bascule Zigbee par deCONZ, Conception technique de l'epic E01 : socle du hub, Story 5 : Piloter les vrais équipements Zigbee par deCONZ, Plan de build de la story 5 : équipements Zigbee par deCONZ, Hub NestorIA (README), ADR-0006 : Pilotage transitoire des équipements Zigbee par l'API REST de deCONZ (+17 more)

### Community 6 - "BMAD Knowledge Index"
Cohesion: 0.11
Nodes (19): attendreArret(), env(), fauxDeconz(), main(), simulateurZ2M(), demarrerDeconz(), arrondi(), borne() (+11 more)

### Community 7 - "Hub API Server & Fake deCONZ"
Cohesion: 0.11
Nodes (30): Travaux reportés (deferred-work), OQ-10 : Identité hors ligne, Story 6 : Fiabiliser le pilotage local du hub, Story 2 : Piloter des groupes natifs, Story 1 : Piloter en local un équipement simulé, Plan de build de la story 1 : équipement simulé, ADR-0001 : Go pour le hub et les services cloud, Go (+22 more)

### Community 8 - "BMAD Spec Linting"
Cohesion: 0.09
Nodes (29): NESTOR_IA_DECONZ_CLE, NESTOR_IA_DECONZ_URL, NESTOR_IA_HUB_ID, cap_drop, container_name, environment, image, networks (+21 more)

### Community 9 - "BMAD Ticket Tree Loading"
Cohesion: 0.16
Nodes (8): appel(), etat(), main(), commander(), main(), p95(), hote_local(), _hote_local()

### Community 10 - "Hub API Integration Tests"
Cohesion: 0.07
Nodes (27): with, build-args, cache, cache-dependency-path, check-latest, context, exit-code, fetch-depth (+19 more)

### Community 11 - "E2E Docker Compose Stack"
Cohesion: 0.08
Nodes (24): update-types, prefix, update-types, update-types, actions-mineures, docker-mineures, go-mineures, npm-mineures (+16 more)

### Community 12 - "Hub API & Data Model Docs"
Cohesion: 0.13
Nodes (12): adresseDe(), concerne(), joignable(), rattachee(), TestRattachement(), numero(), surveiller(), TestURLFlux() (+4 more)

### Community 13 - "Hub Configuration Loading"
Cohesion: 0.09
Nodes (19): @playwright/test, @usebruno/cli, description, devDependencies, @playwright/test@1.66.1, @usebruno/cli@4.4.0, name, overrides (+11 more)

### Community 14 - "Hub Tokens & Startup"
Cohesion: 0.15
Nodes (15): Initiative : NestorIA remplace Domoticz sans regret, Mémoire de l'initiative NestorIA (.memlog), Inventaire de parité Domoticz (OQ-7), NestorIA : cahier des besoins (PRD), CAP-7 : Application, Domoticz (existant), Groupe natif, OKR-3 : Réactivité (p95 ≤ 160 ms en local) (+7 more)

### Community 15 - "Ticket Project Root Discovery"
Cohesion: 0.15
Nodes (16): Box Tydom (Delta Dore), CAP-1 : Modèle d'équipement et groupes, CAP-11 : Exploitation, CAP-2 : Intégrations locales, CAP-3 : Présence et mode, CAP-5 : Supervision, E02 : Tydom natif, E04 : Bascule Zigbee2MQTT (+8 more)

### Community 16 - "Ticket Trace & Metadata Views"
Cohesion: 0.16
Nodes (18): CAP-10 : Messagerie Signal, CAP-4 : Scénarios et règles, CAP-6 : Accès distant et identités, CAP-8 : Historique et énergie, CAP-9 : Assistant IA, E03 : Scénarios, mode et présence, E05 : Accès distant sécurisé, E06 : Application v1 (+10 more)

### Community 17 - "PRD, Architecture & ADRs"
Cohesion: 0.23
Nodes (17): equipement(), CapacitesDe(), TestCapacitesParType(), TestCommandable(), DepuisZ2M(), commande(), eq(), TestCapacitesHorsEquipementIgnorees() (+9 more)

### Community 18 - "deCONZ Adapter Tests"
Cohesion: 0.15
Nodes (14): Script dzVents Zigbee_health, Script dzVents Zigbee_map, Alerte, Freebox OS, OKR-5 : Supervision des équipements, OQ-11 : Présence fiable, Présence (Présents / Absents), Raspberry Pi 3 (1 Go de RAM) (+6 more)

### Community 19 - "Dependency Auto-merge Workflow"
Cohesion: 0.18
Nodes (16): steps, HUB, NESTOR_IA_BIN_TESTS, PILE, SIM, SONAR_TOKEN, steps, steps (+8 more)

### Community 20 - "Latency Scripts & Setup Check"
Cohesion: 0.33
Nodes (7): demandeCommande, vueEquipement, satisfait(), copie(), Capacite, definition, Etat

### Community 21 - "Ticket Script Core Helpers"
Cohesion: 0.19
Nodes (13): Adaptateur Zigbee2MQTT, Faux deCONZ, Simulateur Zigbee2MQTT, ADR-0002 : Zigbee2MQTT, bascule en une fois sur la ConBee III, Clé ConBee III, Broker Mosquitto, Zigbee2MQTT, Adaptateur deCONZ transitoire (+5 more)

### Community 22 - "Epic E01 Stories & Plans"
Cohesion: 0.15
Nodes (12): concurrency, cancel-in-progress, group, name, needs, runs-on, env, IMAGE_HUB (+4 more)

### Community 23 - "Raspberry Pi Deployment"
Cohesion: 0.20
Nodes (7): MemeValeur(), copie(), lireDispo(), TestDisponibilite(), Disponibilite, Adaptateur, attente

### Community 24 - "Worktree Path Resolution"
Cohesion: 0.17
Nodes (11): nom, uniqueid, equipements, adresse, alias, id, murale, nom (+3 more)

### Community 25 - "Ticket CLI Commands"
Cohesion: 0.20
Nodes (11): uniqueid, equipements, adresse, alias, id, murale, nom, pieceId (+3 more)

### Community 26 - "Hub CI Action Inputs"
Cohesion: 0.40
Nodes (3): Pilote, Instantane, Multi

### Community 27 - "BMAD Customization Resolution"
Cohesion: 0.24
Nodes (10): CI, NESTOR_IA_BIN, NESTOR_IA_BROKER, NESTOR_IA_CONFIG, NESTOR_IA_DECONZ_URL, NESTOR_IA_DONNEES, NESTOR_IA_HUB_ID, NESTOR_IA_URL (+2 more)

### Community 29 - "Dependabot Update Groups"
Cohesion: 0.22
Nodes (9): cap_drop, command, environment, image, networks, read_only, security_opt, NESTOR_IA_DECONZ_CLE (+1 more)

### Community 30 - "Playwright Test Package"
Cohesion: 0.22
Nodes (9): publication, permissions, contents, id-token, if, name, needs, permissions (+1 more)

### Community 32 - "Skill Customization Binding"
Cohesion: 0.25
Nodes (8): sim, cap_drop, command, depends_on, image, networks, read_only, security_opt

### Community 33 - "Skill Rendering Pipeline"
Cohesion: 0.29
Nodes (6): configs, mosquitto, content, internal, networks, nestor-ia

### Community 34 - "Zigbee2MQTT Migration & E2E"
Cohesion: 0.29
Nodes (7): source, target, configs, image, networks, services, mosquitto

### Community 35 - "deCONZ Adapter Session Loop"
Cohesion: 0.29
Nodes (7): tests, command, depends_on, image, networks, volumes, working_dir

### Community 36 - "Device Capabilities & Commands"
Cohesion: 0.47
Nodes (5): AGENTS.md : consignes du projet NestorIA, Méthode BMAD, CLAUDE.md : règles Graphify, Graphify, Nommage

### Community 37 - "Skill Render Context"
Cohesion: 0.40
Nodes (3): Mesure de pièce, Exigences : équipements Zigbee réels par deCONZ (E01-REQ-35, 36, 38, 39, 51, 52), Exigences : fiabilité du pilotage local (E01-REQ-57 à 76)

### Community 39 - "Skill Render Tables"
Cohesion: 0.33
Nodes (6): run, tests, working-directory, defaults, name, runs-on

### Community 40 - "Zigbee2MQTT Value Conversion"
Cohesion: 0.33
Nodes (5): pieces, alias, id, nom, ordre

### Community 41 - "Device Simulator"
Cohesion: 0.60
Nodes (5): depuisDeconz(), TestConversions(), versDeconz(), versLuminosite(), versNiveau()

### Community 42 - "deCONZ Transitional Design"
Cohesion: 0.40
Nodes (5): pieces, alias, id, nom, ordre

### Community 43 - "Ticket Status Views"
Cohesion: 0.40
Nodes (5): qualite, if, name, needs, runs-on

### Community 44 - "BMAD Frontmatter Helpers"
Cohesion: 0.40
Nodes (5): on, pull_request, push, workflow_dispatch, branches

### Community 45 - "Hub CI Job Steps"
Cohesion: 0.50
Nodes (4): depends_on, image, ports, hub

## Knowledge Gaps
- **7 isolated node(s):** `github.com/vzwingma/NestorIA/composants/hub`, `CallMeBot (écarté)`, `Home Assistant + couche maison (écarté)`, `Box Tydom (Delta Dore)`, `UJ-5 : Panne d'un équipement` (+2 more)
  These have ≤1 connection - possible missing edges or undocumented components. (Counts symbols only; 237 node(s) total have ≤1 connection when file, concept and rationale nodes are included.)
- **6 thin communities (<3 nodes) omitted from report** — run `graphify query` to explore isolated nodes.

## Suggested Questions
_Questions this graph is uniquely positioned to answer:_

- **Why does `Plan de build de la story 5 : équipements Zigbee par deCONZ` connect `BMAD Module Table Parsing` to `BMAD Template Listing`, `PRD, Architecture & ADRs`, `BMAD Spec Linting`, `Skill Rendering Pipeline`?**
  _High betweenness centrality (0.115) - this node is a cross-community bridge._
- **What connects `github.com/vzwingma/NestorIA/composants/hub`, `CallMeBot (écarté)`, `Home Assistant + couche maison (écarté)` to the rest of the system?**
  _7 weakly-connected nodes found - possible documentation gaps or missing edges._
- **Should `BMAD Template Listing` be split into smaller, more focused modules?**
  _Cohesion score 0.06964152352501866 - nodes in this community are weakly interconnected._
- **Why does `Conception technique de l'epic E01 : socle du hub` connect `BMAD Module Table Parsing` to `BMAD Template Listing`, `Skill Render Context`, `BMAD Knowledge Index`, `Hub API Server & Fake deCONZ`, `BMAD Spec Linting`, `Hub Tokens & Startup`, `Ticket Project Root Discovery`, `deCONZ Adapter Tests`, `Hub CI Action Inputs`, `Future Epics & Capabilities`?**
  _High betweenness centrality (0.093) - this node is a cross-community bridge._
- **Should `Hub Go Packages & Imports` be split into smaller, more focused modules?**
  _Cohesion score 0.07367737747484583 - nodes in this community are weakly interconnected._
- **Why does `services` connect `Zigbee2MQTT Migration & E2E` to `Skill Customization Binding`, `Skill Rendering Pipeline`, `deCONZ Adapter Session Loop`, `Hub CI Job Steps`, `Dependabot Update Groups`?**
  _High betweenness centrality (0.060) - this node is a cross-community bridge._
- **Should `BMAD Config Utilities` be split into smaller, more focused modules?**
  _Cohesion score 0.08418079096045197 - nodes in this community are weakly interconnected._