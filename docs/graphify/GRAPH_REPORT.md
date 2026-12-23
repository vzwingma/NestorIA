# Graph Report - nestoria  (2026-12-23)

## Corpus Check
- 279 files · ~238,074 words
- Verdict: corpus is large enough that graph structure adds value.
- Unclassified: 74 file(s) not represented in the graph (top: .bru 59, (none) 7, .toml 5)
- WARNING: 74 of 353 files seen (21%) have no supported extractor and are missing from this graph entirely. It may look complete while representing only part of the codebase.

## Summary
- 3277 nodes · 9613 edges · 205 communities (191 shown, 14 thin omitted)
- Extraction: 86% EXTRACTED · 14% INFERRED · 0% AMBIGUOUS · INFERRED: 1383 edges (avg confidence: 0.85)
- Token cost: 415,041 input · 0 output

## Graph Freshness
- Built from commit: `64778e91`
- Run `git rev-parse HEAD` and compare to check if the graph is stale.
- Run `graphify update .` after code changes (no API cost).

## Community Hubs (Navigation)
- harnais_test.go
- Serveur
- monter
- tydom/tydom_test.go
- deconz/deconz_test.go
- testing.T
- fusionner
- net/http.ResponseWriter
- context.Context
- story-fiabiliser-la-confirmation-des-commandes-deconz-plan.md
- Adaptateur
- with
- Déploiement : règles et tests
- Conception technique de l'epic E05 : accès distant
- appeler
- @playwright/test
- environment
- mesure_latence_domoticz.py
- updates
- Invariants and decisions
- Parameters
- context.Context
- Conception technique de l'epic E03 : scénarios, mode et présence
- .Executer
- Client
- Adaptateur
- Adaptateur
- lancer
- Le hub pilote les volets et le chauffage par la box Tydom
- Outputs
- Properties
- Registre
- Liaison
- nouvelleMaison
- Properties
- environment
- time.Duration
- Calendrier
- Budget
- Properties
- Properties
- Décision
- Modèle de données
- steps
- supervision/supervision_test.go
- Charger
- Entree
- Statement
- Moteur
- nouveauBanc
- Adaptateur
- Journal
- Type
- Statut
- Moniteur
- jobs
- Emetteur
- Properties
- API locale du hub
- time.Time
- zigbee
- Properties
- Policies
- NestorIA : architecture cible
- env
- zigbee
- Instantane
- Story 2 : piloter des groupes
- Décisions
- story-commander-une-lumiere-a-distance-plan.md
- Equipement
- soleil.go
- Cle
- Inconnu
- plan-1-5-corrections-revue.md
- story-piloter-des-groupes-natifs-plan.md
- nestor-ia-tydom-tls/main_test.go
- Equipement
- equipements
- NestorIA : cahier des besoins (PRD)
- Les administrateurs pilotent la maison de l'extérieur, sans port ouvert
- Mesure
- La maison suit la journée, le mode et la présence
- Conception technique de l'epic E01 : socle du hub
- Le hub pilote en local des équipements simulés et la Freebox
- equipements
- phases
- services
- phases
- NestorIA remplace Domoticz sans regret
- Invariants and decisions
- Décisions
- Story 3 : présence, Freebox et alertes
- servir
- Box
- net/http.Request
- CreerFournisseur
- publication
- forcer
- AGENTS.md
- Story 4 : supervision, cartes Zigbee, Raspberry Pi et NAS
- Box
- amorce.yaml
- deconz
- Commander une lumière à distance
- time.Time
- Connaître la présence et la connexion par la Freebox
- Fiabiliser la confirmation des commandes deCONZ
- Fiabiliser le pilotage local du hub
- Piloter en local un équipement simulé
- Piloter les vrais équipements Zigbee par deCONZ
- Superviser les équipements, la carte Zigbee et le Raspberry Pi
- tydom/tydom_test.go
- Statut
- Properties
- groupes
- api/api_test.go
- Properties
- Properties
- Fournisseur
- aws
- sim
- hub.yml
- groupes
- ADR-0003 : Signal bidirectionnel via signal-cli sur AWS
- Piloter des groupes natifs
- .commanderGroupe
- Artefacts
- Statement
- docker-compose.e2e.yml
- freebox
- tests
- connecter
- pieces
- Resources
- ADR-0002 : Zigbee2MQTT, bascule en une fois sur la ConBee III
- demarrerTydom
- aws
- perimetre
- pieces
- mesures
- Restaurer
- TestModeRefus
- Properties
- Resources
- arch-epic-socle-du-hub.md
- ADR-0007 : connexion native à la box Tydom, chiffrement ancien isolé dans un relais
- story-piloter-les-vrais-equipements-zigbee-par-deconz-plan.md
- story-piloter-le-chauffage-par-tydom-plan.md
- tydom
- mesures
- story-piloter-des-groupes-natifs-plan.md
- liaison
- Erreur
- Piloter le chauffage par Tydom
- CLAUDE.md
- github.com/vzwingma/NestorIA/composants/cloud
- github.com/vzwingma/NestorIA/composants/hub
- story-fiabiliser-le-pilotage-local-du-hub-plan.md
- nas
- story-se-connecter-avec-son-compte-google-plan.md
- arch-epic-scenarios-mode-presence.md
- EnregistrerProtocole
- AWS
- story-piloter-le-chauffage-par-tydom-plan.md
- Declencheur
- ADR-0001 : Go pour le hub et les services cloud
- Inventaire de parité Domoticz
- Décisions
- Se connecter avec son compte Google
- Story 6 : fiabiliser le pilotage local
- Generer
- NestorIA
- Deploiement
- erreurMasquee
- distant.yaml
- ADR-0013 : Connexion Google par Cognito, comptes rattachés à l'avance
- PublicAccessBlockConfiguration
- Variables
- GoogleSecret
- e2e
- sync.Mutex
- CourrielAlertes
- GoogleClient
- HubId
- Limite
- AdresseHub
- Empreinte
- Google
- demarrerTydom
- Hub NestorIA
- lireEtats
- .cycleDe
- Piece
- ADR-0011 : Scénarios déclarés dans la configuration, repris à Domoticz story par story
- nestor-ia-tydom-tls/main_test.go
- ADR-0006 : pilotage transitoire des équipements Zigbee par l'API REST de deCONZ
- net/http.ResponseWriter

## God Nodes (most connected - your core abstractions)
1. `Serveur` - 51 edges
2. `Equipement` - 49 edges
3. `appeler()` - 49 edges
4. `Capacite` - 47 edges
5. `Adaptateur` - 44 edges
6. `Charger()` - 41 edges
7. `with` - 37 edges
8. `Etat` - 34 edges
9. `Adaptateur` - 33 edges
10. `Box` - 32 edges

## Surprising Connections (you probably didn't know these)
- `Vérification de conception` --references--> `demarrerPasserelles()`  [INFERRED]
  _bmad-output/initiative-nestor-ia/plan-1-5-corrections-revue.md → composants/hub/cmd/nestor-ia-hub/main.go
- `Vérification de conception` --references--> `demarrerPasserelles()`  [INFERRED]
  _bmad-output/initiative-nestor-ia/tickets/epic-socle-du-hub/tickets/story-fiabiliser-la-confirmation-des-commandes-deconz-plan.md → composants/hub/cmd/nestor-ia-hub/main.go
- `Codebase grounding` --references--> `Instantane`  [INFERRED]
  _bmad-output/initiative-nestor-ia/tickets/epic-socle-du-hub/arch-epic-socle-du-hub/arch-epic-socle-du-hub.md → composants/hub/internal/modele/modele.go
- `Entrée du journal` --references--> `appareil`  [INFERRED]
  docs/hub/api.md → composants/hub/internal/simulateur/simulateur.go
- `AD-8 — Statuts : une forme commune, compatible avec la story 1.4` --references--> `Statut`  [INFERRED]
  _bmad-output/initiative-nestor-ia/tickets/epic-scenarios-mode-presence/arch-epic-scenarios-mode-presence/arch-epic-scenarios-mode-presence.md → composants/hub/internal/modele/statut.go

## Import Cycles
- 2-file cycle: `composants/hub/internal/distant/distant_test.go -> composants/hub/internal/distant/messages_test.go -> composants/hub/internal/distant/distant_test.go`

## Communities (205 total, 14 thin omitted)

### Community 0 - "harnais_test.go"
Cohesion: 0.08
Nodes (9): cleRecu, demandeValeur, fichierEquipements, fichierGroupes, fichierMesures, fichierPieces, refusCommandeDeconz, Erreur (+1 more)

### Community 1 - "Serveur"
Cohesion: 0.21
Nodes (9): Route, Serveur, Vérification de conception, ecrireJSON(), lireObjet(), methodeNonPrevue(), origine(), probleme() (+1 more)

### Community 2 - "monter"
Cohesion: 0.10
Nodes (38): Boundaries & Constraints, Code Map, Design Notes, I/O & Edge-Case Matrix, Implementation Notes, Intent, Plan Change Log, Review Triage Log (+30 more)

### Community 3 - "tydom/tydom_test.go"
Cohesion: 0.14
Nodes (29): TestLectureTydomHeatGetTempLua(), TestThermostatSansCommande(), TestThermostatSante(), TestThermostatValeursNonSures(), attendre(), dureesTest(), monter(), positionsEnvoyees() (+21 more)

### Community 4 - "deconz/deconz_test.go"
Cohesion: 0.11
Nodes (51): fauxDeconz(), attendre(), commanderEnFond(), connecter(), demarrer(), demarrerSur(), evenementLumiere(), non() (+43 more)

### Community 5 - "testing.T"
Cohesion: 0.06
Nodes (55): Verification, commander(), demarrer(), TestCommandeEtReponse(), TestHubAbsent(), TestHubMuet(), TestIoTInjoignable(), TestExemples() (+47 more)

### Community 6 - "fusionner"
Cohesion: 0.06
Nodes (36): BRANCHE, GH_TOKEN, PR, SHA, concurrency, if, name, permissions (+28 more)

### Community 7 - "net/http.ResponseWriter"
Cohesion: 0.10
Nodes (25): fauxAWS(), preparerFauxAWS(), attendre(), commande(), monter(), TestCertificatOuAutoriteInconnus(), TestCommandeDistanteConfirmeeEtJournalisee(), TestCommandeDistanteRefusee() (+17 more)

### Community 8 - "context.Context"
Cohesion: 0.13
Nodes (16): demarrerScenarios(), lireAction(), connue(), motifScenario(), Nouveau(), cible, Scenario, Action (+8 more)

### Community 9 - "story-fiabiliser-la-confirmation-des-commandes-deconz-plan.md"
Cohesion: 0.20
Nodes (9): Boundaries & Constraints, Design Notes, I/O & Edge-Case Matrix, Implementation Notes, Intent, Plan Change Log, Review Triage Log, Tasks & Acceptance (+1 more)

### Community 10 - "Adaptateur"
Cohesion: 0.11
Nodes (22): adresseDe(), depuisDeconz(), heureDeconz(), ignoree(), joignable(), rattachee(), satisfait(), TestConversions() (+14 more)

### Community 11 - "with"
Cohesion: 0.06
Nodes (31): with, aws-region, build-args, cache, cache-dependency-path, check-latest, context, exit-code (+23 more)

### Community 12 - "Déploiement : règles et tests"
Cohesion: 0.50
Nodes (4): AWS (accès distant), Déploiement : règles et tests, Règles à respecter, Tests de bout en bout

### Community 13 - "Conception technique de l'epic E05 : accès distant"
Cohesion: 0.05
Nodes (43): AD-10 — Dépense bornée, AD-11 — Liaison suivie comme une mesure, AD-12 — Google passe par Cognito, AD-13 — Chaque compte Google est rattaché avant d'entrer, AD-14 — Un portier refuse tout compte inconnu, AD-15 — Google seul, sans mot de passe NestorIA, AD-16 — Le secret Google reste dans GitHub et Cognito, AD-17 — La CI ne touche qu'à l'annuaire de NestorIA (+35 more)

### Community 14 - "appeler"
Cohesion: 0.12
Nodes (35): attendreMesureMQTT(), commander(), mesuresParPiece(), signer(), TestCapaciteAbsente(), TestCapteurOuverture(), TestCommandeRemplacee(), TestEquipementInjoignable() (+27 more)

### Community 15 - "@playwright/test"
Cohesion: 0.06
Nodes (22): @playwright/test, @usebruno/cli, description, devDependencies, @playwright/test@1.66.1, @usebruno/cli@4.4.0, name, overrides (+14 more)

### Community 16 - "environment"
Cohesion: 0.06
Nodes (32): NESTOR_IA_CHIFFREMENT_CLE, NESTOR_IA_DECONZ_CLE, NESTOR_IA_DECONZ_URL, NESTOR_IA_DISTANT_CERTIFICAT, NESTOR_IA_DISTANT_URL, NESTOR_IA_FREEBOX_URL, NESTOR_IA_HUB_ID, NESTOR_IA_POS_LONG_LAT (+24 more)

### Community 17 - "mesure_latence_domoticz.py"
Cohesion: 0.16
Nodes (8): appel(), etat(), main(), commander(), main(), p95(), hote_local(), _hote_local()

### Community 18 - "updates"
Cohesion: 0.07
Nodes (26): update-types, update-types, prefix, update-types, update-types, actions-mineures, cloud-mineures, docker-mineures (+18 more)

### Community 19 - "Invariants and decisions"
Cohesion: 0.15
Nodes (13): API locale, Assumptions, Commande en ligne, Component and state flows, Conception technique de l'epic E02 : Tydom natif, Context and inherited spine, Data schema and migrations, Open questions (+5 more)

### Community 20 - "Parameters"
Cohesion: 0.18
Nodes (11): Description, Type, Description, Type, Parameters, DemandeCertificat, EndpointIoT, RetoursConnexion (+3 more)

### Community 21 - "context.Context"
Cohesion: 0.14
Nodes (14): vueEquipement, Constats dans l'existant, versDeconz(), copie(), attente, identiteLumiere, incertitude, preuveReprise (+6 more)

### Community 22 - "Conception technique de l'epic E03 : scénarios, mode et présence"
Cohesion: 0.04
Nodes (47): AD-10 — Un paquet `scenarios`, un seul chemin de commande, AD-11 — Un déclenchement part une fois, jamais en rattrapage, AD-12 — Un scénario agit, puis laisse la main, AD-13 — La vérification de 3 h se fie au dernier état connu, AD-14 — Un administrateur désactive un scénario sans mise à jour, AD-15 — L'exécution se mesure dans le journal, AD-16 — Sans heure sûre, seule la présence compte, AD-17 — Domoticz cède l'éclairage, et lui seul (+39 more)

### Community 23 - ".Executer"
Cohesion: 0.26
Nodes (20): Code Map, etatDe(), TestAllumerLumiere(), TestNiveauMemorise(), attendrePutDeconz(), controlerDeconz(), journalDeconz(), TestDeconzAjoutAChaud() (+12 more)

### Community 24 - "Client"
Cohesion: 0.14
Nodes (11): code(), Nouveau(), TestAutorisationEtReleve(), TestCertificats(), ValiderURL(), Source, source, Acces (+3 more)

### Community 25 - "Adaptateur"
Cohesion: 0.12
Nodes (20): MemeValeur(), adresseLibre(), attendreQue(), demarrerBroker(), equipementReel(), TestAbonnementNonConfirme(), TestAccusePosterieurALEnvoi(), TestCoupureEtRetourDuBroker() (+12 more)

### Community 26 - "Adaptateur"
Cohesion: 0.24
Nodes (4): Nouveau(), Adaptateur, durees, Options

### Community 27 - "lancer"
Cohesion: 0.13
Nodes (29): configurerDistant(), demarrerDistant(), preparerDistant(), delaiArret(), drapeaux(), emettreJeton(), env(), lancer() (+21 more)

### Community 28 - "Le hub pilote les volets et le chauffage par la box Tydom"
Cohesion: 0.10
Nodes (18): Boundaries, Description, Done when, Invariants, Le hub pilote les volets et le chauffage par la box Tydom, Notes, OKRs, Outcome (+10 more)

### Community 29 - "Outputs"
Cohesion: 0.14
Nodes (14): Value, Description, Value, Value, Value, Value, Outputs, AdresseApi (+6 more)

### Community 30 - "Properties"
Cohesion: 0.11
Nodes (18): DeletionPolicy, Properties, Type, UpdateReplacePolicy, Properties, Type, Properties, Type (+10 more)

### Community 31 - "Registre"
Cohesion: 0.27
Nodes (9): Alerte, Cible, Registre, meme(), TestElagage(), TestUneAlerteParCondition(), Surveiller(), TestHorlogeNonSynchronisee() (+1 more)

### Community 32 - "Liaison"
Cohesion: 0.15
Nodes (5): Nouvelle(), SujetCommandes(), SujetReponses(), Liaison, Options

### Community 33 - "nouvelleMaison"
Cohesion: 0.27
Nodes (13): nouvelleMaison(), TestAnneeEntiere(), TestChangementDHeure(), TestDecalageSoiree(), TestEtePasDeRetourEnArriereScene2bLua(), TestHorlogeNonSynchronisee(), TestJourneeAussitotScene2aLua(), TestJoursDeReposJoursFeriesAPILua() (+5 more)

### Community 34 - "Properties"
Cohesion: 0.12
Nodes (17): Properties, Authorizers, Cognito, IdentitySource, JwtConfiguration, Properties, Type, ThrottlingBurstLimit (+9 more)

### Community 35 - "environment"
Cohesion: 0.10
Nodes (25): CI, NESTOR_IA_BIN, NESTOR_IA_BROKER, NESTOR_IA_CHIFFREMENT_CLE, NESTOR_IA_CONFIG, NESTOR_IA_DECONZ_URL, NESTOR_IA_DISTANT_AUTORITE, NESTOR_IA_DISTANT_CERTIFICAT (+17 more)

### Community 36 - "time.Duration"
Cohesion: 0.18
Nodes (13): attendreArret(), env(), fauxNas(), simulateurZ2M(), Nouveau(), arrondi(), borne(), Demarrer() (+5 more)

### Community 37 - "Calendrier"
Cohesion: 0.27
Nodes (10): lirePhase(), lireSoiree(), TestPhasesDuDepot(), calendrierMaison(), h(), fichierPhases, phaseYAML, Calendrier (+2 more)

### Community 38 - "Budget"
Cohesion: 0.11
Nodes (18): BudgetLimit, BudgetName, BudgetType, CostFilters, Properties, TimeUnit, Type, Amount (+10 more)

### Community 39 - "Properties"
Cohesion: 0.11
Nodes (18): Properties, AccessTokenValidity, AllowedOAuthFlows, AllowedOAuthFlowsUserPoolClient, AllowedOAuthScopes, CallbackURLs, ClientName, EnableTokenRevocation (+10 more)

### Community 40 - "Properties"
Cohesion: 0.24
Nodes (14): Properties, LogGroup, Properties, Architectures, CodeUri, FunctionName, Handler, LoggingConfig (+6 more)

### Community 41 - "Décision"
Cohesion: 0.11
Nodes (18): ADR-0005 : Jetons d'identité émis et vérifiés par le hub, Alternatives, Appairage (une fois par téléphone), Articulation avec Cognito et AWS (ADR-0004), Clé du hub, Conséquences, Contexte, Décision (+10 more)

### Community 42 - "Modèle de données"
Cohesion: 0.10
Nodes (20): Adresses, Disponibilité, Fichiers du volume de données, Groupes (`groupes.yaml`), Hors inventaire, Identifiants, Mesure de pièce, Mesures déclarées (`mesures.yaml`) (+12 more)

### Community 43 - "steps"
Cohesion: 0.38
Nodes (13): steps, steps, steps, steps, steps, steps, id, if (+5 more)

### Community 44 - "supervision/supervision_test.go"
Cohesion: 0.23
Nodes (13): Nouveau(), maillage(), nouveauBanc(), TestBouton(), TestCapteurInjoignableZigbeeHealthLua(), TestCapteurMuet(), TestDemandeDeReleve(), TestLumiereHorsReseau() (+5 more)

### Community 45 - "Charger"
Cohesion: 0.21
Nodes (15): ecrire(), ecrireGroupes(), ecrireMesures(), TestConfigurationInvalide(), TestEmpreinte(), groupe(), TestGroupesFichierObligatoire(), TestGroupesImbriques() (+7 more)

### Community 46 - "Entree"
Cohesion: 0.08
Nodes (29): vueResultat, Codebase grounding, Boundaries & Constraints, Code Map, Implementation Notes, Intent, Tasks & Acceptance, Verification (+21 more)

### Community 47 - "Statement"
Cohesion: 0.28
Nodes (9): Statement, PolicyDocument, Statement, Version, PolicyDocument, Action, Effect, Principal (+1 more)

### Community 48 - "Moteur"
Cohesion: 0.23
Nodes (5): instant(), Nouveau(), PhaseDuCycle, Moteur, Options

### Community 49 - "nouveauBanc"
Cohesion: 0.30
Nodes (6): nouveauBanc(), TestCertificatEtReglages(), TestRestauration(), TestSauvegardeEnEchec(), TestSauvegardeQuotidienne(), banc

### Community 50 - "Adaptateur"
Cohesion: 0.26
Nodes (17): Charger(), ligne(), lire(), nomsProtocoles(), TestConfigurationsDuDepot(), TestFichierAbsent(), verifierIdentite(), chargerGroupes() (+9 more)

### Community 51 - "Journal"
Cohesion: 0.37
Nodes (12): attendreGroupeDisponible(), commanderGroupe(), couper(), resultats(), TestCommandeDeGroupe(), TestEtatDeGroupe(), TestLumiereCoupeeAuMur(), TestMembreEnEchec() (+4 more)

### Community 52 - "Type"
Cohesion: 0.16
Nodes (10): lireAdresse(), protocole(), equipement(), CapacitesDe(), TestCapacitesParType(), capteur(), deLaBox(), Protocole (+2 more)

### Community 53 - "Statut"
Cohesion: 0.07
Nodes (23): Supervision, Surveillance, Boundaries & Constraints, Code Map, Design Notes, Implementation Notes, Intent, Plan Change Log (+15 more)

### Community 54 - "Moniteur"
Cohesion: 0.16
Nodes (13): presenceDe(), alerte(), instant(), majeure(), nouveau(), TestAlertes(), TestPlayer(), TestPresence() (+5 more)

### Community 55 - "jobs"
Cohesion: 0.13
Nodes (16): defaults, name, runs-on, run, jobs, cloud, qualite, tests (+8 more)

### Community 56 - "Emetteur"
Cohesion: 0.14
Nodes (21): chargerOuCreerCle(), demarrer(), envOu(), portLibre(), Charger(), Generer(), KIDDe(), poser() (+13 more)

### Community 57 - "Properties"
Cohesion: 0.14
Nodes (14): email, email_verified, username, Condition, Properties, Type, AttributeMapping, ProviderDetails (+6 more)

### Community 58 - "API locale du hub"
Cohesion: 0.11
Nodes (18): API distante (AWS), API locale du hub, Chauffage, Commander, Configuration (écran technique), Entrée du journal, Erreurs, Groupes (+10 more)

### Community 59 - "time.Time"
Cohesion: 0.07
Nodes (28): TestTopologieReelleComplete(), deRepos(), JoursFeries(), paques(), TestJoursFeriesJoursFeriesAPILua(), meilleursLiens(), prochain(), suivieDe() (+20 more)

### Community 60 - "zigbee"
Cohesion: 0.14
Nodes (13): raspberryPi, disquePct, memoirePct, processeurPct, temperatureC, sauvegarde, heureUtc, zigbee (+5 more)

### Community 61 - "Properties"
Cohesion: 0.11
Nodes (18): AllowAdminCreateUserOnly, DeletionPolicy, Properties, Type, UpdateReplacePolicy, PreSignUp, AdminCreateUserConfig, AutoVerifiedAttributes (+10 more)

### Community 62 - "Policies"
Cohesion: 0.16
Nodes (15): Version, MinimumLength, RequireLowercase, RequireNumbers, RequireUppercase, PasswordPolicy, PolicyName, AssumeRolePolicyDocument (+7 more)

### Community 63 - "NestorIA : architecture cible"
Cohesion: 0.14
Nodes (14): 10. Feuille de route, 11. Thématiques à approfondir (entrées BMAD), 12. Questions ouvertes, 1. Résumé et recommandation, 2. Existant et problèmes, 3. Exigences et principes, 4. Solution cible, 5. Langages (+6 more)

### Community 64 - "env"
Cohesion: 0.13
Nodes (16): env, AWS_REGION, COURRIEL_ALERTES, DEMANDE_CERTIFICAT, EMPREINTE, FORCER, GOOGLE_CLIENT, GOOGLE_SECRET (+8 more)

### Community 65 - "zigbee"
Cohesion: 0.14
Nodes (13): raspberryPi, disquePct, memoirePct, processeurPct, temperatureC, sauvegarde, heureUtc, zigbee (+5 more)

### Community 66 - "Instantane"
Cohesion: 0.24
Nodes (6): pilote, nouveauThermostat(), TestThermostatReprise(), Instantane, maison, thermostat

### Community 67 - "Story 2 : piloter des groupes"
Cohesion: 0.15
Nodes (13): AD-18 — Une prise qui alimente une lumière est une `lumiere_switch` [ADOPTED], AD-19 — État calculé à la lecture, sur les équipements disponibles, AD-20 — Une commande par équipement final, toutes en même temps, AD-21 — Lumière coupée au mur : signalée, pas en échec [ADOPTED], AD-22 — `commandeId` rattache les membres au groupe, API, Commande d'un groupe, Décisions (+5 more)

### Community 68 - "Décisions"
Cohesion: 0.15
Nodes (13): AD-32 — Une santé commune, lue par la passerelle, AD-33 — Pas d'alertes en cascade, AD-34 — Une route pour les deux cartes, le maillage en option, AD-35 — Raspberry Pi lu sans privilège, AD-36 — NAS suivi par la Freebox, AD-37 — Sauvegarde poussée par WebDAV [ADOPTED], AD-38 — Archive chiffrée, sans la clé des jetons, AD-39 — Statuts, mesures et alertes : une forme, plusieurs producteurs (+5 more)

### Community 69 - "story-commander-une-lumiere-a-distance-plan.md"
Cohesion: 0.17
Nodes (11): Boundaries & Constraints, Code Map, Design Notes, I/O & Edge-Case Matrix, Implementation Notes, Intent, Plan Change Log, Review Triage Log (+3 more)

### Community 70 - "Equipement"
Cohesion: 0.08
Nodes (24): attendre(), demarrerPasserelles(), servirJusquALArret(), lirePeriodeFreebox(), Nouveau(), deconzSeuls(), TestReleveReel(), TestRestaurer() (+16 more)

### Community 71 - "soleil.go"
Cohesion: 0.31
Nodes (13): Code Map, lirePosition(), LirePosition(), coucher(), deg(), demiJour(), dureeDuJour(), leverSoleil() (+5 more)

### Community 72 - "Cle"
Cohesion: 0.22
Nodes (10): lireCle(), Preparer(), TestPreparerGardeLaCle(), archiver(), extraire(), Generer(), TestChiffrement(), LireAcces() (+2 more)

### Community 73 - "Inconnu"
Cohesion: 0.22
Nodes (11): Pilote, AD-1 — Une passerelle, un adaptateur, Story seam contracts, demarrerSupervision(), Nouveau(), TestAiguillageParProtocole(), TestProtocoleSansAdaptateur(), Inconnu (+3 more)

### Community 74 - "plan-1-5-corrections-revue.md"
Cohesion: 0.17
Nodes (11): Boundaries & Constraints, Code Map, Design Notes, I/O & Edge-Case Matrix, Implementation Notes, Intent, Plan Change Log, Review Triage Log (+3 more)

### Community 75 - "story-piloter-des-groupes-natifs-plan.md"
Cohesion: 0.09
Nodes (21): equipementId, groupeId, marche, niveau, seulementAllumees, ete, hiver, heure (+13 more)

### Community 76 - "nestor-ia-tydom-tls/main_test.go"
Cohesion: 0.36
Nodes (5): premiereErreur(), succesDeconz(), TestCleMasquee(), client, erreurDeconz

### Community 77 - "Equipement"
Cohesion: 0.27
Nodes (12): Design Notes, DepuisZ2M(), commande(), eq(), TestCapacitesHorsEquipementIgnorees(), TestCapteurClimatDevicesTempHumidityLua(), TestMarche(), TestNiveauAllerRetour() (+4 more)

### Community 78 - "equipements"
Cohesion: 0.15
Nodes (12): endpoint, nom, uniqueid, equipements, adresse, alias, id, murale (+4 more)

### Community 79 - "NestorIA : cahier des besoins (PRD)"
Cohesion: 0.18
Nodes (11): Carte des epics, Décisions reportées et risques, Invariants, Matrice des capacités, NestorIA : cahier des besoins (PRD), Noms partagés et interfaces, OKR, Parcours (+3 more)

### Community 80 - "Les administrateurs pilotent la maison de l'extérieur, sans port ouvert"
Cohesion: 0.18
Nodes (11): Boundaries, Description, Done when, Invariants, Les administrateurs pilotent la maison de l'extérieur, sans port ouvert, Notes, OKRs, Outcome (+3 more)

### Community 81 - "Mesure"
Cohesion: 0.12
Nodes (14): Machine, Sauvegarde, Nouveau(), pourcent(), ecrire(), releveur(), TestMesures(), TestSeuils() (+6 more)

### Community 82 - "La maison suit la journée, le mode et la présence"
Cohesion: 0.17
Nodes (11): Boundaries, Description, Done when, Invariants, La maison suit la journée, le mode et la présence, Notes, OKRs, Outcome (+3 more)

### Community 83 - "Conception technique de l'epic E01 : socle du hub"
Cohesion: 0.18
Nodes (11): Assumptions, Codebase grounding, Component and state flows, Conception technique de l'epic E01 : socle du hub, Context and inherited spine, Data schema and migrations, Open questions, Spine impact and deferred (+3 more)

### Community 84 - "Le hub pilote en local des équipements simulés et la Freebox"
Cohesion: 0.18
Nodes (11): Boundaries, Description, Done when, Invariants, Le hub pilote en local des équipements simulés et la Freebox, Notes, OKRs, Outcome (+3 more)

### Community 85 - "equipements"
Cohesion: 0.17
Nodes (11): endpoint, uniqueid, equipements, adresse, alias, id, murale, nom (+3 more)

### Community 86 - "phases"
Cohesion: 0.18
Nodes (10): ete, hiver, fuseau, phases, cle, coucher, ete, ouvre (+2 more)

### Community 87 - "services"
Cohesion: 0.18
Nodes (11): source, target, depends_on, image, ports, configs, image, networks (+3 more)

### Community 88 - "phases"
Cohesion: 0.18
Nodes (10): ete, hiver, fuseau, phases, cle, coucher, ete, ouvre (+2 more)

### Community 89 - "NestorIA remplace Domoticz sans regret"
Cohesion: 0.20
Nodes (10): Boundaries, Capabilities, Description, Done when, Invariants, NestorIA remplace Domoticz sans regret, Notes, OKRs (+2 more)

### Community 90 - "Invariants and decisions"
Cohesion: 0.20
Nodes (10): AD-10 — Adaptateur deCONZ isolé, retirable d'un bloc [ADOPTED], AD-2 — Adresse deCONZ sans cluster, AD-3 — Accusé par le flux d'événements, AD-4 — Flux coupé, équipements injoignables, AD-5 — deCONZ en lecture et état seulement, AD-6 — Clé deCONZ jamais visible, AD-7 — Une image de production, une image de test [ADOPTED], AD-8 — Pile du Pi réduite au hub [ADOPTED] (+2 more)

### Community 91 - "Décisions"
Cohesion: 0.20
Nodes (10): AD-23 — Présence lue sur les associations Wi-Fi, AD-24 — Deux relevés complets pour Absents, un seul pour Présents, AD-25 — Adresses des téléphones hors du dépôt, AD-26 — Jeton Freebox chiffré, clé dans Portainer, AD-27 — États conservés dans un fichier, jamais bloquant, AD-28 — Une alerte par condition, AD-29 — HTTPS local, certificat vérifié, AD-30 — Le Player seul, pas la TV [ADOPTED] (+2 more)

### Community 92 - "Story 3 : présence, Freebox et alertes"
Cohesion: 0.20
Nodes (10): API, Constats dans l'existant, Déploiement, Lecture de la Freebox, Modèle de données, Passage en Absents, Recette sur le Pi, Sans décision à prendre (+2 more)

### Community 93 - "servir"
Cohesion: 0.27
Nodes (7): configurerSauvegarde(), empreinte(), fermer(), lireEmpreinte(), Nouveau(), Acces, NAS

### Community 94 - "Box"
Cohesion: 0.16
Nodes (9): ecrire(), meta(), morceaux(), Appel, Box, ReglagesThermostat, ReglagesVolet, thermostat (+1 more)

### Community 95 - "net/http.Request"
Cohesion: 0.25
Nodes (11): executer(), adresseLibre(), configuration(), ecrireConfiguration(), phasesTest(), TestArretPendantUneCommande(), TestDelaiAccuseInvalide(), TestDemarrageDeconzSansMQTT() (+3 more)

### Community 96 - "CreerFournisseur"
Cohesion: 0.20
Nodes (10): AllowedValues, Default, Description, Type, Default, Description, Type, Parameters (+2 more)

### Community 97 - "publication"
Cohesion: 0.22
Nodes (10): permissions, publication, permissions, contents, id-token, if, name, needs (+2 more)

### Community 98 - "forcer"
Cohesion: 0.20
Nodes (10): default, description, type, forcer, on, pull_request, push, workflow_dispatch (+2 more)

### Community 99 - "AGENTS.md"
Cohesion: 0.22
Nodes (8): Conventions that differ from defaults, Diagrammes et analyse de code, Known pitfalls, NestorIA, Policy, Running and verifying, Vérification de conception dans les stories, Where things are

### Community 100 - "Story 4 : supervision, cartes Zigbee, Raspberry Pi et NAS"
Cohesion: 0.22
Nodes (9): API, Constats dans l'existant, Contrôle Zigbee, Déploiement, Modèle de données, Recette sur le Pi, Règles d'alerte, Story 4 : supervision, cartes Zigbee, Raspberry Pi et NAS (+1 more)

### Community 101 - "Box"
Cohesion: 0.12
Nodes (16): equipementId, marche, niveau, heure, phase, presence, scenarios, actions (+8 more)

### Community 102 - "amorce.yaml"
Cohesion: 0.22
Nodes (8): AWSTemplateFormatVersion, Conditions, CreerFournisseur, Description, Outputs, RoleDeDeploiement, Description, Value

### Community 103 - "deconz"
Cohesion: 0.22
Nodes (9): cap_drop, command, environment, image, networks, read_only, security_opt, NESTOR_IA_DECONZ_CLE (+1 more)

### Community 104 - "Commander une lumière à distance"
Cohesion: 0.09
Nodes (18): Commander une lumière à distance, Description, Invariants & Boundaries, Notes, References, Requirements, Verification, ADR-0004 : Hub local + AWS comme plan de contrôle (+10 more)

### Community 105 - "time.Time"
Cohesion: 0.12
Nodes (16): AD-10 — Supervision commune, dans les deux ordres de build, AD-11 — Box traitée comme non sûre, AD-12 — Lire la vraie box avant de la commander, AD-13 — Le hors gel est une consigne de 5 °C, AD-15 — Seules des valeurs plausibles et à jour, AD-16 — Thermostat supervisé comme un capteur climat, AD-1 — Adaptateur natif, essayé d'abord sur la vraie box, AD-2 — Chiffrement ancien enfermé dans un relais (+8 more)

### Community 106 - "Connaître la présence et la connexion par la Freebox"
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

### Community 112 - "tydom/tydom_test.go"
Cohesion: 0.22
Nodes (11): demande, AD-14 — Demande visible jusqu'à la confirmation, API et modèle, Ce qui existe, Ce qui reste hors de cette story, Construction en deux lots, Déroulé d'une commande, Recette du chauffage (+3 more)

### Community 113 - "Statut"
Cohesion: 0.27
Nodes (10): lireHeure(), lireConditions(), lireDeclencheur(), verifierPhase(), verifierPresence(), actionYAML, conditionsYAML, declencheurYAML (+2 more)

### Community 114 - "Properties"
Cohesion: 0.15
Nodes (13): Properties, Type, Properties, Type, Action, PolicyName, Principal, SourceArn (+5 more)

### Community 115 - "groupes"
Cohesion: 0.25
Nodes (7): groupes, alias, famille, id, membres, nom, pieceId

### Community 116 - "api/api_test.go"
Cohesion: 0.06
Nodes (34): Handler, refus, main(), main(), auteur(), Canal, lire(), millisecondes() (+26 more)

### Community 117 - "Properties"
Cohesion: 0.11
Nodes (18): Properties, ServerSideEncryptionConfiguration, Rules, LogFilePrefix, BucketEncryption, BucketName, LifecycleConfiguration, LoggingConfiguration (+10 more)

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

### Community 124 - "ADR-0003 : Signal bidirectionnel via signal-cli sur AWS"
Cohesion: 0.40
Nodes (5): ADR-0003 : Signal bidirectionnel via signal-cli sur AWS, Alternatives, Conséquences, Contexte, Décision

### Community 125 - "Piloter des groupes natifs"
Cohesion: 0.29
Nodes (6): Description, Invariants & Boundaries, Piloter des groupes natifs, References, Requirements, Verification

### Community 126 - ".commanderGroupe"
Cohesion: 0.15
Nodes (14): demandeCommande, vueGroupe, Codebase grounding, lireDemande(), repondreRefus(), CalculerEtatGroupe(), etatBinaire(), etatEntier() (+6 more)

### Community 127 - "Artefacts"
Cohesion: 0.50
Nodes (4): DeletionPolicy, Type, UpdateReplacePolicy, Artefacts

### Community 128 - "Statement"
Cohesion: 0.36
Nodes (8): Statement, Statement, Action, Condition, Effect, Principal, Resource, Sid

### Community 129 - "docker-compose.e2e.yml"
Cohesion: 0.40
Nodes (4): configs, mosquitto, content, networks

### Community 130 - "freebox"
Cohesion: 0.29
Nodes (7): cap_drop, command, image, networks, read_only, security_opt, freebox

### Community 131 - "tests"
Cohesion: 0.29
Nodes (7): tests, command, depends_on, image, networks, volumes, working_dir

### Community 132 - "connecter"
Cohesion: 0.11
Nodes (18): NormaliserIdentifiant(), Decrire(), propre(), texte(), aleatoire(), connecter(), repondreDefi(), lancerRelais() (+10 more)

### Community 133 - "pieces"
Cohesion: 0.33
Nodes (5): pieces, alias, id, nom, ordre

### Community 134 - "Resources"
Cohesion: 0.22
Nodes (10): Properties, Type, Properties, Type, Bucket, ManagedPolicyName, PolicyDocument, Resources (+2 more)

### Community 135 - "ADR-0002 : Zigbee2MQTT, bascule en une fois sur la ConBee III"
Cohesion: 0.33
Nodes (6): ADR-0002 : Zigbee2MQTT, bascule en une fois sur la ConBee III, Alternatives, Conséquences, Contexte, Décision, Plan de migration

### Community 136 - "demarrerTydom"
Cohesion: 0.18
Nodes (10): enOctets(), repondre(), TestAutoriserTydom(), fausseTydom(), demarrerTydom(), Reglages, Nouvelle(), TestDecrire() (+2 more)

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

### Community 141 - "Restaurer"
Cohesion: 0.19
Nodes (8): plusRecente(), Restaurer(), echeance(), nomJour(), nomMois(), EcrireAtomique(), Bilan, Sauvegarde

### Community 142 - "TestModeRefus"
Cohesion: 0.19
Nodes (12): Review Triage Log, TestAide(), commanderDeconzEnFond(), appelerBrut(), verifierContrat(), choisir(), remettre(), statut() (+4 more)

### Community 143 - "Properties"
Cohesion: 0.40
Nodes (5): Properties, Type, CertificateSigningRequest, Status, CertificatHub

### Community 144 - "Resources"
Cohesion: 0.11
Nodes (20): Type, DependsOn, Type, Type, Properties, Type, Properties, Type (+12 more)

### Community 145 - "arch-epic-socle-du-hub.md"
Cohesion: 0.17
Nodes (3): deploy/, Architecture Decision Records, parcours.sh script

### Community 146 - "ADR-0007 : connexion native à la box Tydom, chiffrement ancien isolé dans un relais"
Cohesion: 0.40
Nodes (5): ADR-0007 : connexion native à la box Tydom, chiffrement ancien isolé dans un relais, Alternatives, Conséquences, Contexte, Décision

### Community 147 - "story-piloter-les-vrais-equipements-zigbee-par-deconz-plan.md"
Cohesion: 0.15
Nodes (12): Boundaries & Constraints, Code Map, I/O & Edge-Case Matrix, Implementation Notes, Intent, Plan Change Log, Review Triage Log, Tasks & Acceptance (+4 more)

### Community 148 - "story-piloter-le-chauffage-par-tydom-plan.md"
Cohesion: 0.20
Nodes (9): Boundaries & Constraints, Code Map, I/O & Edge-Case Matrix, Implementation Notes, Intent, Plan Change Log, Review Triage Log, Verification (+1 more)

### Community 149 - "tydom"
Cohesion: 0.15
Nodes (13): subnet, config, internal, ipam, ipv4_address, nestor-ia, tydom, cap_drop (+5 more)

### Community 150 - "mesures"
Cohesion: 0.40
Nodes (4): mesures, cle, nom, nomFreebox

### Community 151 - "story-piloter-des-groupes-natifs-plan.md"
Cohesion: 0.18
Nodes (10): Boundaries & Constraints, Code Map, I/O & Edge-Case Matrix, Implementation Notes, Intent, Plan Change Log, Review Triage Log, Tasks & Acceptance (+2 more)

### Community 154 - "Piloter le chauffage par Tydom"
Cohesion: 0.15
Nodes (24): fichiersConfig(), optionsSauvegarde(), demarrerSurveillance(), enregistrerEtats(), etatsConserves(), TestEtatsConserves(), TestPositionMemoriseeConservee(), Nouveau() (+16 more)

### Community 165 - "story-fiabiliser-le-pilotage-local-du-hub-plan.md"
Cohesion: 0.20
Nodes (9): Boundaries & Constraints, Code Map, I/O & Edge-Case Matrix, Implementation Notes, Intent, Plan Change Log, Tasks & Acceptance, Verification (+1 more)

### Community 166 - "nas"
Cohesion: 0.29
Nodes (7): cap_drop, command, image, networks, read_only, security_opt, nas

### Community 167 - "story-se-connecter-avec-son-compte-google-plan.md"
Cohesion: 0.17
Nodes (11): Boundaries & Constraints, Code Map, Design Notes, I/O & Edge-Case Matrix, Implementation Notes, Intent, Plan Change Log, Review Triage Log (+3 more)

### Community 168 - "arch-epic-scenarios-mode-presence.md"
Cohesion: 0.25
Nodes (7): Connaître la phase de la journée et le mode du domicile, Description, Invariants & Boundaries, Notes, References, Requirements, Verification

### Community 169 - "EnregistrerProtocole"
Cohesion: 0.17
Nodes (15): Implementation Notes, enregistrerProtocoles(), main(), TestMain(), main(), EnregistrerProtocole(), TestMain(), TestRegistreDesProtocoles() (+7 more)

### Community 170 - "AWS"
Cohesion: 0.18
Nodes (9): Tasks & Acceptance, Tasks & Acceptance, Arborescence, Hors périmètre de la story 1.1, Hub NestorIA, Lancer en local, Règles de développement (toutes les stories), Tests (+1 more)

### Community 171 - "story-piloter-le-chauffage-par-tydom-plan.md"
Cohesion: 0.20
Nodes (9): Code Map, Design Notes, I/O & Edge-Case Matrix, Implementation Notes, Intent, Plan Change Log, Review Triage Log, Verification (+1 more)

### Community 172 - "Declencheur"
Cohesion: 0.27
Nodes (3): Declencheur, Lever, Calendrier

### Community 173 - "ADR-0001 : Go pour le hub et les services cloud"
Cohesion: 0.40
Nodes (5): ADR-0001 : Go pour le hub et les services cloud, Alternatives, Conséquences, Contexte, Décision

### Community 174 - "Inventaire de parité Domoticz"
Cohesion: 0.22
Nodes (8): Groupes (5), Hors équipements, Inventaire de parité Domoticz, Paramètres actuels des scénarios, Règles et scénarios à reproduire (32 scripts dzVents), Trois catégories, Équipements (22), État et supervision

### Community 175 - "Décisions"
Cohesion: 0.25
Nodes (8): AD-11 — Arrêt dans l'ordre, commandes comprises, AD-12 — Connexion MQTT : même règle que deCONZ (AD-4), AD-13 — Accusé postérieur à l'envoi, AD-14 — Journal contrôlé avant la commande [ADOPTED], AD-15 — Journal borné et réparé à l'ouverture, AD-16 — Tolérance d'horloge sur l'émission seulement, AD-17 — Clé des jetons écrite puis mise en place, Décisions

### Community 176 - "Se connecter avec son compte Google"
Cohesion: 0.25
Nodes (7): Description, Invariants & Boundaries, Notes, References, Requirements, Se connecter avec son compte Google, Verification

### Community 177 - "Story 6 : fiabiliser le pilotage local"
Cohesion: 0.29
Nodes (7): API, Commande et arrêt, Constats dans le code livré, Déploiement, Modèle de données, Sans décision à prendre, Story 6 : fiabiliser le pilotage local

### Community 178 - "Generer"
Cohesion: 0.25
Nodes (7): Description, Invariants & Boundaries, Notes, References, Requirements, Verification, Éclairer la maison selon la phase et la présence

### Community 179 - "NestorIA"
Cohesion: 0.50
Nodes (4): Arborescence, Documentation, NestorIA, Nommage

### Community 180 - "Deploiement"
Cohesion: 0.33
Nodes (6): config, ignore_checks, Metadata, Type, cfn-lint, Deploiement

### Community 182 - "distant.yaml"
Cohesion: 0.33
Nodes (5): AWSTemplateFormatVersion, Conditions, GoogleActif, Description, Transform

### Community 183 - "ADR-0013 : Connexion Google par Cognito, comptes rattachés à l'avance"
Cohesion: 0.33
Nodes (6): ADR-0013 : Connexion Google par Cognito, comptes rattachés à l'avance, Alternatives, Conséquences, Contexte, Décision, Références

### Community 184 - "PublicAccessBlockConfiguration"
Cohesion: 0.40
Nodes (5): PublicAccessBlockConfiguration, BlockPublicAcls, BlockPublicPolicy, IgnorePublicAcls, RestrictPublicBuckets

### Community 185 - "Variables"
Cohesion: 0.40
Nodes (5): Variables, Environment, GROUPE, HUB_ID, IOT_ENDPOINT

### Community 186 - "GoogleSecret"
Cohesion: 0.40
Nodes (5): Default, Description, NoEcho, Type, GoogleSecret

### Community 187 - "e2e"
Cohesion: 0.40
Nodes (5): if, name, needs, runs-on, e2e

### Community 188 - "sync.Mutex"
Cohesion: 0.31
Nodes (3): proche(), attente, volet

### Community 189 - "CourrielAlertes"
Cohesion: 0.50
Nodes (4): Description, NoEcho, Type, CourrielAlertes

### Community 190 - "GoogleClient"
Cohesion: 0.50
Nodes (4): Default, Description, Type, GoogleClient

### Community 191 - "HubId"
Cohesion: 0.50
Nodes (4): AllowedPattern, Default, Type, HubId

### Community 192 - "Limite"
Cohesion: 0.50
Nodes (4): Default, Description, Type, Limite

### Community 193 - "AdresseHub"
Cohesion: 0.67
Nodes (3): Description, Value, AdresseHub

### Community 194 - "Empreinte"
Cohesion: 0.67
Nodes (3): Description, Type, Empreinte

### Community 195 - "Google"
Cohesion: 0.67
Nodes (3): Description, Value, Google

### Community 196 - "demarrerTydom"
Cohesion: 0.25
Nodes (7): Boundaries & Constraints, Design Notes, Implementation Notes, Intent, Review Triage Log, Tasks & Acceptance, Vérification de conception

### Community 197 - "Hub NestorIA"
Cohesion: 0.25
Nodes (7): Description, Invariants & Boundaries, Notes, Piloter le chauffage par Tydom, References, Requirements, Verification

### Community 198 - "lireEtats"
Cohesion: 0.29
Nodes (7): borner(), lireEtats(), lireNoms(), nombre(), ValiderAdresse(), etatEndpoint, nomEndpoint

### Community 200 - "Piece"
Cohesion: 0.67
Nodes (3): vueMesure, vuePiece, Piece

### Community 201 - "ADR-0011 : Scénarios déclarés dans la configuration, repris à Domoticz story par story"
Cohesion: 0.33
Nodes (6): ADR-0011 : Scénarios déclarés dans la configuration, repris à Domoticz story par story, Alternatives, Conséquences, Contexte, Décision, Références

### Community 202 - "nestor-ia-tydom-tls/main_test.go"
Cohesion: 0.27
Nodes (9): configuration(), lireArguments(), main(), relayer(), goCmd(), suffixe(), TestArguments(), TestDependances() (+1 more)

### Community 203 - "ADR-0006 : pilotage transitoire des équipements Zigbee par l'API REST de deCONZ"
Cohesion: 0.40
Nodes (5): ADR-0006 : pilotage transitoire des équipements Zigbee par l'API REST de deCONZ, Alternatives, Conséquences, Contexte, Décision

### Community 204 - "net/http.ResponseWriter"
Cohesion: 0.19
Nodes (11): TestCommandesFreebox(), fausseFreebox(), ecrire(), erreur(), aleatoire(), Nouvelle(), refus(), repondre() (+3 more)

## Knowledge Gaps
- **2 isolated node(s):** `github.com/vzwingma/NestorIA/composants/cloud`, `github.com/vzwingma/NestorIA/composants/hub`
  These have ≤1 connection - possible missing edges or undocumented components. (Counts symbols only; 1213 node(s) total have ≤1 connection when file, concept and rationale nodes are included.)
- **14 thin communities (<3 nodes) omitted from report** — run `graphify query` to explore isolated nodes.

## Suggested Questions
_Questions this graph is uniquely positioned to answer:_

- **Why does `Conception technique de l'epic E01 : socle du hub` connect `Conception technique de l'epic E01 : socle du hub` to `Story 2 : piloter des groupes`, `Inconnu`, `Invariants and decisions`, `Story 3 : présence, Freebox et alertes`, `Story 4 : supervision, cartes Zigbee, Raspberry Pi et NAS`, `arch-epic-socle-du-hub.md`, `Story 6 : fiabiliser le pilotage local`?**
  _High betweenness centrality (0.057) - this node is a cross-community bridge._
- **What connects `github.com/vzwingma/NestorIA/composants/cloud`, `github.com/vzwingma/NestorIA/composants/hub` to the rest of the system?**
  _2 weakly-connected nodes found - possible documentation gaps or missing edges._
- **Should `harnais_test.go` be split into smaller, more focused modules?**
  _Cohesion score 0.07796787253493535 - nodes in this community are weakly interconnected._
- **Why does `services` connect `services` to `deconz`, `aws`, `sim`, `docker-compose.e2e.yml`, `freebox`, `tests`, `tydom`, `nas`?**
  _High betweenness centrality (0.050) - this node is a cross-community bridge._
- **Should `monter` be split into smaller, more focused modules?**
  _Cohesion score 0.09740259740259741 - nodes in this community are weakly interconnected._
- **Why does `Conception technique de l'epic E05 : accès distant` connect `Conception technique de l'epic E05 : accès distant` to `.commanderGroupe`, `arch-epic-socle-du-hub.md`?**
  _High betweenness centrality (0.041) - this node is a cross-community bridge._
- **Should `tydom/tydom_test.go` be split into smaller, more focused modules?**
  _Cohesion score 0.13658536585365855 - nodes in this community are weakly interconnected._