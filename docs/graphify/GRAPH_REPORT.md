# Graph Report - NestorIA  (2026-12-22)

## Corpus Check
- 108 files · ~114,745 words
- Verdict: corpus is large enough that graph structure adds value.
- Unclassified: 42 file(s) not represented in the graph (top: .bru 34, (none) 4, .toml 2)
- WARNING: 42 of 188 files seen (22%) have no supported extractor and are missing from this graph entirely. It may look complete while representing only part of the codebase.

## Summary
- 1368 nodes · 4246 edges · 69 communities (64 shown, 5 thin omitted)
- Extraction: 88% EXTRACTED · 12% INFERRED · 0% AMBIGUOUS · INFERRED: 513 edges (avg confidence: 0.84)
- Token cost: 415,041 input · 0 output

## Graph Freshness
- Built from commit: `bebf2c1c`
- Run `git rev-parse HEAD` and compare to check if the graph is stale.
- Run `graphify update .` after code changes (no API cost).

## Community Hubs (Navigation)
- BMAD Template Listing
- emetteur
- BMAD Config Utilities
- Charger
- BMAD Config Resolution
- BMAD Module Table Parsing
- time.Duration
- Hub API Server & Fake deCONZ
- log/slog.Logger
- BMAD Ticket Tree Loading
- Hub API Integration Tests
- E2E Docker Compose Stack
- Adaptateur
- Hub Configuration Loading
- journal/robustesse_test.go
- Equipement
- AGENTS.md : consignes du projet NestorIA
- demarrer
- deCONZ Adapter Tests
- Dependency Auto-merge Workflow
- context.Context
- Ticket Script Core Helpers
- Epic E01 Stories & Plans
- testing.T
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
- Epic E01 : Le hub pilote en local des équipements simulés et la Freebox
- servir
- Skill Render Tables
- Zigbee2MQTT Value Conversion
- Adaptateur
- deCONZ Transitional Design
- Ticket Status Views
- BMAD Frontmatter Helpers
- Erreur
- Cle
- Skill Directory Resolution
- Zigbee2MQTT Adapter
- demarrer
- demarrerSurveillance
- Diffuser
- appeler
- Moniteur
- story-connaitre-la-presence-et-la-connexion-par-la-freebox-plan.md
- Adaptateur
- integration/groupes_test.go
- deconz
- sim
- services
- freebox
- tests
- hubIsole
- derniereEntree
- mesures
- mesures
- hub
- Diffuser
- TestPresenceMesuresEtAlertes

## God Nodes (most connected - your core abstractions)
1. `Adaptateur` - 41 edges
2. `Serveur` - 37 edges
3. `Epic E01 : Le hub pilote en local des équipements simulés et la Freebox` - 36 edges
4. `appeler()` - 35 edges
5. `Capacite` - 34 edges
6. `Equipement` - 31 edges
7. `NestorIA : cahier des besoins (PRD)` - 31 edges
8. `with` - 30 edges
9. `Adaptateur` - 29 edges
10. `Charger()` - 28 edges

## Surprising Connections (you probably didn't know these)
- `Vérification de conception` --references--> `Diffuser()`  [INFERRED]
  _bmad-output/initiative-nestor-ia/tickets/epic-socle-du-hub/tickets/story-piloter-des-groupes-natifs-plan.md → composants/hub/internal/pilotage/groupe.go
- `Review Triage Log` --references--> `TestAide()`  [INFERRED]
  _bmad-output/initiative-nestor-ia/tickets/epic-socle-du-hub/tickets/story-fiabiliser-le-pilotage-local-du-hub-plan.md → composants/hub/cmd/nestor-ia-hub/main_test.go
- `Code Map` --references--> `verifierIdentite()`  [INFERRED]
  _bmad-output/initiative-nestor-ia/tickets/epic-socle-du-hub/tickets/story-piloter-des-groupes-natifs-plan.md → composants/hub/internal/config/config.go
- `AD-9 : Faux deCONZ dans le simulateur` --references--> `Faux`  [INFERRED]
  _bmad-output/initiative-nestor-ia/tickets/epic-socle-du-hub/arch-epic-socle-du-hub/arch-epic-socle-du-hub.md → composants/hub/internal/deconz/faux/faux.go
- `Review Triage Log` --references--> `TestCorpsMalFormes()`  [INFERRED]
  _bmad-output/initiative-nestor-ia/tickets/epic-socle-du-hub/tickets/story-fiabiliser-le-pilotage-local-du-hub-plan.md → composants/hub/internal/integration/robustesse_test.go

## Import Cycles
- None detected.

## Hyperedges (group relationships)
- **Identité locale hors ligne du hub** — docs_architecture_adr_0005_jetons_identite_emis_par_le_hub_clé_ed25519_du_hub, docs_architecture_adr_0005_jetons_identite_emis_par_le_hub_appairage, docs_architecture_adr_0005_jetons_identite_emis_par_le_hub_jeton_d_appareil, docs_architecture_adr_0005_jetons_identite_emis_par_le_hub_registre_des_appareils, docs_architecture_adr_0005_jetons_identite_emis_par_le_hub_révocation, docs_architecture_adr_0005_jetons_identite_emis_par_le_hub_borne_basse_de_l_heure [EXTRACTED 1.00]
- **Pilotage deCONZ derrière une interface de passerelle** — bmad_output_initiative_nestor_ia_tickets_epic_socle_du_hub_arch_epic_socle_du_hub_arch_epic_socle_du_hub_ad_1, bmad_output_initiative_nestor_ia_tickets_epic_socle_du_hub_arch_epic_socle_du_hub_arch_epic_socle_du_hub_ad_3, bmad_output_initiative_nestor_ia_tickets_epic_socle_du_hub_arch_epic_socle_du_hub_arch_epic_socle_du_hub_ad_4, bmad_output_initiative_nestor_ia_tickets_epic_socle_du_hub_arch_epic_socle_du_hub_arch_epic_socle_du_hub_ad_10, api_pilote, pilotage_multi, deconz_adaptateur [EXTRACTED 1.00]
- **Transition Zigbee de deCONZ vers Zigbee2MQTT** — docs_architecture_adr_0006_deconz_transitoire_deconz, docs_architecture_adr_0006_deconz_transitoire_adaptateur_deconz, docs_architecture_adr_0002_zigbee2mqtt_bascule_unique_bascule_unique, docs_architecture_adr_0002_zigbee2mqtt_bascule_unique_zigbee2mqtt, docs_architecture_adr_0002_zigbee2mqtt_bascule_unique_retour_arrière_deconz, docs_architecture_adr_0002_zigbee2mqtt_bascule_unique_conbee_iii [EXTRACTED 1.00]
- **Transition Zigbee : deCONZ, bascule Zigbee2MQTT et repli** — bmad_output_initiative_nestor_ia_prd_nestor_ia_prd_nestor_ia_oq_9, bmad_output_initiative_nestor_ia_prd_nestor_ia_prd_nestor_ia_e04, bmad_output_initiative_nestor_ia_prd_nestor_ia_prd_nestor_ia_deconz, bmad_output_initiative_nestor_ia_prd_nestor_ia_prd_nestor_ia_zigbee2mqtt, bmad_output_initiative_nestor_ia_tickets_epic_socle_du_hub_tickets_story_piloter_les_vrais_equipements_zigbee_par_deconz [EXTRACTED 1.00]
- **Garde-fous de l'IA** — bmad_output_initiative_nestor_ia_prd_nestor_ia_prd_nestor_ia_inv_4, bmad_output_initiative_nestor_ia_prd_nestor_ia_prd_nestor_ia_inv_5, bmad_output_initiative_nestor_ia_prd_nestor_ia_prd_nestor_ia_inv_11, bmad_output_initiative_nestor_ia_prd_nestor_ia_prd_nestor_ia_e09, bmad_output_initiative_nestor_ia_prd_nestor_ia_prd_nestor_ia_e10 [INFERRED 0.85]

## Communities (69 total, 5 thin omitted)

### Community 0 - "BMAD Template Listing"
Cohesion: 0.08
Nodes (14): cleRecu, premiereErreur(), ignoree(), TestValiderAdresse(), ValiderAdresse(), estDeconz(), TestIsolation(), fichierEquipements (+6 more)

### Community 1 - "emetteur"
Cohesion: 0.18
Nodes (12): TestJetonHorlogeEnRetard(), emetteur(), revOK(), signer(), TestEmettreRefuse(), TestEmettreVerifier(), TestJetonsRefuses(), TestRevendicationsObligatoires() (+4 more)

### Community 2 - "BMAD Config Utilities"
Cohesion: 0.05
Nodes (49): demandeCommande, Route, Serveur, Surveillance, vueGroupe, vueMesure, vuePiece, vueResultat (+41 more)

### Community 3 - "Charger"
Cohesion: 0.09
Nodes (35): enregistrerProtocoles(), main(), TestMain(), Charger(), EnregistrerProtocole(), ligne(), lire(), lireAdresse() (+27 more)

### Community 4 - "BMAD Config Resolution"
Cohesion: 0.06
Nodes (36): BRANCHE, GH_TOKEN, PR, SHA, concurrency, if, name, permissions (+28 more)

### Community 5 - "BMAD Module Table Parsing"
Cohesion: 0.11
Nodes (28): Plan de build de la story 5 : équipements Zigbee par deCONZ, Hub NestorIA (README), Adaptateur Zigbee2MQTT, Faux deCONZ, ADR-0002 : Zigbee2MQTT, bascule en une fois sur la ConBee III, Clé ConBee III, Zigbee2MQTT, ADR-0006 : Pilotage transitoire des équipements Zigbee par l'API REST de deCONZ (+20 more)

### Community 6 - "time.Duration"
Cohesion: 0.13
Nodes (10): arrondi(), borne(), Demarrer(), TestArretRepete(), attendreAbonnement(), appareil, Equipement, Simulateur (+2 more)

### Community 7 - "Hub API Server & Fake deCONZ"
Cohesion: 0.10
Nodes (34): Initiative : NestorIA remplace Domoticz sans regret, Mémoire de l'initiative NestorIA (.memlog), NestorIA : cahier des besoins (PRD), OQ-10 : Identité hors ligne, ADR-0001 : Go pour le hub et les services cloud, Go, Rust (alternative écartée), TypeScript (React Native / Expo) (+26 more)

### Community 8 - "log/slog.Logger"
Cohesion: 0.22
Nodes (10): servirJusquALArret(), attendreArret(), env(), fausseFreebox(), fauxDeconz(), main(), simulateurZ2M(), demarrerDeconz() (+2 more)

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
Cohesion: 0.10
Nodes (18): adresseDe(), heureDeconz(), rattachee(), TestRattachement(), numero(), Adaptateur, attente, cleRessource (+10 more)

### Community 13 - "Hub Configuration Loading"
Cohesion: 0.08
Nodes (20): @playwright/test, @usebruno/cli, description, devDependencies, @playwright/test@1.66.1, @usebruno/cli@4.4.0, name, overrides (+12 more)

### Community 14 - "journal/robustesse_test.go"
Cohesion: 0.20
Nodes (13): finitSansSaut(), Ouvrir(), TestFichierEtRelecture(), tronquer(), actions(), ouvrir(), TestEntreeEnEchecEcriteALaFermeture(), TestEntreeEnEchecReecrite() (+5 more)

### Community 15 - "Equipement"
Cohesion: 0.14
Nodes (24): depuisDeconz(), joignable(), TestConversions(), versDeconz(), versLuminosite(), versNiveau(), equipement(), CapacitesDe() (+16 more)

### Community 16 - "AGENTS.md : consignes du projet NestorIA"
Cohesion: 0.14
Nodes (14): AGENTS.md : consignes du projet NestorIA, Méthode BMAD, CLAUDE.md : règles Graphify, Graphify, Simulateur Zigbee2MQTT, configs, mosquitto, content (+6 more)

### Community 17 - "demarrer"
Cohesion: 0.18
Nodes (14): chargerOuCreerCle(), demarrer(), envOu(), portLibre(), Charger(), Generer(), KIDDe(), poser() (+6 more)

### Community 18 - "deCONZ Adapter Tests"
Cohesion: 0.15
Nodes (14): Script dzVents Zigbee_health, Script dzVents Zigbee_map, Alerte, Freebox OS, OKR-5 : Supervision des équipements, OQ-11 : Présence fiable, Présence (Présents / Absents), Raspberry Pi 3 (1 Go de RAM) (+6 more)

### Community 19 - "Dependency Auto-merge Workflow"
Cohesion: 0.18
Nodes (16): steps, HUB, NESTOR_IA_BIN_TESTS, PILE, SIM, SONAR_TOKEN, steps, steps (+8 more)

### Community 20 - "context.Context"
Cohesion: 0.21
Nodes (10): vueEquipement, satisfait(), copie(), MemeValeur(), piloteLent, piloteTemoin, Capacite, definition (+2 more)

### Community 21 - "Ticket Script Core Helpers"
Cohesion: 0.08
Nodes (31): NESTOR_IA_CHIFFREMENT_CLE, NESTOR_IA_DECONZ_CLE, NESTOR_IA_DECONZ_URL, NESTOR_IA_FREEBOX_URL, NESTOR_IA_HUB_ID, NESTOR_IA_TELEPHONES, cap_drop, container_name (+23 more)

### Community 22 - "Epic E01 Stories & Plans"
Cohesion: 0.15
Nodes (12): concurrency, cancel-in-progress, group, name, needs, runs-on, env, IMAGE_HUB (+4 more)

### Community 23 - "testing.T"
Cohesion: 0.11
Nodes (31): executer(), adresseLibre(), configuration(), ecrireConfiguration(), TestAide(), TestArretPendantUneCommande(), TestDelaiAccuseInvalide(), TestDemarrageDeconzSansMQTT() (+23 more)

### Community 24 - "Worktree Path Resolution"
Cohesion: 0.17
Nodes (11): nom, uniqueid, equipements, adresse, alias, id, murale, nom (+3 more)

### Community 25 - "Epic E01 : Le hub pilote en local des équipements simulés et la Freebox"
Cohesion: 0.14
Nodes (21): CAP-10 : Messagerie Signal, CAP-4 : Scénarios et règles, CAP-6 : Accès distant et identités, CAP-7 : Application, CAP-8 : Historique et énergie, CAP-9 : Assistant IA, E03 : Scénarios, mode et présence, E05 : Accès distant sécurisé (+13 more)

### Community 26 - "Adaptateur"
Cohesion: 0.19
Nodes (5): surveiller(), code(), Acces, Client, Source

### Community 27 - "BMAD Customization Resolution"
Cohesion: 0.19
Nodes (14): CI, NESTOR_IA_BIN, NESTOR_IA_BROKER, NESTOR_IA_CHIFFREMENT_CLE, NESTOR_IA_CONFIG, NESTOR_IA_DECONZ_URL, NESTOR_IA_DONNEES, NESTOR_IA_FREEBOX_URL (+6 more)

### Community 28 - "BMAD Agent Roster"
Cohesion: 0.40
Nodes (3): succesDeconz(), TestCleMasquee(), client

### Community 29 - "jeton.go"
Cohesion: 0.13
Nodes (46): Nouveau(), attendre(), commanderEnFond(), connecter(), demarrer(), demarrerSur(), evenementLumiere(), non() (+38 more)

### Community 30 - "Playwright Test Package"
Cohesion: 0.22
Nodes (9): publication, permissions, contents, id-token, if, name, needs, permissions (+1 more)

### Community 31 - "Future Epics & Capabilities"
Cohesion: 0.44
Nodes (3): Pilote, Inconnu, fausse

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
Cohesion: 0.20
Nodes (9): Boundaries & Constraints, I/O & Edge-Case Matrix, Implementation Notes, Intent, Plan Change Log, Review Triage Log, Tasks & Acceptance, Verification (+1 more)

### Community 37 - "Epic E01 : Le hub pilote en local des équipements simulés et la Freebox"
Cohesion: 0.08
Nodes (33): Travaux reportés (deferred-work), Inventaire de parité Domoticz (OQ-7), Script dzVents global_data.lua, Box Tydom (Delta Dore), CAP-1 : Modèle d'équipement et groupes, CAP-11 : Exploitation, CAP-2 : Intégrations locales, CAP-3 : Présence et mode (+25 more)

### Community 38 - "servir"
Cohesion: 0.18
Nodes (18): Code Map, demarrerPasserelles(), drapeaux(), emettreJeton(), env(), lancer(), servir(), autoriserFreebox() (+10 more)

### Community 39 - "Skill Render Tables"
Cohesion: 0.33
Nodes (6): run, tests, working-directory, defaults, name, runs-on

### Community 40 - "Zigbee2MQTT Value Conversion"
Cohesion: 0.33
Nodes (5): pieces, alias, id, nom, ordre

### Community 41 - "Adaptateur"
Cohesion: 0.20
Nodes (11): uniqueid, equipements, adresse, alias, id, murale, nom, pieceId (+3 more)

### Community 42 - "deCONZ Transitional Design"
Cohesion: 0.40
Nodes (5): pieces, alias, id, nom, ordre

### Community 43 - "Ticket Status Views"
Cohesion: 0.40
Nodes (5): qualite, if, name, needs, runs-on

### Community 44 - "BMAD Frontmatter Helpers"
Cohesion: 0.40
Nodes (5): on, pull_request, push, workflow_dispatch, branches

### Community 49 - "demarrer"
Cohesion: 0.24
Nodes (9): Alerte, Cible, Registre, meme(), Nouveau(), TestElagage(), TestUneAlerteParCondition(), Surveiller() (+1 more)

### Community 50 - "demarrerSurveillance"
Cohesion: 0.29
Nodes (10): Nouveau(), TestAutorisationEtReleve(), TestCertificats(), ValiderURL(), Nouvelle(), demarrerSurveillance(), Generer(), Lire() (+2 more)

### Community 51 - "Diffuser"
Cohesion: 0.21
Nodes (15): demarrerSurveillance(), enregistrerEtats(), etatsConserves(), TestEtatsConserves(), normaliser(), Ouvrir(), TestFichierIllisible(), TestRelecture() (+7 more)

### Community 52 - "appeler"
Cohesion: 0.17
Nodes (29): attendreMesureMQTT(), commander(), etatDe(), mesuresParPiece(), TestAllumerLumiere(), TestCapaciteAbsente(), TestCapteurOuverture(), TestCommandeRemplacee() (+21 more)

### Community 53 - "Moniteur"
Cohesion: 0.23
Nodes (6): majeure(), Valeur, Releve, Station, banc, Moniteur

### Community 54 - "story-connaitre-la-presence-et-la-connexion-par-la-freebox-plan.md"
Cohesion: 0.18
Nodes (10): Boundaries & Constraints, Code Map, I/O & Edge-Case Matrix, Implementation Notes, Intent, Plan Change Log, Review Triage Log, Tasks & Acceptance (+2 more)

### Community 55 - "Adaptateur"
Cohesion: 0.15
Nodes (6): copie(), lireDispo(), TestDisponibilite(), Disponibilite, Instantane, Adaptateur

### Community 56 - "integration/groupes_test.go"
Cohesion: 0.34
Nodes (12): attendreGroupeDisponible(), commanderGroupe(), couper(), resultats(), TestCommandeDeGroupe(), TestEtatDeGroupe(), TestLumiereCoupeeAuMur(), TestMembreEnEchec() (+4 more)

### Community 57 - "deconz"
Cohesion: 0.22
Nodes (9): cap_drop, command, environment, image, networks, read_only, security_opt, NESTOR_IA_DECONZ_CLE (+1 more)

### Community 58 - "sim"
Cohesion: 0.25
Nodes (8): sim, cap_drop, command, depends_on, image, networks, read_only, security_opt

### Community 59 - "services"
Cohesion: 0.29
Nodes (7): source, target, configs, image, networks, services, mosquitto

### Community 60 - "freebox"
Cohesion: 0.29
Nodes (7): cap_drop, command, image, networks, read_only, security_opt, freebox

### Community 61 - "tests"
Cohesion: 0.29
Nodes (7): tests, command, depends_on, image, networks, volumes, working_dir

### Community 62 - "hubIsole"
Cohesion: 0.15
Nodes (13): signer(), TestRequeteSansIdentite(), TestGroupeClientParti(), TestGroupeJournalIndisponible(), appelerBrut(), ecouterSet(), verifierContrat(), envoyer() (+5 more)

### Community 63 - "derniereEntree"
Cohesion: 0.31
Nodes (13): attendrePutDeconz(), commanderDeconzEnFond(), controlerDeconz(), journalDeconz(), TestDeconzAllumerLumiere(), TestDeconzCommandeRemplacee(), TestDeconzDelaiInclutAccuse(), TestDeconzExtinctionApresRemplacement() (+5 more)

### Community 64 - "mesures"
Cohesion: 0.40
Nodes (4): mesures, cle, nom, nomFreebox

### Community 65 - "mesures"
Cohesion: 0.40
Nodes (4): mesures, cle, nom, nomFreebox

### Community 66 - "hub"
Cohesion: 0.50
Nodes (4): depends_on, image, ports, hub

### Community 67 - "Diffuser"
Cohesion: 0.40
Nodes (6): Diffuser(), Ordres(), TestOrdres(), Commandeur, Ordre, Resultat

### Community 69 - "TestPresenceMesuresEtAlertes"
Cohesion: 0.33
Nodes (6): alerte(), attendre(), mesureVaut(), presenceVaut(), simulerFreebox(), TestPresenceMesuresEtAlertes()

## Knowledge Gaps
- **7 isolated node(s):** `github.com/vzwingma/NestorIA/composants/hub`, `UJ-5 : Panne d'un équipement`, `Box Tydom (Delta Dore)`, `OQ-10 : Identité hors ligne`, `Rust (alternative écartée)` (+2 more)
  These have ≤1 connection - possible missing edges or undocumented components. (Counts symbols only; 306 node(s) total have ≤1 connection when file, concept and rationale nodes are included.)
- **5 thin communities (<3 nodes) omitted from report** — run `graphify query` to explore isolated nodes.

## Suggested Questions
_Questions this graph is uniquely positioned to answer:_

- **Why does `Plan de build de la story 5 : équipements Zigbee par deCONZ` connect `BMAD Module Table Parsing` to `BMAD Template Listing`, `Epic E01 : Le hub pilote en local des équipements simulés et la Freebox`, `Equipement`, `AGENTS.md : consignes du projet NestorIA`, `Ticket Script Core Helpers`?**
  _High betweenness centrality (0.106) - this node is a cross-community bridge._
- **What connects `github.com/vzwingma/NestorIA/composants/hub`, `UJ-5 : Panne d'un équipement`, `Box Tydom (Delta Dore)` to the rest of the system?**
  _7 weakly-connected nodes found - possible documentation gaps or missing edges._
- **Should `BMAD Template Listing` be split into smaller, more focused modules?**
  _Cohesion score 0.0807231983702572 - nodes in this community are weakly interconnected._
- **Why does `Conception technique de l'epic E01 : socle du hub` connect `Epic E01 : Le hub pilote en local des équipements simulés et la Freebox` to `BMAD Template Listing`, `BMAD Module Table Parsing`, `Hub API Server & Fake deCONZ`, `log/slog.Logger`, `deCONZ Adapter Tests`, `Ticket Script Core Helpers`, `Future Epics & Capabilities`?**
  _High betweenness centrality (0.077) - this node is a cross-community bridge._
- **Should `BMAD Config Utilities` be split into smaller, more focused modules?**
  _Cohesion score 0.05103324348607367 - nodes in this community are weakly interconnected._
- **Why does `services` connect `services` to `hub`, `AGENTS.md : consignes du projet NestorIA`, `deconz`, `sim`, `freebox`, `tests`?**
  _High betweenness centrality (0.044) - this node is a cross-community bridge._
- **Should `Charger` be split into smaller, more focused modules?**
  _Cohesion score 0.09309309309309309 - nodes in this community are weakly interconnected._