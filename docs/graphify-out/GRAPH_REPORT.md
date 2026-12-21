# Graph Report - docs  (2026-12-21)

## Corpus Check
- cluster-only mode — file stats not available

## Summary
- 1819 nodes · 5029 edges · 73 communities (65 shown, 8 thin omitted)
- Extraction: 94% EXTRACTED · 6% INFERRED · 0% AMBIGUOUS · INFERRED: 283 edges (avg confidence: 0.85)
- Token cost: 0 input · 0 output

## Graph Freshness
- Built from commit: `a83ac476`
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
- Hub CI Workflow Jobs
- Skill Render List Formatting
- Test Device Config
- Token Issuer & deCONZ Time
- Presence & Freebox Story
- Multi-gateway Dispatch
- Hub CI Publishing Job
- Device State Snapshots
- Unlisted Device Reporting
- deCONZ HTTP Client
- Skill Render Text Type
- Security Invariants & Requirements
- Hub CI Test Job
- Test Room Config
- Customization File References
- Config Path Field Detection
- deCONZ Request Log Checks
- Hub CI Quality Job
- Hub CI Triggers
- Skill Lazy Context
- deCONZ Device Matching
- E2E Test Script
- Go Module Definition

## God Nodes (most connected - your core abstractions)
1. `ConfigError` - 55 edges
2. `TicketError` - 48 edges
3. `Epic E01 : Le hub pilote en local des équipements simulés et la Freebox` - 36 edges
4. `RenderError` - 31 edges
5. `NestorIA : cahier des besoins (PRD)` - 31 edges
6. `with` - 30 edges
7. `cmd_move()` - 27 edges
8. `Adaptateur` - 26 edges
9. `Equipement` - 24 edges
10. `find_project_root()` - 24 edges

## Surprising Connections (you probably didn't know these)
- `AD-9 : Faux deCONZ dans le simulateur` --references--> `Faux`  [INFERRED]
  _bmad-output/initiative-nestor-ia/tickets/epic-socle-du-hub/arch-epic-socle-du-hub/arch-epic-socle-du-hub.md → composants/hub/internal/deconz/faux/faux.go
- `Registre de protocoles` --references--> `Protocole`  [EXTRACTED]
  _bmad-output/initiative-nestor-ia/tickets/epic-socle-du-hub/tickets/story-piloter-les-vrais-equipements-zigbee-par-deconz-plan.md → composants/hub/internal/config/config.go
- `Conception technique de l'epic E01 : socle du hub` --references--> `Inconnu`  [EXTRACTED]
  _bmad-output/initiative-nestor-ia/tickets/epic-socle-du-hub/arch-epic-socle-du-hub/arch-epic-socle-du-hub.md → composants/hub/internal/modele/pilotage.go
- `Registre de protocoles` --references--> `ValiderAdresse()`  [EXTRACTED]
  _bmad-output/initiative-nestor-ia/tickets/epic-socle-du-hub/tickets/story-piloter-les-vrais-equipements-zigbee-par-deconz-plan.md → composants/hub/internal/deconz/conversion.go
- `Registre de protocoles` --references--> `EnregistrerProtocole()`  [EXTRACTED]
  _bmad-output/initiative-nestor-ia/tickets/epic-socle-du-hub/tickets/story-piloter-les-vrais-equipements-zigbee-par-deconz-plan.md → composants/hub/internal/config/config.go

## Import Cycles
- None detected.

## Hyperedges (group relationships)
- **Chaîne de publication du hub (CI, signature, branche deploy, Portainer)** — docs_exploitation_deploiement_tests_de_bout_en_bout, docs_exploitation_obsolescence_contrôles_de_vulnérabilités, docs_exploitation_deploiement_images_signées_cosign, docs_exploitation_deploiement_branche_deploy, docs_exploitation_deploiement_portainer [EXTRACTED 1.00]
- **Identité locale hors ligne du hub** — docs_architecture_adr_0005_jetons_identite_emis_par_le_hub_clé_ed25519_du_hub, docs_architecture_adr_0005_jetons_identite_emis_par_le_hub_appairage, docs_architecture_adr_0005_jetons_identite_emis_par_le_hub_jeton_d_appareil, docs_architecture_adr_0005_jetons_identite_emis_par_le_hub_registre_des_appareils, docs_architecture_adr_0005_jetons_identite_emis_par_le_hub_révocation, docs_architecture_adr_0005_jetons_identite_emis_par_le_hub_borne_basse_de_l_heure [EXTRACTED 1.00]
- **Pilotage deCONZ derrière une interface de passerelle** — bmad_output_initiative_nestor_ia_tickets_epic_socle_du_hub_arch_epic_socle_du_hub_arch_epic_socle_du_hub_ad_1, bmad_output_initiative_nestor_ia_tickets_epic_socle_du_hub_arch_epic_socle_du_hub_arch_epic_socle_du_hub_ad_3, bmad_output_initiative_nestor_ia_tickets_epic_socle_du_hub_arch_epic_socle_du_hub_arch_epic_socle_du_hub_ad_4, bmad_output_initiative_nestor_ia_tickets_epic_socle_du_hub_arch_epic_socle_du_hub_arch_epic_socle_du_hub_ad_10, api_pilote, pilotage_multi, deconz_adaptateur [EXTRACTED 1.00]
- **Transition Zigbee de deCONZ vers Zigbee2MQTT** — docs_architecture_adr_0006_deconz_transitoire_deconz, docs_architecture_adr_0006_deconz_transitoire_adaptateur_deconz, docs_architecture_adr_0002_zigbee2mqtt_bascule_unique_bascule_unique, docs_architecture_adr_0002_zigbee2mqtt_bascule_unique_zigbee2mqtt, docs_architecture_adr_0002_zigbee2mqtt_bascule_unique_retour_arrière_deconz, docs_architecture_adr_0002_zigbee2mqtt_bascule_unique_conbee_iii [EXTRACTED 1.00]
- **Transition Zigbee : deCONZ, bascule Zigbee2MQTT et repli** — bmad_output_initiative_nestor_ia_prd_nestor_ia_prd_nestor_ia_oq_9, bmad_output_initiative_nestor_ia_prd_nestor_ia_prd_nestor_ia_e04, bmad_output_initiative_nestor_ia_prd_nestor_ia_prd_nestor_ia_deconz, bmad_output_initiative_nestor_ia_prd_nestor_ia_prd_nestor_ia_zigbee2mqtt, bmad_output_initiative_nestor_ia_tickets_epic_socle_du_hub_tickets_story_piloter_les_vrais_equipements_zigbee_par_deconz [EXTRACTED 1.00]
- **Garde-fous de l'IA** — bmad_output_initiative_nestor_ia_prd_nestor_ia_prd_nestor_ia_inv_4, bmad_output_initiative_nestor_ia_prd_nestor_ia_prd_nestor_ia_inv_5, bmad_output_initiative_nestor_ia_prd_nestor_ia_prd_nestor_ia_inv_11, bmad_output_initiative_nestor_ia_prd_nestor_ia_prd_nestor_ia_e09, bmad_output_initiative_nestor_ia_prd_nestor_ia_prd_nestor_ia_e10 [INFERRED 0.85]

## Communities (73 total, 8 thin omitted)

### Community 0 - "BMAD Template Listing"
Cohesion: 0.12
Nodes (6): cleRecu, premiereErreur(), ignoree(), erreurDeconz, evenement, ressource

### Community 1 - "Hub Go Packages & Imports"
Cohesion: 0.05
Nodes (38): dump(), _Dumper, _FlowLists, _key(), load(), Quoted, set_fields(), split() (+30 more)

### Community 2 - "BMAD Config Utilities"
Cohesion: 0.07
Nodes (39): Module, read_document(), split(), build_index(), _cell(), collect(), collect_custom_knowledge(), collect_custom_templates() (+31 more)

### Community 3 - "BMAD Environment Detection"
Cohesion: 0.07
Nodes (37): ConfigError, _dedupe_strings(), normalize_harness_slug(), _normalize_model_entry_dict(), _normalize_tag_list(), parse_literal_string_list(), parse_model_entries(), resolve_models() (+29 more)

### Community 4 - "BMAD Config Resolution"
Cohesion: 0.05
Nodes (34): absolute(), absolute_lint(), beside(), beside_lint(), body(), built_ids(), drop_sections(), fetch_url() (+26 more)

### Community 5 - "BMAD Module Table Parsing"
Cohesion: 0.08
Nodes (43): absent_records(), compare_prerelease(), compare_semver(), ConfigDefault, ConfigQuestion, conflicting_question_key(), grouped(), is_skill() (+35 more)

### Community 6 - "BMAD Knowledge Index"
Cohesion: 0.07
Nodes (34): _anchor_layer_paths(), _walk(), _anchor_single_path(), apply_worktree_path_fallbacks(), _walk(), discover_default_skill_roots(), _discover_module_schemas(), find_bmad_roots() (+26 more)

### Community 7 - "Hub API Server & Fake deCONZ"
Cohesion: 0.10
Nodes (17): Route, Serveur, ecrireJSON(), origine(), probleme(), ecrire(), erreur(), fusionner() (+9 more)

### Community 8 - "BMAD Spec Linting"
Cohesion: 0.09
Nodes (33): _check_cycles(), visit(), _child_container_target(), cmd_add(), declared_after(), entry_block(), epic_folders(), _flag() (+25 more)

### Community 9 - "BMAD Ticket Tree Loading"
Cohesion: 0.05
Nodes (45): source, target, cap_drop, command, environment, image, networks, read_only (+37 more)

### Community 10 - "Hub API Integration Tests"
Cohesion: 0.11
Nodes (34): Travaux reportés (deferred-work), Initiative : NestorIA remplace Domoticz sans regret, Mémoire de l'initiative NestorIA (.memlog), NestorIA : cahier des besoins (PRD), CAP-5 : Supervision, Domoticz (existant), E04 : Bascule Zigbee2MQTT, E12 : Exploitation et arrêt de Domoticz (+26 more)

### Community 11 - "E2E Docker Compose Stack"
Cohesion: 0.12
Nodes (29): _check_missing_file_refs(), _check_rules_file_for_skill(), _check_skill_override_file(), _collect_table_keys_and_open_prefixes(), _detect_keyed_merge_field(), _extract_capabilities_table(), _extract_concrete_file_refs(), _extract_project_relative() (+21 more)

### Community 12 - "Hub API & Data Model Docs"
Cohesion: 0.09
Nodes (23): central_config_layers(), central_config_layers_for_roots(), check_central_config(), _enrich_with_tooling(), expand_config_path(), _filter_tool_entries(), load_central_config(), merge_layers() (+15 more)

### Community 13 - "Hub Configuration Loading"
Cohesion: 0.12
Nodes (36): commander(), etatDe(), mesuresParPiece(), signer(), TestAllumerLumiere(), TestCapaciteAbsente(), TestCapteurOuverture(), TestCommandeRemplacee() (+28 more)

### Community 14 - "Hub Tokens & Startup"
Cohesion: 0.13
Nodes (32): TestValiderAdresse(), ValiderAdresse(), Nouveau(), attendre(), demarrer(), demarrerSur(), non(), oui() (+24 more)

### Community 15 - "Ticket Project Root Discovery"
Cohesion: 0.13
Nodes (28): active_initiative(), central_config(), container_of(), find_bmad_roots(), _find_git_common_dir(), _find_git_repo_root(), _find_linked_workspace_root(), find_project_root() (+20 more)

### Community 16 - "Ticket Trace & Metadata Views"
Cohesion: 0.13
Nodes (29): body_of(), _check_child_covers(), _container_has_okr_story_coverage(), _container_invariants(), container_metadata(), container_named(), _container_okrs(), _container_spec_meta() (+21 more)

### Community 17 - "PRD, Architecture & ADRs"
Cohesion: 0.06
Nodes (36): BRANCHE, GH_TOKEN, PR, SHA, concurrency, if, name, permissions (+28 more)

### Community 18 - "deCONZ Adapter Tests"
Cohesion: 0.08
Nodes (26): vueMesure, vuePiece, Charger(), EnregistrerProtocole(), ligne(), lire(), lireAdresse(), nomsProtocoles() (+18 more)

### Community 19 - "Dependency Auto-merge Workflow"
Cohesion: 0.08
Nodes (21): _companion_template(), _context_exists(), _expand_ref_candidates(), _extract_project_relative(), file_unknown(), fm_list(), _is_container_dir(), is_path() (+13 more)

### Community 20 - "Latency Scripts & Setup Check"
Cohesion: 0.13
Nodes (20): _ArgumentParser, _canonical_json(), _check_persistent_layers(), _declares(), _dot_skill_roots(), _hash_bytes(), _is_skill_dir(), _json_scalar() (+12 more)

### Community 21 - "Ticket Script Core Helpers"
Cohesion: 0.14
Nodes (23): by_tracker_id(), cmd_body(), cmd_find(), cmd_mark(), cmd_mirror(), cmd_next(), cmd_note(), cmd_pull() (+15 more)

### Community 22 - "Epic E01 Stories & Plans"
Cohesion: 0.09
Nodes (28): uniqueid, equipements, adresse, alias, id, murale, nom, pieceId (+20 more)

### Community 23 - "Raspberry Pi Deployment"
Cohesion: 0.10
Nodes (29): Box Tydom (Delta Dore), CAP-1 : Modèle d'équipement et groupes, CAP-10 : Messagerie Signal, CAP-11 : Exploitation, CAP-2 : Intégrations locales, CAP-3 : Présence et mode, CAP-4 : Scénarios et règles, CAP-6 : Accès distant et identités (+21 more)

### Community 24 - "Worktree Path Resolution"
Cohesion: 0.09
Nodes (29): NESTOR_IA_DECONZ_CLE, NESTOR_IA_DECONZ_URL, NESTOR_IA_HUB_ID, cap_drop, container_name, environment, image, networks (+21 more)

### Community 25 - "Ticket CLI Commands"
Cohesion: 0.11
Nodes (18): chargerOuCreerCle(), TestMain(), demarrer(), envOu(), operationsNonCouvertes(), portLibre(), TestMain(), Charger() (+10 more)

### Community 26 - "Hub CI Action Inputs"
Cohesion: 0.07
Nodes (27): with, build-args, cache, cache-dependency-path, check-latest, context, exit-code, fetch-depth (+19 more)

### Community 27 - "BMAD Customization Resolution"
Cohesion: 0.12
Nodes (21): AGENTS.md : consignes du projet NestorIA, Méthode BMAD, CLAUDE.md : règles Graphify, Graphify, Hub NestorIA (README), Adaptateur Zigbee2MQTT, Faux deCONZ, Simulateur Zigbee2MQTT (+13 more)

### Community 28 - "BMAD Agent Roster"
Cohesion: 0.08
Nodes (24): update-types, prefix, update-types, update-types, actions-mineures, docker-mineures, go-mineures, npm-mineures (+16 more)

### Community 29 - "Dependabot Update Groups"
Cohesion: 0.14
Nodes (13): project_team_config_path(), project_user_config_path(), worktree_fallback_user_config_candidate(), _atomic_write_text(), _is_link(), _lower_layers_for_scope(), _public_file_mode(), scan_tool_skills() (+5 more)

### Community 30 - "Playwright Test Package"
Cohesion: 0.17
Nodes (8): appel(), etat(), main(), commander(), main(), p95(), hote_local(), _hote_local()

### Community 31 - "Future Epics & Capabilities"
Cohesion: 0.15
Nodes (13): check_customization(), has_matching_custom_rule(), _resolve_personal_custom_file(), worktree_fallback_custom_file_path(), worktree_fallback_user_config_path(), candidate_project_roots(), extract_key(), has_override() (+5 more)

### Community 32 - "Skill Customization Binding"
Cohesion: 0.21
Nodes (14): _bind_customization(), _find_config_values(), _invocation_customization(), _keyed_by_code(), _lookup(), RenderError, _require_keyed_tables(), _require_review_layers() (+6 more)

### Community 33 - "Skill Rendering Pipeline"
Cohesion: 0.11
Nodes (19): Go, signal-cli, AWS IoT Core, Cognito, Hub local, Plan de contrôle AWS, Appairage d'un téléphone, Clé Ed25519 du hub (+11 more)

### Community 34 - "Zigbee2MQTT Migration & E2E"
Cohesion: 0.09
Nodes (19): @playwright/test, @usebruno/cli, description, devDependencies, @playwright/test@1.66.1, @usebruno/cli@4.4.0, name, overrides (+11 more)

### Community 35 - "deCONZ Adapter Session Loop"
Cohesion: 0.17
Nodes (16): Inventaire de parité Domoticz (OQ-7), Script dzVents global_data.lua, Script dzVents Zigbee_health, Script dzVents Zigbee_map, deCONZ, Groupe natif, Mesure de pièce, OQ-9 : Retour arrière de la bascule Zigbee par deCONZ (+8 more)

### Community 36 - "Device Capabilities & Commands"
Cohesion: 0.14
Nodes (10): adresseDe(), concerne(), joignable(), rattachee(), TestRattachement(), numero(), surveiller(), Adaptateur (+2 more)

### Community 37 - "Skill Render Context"
Cohesion: 0.17
Nodes (10): install_command(), add_group(), add_member(), agent_identity(), apply_central_agents(), _brief_intro(), brief_report(), collect() (+2 more)

### Community 38 - "Ticket Move & Frontmatter Edit"
Cohesion: 0.19
Nodes (18): equipement(), CapacitesDe(), TestCapacitesParType(), TestCommandable(), etatInitial(), DepuisZ2M(), commande(), eq() (+10 more)

### Community 39 - "Skill Render Tables"
Cohesion: 0.27
Nodes (9): demandeCommande, vueEquipement, satisfait(), versDeconz(), copie(), Capacite, definition, Etat (+1 more)

### Community 40 - "Zigbee2MQTT Value Conversion"
Cohesion: 0.12
Nodes (5): render_pass(), _render_sources(), _RenderContext, _SourceLoader, _template_location()

### Community 41 - "Device Simulator"
Cohesion: 0.14
Nodes (11): cmd_move(), is_sibling(), names_moved(), new_ref(), own_ref(), edit_frontmatter(), encode_like(), _id() (+3 more)

### Community 42 - "deCONZ Transitional Design"
Cohesion: 0.15
Nodes (4): _ConfigTable, _CustomizationTable, _Derived, _Table

### Community 43 - "Ticket Status Views"
Cohesion: 0.18
Nodes (12): classify(), counts(), cross_epic_after(), done_keys(), in_scope(), longest_remaining_chain(), chain(), next_view() (+4 more)

### Community 44 - "BMAD Frontmatter Helpers"
Cohesion: 0.20
Nodes (8): MemeValeur(), copie(), lireDispo(), Nouveau(), TestDisponibilite(), Disponibilite, Adaptateur, Options

### Community 45 - "Hub CI Job Steps"
Cohesion: 0.18
Nodes (16): steps, HUB, NESTOR_IA_BIN_TESTS, PILE, SIM, SONAR_TOKEN, steps, steps (+8 more)

### Community 46 - "Contract & Isolation Tests"
Cohesion: 0.25
Nodes (7): Pilote, demarrerDeconz(), passerelleTransitoire, Inconnu, fausse, Multi, Passerelle

### Community 47 - "Skill Directory Resolution"
Cohesion: 0.16
Nodes (5): estDeconz(), TestIsolation(), operationsOpenAPI(), TestBrunoParRoute(), TestRoutesEtOpenAPI()

### Community 48 - "Zigbee2MQTT Adapter"
Cohesion: 0.30
Nodes (6): arrondi(), borne(), Demarrer(), appareil, Equipement, Simulateur

### Community 49 - "Hub CI Workflow Jobs"
Cohesion: 0.20
Nodes (12): demarrerPasserelles(), drapeaux(), emettreJeton(), enregistrerProtocoles(), env(), executer(), main(), servir() (+4 more)

### Community 50 - "Skill Render List Formatting"
Cohesion: 0.15
Nodes (12): concurrency, cancel-in-progress, group, name, needs, runs-on, env, IMAGE_HUB (+4 more)

### Community 51 - "Test Device Config"
Cohesion: 0.18
Nodes (5): _format_markdown_list(), _format_review_layers(), _LayerList, _MarkdownList, _TableList

### Community 52 - "Token Issuer & deCONZ Time"
Cohesion: 0.29
Nodes (6): dependency_notes(), install_command(), lookup(), owed(), record_in_view(), report()

### Community 53 - "Presence & Freebox Story"
Cohesion: 0.17
Nodes (11): nom, uniqueid, equipements, adresse, alias, id, murale, nom (+3 more)

### Community 54 - "Multi-gateway Dispatch"
Cohesion: 0.25
Nodes (7): depuisDeconz(), heureDeconz(), TestConversions(), versLuminosite(), versNiveau(), Demande, Emetteur

### Community 55 - "Hub CI Publishing Job"
Cohesion: 0.24
Nodes (8): Alerte, Freebox OS, OQ-11 : Présence fiable, Présence (Présents / Absents), UJ-2 : Départ et retour, UJ-5 : Panne d'un équipement, Exigences : Freebox et présence (E01-REQ-16 à 24, 49, 50, 54), Story 3 : Connaître la présence et la connexion par la Freebox

### Community 57 - "Unlisted Device Reporting"
Cohesion: 0.22
Nodes (9): publication, permissions, contents, id-token, if, name, needs, permissions (+1 more)

### Community 60 - "Security Invariants & Requirements"
Cohesion: 0.29
Nodes (6): configs, mosquitto, content, internal, networks, nestor-ia

### Community 61 - "Hub CI Test Job"
Cohesion: 0.47
Nodes (5): attendreArret(), env(), fauxDeconz(), main(), simulateurZ2M()

### Community 62 - "Test Room Config"
Cohesion: 0.33
Nodes (6): run, tests, working-directory, defaults, name, runs-on

### Community 63 - "Customization File References"
Cohesion: 0.33
Nodes (5): pieces, alias, id, nom, ordre

### Community 64 - "Config Path Field Detection"
Cohesion: 0.50
Nodes (3): _anchor_customization_file_refs(), _rewrite_str(), _walk()

### Community 65 - "deCONZ Request Log Checks"
Cohesion: 0.60
Nodes (5): init(), journalDeconz(), lireJournalDeconz(), requetesDeconzInterdites(), Requete

### Community 66 - "Hub CI Quality Job"
Cohesion: 0.40
Nodes (5): qualite, if, name, needs, runs-on

### Community 67 - "Hub CI Triggers"
Cohesion: 0.40
Nodes (5): on, pull_request, push, workflow_dispatch, branches

## Knowledge Gaps
- **7 isolated node(s):** `github.com/vzwingma/NestorIA/composants/hub`, `OQ-10 : Identité hors ligne`, `Rust (alternative écartée)`, `CallMeBot (écarté)`, `Home Assistant + couche maison (écarté)` (+2 more)
  These have ≤1 connection - possible missing edges or undocumented components. (Counts symbols only; 533 node(s) total have ≤1 connection when file, concept and rationale nodes are included.)
- **8 thin communities (<3 nodes) omitted from report** — run `graphify query` to explore isolated nodes.

## Suggested Questions
_Questions this graph is uniquely positioned to answer:_

- **Why does `Plan de build de la story 5 : équipements Zigbee par deCONZ` connect `deCONZ Adapter Session Loop` to `BMAD Template Listing`, `Ticket Move & Frontmatter Edit`, `Epic E01 Stories & Plans`, `Worktree Path Resolution`, `BMAD Customization Resolution`, `Security Invariants & Requirements`?**
  _High betweenness centrality (0.026) - this node is a cross-community bridge._
- **Are the 9 inferred relationships involving `ConfigError` (e.g. with `main()` and `collect_custom_knowledge()`) actually correct?**
  _`ConfigError` has 9 INFERRED edges - model-reasoned connections that need verification._
- **What connects `github.com/vzwingma/NestorIA/composants/hub`, `OQ-10 : Identité hors ligne`, `Rust (alternative écartée)` to the rest of the system?**
  _7 weakly-connected nodes found - possible documentation gaps or missing edges._
- **Should `BMAD Template Listing` be split into smaller, more focused modules?**
  _Cohesion score 0.1206308610400682 - nodes in this community are weakly interconnected._
- **Why does `services` connect `BMAD Ticket Tree Loading` to `Security Invariants & Requirements`?**
  _High betweenness centrality (0.017) - this node is a cross-community bridge._
- **Should `Hub Go Packages & Imports` be split into smaller, more focused modules?**
  _Cohesion score 0.05029838022165388 - nodes in this community are weakly interconnected._
- **Why does `Conception technique de l'epic E01 : socle du hub` connect `deCONZ Adapter Session Loop` to `BMAD Template Listing`, `Hub API Integration Tests`, `Contract & Isolation Tests`, `deCONZ Adapter Tests`, `Epic E01 Stories & Plans`, `Raspberry Pi Deployment`, `Worktree Path Resolution`, `Hub CI Test Job`?**
  _High betweenness centrality (0.017) - this node is a cross-community bridge._