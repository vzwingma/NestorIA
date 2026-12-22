# Graph Report - NestorIA  (2026-12-22)

## Corpus Check
- 147 files · ~118,371 words
- Verdict: corpus is large enough that graph structure adds value.
- Unclassified: 42 file(s) not represented in the graph (top: .bru 34, (none) 4, .toml 2)
- WARNING: 42 of 189 files seen (22%) have no supported extractor and are missing from this graph entirely. It may look complete while representing only part of the codebase.

## Summary
- 1423 nodes · 4313 edges · 74 communities (70 shown, 4 thin omitted)
- Extraction: 85% EXTRACTED · 15% INFERRED · 0% AMBIGUOUS · INFERRED: 629 edges (avg confidence: 0.84)
- Token cost: 415,041 input · 0 output

## Graph Freshness
- Built from the merged source revision: `398260beb4eda1d726a5c9b1b4805661094e83bf`
- Run `graphify update .` after code changes (no API cost).

## Community Hubs (Navigation)
- harnais_test.go
- perimetre
- Serveur
- Charger
- fusionner
- Conception technique de l'epic E01 : socle du hub
- Adaptateur
- NestorIA : cahier des besoins (PRD)
- e2e
- mesure_latence_domoticz.py
- with
- updates
- time.Time
- overrides
- Journal
- z2m_test.go
- Epic E01 : Le hub pilote en local des équipements simulés et la Freebox
- attendreDispo
- Story 3 : Connaître la présence et la connexion par la Freebox
- steps
- context.Context
- Déploiement du hub sur le Raspberry Pi
- hub.yml
- deconz/deconz_test.go
- equipements
- E05 : Accès distant sécurisé
- Client
- environment
- AGENTS.md : consignes du projet NestorIA
- testing.T
- publication
- modele.Inconnu
- story-piloter-des-groupes-natifs-plan.md
- groupes
- groupes
- appeler
- Inventaire de parité Domoticz (OQ-7)
- servir
- tests
- pieces
- integration/groupes_test.go
- story-fiabiliser-la-confirmation-des-commandes-deconz-plan.md
- client
- forcer
- modele.Instantane
- story-fiabiliser-le-pilotage-local-du-hub-plan.md
- parcours.sh
- github.com/vzwingma/NestorIA/composants/hub
- Registre
- plan-1-5-corrections-revue.md
- demarrerSurveillance
- OKR-3 : Réactivité (p95 ≤ 160 ms en local)
- .Mesures
- story-connaitre-la-presence-et-la-connexion-par-la-freebox-plan.md
- nouveau
- Adaptateur
- deconz
- sim
- services
- freebox
- tests
- Capacite
- equipements
- mesures
- mesures
- hub
- Generer
- Moniteur
- Fiabiliser la confirmation des commandes deCONZ
- TestPresenceMesuresEtAlertes
- ADR-0002 : Zigbee2MQTT, bascule en une fois sur la ConBee III
- pieces
- Erreur

## God Nodes (most connected - your core abstractions)
1. `Adaptateur` - 41 edges
2. `Serveur` - 37 edges
3. `Epic E01 : Le hub pilote en local des équipements simulés et la Freebox` - 36 edges
4. `appeler()` - 35 edges
5. `Capacite` - 34 edges
6. `Equipement` - 31 edges
7. `with` - 31 edges
8. `NestorIA : cahier des besoins (PRD)` - 31 edges
9. `Adaptateur` - 29 edges
10. `attendreDispo()` - 27 edges

## Surprising Connections (you probably didn't know these)
- `Vérification de conception` --references--> `Diffuser()`  [INFERRED]
  _bmad-output/initiative-nestor-ia/tickets/epic-socle-du-hub/tickets/story-piloter-des-groupes-natifs-plan.md → composants/hub/internal/pilotage/groupe.go
- `Code Map` --references--> `versDeconz()`  [INFERRED]
  _bmad-output/initiative-nestor-ia/tickets/epic-socle-du-hub/tickets/story-fiabiliser-la-confirmation-des-commandes-deconz-plan.md → composants/hub/internal/deconz/conversion.go
- `Code Map` --references--> `reception`  [INFERRED]
  _bmad-output/initiative-nestor-ia/tickets/epic-socle-du-hub/tickets/story-fiabiliser-la-confirmation-des-commandes-deconz-plan.md → composants/hub/internal/deconz/deconz.go
- `AD-9 : Faux deCONZ dans le simulateur` --references--> `Faux`  [INFERRED]
  _bmad-output/initiative-nestor-ia/tickets/epic-socle-du-hub/arch-epic-socle-du-hub/arch-epic-socle-du-hub.md → composants/hub/internal/deconz/faux/faux.go
- `Vérification de conception` --references--> `demarrerPasserelles()`  [INFERRED]
  _bmad-output/initiative-nestor-ia/plan-1-5-corrections-revue.md → composants/hub/cmd/nestor-ia-hub/main.go

## Import Cycles
- None detected.

## Hyperedges (group relationships)
- **Identité locale hors ligne du hub** — docs_architecture_adr_0005_jetons_identite_emis_par_le_hub_clé_ed25519_du_hub, docs_architecture_adr_0005_jetons_identite_emis_par_le_hub_appairage, docs_architecture_adr_0005_jetons_identite_emis_par_le_hub_jeton_d_appareil, docs_architecture_adr_0005_jetons_identite_emis_par_le_hub_registre_des_appareils, docs_architecture_adr_0005_jetons_identite_emis_par_le_hub_révocation, docs_architecture_adr_0005_jetons_identite_emis_par_le_hub_borne_basse_de_l_heure [EXTRACTED 1.00]
- **Pilotage deCONZ derrière une interface de passerelle** — bmad_output_initiative_nestor_ia_tickets_epic_socle_du_hub_arch_epic_socle_du_hub_arch_epic_socle_du_hub_ad_1, bmad_output_initiative_nestor_ia_tickets_epic_socle_du_hub_arch_epic_socle_du_hub_arch_epic_socle_du_hub_ad_3, bmad_output_initiative_nestor_ia_tickets_epic_socle_du_hub_arch_epic_socle_du_hub_arch_epic_socle_du_hub_ad_4, bmad_output_initiative_nestor_ia_tickets_epic_socle_du_hub_arch_epic_socle_du_hub_arch_epic_socle_du_hub_ad_10, api_pilote, pilotage_multi, deconz_adaptateur [EXTRACTED 1.00]
- **Transition Zigbee de deCONZ vers Zigbee2MQTT** — docs_architecture_adr_0006_deconz_transitoire_deconz, docs_architecture_adr_0006_deconz_transitoire_adaptateur_deconz, docs_architecture_adr_0002_zigbee2mqtt_bascule_unique_bascule_unique, docs_architecture_adr_0002_zigbee2mqtt_bascule_unique_zigbee2mqtt, docs_architecture_adr_0002_zigbee2mqtt_bascule_unique_retour_arrière_deconz, docs_architecture_adr_0002_zigbee2mqtt_bascule_unique_conbee_iii [EXTRACTED 1.00]
- **Transition Zigbee : deCONZ, bascule Zigbee2MQTT et repli** — bmad_output_initiative_nestor_ia_prd_nestor_ia_prd_nestor_ia_oq_9, bmad_output_initiative_nestor_ia_prd_nestor_ia_prd_nestor_ia_e04, bmad_output_initiative_nestor_ia_prd_nestor_ia_prd_nestor_ia_deconz, bmad_output_initiative_nestor_ia_prd_nestor_ia_prd_nestor_ia_zigbee2mqtt, bmad_output_initiative_nestor_ia_tickets_epic_socle_du_hub_tickets_story_piloter_les_vrais_equipements_zigbee_par_deconz [EXTRACTED 1.00]
- **Garde-fous de l'IA** — bmad_output_initiative_nestor_ia_prd_nestor_ia_prd_nestor_ia_inv_4, bmad_output_initiative_nestor_ia_prd_nestor_ia_prd_nestor_ia_inv_5, bmad_output_initiative_nestor_ia_prd_nestor_ia_prd_nestor_ia_inv_11, bmad_output_initiative_nestor_ia_prd_nestor_ia_prd_nestor_ia_e09, bmad_output_initiative_nestor_ia_prd_nestor_ia_prd_nestor_ia_e10 [INFERRED 0.85]

## Communities (74 total, 4 thin omitted)

### Community 0 - "harnais_test.go"
Cohesion: 0.07
Nodes (16): cleRecu, premiereErreur(), ignoree(), TestValiderAdresse(), estDeconz(), TestIsolation(), ValiderAdresse(), fichierEquipements (+8 more)

### Community 1 - "perimetre"
Cohesion: 0.33
Nodes (6): perimetre, publier, if, name, outputs, runs-on

### Community 2 - "Serveur"
Cohesion: 0.06
Nodes (43): demandeCommande, Route, Serveur, vueGroupe, vueMesure, vuePiece, vueResultat, Code Map (+35 more)

### Community 3 - "Charger"
Cohesion: 0.08
Nodes (39): enregistrerProtocoles(), main(), TestMain(), Charger(), EnregistrerProtocole(), ligne(), lire(), lireAdresse() (+31 more)

### Community 4 - "fusionner"
Cohesion: 0.06
Nodes (36): BRANCHE, GH_TOKEN, PR, SHA, concurrency, if, name, permissions (+28 more)

### Community 5 - "Conception technique de l'epic E01 : socle du hub"
Cohesion: 0.12
Nodes (26): Conception technique de l'epic E01 : socle du hub, Plan de build de la story 5 : équipements Zigbee par deCONZ, ValiderAdresse(), Hub NestorIA (README), Adaptateur Zigbee2MQTT, Faux deCONZ, ADR-0006 : Pilotage transitoire des équipements Zigbee par l'API REST de deCONZ, Adaptateur deCONZ transitoire (+18 more)

### Community 6 - "Adaptateur"
Cohesion: 0.06
Nodes (34): servirJusquALArret(), attendreArret(), env(), fausseFreebox(), fauxDeconz(), main(), simulateurZ2M(), MemeValeur() (+26 more)

### Community 7 - "NestorIA : cahier des besoins (PRD)"
Cohesion: 0.09
Nodes (32): Initiative : NestorIA remplace Domoticz sans regret, Mémoire de l'initiative NestorIA (.memlog), NestorIA : cahier des besoins (PRD), Domoticz (existant), E12 : Exploitation et arrêt de Domoticz, ADR-0001 : Go pour le hub et les services cloud, Go, Rust (alternative écartée) (+24 more)

### Community 8 - "e2e"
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
Cohesion: 0.12
Nodes (16): adresseDe(), heureDeconz(), joignable(), rattachee(), satisfait(), TestRattachement(), copie(), numero() (+8 more)

### Community 13 - "overrides"
Cohesion: 0.08
Nodes (20): @playwright/test, @usebruno/cli, description, devDependencies, @playwright/test@1.66.1, @usebruno/cli@4.4.0, name, overrides (+12 more)

### Community 14 - "Journal"
Cohesion: 0.24
Nodes (13): finitSansSaut(), Ouvrir(), TestFichierEtRelecture(), tronquer(), actions(), ouvrir(), TestEntreeEnEchecEcriteALaFermeture(), TestEntreeEnEchecReecrite() (+5 more)

### Community 15 - "z2m_test.go"
Cohesion: 0.33
Nodes (12): DepuisZ2M(), commande(), eq(), TestCapacitesHorsEquipementIgnorees(), TestCapteurClimatDevicesTempHumidityLua(), TestDisponibilite(), TestMarche(), TestNiveauAllerRetour() (+4 more)

### Community 16 - "Epic E01 : Le hub pilote en local des équipements simulés et la Freebox"
Cohesion: 0.14
Nodes (25): Travaux reportés (deferred-work), Box Tydom (Delta Dore), CAP-1 : Modèle d'équipement et groupes, CAP-11 : Exploitation, CAP-2 : Intégrations locales, CAP-3 : Présence et mode, CAP-5 : Supervision, E02 : Tydom natif (+17 more)

### Community 17 - "attendreDispo"
Cohesion: 0.20
Nodes (28): Code Map, commander(), etatDe(), TestAllumerLumiere(), TestCommandeRemplacee(), TestEquipementInjoignable(), TestJournalDesCommandes(), TestNiveauMemorise() (+20 more)

### Community 18 - "Story 3 : Connaître la présence et la connexion par la Freebox"
Cohesion: 0.24
Nodes (8): Alerte, Freebox OS, OQ-11 : Présence fiable, Présence (Présents / Absents), UJ-2 : Départ et retour, UJ-5 : Panne d'un équipement, Exigences : Freebox et présence (E01-REQ-16 à 24, 49, 50, 54), Story 3 : Connaître la présence et la connexion par la Freebox

### Community 19 - "steps"
Cohesion: 0.21
Nodes (17): steps, FORCER, HUB, NESTOR_IA_BIN_TESTS, PILE, SONAR_TOKEN, steps, steps (+9 more)

### Community 20 - "context.Context"
Cohesion: 0.48
Nodes (3): piloteLent, piloteTemoin, Etat

### Community 21 - "Déploiement du hub sur le Raspberry Pi"
Cohesion: 0.08
Nodes (31): NESTOR_IA_CHIFFREMENT_CLE, NESTOR_IA_DECONZ_CLE, NESTOR_IA_DECONZ_URL, NESTOR_IA_FREEBOX_URL, NESTOR_IA_HUB_ID, NESTOR_IA_TELEPHONES, cap_drop, container_name (+23 more)

### Community 22 - "hub.yml"
Cohesion: 0.14
Nodes (13): concurrency, cancel-in-progress, group, env, CHEMINS_PUBLICATION, IMAGE_HUB, jobs, qualite (+5 more)

### Community 23 - "deconz/deconz_test.go"
Cohesion: 0.15
Nodes (42): attendre(), commanderEnFond(), connecter(), demarrer(), demarrerSur(), evenementLumiere(), non(), oui() (+34 more)

### Community 24 - "equipements"
Cohesion: 0.17
Nodes (11): nom, uniqueid, equipements, adresse, alias, id, murale, nom (+3 more)

### Community 25 - "E05 : Accès distant sécurisé"
Cohesion: 0.16
Nodes (18): CAP-10 : Messagerie Signal, CAP-4 : Scénarios et règles, CAP-6 : Accès distant et identités, CAP-8 : Historique et énergie, CAP-9 : Assistant IA, E03 : Scénarios, mode et présence, E05 : Accès distant sécurisé, E06 : Application v1 (+10 more)

### Community 26 - "Client"
Cohesion: 0.08
Nodes (27): code(), Nouveau(), TestAutorisationEtReleve(), TestCertificats(), ValiderURL(), emetteur(), revOK(), signer() (+19 more)

### Community 27 - "environment"
Cohesion: 0.16
Nodes (15): CI, NESTOR_IA_BIN, NESTOR_IA_BROKER, NESTOR_IA_CHIFFREMENT_CLE, NESTOR_IA_CONFIG, NESTOR_IA_DECONZ_URL, NESTOR_IA_DONNEES, NESTOR_IA_FREEBOX_PERIODE (+7 more)

### Community 28 - "AGENTS.md : consignes du projet NestorIA"
Cohesion: 0.14
Nodes (14): AGENTS.md : consignes du projet NestorIA, Méthode BMAD, CLAUDE.md : règles Graphify, Graphify, Simulateur Zigbee2MQTT, configs, mosquitto, content (+6 more)

### Community 29 - "testing.T"
Cohesion: 0.12
Nodes (27): Pilote, executer(), adresseLibre(), configuration(), ecrireConfiguration(), TestArretPendantUneCommande(), TestDelaiAccuseInvalide(), TestDemarrageDeconzSansMQTT() (+19 more)

### Community 30 - "publication"
Cohesion: 0.22
Nodes (9): publication, permissions, contents, id-token, if, name, needs, permissions (+1 more)

### Community 31 - "modele.Inconnu"
Cohesion: 0.26
Nodes (7): demarrerDeconz(), Nouveau(), TestAiguillageParProtocole(), TestProtocoleSansAdaptateur(), passerelleTransitoire, fausse, Passerelle

### Community 33 - "story-piloter-des-groupes-natifs-plan.md"
Cohesion: 0.20
Nodes (9): Boundaries & Constraints, I/O & Edge-Case Matrix, Implementation Notes, Intent, Plan Change Log, Review Triage Log, Tasks & Acceptance, Verification (+1 more)

### Community 34 - "groupes"
Cohesion: 0.25
Nodes (7): groupes, alias, famille, id, membres, nom, pieceId

### Community 35 - "groupes"
Cohesion: 0.25
Nodes (7): groupes, alias, famille, id, membres, nom, pieceId

### Community 36 - "appeler"
Cohesion: 0.22
Nodes (15): attendreMesureMQTT(), mesuresParPiece(), TestCapteurOuverture(), TestLireConfiguration(), TestLireEquipement(), TestListerEquipements(), TestListerPieces(), TestOpenAPIPublie() (+7 more)

### Community 37 - "Inventaire de parité Domoticz (OQ-7)"
Cohesion: 0.17
Nodes (13): Inventaire de parité Domoticz (OQ-7), Script dzVents global_data.lua, Script dzVents Zigbee_health, Script dzVents Zigbee_map, deCONZ, Mesure de pièce, OKR-5 : Supervision des équipements, OQ-9 : Retour arrière de la bascule Zigbee par deCONZ (+5 more)

### Community 38 - "servir"
Cohesion: 0.17
Nodes (18): Vérification de conception, Vérification de conception, demarrerPasserelles(), drapeaux(), emettreJeton(), env(), lancer(), servir() (+10 more)

### Community 39 - "tests"
Cohesion: 0.33
Nodes (6): run, tests, working-directory, defaults, name, runs-on

### Community 40 - "pieces"
Cohesion: 0.33
Nodes (5): pieces, alias, id, nom, ordre

### Community 41 - "integration/groupes_test.go"
Cohesion: 0.34
Nodes (13): attendreGroupeDisponible(), commanderGroupe(), couper(), resultats(), TestCommandeDeGroupe(), TestCommandeDeGroupeRefusee(), TestEtatDeGroupe(), TestLumiereCoupeeAuMur() (+5 more)

### Community 42 - "story-fiabiliser-la-confirmation-des-commandes-deconz-plan.md"
Cohesion: 0.13
Nodes (14): Boundaries & Constraints, Design Notes, I/O & Edge-Case Matrix, Implementation Notes, Intent, Plan Change Log, Review Triage Log, Tasks & Acceptance (+6 more)

### Community 43 - "client"
Cohesion: 0.47
Nodes (3): succesDeconz(), TestCleMasquee(), client

### Community 44 - "forcer"
Cohesion: 0.20
Nodes (10): default, description, type, forcer, on, pull_request, push, workflow_dispatch (+2 more)

### Community 45 - "modele.Instantane"
Cohesion: 0.24
Nodes (5): Nouveau(), TestOptionsInvalides(), TestRestaurer(), Options, Options

### Community 46 - "story-fiabiliser-le-pilotage-local-du-hub-plan.md"
Cohesion: 0.18
Nodes (10): Boundaries & Constraints, I/O & Edge-Case Matrix, Implementation Notes, Intent, Plan Change Log, Review Triage Log, Tasks & Acceptance, Verification (+2 more)

### Community 49 - "Registre"
Cohesion: 0.28
Nodes (9): Alerte, Cible, Registre, meme(), Nouveau(), TestElagage(), TestUneAlerteParCondition(), Surveiller() (+1 more)

### Community 50 - "plan-1-5-corrections-revue.md"
Cohesion: 0.18
Nodes (10): Boundaries & Constraints, Code Map, Design Notes, I/O & Edge-Case Matrix, Implementation Notes, Intent, Plan Change Log, Review Triage Log (+2 more)

### Community 51 - "demarrerSurveillance"
Cohesion: 0.19
Nodes (18): demarrerSurveillance(), enregistrerEtats(), etatsConserves(), TestEtatsConserves(), normaliser(), Ouvrir(), TestFichierIllisible(), TestRelecture() (+10 more)

### Community 52 - "OKR-3 : Réactivité (p95 ≤ 160 ms en local)"
Cohesion: 0.18
Nodes (5): CAP-7 : Application, OKR-3 : Réactivité (p95 ≤ 160 ms en local), OKR-4 : Adoption, Exigences : fiabilité du pilotage local (E01-REQ-57 à 76), Exigences : modèle d'équipement et commande locale (E01-REQ-01 à 11, 44 à 48)

### Community 53 - ".Mesures"
Cohesion: 0.31
Nodes (5): Surveillance, instant(), Mesure, Statut, Telephones

### Community 54 - "story-connaitre-la-presence-et-la-connexion-par-la-freebox-plan.md"
Cohesion: 0.18
Nodes (10): Boundaries & Constraints, Code Map, I/O & Edge-Case Matrix, Implementation Notes, Intent, Plan Change Log, Review Triage Log, Tasks & Acceptance (+2 more)

### Community 55 - "nouveau"
Cohesion: 0.44
Nodes (6): nouveau(), TestAlertes(), TestPlayer(), TestPresence(), TestRedemarrage(), banc

### Community 56 - "Adaptateur"
Cohesion: 0.23
Nodes (5): Adaptateur, attente, identiteLumiere, incertitude, preuveReprise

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

### Community 62 - "Capacite"
Cohesion: 0.15
Nodes (20): vueEquipement, depuisDeconz(), TestConversions(), versDeconz(), versLuminosite(), versNiveau(), equipement(), CapacitesDe() (+12 more)

### Community 63 - "equipements"
Cohesion: 0.20
Nodes (11): uniqueid, equipements, adresse, alias, id, murale, nom, pieceId (+3 more)

### Community 64 - "mesures"
Cohesion: 0.40
Nodes (4): mesures, cle, nom, nomFreebox

### Community 65 - "mesures"
Cohesion: 0.40
Nodes (4): mesures, cle, nom, nomFreebox

### Community 66 - "hub"
Cohesion: 0.50
Nodes (4): depends_on, image, ports, hub

### Community 67 - "Generer"
Cohesion: 0.36
Nodes (7): chargerOuCreerCle(), Charger(), Generer(), KIDDe(), poser(), TestCleAtomique(), Cle

### Community 68 - "Moniteur"
Cohesion: 0.39
Nodes (3): majeure(), Valeur, Moniteur

### Community 69 - "Fiabiliser la confirmation des commandes deCONZ"
Cohesion: 0.25
Nodes (7): Description, Fiabiliser la confirmation des commandes deCONZ, Invariants & Boundaries, Notes, References, Requirements, Verification

### Community 70 - "TestPresenceMesuresEtAlertes"
Cohesion: 0.33
Nodes (6): alerte(), attendre(), mesureVaut(), presenceVaut(), simulerFreebox(), TestPresenceMesuresEtAlertes()

### Community 71 - "ADR-0002 : Zigbee2MQTT, bascule en une fois sur la ConBee III"
Cohesion: 0.47
Nodes (4): ADR-0002 : Zigbee2MQTT, bascule en une fois sur la ConBee III, Clé ConBee III, Zigbee2MQTT, Feuille de route en quatre phases

### Community 72 - "pieces"
Cohesion: 0.40
Nodes (5): pieces, alias, id, nom, ordre

## Knowledge Gaps
- **7 isolated node(s):** `github.com/vzwingma/NestorIA/composants/hub`, `Box Tydom (Delta Dore)`, `UJ-5 : Panne d'un équipement`, `OQ-10 : Identité hors ligne`, `Rust (alternative écartée)` (+2 more)
  These have ≤1 connection - possible missing edges or undocumented components. (Counts symbols only; 333 node(s) total have ≤1 connection when file, concept and rationale nodes are included.)
- **4 thin communities (<3 nodes) omitted from report** — run `graphify query` to explore isolated nodes.

## Suggested Questions
_Questions this graph is uniquely positioned to answer:_

- **Why does `Plan de build de la story 5 : équipements Zigbee par deCONZ` connect `Conception technique de l'epic E01 : socle du hub` to `harnais_test.go`, `Inventaire de parité Domoticz (OQ-7)`, `z2m_test.go`, `Déploiement du hub sur le Raspberry Pi`, `AGENTS.md : consignes du projet NestorIA`?**
  _High betweenness centrality (0.098) - this node is a cross-community bridge._
- **What connects `github.com/vzwingma/NestorIA/composants/hub`, `Box Tydom (Delta Dore)`, `UJ-5 : Panne d'un équipement` to the rest of the system?**
  _7 weakly-connected nodes found - possible documentation gaps or missing edges._
- **Should `harnais_test.go` be split into smaller, more focused modules?**
  _Cohesion score 0.06960359901536373 - nodes in this community are weakly interconnected._
- **Why does `Conception technique de l'epic E01 : socle du hub` connect `Conception technique de l'epic E01 : socle du hub` to `harnais_test.go`, `Inventaire de parité Domoticz (OQ-7)`, `Adaptateur`, `NestorIA : cahier des besoins (PRD)`, `Epic E01 : Le hub pilote en local des équipements simulés et la Freebox`, `OKR-3 : Réactivité (p95 ≤ 160 ms en local)`, `Déploiement du hub sur le Raspberry Pi`, `environment`, `modele.Inconnu`?**
  _High betweenness centrality (0.086) - this node is a cross-community bridge._
- **Should `Serveur` be split into smaller, more focused modules?**
  _Cohesion score 0.061855670103092786 - nodes in this community are weakly interconnected._
- **Why does `services` connect `services` to `hub`, `freebox`, `deconz`, `sim`, `AGENTS.md : consignes du projet NestorIA`, `tests`?**
  _High betweenness centrality (0.051) - this node is a cross-community bridge._
- **Should `Charger` be split into smaller, more focused modules?**
  _Cohesion score 0.07926829268292683 - nodes in this community are weakly interconnected._