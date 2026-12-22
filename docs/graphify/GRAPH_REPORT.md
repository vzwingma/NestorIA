# Graph Report - nestoria  (2026-12-22)

## Corpus Check
- 234 files · ~191,974 words
- Verdict: corpus is large enough that graph structure adds value.
- Unclassified: 63 file(s) not represented in the graph (top: .bru 48, (none) 7, .toml 5)
- WARNING: 63 of 297 files seen (21%) have no supported extractor and are missing from this graph entirely. It may look complete while representing only part of the codebase.

## Summary
- 2655 nodes · 7447 edges · 173 communities (157 shown, 16 thin omitted)
- Extraction: 86% EXTRACTED · 14% INFERRED · 0% AMBIGUOUS · INFERRED: 1071 edges (avg confidence: 0.84)
- Token cost: 415,041 input · 0 output

## Graph Freshness
- Built from commit: `4ab253b3`
- Run `git rev-parse HEAD` and compare to check if the graph is stale.
- Run `graphify update .` after code changes (no API cost).

## Community Hubs (Navigation)
- harnais_test.go
- Serveur
- Serveur
- Charger
- fusionner
- testing.T
- Journal
- net/http.ResponseWriter
- e2e
- story-fiabiliser-la-confirmation-des-commandes-deconz-plan.md
- with
- updates
- Adaptateur
- overrides
- log/slog.Logger
- eq
- NestorIA : cahier des besoins (PRD)
- equipements
- Story 3 : Connaître la présence et la connexion par la Freebox
- steps
- nouvelleMaison
- Déploiement du hub sur le Raspberry Pi
- hub.yml
- deconz/deconz_test.go
- equipements
- E05 : Accès distant sécurisé
- time.Duration
- environment
- AGENTS.md : consignes du projet NestorIA
- Calendrier
- publication
- Simulateur
- publier-pages.ps1
- story-piloter-des-groupes-natifs-plan.md
- groupes
- groupes
- story-piloter-des-groupes-natifs-plan.md
- Epic E01 : Le hub pilote en local des équipements simulés et la Freebox
- servir
- tests
- pieces
- NAS
- story-fiabiliser-la-confirmation-des-commandes-deconz-plan.md
- Exigences : équipements Zigbee réels par deCONZ (E01-REQ-35, 36, 38, 39, 51, 52)
- forcer
- Charger
- soleil.go
- parcours.sh
- github.com/vzwingma/NestorIA/composants/hub
- Lire
- plan-1-5-corrections-revue.md
- TestCoupureEtRetourDuBroker
- Generer
- Sauvegarde
- story-connaitre-la-presence-et-la-connexion-par-la-freebox-plan.md
- Conception technique de l'epic E05 : accès distant
- testing.T
- deconz
- sim
- services
- freebox
- tests
- Capacite
- story-connaitre-la-phase-de-la-journee-et-le-mode-du-domicile-plan.md
- mesures
- mesures
- nas
- Story 2 : piloter des groupes
- time.Time
- Fiabiliser la confirmation des commandes deCONZ
- Releveur
- demarrer
- Cle
- Erreur
- nouveauBanc
- Instantane
- zigbee
- zigbee
- Moniteur
- Client
- La maison suit la journée, le mode et la présence
- Mesure
- story-fiabiliser-la-confirmation-des-commandes-deconz-plan.md
- phases
- phases
- arch-epic-tydom-natif.md
- Connaître la phase de la journée et le mode du domicile
- Piloter les volets par Tydom
- Epic E01 : Le hub pilote en local des équipements simulés et la Freebox
- epic-scenarios-mode-presence/.memlog.md
- epic-tydom-natif/.memlog.md
- Generer
- Story 3 : présence, Freebox et alertes
- NAS
- main_test.go
- nouveau
- CreerFournisseur
- demarrerSurveillance
- story-fiabiliser-le-pilotage-local-du-hub-plan.md
- AGENTS.md
- Diffuser
- jetonAbonnement
- ADR-0009 : Commandes distantes par message direct IoT Core
- deconz
- Commander une lumière à distance
- calendrier
- epic-acces-distant/.memlog.md
- Fiabiliser la confirmation des commandes deCONZ
- Fiabiliser le pilotage local du hub
- Piloter en local un équipement simulé
- Piloter les vrais équipements Zigbee par deCONZ
- Superviser les équipements, la carte Zigbee et le Raspberry Pi
- probleme
- story-connaitre-la-presence-et-la-connexion-par-la-freebox-plan.md
- Type
- groupes
- fauxAWS
- Properties
- Properties
- Fournisseur
- aws
- sim
- hub.yml
- groupes
- .commanderGroupe
- Piloter des groupes natifs
- TestCoupureEtRetourDuBroker
- Artefacts
- Statement
- docker-compose.e2e.yml
- freebox
- tests
- Hub NestorIA
- pieces
- Resources
- ADR-0002 : Zigbee2MQTT, bascule en une fois sur la ConBee III
- ADR-0009 : Commandes distantes par message direct IoT Core
- aws
- perimetre
- pieces
- mesures
- Rules
- demarrerSurveillance
- Properties
- Properties
- ADR-0001 : Go pour le hub et les services cloud
- Groupe
- Invariants and decisions
- commander
- ADR-0007 : connexion native à la box Tydom, chiffrement ancien isolé dans un relais
- mesures
- Déploiement : règles et tests
- NestorIA
- Erreur
- sync.Mutex
- CLAUDE.md
- github.com/vzwingma/NestorIA/composants/cloud
- github.com/vzwingma/NestorIA/composants/hub
- Supervision
- services
- ADR-0005 : Jetons d'identité émis et vérifiés par le hub
- Connaître la phase de la journée et le mode du domicile
- TestPresenceMesuresEtAlertes
- Décisions
- .recevoir
- TestArretRepete

## God Nodes (most connected - your core abstractions)
1. `Serveur` - 48 edges
2. `Adaptateur` - 44 edges
3. `appeler()` - 41 edges
4. `Capacite` - 40 edges
5. `Equipement` - 39 edges
6. `Charger()` - 37 edges
7. `with` - 37 edges
8. `demarrerSurveillance()` - 32 edges
9. `Registre` - 32 edges
10. `Revendications` - 30 edges

## Surprising Connections (you probably didn't know these)
- `Design Notes` --references--> `Valeur`  [INFERRED]
  _bmad-output/initiative-nestor-ia/tickets/epic-scenarios-mode-presence/tickets/story-connaitre-la-phase-de-la-journee-et-le-mode-du-domicile-plan.md → composants/hub/internal/etats/etats.go
- `AD-8 — Statuts : une forme commune, compatible avec la story 1.4` --references--> `Statut`  [INFERRED]
  _bmad-output/initiative-nestor-ia/tickets/epic-scenarios-mode-presence/arch-epic-scenarios-mode-presence/arch-epic-scenarios-mode-presence.md → composants/hub/internal/modele/statut.go
- `Codebase grounding` --references--> `Instantane`  [INFERRED]
  _bmad-output/initiative-nestor-ia/tickets/epic-socle-du-hub/arch-epic-socle-du-hub/arch-epic-socle-du-hub.md → composants/hub/internal/modele/modele.go
- `Entrée du journal` --references--> `appareil`  [INFERRED]
  docs/hub/api.md → composants/hub/internal/simulateur/simulateur.go
- `Jeton d'appareil (administrateur, plus tard enfant)` --references--> `appareil`  [INFERRED]
  docs/architecture/adr/0005-jetons-identite-emis-par-le-hub.md → composants/hub/internal/simulateur/simulateur.go

## Import Cycles
- 2-file cycle: `composants/hub/internal/distant/distant_test.go -> composants/hub/internal/distant/messages_test.go -> composants/hub/internal/distant/distant_test.go`

## Communities (173 total, 16 thin omitted)

### Community 0 - "harnais_test.go"
Cohesion: 0.07
Nodes (13): cleRecu, demandeValeur, premiereErreur(), TestValiderAdresse(), ValiderAdresse(), TestAucunPilotage(), fichierEquipements, fichierGroupes (+5 more)

### Community 1 - "Serveur"
Cohesion: 0.24
Nodes (5): Route, Sauvegarde, Serveur, ecrireJSON(), Revendications

### Community 2 - "Serveur"
Cohesion: 0.06
Nodes (46): Boundaries & Constraints, Code Map, Design Notes, I/O & Edge-Case Matrix, Implementation Notes, Intent, Plan Change Log, Review Triage Log (+38 more)

### Community 3 - "Charger"
Cohesion: 0.10
Nodes (24): demande, Handler, refus, main(), auteur(), Canal, lire(), millisecondes() (+16 more)

### Community 4 - "fusionner"
Cohesion: 0.08
Nodes (59): Implementation Notes, Nouveau(), attendre(), commanderEnFond(), connecter(), demarrer(), demarrerSur(), evenementLumiere() (+51 more)

### Community 5 - "testing.T"
Cohesion: 0.10
Nodes (41): TestExemples(), ecrire(), ecrireGroupes(), ecrireMesures(), TestEmpreinte(), groupe(), TestGroupesFichierObligatoire(), TestGroupesImbriques() (+33 more)

### Community 6 - "Journal"
Cohesion: 0.06
Nodes (36): BRANCHE, GH_TOKEN, PR, SHA, concurrency, if, name, permissions (+28 more)

### Community 7 - "net/http.ResponseWriter"
Cohesion: 0.23
Nodes (8): ecrire(), erreur(), aleatoire(), refus(), repondre(), succes(), Etat, Freebox

### Community 8 - "e2e"
Cohesion: 0.10
Nodes (21): heureDeconz(), ignoree(), TestTopologieReelleComplete(), meilleursLiens(), prochain(), maillage(), ressource, Commande (+13 more)

### Community 9 - "story-fiabiliser-la-confirmation-des-commandes-deconz-plan.md"
Cohesion: 0.08
Nodes (23): Boundaries & Constraints, Design Notes, I/O & Edge-Case Matrix, Implementation Notes, Intent, Plan Change Log, Review Triage Log, Tasks & Acceptance (+15 more)

### Community 10 - "with"
Cohesion: 0.10
Nodes (20): adresseDe(), joignable(), rattachee(), satisfait(), TestRattachement(), copie(), numero(), MemeValeur() (+12 more)

### Community 11 - "updates"
Cohesion: 0.06
Nodes (31): with, aws-region, build-args, cache, cache-dependency-path, check-latest, context, exit-code (+23 more)

### Community 12 - "Adaptateur"
Cohesion: 0.16
Nodes (3): deploy/, Architecture Decision Records, parcours.sh script

### Community 13 - "overrides"
Cohesion: 0.07
Nodes (29): AD-10 — Dépense bornée, AD-11 — Liaison suivie comme une mesure, AD-1 — Message direct, jamais mis en attente, AD-2 — La fonction attend la réponse elle-même, AD-3 — Une commande vit 4 secondes, AD-4 — Un seul chemin de commande dans le hub, AD-5 — Le hub décide de ce qui est permis à distance, AD-6 — Comptes Cognito, Google ensuite, même identité (+21 more)

### Community 14 - "log/slog.Logger"
Cohesion: 0.16
Nodes (33): attendreMesureMQTT(), commander(), etatDe(), mesuresParPiece(), TestAllumerLumiere(), TestCapaciteAbsente(), TestCapteurOuverture(), TestCommandeRemplacee() (+25 more)

### Community 15 - "eq"
Cohesion: 0.07
Nodes (22): @playwright/test, @usebruno/cli, description, devDependencies, @playwright/test@1.66.1, @usebruno/cli@4.4.0, name, overrides (+14 more)

### Community 16 - "NestorIA : cahier des besoins (PRD)"
Cohesion: 0.06
Nodes (31): NESTOR_IA_CHIFFREMENT_CLE, NESTOR_IA_DECONZ_CLE, NESTOR_IA_DECONZ_URL, NESTOR_IA_DISTANT_CERTIFICAT, NESTOR_IA_DISTANT_URL, NESTOR_IA_FREEBOX_URL, NESTOR_IA_HUB_ID, NESTOR_IA_POS_LONG_LAT (+23 more)

### Community 17 - "equipements"
Cohesion: 0.16
Nodes (8): appel(), etat(), main(), commander(), main(), p95(), hote_local(), _hote_local()

### Community 18 - "Story 3 : Connaître la présence et la connexion par la Freebox"
Cohesion: 0.07
Nodes (26): update-types, update-types, prefix, update-types, update-types, actions-mineures, cloud-mineures, docker-mineures (+18 more)

### Community 19 - "steps"
Cohesion: 0.08
Nodes (26): AD-10 — Supervision commune, dans les deux ordres de build, AD-11 — Box traitée comme non sûre, AD-1 — Adaptateur natif, essayé d'abord sur la vraie box, AD-2 — Chiffrement ancien enfermé dans un relais, AD-3 — Box en lecture et position seulement, AD-4 — Accès saisi une fois, chiffré, AD-5 — Réponse dès que la box accepte, AD-6 — Fin du mouvement (+18 more)

### Community 20 - "nouvelleMaison"
Cohesion: 0.08
Nodes (26): Description, NoEcho, Type, Description, Type, Description, Type, Description (+18 more)

### Community 21 - "Déploiement du hub sur le Raspberry Pi"
Cohesion: 0.26
Nodes (7): vueEquipement, piloteLent, piloteTemoin, Capacite, definition, Etat, attente

### Community 22 - "hub.yml"
Cohesion: 0.14
Nodes (14): Analyse critique et alternatives, API, Assumptions, Component and state flows, Conception technique de l'epic E03 : scénarios, mode et présence, Context and inherited spine, Data schema and migrations, Horaires (+6 more)

### Community 23 - "deconz/deconz_test.go"
Cohesion: 0.10
Nodes (24): Vérification de conception, Vérification de conception, Codebase grounding, Groupe, Issue, Membre, Pilote, Refus (+16 more)

### Community 24 - "equipements"
Cohesion: 0.13
Nodes (11): reste(), SujetReponse(), surveiller(), code(), Source, source, Acces, Client (+3 more)

### Community 25 - "E05 : Accès distant sécurisé"
Cohesion: 0.19
Nodes (11): TestAbonnementNonConfirme(), TestAccusePosterieurALEnvoi(), TestPerteSignaleeApresReconnexion(), TestRestaurer(), copie(), lireDispo(), Nouveau(), nouvelAdaptateur() (+3 more)

### Community 26 - "time.Duration"
Cohesion: 0.33
Nodes (13): Code Map, attendrePutDeconz(), controlerDeconz(), journalDeconz(), TestDeconzAllumerLumiere(), TestDeconzCommandeRemplacee(), TestDeconzCommandeSansJeton(), TestDeconzDelaiInclutAccuse() (+5 more)

### Community 27 - "environment"
Cohesion: 0.19
Nodes (20): preparerDistant(), drapeaux(), emettreJeton(), env(), lancer(), servir(), configurerSauvegarde(), preparerSauvegarde() (+12 more)

### Community 28 - "AGENTS.md : consignes du projet NestorIA"
Cohesion: 0.10
Nodes (18): Boundaries, Description, Done when, Invariants, Le hub pilote les volets et le chauffage par la box Tydom, Notes, OKRs, Outcome (+10 more)

### Community 29 - "Calendrier"
Cohesion: 0.10
Nodes (20): Value, Description, Value, AWSTemplateFormatVersion, Description, Value, Value, Value (+12 more)

### Community 30 - "publication"
Cohesion: 0.10
Nodes (21): Properties, Type, DependsOn, Type, Properties, Type, Properties, Type (+13 more)

### Community 31 - "Simulateur"
Cohesion: 0.26
Nodes (11): Alerte, Cible, Registre, meme(), Nouveau(), TestElagage(), TestUneAlerteParCondition(), Surveiller() (+3 more)

### Community 32 - "publier-pages.ps1"
Cohesion: 0.19
Nodes (4): demarrerDistant(), Nouvelle(), Liaison, Options

### Community 33 - "story-piloter-des-groupes-natifs-plan.md"
Cohesion: 0.29
Nodes (13): nouvelleMaison(), TestAnneeEntiere(), TestChangementDHeure(), TestDecalageSoiree(), TestEtePasDeRetourEnArriereScene2bLua(), TestHorlogeNonSynchronisee(), TestJourneeAussitotScene2aLua(), TestJoursDeReposJoursFeriesAPILua() (+5 more)

### Community 34 - "groupes"
Cohesion: 0.10
Nodes (20): Properties, Type, Authorizers, Cognito, IdentitySource, JwtConfiguration, Properties, Type (+12 more)

### Community 35 - "groupes"
Cohesion: 0.10
Nodes (23): CI, NESTOR_IA_BIN, NESTOR_IA_BROKER, NESTOR_IA_CHIFFREMENT_CLE, NESTOR_IA_CONFIG, NESTOR_IA_DECONZ_URL, NESTOR_IA_DISTANT_AUTORITE, NESTOR_IA_DISTANT_CERTIFICAT (+15 more)

### Community 36 - "story-piloter-des-groupes-natifs-plan.md"
Cohesion: 0.20
Nodes (9): Boundaries & Constraints, Code Map, I/O & Edge-Case Matrix, Implementation Notes, Intent, Plan Change Log, Review Triage Log, Tasks & Acceptance (+1 more)

### Community 37 - "Epic E01 : Le hub pilote en local des équipements simulés et la Freebox"
Cohesion: 0.27
Nodes (10): lireHeure(), lirePhase(), lireSoiree(), TestPhasesDuDepot(), calendrierMaison(), fichierPhases, phaseYAML, Calendrier (+2 more)

### Community 38 - "servir"
Cohesion: 0.11
Nodes (18): BudgetLimit, BudgetName, BudgetType, CostFilters, Properties, TimeUnit, Type, Amount (+10 more)

### Community 39 - "tests"
Cohesion: 0.11
Nodes (18): Properties, AccessTokenValidity, AllowedOAuthFlows, AllowedOAuthFlowsUserPoolClient, AllowedOAuthScopes, CallbackURLs, ClientName, EnableTokenRevocation (+10 more)

### Community 40 - "pieces"
Cohesion: 0.11
Nodes (18): Variables, Properties, Type, LogGroup, Architectures, CodeUri, Environment, FunctionName (+10 more)

### Community 41 - "NAS"
Cohesion: 0.20
Nodes (10): Appairage (une fois par téléphone), Articulation avec Cognito et AWS (ADR-0004), Clé du hub, Décision, Heure (OQ-15, pas de RTC), Jeton d'appareil (administrateur, plus tard enfant), Journal (INV-6), Pass invité (E07) (+2 more)

### Community 42 - "story-fiabiliser-la-confirmation-des-commandes-deconz-plan.md"
Cohesion: 0.11
Nodes (19): Adresses, Disponibilité, Fichiers du volume de données, Groupes (`groupes.yaml`), Hors inventaire, Identifiants, Mesure de pièce, Mesures déclarées (`mesures.yaml`) (+11 more)

### Community 43 - "Exigences : équipements Zigbee réels par deCONZ (E01-REQ-35, 36, 38, 39, 51, 52)"
Cohesion: 0.23
Nodes (18): steps, steps, if, name, needs, runs-on, steps, e2e (+10 more)

### Community 44 - "forcer"
Cohesion: 0.20
Nodes (13): Pilote, Vérification de conception, AD-1 — Une passerelle, un adaptateur, Story seam contracts, Vérification de conception, demarrerPasserelles(), demarrerSupervision(), Nouveau() (+5 more)

### Community 45 - "Charger"
Cohesion: 0.10
Nodes (34): Code Map, enregistrerProtocoles(), main(), TestMain(), fichiersConfig(), Charger(), EnregistrerProtocole(), ligne() (+26 more)

### Community 46 - "soleil.go"
Cohesion: 0.39
Nodes (4): arrondi(), borne(), appareil, Simulateur

### Community 47 - "parcours.sh"
Cohesion: 0.13
Nodes (17): Statement, Properties, Type, PolicyDocument, Statement, Version, PolicyDocument, PolicyName (+9 more)

### Community 48 - "github.com/vzwingma/NestorIA/composants/hub"
Cohesion: 0.14
Nodes (15): Codebase grounding, Boundaries & Constraints, Code Map, Design Notes, Implementation Notes, Intent, Plan Change Log, Review Triage Log (+7 more)

### Community 49 - "Lire"
Cohesion: 0.17
Nodes (10): nouveauBanc(), TestCertificatEtReglages(), TestRestauration(), TestSauvegardeEnEchec(), TestSauvegardeQuotidienne(), Lire(), TestCleInvalide(), fichier (+2 more)

### Community 50 - "plan-1-5-corrections-revue.md"
Cohesion: 0.20
Nodes (9): vueMesure, vuePiece, servirJusquALArret(), Pilote, Piece, Reglages, SeuilsZigbee, Options (+1 more)

### Community 51 - "TestCoupureEtRetourDuBroker"
Cohesion: 0.37
Nodes (12): attendreGroupeDisponible(), commanderGroupe(), couper(), resultats(), TestCommandeDeGroupe(), TestEtatDeGroupe(), TestLumiereCoupeeAuMur(), TestMembreEnEchec() (+4 more)

### Community 52 - "Generer"
Cohesion: 0.08
Nodes (34): AD-11 — Arrêt dans l'ordre, commandes comprises, AD-12 — Connexion MQTT : même règle que deCONZ (AD-4), AD-13 — Accusé postérieur à l'envoi, AD-14 — Journal contrôlé avant la commande [ADOPTED], AD-15 — Journal borné et réparé à l'ouverture, AD-16 — Tolérance d'horloge sur l'émission seulement, AD-17 — Clé des jetons écrite puis mise en place, API (+26 more)

### Community 53 - "Sauvegarde"
Cohesion: 0.20
Nodes (11): Nouveau(), pourcent(), ecrire(), ouvertes(), releveur(), TestMesures(), TestSeuils(), Options (+3 more)

### Community 54 - "story-connaitre-la-presence-et-la-connexion-par-la-freebox-plan.md"
Cohesion: 0.31
Nodes (3): instant(), majeure(), Moniteur

### Community 55 - "Conception technique de l'epic E05 : accès distant"
Cohesion: 0.13
Nodes (16): defaults, name, runs-on, run, jobs, cloud, qualite, tests (+8 more)

### Community 56 - "testing.T"
Cohesion: 0.25
Nodes (8): Groupes (5), Hors équipements, Inventaire de parité Domoticz, Paramètres actuels des scénarios, Règles et scénarios à reproduire (32 scripts dzVents), Trois catégories, Équipements (22), État et supervision

### Community 57 - "deconz"
Cohesion: 0.28
Nodes (12): Nouveau(), nouveauBanc(), TestBouton(), TestCapteurInjoignableZigbeeHealthLua(), TestCapteurMuet(), TestDemandeDeReleve(), TestLumiereHorsReseau(), TestMaillageEtLienFaible() (+4 more)

### Community 58 - "sim"
Cohesion: 0.13
Nodes (15): API distante (AWS), API locale du hub, Commander, Configuration (écran technique), Entrée du journal, Erreurs, Groupes, Hors inventaire (+7 more)

### Community 59 - "services"
Cohesion: 0.27
Nodes (4): instant(), Nouveau(), Moteur, Options

### Community 60 - "freebox"
Cohesion: 0.14
Nodes (13): raspberryPi, disquePct, memoirePct, processeurPct, temperatureC, sauvegarde, heureUtc, zigbee (+5 more)

### Community 61 - "tests"
Cohesion: 0.14
Nodes (14): AllowAdminCreateUserOnly, DeletionPolicy, Properties, Type, AdminCreateUserConfig, AutoVerifiedAttributes, EnabledMfas, MfaConfiguration (+6 more)

### Community 62 - "Capacite"
Cohesion: 0.14
Nodes (14): Version, MinimumLength, RequireLowercase, RequireNumbers, RequireUppercase, PasswordPolicy, PolicyName, AssumeRolePolicyDocument (+6 more)

### Community 63 - "story-connaitre-la-phase-de-la-journee-et-le-mode-du-domicile-plan.md"
Cohesion: 0.14
Nodes (14): 10. Feuille de route, 11. Thématiques à approfondir (entrées BMAD), 12. Questions ouvertes, 1. Résumé et recommandation, 2. Existant et problèmes, 3. Exigences et principes, 4. Solution cible, 5. Langages (+6 more)

### Community 64 - "mesures"
Cohesion: 0.15
Nodes (14): env, AWS_REGION, COURRIEL_ALERTES, DEMANDE_CERTIFICAT, EMPREINTE, FORCER, HUB, HUB_ID (+6 more)

### Community 65 - "mesures"
Cohesion: 0.14
Nodes (13): raspberryPi, disquePct, memoirePct, processeurPct, temperatureC, sauvegarde, heureUtc, zigbee (+5 more)

### Community 67 - "Story 2 : piloter des groupes"
Cohesion: 0.25
Nodes (8): API, Commande d'un groupe, Constats dans l'existant, Déploiement, Journal, Modèle de données, Story 2 : piloter des groupes, Vérification de conception

### Community 68 - "time.Time"
Cohesion: 0.15
Nodes (13): AD-32 — Une santé commune, lue par la passerelle, AD-33 — Pas d'alertes en cascade, AD-34 — Une route pour les deux cartes, le maillage en option, AD-35 — Raspberry Pi lu sans privilège, AD-36 — NAS suivi par la Freebox, AD-37 — Sauvegarde poussée par WebDAV [ADOPTED], AD-38 — Archive chiffrée, sans la clé des jetons, AD-39 — Statuts, mesures et alertes : une forme, plusieurs producteurs (+5 more)

### Community 69 - "Fiabiliser la confirmation des commandes deCONZ"
Cohesion: 0.24
Nodes (13): Design Notes, TestConfigurationInvalide(), DepuisZ2M(), commande(), eq(), TestCapacitesHorsEquipementIgnorees(), TestCapteurClimatDevicesTempHumidityLua(), TestMarche() (+5 more)

### Community 70 - "Releveur"
Cohesion: 0.18
Nodes (19): optionsSauvegarde(), demarrerSurveillance(), enregistrerEtats(), etatsConserves(), TestEtatsConserves(), normaliser(), Ouvrir(), TestFichierIllisible() (+11 more)

### Community 71 - "demarrer"
Cohesion: 0.33
Nodes (11): lirePosition(), LirePosition(), coucher(), deg(), demiJour(), dureeDuJour(), partDeLEte(), rad() (+3 more)

### Community 72 - "Cle"
Cohesion: 0.17
Nodes (13): lireCle(), Preparer(), TestPreparerGardeLaCle(), archiver(), extraire(), plusRecente(), Restaurer(), nomJour() (+5 more)

### Community 74 - "nouveauBanc"
Cohesion: 0.18
Nodes (10): Boundaries & Constraints, Code Map, Design Notes, I/O & Edge-Case Matrix, Implementation Notes, Intent, Plan Change Log, Review Triage Log (+2 more)

### Community 75 - "Instantane"
Cohesion: 0.17
Nodes (11): Boundaries & Constraints, I/O & Edge-Case Matrix, Implementation Notes, Intent, Plan Change Log, Review Triage Log, Tasks & Acceptance, Verification (+3 more)

### Community 76 - "zigbee"
Cohesion: 0.36
Nodes (3): succesDeconz(), TestCleMasquee(), client

### Community 77 - "zigbee"
Cohesion: 0.27
Nodes (10): depuisDeconz(), TestConversions(), versDeconz(), versLuminosite(), versNiveau(), equipement(), CapacitesDe(), TestCapacitesParType() (+2 more)

### Community 78 - "Moniteur"
Cohesion: 0.17
Nodes (11): nom, uniqueid, equipements, adresse, alias, id, murale, nom (+3 more)

### Community 79 - "Client"
Cohesion: 0.18
Nodes (11): Carte des epics, Décisions reportées et risques, Invariants, Matrice des capacités, NestorIA : cahier des besoins (PRD), Noms partagés et interfaces, OKR, Parcours (+3 more)

### Community 80 - "La maison suit la journée, le mode et la présence"
Cohesion: 0.18
Nodes (11): Boundaries, Description, Done when, Invariants, Les administrateurs pilotent la maison de l'extérieur, sans port ouvert, Notes, OKRs, Outcome (+3 more)

### Community 81 - "Mesure"
Cohesion: 0.08
Nodes (21): Machine, Boundaries & Constraints, Code Map, Design Notes, I/O & Edge-Case Matrix, Implementation Notes, Intent, Plan Change Log (+13 more)

### Community 82 - "story-fiabiliser-la-confirmation-des-commandes-deconz-plan.md"
Cohesion: 0.18
Nodes (11): Boundaries, Description, Done when, Invariants, La maison suit la journée, le mode et la présence, Notes, OKRs, Outcome (+3 more)

### Community 83 - "phases"
Cohesion: 0.18
Nodes (11): Assumptions, Codebase grounding, Component and state flows, Conception technique de l'epic E01 : socle du hub, Context and inherited spine, Data schema and migrations, Open questions, Spine impact and deferred (+3 more)

### Community 84 - "phases"
Cohesion: 0.18
Nodes (11): Boundaries, Description, Done when, Invariants, Le hub pilote en local des équipements simulés et la Freebox, Notes, OKRs, Outcome (+3 more)

### Community 85 - "arch-epic-tydom-natif.md"
Cohesion: 0.18
Nodes (10): uniqueid, equipements, adresse, alias, id, murale, nom, pieceId (+2 more)

### Community 86 - "Connaître la phase de la journée et le mode du domicile"
Cohesion: 0.18
Nodes (10): ete, hiver, fuseau, phases, cle, coucher, ete, ouvre (+2 more)

### Community 87 - "Piloter les volets par Tydom"
Cohesion: 0.33
Nodes (6): source, target, configs, image, networks, mosquitto

### Community 88 - "Epic E01 : Le hub pilote en local des équipements simulés et la Freebox"
Cohesion: 0.18
Nodes (10): ete, hiver, fuseau, phases, cle, coucher, ete, ouvre (+2 more)

### Community 89 - "epic-scenarios-mode-presence/.memlog.md"
Cohesion: 0.20
Nodes (10): Boundaries, Capabilities, Description, Done when, Invariants, NestorIA remplace Domoticz sans regret, Notes, OKRs (+2 more)

### Community 90 - "epic-tydom-natif/.memlog.md"
Cohesion: 0.20
Nodes (10): AD-10 — Adaptateur deCONZ isolé, retirable d'un bloc [ADOPTED], AD-2 — Adresse deCONZ sans cluster, AD-3 — Accusé par le flux d'événements, AD-4 — Flux coupé, équipements injoignables, AD-5 — deCONZ en lecture et état seulement, AD-6 — Clé deCONZ jamais visible, AD-7 — Une image de production, une image de test [ADOPTED], AD-8 — Pile du Pi réduite au hub [ADOPTED] (+2 more)

### Community 91 - "Generer"
Cohesion: 0.20
Nodes (10): AD-23 — Présence lue sur les associations Wi-Fi, AD-24 — Deux relevés complets pour Absents, un seul pour Présents, AD-25 — Adresses des téléphones hors du dépôt, AD-26 — Jeton Freebox chiffré, clé dans Portainer, AD-27 — États conservés dans un fichier, jamais bloquant, AD-28 — Une alerte par condition, AD-29 — HTTPS local, certificat vérifié, AD-30 — Le Player seul, pas la TV [ADOPTED] (+2 more)

### Community 92 - "Story 3 : présence, Freebox et alertes"
Cohesion: 0.20
Nodes (10): API, Constats dans l'existant, Déploiement, Lecture de la Freebox, Modèle de données, Passage en Absents, Recette sur le Pi, Sans décision à prendre (+2 more)

### Community 93 - "NAS"
Cohesion: 0.29
Nodes (6): empreinte(), fermer(), lireEmpreinte(), Nouveau(), Acces, NAS

### Community 94 - "main_test.go"
Cohesion: 0.32
Nodes (11): executer(), adresseLibre(), configuration(), ecrireConfiguration(), phasesTest(), TestAide(), TestArretPendantUneCommande(), TestDelaiAccuseInvalide() (+3 more)

### Community 95 - "nouveau"
Cohesion: 0.44
Nodes (6): nouveau(), TestAlertes(), TestPlayer(), TestPresence(), TestRedemarrage(), banc

### Community 96 - "CreerFournisseur"
Cohesion: 0.20
Nodes (10): AllowedValues, Default, Description, Type, Default, Description, Type, Parameters (+2 more)

### Community 97 - "demarrerSurveillance"
Cohesion: 0.22
Nodes (10): permissions, publication, permissions, contents, id-token, if, name, needs (+2 more)

### Community 98 - "story-fiabiliser-le-pilotage-local-du-hub-plan.md"
Cohesion: 0.20
Nodes (10): default, description, type, forcer, on, pull_request, push, workflow_dispatch (+2 more)

### Community 99 - "AGENTS.md"
Cohesion: 0.22
Nodes (8): Conventions that differ from defaults, Diagrammes et analyse de code, Known pitfalls, NestorIA, Policy, Running and verifying, Vérification de conception dans les stories, Where things are

### Community 100 - "Diffuser"
Cohesion: 0.22
Nodes (9): API, Constats dans l'existant, Contrôle Zigbee, Déploiement, Modèle de données, Recette sur le Pi, Règles d'alerte, Story 4 : supervision, cartes Zigbee, Raspberry Pi et NAS (+1 more)

### Community 101 - "jetonAbonnement"
Cohesion: 0.20
Nodes (4): attendre(), attendreAbonnement(), clientAbonnement, jetonAbonnement

### Community 102 - "ADR-0009 : Commandes distantes par message direct IoT Core"
Cohesion: 0.22
Nodes (8): AWSTemplateFormatVersion, Conditions, CreerFournisseur, Description, Outputs, RoleDeDeploiement, Description, Value

### Community 103 - "deconz"
Cohesion: 0.22
Nodes (9): cap_drop, command, environment, image, networks, read_only, security_opt, NESTOR_IA_DECONZ_CLE (+1 more)

### Community 104 - "Commander une lumière à distance"
Cohesion: 0.25
Nodes (7): Commander une lumière à distance, Description, Invariants & Boundaries, Notes, References, Requirements, Verification

### Community 105 - "calendrier"
Cohesion: 0.29
Nodes (7): deRepos(), JoursFeries(), paques(), TestJoursFeriesJoursFeriesAPILua(), calendrier, JourFerie, reglages

### Community 106 - "epic-acces-distant/.memlog.md"
Cohesion: 0.25
Nodes (7): Connaître la présence et la connexion par la Freebox, Description, Invariants & Boundaries, Notes, References, Requirements, Verification

### Community 107 - "Fiabiliser la confirmation des commandes deCONZ"
Cohesion: 0.25
Nodes (7): Description, Fiabiliser la confirmation des commandes deCONZ, Invariants & Boundaries, Notes, References, Requirements, Verification

### Community 108 - "Fiabiliser le pilotage local du hub"
Cohesion: 0.25
Nodes (7): Description, Fiabiliser le pilotage local du hub, Invariants & Boundaries, Notes, References, Requirements, Verification

### Community 109 - "Piloter en local un équipement simulé"
Cohesion: 0.25
Nodes (7): Description, Invariants & Boundaries, Notes, Piloter en local un équipement simulé, References, Requirements, Verification

### Community 110 - "Piloter les vrais équipements Zigbee par deCONZ"
Cohesion: 0.25
Nodes (7): Description, Invariants & Boundaries, Notes, Piloter les vrais équipements Zigbee par deCONZ, References, Requirements, Verification

### Community 111 - "Superviser les équipements, la carte Zigbee et le Raspberry Pi"
Cohesion: 0.25
Nodes (7): Description, Invariants & Boundaries, Notes, References, Requirements, Superviser les équipements, la carte Zigbee et le Raspberry Pi, Verification

### Community 112 - "probleme"
Cohesion: 0.38
Nodes (4): Vérification de conception, methodeNonPrevue(), origine(), probleme()

### Community 113 - "story-connaitre-la-presence-et-la-connexion-par-la-freebox-plan.md"
Cohesion: 0.18
Nodes (10): Boundaries & Constraints, Code Map, I/O & Edge-Case Matrix, Implementation Notes, Intent, Plan Change Log, Review Triage Log, Tasks & Acceptance (+2 more)

### Community 114 - "Type"
Cohesion: 0.29
Nodes (6): Demarrer(), etatInitial(), capteur(), Famille, Type, Equipement

### Community 115 - "groupes"
Cohesion: 0.25
Nodes (7): groupes, alias, famille, id, membres, nom, pieceId

### Community 116 - "fauxAWS"
Cohesion: 0.33
Nodes (11): fauxAWS(), preparerFauxAWS(), attendreArret(), env(), fausseFreebox(), fauxDeconz(), fauxNas(), main() (+3 more)

### Community 117 - "Properties"
Cohesion: 0.12
Nodes (17): Properties, ServerSideEncryptionConfiguration, LogFilePrefix, BucketEncryption, BucketName, LoggingConfiguration, PublicAccessBlockConfiguration, Tags (+9 more)

### Community 118 - "Properties"
Cohesion: 0.22
Nodes (9): Version, Properties, PolicyDocument, PolicyName, Version, AssumeRolePolicyDocument, MaxSessionDuration, Policies (+1 more)

### Community 119 - "Fournisseur"
Cohesion: 0.25
Nodes (8): Condition, DeletionPolicy, Properties, Type, UpdateReplacePolicy, ClientIdList, Url, Fournisseur

### Community 120 - "aws"
Cohesion: 0.25
Nodes (8): cap_drop, command, image, networks, read_only, security_opt, volumes, aws

### Community 121 - "sim"
Cohesion: 0.25
Nodes (8): sim, cap_drop, command, depends_on, image, networks, read_only, security_opt

### Community 122 - "hub.yml"
Cohesion: 0.25
Nodes (7): concurrency, cancel-in-progress, group, env, CHEMINS_PUBLICATION, IMAGE_HUB, name

### Community 123 - "groupes"
Cohesion: 0.25
Nodes (7): groupes, alias, famille, id, membres, nom, pieceId

### Community 124 - ".commanderGroupe"
Cohesion: 0.27
Nodes (6): demandeCommande, vueResultat, Codebase grounding, lireDemande(), lireObjet(), repondreRefus()

### Community 125 - "Piloter des groupes natifs"
Cohesion: 0.29
Nodes (6): Description, Invariants & Boundaries, Piloter des groupes natifs, References, Requirements, Verification

### Community 126 - "TestCoupureEtRetourDuBroker"
Cohesion: 0.48
Nodes (6): adresseLibre(), attendreQue(), demarrerBroker(), equipementReel(), TestCoupureEtRetourDuBroker(), TestEtatAnterieurSansAccuse()

### Community 127 - "Artefacts"
Cohesion: 0.50
Nodes (4): DeletionPolicy, Type, UpdateReplacePolicy, Artefacts

### Community 128 - "Statement"
Cohesion: 0.36
Nodes (8): Statement, Statement, Action, Condition, Effect, Principal, Resource, Sid

### Community 129 - "docker-compose.e2e.yml"
Cohesion: 0.29
Nodes (6): configs, mosquitto, content, internal, networks, nestor-ia

### Community 130 - "freebox"
Cohesion: 0.29
Nodes (7): cap_drop, command, image, networks, read_only, security_opt, freebox

### Community 131 - "tests"
Cohesion: 0.29
Nodes (7): tests, command, depends_on, image, networks, volumes, working_dir

### Community 132 - "Hub NestorIA"
Cohesion: 0.33
Nodes (6): Arborescence, Hors périmètre de la story 1.1, Hub NestorIA, Lancer en local, Règles de développement (toutes les stories), Tests

### Community 133 - "pieces"
Cohesion: 0.33
Nodes (5): pieces, alias, id, nom, ordre

### Community 134 - "Resources"
Cohesion: 0.18
Nodes (12): Properties, Type, Type, Properties, Type, Bucket, ManagedPolicyName, PolicyDocument (+4 more)

### Community 135 - "ADR-0002 : Zigbee2MQTT, bascule en une fois sur la ConBee III"
Cohesion: 0.16
Nodes (11): ADR-0002 : Zigbee2MQTT, bascule en une fois sur la ConBee III, Alternatives, Conséquences, Contexte, Décision, Plan de migration, ADR-0006 : pilotage transitoire des équipements Zigbee par l'API REST de deCONZ, Alternatives (+3 more)

### Community 136 - "ADR-0009 : Commandes distantes par message direct IoT Core"
Cohesion: 0.16
Nodes (11): ADR-0004 : Hub local + AWS comme plan de contrôle, Alternatives, Conséquences, Contexte, Décision, ADR-0009 : Commandes distantes par message direct IoT Core, Alternatives, Conséquences (+3 more)

### Community 137 - "aws"
Cohesion: 0.33
Nodes (6): environment, if, name, needs, runs-on, aws

### Community 138 - "perimetre"
Cohesion: 0.33
Nodes (6): perimetre, publier, if, name, outputs, runs-on

### Community 139 - "pieces"
Cohesion: 0.33
Nodes (5): pieces, alias, id, nom, ordre

### Community 140 - "mesures"
Cohesion: 0.40
Nodes (4): mesures, cle, nom, nomFreebox

### Community 141 - "Rules"
Cohesion: 0.33
Nodes (6): Rules, LifecycleConfiguration, ExpirationInDays, Id, NoncurrentVersionExpiration, Status

### Community 142 - "demarrerSurveillance"
Cohesion: 0.31
Nodes (8): TestCommandesFreebox(), Nouveau(), TestAutorisationEtReleve(), TestCertificats(), ValiderURL(), Nouvelle(), demarrerSurveillance(), Generer()

### Community 143 - "Properties"
Cohesion: 0.40
Nodes (5): Properties, Type, CertificateSigningRequest, Status, CertificatHub

### Community 144 - "Properties"
Cohesion: 0.40
Nodes (5): Properties, Type, LogGroupName, RetentionInDays, Journaux

### Community 145 - "ADR-0001 : Go pour le hub et les services cloud"
Cohesion: 0.16
Nodes (10): ADR-0001 : Go pour le hub et les services cloud, Alternatives, Conséquences, Contexte, Décision, ADR-0003 : Signal bidirectionnel via signal-cli sur AWS, Alternatives, Conséquences (+2 more)

### Community 146 - "Groupe"
Cohesion: 0.33
Nodes (7): vueGroupe, CalculerEtatGroupe(), TestCalculerEtatGroupe(), EtatGroupe, EtatMarche, EtatNiveau, Groupe

### Community 147 - "Invariants and decisions"
Cohesion: 0.22
Nodes (9): AD-1 — La phase se calcule, AD-2 — Un cycle avance, il ne recule pas, AD-3 — Jours fériés calculés, sans internet, AD-4 — Coucher du soleil calculé dans le hub, AD-5 — Pas de phase sans horloge sûre, AD-6 — Le mode et l'Été sont deux valeurs indépendantes, changées par un administrateur, AD-7 — Un paquet `phases`, sans lien vers le pilotage, AD-8 — Statuts : une forme commune, compatible avec la story 1.4 (+1 more)

### Community 148 - "commander"
Cohesion: 0.36
Nodes (7): commander(), demarrer(), TestCommandeEtReponse(), TestHubAbsent(), TestHubMuet(), TestIoTInjoignable(), faux

### Community 149 - "ADR-0007 : connexion native à la box Tydom, chiffrement ancien isolé dans un relais"
Cohesion: 0.40
Nodes (5): ADR-0007 : connexion native à la box Tydom, chiffrement ancien isolé dans un relais, Alternatives, Conséquences, Contexte, Décision

### Community 150 - "mesures"
Cohesion: 0.40
Nodes (4): mesures, cle, nom, nomFreebox

### Community 151 - "Déploiement : règles et tests"
Cohesion: 0.50
Nodes (4): AWS (accès distant), Déploiement : règles et tests, Règles à respecter, Tests de bout en bout

### Community 152 - "NestorIA"
Cohesion: 0.50
Nodes (4): Arborescence, Documentation, NestorIA, Nommage

### Community 154 - "sync.Mutex"
Cohesion: 0.29
Nodes (3): echeance(), pilote, Sauvegarde

### Community 166 - "services"
Cohesion: 0.25
Nodes (8): depends_on, image, ports, command, image, services, hub, nas

### Community 167 - "ADR-0005 : Jetons d'identité émis et vérifiés par le hub"
Cohesion: 0.25
Nodes (8): ADR-0005 : Jetons d'identité émis et vérifiés par le hub, Alternatives, Conséquences, Contexte, Faiblesses connues et parades, Mise en œuvre, Reste à décider, Références

### Community 168 - "Connaître la phase de la journée et le mode du domicile"
Cohesion: 0.29
Nodes (7): Connaître la phase de la journée et le mode du domicile, Description, Invariants & Boundaries, Notes, References, Requirements, Verification

### Community 169 - "TestPresenceMesuresEtAlertes"
Cohesion: 0.33
Nodes (7): TestCarteZigbee(), alerte(), attendre(), mesureVaut(), presenceVaut(), simulerFreebox(), TestPresenceMesuresEtAlertes()

### Community 170 - "Décisions"
Cohesion: 0.33
Nodes (6): AD-18 — Une prise qui alimente une lumière est une `lumiere_switch` [ADOPTED], AD-19 — État calculé à la lecture, sur les équipements disponibles, AD-20 — Une commande par équipement final, toutes en même temps, AD-21 — Lumière coupée au mur : signalée, pas en échec [ADOPTED], AD-22 — `commandeId` rattache les membres au groupe, Décisions

## Knowledge Gaps
- **2 isolated node(s):** `github.com/vzwingma/NestorIA/composants/cloud`, `github.com/vzwingma/NestorIA/composants/hub`
  These have ≤1 connection - possible missing edges or undocumented components. (Counts symbols only; 1024 node(s) total have ≤1 connection when file, concept and rationale nodes are included.)
- **16 thin communities (<3 nodes) omitted from report** — run `graphify query` to explore isolated nodes.

## Suggested Questions
_Questions this graph is uniquely positioned to answer:_

- **Why does `services` connect `services` to `Piloter les volets par Tydom`, `deconz`, `aws`, `sim`, `docker-compose.e2e.yml`, `freebox`, `tests`?**
  _High betweenness centrality (0.059) - this node is a cross-community bridge._
- **What connects `github.com/vzwingma/NestorIA/composants/cloud`, `github.com/vzwingma/NestorIA/composants/hub` to the rest of the system?**
  _2 weakly-connected nodes found - possible documentation gaps or missing edges._
- **Should `harnais_test.go` be split into smaller, more focused modules?**
  _Cohesion score 0.07385955269944616 - nodes in this community are weakly interconnected._
- **Why does `Conception technique de l'epic E01 : socle du hub` connect `phases` to `Adaptateur`, `forcer`, `Generer`, `Story 2 : piloter des groupes`, `epic-tydom-natif/.memlog.md`, `Story 3 : présence, Freebox et alertes`, `Diffuser`?**
  _High betweenness centrality (0.059) - this node is a cross-community bridge._
- **Should `Serveur` be split into smaller, more focused modules?**
  _Cohesion score 0.055534987041836355 - nodes in this community are weakly interconnected._
- **Why does `Code Map` connect `time.Duration` to `story-fiabiliser-la-confirmation-des-commandes-deconz-plan.md`, `with`, `zigbee`?**
  _High betweenness centrality (0.039) - this node is a cross-community bridge._
- **Should `Charger` be split into smaller, more focused modules?**
  _Cohesion score 0.10317460317460317 - nodes in this community are weakly interconnected._