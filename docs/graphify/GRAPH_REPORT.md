# Graph Report - nestoria  (2026-12-22)

## Corpus Check
- 176 files · ~149,580 words
- Verdict: corpus is large enough that graph structure adds value.
- Unclassified: 48 file(s) not represented in the graph (top: .bru 37, (none) 4, .toml 4)
- WARNING: 48 of 224 files seen (21%) have no supported extractor and are missing from this graph entirely. It may look complete while representing only part of the codebase.

## Summary
- 1690 nodes · 5084 edges · 82 communities (75 shown, 7 thin omitted)
- Extraction: 85% EXTRACTED · 15% INFERRED · 0% AMBIGUOUS · INFERRED: 767 edges (avg confidence: 0.85)
- Token cost: 415,041 input · 0 output

## Graph Freshness
- Built from commit: `137a1e5b`
- Run `git rev-parse HEAD` and compare to check if the graph is stale.
- Run `graphify update .` after code changes (no API cost).

## Community Hubs (Navigation)
- harnais_test.go
- perimetre
- Serveur
- Charger
- fusionner
- Conception technique de l'epic E01 : socle du hub
- Adaptateur
- NestorIA : architecture cible
- e2e
- mesure_latence_domoticz.py
- with
- updates
- .relire
- overrides
- Journal
- Equipement
- Exigences : modèle d'équipement et commande locale (E01-REQ-01 à 11, 44 à 48)
- testing.T
- Story 3 : Connaître la présence et la connexion par la Freebox
- steps
- Capacite
- Déploiement du hub sur le Raspberry Pi
- hub.yml
- deconz/deconz_test.go
- equipements
- E05 : Accès distant sécurisé
- context.Context
- environment
- ADR-0002 : Zigbee2MQTT, bascule en une fois sur la ConBee III
- appeler
- publication
- servir
- commander
- groupes
- groupes
- time.Time
- Conception technique de l'epic E02 : Tydom natif
- lancer
- tests
- pieces
- Conception technique de l'epic E03 : scénarios, mode et présence
- emetteur
- ecouterSet
- forcer
- Adaptateur
- Generer
- parcours.sh
- github.com/vzwingma/NestorIA/composants/hub
- integration/groupes_test.go
- plan-1-5-corrections-revue.md
- story-fiabiliser-la-confirmation-des-commandes-deconz-plan.md
- La maison suit la journée, le mode et la présence
- Le hub pilote les volets et le chauffage par la box Tydom
- story-connaitre-la-presence-et-la-connexion-par-la-freebox-plan.md
- story-fiabiliser-le-pilotage-local-du-hub-plan.md
- phases
- deconz
- sim
- services
- freebox
- tests
- client
- equipements
- mesures
- mesures
- hub
- demarrer
- demarrerSurveillance
- Fiabiliser la confirmation des commandes deCONZ
- phases
- arch-epic-tydom-natif.md
- configurerFreebox
- Erreur
- Connaître la phase de la journée et le mode du domicile
- docker-compose.e2e.yml
- story-superviser-les-equipements-la-carte-zigbee-et-le-raspberry-pi-plan.md
- Piloter les volets par Tydom
- Code Map
- TestPresenceMesuresEtAlertes

## God Nodes (most connected - your core abstractions)
1. `Serveur` - 42 edges
2. `Adaptateur` - 41 edges
3. `appeler()` - 38 edges
4. `Capacite` - 35 edges
5. `Equipement` - 31 edges
6. `with` - 31 edges
7. `Adaptateur` - 29 edges
8. `attendreDispo()` - 28 edges
9. `Etat` - 27 edges
10. `Charger()` - 27 edges

## Surprising Connections (you probably didn't know these)
- `AD-8 — Statuts : une forme commune, compatible avec la story 1.4` --references--> `Statut`  [INFERRED]
  _bmad-output/initiative-nestor-ia/tickets/epic-scenarios-mode-presence/arch-epic-scenarios-mode-presence/arch-epic-scenarios-mode-presence.md → composants/hub/internal/modele/statut.go
- `Tasks & Acceptance` --references--> `Statut`  [INFERRED]
  _bmad-output/initiative-nestor-ia/tickets/epic-scenarios-mode-presence/tickets/story-connaitre-la-phase-de-la-journee-et-le-mode-du-domicile-plan.md → composants/hub/internal/modele/statut.go
- `Codebase grounding` --references--> `Statut`  [INFERRED]
  _bmad-output/initiative-nestor-ia/tickets/epic-scenarios-mode-presence/arch-epic-scenarios-mode-presence/arch-epic-scenarios-mode-presence.md → composants/hub/internal/modele/statut.go
- `Code Map` --references--> `Statut`  [INFERRED]
  _bmad-output/initiative-nestor-ia/tickets/epic-scenarios-mode-presence/tickets/story-connaitre-la-phase-de-la-journee-et-le-mode-du-domicile-plan.md → composants/hub/internal/modele/statut.go
- `Design Notes` --references--> `Valeur`  [INFERRED]
  _bmad-output/initiative-nestor-ia/tickets/epic-scenarios-mode-presence/tickets/story-connaitre-la-phase-de-la-journee-et-le-mode-du-domicile-plan.md → composants/hub/internal/etats/etats.go

## Import Cycles
- None detected.

## Hyperedges (group relationships)
- **Identité locale hors ligne du hub** — docs_architecture_adr_0005_jetons_identite_emis_par_le_hub_clé_ed25519_du_hub, docs_architecture_adr_0005_jetons_identite_emis_par_le_hub_appairage, docs_architecture_adr_0005_jetons_identite_emis_par_le_hub_jeton_d_appareil, docs_architecture_adr_0005_jetons_identite_emis_par_le_hub_registre_des_appareils, docs_architecture_adr_0005_jetons_identite_emis_par_le_hub_révocation, docs_architecture_adr_0005_jetons_identite_emis_par_le_hub_borne_basse_de_l_heure [EXTRACTED 1.00]
- **Pilotage deCONZ derrière une interface de passerelle** — bmad_output_initiative_nestor_ia_tickets_epic_socle_du_hub_arch_epic_socle_du_hub_arch_epic_socle_du_hub_ad_1, bmad_output_initiative_nestor_ia_tickets_epic_socle_du_hub_arch_epic_socle_du_hub_arch_epic_socle_du_hub_ad_3, bmad_output_initiative_nestor_ia_tickets_epic_socle_du_hub_arch_epic_socle_du_hub_arch_epic_socle_du_hub_ad_4, bmad_output_initiative_nestor_ia_tickets_epic_socle_du_hub_arch_epic_socle_du_hub_arch_epic_socle_du_hub_ad_10, api_pilote, pilotage_multi, deconz_adaptateur [EXTRACTED 1.00]
- **Transition Zigbee de deCONZ vers Zigbee2MQTT** — docs_architecture_adr_0006_deconz_transitoire_deconz, docs_architecture_adr_0006_deconz_transitoire_adaptateur_deconz, docs_architecture_adr_0002_zigbee2mqtt_bascule_unique_bascule_unique, docs_architecture_adr_0002_zigbee2mqtt_bascule_unique_zigbee2mqtt, docs_architecture_adr_0002_zigbee2mqtt_bascule_unique_retour_arrière_deconz, docs_architecture_adr_0002_zigbee2mqtt_bascule_unique_conbee_iii [EXTRACTED 1.00]
- **Transition Zigbee : deCONZ, bascule Zigbee2MQTT et repli** — bmad_output_initiative_nestor_ia_prd_nestor_ia_prd_nestor_ia_oq_9, bmad_output_initiative_nestor_ia_prd_nestor_ia_prd_nestor_ia_e04, bmad_output_initiative_nestor_ia_prd_nestor_ia_prd_nestor_ia_deconz, bmad_output_initiative_nestor_ia_prd_nestor_ia_prd_nestor_ia_zigbee2mqtt, bmad_output_initiative_nestor_ia_tickets_epic_socle_du_hub_tickets_story_piloter_les_vrais_equipements_zigbee_par_deconz [EXTRACTED 1.00]
- **Garde-fous de l'IA** — bmad_output_initiative_nestor_ia_prd_nestor_ia_prd_nestor_ia_inv_4, bmad_output_initiative_nestor_ia_prd_nestor_ia_prd_nestor_ia_inv_5, bmad_output_initiative_nestor_ia_prd_nestor_ia_prd_nestor_ia_inv_11, bmad_output_initiative_nestor_ia_prd_nestor_ia_prd_nestor_ia_e09, bmad_output_initiative_nestor_ia_prd_nestor_ia_prd_nestor_ia_e10 [INFERRED 0.85]

## Communities (82 total, 7 thin omitted)

### Community 0 - "harnais_test.go"
Cohesion: 0.07
Nodes (17): cleRecu, demandeValeur, premiereErreur(), ignoree(), TestValiderAdresse(), estDeconz(), TestIsolation(), ValiderAdresse() (+9 more)

### Community 1 - "perimetre"
Cohesion: 0.33
Nodes (6): perimetre, publier, if, name, outputs, runs-on

### Community 2 - "Serveur"
Cohesion: 0.06
Nodes (39): demandeCommande, Pilote, Route, Serveur, Surveillance, vueGroupe, vueMesure, vuePiece (+31 more)

### Community 3 - "Charger"
Cohesion: 0.11
Nodes (30): enregistrerProtocoles(), main(), TestMain(), Charger(), EnregistrerProtocole(), ligne(), lire(), lireAdresse() (+22 more)

### Community 4 - "fusionner"
Cohesion: 0.06
Nodes (36): BRANCHE, GH_TOKEN, PR, SHA, concurrency, if, name, permissions (+28 more)

### Community 5 - "Conception technique de l'epic E01 : socle du hub"
Cohesion: 0.11
Nodes (32): Travaux reportés (deferred-work), Inventaire de parité Domoticz (OQ-7), Script dzVents global_data.lua, Script dzVents Zigbee_health, Script dzVents Zigbee_map, deCONZ, Groupe natif, Mesure de pièce (+24 more)

### Community 6 - "Adaptateur"
Cohesion: 0.06
Nodes (35): attendreArret(), env(), fausseFreebox(), fauxDeconz(), main(), simulateurZ2M(), MemeValeur(), arrondi() (+27 more)

### Community 7 - "NestorIA : architecture cible"
Cohesion: 0.09
Nodes (36): Initiative : NestorIA remplace Domoticz sans regret, Mémoire de l'initiative NestorIA (.memlog), NestorIA : cahier des besoins (PRD), OQ-10 : Identité hors ligne, ADR-0001 : Go pour le hub et les services cloud, Go, Rust (alternative écartée), TypeScript (React Native / Expo) (+28 more)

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

### Community 12 - ".relire"
Cohesion: 0.12
Nodes (14): adresseDe(), heureDeconz(), rattachee(), satisfait(), TestRattachement(), numero(), surveiller(), cleRessource (+6 more)

### Community 13 - "overrides"
Cohesion: 0.07
Nodes (21): @playwright/test, @usebruno/cli, description, devDependencies, @playwright/test@1.66.1, @usebruno/cli@4.4.0, name, overrides (+13 more)

### Community 14 - "Journal"
Cohesion: 0.20
Nodes (16): finitSansSaut(), Ouvrir(), TestFichierEtRelecture(), tronquer(), actions(), ouvrir(), TestEntreeEnEchecEcriteALaFermeture(), TestEntreeEnEchecReecrite() (+8 more)

### Community 15 - "Equipement"
Cohesion: 0.06
Nodes (47): Boundaries & Constraints, I/O & Edge-Case Matrix, Implementation Notes, Intent, Plan Change Log, Review Triage Log, Tasks & Acceptance, Verification (+39 more)

### Community 17 - "testing.T"
Cohesion: 0.11
Nodes (37): executer(), adresseLibre(), configuration(), ecrireConfiguration(), phasesTest(), TestArretPendantUneCommande(), TestDelaiAccuseInvalide(), TestDemarrageDeconzSansMQTT() (+29 more)

### Community 18 - "Story 3 : Connaître la présence et la connexion par la Freebox"
Cohesion: 0.24
Nodes (8): Alerte, Freebox OS, OQ-11 : Présence fiable, Présence (Présents / Absents), UJ-2 : Départ et retour, UJ-5 : Panne d'un équipement, Exigences : Freebox et présence (E01-REQ-16 à 24, 49, 50, 54), Story 3 : Connaître la présence et la connexion par la Freebox

### Community 19 - "steps"
Cohesion: 0.21
Nodes (17): steps, FORCER, HUB, NESTOR_IA_BIN_TESTS, PILE, SONAR_TOKEN, steps, steps (+9 more)

### Community 20 - "Capacite"
Cohesion: 0.22
Nodes (9): vueEquipement, versDeconz(), versLuminosite(), piloteLent, piloteTemoin, Capacite, definition, Etat (+1 more)

### Community 21 - "Déploiement du hub sur le Raspberry Pi"
Cohesion: 0.07
Nodes (34): AGENTS.md : consignes du projet NestorIA, Méthode BMAD, CLAUDE.md : règles Graphify, Graphify, NESTOR_IA_CHIFFREMENT_CLE, NESTOR_IA_DECONZ_URL, NESTOR_IA_FREEBOX_URL, NESTOR_IA_HUB_ID (+26 more)

### Community 22 - "hub.yml"
Cohesion: 0.14
Nodes (13): concurrency, cancel-in-progress, group, env, CHEMINS_PUBLICATION, IMAGE_HUB, jobs, qualite (+5 more)

### Community 23 - "deconz/deconz_test.go"
Cohesion: 0.13
Nodes (47): Nouveau(), attendre(), commanderEnFond(), connecter(), demarrer(), demarrerSur(), evenementLumiere(), non() (+39 more)

### Community 24 - "equipements"
Cohesion: 0.17
Nodes (11): nom, uniqueid, equipements, adresse, alias, id, murale, nom (+3 more)

### Community 25 - "E05 : Accès distant sécurisé"
Cohesion: 0.08
Nodes (35): Box Tydom (Delta Dore), CAP-1 : Modèle d'équipement et groupes, CAP-10 : Messagerie Signal, CAP-11 : Exploitation, CAP-2 : Intégrations locales, CAP-3 : Présence et mode, CAP-4 : Scénarios et règles, CAP-5 : Supervision (+27 more)

### Community 26 - "context.Context"
Cohesion: 0.23
Nodes (6): code(), TestAutorisationEtReleve(), Source, source, Acces, Client

### Community 27 - "environment"
Cohesion: 0.16
Nodes (16): CI, NESTOR_IA_BIN, NESTOR_IA_BROKER, NESTOR_IA_CHIFFREMENT_CLE, NESTOR_IA_CONFIG, NESTOR_IA_DECONZ_URL, NESTOR_IA_DONNEES, NESTOR_IA_FREEBOX_PERIODE (+8 more)

### Community 28 - "ADR-0002 : Zigbee2MQTT, bascule en une fois sur la ConBee III"
Cohesion: 0.12
Nodes (20): Hub NestorIA (README), Adaptateur Zigbee2MQTT, Faux deCONZ, Simulateur Zigbee2MQTT, ADR-0002 : Zigbee2MQTT, bascule en une fois sur la ConBee III, Clé ConBee III, Broker Mosquitto, Zigbee2MQTT (+12 more)

### Community 29 - "appeler"
Cohesion: 0.20
Nodes (22): attendreMesureMQTT(), mesuresParPiece(), signer(), TestAllumerLumiere(), TestCapteurOuverture(), TestEquipementInjoignable(), TestJournalDesCommandes(), TestLireConfiguration() (+14 more)

### Community 30 - "publication"
Cohesion: 0.22
Nodes (9): publication, permissions, contents, id-token, if, name, needs, permissions (+1 more)

### Community 31 - "servir"
Cohesion: 0.28
Nodes (6): Vérification de conception, Vérification de conception, demarrerPasserelles(), servir(), servirJusquALArret(), options

### Community 33 - "commander"
Cohesion: 0.26
Nodes (20): Code Map, commander(), etatDe(), TestCommandeRemplacee(), TestNiveauMemorise(), attendrePutDeconz(), controlerDeconz(), journalDeconz() (+12 more)

### Community 34 - "groupes"
Cohesion: 0.25
Nodes (7): groupes, alias, famille, id, membres, nom, pieceId

### Community 35 - "groupes"
Cohesion: 0.25
Nodes (7): groupes, alias, famille, id, membres, nom, pieceId

### Community 36 - "time.Time"
Cohesion: 0.07
Nodes (50): Codebase grounding, lirePosition(), lireHeure(), lirePhase(), lireSoiree(), TestPhasesDuDepot(), deRepos(), JoursFeries() (+42 more)

### Community 37 - "Conception technique de l'epic E02 : Tydom natif"
Cohesion: 0.08
Nodes (26): AD-10 — Supervision commune, dans les deux ordres de build, AD-11 — Box traitée comme non sûre, AD-1 — Adaptateur natif, essayé d'abord sur la vraie box, AD-2 — Chiffrement ancien enfermé dans un relais, AD-3 — Box en lecture et position seulement, AD-4 — Accès saisi une fois, chiffré, AD-5 — Réponse dès que la box accepte, AD-6 — Fin du mouvement (+18 more)

### Community 38 - "lancer"
Cohesion: 0.54
Nodes (6): drapeaux(), emettreJeton(), lancer(), autoriserFreebox(), listerAppareils(), preparerFreebox()

### Community 39 - "tests"
Cohesion: 0.33
Nodes (6): run, tests, working-directory, defaults, name, runs-on

### Community 40 - "pieces"
Cohesion: 0.33
Nodes (5): pieces, alias, id, nom, ordre

### Community 41 - "Conception technique de l'epic E03 : scénarios, mode et présence"
Cohesion: 0.09
Nodes (23): AD-1 — La phase se calcule, AD-2 — Un cycle avance, il ne recule pas, AD-3 — Jours fériés calculés, sans internet, AD-4 — Coucher du soleil calculé dans le hub, AD-5 — Pas de phase sans horloge sûre, AD-6 — Le mode et l'Été sont deux valeurs indépendantes, changées par un administrateur, AD-7 — Un paquet `phases`, sans lien vers le pilotage, AD-8 — Statuts : une forme commune, compatible avec la story 1.4 (+15 more)

### Community 42 - "emetteur"
Cohesion: 0.24
Nodes (10): TestJetonHorlogeEnRetard(), emetteur(), revOK(), signer(), TestEmettreRefuse(), TestEmettreVerifier(), TestJetonsRefuses(), TestRevendicationsObligatoires() (+2 more)

### Community 43 - "ecouterSet"
Cohesion: 0.17
Nodes (14): Review Triage Log, TestAide(), TestCapaciteAbsente(), commanderDeconzEnFond(), appelerBrut(), ecouterSet(), verifierContrat(), choisir() (+6 more)

### Community 44 - "forcer"
Cohesion: 0.20
Nodes (10): default, description, type, forcer, on, pull_request, push, workflow_dispatch (+2 more)

### Community 45 - "Adaptateur"
Cohesion: 0.19
Nodes (7): copie(), TestRestaurer(), Adaptateur, attente, identiteLumiere, incertitude, preuveReprise

### Community 46 - "Generer"
Cohesion: 0.15
Nodes (13): TestCommandesFreebox(), Nouveau(), TestCertificats(), ValiderURL(), Nouvelle(), demarrerSurveillance(), TestCleFichier(), EcrireAtomique() (+5 more)

### Community 49 - "integration/groupes_test.go"
Cohesion: 0.34
Nodes (13): attendreGroupeDisponible(), commanderGroupe(), couper(), resultats(), TestCommandeDeGroupe(), TestEtatDeGroupe(), TestLumiereCoupeeAuMur(), TestMembreEnEchec() (+5 more)

### Community 50 - "plan-1-5-corrections-revue.md"
Cohesion: 0.18
Nodes (10): Boundaries & Constraints, Code Map, Design Notes, I/O & Edge-Case Matrix, Implementation Notes, Intent, Plan Change Log, Review Triage Log (+2 more)

### Community 51 - "story-fiabiliser-la-confirmation-des-commandes-deconz-plan.md"
Cohesion: 0.22
Nodes (8): Boundaries & Constraints, Design Notes, I/O & Edge-Case Matrix, Implementation Notes, Intent, Plan Change Log, Review Triage Log, Tasks & Acceptance

### Community 52 - "La maison suit la journée, le mode et la présence"
Cohesion: 0.18
Nodes (11): Boundaries, Description, Done when, Invariants, La maison suit la journée, le mode et la présence, Notes, OKRs, Outcome (+3 more)

### Community 53 - "Le hub pilote les volets et le chauffage par la box Tydom"
Cohesion: 0.18
Nodes (11): Boundaries, Description, Done when, Invariants, Le hub pilote les volets et le chauffage par la box Tydom, Notes, OKRs, Outcome (+3 more)

### Community 54 - "story-connaitre-la-presence-et-la-connexion-par-la-freebox-plan.md"
Cohesion: 0.18
Nodes (10): Boundaries & Constraints, Code Map, I/O & Edge-Case Matrix, Implementation Notes, Intent, Plan Change Log, Review Triage Log, Tasks & Acceptance (+2 more)

### Community 55 - "story-fiabiliser-le-pilotage-local-du-hub-plan.md"
Cohesion: 0.22
Nodes (8): Boundaries & Constraints, I/O & Edge-Case Matrix, Implementation Notes, Intent, Plan Change Log, Tasks & Acceptance, Verification, Vérification de conception

### Community 56 - "phases"
Cohesion: 0.18
Nodes (10): ete, hiver, fuseau, phases, cle, coucher, ete, ouvre (+2 more)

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

### Community 62 - "client"
Cohesion: 0.47
Nodes (3): succesDeconz(), TestCleMasquee(), client

### Community 63 - "equipements"
Cohesion: 0.10
Nodes (20): uniqueid, equipements, adresse, alias, id, murale, nom, pieceId (+12 more)

### Community 64 - "mesures"
Cohesion: 0.40
Nodes (4): mesures, cle, nom, nomFreebox

### Community 65 - "mesures"
Cohesion: 0.40
Nodes (4): mesures, cle, nom, nomFreebox

### Community 66 - "hub"
Cohesion: 0.50
Nodes (4): depends_on, image, ports, hub

### Community 67 - "demarrer"
Cohesion: 0.39
Nodes (6): chargerOuCreerCle(), Charger(), Generer(), KIDDe(), TestCleAtomique(), Cle

### Community 68 - "demarrerSurveillance"
Cohesion: 0.06
Nodes (50): Alerte, Cible, Registre, Boundaries & Constraints, Code Map, Design Notes, Implementation Notes, Intent (+42 more)

### Community 69 - "Fiabiliser la confirmation des commandes deCONZ"
Cohesion: 0.25
Nodes (7): Description, Fiabiliser la confirmation des commandes deCONZ, Invariants & Boundaries, Notes, References, Requirements, Verification

### Community 70 - "phases"
Cohesion: 0.18
Nodes (10): ete, hiver, fuseau, phases, cle, coucher, ete, ouvre (+2 more)

### Community 71 - "arch-epic-tydom-natif.md"
Cohesion: 0.22
Nodes (5): ADR-0007 : connexion native à la box Tydom, chiffrement ancien isolé dans un relais, Alternatives, Conséquences, Contexte, Décision

### Community 72 - "configurerFreebox"
Cohesion: 0.33
Nodes (7): env(), configurerFreebox(), lirePeriodeFreebox(), lireTelephones(), TestPeriodeFreebox(), TestVariablesIllisibles(), reglagesFreebox

### Community 74 - "Connaître la phase de la journée et le mode du domicile"
Cohesion: 0.25
Nodes (7): Connaître la phase de la journée et le mode du domicile, Description, Invariants & Boundaries, Notes, References, Requirements, Verification

### Community 75 - "docker-compose.e2e.yml"
Cohesion: 0.29
Nodes (6): configs, mosquitto, content, internal, networks, nestor-ia

### Community 76 - "story-superviser-les-equipements-la-carte-zigbee-et-le-raspberry-pi-plan.md"
Cohesion: 0.29
Nodes (6): Boundaries & Constraints, Code Map, Intent, Tasks & Acceptance, Verification, Étapes humaines

### Community 77 - "Piloter les volets par Tydom"
Cohesion: 0.29
Nodes (7): Description, Invariants & Boundaries, Notes, Piloter les volets par Tydom, References, Requirements, Verification

### Community 78 - "Code Map"
Cohesion: 0.33
Nodes (6): Verification, Code Map, operationsOpenAPI(), TestBrunoParRoute(), TestRoutesEtOpenAPI(), TestContratUnique()

### Community 79 - "TestPresenceMesuresEtAlertes"
Cohesion: 0.33
Nodes (6): alerte(), attendre(), mesureVaut(), presenceVaut(), simulerFreebox(), TestPresenceMesuresEtAlertes()

## Knowledge Gaps
- **7 isolated node(s):** `github.com/vzwingma/NestorIA/composants/hub`, `UJ-5 : Panne d'un équipement`, `Box Tydom (Delta Dore)`, `OQ-10 : Identité hors ligne`, `Rust (alternative écartée)` (+2 more)
  These have ≤1 connection - possible missing edges or undocumented components. (Counts symbols only; 451 node(s) total have ≤1 connection when file, concept and rationale nodes are included.)
- **7 thin communities (<3 nodes) omitted from report** — run `graphify query` to explore isolated nodes.

## Suggested Questions
_Questions this graph is uniquely positioned to answer:_

- **Why does `Plan de build de la story 5 : équipements Zigbee par deCONZ` connect `Conception technique de l'epic E01 : socle du hub` to `harnais_test.go`, `Equipement`, `Déploiement du hub sur le Raspberry Pi`, `ADR-0002 : Zigbee2MQTT, bascule en une fois sur la ConBee III`, `docker-compose.e2e.yml`?**
  _High betweenness centrality (0.116) - this node is a cross-community bridge._
- **What connects `github.com/vzwingma/NestorIA/composants/hub`, `UJ-5 : Panne d'un équipement`, `Box Tydom (Delta Dore)` to the rest of the system?**
  _7 weakly-connected nodes found - possible documentation gaps or missing edges._
- **Should `harnais_test.go` be split into smaller, more focused modules?**
  _Cohesion score 0.07072414764722457 - nodes in this community are weakly interconnected._
- **Why does `Conception technique de l'epic E01 : socle du hub` connect `Conception technique de l'epic E01 : socle du hub` to `harnais_test.go`, `Adaptateur`, `NestorIA : architecture cible`, `Equipement`, `Exigences : modèle d'équipement et commande locale (E01-REQ-01 à 11, 44 à 48)`, `Déploiement du hub sur le Raspberry Pi`, `arch-epic-tydom-natif.md`?**
  _High betweenness centrality (0.099) - this node is a cross-community bridge._
- **Should `Serveur` be split into smaller, more focused modules?**
  _Cohesion score 0.06383838383838383 - nodes in this community are weakly interconnected._
- **Why does `services` connect `services` to `deconz`, `sim`, `freebox`, `tests`, `hub`, `docker-compose.e2e.yml`?**
  _High betweenness centrality (0.063) - this node is a cross-community bridge._
- **Should `Charger` be split into smaller, more focused modules?**
  _Cohesion score 0.10685483870967742 - nodes in this community are weakly interconnected._