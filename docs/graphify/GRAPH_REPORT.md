# Graph Report - nestoria  (2026-12-21)

## Corpus Check
- 143 files · ~105,420 words
- Verdict: corpus is large enough that graph structure adds value.
- Unclassified: 42 file(s) not represented in the graph (top: .bru 34, (none) 4, .toml 2)
- WARNING: 42 of 185 files seen (23%) have no supported extractor and are missing from this graph entirely. It may look complete while representing only part of the codebase.

## Summary
- 1317 nodes · 3987 edges · 64 communities (59 shown, 5 thin omitted)
- Extraction: 85% EXTRACTED · 15% INFERRED · 0% AMBIGUOUS · INFERRED: 596 edges (avg confidence: 0.84)
- Token cost: 415,041 input · 0 output

## Graph Freshness
- Built from commit: `8a4dfd2d`
- Run `git rev-parse HEAD` and compare to check if the graph is stale.
- Run `graphify update .` after code changes (no API cost).

## Community Hubs (Navigation)
- harnais_test.go
- appeler
- Serveur
- Charger
- fusionner
- API locale du hub
- Adaptateur
- NestorIA : cahier des besoins (PRD)
- attendreDispo
- mesure_latence_domoticz.py
- with
- updates
- Adaptateur
- overrides
- Journal
- Equipement
- Epic E01 : Le hub pilote en local des équipements simulés et la Freebox
- hub
- Story 3 : Connaître la présence et la connexion par la Freebox
- steps
- Capacite
- Déploiement du hub sur le Raspberry Pi
- hub.yml
- testing.T
- equipements
- E03 : Scénarios, mode et présence
- context.Context
- environment
- client
- deconz/deconz_test.go
- publication
- Inconnu
- story-piloter-des-groupes-natifs-plan.md
- groupes
- groupes
- story-fiabiliser-le-pilotage-local-du-hub-plan.md
- Conception technique de l'epic E01 : socle du hub
- lancer
- tests
- pieces
- equipements
- pieces
- qualite
- on
- Erreur
- emetteur
- parcours.sh
- github.com/vzwingma/NestorIA/composants/hub
- Registre
- log/slog.Logger
- integration/groupes_test.go
- time.Time
- story-connaitre-la-presence-et-la-connexion-par-la-freebox-plan.md
- nouveau
- deconz
- sim
- services
- freebox
- tests
- pilotage/groupe.go
- mesures
- mesures
- hub

## God Nodes (most connected - your core abstractions)
1. `Serveur` - 37 edges
2. `Capacite` - 31 edges
3. `Equipement` - 30 edges
4. `appeler()` - 30 edges
5. `with` - 30 edges
6. `Adaptateur` - 29 edges
7. `Adaptateur` - 26 edges
8. `Charger()` - 26 edges
9. `Revendications` - 24 edges
10. `Etat` - 24 edges

## Surprising Connections (you probably didn't know these)
- `Vérification de conception` --references--> `Diffuser()`  [INFERRED]
  _bmad-output/initiative-nestor-ia/tickets/epic-socle-du-hub/tickets/story-piloter-des-groupes-natifs-plan.md → composants/hub/internal/pilotage/groupe.go
- `Code Map` --references--> `drapeaux()`  [INFERRED]
  _bmad-output/initiative-nestor-ia/tickets/epic-socle-du-hub/tickets/story-fiabiliser-le-pilotage-local-du-hub-plan.md → composants/hub/cmd/nestor-ia-hub/main.go
- `Code Map` --references--> `servir()`  [INFERRED]
  _bmad-output/initiative-nestor-ia/tickets/epic-socle-du-hub/tickets/story-fiabiliser-le-pilotage-local-du-hub-plan.md → composants/hub/cmd/nestor-ia-hub/main.go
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

## Communities (64 total, 5 thin omitted)

### Community 0 - "harnais_test.go"
Cohesion: 0.07
Nodes (16): cleRecu, premiereErreur(), ignoree(), TestValiderAdresse(), estDeconz(), TestIsolation(), ValiderAdresse(), fichierEquipements (+8 more)

### Community 1 - "appeler"
Cohesion: 0.17
Nodes (21): mesuresParPiece(), signer(), TestCapaciteAbsente(), TestCapteurOuverture(), TestEquipementInjoignable(), TestJournalDesCommandes(), TestLireConfiguration(), TestLireEquipement() (+13 more)

### Community 2 - "Serveur"
Cohesion: 0.07
Nodes (41): demandeCommande, Route, Serveur, vueGroupe, vueMesure, vuePiece, vueResultat, Code Map (+33 more)

### Community 3 - "Charger"
Cohesion: 0.08
Nodes (34): enregistrerProtocoles(), TestMain(), attendreArret(), env(), fausseFreebox(), fauxDeconz(), main(), simulateurZ2M() (+26 more)

### Community 4 - "fusionner"
Cohesion: 0.06
Nodes (36): BRANCHE, GH_TOKEN, PR, SHA, concurrency, if, name, permissions (+28 more)

### Community 5 - "API locale du hub"
Cohesion: 0.11
Nodes (28): Plan de build de la story 5 : équipements Zigbee par deCONZ, Hub NestorIA (README), Adaptateur Zigbee2MQTT, Faux deCONZ, ADR-0002 : Zigbee2MQTT, bascule en une fois sur la ConBee III, Clé ConBee III, Zigbee2MQTT, ADR-0006 : Pilotage transitoire des équipements Zigbee par l'API REST de deCONZ (+20 more)

### Community 6 - "Adaptateur"
Cohesion: 0.07
Nodes (29): MemeValeur(), arrondi(), borne(), Demarrer(), adresseLibre(), attendreQue(), demarrerBroker(), equipementReel() (+21 more)

### Community 7 - "NestorIA : cahier des besoins (PRD)"
Cohesion: 0.07
Nodes (45): Travaux reportés (deferred-work), Initiative : NestorIA remplace Domoticz sans regret, Mémoire de l'initiative NestorIA (.memlog), NestorIA : cahier des besoins (PRD), Groupe natif, OQ-10 : Identité hors ligne, Zigbee2MQTT (+ ConBee III), Exigences : groupes natifs (E01-REQ-12 à 15) (+37 more)

### Community 8 - "attendreDispo"
Cohesion: 0.27
Nodes (17): commander(), etatDe(), TestAllumerLumiere(), TestCommandeRemplacee(), TestNiveauMemorise(), controlerDeconz(), journalDeconz(), TestDeconzAllumerLumiere() (+9 more)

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
Cohesion: 0.16
Nodes (10): adresseDe(), concerne(), joignable(), rattachee(), TestRattachement(), numero(), surveiller(), Adaptateur (+2 more)

### Community 13 - "overrides"
Cohesion: 0.08
Nodes (20): @playwright/test, @usebruno/cli, description, devDependencies, @playwright/test@1.66.1, @usebruno/cli@4.4.0, name, overrides (+12 more)

### Community 14 - "Journal"
Cohesion: 0.20
Nodes (16): finitSansSaut(), Ouvrir(), TestFichierEtRelecture(), tronquer(), actions(), ouvrir(), TestEntreeEnEchecEcriteALaFermeture(), TestEntreeEnEchecReecrite() (+8 more)

### Community 15 - "Equipement"
Cohesion: 0.17
Nodes (22): depuisDeconz(), heureDeconz(), TestConversions(), versNiveau(), equipement(), CapacitesDe(), TestCapacitesParType(), TestCommandable() (+14 more)

### Community 16 - "Epic E01 : Le hub pilote en local des équipements simulés et la Freebox"
Cohesion: 0.15
Nodes (22): Box Tydom (Delta Dore), CAP-1 : Modèle d'équipement et groupes, CAP-11 : Exploitation, CAP-2 : Intégrations locales, CAP-3 : Présence et mode, CAP-5 : Supervision, CAP-6 : Accès distant et identités, CAP-7 : Application (+14 more)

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
Cohesion: 0.20
Nodes (13): vueEquipement, satisfait(), versDeconz(), versLuminosite(), copie(), TestNormaliserValeur(), NormaliserValeur(), piloteLent (+5 more)

### Community 21 - "Déploiement du hub sur le Raspberry Pi"
Cohesion: 0.07
Nodes (33): AGENTS.md : consignes du projet NestorIA, Méthode BMAD, CLAUDE.md : règles Graphify, Graphify, Simulateur Zigbee2MQTT, configs, mosquitto, content (+25 more)

### Community 22 - "hub.yml"
Cohesion: 0.15
Nodes (12): concurrency, cancel-in-progress, group, name, needs, runs-on, env, IMAGE_HUB (+4 more)

### Community 23 - "testing.T"
Cohesion: 0.09
Nodes (37): Pilote, Review Triage Log, executer(), main(), adresseLibre(), configuration(), TestAide(), TestArretPendantUneCommande() (+29 more)

### Community 24 - "equipements"
Cohesion: 0.17
Nodes (11): nom, uniqueid, equipements, adresse, alias, id, murale, nom (+3 more)

### Community 25 - "E03 : Scénarios, mode et présence"
Cohesion: 0.23
Nodes (12): CAP-10 : Messagerie Signal, CAP-4 : Scénarios et règles, CAP-9 : Assistant IA, E03 : Scénarios, mode et présence, E09 : Assistant IA, E10 : Suggestions et anticipation, E11 : Signal, Mode du domicile (Normal / Été / Vacances) (+4 more)

### Community 26 - "context.Context"
Cohesion: 0.19
Nodes (9): code(), Nouveau(), TestAutorisationEtReleve(), TestCertificats(), ValiderURL(), Source, source, Acces (+1 more)

### Community 27 - "environment"
Cohesion: 0.19
Nodes (14): CI, NESTOR_IA_BIN, NESTOR_IA_BROKER, NESTOR_IA_CHIFFREMENT_CLE, NESTOR_IA_CONFIG, NESTOR_IA_DECONZ_URL, NESTOR_IA_DONNEES, NESTOR_IA_FREEBOX_URL (+6 more)

### Community 29 - "deconz/deconz_test.go"
Cohesion: 0.11
Nodes (31): Nouveau(), attendre(), demarrer(), demarrerSur(), non(), oui(), TestAccusePosterieurALEnvoi(), TestAllumerLumiereNiveauMemorise() (+23 more)

### Community 30 - "publication"
Cohesion: 0.22
Nodes (9): publication, permissions, contents, id-token, if, name, needs, permissions (+1 more)

### Community 31 - "Inconnu"
Cohesion: 0.28
Nodes (8): Nouveau(), TestAiguillageParProtocole(), TestProtocoleSansAdaptateur(), passerelleTransitoire, Inconnu, fausse, Multi, Passerelle

### Community 33 - "story-piloter-des-groupes-natifs-plan.md"
Cohesion: 0.20
Nodes (9): Boundaries & Constraints, I/O & Edge-Case Matrix, Implementation Notes, Intent, Plan Change Log, Review Triage Log, Tasks & Acceptance, Verification (+1 more)

### Community 34 - "groupes"
Cohesion: 0.25
Nodes (7): groupes, alias, famille, id, membres, nom, pieceId

### Community 35 - "groupes"
Cohesion: 0.25
Nodes (7): groupes, alias, famille, id, membres, nom, pieceId

### Community 36 - "story-fiabiliser-le-pilotage-local-du-hub-plan.md"
Cohesion: 0.15
Nodes (12): Boundaries & Constraints, Code Map, I/O & Edge-Case Matrix, Implementation Notes, Intent, Plan Change Log, Tasks & Acceptance, Verification (+4 more)

### Community 37 - "Conception technique de l'epic E01 : socle du hub"
Cohesion: 0.14
Nodes (16): Inventaire de parité Domoticz (OQ-7), Script dzVents global_data.lua, Script dzVents Zigbee_health, Script dzVents Zigbee_map, deCONZ, Mesure de pièce, OKR-5 : Supervision des équipements, OQ-9 : Retour arrière de la bascule Zigbee par deCONZ (+8 more)

### Community 38 - "lancer"
Cohesion: 0.21
Nodes (14): chargerOuCreerCle(), drapeaux(), emettreJeton(), env(), lancer(), autoriserFreebox(), listerAppareils(), preparerFreebox() (+6 more)

### Community 39 - "tests"
Cohesion: 0.33
Nodes (6): run, tests, working-directory, defaults, name, runs-on

### Community 40 - "pieces"
Cohesion: 0.33
Nodes (5): pieces, alias, id, nom, ordre

### Community 41 - "equipements"
Cohesion: 0.20
Nodes (11): uniqueid, equipements, adresse, alias, id, murale, nom, pieceId (+3 more)

### Community 42 - "pieces"
Cohesion: 0.40
Nodes (5): pieces, alias, id, nom, ordre

### Community 43 - "qualite"
Cohesion: 0.40
Nodes (5): qualite, if, name, needs, runs-on

### Community 44 - "on"
Cohesion: 0.40
Nodes (5): on, pull_request, push, workflow_dispatch, branches

### Community 46 - "emetteur"
Cohesion: 0.14
Nodes (17): emetteur(), revOK(), signer(), TestCleFichier(), TestEmettreRefuse(), TestEmettreVerifier(), TestJetonsRefuses(), TestRevendicationsObligatoires() (+9 more)

### Community 49 - "Registre"
Cohesion: 0.29
Nodes (10): Alerte, Cible, Registre, meme(), Nouveau(), TestElagage(), TestUneAlerteParCondition(), Surveiller() (+2 more)

### Community 51 - "log/slog.Logger"
Cohesion: 0.16
Nodes (19): demarrerPasserelles(), servir(), servirJusquALArret(), configurerFreebox(), demarrerSurveillance(), enregistrerEtats(), etatsConserves(), lireTelephones() (+11 more)

### Community 52 - "integration/groupes_test.go"
Cohesion: 0.42
Nodes (12): attendreGroupeDisponible(), commanderGroupe(), couper(), resultats(), TestCommandeDeGroupe(), TestEtatDeGroupe(), TestLumiereCoupeeAuMur(), TestMembreEnEchec() (+4 more)

### Community 53 - "time.Time"
Cohesion: 0.13
Nodes (15): Surveillance, alerte(), demarrerSurveillance(), instant(), majeure(), Nouveau(), Valeur, Releve (+7 more)

### Community 54 - "story-connaitre-la-presence-et-la-connexion-par-la-freebox-plan.md"
Cohesion: 0.18
Nodes (10): Boundaries & Constraints, Code Map, I/O & Edge-Case Matrix, Implementation Notes, Intent, Plan Change Log, Review Triage Log, Tasks & Acceptance (+2 more)

### Community 55 - "nouveau"
Cohesion: 0.44
Nodes (6): nouveau(), TestAlertes(), TestPlayer(), TestPresence(), TestRedemarrage(), banc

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

### Community 62 - "pilotage/groupe.go"
Cohesion: 0.52
Nodes (6): Diffuser(), Ordres(), TestOrdres(), Commandeur, Ordre, Resultat

### Community 64 - "mesures"
Cohesion: 0.40
Nodes (4): mesures, cle, nom, nomFreebox

### Community 65 - "mesures"
Cohesion: 0.40
Nodes (4): mesures, cle, nom, nomFreebox

### Community 66 - "hub"
Cohesion: 0.50
Nodes (4): depends_on, image, ports, hub

## Knowledge Gaps
- **7 isolated node(s):** `github.com/vzwingma/NestorIA/composants/hub`, `Box Tydom (Delta Dore)`, `UJ-5 : Panne d'un équipement`, `OQ-10 : Identité hors ligne`, `Rust (alternative écartée)` (+2 more)
  These have ≤1 connection - possible missing edges or undocumented components. (Counts symbols only; 302 node(s) total have ≤1 connection when file, concept and rationale nodes are included.)
- **5 thin communities (<3 nodes) omitted from report** — run `graphify query` to explore isolated nodes.

## Suggested Questions
_Questions this graph is uniquely positioned to answer:_

- **Why does `Plan de build de la story 5 : équipements Zigbee par deCONZ` connect `API locale du hub` to `harnais_test.go`, `Equipement`, `Déploiement du hub sur le Raspberry Pi`, `Conception technique de l'epic E01 : socle du hub`?**
  _High betweenness centrality (0.096) - this node is a cross-community bridge._
- **What connects `github.com/vzwingma/NestorIA/composants/hub`, `Box Tydom (Delta Dore)`, `UJ-5 : Panne d'un équipement` to the rest of the system?**
  _7 weakly-connected nodes found - possible documentation gaps or missing edges._
- **Should `harnais_test.go` be split into smaller, more focused modules?**
  _Cohesion score 0.07161147902869758 - nodes in this community are weakly interconnected._
- **Why does `Conception technique de l'epic E01 : socle du hub` connect `Conception technique de l'epic E01 : socle du hub` to `harnais_test.go`, `Charger`, `API locale du hub`, `NestorIA : cahier des besoins (PRD)`, `Epic E01 : Le hub pilote en local des équipements simulés et la Freebox`, `Déploiement du hub sur le Raspberry Pi`, `Inconnu`?**
  _High betweenness centrality (0.078) - this node is a cross-community bridge._
- **Should `Serveur` be split into smaller, more focused modules?**
  _Cohesion score 0.06764346764346764 - nodes in this community are weakly interconnected._
- **Why does `Déploiement du hub sur le Raspberry Pi` connect `Déploiement du hub sur le Raspberry Pi` to `harnais_test.go`, `API locale du hub`, `NestorIA : cahier des besoins (PRD)`, `hub`, `Conception technique de l'epic E01 : socle du hub`?**
  _High betweenness centrality (0.042) - this node is a cross-community bridge._
- **Should `Charger` be split into smaller, more focused modules?**
  _Cohesion score 0.08392603129445235 - nodes in this community are weakly interconnected._