# Graph Report - nestoria  (2026-12-21)

## Corpus Check
- 114 files · ~90,117 words
- Verdict: corpus is large enough that graph structure adds value.
- Unclassified: 38 file(s) not represented in the graph (top: .bru 30, (none) 4, .toml 2)
- WARNING: 38 of 152 files seen (25%) have no supported extractor and are missing from this graph entirely. It may look complete while representing only part of the codebase.

## Summary
- 1107 nodes · 3163 edges · 50 communities (44 shown, 6 thin omitted)
- Extraction: 86% EXTRACTED · 14% INFERRED · 0% AMBIGUOUS · INFERRED: 458 edges (avg confidence: 0.84)
- Token cost: 415,041 input · 0 output

## Graph Freshness
- Built from commit: `26daaa6f`
- Run `git rev-parse HEAD` and compare to check if the graph is stale.
- Run `graphify update .` after code changes (no API cost).

## Community Hubs (Navigation)
- harnais_test.go
- testing.T
- Serveur
- Charger
- fusionner
- Conception technique de l'epic E01 : socle du hub
- time.Duration
- NestorIA : cahier des besoins (PRD)
- AGENTS.md : consignes du projet NestorIA
- mesure_latence_domoticz.py
- with
- updates
- Adaptateur
- overrides
- journal/robustesse_test.go
- eq
- Epic E01 : Le hub pilote en local des équipements simulés et la Freebox
- hub
- Story 3 : Connaître la présence et la connexion par la Freebox
- steps
- Capacite
- Déploiement du hub sur le Raspberry Pi
- hub.yml
- equipements
- equipements
- E03 : Scénarios, mode et présence
- Instantane
- deconz
- client
- deconz/deconz_test.go
- publication
- Inconnu
- story-piloter-des-groupes-natifs-plan.md
- groupes
- groupes
- TestConversions
- Inventaire de parité Domoticz (OQ-7)
- jeton.go
- tests
- pieces
- Equipement
- pieces
- qualite
- on
- Erreur
- TestCoupureEtRetourDuBroker
- parcours.sh
- github.com/vzwingma/NestorIA/composants/hub
- servirJusquALArret

## God Nodes (most connected - your core abstractions)
1. `Serveur` - 32 edges
2. `Capacite` - 31 edges
3. `with` - 30 edges
4. `Equipement` - 28 edges
5. `Adaptateur` - 28 edges
6. `appeler()` - 27 edges
7. `Adaptateur` - 26 edges
8. `attendreDispo()` - 24 edges
9. `Etat` - 23 edges
10. `Charger()` - 23 edges

## Surprising Connections (you probably didn't know these)
- `Vérification de conception` --references--> `Diffuser()`  [INFERRED]
  _bmad-output/initiative-nestor-ia/tickets/epic-socle-du-hub/tickets/story-piloter-des-groupes-natifs-plan.md → composants/hub/internal/pilotage/groupe.go
- `Code Map` --references--> `verifierIdentite()`  [INFERRED]
  _bmad-output/initiative-nestor-ia/tickets/epic-socle-du-hub/tickets/story-piloter-des-groupes-natifs-plan.md → composants/hub/internal/config/config.go
- `Review Triage Log` --references--> `TestCorpsMalFormes()`  [INFERRED]
  _bmad-output/initiative-nestor-ia/tickets/epic-socle-du-hub/tickets/story-fiabiliser-le-pilotage-local-du-hub-plan.md → composants/hub/internal/integration/robustesse_test.go
- `AD-9 : Faux deCONZ dans le simulateur` --references--> `Faux`  [INFERRED]
  _bmad-output/initiative-nestor-ia/tickets/epic-socle-du-hub/arch-epic-socle-du-hub/arch-epic-socle-du-hub.md → composants/hub/internal/deconz/faux/faux.go
- `Code Map` --references--> `Ouvrir()`  [INFERRED]
  _bmad-output/initiative-nestor-ia/tickets/epic-socle-du-hub/tickets/story-fiabiliser-le-pilotage-local-du-hub-plan.md → composants/hub/internal/journal/journal.go

## Import Cycles
- None detected.

## Hyperedges (group relationships)
- **Identité locale hors ligne du hub** — docs_architecture_adr_0005_jetons_identite_emis_par_le_hub_clé_ed25519_du_hub, docs_architecture_adr_0005_jetons_identite_emis_par_le_hub_appairage, docs_architecture_adr_0005_jetons_identite_emis_par_le_hub_jeton_d_appareil, docs_architecture_adr_0005_jetons_identite_emis_par_le_hub_registre_des_appareils, docs_architecture_adr_0005_jetons_identite_emis_par_le_hub_révocation, docs_architecture_adr_0005_jetons_identite_emis_par_le_hub_borne_basse_de_l_heure [EXTRACTED 1.00]
- **Pilotage deCONZ derrière une interface de passerelle** — bmad_output_initiative_nestor_ia_tickets_epic_socle_du_hub_arch_epic_socle_du_hub_arch_epic_socle_du_hub_ad_1, bmad_output_initiative_nestor_ia_tickets_epic_socle_du_hub_arch_epic_socle_du_hub_arch_epic_socle_du_hub_ad_3, bmad_output_initiative_nestor_ia_tickets_epic_socle_du_hub_arch_epic_socle_du_hub_arch_epic_socle_du_hub_ad_4, bmad_output_initiative_nestor_ia_tickets_epic_socle_du_hub_arch_epic_socle_du_hub_arch_epic_socle_du_hub_ad_10, api_pilote, pilotage_multi, deconz_adaptateur [EXTRACTED 1.00]
- **Transition Zigbee de deCONZ vers Zigbee2MQTT** — docs_architecture_adr_0006_deconz_transitoire_deconz, docs_architecture_adr_0006_deconz_transitoire_adaptateur_deconz, docs_architecture_adr_0002_zigbee2mqtt_bascule_unique_bascule_unique, docs_architecture_adr_0002_zigbee2mqtt_bascule_unique_zigbee2mqtt, docs_architecture_adr_0002_zigbee2mqtt_bascule_unique_retour_arrière_deconz, docs_architecture_adr_0002_zigbee2mqtt_bascule_unique_conbee_iii [EXTRACTED 1.00]
- **Transition Zigbee : deCONZ, bascule Zigbee2MQTT et repli** — bmad_output_initiative_nestor_ia_prd_nestor_ia_prd_nestor_ia_oq_9, bmad_output_initiative_nestor_ia_prd_nestor_ia_prd_nestor_ia_e04, bmad_output_initiative_nestor_ia_prd_nestor_ia_prd_nestor_ia_deconz, bmad_output_initiative_nestor_ia_prd_nestor_ia_prd_nestor_ia_zigbee2mqtt, bmad_output_initiative_nestor_ia_tickets_epic_socle_du_hub_tickets_story_piloter_les_vrais_equipements_zigbee_par_deconz [EXTRACTED 1.00]
- **Garde-fous de l'IA** — bmad_output_initiative_nestor_ia_prd_nestor_ia_prd_nestor_ia_inv_4, bmad_output_initiative_nestor_ia_prd_nestor_ia_prd_nestor_ia_inv_5, bmad_output_initiative_nestor_ia_prd_nestor_ia_prd_nestor_ia_inv_11, bmad_output_initiative_nestor_ia_prd_nestor_ia_prd_nestor_ia_e09, bmad_output_initiative_nestor_ia_prd_nestor_ia_prd_nestor_ia_e10 [INFERRED 0.85]

## Communities (50 total, 6 thin omitted)

### Community 0 - "harnais_test.go"
Cohesion: 0.08
Nodes (17): cleRecu, premiereErreur(), adresseDe(), ignoree(), rattachee(), TestRattachement(), TestValiderAdresse(), ValiderAdresse() (+9 more)

### Community 1 - "testing.T"
Cohesion: 0.09
Nodes (73): Pilote, adresseLibre(), configuration(), TestArretPendantUneCommande(), TestSousCommandes(), ecrire(), ecrireGroupes(), TestConfigurationInvalide() (+65 more)

### Community 2 - "Serveur"
Cohesion: 0.09
Nodes (30): demandeCommande, Route, Serveur, vueGroupe, vueMesure, vuePiece, vueResultat, Code Map (+22 more)

### Community 3 - "Charger"
Cohesion: 0.07
Nodes (34): enregistrerProtocoles(), main(), TestMain(), Charger(), EnregistrerProtocole(), ligne(), lire(), lireAdresse() (+26 more)

### Community 4 - "fusionner"
Cohesion: 0.06
Nodes (36): BRANCHE, GH_TOKEN, PR, SHA, concurrency, if, name, permissions (+28 more)

### Community 5 - "Conception technique de l'epic E01 : socle du hub"
Cohesion: 0.10
Nodes (30): Plan de build de la story 5 : équipements Zigbee par deCONZ, Hub NestorIA (README), Adaptateur Zigbee2MQTT, Faux deCONZ, ADR-0002 : Zigbee2MQTT, bascule en une fois sur la ConBee III, Clé ConBee III, Zigbee2MQTT, ADR-0006 : Pilotage transitoire des équipements Zigbee par l'API REST de deCONZ (+22 more)

### Community 6 - "time.Duration"
Cohesion: 0.12
Nodes (12): arrondi(), borne(), Demarrer(), TestArretRepete(), attendreAbonnement(), Options, appareil, Equipement (+4 more)

### Community 7 - "NestorIA : cahier des besoins (PRD)"
Cohesion: 0.10
Nodes (35): Travaux reportés (deferred-work), Initiative : NestorIA remplace Domoticz sans regret, Mémoire de l'initiative NestorIA (.memlog), NestorIA : cahier des besoins (PRD), OQ-10 : Identité hors ligne, Plan de build de la story 1 : équipement simulé, ADR-0001 : Go pour le hub et les services cloud, Go (+27 more)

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
Cohesion: 0.18
Nodes (8): concerne(), heureDeconz(), joignable(), numero(), surveiller(), Adaptateur, attente, cleRessource

### Community 13 - "overrides"
Cohesion: 0.09
Nodes (20): @playwright/test, @usebruno/cli, description, devDependencies, @playwright/test@1.66.1, @usebruno/cli@4.4.0, name, overrides (+12 more)

### Community 14 - "journal/robustesse_test.go"
Cohesion: 0.19
Nodes (16): finitSansSaut(), Ouvrir(), TestFichierEtRelecture(), tronquer(), actions(), ouvrir(), TestEntreeEnEchecEcriteALaFermeture(), TestEntreeEnEchecReecrite() (+8 more)

### Community 15 - "eq"
Cohesion: 0.31
Nodes (11): DepuisZ2M(), commande(), eq(), TestCapacitesHorsEquipementIgnorees(), TestCapteurClimatDevicesTempHumidityLua(), TestMarche(), TestNiveauAllerRetour(), TestNiveauMemoriseGlobalDataLua() (+3 more)

### Community 16 - "Epic E01 : Le hub pilote en local des équipements simulés et la Freebox"
Cohesion: 0.13
Nodes (23): Box Tydom (Delta Dore), CAP-1 : Modèle d'équipement et groupes, CAP-11 : Exploitation, CAP-2 : Intégrations locales, CAP-3 : Présence et mode, CAP-5 : Supervision, CAP-6 : Accès distant et identités, CAP-7 : Application (+15 more)

### Community 17 - "hub"
Cohesion: 0.17
Nodes (12): cap_drop, container_name, image, networks, ports, read_only, restart, security_opt (+4 more)

### Community 18 - "Story 3 : Connaître la présence et la connexion par la Freebox"
Cohesion: 0.15
Nodes (14): Script dzVents Zigbee_health, Script dzVents Zigbee_map, Alerte, Freebox OS, OKR-5 : Supervision des équipements, OQ-11 : Présence fiable, Présence (Présents / Absents), Raspberry Pi 3 (1 Go de RAM) (+6 more)

### Community 19 - "steps"
Cohesion: 0.18
Nodes (16): steps, HUB, NESTOR_IA_BIN_TESTS, PILE, SIM, SONAR_TOKEN, steps, steps (+8 more)

### Community 20 - "Capacite"
Cohesion: 0.20
Nodes (15): vueEquipement, satisfait(), copie(), Diffuser(), Ordres(), TestOrdres(), piloteLent, piloteTemoin (+7 more)

### Community 21 - "Déploiement du hub sur le Raspberry Pi"
Cohesion: 0.13
Nodes (17): Zigbee2MQTT (+ ConBee III), Exigences : industrialisation, images signées cosign et parité tracée (E01-REQ-32 à 34), Story 1 : Piloter en local un équipement simulé, NESTOR_IA_DECONZ_URL, NESTOR_IA_HUB_ID, environment, name, networks (+9 more)

### Community 22 - "hub.yml"
Cohesion: 0.15
Nodes (12): concurrency, cancel-in-progress, group, name, needs, runs-on, env, IMAGE_HUB (+4 more)

### Community 23 - "equipements"
Cohesion: 0.20
Nodes (11): uniqueid, equipements, adresse, alias, id, murale, nom, pieceId (+3 more)

### Community 24 - "equipements"
Cohesion: 0.17
Nodes (11): nom, uniqueid, equipements, adresse, alias, id, murale, nom (+3 more)

### Community 25 - "E03 : Scénarios, mode et présence"
Cohesion: 0.23
Nodes (12): CAP-10 : Messagerie Signal, CAP-4 : Scénarios et règles, CAP-9 : Assistant IA, E03 : Scénarios, mode et présence, E09 : Assistant IA, E10 : Suggestions et anticipation, E11 : Signal, Mode du domicile (Normal / Été / Vacances) (+4 more)

### Community 26 - "Instantane"
Cohesion: 0.27
Nodes (5): TestAiguillageParProtocole(), lireDispo(), TestDisponibilite(), Disponibilite, Instantane

### Community 27 - "deconz"
Cohesion: 0.05
Nodes (45): source, target, cap_drop, command, environment, image, networks, read_only (+37 more)

### Community 29 - "deconz/deconz_test.go"
Cohesion: 0.10
Nodes (33): attendreArret(), env(), fauxDeconz(), main(), simulateurZ2M(), Nouveau(), attendre(), demarrer() (+25 more)

### Community 30 - "publication"
Cohesion: 0.22
Nodes (9): publication, permissions, contents, id-token, if, name, needs, permissions (+1 more)

### Community 31 - "Inconnu"
Cohesion: 0.44
Nodes (3): TestProtocoleSansAdaptateur(), Inconnu, fausse

### Community 33 - "story-piloter-des-groupes-natifs-plan.md"
Cohesion: 0.20
Nodes (9): Boundaries & Constraints, I/O & Edge-Case Matrix, Implementation Notes, Intent, Plan Change Log, Review Triage Log, Tasks & Acceptance, Verification (+1 more)

### Community 34 - "groupes"
Cohesion: 0.25
Nodes (7): groupes, alias, famille, id, membres, nom, pieceId

### Community 35 - "groupes"
Cohesion: 0.25
Nodes (7): groupes, alias, famille, id, membres, nom, pieceId

### Community 36 - "TestConversions"
Cohesion: 0.32
Nodes (6): depuisDeconz(), TestConversions(), versDeconz(), versLuminosite(), versNiveau(), TestCommandable()

### Community 37 - "Inventaire de parité Domoticz (OQ-7)"
Cohesion: 0.14
Nodes (15): Inventaire de parité Domoticz (OQ-7), Script dzVents global_data.lua, deCONZ, Groupe natif, Mesure de pièce, OQ-9 : Retour arrière de la bascule Zigbee par deCONZ, Conception technique de l'epic E01 : socle du hub, Exigences : équipements Zigbee réels par deCONZ (E01-REQ-35, 36, 38, 39, 51, 52) (+7 more)

### Community 38 - "jeton.go"
Cohesion: 0.07
Nodes (43): Boundaries & Constraints, Code Map, I/O & Edge-Case Matrix, Implementation Notes, Intent, Plan Change Log, Review Triage Log, Tasks & Acceptance (+35 more)

### Community 39 - "tests"
Cohesion: 0.33
Nodes (6): run, tests, working-directory, defaults, name, runs-on

### Community 40 - "pieces"
Cohesion: 0.33
Nodes (5): pieces, alias, id, nom, ordre

### Community 41 - "Equipement"
Cohesion: 0.19
Nodes (15): demarrerPasserelles(), demarrerDeconz(), MemeValeur(), Nouveau(), TestAbonnementNonConfirme(), TestAccusePosterieurALEnvoi(), TestPerteSignaleeApresReconnexion(), copie() (+7 more)

### Community 42 - "pieces"
Cohesion: 0.40
Nodes (5): pieces, alias, id, nom, ordre

### Community 43 - "qualite"
Cohesion: 0.40
Nodes (5): qualite, if, name, needs, runs-on

### Community 44 - "on"
Cohesion: 0.40
Nodes (5): on, pull_request, push, workflow_dispatch, branches

### Community 46 - "TestCoupureEtRetourDuBroker"
Cohesion: 0.39
Nodes (6): adresseLibre(), attendreQue(), demarrerBroker(), equipementReel(), TestCoupureEtRetourDuBroker(), TestEtatAnterieurSansAccuse()

## Knowledge Gaps
- **7 isolated node(s):** `github.com/vzwingma/NestorIA/composants/hub`, `Box Tydom (Delta Dore)`, `UJ-5 : Panne d'un équipement`, `OQ-10 : Identité hors ligne`, `Rust (alternative écartée)` (+2 more)
  These have ≤1 connection - possible missing edges or undocumented components. (Counts symbols only; 269 node(s) total have ≤1 connection when file, concept and rationale nodes are included.)
- **6 thin communities (<3 nodes) omitted from report** — run `graphify query` to explore isolated nodes.

## Suggested Questions
_Questions this graph is uniquely positioned to answer:_

- **Why does `Conception technique de l'epic E01 : socle du hub` connect `Inventaire de parité Domoticz (OQ-7)` to `harnais_test.go`, `Conception technique de l'epic E01 : socle du hub`, `NestorIA : cahier des besoins (PRD)`, `Epic E01 : Le hub pilote en local des équipements simulés et la Freebox`, `Story 3 : Connaître la présence et la connexion par la Freebox`, `Déploiement du hub sur le Raspberry Pi`, `deconz/deconz_test.go`, `Inconnu`?**
  _High betweenness centrality (0.090) - this node is a cross-community bridge._
- **What connects `github.com/vzwingma/NestorIA/composants/hub`, `Box Tydom (Delta Dore)`, `UJ-5 : Panne d'un équipement` to the rest of the system?**
  _7 weakly-connected nodes found - possible documentation gaps or missing edges._
- **Should `harnais_test.go` be split into smaller, more focused modules?**
  _Cohesion score 0.0790633608815427 - nodes in this community are weakly interconnected._
- **Why does `Plan de build de la story 5 : équipements Zigbee par deCONZ` connect `Conception technique de l'epic E01 : socle du hub` to `harnais_test.go`, `AGENTS.md : consignes du projet NestorIA`, `eq`, `Déploiement du hub sur le Raspberry Pi`, `Inventaire de parité Domoticz (OQ-7)`?**
  _High betweenness centrality (0.079) - this node is a cross-community bridge._
- **Should `testing.T` be split into smaller, more focused modules?**
  _Cohesion score 0.08639240506329114 - nodes in this community are weakly interconnected._
- **Why does `Epic E01 : Le hub pilote en local des équipements simulés et la Freebox` connect `Epic E01 : Le hub pilote en local des équipements simulés et la Freebox` to `Conception technique de l'epic E01 : socle du hub`, `NestorIA : cahier des besoins (PRD)`, `Story 3 : Connaître la présence et la connexion par la Freebox`, `Déploiement du hub sur le Raspberry Pi`, `E03 : Scénarios, mode et présence`, `Inventaire de parité Domoticz (OQ-7)`?**
  _High betweenness centrality (0.047) - this node is a cross-community bridge._
- **Should `Serveur` be split into smaller, more focused modules?**
  _Cohesion score 0.08908780903665814 - nodes in this community are weakly interconnected._