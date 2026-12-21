# Graph Report - nestoria  (2026-12-21)

## Corpus Check
- 114 files · ~89,894 words
- Verdict: corpus is large enough that graph structure adds value.
- Unclassified: 38 file(s) not represented in the graph (top: .bru 30, (none) 4, .toml 2)
- WARNING: 38 of 152 files seen (25%) have no supported extractor and are missing from this graph entirely. It may look complete while representing only part of the codebase.

## Summary
- 1105 nodes · 3196 edges · 48 communities (43 shown, 5 thin omitted)
- Extraction: 85% EXTRACTED · 15% INFERRED · 0% AMBIGUOUS · INFERRED: 466 edges (avg confidence: 0.84)
- Token cost: 415,041 input · 0 output

## Graph Freshness
- Built from commit: `7cb3e433`
- Run `git rev-parse HEAD` and compare to check if the graph is stale.
- Run `graphify update .` after code changes (no API cost).

## Community Hubs (Navigation)
- harnais_test.go
- testing.T
- Serveur
- Charger
- fusionner
- Conception technique de l'epic E01 : socle du hub
- Adaptateur
- NestorIA : cahier des besoins (PRD)
- AGENTS.md : consignes du projet NestorIA
- mesure_latence_domoticz.py
- with
- updates
- Adaptateur
- overrides
- journal/robustesse_test.go
- Equipement
- Epic E01 : Le hub pilote en local des équipements simulés et la Freebox
- hub
- Story 3 : Connaître la présence et la connexion par la Freebox
- steps
- Capacite
- Déploiement du hub sur le Raspberry Pi
- hub.yml
- equipements
- equipements
- ADR-0002 : Zigbee2MQTT, bascule en une fois sur la ConBee III
- Instantane
- deconz
- client
- deconz/deconz_test.go
- publication
- Inconnu
- story-piloter-des-groupes-natifs-plan.md
- groupes
- groupes
- Diffuser
- Inventaire de parité Domoticz (OQ-7)
- jeton.go
- tests
- pieces
- .majEtat
- pieces
- qualite
- on
- Erreur
- parcours.sh
- github.com/vzwingma/NestorIA/composants/hub

## God Nodes (most connected - your core abstractions)
1. `Serveur` - 32 edges
2. `Capacite` - 31 edges
3. `with` - 30 edges
4. `Equipement` - 28 edges
5. `Adaptateur` - 28 edges
6. `appeler()` - 27 edges
7. `Charger()` - 26 edges
8. `Adaptateur` - 26 edges
9. `attendreDispo()` - 24 edges
10. `Etat` - 23 edges

## Surprising Connections (you probably didn't know these)
- `Code Map` --references--> `verifierIdentite()`  [INFERRED]
  _bmad-output/initiative-nestor-ia/tickets/epic-socle-du-hub/tickets/story-piloter-des-groupes-natifs-plan.md → composants/hub/internal/config/config.go
- `AD-9 : Faux deCONZ dans le simulateur` --references--> `Faux`  [INFERRED]
  _bmad-output/initiative-nestor-ia/tickets/epic-socle-du-hub/arch-epic-socle-du-hub/arch-epic-socle-du-hub.md → composants/hub/internal/deconz/faux/faux.go
- `Review Triage Log` --references--> `TestCorpsMalFormes()`  [INFERRED]
  _bmad-output/initiative-nestor-ia/tickets/epic-socle-du-hub/tickets/story-fiabiliser-le-pilotage-local-du-hub-plan.md → composants/hub/internal/integration/robustesse_test.go
- `Code Map` --references--> `Ouvrir()`  [INFERRED]
  _bmad-output/initiative-nestor-ia/tickets/epic-socle-du-hub/tickets/story-fiabiliser-le-pilotage-local-du-hub-plan.md → composants/hub/internal/journal/journal.go
- `Code Map` --references--> `drapeaux()`  [INFERRED]
  _bmad-output/initiative-nestor-ia/tickets/epic-socle-du-hub/tickets/story-fiabiliser-le-pilotage-local-du-hub-plan.md → composants/hub/cmd/nestor-ia-hub/main.go

## Import Cycles
- None detected.

## Hyperedges (group relationships)
- **Identité locale hors ligne du hub** — docs_architecture_adr_0005_jetons_identite_emis_par_le_hub_clé_ed25519_du_hub, docs_architecture_adr_0005_jetons_identite_emis_par_le_hub_appairage, docs_architecture_adr_0005_jetons_identite_emis_par_le_hub_jeton_d_appareil, docs_architecture_adr_0005_jetons_identite_emis_par_le_hub_registre_des_appareils, docs_architecture_adr_0005_jetons_identite_emis_par_le_hub_révocation, docs_architecture_adr_0005_jetons_identite_emis_par_le_hub_borne_basse_de_l_heure [EXTRACTED 1.00]
- **Pilotage deCONZ derrière une interface de passerelle** — bmad_output_initiative_nestor_ia_tickets_epic_socle_du_hub_arch_epic_socle_du_hub_arch_epic_socle_du_hub_ad_1, bmad_output_initiative_nestor_ia_tickets_epic_socle_du_hub_arch_epic_socle_du_hub_arch_epic_socle_du_hub_ad_3, bmad_output_initiative_nestor_ia_tickets_epic_socle_du_hub_arch_epic_socle_du_hub_arch_epic_socle_du_hub_ad_4, bmad_output_initiative_nestor_ia_tickets_epic_socle_du_hub_arch_epic_socle_du_hub_arch_epic_socle_du_hub_ad_10, api_pilote, pilotage_multi, deconz_adaptateur [EXTRACTED 1.00]
- **Transition Zigbee de deCONZ vers Zigbee2MQTT** — docs_architecture_adr_0006_deconz_transitoire_deconz, docs_architecture_adr_0006_deconz_transitoire_adaptateur_deconz, docs_architecture_adr_0002_zigbee2mqtt_bascule_unique_bascule_unique, docs_architecture_adr_0002_zigbee2mqtt_bascule_unique_zigbee2mqtt, docs_architecture_adr_0002_zigbee2mqtt_bascule_unique_retour_arrière_deconz, docs_architecture_adr_0002_zigbee2mqtt_bascule_unique_conbee_iii [EXTRACTED 1.00]
- **Transition Zigbee : deCONZ, bascule Zigbee2MQTT et repli** — bmad_output_initiative_nestor_ia_prd_nestor_ia_prd_nestor_ia_oq_9, bmad_output_initiative_nestor_ia_prd_nestor_ia_prd_nestor_ia_e04, bmad_output_initiative_nestor_ia_prd_nestor_ia_prd_nestor_ia_deconz, bmad_output_initiative_nestor_ia_prd_nestor_ia_prd_nestor_ia_zigbee2mqtt, bmad_output_initiative_nestor_ia_tickets_epic_socle_du_hub_tickets_story_piloter_les_vrais_equipements_zigbee_par_deconz [EXTRACTED 1.00]
- **Garde-fous de l'IA** — bmad_output_initiative_nestor_ia_prd_nestor_ia_prd_nestor_ia_inv_4, bmad_output_initiative_nestor_ia_prd_nestor_ia_prd_nestor_ia_inv_5, bmad_output_initiative_nestor_ia_prd_nestor_ia_prd_nestor_ia_inv_11, bmad_output_initiative_nestor_ia_prd_nestor_ia_prd_nestor_ia_e09, bmad_output_initiative_nestor_ia_prd_nestor_ia_prd_nestor_ia_e10 [INFERRED 0.85]

## Communities (48 total, 5 thin omitted)

### Community 0 - "harnais_test.go"
Cohesion: 0.10
Nodes (11): cleRecu, premiereErreur(), ignoree(), estDeconz(), TestIsolation(), fichierEquipements, fichierGroupes, fichierPieces (+3 more)

### Community 1 - "testing.T"
Cohesion: 0.11
Nodes (61): adresseLibre(), configuration(), TestArretPendantUneCommande(), TestSousCommandes(), commander(), etatDe(), mesuresParPiece(), signer() (+53 more)

### Community 2 - "Serveur"
Cohesion: 0.11
Nodes (28): demandeCommande, Route, Serveur, vueGroupe, vueMesure, vuePiece, vueResultat, Code Map (+20 more)

### Community 3 - "Charger"
Cohesion: 0.08
Nodes (37): enregistrerProtocoles(), main(), TestMain(), Charger(), EnregistrerProtocole(), ligne(), lire(), lireAdresse() (+29 more)

### Community 4 - "fusionner"
Cohesion: 0.06
Nodes (36): BRANCHE, GH_TOKEN, PR, SHA, concurrency, if, name, permissions (+28 more)

### Community 5 - "Conception technique de l'epic E01 : socle du hub"
Cohesion: 0.14
Nodes (24): Conception technique de l'epic E01 : socle du hub, Plan de build de la story 5 : équipements Zigbee par deCONZ, Hub NestorIA (README), Adaptateur Zigbee2MQTT, Faux deCONZ, ADR-0006 : Pilotage transitoire des équipements Zigbee par l'API REST de deCONZ, Adaptateur deCONZ transitoire, Carte du maillage Zigbee (+16 more)

### Community 6 - "Adaptateur"
Cohesion: 0.07
Nodes (30): servirJusquALArret(), attendreArret(), env(), fauxDeconz(), main(), simulateurZ2M(), arrondi(), borne() (+22 more)

### Community 7 - "NestorIA : cahier des besoins (PRD)"
Cohesion: 0.10
Nodes (34): Initiative : NestorIA remplace Domoticz sans regret, Mémoire de l'initiative NestorIA (.memlog), NestorIA : cahier des besoins (PRD), OQ-10 : Identité hors ligne, ADR-0001 : Go pour le hub et les services cloud, Go, Rust (alternative écartée), TypeScript (React Native / Expo) (+26 more)

### Community 8 - "AGENTS.md : consignes du projet NestorIA"
Cohesion: 0.14
Nodes (14): AGENTS.md : consignes du projet NestorIA, Méthode BMAD, CLAUDE.md : règles Graphify, Graphify, Simulateur Zigbee2MQTT, configs, mosquitto, content (+6 more)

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
Cohesion: 0.13
Nodes (13): adresseDe(), concerne(), heureDeconz(), joignable(), rattachee(), TestRattachement(), numero(), surveiller() (+5 more)

### Community 13 - "overrides"
Cohesion: 0.09
Nodes (20): @playwright/test, @usebruno/cli, description, devDependencies, @playwright/test@1.66.1, @usebruno/cli@4.4.0, name, overrides (+12 more)

### Community 14 - "journal/robustesse_test.go"
Cohesion: 0.19
Nodes (15): hubIsole(), TestCommandeAnnulee(), finitSansSaut(), Ouvrir(), TestFichierEtRelecture(), tronquer(), actions(), ouvrir() (+7 more)

### Community 15 - "Equipement"
Cohesion: 0.15
Nodes (23): depuisDeconz(), TestConversions(), versDeconz(), versLuminosite(), versNiveau(), equipement(), CapacitesDe(), TestCapacitesParType() (+15 more)

### Community 16 - "Epic E01 : Le hub pilote en local des équipements simulés et la Freebox"
Cohesion: 0.11
Nodes (31): Box Tydom (Delta Dore), CAP-1 : Modèle d'équipement et groupes, CAP-10 : Messagerie Signal, CAP-11 : Exploitation, CAP-2 : Intégrations locales, CAP-3 : Présence et mode, CAP-4 : Scénarios et règles, CAP-5 : Supervision (+23 more)

### Community 17 - "hub"
Cohesion: 0.17
Nodes (12): cap_drop, container_name, image, networks, ports, read_only, restart, security_opt (+4 more)

### Community 18 - "Story 3 : Connaître la présence et la connexion par la Freebox"
Cohesion: 0.24
Nodes (8): Alerte, Freebox OS, OQ-11 : Présence fiable, Présence (Présents / Absents), UJ-2 : Départ et retour, UJ-5 : Panne d'un équipement, Exigences : Freebox et présence (E01-REQ-16 à 24, 49, 50, 54), Story 3 : Connaître la présence et la connexion par la Freebox

### Community 19 - "steps"
Cohesion: 0.18
Nodes (16): steps, HUB, NESTOR_IA_BIN_TESTS, PILE, SIM, SONAR_TOKEN, steps, steps (+8 more)

### Community 20 - "Capacite"
Cohesion: 0.30
Nodes (8): satisfait(), copie(), piloteLent, piloteTemoin, Capacite, definition, Etat, attente

### Community 21 - "Déploiement du hub sur le Raspberry Pi"
Cohesion: 0.08
Nodes (26): Travaux reportés (deferred-work), Groupe natif, Zigbee2MQTT (+ ConBee III), Exigences : groupes natifs (E01-REQ-12 à 15), Exigences : industrialisation, images signées cosign et parité tracée (E01-REQ-32 à 34), Exigences : modèle d'équipement et commande locale (E01-REQ-01 à 11, 44 à 48), Mémoire de l'epic E01 (.memlog), Story 6 : Fiabiliser le pilotage local du hub (+18 more)

### Community 22 - "hub.yml"
Cohesion: 0.15
Nodes (12): concurrency, cancel-in-progress, group, name, needs, runs-on, env, IMAGE_HUB (+4 more)

### Community 23 - "equipements"
Cohesion: 0.16
Nodes (13): uniqueid, equipements, adresse, alias, id, murale, nom, pieceId (+5 more)

### Community 24 - "equipements"
Cohesion: 0.17
Nodes (11): nom, uniqueid, equipements, adresse, alias, id, murale, nom (+3 more)

### Community 25 - "ADR-0002 : Zigbee2MQTT, bascule en une fois sur la ConBee III"
Cohesion: 0.47
Nodes (4): ADR-0002 : Zigbee2MQTT, bascule en une fois sur la ConBee III, Clé ConBee III, Zigbee2MQTT, Feuille de route en quatre phases

### Community 26 - "Instantane"
Cohesion: 0.27
Nodes (5): vueEquipement, lireDispo(), TestDisponibilite(), Disponibilite, Instantane

### Community 27 - "deconz"
Cohesion: 0.05
Nodes (45): source, target, cap_drop, command, environment, image, networks, read_only (+37 more)

### Community 29 - "deconz/deconz_test.go"
Cohesion: 0.08
Nodes (36): Nouveau(), attendre(), demarrer(), demarrerSur(), non(), oui(), TestAccusePosterieurALEnvoi(), TestAllumerLumiereNiveauMemorise() (+28 more)

### Community 30 - "publication"
Cohesion: 0.22
Nodes (9): publication, permissions, contents, id-token, if, name, needs, permissions (+1 more)

### Community 31 - "Inconnu"
Cohesion: 0.25
Nodes (9): Pilote, Nouveau(), TestAiguillageParProtocole(), TestProtocoleSansAdaptateur(), passerelleTransitoire, Inconnu, fausse, Multi (+1 more)

### Community 33 - "story-piloter-des-groupes-natifs-plan.md"
Cohesion: 0.22
Nodes (8): Boundaries & Constraints, I/O & Edge-Case Matrix, Implementation Notes, Intent, Plan Change Log, Review Triage Log, Tasks & Acceptance, Verification

### Community 34 - "groupes"
Cohesion: 0.25
Nodes (7): groupes, alias, famille, id, membres, nom, pieceId

### Community 35 - "groupes"
Cohesion: 0.25
Nodes (7): groupes, alias, famille, id, membres, nom, pieceId

### Community 36 - "Diffuser"
Cohesion: 0.40
Nodes (6): Diffuser(), Ordres(), TestOrdres(), Commandeur, Ordre, Resultat

### Community 37 - "Inventaire de parité Domoticz (OQ-7)"
Cohesion: 0.12
Nodes (17): Inventaire de parité Domoticz (OQ-7), Script dzVents global_data.lua, Script dzVents Zigbee_health, Script dzVents Zigbee_map, CAP-7 : Application, deCONZ, Mesure de pièce, OKR-3 : Réactivité (p95 ≤ 160 ms en local) (+9 more)

### Community 38 - "jeton.go"
Cohesion: 0.06
Nodes (42): Boundaries & Constraints, Code Map, I/O & Edge-Case Matrix, Implementation Notes, Intent, Plan Change Log, Review Triage Log, Tasks & Acceptance (+34 more)

### Community 39 - "tests"
Cohesion: 0.33
Nodes (6): run, tests, working-directory, defaults, name, runs-on

### Community 40 - "pieces"
Cohesion: 0.33
Nodes (5): pieces, alias, id, nom, ordre

### Community 41 - ".majEtat"
Cohesion: 0.50
Nodes (3): MemeValeur(), TestAccusePosterieurALEnvoi(), copie()

### Community 42 - "pieces"
Cohesion: 0.40
Nodes (5): pieces, alias, id, nom, ordre

### Community 43 - "qualite"
Cohesion: 0.40
Nodes (5): qualite, if, name, needs, runs-on

### Community 44 - "on"
Cohesion: 0.40
Nodes (5): on, pull_request, push, workflow_dispatch, branches

## Knowledge Gaps
- **7 isolated node(s):** `github.com/vzwingma/NestorIA/composants/hub`, `UJ-5 : Panne d'un équipement`, `Box Tydom (Delta Dore)`, `OQ-10 : Identité hors ligne`, `Rust (alternative écartée)` (+2 more)
  These have ≤1 connection - possible missing edges or undocumented components. (Counts symbols only; 269 node(s) total have ≤1 connection when file, concept and rationale nodes are included.)
- **5 thin communities (<3 nodes) omitted from report** — run `graphify query` to explore isolated nodes.

## Suggested Questions
_Questions this graph is uniquely positioned to answer:_

- **Why does `Conception technique de l'epic E01 : socle du hub` connect `Conception technique de l'epic E01 : socle du hub` to `harnais_test.go`, `Adaptateur`, `NestorIA : cahier des besoins (PRD)`, `Epic E01 : Le hub pilote en local des équipements simulés et la Freebox`, `Déploiement du hub sur le Raspberry Pi`, `Inconnu`, `Inventaire de parité Domoticz (OQ-7)`?**
  _High betweenness centrality (0.097) - this node is a cross-community bridge._
- **What connects `github.com/vzwingma/NestorIA/composants/hub`, `UJ-5 : Panne d'un équipement`, `Box Tydom (Delta Dore)` to the rest of the system?**
  _7 weakly-connected nodes found - possible documentation gaps or missing edges._
- **Should `harnais_test.go` be split into smaller, more focused modules?**
  _Cohesion score 0.10051399200456881 - nodes in this community are weakly interconnected._
- **Why does `Plan de build de la story 5 : équipements Zigbee par deCONZ` connect `Conception technique de l'epic E01 : socle du hub` to `harnais_test.go`, `Charger`, `AGENTS.md : consignes du projet NestorIA`, `Equipement`, `Déploiement du hub sur le Raspberry Pi`, `Inventaire de parité Domoticz (OQ-7)`?**
  _High betweenness centrality (0.085) - this node is a cross-community bridge._
- **Should `testing.T` be split into smaller, more focused modules?**
  _Cohesion score 0.10886742756804214 - nodes in this community are weakly interconnected._
- **Why does `Epic E01 : Le hub pilote en local des équipements simulés et la Freebox` connect `Epic E01 : Le hub pilote en local des équipements simulés et la Freebox` to `Conception technique de l'epic E01 : socle du hub`, `NestorIA : cahier des besoins (PRD)`, `Story 3 : Connaître la présence et la connexion par la Freebox`, `Déploiement du hub sur le Raspberry Pi`, `ADR-0002 : Zigbee2MQTT, bascule en une fois sur la ConBee III`, `Inventaire de parité Domoticz (OQ-7)`?**
  _High betweenness centrality (0.042) - this node is a cross-community bridge._
- **Should `Serveur` be split into smaller, more focused modules?**
  _Cohesion score 0.11298701298701298 - nodes in this community are weakly interconnected._