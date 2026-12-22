# Graph Report - nestoria  (2026-12-22)

## Corpus Check
- 187 files · ~155,900 words
- Verdict: corpus is large enough that graph structure adds value.
- Unclassified: 50 file(s) not represented in the graph (top: .bru 39, (none) 4, .toml 4)
- WARNING: 50 of 237 files seen (21%) have no supported extractor and are missing from this graph entirely. It may look complete while representing only part of the codebase.

## Summary
- 1806 nodes · 5568 edges · 91 communities (83 shown, 8 thin omitted)
- Extraction: 84% EXTRACTED · 16% INFERRED · 0% AMBIGUOUS · INFERRED: 885 edges (avg confidence: 0.84)
- Token cost: 415,041 input · 0 output

## Graph Freshness
- Built from commit: `7af443c1`
- Run `git rev-parse HEAD` and compare to check if the graph is stale.
- Run `graphify update .` after code changes (no API cost).

## Community Hubs (Navigation)
- harnais_test.go
- perimetre
- Serveur
- Charger
- fusionner
- Hub NestorIA (README)
- Adaptateur
- Conception technique de l'epic E02 : Tydom natif
- e2e
- mesure_latence_domoticz.py
- with
- updates
- .relire
- overrides
- demarrer
- Capacite
- NestorIA : cahier des besoins (PRD)
- equipements
- Story 3 : Connaître la présence et la connexion par la Freebox
- steps
- attente
- Déploiement du hub sur le Raspberry Pi
- hub.yml
- deconz/deconz_test.go
- equipements
- E05 : Accès distant sécurisé
- context.Context
- environment
- docker-compose.e2e.yml
- .json
- publication
- demarrerSurveillance
- story-connaitre-la-phase-de-la-journee-et-le-mode-du-domicile-plan.md
- groupes
- groupes
- time.Time
- Conception technique de l'epic E02 : Tydom natif
- servir
- tests
- pieces
- testing.T
- Conception technique de l'epic E03 : scénarios, mode et présence
- nouveau
- forcer
- Adaptateur
- emetteur
- parcours.sh
- github.com/vzwingma/NestorIA/composants/hub
- nouvelleMaison
- plan-1-5-corrections-revue.md
- story-fiabiliser-la-confirmation-des-commandes-deconz-plan.md
- La maison suit la journée, le mode et la présence
- story-superviser-les-equipements-la-carte-zigbee-et-le-raspberry-pi-plan.md
- story-connaitre-la-presence-et-la-connexion-par-la-freebox-plan.md
- Statut
- appeler
- deconz
- sim
- services
- freebox
- tests
- context.Context
- log/slog.Logger
- mesures
- mesures
- hub
- integration/groupes_test.go
- Moniteur
- Fiabiliser la confirmation des commandes deCONZ
- Moteur
- modele.Inconnu
- soleil.go
- Erreur
- nouveauBanc
- modele.Instantane
- story-superviser-les-equipements-la-carte-zigbee-et-le-raspberry-pi-plan.md
- Piloter les volets par Tydom
- calendrier
- Client
- La maison suit la journée, le mode et la présence
- Le hub pilote les volets et le chauffage par la box Tydom
- Calendrier
- phases
- phases
- arch-epic-tydom-natif.md
- Connaître la phase de la journée et le mode du domicile
- Piloter les volets par Tydom
- Exigences : modèle d'équipement et commande locale (E01-REQ-01 à 11, 44 à 48)

## God Nodes (most connected - your core abstractions)
1. `Serveur` - 45 edges
2. `Adaptateur` - 44 edges
3. `appeler()` - 40 edges
4. `Capacite` - 35 edges
5. `Equipement` - 33 edges
6. `Charger()` - 32 edges
7. `with` - 31 edges
8. `Adaptateur` - 29 edges
9. `attendreDispo()` - 28 edges
10. `Etat` - 27 edges

## Surprising Connections (you probably didn't know these)
- `Codebase grounding` --references--> `Statut`  [INFERRED]
  _bmad-output/initiative-nestor-ia/tickets/epic-scenarios-mode-presence/arch-epic-scenarios-mode-presence/arch-epic-scenarios-mode-presence.md → composants/hub/internal/modele/statut.go
- `AD-8 — Statuts : une forme commune, compatible avec la story 1.4` --references--> `Statut`  [INFERRED]
  _bmad-output/initiative-nestor-ia/tickets/epic-scenarios-mode-presence/arch-epic-scenarios-mode-presence/arch-epic-scenarios-mode-presence.md → composants/hub/internal/modele/statut.go
- `Design Notes` --references--> `Valeur`  [INFERRED]
  _bmad-output/initiative-nestor-ia/tickets/epic-scenarios-mode-presence/tickets/story-connaitre-la-phase-de-la-journee-et-le-mode-du-domicile-plan.md → composants/hub/internal/etats/etats.go
- `Code Map` --references--> `lireDemande()`  [INFERRED]
  _bmad-output/initiative-nestor-ia/tickets/epic-scenarios-mode-presence/tickets/story-connaitre-la-phase-de-la-journee-et-le-mode-du-domicile-plan.md → composants/hub/internal/api/api.go
- `Code Map` --references--> `Contenu`  [INFERRED]
  _bmad-output/initiative-nestor-ia/tickets/epic-scenarios-mode-presence/tickets/story-connaitre-la-phase-de-la-journee-et-le-mode-du-domicile-plan.md → composants/hub/internal/etats/etats.go

## Import Cycles
- None detected.

## Hyperedges (group relationships)
- **Identité locale hors ligne du hub** — docs_architecture_adr_0005_jetons_identite_emis_par_le_hub_clé_ed25519_du_hub, docs_architecture_adr_0005_jetons_identite_emis_par_le_hub_appairage, docs_architecture_adr_0005_jetons_identite_emis_par_le_hub_jeton_d_appareil, docs_architecture_adr_0005_jetons_identite_emis_par_le_hub_registre_des_appareils, docs_architecture_adr_0005_jetons_identite_emis_par_le_hub_révocation, docs_architecture_adr_0005_jetons_identite_emis_par_le_hub_borne_basse_de_l_heure [EXTRACTED 1.00]
- **Pilotage deCONZ derrière une interface de passerelle** — bmad_output_initiative_nestor_ia_tickets_epic_socle_du_hub_arch_epic_socle_du_hub_arch_epic_socle_du_hub_ad_1, bmad_output_initiative_nestor_ia_tickets_epic_socle_du_hub_arch_epic_socle_du_hub_arch_epic_socle_du_hub_ad_3, bmad_output_initiative_nestor_ia_tickets_epic_socle_du_hub_arch_epic_socle_du_hub_arch_epic_socle_du_hub_ad_4, bmad_output_initiative_nestor_ia_tickets_epic_socle_du_hub_arch_epic_socle_du_hub_arch_epic_socle_du_hub_ad_10, api_pilote, pilotage_multi, deconz_adaptateur [EXTRACTED 1.00]
- **Transition Zigbee de deCONZ vers Zigbee2MQTT** — docs_architecture_adr_0006_deconz_transitoire_deconz, docs_architecture_adr_0006_deconz_transitoire_adaptateur_deconz, docs_architecture_adr_0002_zigbee2mqtt_bascule_unique_bascule_unique, docs_architecture_adr_0002_zigbee2mqtt_bascule_unique_zigbee2mqtt, docs_architecture_adr_0002_zigbee2mqtt_bascule_unique_retour_arrière_deconz, docs_architecture_adr_0002_zigbee2mqtt_bascule_unique_conbee_iii [EXTRACTED 1.00]
- **Transition Zigbee : deCONZ, bascule Zigbee2MQTT et repli** — bmad_output_initiative_nestor_ia_prd_nestor_ia_prd_nestor_ia_oq_9, bmad_output_initiative_nestor_ia_prd_nestor_ia_prd_nestor_ia_e04, bmad_output_initiative_nestor_ia_prd_nestor_ia_prd_nestor_ia_deconz, bmad_output_initiative_nestor_ia_prd_nestor_ia_prd_nestor_ia_zigbee2mqtt, bmad_output_initiative_nestor_ia_tickets_epic_socle_du_hub_tickets_story_piloter_les_vrais_equipements_zigbee_par_deconz [EXTRACTED 1.00]
- **Garde-fous de l'IA** — bmad_output_initiative_nestor_ia_prd_nestor_ia_prd_nestor_ia_inv_4, bmad_output_initiative_nestor_ia_prd_nestor_ia_prd_nestor_ia_inv_5, bmad_output_initiative_nestor_ia_prd_nestor_ia_prd_nestor_ia_inv_11, bmad_output_initiative_nestor_ia_prd_nestor_ia_prd_nestor_ia_e09, bmad_output_initiative_nestor_ia_prd_nestor_ia_prd_nestor_ia_e10 [INFERRED 0.85]

## Communities (91 total, 8 thin omitted)

### Community 0 - "harnais_test.go"
Cohesion: 0.07
Nodes (14): cleRecu, demandeValeur, premiereErreur(), TestValiderAdresse(), estDeconz(), TestIsolation(), ValiderAdresse(), fichierEquipements (+6 more)

### Community 1 - "perimetre"
Cohesion: 0.33
Nodes (6): perimetre, publier, if, name, outputs, runs-on

### Community 2 - "Serveur"
Cohesion: 0.09
Nodes (33): demandeCommande, Route, Serveur, vueGroupe, vueMesure, vuePiece, vueResultat, Code Map (+25 more)

### Community 3 - "Charger"
Cohesion: 0.07
Nodes (48): Implementation Notes, enregistrerProtocoles(), main(), TestMain(), Charger(), EnregistrerProtocole(), ligne(), lire() (+40 more)

### Community 4 - "fusionner"
Cohesion: 0.06
Nodes (36): BRANCHE, GH_TOKEN, PR, SHA, concurrency, if, name, permissions (+28 more)

### Community 5 - "Hub NestorIA (README)"
Cohesion: 0.12
Nodes (20): Hub NestorIA (README), Adaptateur Zigbee2MQTT, Faux deCONZ, Simulateur Zigbee2MQTT, ADR-0002 : Zigbee2MQTT, bascule en une fois sur la ConBee III, Clé ConBee III, Broker Mosquitto, Zigbee2MQTT (+12 more)

### Community 6 - "Adaptateur"
Cohesion: 0.24
Nodes (13): finitSansSaut(), Ouvrir(), TestFichierEtRelecture(), tronquer(), actions(), ouvrir(), TestEntreeEnEchecEcriteALaFermeture(), TestEntreeEnEchecReecrite() (+5 more)

### Community 7 - "Conception technique de l'epic E02 : Tydom natif"
Cohesion: 0.08
Nodes (26): AD-10 — Supervision commune, dans les deux ordres de build, AD-11 — Box traitée comme non sûre, AD-1 — Adaptateur natif, essayé d'abord sur la vraie box, AD-2 — Chiffrement ancien enfermé dans un relais, AD-3 — Box en lecture et position seulement, AD-4 — Accès saisi une fois, chiffré, AD-5 — Réponse dès que la box accepte, AD-6 — Fin du mouvement (+18 more)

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
Cohesion: 0.11
Nodes (18): adresseDe(), heureDeconz(), joignable(), rattachee(), satisfait(), TestRattachement(), Nouveau(), numero() (+10 more)

### Community 13 - "overrides"
Cohesion: 0.07
Nodes (21): @playwright/test, @usebruno/cli, description, devDependencies, @playwright/test@1.66.1, @usebruno/cli@4.4.0, name, overrides (+13 more)

### Community 14 - "demarrer"
Cohesion: 0.27
Nodes (10): Vérification de conception, Vérification de conception, demarrerPasserelles(), demarrer(), envOu(), portLibre(), demarrerSupervision(), Nouveau() (+2 more)

### Community 15 - "Capacite"
Cohesion: 0.13
Nodes (27): vueEquipement, depuisDeconz(), TestConversions(), versDeconz(), versLuminosite(), versNiveau(), equipement(), CapacitesDe() (+19 more)

### Community 16 - "NestorIA : cahier des besoins (PRD)"
Cohesion: 0.09
Nodes (36): Initiative : NestorIA remplace Domoticz sans regret, Mémoire de l'initiative NestorIA (.memlog), NestorIA : cahier des besoins (PRD), OQ-10 : Identité hors ligne, ADR-0001 : Go pour le hub et les services cloud, Go, Rust (alternative écartée), TypeScript (React Native / Expo) (+28 more)

### Community 17 - "equipements"
Cohesion: 0.10
Nodes (20): uniqueid, equipements, adresse, alias, id, murale, nom, pieceId (+12 more)

### Community 18 - "Story 3 : Connaître la présence et la connexion par la Freebox"
Cohesion: 0.24
Nodes (8): Alerte, Freebox OS, OQ-11 : Présence fiable, Présence (Présents / Absents), UJ-2 : Départ et retour, UJ-5 : Panne d'un équipement, Exigences : Freebox et présence (E01-REQ-16 à 24, 49, 50, 54), Story 3 : Connaître la présence et la connexion par la Freebox

### Community 19 - "steps"
Cohesion: 0.21
Nodes (17): steps, FORCER, HUB, NESTOR_IA_BIN_TESTS, PILE, SONAR_TOKEN, steps, steps (+9 more)

### Community 20 - "attente"
Cohesion: 0.40
Nodes (4): attente, identiteLumiere, incertitude, preuveReprise

### Community 21 - "Déploiement du hub sur le Raspberry Pi"
Cohesion: 0.07
Nodes (34): AGENTS.md : consignes du projet NestorIA, Méthode BMAD, CLAUDE.md : règles Graphify, Graphify, NESTOR_IA_CHIFFREMENT_CLE, NESTOR_IA_DECONZ_URL, NESTOR_IA_FREEBOX_URL, NESTOR_IA_HUB_ID (+26 more)

### Community 22 - "hub.yml"
Cohesion: 0.14
Nodes (13): concurrency, cancel-in-progress, group, env, CHEMINS_PUBLICATION, IMAGE_HUB, jobs, qualite (+5 more)

### Community 23 - "deconz/deconz_test.go"
Cohesion: 0.11
Nodes (51): attendre(), commanderEnFond(), connecter(), demarrer(), demarrerSur(), evenementLumiere(), non(), oui() (+43 more)

### Community 24 - "equipements"
Cohesion: 0.17
Nodes (11): nom, uniqueid, equipements, adresse, alias, id, murale, nom (+3 more)

### Community 25 - "E05 : Accès distant sécurisé"
Cohesion: 0.08
Nodes (35): Box Tydom (Delta Dore), CAP-1 : Modèle d'équipement et groupes, CAP-10 : Messagerie Signal, CAP-11 : Exploitation, CAP-2 : Intégrations locales, CAP-3 : Présence et mode, CAP-4 : Scénarios et règles, CAP-5 : Supervision (+27 more)

### Community 26 - "context.Context"
Cohesion: 0.12
Nodes (12): Pilote, Nouveau(), attendreAbonnement(), Options, Reglages, SeuilsRaspberryPi, SeuilsZigbee, Options (+4 more)

### Community 27 - "environment"
Cohesion: 0.16
Nodes (16): CI, NESTOR_IA_BIN, NESTOR_IA_BROKER, NESTOR_IA_CHIFFREMENT_CLE, NESTOR_IA_CONFIG, NESTOR_IA_DECONZ_URL, NESTOR_IA_DONNEES, NESTOR_IA_FREEBOX_PERIODE (+8 more)

### Community 28 - "docker-compose.e2e.yml"
Cohesion: 0.29
Nodes (6): configs, mosquitto, content, internal, networks, nestor-ia

### Community 29 - ".json"
Cohesion: 0.18
Nodes (35): Code Map, commander(), etatDe(), mesuresParPiece(), TestAllumerLumiere(), TestCapaciteAbsente(), TestCapteurOuverture(), TestCommandeRemplacee() (+27 more)

### Community 30 - "publication"
Cohesion: 0.22
Nodes (9): publication, permissions, contents, id-token, if, name, needs, permissions (+1 more)

### Community 31 - "demarrerSurveillance"
Cohesion: 0.24
Nodes (7): arrondi(), borne(), Demarrer(), etatInitial(), appareil, Equipement, Simulateur

### Community 33 - "story-connaitre-la-phase-de-la-journee-et-le-mode-du-domicile-plan.md"
Cohesion: 0.13
Nodes (16): Boundaries & Constraints, I/O & Edge-Case Matrix, Implementation Notes, Intent, Plan Change Log, Review Triage Log, Tasks & Acceptance, Verification (+8 more)

### Community 34 - "groupes"
Cohesion: 0.25
Nodes (7): groupes, alias, famille, id, membres, nom, pieceId

### Community 35 - "groupes"
Cohesion: 0.25
Nodes (7): groupes, alias, famille, id, membres, nom, pieceId

### Community 36 - "time.Time"
Cohesion: 0.20
Nodes (8): ignoree(), maillage(), ressource, Lien, Maillage, Noeud, Sante, faussePasserelle

### Community 37 - "Conception technique de l'epic E02 : Tydom natif"
Cohesion: 0.11
Nodes (32): Travaux reportés (deferred-work), Inventaire de parité Domoticz (OQ-7), Script dzVents global_data.lua, Script dzVents Zigbee_health, Script dzVents Zigbee_map, deCONZ, Groupe natif, Mesure de pièce (+24 more)

### Community 38 - "servir"
Cohesion: 0.06
Nodes (44): Boundaries & Constraints, Design Notes, I/O & Edge-Case Matrix, Implementation Notes, Intent, Plan Change Log, Review Triage Log, Tasks & Acceptance (+36 more)

### Community 39 - "tests"
Cohesion: 0.33
Nodes (6): run, tests, working-directory, defaults, name, runs-on

### Community 40 - "pieces"
Cohesion: 0.33
Nodes (5): pieces, alias, id, nom, ordre

### Community 41 - "testing.T"
Cohesion: 0.10
Nodes (39): Review Triage Log, executer(), adresseLibre(), configuration(), ecrireConfiguration(), phasesTest(), TestAide(), TestArretPendantUneCommande() (+31 more)

### Community 42 - "Conception technique de l'epic E03 : scénarios, mode et présence"
Cohesion: 0.08
Nodes (24): AD-1 — La phase se calcule, AD-2 — Un cycle avance, il ne recule pas, AD-3 — Jours fériés calculés, sans internet, AD-4 — Coucher du soleil calculé dans le hub, AD-5 — Pas de phase sans horloge sûre, AD-6 — Le mode et l'Été sont deux valeurs indépendantes, changées par un administrateur, AD-7 — Un paquet `phases`, sans lien vers le pilotage, AD-8 — Statuts : une forme commune, compatible avec la story 1.4 (+16 more)

### Community 43 - "nouveau"
Cohesion: 0.36
Nodes (3): succesDeconz(), TestCleMasquee(), client

### Community 44 - "forcer"
Cohesion: 0.20
Nodes (10): default, description, type, forcer, on, pull_request, push, workflow_dispatch (+2 more)

### Community 45 - "Adaptateur"
Cohesion: 0.09
Nodes (36): Alerte, Cible, Registre, demarrerSurveillance(), enregistrerEtats(), etatsConserves(), TestEtatsConserves(), meme() (+28 more)

### Community 46 - "emetteur"
Cohesion: 0.15
Nodes (11): TestJetonHorlogeEnRetard(), emetteur(), revOK(), signer(), TestEmettreRefuse(), TestEmettreVerifier(), TestJetonsRefuses(), TestRevendicationsObligatoires() (+3 more)

### Community 49 - "nouvelleMaison"
Cohesion: 0.29
Nodes (13): nouvelleMaison(), TestAnneeEntiere(), TestChangementDHeure(), TestDecalageSoiree(), TestEtePasDeRetourEnArriereScene2bLua(), TestHorlogeNonSynchronisee(), TestJourneeAussitotScene2aLua(), TestJoursDeReposJoursFeriesAPILua() (+5 more)

### Community 50 - "plan-1-5-corrections-revue.md"
Cohesion: 0.18
Nodes (10): Boundaries & Constraints, Code Map, Design Notes, I/O & Edge-Case Matrix, Implementation Notes, Intent, Plan Change Log, Review Triage Log (+2 more)

### Community 51 - "story-fiabiliser-la-confirmation-des-commandes-deconz-plan.md"
Cohesion: 0.39
Nodes (6): adresseLibre(), attendreQue(), demarrerBroker(), equipementReel(), TestCoupureEtRetourDuBroker(), TestEtatAnterieurSansAccuse()

### Community 52 - "La maison suit la journée, le mode et la présence"
Cohesion: 0.21
Nodes (9): TestAbonnementNonConfirme(), TestAccusePosterieurALEnvoi(), TestPerteSignaleeApresReconnexion(), TestRestaurer(), copie(), lireDispo(), Nouveau(), nouvelAdaptateur() (+1 more)

### Community 53 - "story-superviser-les-equipements-la-carte-zigbee-et-le-raspberry-pi-plan.md"
Cohesion: 0.12
Nodes (10): Surveillance, Boundaries & Constraints, Code Map, Intent, Tasks & Acceptance, Verification, Vérification de conception, Étapes humaines (+2 more)

### Community 54 - "story-connaitre-la-presence-et-la-connexion-par-la-freebox-plan.md"
Cohesion: 0.18
Nodes (10): Boundaries & Constraints, Code Map, I/O & Edge-Case Matrix, Implementation Notes, Intent, Plan Change Log, Review Triage Log, Tasks & Acceptance (+2 more)

### Community 55 - "Statut"
Cohesion: 0.14
Nodes (14): Boundaries & Constraints, Code Map, Design Notes, Implementation Notes, Intent, Plan Change Log, Review Triage Log, Tasks & Acceptance (+6 more)

### Community 56 - "appeler"
Cohesion: 0.16
Nodes (15): attendreMesureMQTT(), TestLireConfiguration(), TestLireEquipement(), TestOpenAPIPublie(), TestCommandeDeGroupeRefusee(), appeler(), TestJoursFeriesConsultables(), TestCarteZigbee() (+7 more)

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

### Community 62 - "context.Context"
Cohesion: 0.23
Nodes (6): copie(), surveiller(), piloteLent, piloteTemoin, Etat, attente

### Community 63 - "log/slog.Logger"
Cohesion: 0.21
Nodes (9): servirJusquALArret(), attendreArret(), env(), fausseFreebox(), fauxDeconz(), main(), simulateurZ2M(), TestArretRepete() (+1 more)

### Community 64 - "mesures"
Cohesion: 0.40
Nodes (4): mesures, cle, nom, nomFreebox

### Community 65 - "mesures"
Cohesion: 0.40
Nodes (4): mesures, cle, nom, nomFreebox

### Community 66 - "hub"
Cohesion: 0.50
Nodes (4): depends_on, image, ports, hub

### Community 67 - "integration/groupes_test.go"
Cohesion: 0.37
Nodes (12): attendreGroupeDisponible(), commanderGroupe(), couper(), resultats(), TestCommandeDeGroupe(), TestEtatDeGroupe(), TestLumiereCoupeeAuMur(), TestMembreEnEchec() (+4 more)

### Community 68 - "Moniteur"
Cohesion: 0.14
Nodes (11): Supervision, capteur(), meilleursLiens(), prochain(), Valeur, cycle, Carte, CarteEquipement (+3 more)

### Community 69 - "Fiabiliser la confirmation des commandes deCONZ"
Cohesion: 0.25
Nodes (7): Description, Fiabiliser la confirmation des commandes deCONZ, Invariants & Boundaries, Notes, References, Requirements, Verification

### Community 70 - "Moteur"
Cohesion: 0.27
Nodes (4): instant(), Nouveau(), Moteur, Options

### Community 71 - "modele.Inconnu"
Cohesion: 0.28
Nodes (4): Pilote, TestAiguillageParProtocole(), TestProtocoleSansAdaptateur(), fausse

### Community 72 - "soleil.go"
Cohesion: 0.33
Nodes (11): lirePosition(), LirePosition(), coucher(), deg(), demiJour(), dureeDuJour(), partDeLEte(), rad() (+3 more)

### Community 74 - "nouveauBanc"
Cohesion: 0.32
Nodes (10): nouveauBanc(), TestCapteurInjoignableZigbeeHealthLua(), TestCapteurMuet(), TestDemandeDeReleve(), TestLumiereHorsReseau(), TestMaillageEtLienFaible(), TestPasserelleMuette(), TestPileFaible() (+2 more)

### Community 76 - "story-superviser-les-equipements-la-carte-zigbee-et-le-raspberry-pi-plan.md"
Cohesion: 0.14
Nodes (13): raspberryPi, disquePct, memoirePct, processeurPct, temperatureC, sauvegarde, heureUtc, zigbee (+5 more)

### Community 77 - "Piloter les volets par Tydom"
Cohesion: 0.14
Nodes (13): raspberryPi, disquePct, memoirePct, processeurPct, temperatureC, sauvegarde, heureUtc, zigbee (+5 more)

### Community 78 - "calendrier"
Cohesion: 0.29
Nodes (7): deRepos(), JoursFeries(), paques(), TestJoursFeriesJoursFeriesAPILua(), calendrier, JourFerie, reglages

### Community 79 - "Client"
Cohesion: 0.09
Nodes (19): TestCommandesFreebox(), code(), Nouveau(), TestAutorisationEtReleve(), TestCertificats(), ValiderURL(), Nouvelle(), Source (+11 more)

### Community 80 - "La maison suit la journée, le mode et la présence"
Cohesion: 0.18
Nodes (11): Boundaries, Description, Done when, Invariants, La maison suit la journée, le mode et la présence, Notes, OKRs, Outcome (+3 more)

### Community 81 - "Le hub pilote les volets et le chauffage par la box Tydom"
Cohesion: 0.18
Nodes (11): Boundaries, Description, Done when, Invariants, Le hub pilote les volets et le chauffage par la box Tydom, Notes, OKRs, Outcome (+3 more)

### Community 82 - "Calendrier"
Cohesion: 0.27
Nodes (10): lireHeure(), lirePhase(), lireSoiree(), TestPhasesDuDepot(), calendrierMaison(), fichierPhases, phaseYAML, Calendrier (+2 more)

### Community 83 - "phases"
Cohesion: 0.18
Nodes (10): ete, hiver, fuseau, phases, cle, coucher, ete, ouvre (+2 more)

### Community 84 - "phases"
Cohesion: 0.18
Nodes (10): ete, hiver, fuseau, phases, cle, coucher, ete, ouvre (+2 more)

### Community 85 - "arch-epic-tydom-natif.md"
Cohesion: 0.22
Nodes (5): ADR-0007 : connexion native à la box Tydom, chiffrement ancien isolé dans un relais, Alternatives, Conséquences, Contexte, Décision

### Community 86 - "Connaître la phase de la journée et le mode du domicile"
Cohesion: 0.25
Nodes (7): Connaître la phase de la journée et le mode du domicile, Description, Invariants & Boundaries, Notes, References, Requirements, Verification

### Community 87 - "Piloter les volets par Tydom"
Cohesion: 0.29
Nodes (7): Description, Invariants & Boundaries, Notes, Piloter les volets par Tydom, References, Requirements, Verification

## Knowledge Gaps
- **7 isolated node(s):** `github.com/vzwingma/NestorIA/composants/hub`, `OQ-10 : Identité hors ligne`, `Rust (alternative écartée)`, `CallMeBot (écarté)`, `Home Assistant + couche maison (écarté)` (+2 more)
  These have ≤1 connection - possible missing edges or undocumented components. (Counts symbols only; 467 node(s) total have ≤1 connection when file, concept and rationale nodes are included.)
- **8 thin communities (<3 nodes) omitted from report** — run `graphify query` to explore isolated nodes.

## Suggested Questions
_Questions this graph is uniquely positioned to answer:_

- **Why does `Plan de build de la story 5 : équipements Zigbee par deCONZ` connect `Conception technique de l'epic E02 : Tydom natif` to `harnais_test.go`, `Hub NestorIA (README)`, `Capacite`, `Déploiement du hub sur le Raspberry Pi`, `docker-compose.e2e.yml`?**
  _High betweenness centrality (0.103) - this node is a cross-community bridge._
- **What connects `github.com/vzwingma/NestorIA/composants/hub`, `OQ-10 : Identité hors ligne`, `Rust (alternative écartée)` to the rest of the system?**
  _7 weakly-connected nodes found - possible documentation gaps or missing edges._
- **Should `harnais_test.go` be split into smaller, more focused modules?**
  _Cohesion score 0.07363893168977914 - nodes in this community are weakly interconnected._
- **Why does `Conception technique de l'epic E01 : socle du hub` connect `Conception technique de l'epic E02 : Tydom natif` to `harnais_test.go`, `NestorIA : cahier des besoins (PRD)`, `Déploiement du hub sur le Raspberry Pi`, `log/slog.Logger`, `modele.Inconnu`, `arch-epic-tydom-natif.md`, `Exigences : modèle d'équipement et commande locale (E01-REQ-01 à 11, 44 à 48)`?**
  _High betweenness centrality (0.101) - this node is a cross-community bridge._
- **Should `Serveur` be split into smaller, more focused modules?**
  _Cohesion score 0.08732309545317675 - nodes in this community are weakly interconnected._
- **Why does `services` connect `services` to `docker-compose.e2e.yml`, `deconz`, `sim`, `freebox`, `tests`, `hub`?**
  _High betweenness centrality (0.061) - this node is a cross-community bridge._
- **Should `Charger` be split into smaller, more focused modules?**
  _Cohesion score 0.06745098039215686 - nodes in this community are weakly interconnected._