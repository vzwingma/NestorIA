# Graph Report - NestorIA  (2026-12-21)

## Corpus Check
- 103 files · ~127,111 words
- Verdict: corpus is large enough that graph structure adds value.
- Unclassified: 28 file(s) not represented in the graph (top: .bru 17, (none) 6, .toml 3)
- WARNING: 28 of 131 files seen (21%) have no supported extractor and are missing from this graph entirely. It may look complete while representing only part of the codebase.

## Summary
- 1820 nodes · 5029 edges · 73 communities (64 shown, 9 thin omitted)
- Extraction: 94% EXTRACTED · 6% INFERRED · 0% AMBIGUOUS · INFERRED: 283 edges (avg confidence: 0.85)
- Token cost: 415,041 input · 0 output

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
9. `load_tree()` - 24 edges
10. `find_project_root()` - 24 edges

## Surprising Connections (you probably didn't know these)
- `AD-9 : Faux deCONZ dans le simulateur` --references--> `Faux`  [INFERRED]
  _bmad-output/initiative-nestor-ia/tickets/epic-socle-du-hub/arch-epic-socle-du-hub/arch-epic-socle-du-hub.md → composants/hub/internal/deconz/faux/faux.go
- `AD-9 : Faux deCONZ dans le simulateur` --references--> `fauxDeconz()`  [INFERRED]
  _bmad-output/initiative-nestor-ia/tickets/epic-socle-du-hub/arch-epic-socle-du-hub/arch-epic-socle-du-hub.md → composants/hub/cmd/nestor-ia-sim/main.go
- `AD-1 : Une passerelle, un adaptateur` --references--> `Pilote`  [EXTRACTED]
  _bmad-output/initiative-nestor-ia/tickets/epic-socle-du-hub/arch-epic-socle-du-hub/arch-epic-socle-du-hub.md → composants/hub/internal/api/api.go
- `Plan de build de la story 1 : équipement simulé` --references--> `Ouvrir()`  [EXTRACTED]
  _bmad-output/initiative-nestor-ia/tickets/epic-socle-du-hub/tickets/story-piloter-en-local-un-equipement-simule-plan.md → composants/hub/internal/journal/journal.go
- `Conception technique de l'epic E01 : socle du hub` --references--> `Inconnu`  [EXTRACTED]
  _bmad-output/initiative-nestor-ia/tickets/epic-socle-du-hub/arch-epic-socle-du-hub/arch-epic-socle-du-hub.md → composants/hub/internal/modele/pilotage.go

## Import Cycles
- None detected.

## Hyperedges (group relationships)
- **Pilotage deCONZ derrière une interface de passerelle** — bmad_output_initiative_nestor_ia_tickets_epic_socle_du_hub_arch_epic_socle_du_hub_arch_epic_socle_du_hub_ad_1, bmad_output_initiative_nestor_ia_tickets_epic_socle_du_hub_arch_epic_socle_du_hub_arch_epic_socle_du_hub_ad_3, bmad_output_initiative_nestor_ia_tickets_epic_socle_du_hub_arch_epic_socle_du_hub_arch_epic_socle_du_hub_ad_4, bmad_output_initiative_nestor_ia_tickets_epic_socle_du_hub_arch_epic_socle_du_hub_arch_epic_socle_du_hub_ad_10, api_pilote, pilotage_multi, deconz_adaptateur [EXTRACTED 1.00]
- **Garde-fous de l'IA** — bmad_output_initiative_nestor_ia_prd_nestor_ia_prd_nestor_ia_inv_4, bmad_output_initiative_nestor_ia_prd_nestor_ia_prd_nestor_ia_inv_5, bmad_output_initiative_nestor_ia_prd_nestor_ia_prd_nestor_ia_inv_11, bmad_output_initiative_nestor_ia_prd_nestor_ia_prd_nestor_ia_e09, bmad_output_initiative_nestor_ia_prd_nestor_ia_prd_nestor_ia_e10 [INFERRED 0.85]
- **Transition Zigbee : deCONZ, bascule Zigbee2MQTT et repli** — bmad_output_initiative_nestor_ia_prd_nestor_ia_prd_nestor_ia_oq_9, bmad_output_initiative_nestor_ia_prd_nestor_ia_prd_nestor_ia_e04, bmad_output_initiative_nestor_ia_prd_nestor_ia_prd_nestor_ia_deconz, bmad_output_initiative_nestor_ia_prd_nestor_ia_prd_nestor_ia_zigbee2mqtt, bmad_output_initiative_nestor_ia_tickets_epic_socle_du_hub_tickets_story_piloter_les_vrais_equipements_zigbee_par_deconz [EXTRACTED 1.00]
- **Chaîne de publication du hub (CI, signature, branche deploy, Portainer)** — docs_exploitation_deploiement_tests_de_bout_en_bout, docs_exploitation_obsolescence_contrôles_de_vulnérabilités, docs_exploitation_deploiement_images_signées_cosign, docs_exploitation_deploiement_branche_deploy, docs_exploitation_deploiement_portainer [EXTRACTED 1.00]
- **Identité locale hors ligne du hub** — docs_architecture_adr_0005_jetons_identite_emis_par_le_hub_clé_ed25519_du_hub, docs_architecture_adr_0005_jetons_identite_emis_par_le_hub_appairage, docs_architecture_adr_0005_jetons_identite_emis_par_le_hub_jeton_d_appareil, docs_architecture_adr_0005_jetons_identite_emis_par_le_hub_registre_des_appareils, docs_architecture_adr_0005_jetons_identite_emis_par_le_hub_révocation, docs_architecture_adr_0005_jetons_identite_emis_par_le_hub_borne_basse_de_l_heure [EXTRACTED 1.00]
- **Transition Zigbee de deCONZ vers Zigbee2MQTT** — docs_architecture_adr_0006_deconz_transitoire_deconz, docs_architecture_adr_0006_deconz_transitoire_adaptateur_deconz, docs_architecture_adr_0002_zigbee2mqtt_bascule_unique_bascule_unique, docs_architecture_adr_0002_zigbee2mqtt_bascule_unique_zigbee2mqtt, docs_architecture_adr_0002_zigbee2mqtt_bascule_unique_retour_arrière_deconz, docs_architecture_adr_0002_zigbee2mqtt_bascule_unique_conbee_iii [EXTRACTED 1.00]

## Communities (73 total, 9 thin omitted)

### Community 0 - "BMAD Template Listing"
Cohesion: 0.05
Nodes (38): split(), collect_custom_templates(), absolute(), absolute_lint(), beside(), beside_lint(), body(), built_ids() (+30 more)

### Community 1 - "Hub Go Packages & Imports"
Cohesion: 0.11
Nodes (8): cleRecu, premiereErreur(), ignoree(), TestNormaliserValeur(), NormaliserValeur(), erreurDeconz, evenement, ressource

### Community 2 - "BMAD Config Utilities"
Cohesion: 0.10
Nodes (43): _anchor_layer_paths(), _anchor_single_path(), central_config_layers(), central_config_layers_for_roots(), check_central_config(), check_customization(), _check_missing_file_refs(), _check_rules_file_for_skill() (+35 more)

### Community 3 - "BMAD Environment Detection"
Cohesion: 0.07
Nodes (36): normalize_harness_slug(), project_user_config_path(), worktree_fallback_user_config_candidate(), _atomic_write_text(), _catalog_match_order(), classify_models(), _compact_tier_entries(), detect_harness_hint() (+28 more)

### Community 4 - "BMAD Config Resolution"
Cohesion: 0.06
Nodes (35): apply_worktree_path_fallbacks(), ConfigError, _dedupe_strings(), _enrich_with_tooling(), expand_config_path(), _extract_capabilities_table(), _filter_tool_entries(), merge_layers() (+27 more)

### Community 5 - "BMAD Module Table Parsing"
Cohesion: 0.08
Nodes (40): absent_records(), compare_prerelease(), compare_semver(), ConfigDefault, ConfigQuestion, conflicting_question_key(), grouped(), is_skill() (+32 more)

### Community 6 - "BMAD Knowledge Index"
Cohesion: 0.08
Nodes (33): read_document(), find_worktree_root(), build_index(), _cell(), collect(), collect_custom_knowledge(), _dedupe_roots(), discover_roots() (+25 more)

### Community 7 - "Hub API Server & Fake deCONZ"
Cohesion: 0.10
Nodes (17): Pilote, Route, Serveur, ecrireJSON(), origine(), probleme(), ecrire(), erreur() (+9 more)

### Community 8 - "BMAD Spec Linting"
Cohesion: 0.07
Nodes (29): dump(), _Dumper, _FlowLists, _key(), load(), Quoted, set_fields(), split() (+21 more)

### Community 9 - "BMAD Ticket Tree Loading"
Cohesion: 0.09
Nodes (33): _check_cycles(), visit(), _child_container_target(), cmd_add(), declared_after(), entry_block(), epic_folders(), _flag() (+25 more)

### Community 10 - "Hub API Integration Tests"
Cohesion: 0.14
Nodes (39): commander(), etatDe(), mesuresParPiece(), signer(), TestAllumerLumiere(), TestCapaciteAbsente(), TestCapteurOuverture(), TestCommandeRemplacee() (+31 more)

### Community 11 - "E2E Docker Compose Stack"
Cohesion: 0.05
Nodes (44): source, target, cap_drop, command, environment, image, networks, read_only (+36 more)

### Community 12 - "Hub API & Data Model Docs"
Cohesion: 0.08
Nodes (36): Hub NestorIA (README), Adaptateur Zigbee2MQTT, uniqueid, equipements, adresse, alias, id, murale (+28 more)

### Community 13 - "Hub Configuration Loading"
Cohesion: 0.07
Nodes (30): vueMesure, vuePiece, enregistrerProtocoles(), main(), Charger(), EnregistrerProtocole(), ligne(), lire() (+22 more)

### Community 14 - "Hub Tokens & Startup"
Cohesion: 0.09
Nodes (24): chargerOuCreerCle(), drapeaux(), emettreJeton(), env(), executer(), servir(), TestMain(), demarrer() (+16 more)

### Community 15 - "Ticket Project Root Discovery"
Cohesion: 0.13
Nodes (28): active_initiative(), central_config(), container_of(), find_bmad_roots(), _find_git_common_dir(), _find_git_repo_root(), _find_linked_workspace_root(), find_project_root() (+20 more)

### Community 16 - "Ticket Trace & Metadata Views"
Cohesion: 0.13
Nodes (29): body_of(), _check_child_covers(), _container_has_okr_story_coverage(), _container_invariants(), container_metadata(), container_named(), _container_okrs(), _container_spec_meta() (+21 more)

### Community 17 - "PRD, Architecture & ADRs"
Cohesion: 0.10
Nodes (34): Initiative : NestorIA remplace Domoticz sans regret, Mémoire de l'initiative NestorIA (.memlog), NestorIA : cahier des besoins (PRD), OQ-10 : Identité hors ligne, ADR-0001 : Go pour le hub et les services cloud, Go, Rust (alternative écartée), TypeScript (React Native / Expo) (+26 more)

### Community 18 - "deCONZ Adapter Tests"
Cohesion: 0.10
Nodes (32): attendreArret(), env(), fauxDeconz(), main(), simulateurZ2M(), attendre(), demarrer(), demarrerSur() (+24 more)

### Community 19 - "Dependency Auto-merge Workflow"
Cohesion: 0.06
Nodes (36): BRANCHE, GH_TOKEN, PR, SHA, concurrency, if, name, permissions (+28 more)

### Community 20 - "Latency Scripts & Setup Check"
Cohesion: 0.11
Nodes (14): dependency_notes(), install_command(), lookup(), owed(), record_in_view(), report(), appel(), etat() (+6 more)

### Community 21 - "Ticket Script Core Helpers"
Cohesion: 0.08
Nodes (21): _companion_template(), _context_exists(), _expand_ref_candidates(), _extract_project_relative(), file_unknown(), fm_list(), _is_container_dir(), is_path() (+13 more)

### Community 22 - "Epic E01 Stories & Plans"
Cohesion: 0.10
Nodes (31): Travaux reportés (deferred-work), Inventaire de parité Domoticz (OQ-7), Script dzVents Zigbee_health, Script dzVents Zigbee_map, Box Tydom (Delta Dore), CAP-1 : Modèle d'équipement et groupes, CAP-11 : Exploitation, CAP-2 : Intégrations locales (+23 more)

### Community 23 - "Raspberry Pi Deployment"
Cohesion: 0.08
Nodes (32): AGENTS.md : consignes du projet NestorIA, Méthode BMAD, CLAUDE.md : règles Graphify, Graphify, NESTOR_IA_DECONZ_URL, NESTOR_IA_HUB_ID, cap_drop, container_name (+24 more)

### Community 24 - "Worktree Path Resolution"
Cohesion: 0.09
Nodes (18): _extract_project_relative(), _find_git_common_dir(), find_linked_workspace_root(), find_local_bmad_root(), find_outer_workspace_root(), find_worktree_boundary(), find_worktree_main_root(), _find_worktree_roots() (+10 more)

### Community 25 - "Ticket CLI Commands"
Cohesion: 0.14
Nodes (23): by_tracker_id(), cmd_body(), cmd_find(), cmd_mark(), cmd_mirror(), cmd_next(), cmd_note(), cmd_pull() (+15 more)

### Community 26 - "Hub CI Action Inputs"
Cohesion: 0.07
Nodes (27): with, build-args, cache, cache-dependency-path, check-latest, context, exit-code, fetch-depth (+19 more)

### Community 27 - "BMAD Customization Resolution"
Cohesion: 0.13
Nodes (14): find_bmad_roots(), find_git_repo_root(), find_project_root(), _safe_exists(), _safe_is_symlink(), worktree_fallback_custom_file_candidate(), candidate_project_roots(), extract_key() (+6 more)

### Community 28 - "BMAD Agent Roster"
Cohesion: 0.15
Nodes (16): install_command(), manifest_problem(), Module, read_record(), scan(), parse_routing(), add_group(), add_member() (+8 more)

### Community 29 - "Dependabot Update Groups"
Cohesion: 0.08
Nodes (24): update-types, prefix, update-types, update-types, actions-mineures, docker-mineures, go-mineures, npm-mineures (+16 more)

### Community 30 - "Playwright Test Package"
Cohesion: 0.09
Nodes (19): @playwright/test, @usebruno/cli, description, devDependencies, @playwright/test@1.66.1, @usebruno/cli@4.4.0, name, overrides (+11 more)

### Community 31 - "Future Epics & Capabilities"
Cohesion: 0.14
Nodes (20): CAP-10 : Messagerie Signal, CAP-4 : Scénarios et règles, CAP-6 : Accès distant et identités, CAP-7 : Application, CAP-8 : Historique et énergie, CAP-9 : Assistant IA, E03 : Scénarios, mode et présence, E05 : Accès distant sécurisé (+12 more)

### Community 32 - "Skill Customization Binding"
Cohesion: 0.22
Nodes (14): _bind_customization(), _find_config_values(), _invocation_customization(), _keyed_by_code(), _lookup(), RenderError, _require_keyed_tables(), _require_review_layers() (+6 more)

### Community 33 - "Skill Rendering Pipeline"
Cohesion: 0.17
Nodes (12): _canonical_json(), _check_persistent_layers(), _declares(), _hash_bytes(), _json_scalar(), _leaf_paths(), _load_assets(), _load_sources() (+4 more)

### Community 34 - "Zigbee2MQTT Migration & E2E"
Cohesion: 0.12
Nodes (17): Faux deCONZ, Simulateur Zigbee2MQTT, configs, mosquitto, content, internal, networks, nestor-ia (+9 more)

### Community 35 - "deCONZ Adapter Session Loop"
Cohesion: 0.16
Nodes (7): concerne(), joignable(), numero(), surveiller(), Adaptateur, attente, cleRessource

### Community 36 - "Device Capabilities & Commands"
Cohesion: 0.27
Nodes (9): demandeCommande, vueEquipement, satisfait(), versDeconz(), copie(), Capacite, definition, Etat (+1 more)

### Community 37 - "Skill Render Context"
Cohesion: 0.12
Nodes (5): render_pass(), _render_sources(), _RenderContext, _SourceLoader, _template_location()

### Community 38 - "Ticket Move & Frontmatter Edit"
Cohesion: 0.14
Nodes (11): cmd_move(), is_sibling(), names_moved(), new_ref(), own_ref(), edit_frontmatter(), encode_like(), _id() (+3 more)

### Community 39 - "Skill Render Tables"
Cohesion: 0.14
Nodes (4): _ConfigTable, _CustomizationTable, _Derived, _Table

### Community 40 - "Zigbee2MQTT Value Conversion"
Cohesion: 0.22
Nodes (17): equipement(), CapacitesDe(), TestCapacitesParType(), TestCommandable(), etatInitial(), DepuisZ2M(), commande(), eq() (+9 more)

### Community 41 - "Device Simulator"
Cohesion: 0.23
Nodes (9): arrondi(), borne(), Demarrer(), Options, Demande, appareil, Equipement, Simulateur (+1 more)

### Community 42 - "deCONZ Transitional Design"
Cohesion: 0.22
Nodes (11): Script dzVents global_data.lua, deCONZ, Mesure de pièce, OKR-3 : Réactivité (p95 ≤ 160 ms en local), OQ-9 : Retour arrière de la bascule Zigbee par deCONZ, Conception technique de l'epic E01 : socle du hub, Exigences : équipements Zigbee réels par deCONZ (E01-REQ-35, 36, 38, 39, 51, 52), Exigences : fiabilité du pilotage local (E01-REQ-57 à 76) (+3 more)

### Community 43 - "Ticket Status Views"
Cohesion: 0.18
Nodes (12): classify(), counts(), cross_epic_after(), done_keys(), in_scope(), longest_remaining_chain(), chain(), next_view() (+4 more)

### Community 44 - "BMAD Frontmatter Helpers"
Cohesion: 0.17
Nodes (9): dump(), _Dumper, _FlowLists, _key(), load(), Quoted, set_fields(), _TypedLoader (+1 more)

### Community 45 - "Hub CI Job Steps"
Cohesion: 0.18
Nodes (16): steps, HUB, NESTOR_IA_BIN_TESTS, PILE, SIM, SONAR_TOKEN, steps, steps (+8 more)

### Community 46 - "Contract & Isolation Tests"
Cohesion: 0.16
Nodes (5): estDeconz(), TestIsolation(), operationsOpenAPI(), TestBrunoParRoute(), TestRoutesEtOpenAPI()

### Community 47 - "Skill Directory Resolution"
Cohesion: 0.22
Nodes (8): _ArgumentParser, _dot_skill_roots(), _is_skill_dir(), main(), report_owed_setup(), _resolve_project_root(), _resolve_skill_dir(), _unique_skill_matches()

### Community 48 - "Zigbee2MQTT Adapter"
Cohesion: 0.24
Nodes (6): MemeValeur(), lireDispo(), Nouveau(), TestDisponibilite(), Disponibilite, Adaptateur

### Community 49 - "Hub CI Workflow Jobs"
Cohesion: 0.15
Nodes (12): concurrency, cancel-in-progress, group, name, needs, runs-on, env, IMAGE_HUB (+4 more)

### Community 50 - "Skill Render List Formatting"
Cohesion: 0.18
Nodes (5): _format_markdown_list(), _format_review_layers(), _LayerList, _MarkdownList, _TableList

### Community 51 - "Test Device Config"
Cohesion: 0.17
Nodes (11): nom, uniqueid, equipements, adresse, alias, id, murale, nom (+3 more)

### Community 52 - "Token Issuer & deCONZ Time"
Cohesion: 0.25
Nodes (6): depuisDeconz(), heureDeconz(), TestConversions(), versLuminosite(), versNiveau(), Emetteur

### Community 53 - "Presence & Freebox Story"
Cohesion: 0.24
Nodes (8): Alerte, Freebox OS, OQ-11 : Présence fiable, Présence (Présents / Absents), UJ-2 : Départ et retour, UJ-5 : Panne d'un équipement, Exigences : Freebox et présence (E01-REQ-16 à 24, 49, 50, 54), Story 3 : Connaître la présence et la connexion par la Freebox

### Community 54 - "Multi-gateway Dispatch"
Cohesion: 0.42
Nodes (8): demarrerPasserelles(), Nouveau(), demarrerDeconz(), Nouveau(), passerelleTransitoire, Equipement, Multi, Passerelle

### Community 55 - "Hub CI Publishing Job"
Cohesion: 0.22
Nodes (9): publication, permissions, contents, id-token, if, name, needs, permissions (+1 more)

### Community 61 - "Hub CI Test Job"
Cohesion: 0.33
Nodes (6): run, tests, working-directory, defaults, name, runs-on

### Community 62 - "Test Room Config"
Cohesion: 0.33
Nodes (5): pieces, alias, id, nom, ordre

### Community 63 - "Customization File References"
Cohesion: 0.50
Nodes (3): _anchor_customization_file_refs(), _rewrite_str(), _walk()

### Community 64 - "Config Path Field Detection"
Cohesion: 0.40
Nodes (4): _walk(), _walk(), is_path_field(), _is_path_key()

### Community 65 - "deCONZ Request Log Checks"
Cohesion: 0.60
Nodes (5): init(), journalDeconz(), lireJournalDeconz(), requetesDeconzInterdites(), Requete

### Community 66 - "Hub CI Quality Job"
Cohesion: 0.40
Nodes (5): qualite, if, name, needs, runs-on

### Community 67 - "Hub CI Triggers"
Cohesion: 0.40
Nodes (5): on, pull_request, push, workflow_dispatch, branches

### Community 69 - "deCONZ Device Matching"
Cohesion: 0.67
Nodes (3): adresseDe(), rattachee(), TestRattachement()

## Knowledge Gaps
- **7 isolated node(s):** `github.com/vzwingma/NestorIA/composants/hub`, `OQ-10 : Identité hors ligne`, `UJ-5 : Panne d'un équipement`, `Box Tydom (Delta Dore)`, `Rust (alternative écartée)` (+2 more)
  These have ≤1 connection - possible missing edges or undocumented components. (Counts symbols only; 535 node(s) total have ≤1 connection when file, concept and rationale nodes are included.)
- **9 thin communities (<3 nodes) omitted from report** — run `graphify query` to explore isolated nodes.

## Suggested Questions
_Questions this graph is uniquely positioned to answer:_

- **Why does `Plan de build de la story 5 : équipements Zigbee par deCONZ` connect `deCONZ Transitional Design` to `Hub Go Packages & Imports`, `Zigbee2MQTT Migration & E2E`, `Zigbee2MQTT Value Conversion`, `Hub API & Data Model Docs`, `Hub Configuration Loading`, `Raspberry Pi Deployment`?**
  _High betweenness centrality (0.032) - this node is a cross-community bridge._
- **Are the 9 inferred relationships involving `ConfigError` (e.g. with `main()` and `collect_custom_knowledge()`) actually correct?**
  _`ConfigError` has 9 INFERRED edges - model-reasoned connections that need verification._
- **What connects `github.com/vzwingma/NestorIA/composants/hub`, `OQ-10 : Identité hors ligne`, `UJ-5 : Panne d'un équipement` to the rest of the system?**
  _7 weakly-connected nodes found - possible documentation gaps or missing edges._
- **Should `BMAD Template Listing` be split into smaller, more focused modules?**
  _Cohesion score 0.04612612612612613 - nodes in this community are weakly interconnected._
- **Why does `Conception technique de l'epic E01 : socle du hub` connect `deCONZ Transitional Design` to `Hub Go Packages & Imports`, `Hub API & Data Model Docs`, `Hub Configuration Loading`, `PRD, Architecture & ADRs`, `deCONZ Adapter Tests`, `Epic E01 Stories & Plans`, `Raspberry Pi Deployment`, `Unlisted Device Reporting`, `Security Invariants & Requirements`?**
  _High betweenness centrality (0.019) - this node is a cross-community bridge._
- **Should `Hub Go Packages & Imports` be split into smaller, more focused modules?**
  _Cohesion score 0.11428571428571428 - nodes in this community are weakly interconnected._
- **Why does `services` connect `E2E Docker Compose Stack` to `Zigbee2MQTT Migration & E2E`?**
  _High betweenness centrality (0.015) - this node is a cross-community bridge._