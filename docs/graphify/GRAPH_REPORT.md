# Graph Report - nestoria  (2026-12-21)

## Corpus Check
- 144 files · ~107,572 words
- Verdict: corpus is large enough that graph structure adds value.
- Unclassified: 42 file(s) not represented in the graph (top: .bru 34, (none) 4, .toml 2)
- WARNING: 42 of 186 files seen (23%) have no supported extractor and are missing from this graph entirely. It may look complete while representing only part of the codebase.

## Summary
- 1335 nodes · 4011 edges · 67 communities (62 shown, 5 thin omitted)
- Extraction: 85% EXTRACTED · 15% INFERRED · 0% AMBIGUOUS · INFERRED: 590 edges (avg confidence: 0.84)
- Token cost: 415,041 input · 0 output

## Graph Freshness
- Built from commit: `0d675aa5`
- Run `git rev-parse HEAD` and compare to check if the graph is stale.
- Run `graphify update .` after code changes (no API cost).

## Community Hubs (Navigation)
- harnais_test.go
- AGENTS.md : consignes du projet NestorIA
- Serveur
- Charger
- fusionner
- API locale du hub
- Adaptateur
- NestorIA : cahier des besoins (PRD)
- Generer
- mesure_latence_domoticz.py
- with
- updates
- time.Time
- overrides
- Journal
- Equipement
- Instantane
- simulateurZ2M
- Story 3 : Connaître la présence et la connexion par la Freebox
- steps
- context.Context
- Déploiement du hub sur le Raspberry Pi
- hub.yml
- deconz/deconz_test.go
- equipements
- E05 : Accès distant sécurisé
- context.Context
- environment
- ADR-0002 : Zigbee2MQTT, bascule en une fois sur la ConBee III
- testing.T
- publication
- Inconnu
- story-piloter-des-groupes-natifs-plan.md
- groupes
- groupes
- demarrerSurveillance
- Epic E01 : Le hub pilote en local des équipements simulés et la Freebox
- lancer
- tests
- pieces
- Simulateur
- log/slog.Logger
- client
- on
- Instantane
- emetteur
- parcours.sh
- github.com/vzwingma/NestorIA/composants/hub
- .majEtat
- Nouveau
- Adaptateur
- jetonAbonnement
- time.Time
- story-connaitre-la-presence-et-la-connexion-par-la-freebox-plan.md
- TestCoupureEtRetourDuBroker
- Disponibilite
- deconz
- sim
- services
- freebox
- tests
- Diffuser
- Freebox
- mesures
- mesures
- hub

## God Nodes (most connected - your core abstractions)
1. `Serveur` - 37 edges
2. `Capacite` - 31 edges
3. `with` - 31 edges
4. `Equipement` - 30 edges
5. `appeler()` - 30 edges
6. `Adaptateur` - 29 edges
7. `Adaptateur` - 26 edges
8. `Charger()` - 26 edges
9. `Revendications` - 24 edges
10. `Etat` - 24 edges

## Surprising Connections (you probably didn't know these)
- `Vérification de conception` --references--> `Diffuser()`  [INFERRED]
  _bmad-output/initiative-nestor-ia/tickets/epic-socle-du-hub/tickets/story-piloter-des-groupes-natifs-plan.md → composants/hub/internal/pilotage/groupe.go
- `AD-9 : Faux deCONZ dans le simulateur` --references--> `Faux`  [INFERRED]
  _bmad-output/initiative-nestor-ia/tickets/epic-socle-du-hub/arch-epic-socle-du-hub/arch-epic-socle-du-hub.md → composants/hub/internal/deconz/faux/faux.go
- `Code Map` --references--> `Ouvrir()`  [INFERRED]
  _bmad-output/initiative-nestor-ia/tickets/epic-socle-du-hub/tickets/story-fiabiliser-le-pilotage-local-du-hub-plan.md → composants/hub/internal/journal/journal.go
- `Code Map` --references--> `verifierIdentite()`  [INFERRED]
  _bmad-output/initiative-nestor-ia/tickets/epic-socle-du-hub/tickets/story-piloter-des-groupes-natifs-plan.md → composants/hub/internal/config/config.go
- `Code Map` --references--> `servir()`  [INFERRED]
  _bmad-output/initiative-nestor-ia/tickets/epic-socle-du-hub/tickets/story-fiabiliser-le-pilotage-local-du-hub-plan.md → composants/hub/cmd/nestor-ia-hub/main.go

## Import Cycles
- None detected.

## Hyperedges (group relationships)
- **Identité locale hors ligne du hub** — docs_architecture_adr_0005_jetons_identite_emis_par_le_hub_clé_ed25519_du_hub, docs_architecture_adr_0005_jetons_identite_emis_par_le_hub_appairage, docs_architecture_adr_0005_jetons_identite_emis_par_le_hub_jeton_d_appareil, docs_architecture_adr_0005_jetons_identite_emis_par_le_hub_registre_des_appareils, docs_architecture_adr_0005_jetons_identite_emis_par_le_hub_révocation, docs_architecture_adr_0005_jetons_identite_emis_par_le_hub_borne_basse_de_l_heure [EXTRACTED 1.00]
- **Pilotage deCONZ derrière une interface de passerelle** — bmad_output_initiative_nestor_ia_tickets_epic_socle_du_hub_arch_epic_socle_du_hub_arch_epic_socle_du_hub_ad_1, bmad_output_initiative_nestor_ia_tickets_epic_socle_du_hub_arch_epic_socle_du_hub_arch_epic_socle_du_hub_ad_3, bmad_output_initiative_nestor_ia_tickets_epic_socle_du_hub_arch_epic_socle_du_hub_arch_epic_socle_du_hub_ad_4, bmad_output_initiative_nestor_ia_tickets_epic_socle_du_hub_arch_epic_socle_du_hub_arch_epic_socle_du_hub_ad_10, api_pilote, pilotage_multi, deconz_adaptateur [EXTRACTED 1.00]
- **Transition Zigbee de deCONZ vers Zigbee2MQTT** — docs_architecture_adr_0006_deconz_transitoire_deconz, docs_architecture_adr_0006_deconz_transitoire_adaptateur_deconz, docs_architecture_adr_0002_zigbee2mqtt_bascule_unique_bascule_unique, docs_architecture_adr_0002_zigbee2mqtt_bascule_unique_zigbee2mqtt, docs_architecture_adr_0002_zigbee2mqtt_bascule_unique_retour_arrière_deconz, docs_architecture_adr_0002_zigbee2mqtt_bascule_unique_conbee_iii [EXTRACTED 1.00]
- **Transition Zigbee : deCONZ, bascule Zigbee2MQTT et repli** — bmad_output_initiative_nestor_ia_prd_nestor_ia_prd_nestor_ia_oq_9, bmad_output_initiative_nestor_ia_prd_nestor_ia_prd_nestor_ia_e04, bmad_output_initiative_nestor_ia_prd_nestor_ia_prd_nestor_ia_deconz, bmad_output_initiative_nestor_ia_prd_nestor_ia_prd_nestor_ia_zigbee2mqtt, bmad_output_initiative_nestor_ia_tickets_epic_socle_du_hub_tickets_story_piloter_les_vrais_equipements_zigbee_par_deconz [EXTRACTED 1.00]
- **Garde-fous de l'IA** — bmad_output_initiative_nestor_ia_prd_nestor_ia_prd_nestor_ia_inv_4, bmad_output_initiative_nestor_ia_prd_nestor_ia_prd_nestor_ia_inv_5, bmad_output_initiative_nestor_ia_prd_nestor_ia_prd_nestor_ia_inv_11, bmad_output_initiative_nestor_ia_prd_nestor_ia_prd_nestor_ia_e09, bmad_output_initiative_nestor_ia_prd_nestor_ia_prd_nestor_ia_e10 [INFERRED 0.85]

## Communities (67 total, 5 thin omitted)

### Community 0 - "harnais_test.go"
Cohesion: 0.08
Nodes (11): cleRecu, TestValiderAdresse(), estDeconz(), TestIsolation(), aleatoire(), ValiderAdresse(), fichierGroupes, fichierMesures (+3 more)

### Community 1 - "AGENTS.md : consignes du projet NestorIA"
Cohesion: 0.33
Nodes (6): perimetre, publier, if, name, outputs, runs-on

### Community 2 - "Serveur"
Cohesion: 0.09
Nodes (32): demandeCommande, Route, Serveur, vueGroupe, vueMesure, vuePiece, vueResultat, Code Map (+24 more)

### Community 3 - "Charger"
Cohesion: 0.10
Nodes (26): enregistrerProtocoles(), TestMain(), Charger(), EnregistrerProtocole(), ligne(), lire(), lireAdresse(), nomsProtocoles() (+18 more)

### Community 4 - "fusionner"
Cohesion: 0.06
Nodes (36): BRANCHE, GH_TOKEN, PR, SHA, concurrency, if, name, permissions (+28 more)

### Community 5 - "API locale du hub"
Cohesion: 0.08
Nodes (36): Hub NestorIA (README), Adaptateur Zigbee2MQTT, uniqueid, equipements, adresse, alias, id, murale (+28 more)

### Community 6 - "Adaptateur"
Cohesion: 0.22
Nodes (7): MemeValeur(), TestAbonnementNonConfirme(), TestAccusePosterieurALEnvoi(), TestPerteSignaleeApresReconnexion(), copie(), nouvelAdaptateur(), Adaptateur

### Community 7 - "NestorIA : cahier des besoins (PRD)"
Cohesion: 0.08
Nodes (40): Travaux reportés (deferred-work), Initiative : NestorIA remplace Domoticz sans regret, Mémoire de l'initiative NestorIA (.memlog), NestorIA : cahier des besoins (PRD), OQ-10 : Identité hors ligne, Exigences : industrialisation, images signées cosign et parité tracée (E01-REQ-32 à 34), Exigences : modèle d'équipement et commande locale (E01-REQ-01 à 11, 44 à 48), Story 6 : Fiabiliser le pilotage local du hub (+32 more)

### Community 8 - "Generer"
Cohesion: 0.40
Nodes (5): if, name, needs, runs-on, e2e

### Community 9 - "mesure_latence_domoticz.py"
Cohesion: 0.16
Nodes (8): appel(), etat(), main(), commander(), main(), p95(), hote_local(), _hote_local()

### Community 10 - "with"
Cohesion: 0.07
Nodes (27): with, build-args, cache, cache-dependency-path, check-latest, context, exit-code, fetch-depth (+19 more)

### Community 11 - "updates"
Cohesion: 0.08
Nodes (24): update-types, prefix, update-types, update-types, actions-mineures, docker-mineures, go-mineures, npm-mineures (+16 more)

### Community 12 - "time.Time"
Cohesion: 0.11
Nodes (17): adresseDe(), depuisDeconz(), heureDeconz(), ignoree(), joignable(), rattachee(), TestConversions(), TestRattachement() (+9 more)

### Community 13 - "overrides"
Cohesion: 0.08
Nodes (20): @playwright/test, @usebruno/cli, description, devDependencies, @playwright/test@1.66.1, @usebruno/cli@4.4.0, name, overrides (+12 more)

### Community 14 - "Journal"
Cohesion: 0.23
Nodes (13): finitSansSaut(), Ouvrir(), TestFichierEtRelecture(), tronquer(), actions(), ouvrir(), TestEntreeEnEchecEcriteALaFermeture(), TestEntreeEnEchecReecrite() (+5 more)

### Community 15 - "Equipement"
Cohesion: 0.23
Nodes (17): equipement(), CapacitesDe(), TestCapacitesParType(), TestCommandable(), DepuisZ2M(), commande(), eq(), TestCapacitesHorsEquipementIgnorees() (+9 more)

### Community 16 - "Instantane"
Cohesion: 0.13
Nodes (24): Inventaire de parité Domoticz (OQ-7), Script dzVents Zigbee_health, Script dzVents Zigbee_map, Box Tydom (Delta Dore), CAP-1 : Modèle d'équipement et groupes, CAP-11 : Exploitation, CAP-2 : Intégrations locales, CAP-3 : Présence et mode (+16 more)

### Community 17 - "simulateurZ2M"
Cohesion: 0.17
Nodes (12): cap_drop, container_name, image, networks, ports, read_only, restart, security_opt (+4 more)

### Community 18 - "Story 3 : Connaître la présence et la connexion par la Freebox"
Cohesion: 0.24
Nodes (8): Alerte, Freebox OS, OQ-11 : Présence fiable, Présence (Présents / Absents), UJ-2 : Départ et retour, UJ-5 : Panne d'un équipement, Exigences : Freebox et présence (E01-REQ-16 à 24, 49, 50, 54), Story 3 : Connaître la présence et la connexion par la Freebox

### Community 19 - "steps"
Cohesion: 0.21
Nodes (17): steps, FORCER, HUB, NESTOR_IA_BIN_TESTS, PILE, SONAR_TOKEN, steps, steps (+9 more)

### Community 20 - "context.Context"
Cohesion: 0.19
Nodes (13): concerne(), satisfait(), versDeconz(), versLuminosite(), copie(), TestNormaliserValeur(), NormaliserValeur(), piloteLent (+5 more)

### Community 21 - "Déploiement du hub sur le Raspberry Pi"
Cohesion: 0.11
Nodes (23): AGENTS.md : consignes du projet NestorIA, Méthode BMAD, CLAUDE.md : règles Graphify, Graphify, NESTOR_IA_CHIFFREMENT_CLE, NESTOR_IA_DECONZ_CLE, NESTOR_IA_DECONZ_URL, NESTOR_IA_FREEBOX_URL (+15 more)

### Community 22 - "hub.yml"
Cohesion: 0.14
Nodes (13): concurrency, cancel-in-progress, group, env, CHEMINS_PUBLICATION, IMAGE_HUB, jobs, qualite (+5 more)

### Community 23 - "deconz/deconz_test.go"
Cohesion: 0.08
Nodes (35): Nouveau(), attendre(), demarrer(), demarrerSur(), non(), oui(), TestAccusePosterieurALEnvoi(), TestAllumerLumiereNiveauMemorise() (+27 more)

### Community 24 - "equipements"
Cohesion: 0.17
Nodes (11): nom, uniqueid, equipements, adresse, alias, id, murale, nom (+3 more)

### Community 25 - "E05 : Accès distant sécurisé"
Cohesion: 0.14
Nodes (20): CAP-10 : Messagerie Signal, CAP-4 : Scénarios et règles, CAP-6 : Accès distant et identités, CAP-7 : Application, CAP-8 : Historique et énergie, CAP-9 : Assistant IA, E03 : Scénarios, mode et présence, E05 : Accès distant sécurisé (+12 more)

### Community 26 - "context.Context"
Cohesion: 0.23
Nodes (6): code(), TestAutorisationEtReleve(), Source, source, Acces, Client

### Community 27 - "environment"
Cohesion: 0.17
Nodes (15): CI, NESTOR_IA_BIN, NESTOR_IA_BROKER, NESTOR_IA_CHIFFREMENT_CLE, NESTOR_IA_CONFIG, NESTOR_IA_DECONZ_URL, NESTOR_IA_DONNEES, NESTOR_IA_FREEBOX_PERIODE (+7 more)

### Community 28 - "ADR-0002 : Zigbee2MQTT, bascule en une fois sur la ConBee III"
Cohesion: 0.12
Nodes (16): Faux deCONZ, Simulateur Zigbee2MQTT, configs, mosquitto, content, internal, networks, nestor-ia (+8 more)

### Community 29 - "testing.T"
Cohesion: 0.07
Nodes (89): Pilote, Review Triage Log, executer(), main(), adresseLibre(), configuration(), TestAide(), TestArretPendantUneCommande() (+81 more)

### Community 30 - "publication"
Cohesion: 0.22
Nodes (9): publication, permissions, contents, id-token, if, name, needs, permissions (+1 more)

### Community 31 - "Inconnu"
Cohesion: 0.29
Nodes (7): Nouveau(), TestAiguillageParProtocole(), TestProtocoleSansAdaptateur(), passerelleTransitoire, Inconnu, fausse, Passerelle

### Community 33 - "story-piloter-des-groupes-natifs-plan.md"
Cohesion: 0.20
Nodes (9): Boundaries & Constraints, I/O & Edge-Case Matrix, Implementation Notes, Intent, Plan Change Log, Review Triage Log, Tasks & Acceptance, Verification (+1 more)

### Community 34 - "groupes"
Cohesion: 0.25
Nodes (7): groupes, alias, famille, id, membres, nom, pieceId

### Community 35 - "groupes"
Cohesion: 0.25
Nodes (7): groupes, alias, famille, id, membres, nom, pieceId

### Community 36 - "demarrerSurveillance"
Cohesion: 0.18
Nodes (11): Nouveau(), TestCertificats(), ValiderURL(), demarrerSurveillance(), TestCleFichier(), EcrireAtomique(), Generer(), Lire() (+3 more)

### Community 37 - "Epic E01 : Le hub pilote en local des équipements simulés et la Freebox"
Cohesion: 0.20
Nodes (12): Script dzVents global_data.lua, deCONZ, Mesure de pièce, OKR-3 : Réactivité (p95 ≤ 160 ms en local), OQ-9 : Retour arrière de la bascule Zigbee par deCONZ, Conception technique de l'epic E01 : socle du hub, Exigences : équipements Zigbee réels par deCONZ (E01-REQ-35, 36, 38, 39, 51, 52), Exigences : fiabilité du pilotage local (E01-REQ-57 à 76) (+4 more)

### Community 38 - "lancer"
Cohesion: 0.23
Nodes (11): demarrerPasserelles(), servir(), configurerFreebox(), lirePeriodeFreebox(), lireTelephones(), TestPeriodeFreebox(), TestVariablesIllisibles(), Options (+3 more)

### Community 39 - "tests"
Cohesion: 0.33
Nodes (6): run, tests, working-directory, defaults, name, runs-on

### Community 40 - "pieces"
Cohesion: 0.33
Nodes (5): pieces, alias, id, nom, ordre

### Community 41 - "Simulateur"
Cohesion: 0.30
Nodes (7): arrondi(), borne(), Demarrer(), etatInitial(), appareil, Equipement, Simulateur

### Community 42 - "log/slog.Logger"
Cohesion: 0.21
Nodes (9): servirJusquALArret(), attendreArret(), env(), fausseFreebox(), fauxDeconz(), main(), simulateurZ2M(), Nouvelle() (+1 more)

### Community 43 - "client"
Cohesion: 0.35
Nodes (4): premiereErreur(), TestCleMasquee(), client, erreurDeconz

### Community 44 - "on"
Cohesion: 0.20
Nodes (10): default, description, type, forcer, on, pull_request, push, workflow_dispatch (+2 more)

### Community 46 - "emetteur"
Cohesion: 0.07
Nodes (41): Boundaries & Constraints, Code Map, I/O & Edge-Case Matrix, Implementation Notes, Intent, Plan Change Log, Tasks & Acceptance, Verification (+33 more)

### Community 49 - ".majEtat"
Cohesion: 0.31
Nodes (9): Alerte, Cible, Registre, meme(), Nouveau(), TestElagage(), TestUneAlerteParCondition(), Surveiller() (+1 more)

### Community 50 - "Nouveau"
Cohesion: 0.36
Nodes (7): adresseLibre(), attendreQue(), demarrerBroker(), equipementReel(), TestCoupureEtRetourDuBroker(), TestEtatAnterieurSansAccuse(), Nouveau()

### Community 51 - "Adaptateur"
Cohesion: 0.20
Nodes (17): demarrerSurveillance(), enregistrerEtats(), etatsConserves(), TestEtatsConserves(), normaliser(), Ouvrir(), TestFichierIllisible(), TestRelecture() (+9 more)

### Community 52 - "jetonAbonnement"
Cohesion: 0.22
Nodes (3): attendreAbonnement(), clientAbonnement, jetonAbonnement

### Community 53 - "time.Time"
Cohesion: 0.18
Nodes (10): Surveillance, instant(), majeure(), Valeur, Releve, Station, Mesure, Moniteur (+2 more)

### Community 54 - "story-connaitre-la-presence-et-la-connexion-par-la-freebox-plan.md"
Cohesion: 0.18
Nodes (10): Boundaries & Constraints, Code Map, I/O & Edge-Case Matrix, Implementation Notes, Intent, Plan Change Log, Review Triage Log, Tasks & Acceptance (+2 more)

### Community 55 - "TestCoupureEtRetourDuBroker"
Cohesion: 0.44
Nodes (6): nouveau(), TestAlertes(), TestPlayer(), TestPresence(), TestRedemarrage(), banc

### Community 56 - "Disponibilite"
Cohesion: 0.33
Nodes (4): vueEquipement, lireDispo(), TestDisponibilite(), Disponibilite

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

### Community 62 - "Diffuser"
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
  These have ≤1 connection - possible missing edges or undocumented components. (Counts symbols only; 308 node(s) total have ≤1 connection when file, concept and rationale nodes are included.)
- **5 thin communities (<3 nodes) omitted from report** — run `graphify query` to explore isolated nodes.

## Suggested Questions
_Questions this graph is uniquely positioned to answer:_

- **Why does `Plan de build de la story 5 : équipements Zigbee par deCONZ` connect `Epic E01 : Le hub pilote en local des équipements simulés et la Freebox` to `harnais_test.go`, `Charger`, `API locale du hub`, `Equipement`, `Déploiement du hub sur le Raspberry Pi`, `ADR-0002 : Zigbee2MQTT, bascule en une fois sur la ConBee III`?**
  _High betweenness centrality (0.089) - this node is a cross-community bridge._
- **What connects `github.com/vzwingma/NestorIA/composants/hub`, `Box Tydom (Delta Dore)`, `UJ-5 : Panne d'un équipement` to the rest of the system?**
  _7 weakly-connected nodes found - possible documentation gaps or missing edges._
- **Should `harnais_test.go` be split into smaller, more focused modules?**
  _Cohesion score 0.07691539306762561 - nodes in this community are weakly interconnected._
- **Why does `Conception technique de l'epic E01 : socle du hub` connect `Epic E01 : Le hub pilote en local des équipements simulés et la Freebox` to `harnais_test.go`, `Charger`, `API locale du hub`, `NestorIA : cahier des besoins (PRD)`, `Instantane`, `Déploiement du hub sur le Raspberry Pi`, `Inconnu`, `log/slog.Logger`?**
  _High betweenness centrality (0.078) - this node is a cross-community bridge._
- **Should `Serveur` be split into smaller, more focused modules?**
  _Cohesion score 0.09233176838810642 - nodes in this community are weakly interconnected._
- **Why does `services` connect `services` to `ADR-0002 : Zigbee2MQTT, bascule en une fois sur la ConBee III`, `deconz`, `sim`, `freebox`, `tests`, `hub`?**
  _High betweenness centrality (0.042) - this node is a cross-community bridge._
- **Should `Charger` be split into smaller, more focused modules?**
  _Cohesion score 0.10084033613445378 - nodes in this community are weakly interconnected._