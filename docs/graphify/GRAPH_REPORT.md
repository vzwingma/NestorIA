# Graph Report - nestoria  (2026-12-21)

## Corpus Check
- 102 files · ~80,717 words
- Verdict: corpus is large enough that graph structure adds value.
- Unclassified: 33 file(s) not represented in the graph (top: .bru 25, (none) 4, .toml 2)
- WARNING: 33 of 135 files seen (24%) have no supported extractor and are missing from this graph entirely. It may look complete while representing only part of the codebase.

## Summary
- 1013 nodes · 2780 edges · 43 communities (36 shown, 7 thin omitted)
- Extraction: 86% EXTRACTED · 14% INFERRED · 0% AMBIGUOUS · INFERRED: 379 edges (avg confidence: 0.84)
- Token cost: 415,041 input · 0 output

## Graph Freshness
- Built from commit: `ff8601b7`
- Run `git rev-parse HEAD` and compare to check if the graph is stale.
- Run `graphify update .` after code changes (no API cost).

## Community Hubs (Navigation)
- harnais_test.go
- testing.T
- Serveur
- Charger
- fusionner
- API locale du hub
- time.Duration
- NestorIA : cahier des besoins (PRD)
- Déploiement du hub sur le Raspberry Pi
- mesure_latence_domoticz.py
- with
- updates
- Adaptateur
- package.json
- journal/robustesse_test.go
- Story 1 : Piloter en local un équipement simulé
- Epic E01 : Le hub pilote en local des équipements simulés et la Freebox
- hub
- Story 3 : Connaître la présence et la connexion par la Freebox
- steps
- Equipement
- ADR-0002 : Zigbee2MQTT, bascule en une fois sur la ConBee III
- hub.yml
- Adaptateur
- equipements
- TestCoupureEtRetourDuBroker
- Instantane
- deconz
- client
- servirJusquALArret
- publication
- Inconnu
- Conception technique de l'epic E01 : socle du hub
- demarrer
- tests
- pieces
- pieces
- qualite
- on
- Erreur
- parcours.sh
- github.com/vzwingma/NestorIA/composants/hub

## God Nodes (most connected - your core abstractions)
1. `with` - 30 edges
2. `Adaptateur` - 27 edges
3. `Equipement` - 26 edges
4. `Adaptateur` - 26 edges
5. `Serveur` - 23 edges
6. `Capacite` - 23 edges
7. `appeler()` - 22 edges
8. `attendreDispo()` - 22 edges
9. `Charger()` - 22 edges
10. `Etat` - 21 edges

## Surprising Connections (you probably didn't know these)
- `AD-9 : Faux deCONZ dans le simulateur` --references--> `Faux`  [INFERRED]
  _bmad-output/initiative-nestor-ia/tickets/epic-socle-du-hub/arch-epic-socle-du-hub/arch-epic-socle-du-hub.md → composants/hub/internal/deconz/faux/faux.go
- `Code Map` --references--> `Ouvrir()`  [INFERRED]
  _bmad-output/initiative-nestor-ia/tickets/epic-socle-du-hub/tickets/story-fiabiliser-le-pilotage-local-du-hub-plan.md → composants/hub/internal/journal/journal.go
- `Conception technique de l'epic E01 : socle du hub` --references--> `Inconnu`  [EXTRACTED]
  _bmad-output/initiative-nestor-ia/tickets/epic-socle-du-hub/arch-epic-socle-du-hub/arch-epic-socle-du-hub.md → composants/hub/internal/modele/pilotage.go
- `AD-1 : Une passerelle, un adaptateur` --references--> `Multi`  [EXTRACTED]
  _bmad-output/initiative-nestor-ia/tickets/epic-socle-du-hub/arch-epic-socle-du-hub/arch-epic-socle-du-hub.md → composants/hub/internal/pilotage/multi.go
- `AD-1 : Une passerelle, un adaptateur` --references--> `Pilote`  [EXTRACTED]
  _bmad-output/initiative-nestor-ia/tickets/epic-socle-du-hub/arch-epic-socle-du-hub/arch-epic-socle-du-hub.md → composants/hub/internal/api/api.go

## Import Cycles
- None detected.

## Hyperedges (group relationships)
- **Identité locale hors ligne du hub** — docs_architecture_adr_0005_jetons_identite_emis_par_le_hub_clé_ed25519_du_hub, docs_architecture_adr_0005_jetons_identite_emis_par_le_hub_appairage, docs_architecture_adr_0005_jetons_identite_emis_par_le_hub_jeton_d_appareil, docs_architecture_adr_0005_jetons_identite_emis_par_le_hub_registre_des_appareils, docs_architecture_adr_0005_jetons_identite_emis_par_le_hub_révocation, docs_architecture_adr_0005_jetons_identite_emis_par_le_hub_borne_basse_de_l_heure [EXTRACTED 1.00]
- **Pilotage deCONZ derrière une interface de passerelle** — bmad_output_initiative_nestor_ia_tickets_epic_socle_du_hub_arch_epic_socle_du_hub_arch_epic_socle_du_hub_ad_1, bmad_output_initiative_nestor_ia_tickets_epic_socle_du_hub_arch_epic_socle_du_hub_arch_epic_socle_du_hub_ad_3, bmad_output_initiative_nestor_ia_tickets_epic_socle_du_hub_arch_epic_socle_du_hub_arch_epic_socle_du_hub_ad_4, bmad_output_initiative_nestor_ia_tickets_epic_socle_du_hub_arch_epic_socle_du_hub_arch_epic_socle_du_hub_ad_10, api_pilote, pilotage_multi, deconz_adaptateur [EXTRACTED 1.00]
- **Transition Zigbee de deCONZ vers Zigbee2MQTT** — docs_architecture_adr_0006_deconz_transitoire_deconz, docs_architecture_adr_0006_deconz_transitoire_adaptateur_deconz, docs_architecture_adr_0002_zigbee2mqtt_bascule_unique_bascule_unique, docs_architecture_adr_0002_zigbee2mqtt_bascule_unique_zigbee2mqtt, docs_architecture_adr_0002_zigbee2mqtt_bascule_unique_retour_arrière_deconz, docs_architecture_adr_0002_zigbee2mqtt_bascule_unique_conbee_iii [EXTRACTED 1.00]
- **Transition Zigbee : deCONZ, bascule Zigbee2MQTT et repli** — bmad_output_initiative_nestor_ia_prd_nestor_ia_prd_nestor_ia_oq_9, bmad_output_initiative_nestor_ia_prd_nestor_ia_prd_nestor_ia_e04, bmad_output_initiative_nestor_ia_prd_nestor_ia_prd_nestor_ia_deconz, bmad_output_initiative_nestor_ia_prd_nestor_ia_prd_nestor_ia_zigbee2mqtt, bmad_output_initiative_nestor_ia_tickets_epic_socle_du_hub_tickets_story_piloter_les_vrais_equipements_zigbee_par_deconz [EXTRACTED 1.00]
- **Garde-fous de l'IA** — bmad_output_initiative_nestor_ia_prd_nestor_ia_prd_nestor_ia_inv_4, bmad_output_initiative_nestor_ia_prd_nestor_ia_prd_nestor_ia_inv_5, bmad_output_initiative_nestor_ia_prd_nestor_ia_prd_nestor_ia_inv_11, bmad_output_initiative_nestor_ia_prd_nestor_ia_prd_nestor_ia_e09, bmad_output_initiative_nestor_ia_prd_nestor_ia_prd_nestor_ia_e10 [INFERRED 0.85]

## Communities (43 total, 7 thin omitted)

### Community 0 - "harnais_test.go"
Cohesion: 0.07
Nodes (17): cleRecu, enregistrerProtocoles(), main(), TestMain(), TestMain(), premiereErreur(), ignoree(), estDeconz() (+9 more)

### Community 1 - "testing.T"
Cohesion: 0.08
Nodes (74): adresseLibre(), configuration(), TestArretPendantUneCommande(), TestSousCommandes(), attendre(), demarrer(), demarrerSur(), non() (+66 more)

### Community 2 - "Serveur"
Cohesion: 0.11
Nodes (22): Route, Serveur, vueMesure, vuePiece, ecrireJSON(), lireDemande(), methodeNonPrevue(), origine() (+14 more)

### Community 3 - "Charger"
Cohesion: 0.06
Nodes (44): attendreArret(), env(), fauxDeconz(), main(), simulateurZ2M(), Charger(), EnregistrerProtocole(), ligne() (+36 more)

### Community 4 - "fusionner"
Cohesion: 0.06
Nodes (36): BRANCHE, GH_TOKEN, PR, SHA, concurrency, if, name, permissions (+28 more)

### Community 5 - "API locale du hub"
Cohesion: 0.09
Nodes (31): Hub NestorIA (README), Adaptateur Zigbee2MQTT, uniqueid, equipements, adresse, alias, id, murale (+23 more)

### Community 6 - "time.Duration"
Cohesion: 0.14
Nodes (10): arrondi(), borne(), Demarrer(), attendreAbonnement(), appareil, Equipement, Simulateur, clientAbonnement (+2 more)

### Community 7 - "NestorIA : cahier des besoins (PRD)"
Cohesion: 0.11
Nodes (30): Initiative : NestorIA remplace Domoticz sans regret, Mémoire de l'initiative NestorIA (.memlog), NestorIA : cahier des besoins (PRD), OQ-10 : Identité hors ligne, Go, ADR-0003 : Signal bidirectionnel via signal-cli sur AWS, CallMeBot (écarté), signal-cli (+22 more)

### Community 8 - "Déploiement du hub sur le Raspberry Pi"
Cohesion: 0.09
Nodes (28): AGENTS.md : consignes du projet NestorIA, Méthode BMAD, CLAUDE.md : règles Graphify, Graphify, Simulateur Zigbee2MQTT, configs, mosquitto, content (+20 more)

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
Cohesion: 0.11
Nodes (14): adresseDe(), heureDeconz(), joignable(), rattachee(), TestRattachement(), Nouveau(), numero(), surveiller() (+6 more)

### Community 13 - "package.json"
Cohesion: 0.09
Nodes (19): @playwright/test, @usebruno/cli, description, devDependencies, @playwright/test@1.66.1, @usebruno/cli@4.4.0, name, overrides (+11 more)

### Community 14 - "journal/robustesse_test.go"
Cohesion: 0.17
Nodes (17): hubIsole(), TestCommandeAnnulee(), finitSansSaut(), Ouvrir(), TestFichierEtRelecture(), tronquer(), actions(), ouvrir() (+9 more)

### Community 15 - "Story 1 : Piloter en local un équipement simulé"
Cohesion: 0.15
Nodes (14): Travaux reportés (deferred-work), Groupe natif, Zigbee2MQTT (+ ConBee III), Exigences : groupes natifs (E01-REQ-12 à 15), Exigences : industrialisation, images signées cosign et parité tracée (E01-REQ-32 à 34), Mémoire de l'epic E01 (.memlog), Story 6 : Fiabiliser le pilotage local du hub, Story 2 : Piloter des groupes natifs (+6 more)

### Community 16 - "Epic E01 : Le hub pilote en local des équipements simulés et la Freebox"
Cohesion: 0.10
Nodes (33): Box Tydom (Delta Dore), CAP-1 : Modèle d'équipement et groupes, CAP-10 : Messagerie Signal, CAP-11 : Exploitation, CAP-2 : Intégrations locales, CAP-3 : Présence et mode, CAP-4 : Scénarios et règles, CAP-5 : Supervision (+25 more)

### Community 17 - "hub"
Cohesion: 0.18
Nodes (11): cap_drop, container_name, image, networks, ports, read_only, restart, security_opt (+3 more)

### Community 18 - "Story 3 : Connaître la présence et la connexion par la Freebox"
Cohesion: 0.24
Nodes (8): Alerte, Freebox OS, OQ-11 : Présence fiable, Présence (Présents / Absents), UJ-2 : Départ et retour, UJ-5 : Panne d'un équipement, Exigences : Freebox et présence (E01-REQ-16 à 24, 49, 50, 54), Story 3 : Connaître la présence et la connexion par la Freebox

### Community 19 - "steps"
Cohesion: 0.18
Nodes (16): steps, HUB, NESTOR_IA_BIN_TESTS, PILE, SIM, SONAR_TOKEN, steps, steps (+8 more)

### Community 20 - "Equipement"
Cohesion: 0.16
Nodes (17): demandeCommande, vueEquipement, concerne(), depuisDeconz(), satisfait(), TestConversions(), versDeconz(), versLuminosite() (+9 more)

### Community 21 - "ADR-0002 : Zigbee2MQTT, bascule en une fois sur la ConBee III"
Cohesion: 0.14
Nodes (10): Exigences : modèle d'équipement et commande locale (E01-REQ-01 à 11, 44 à 48), Faux deCONZ, NESTOR_IA_DECONZ_CLE, ADR-0002 : Zigbee2MQTT, bascule en une fois sur la ConBee III, Clé ConBee III, Zigbee2MQTT, Carte du maillage Zigbee, deCONZ (+2 more)

### Community 22 - "hub.yml"
Cohesion: 0.15
Nodes (12): concurrency, cancel-in-progress, group, name, needs, runs-on, env, IMAGE_HUB (+4 more)

### Community 23 - "Adaptateur"
Cohesion: 0.24
Nodes (8): TestAbonnementNonConfirme(), TestAccusePosterieurALEnvoi(), lireDispo(), Nouveau(), nouvelAdaptateur(), TestDisponibilite(), Disponibilite, Adaptateur

### Community 24 - "equipements"
Cohesion: 0.17
Nodes (11): nom, uniqueid, equipements, adresse, alias, id, murale, nom (+3 more)

### Community 25 - "TestCoupureEtRetourDuBroker"
Cohesion: 0.39
Nodes (6): adresseLibre(), attendreQue(), demarrerBroker(), equipementReel(), TestCoupureEtRetourDuBroker(), TestEtatAnterieurSansAccuse()

### Community 27 - "deconz"
Cohesion: 0.05
Nodes (45): source, target, cap_drop, command, environment, image, networks, read_only (+37 more)

### Community 30 - "publication"
Cohesion: 0.22
Nodes (9): publication, permissions, contents, id-token, if, name, needs, permissions (+1 more)

### Community 31 - "Inconnu"
Cohesion: 0.22
Nodes (11): Pilote, demarrerPasserelles(), Nouveau(), TestAiguillageParProtocole(), TestProtocoleSansAdaptateur(), passerelleTransitoire, piloteTemoin, Inconnu (+3 more)

### Community 37 - "Conception technique de l'epic E01 : socle du hub"
Cohesion: 0.15
Nodes (18): Inventaire de parité Domoticz (OQ-7), Script dzVents global_data.lua, Script dzVents Zigbee_health, Script dzVents Zigbee_map, deCONZ, Mesure de pièce, OKR-3 : Réactivité (p95 ≤ 160 ms en local), OKR-5 : Supervision des équipements (+10 more)

### Community 38 - "demarrer"
Cohesion: 0.07
Nodes (42): Boundaries & Constraints, Code Map, I/O & Edge-Case Matrix, Implementation Notes, Intent, Plan Change Log, Review Triage Log, Tasks & Acceptance (+34 more)

### Community 39 - "tests"
Cohesion: 0.33
Nodes (6): run, tests, working-directory, defaults, name, runs-on

### Community 40 - "pieces"
Cohesion: 0.33
Nodes (5): pieces, alias, id, nom, ordre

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
- **7 isolated node(s):** `github.com/vzwingma/NestorIA/composants/hub`, `Rust (alternative écartée)`, `Box Tydom (Delta Dore)`, `UJ-5 : Panne d'un équipement`, `OQ-10 : Identité hors ligne` (+2 more)
  These have ≤1 connection - possible missing edges or undocumented components. (Counts symbols only; 245 node(s) total have ≤1 connection when file, concept and rationale nodes are included.)
- **7 thin communities (<3 nodes) omitted from report** — run `graphify query` to explore isolated nodes.

## Suggested Questions
_Questions this graph is uniquely positioned to answer:_

- **Why does `Plan de build de la story 5 : équipements Zigbee par deCONZ` connect `Conception technique de l'epic E01 : socle du hub` to `harnais_test.go`, `Charger`, `API locale du hub`, `Déploiement du hub sur le Raspberry Pi`?**
  _High betweenness centrality (0.115) - this node is a cross-community bridge._
- **What connects `github.com/vzwingma/NestorIA/composants/hub`, `Rust (alternative écartée)`, `Box Tydom (Delta Dore)` to the rest of the system?**
  _7 weakly-connected nodes found - possible documentation gaps or missing edges._
- **Should `harnais_test.go` be split into smaller, more focused modules?**
  _Cohesion score 0.07411504424778761 - nodes in this community are weakly interconnected._
- **Why does `Conception technique de l'epic E01 : socle du hub` connect `Conception technique de l'epic E01 : socle du hub` to `harnais_test.go`, `Charger`, `API locale du hub`, `NestorIA : cahier des besoins (PRD)`, `Déploiement du hub sur le Raspberry Pi`, `Story 1 : Piloter en local un équipement simulé`, `Epic E01 : Le hub pilote en local des équipements simulés et la Freebox`, `ADR-0002 : Zigbee2MQTT, bascule en une fois sur la ConBee III`, `Inconnu`?**
  _High betweenness centrality (0.108) - this node is a cross-community bridge._
- **Should `testing.T` be split into smaller, more focused modules?**
  _Cohesion score 0.0757314974182444 - nodes in this community are weakly interconnected._
- **Why does `Déploiement du hub sur le Raspberry Pi` connect `Déploiement du hub sur le Raspberry Pi` to `harnais_test.go`, `API locale du hub`, `NestorIA : cahier des besoins (PRD)`, `Story 1 : Piloter en local un équipement simulé`, `hub`, `ADR-0002 : Zigbee2MQTT, bascule en une fois sur la ConBee III`, `Conception technique de l'epic E01 : socle du hub`?**
  _High betweenness centrality (0.061) - this node is a cross-community bridge._
- **Should `Serveur` be split into smaller, more focused modules?**
  _Cohesion score 0.11450980392156863 - nodes in this community are weakly interconnected._