# Graph Report - nestoria  (2026-12-23)

## Corpus Check
- 299 files · ~269,725 words
- Verdict: corpus is large enough that graph structure adds value.
- Unclassified: 76 file(s) not represented in the graph (top: .bru 60, (none) 7, .toml 6)

## Summary
- 3562 nodes · 10168 edges · 239 communities (223 shown, 16 thin omitted)
- Extraction: 85% EXTRACTED · 15% INFERRED · 0% AMBIGUOUS · INFERRED: 1503 edges (avg confidence: 0.85)
- Token cost: 415,041 input · 0 output

## Graph Freshness
- Built from commit: `269b1a46`
- Run `git rev-parse HEAD` and compare to check if the graph is stale.
- Run `graphify update .` after code changes (no API cost).

## Community Hubs (Navigation)
- go_pkg_time
- Serveur
- Journal
- tydom/tydom_test.go
- deconz/deconz_test.go
- testing.T
- fusionner
- monter
- Moteur
- Entree
- .relire
- with
- docker-compose.e2e.yml
- Conception technique de l'epic E05 : accès distant
- appeler
- @playwright/test
- environment
- mesure_latence_domoticz.py
- updates
- Conception technique de l'epic E02 : Tydom natif
- Parameters
- Mesure
- Conception technique de l'epic E03 : scénarios, mode et présence
- Registre
- Client
- Adaptateur
- Adaptateur
- lancer
- Le hub pilote les volets et le chauffage par la box Tydom
- Outputs
- Properties
- demarrerSurveillance
- context.Context
- nouvelleMaison
- Properties
- environment
- nouveauBanc
- Box
- Budget
- Properties
- Properties
- Décision
- Modèle de données
- steps
- Simulateur
- banc
- attendreDispo
- Statement
- Moteur
- nouveauBanc
- Charger
- Releveur
- API locale du hub
- Statut
- story-piloter-des-groupes-natifs-plan.md
- jobs
- demarrer
- Properties
- Faux
- Instantane
- zigbee
- Properties
- Policies
- NestorIA : architecture cible
- env
- zigbee
- sync.Mutex
- Story 2 : piloter des groupes
- Décisions
- story-commander-une-lumiere-a-distance-plan.md
- Liaison
- soleil.go
- Cle
- Inconnu
- plan-1-5-corrections-revue.md
- actions
- jetonAbonnement
- time.Time
- equipements
- NestorIA : cahier des besoins (PRD)
- Les administrateurs pilotent la maison de l'extérieur, sans port ouvert
- Capacite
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
- emetteur
- story-piloter-les-vrais-equipements-zigbee-par-deconz-plan.md
- Invariants and decisions
- CreerFournisseur
- publication
- forcer
- AGENTS.md
- Story 4 : supervision, cartes Zigbee, Raspberry Pi et NAS
- scenarios
- amorce.yaml
- deconz
- Commander une lumière à distance
- Invariants and decisions
- Connaître la présence et la connexion par la Freebox
- Fiabiliser la confirmation des commandes deCONZ
- Fiabiliser le pilotage local du hub
- Piloter en local un équipement simulé
- Piloter les vrais équipements Zigbee par deCONZ
- Superviser les équipements, la carte Zigbee et le Raspberry Pi
- demande
- Adaptateur
- Properties
- groupes
- portier_test.go
- Properties
- Properties
- Fournisseur
- aws
- sim
- hub.yml
- groupes
- ADR-0003 : Signal bidirectionnel via signal-cli sur AWS
- Piloter des groupes natifs
- story-fiabiliser-le-pilotage-local-du-hub-plan.md
- Artefacts
- Statement
- .lire
- story-lire-les-logs-du-hub-a-l-oeil-plan.md
- tests
- connecter
- pieces
- Resources
- ADR-0002 : Zigbee2MQTT, bascule en une fois sur la ConBee III
- NAS
- aws
- perimetre
- pieces
- mesures
- placer
- Moniteur
- Properties
- Resources
- arch-epic-socle-du-hub.md
- ADR-0001 : Go pour le hub et les services cloud
- Equipement
- story-connaitre-la-presence-et-la-connexion-par-la-freebox-plan.md
- tydom
- mesures
- Décisions
- Mouvement
- Erreur
- log/slog.Logger
- CLAUDE.md
- github.com/vzwingma/NestorIA/composants/cloud
- github.com/vzwingma/NestorIA/composants/hub
- Superviseur
- nas
- story-se-connecter-avec-son-compte-google-plan.md
- Connaître la phase de la journée et le mode du domicile
- Nouveau
- faux
- story-piloter-le-chauffage-par-tydom-plan.md
- lireAction
- demarrerTydom
- Inventaire de parité Domoticz
- Conception technique de l'epic E06 : application v1
- Se connecter avec son compte Google
- Éclairer la maison selon la phase et la présence
- nestor-ia-tydom-tls/main_test.go
- probleme
- Deploiement
- erreurMasquee
- distant.yaml
- ADR-0013 : Connexion Google par Cognito, comptes rattachés à l'avance
- PublicAccessBlockConfiguration
- Variables
- GoogleSecret
- e2e
- Groupe
- CourrielAlertes
- GoogleClient
- HubId
- Limite
- AdresseHub
- Empreinte
- Google
- story-eclairer-la-maison-selon-la-phase-et-la-presence-plan.md
- Piloter le chauffage par Tydom
- Lire les logs du hub à l'œil
- net/http.ResponseWriter
- freebox
- ADR-0011 : Scénarios déclarés dans la configuration, repris à Domoticz story par story
- NestorIA
- ADR-0006 : pilotage transitoire des équipements Zigbee par l'API REST de deCONZ
- Ergonomie de l'epic E06 : application v1
- La famille voit et pilote la maison depuis l'application NestorIA
- lireDemande
- .Traiter
- story-fiabiliser-la-confirmation-des-commandes-deconz-plan.md
- NestorIA — Expérience
- EnregistrerProtocole
- Voir et piloter la maison depuis son téléphone, sur le Wi-Fi
- NestorIA — Design
- ADR-0014 : Application Android et web avec Expo et React Native
- Calendrier
- Canal
- Autorite
- Hub NestorIA
- Story 2 : éclairage et moteur de scénarios
- Story seam contracts
- api/api_test.go
- integration/groupes_test.go
- Décisions de la story 2
- nouveau
- AWS
- TestModeRefus
- Invariants and decisions
- Story 4 : volets et chauffage
- .session
- Décisions de la story 4
- Piloter les volets par Tydom
- Piloter les volets et le chauffage selon la phase, le mode et la présence
- messages/messages.go
- ADR-0009 : Commandes distantes par message direct IoT Core
- ADR-0004 : Hub local + AWS comme plan de contrôle
- Story seam contracts
- Commander

## God Nodes (most connected - your core abstractions)
1. `Capacite` - 55 edges
2. `Serveur` - 52 edges
3. `appeler()` - 51 edges
4. `Equipement` - 49 edges
5. `Adaptateur` - 44 edges
6. `Charger()` - 40 edges
7. `Adaptateur` - 37 edges
8. `Etat` - 37 edges
9. `with` - 37 edges
10. `Registre` - 36 edges

## Surprising Connections (you probably didn't know these)
- `Chauffage` --references--> `demande`  [INFERRED]
  docs/hub/api.md → composants/cloud/internal/api/api.go
- `AD-8 — Statuts : une forme commune, compatible avec la story 1.4` --references--> `Statut`  [INFERRED]
  _bmad-output/initiative-nestor-ia/tickets/epic-scenarios-mode-presence/arch-epic-scenarios-mode-presence/arch-epic-scenarios-mode-presence.md → composants/hub/internal/modele/statut.go
- `Codebase grounding` --references--> `Statut`  [INFERRED]
  _bmad-output/initiative-nestor-ia/tickets/epic-scenarios-mode-presence/arch-epic-scenarios-mode-presence/arch-epic-scenarios-mode-presence.md → composants/hub/internal/modele/statut.go
- `Codebase grounding` --references--> `Instantane`  [INFERRED]
  _bmad-output/initiative-nestor-ia/tickets/epic-socle-du-hub/arch-epic-socle-du-hub/arch-epic-socle-du-hub.md → composants/hub/internal/modele/modele.go
- `Jeton d'appareil (administrateur, plus tard enfant)` --references--> `appareil`  [INFERRED]
  docs/architecture/adr/0005-jetons-identite-emis-par-le-hub.md → composants/hub/internal/simulateur/simulateur.go

## Import Cycles
- 2-file cycle: `composants/hub/internal/distant/distant_test.go -> composants/hub/internal/distant/messages_test.go -> composants/hub/internal/distant/distant_test.go`

## Communities (239 total, 16 thin omitted)

### Community 0 - "go_pkg_time"
Cohesion: 0.07
Nodes (14): cleRecu, demandeValeur, TestValiderAdresse(), ValiderAdresse(), estDeconz(), TestIsolation(), estTydom(), TestIsolation() (+6 more)

### Community 1 - "Serveur"
Cohesion: 0.14
Nodes (11): Route, Serveur, vueMesure, vuePiece, Codebase grounding, ecrireJSON(), repondreRefus(), operationsOpenAPI() (+3 more)

### Community 2 - "Journal"
Cohesion: 0.07
Nodes (38): AD-11 — Arrêt dans l'ordre, commandes comprises, AD-12 — Connexion MQTT : même règle que deCONZ (AD-4), AD-13 — Accusé postérieur à l'envoi, AD-14 — Journal contrôlé avant la commande [ADOPTED], AD-15 — Journal borné et réparé à l'ouverture, AD-16 — Tolérance d'horloge sur l'émission seulement, AD-17 — Clé des jetons écrite puis mise en place, API (+30 more)

### Community 3 - "tydom/tydom_test.go"
Cohesion: 0.13
Nodes (31): TestConsigneEnEchec(), TestConsigneNonConfirmee(), TestConsigneTydomHeatSetPointLua(), TestLectureTydomHeatGetTempLua(), TestThermostatSante(), TestThermostatValeursNonSures(), attendre(), dureesTest() (+23 more)

### Community 4 - "deconz/deconz_test.go"
Cohesion: 0.17
Nodes (39): attendre(), commanderEnFond(), connecter(), demarrer(), demarrerSur(), evenementLumiere(), non(), oui() (+31 more)

### Community 5 - "testing.T"
Cohesion: 0.06
Nodes (63): Review Triage Log, TestExemples(), executer(), adresseLibre(), configuration(), ecrireConfiguration(), phasesTest(), TestAide() (+55 more)

### Community 6 - "fusionner"
Cohesion: 0.06
Nodes (36): BRANCHE, GH_TOKEN, PR, SHA, concurrency, if, name, permissions (+28 more)

### Community 7 - "monter"
Cohesion: 0.25
Nodes (15): attendre(), commande(), monter(), TestCertificatOuAutoriteInconnus(), TestCommandeDistanteConfirmeeEtJournalisee(), TestCommandeDistanteRefusee(), TestEchecDEquipement(), TestHubArreteNAttendRien() (+7 more)

### Community 8 - "Moteur"
Cohesion: 0.13
Nodes (18): demarrerScenarios(), changement(), connue(), declencheur(), execution(), motifScenario(), Nouveau(), Scenario (+10 more)

### Community 9 - "Entree"
Cohesion: 0.14
Nodes (19): Vérification de conception, Groupe, Issue, Membre, Refus, Service, Annoncer(), couper() (+11 more)

### Community 10 - ".relire"
Cohesion: 0.13
Nodes (16): adresseDe(), heureDeconz(), ignoree(), joignable(), rattachee(), satisfait(), TestRattachement(), copie() (+8 more)

### Community 11 - "with"
Cohesion: 0.06
Nodes (31): with, aws-region, build-args, cache, cache-dependency-path, check-latest, context, exit-code (+23 more)

### Community 12 - "docker-compose.e2e.yml"
Cohesion: 0.40
Nodes (4): configs, mosquitto, content, networks

### Community 13 - "Conception technique de l'epic E05 : accès distant"
Cohesion: 0.05
Nodes (43): AD-10 — Dépense bornée, AD-11 — Liaison suivie comme une mesure, AD-12 — Google passe par Cognito, AD-13 — Chaque compte Google est rattaché avant d'entrer, AD-14 — Un portier refuse tout compte inconnu, AD-15 — Google seul, sans mot de passe NestorIA, AD-16 — Le secret Google reste dans GitHub et Cognito, AD-17 — La CI ne touche qu'à l'annuaire de NestorIA (+35 more)

### Community 14 - "appeler"
Cohesion: 0.11
Nodes (37): attendreMesureMQTT(), commander(), mesuresParPiece(), signer(), TestAllumerLumiere(), TestCapaciteAbsente(), TestCapteurOuverture(), TestCommandeRemplacee() (+29 more)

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

### Community 19 - "Conception technique de l'epic E02 : Tydom natif"
Cohesion: 0.15
Nodes (13): API locale, Assumptions, Commande en ligne, Component and state flows, Conception technique de l'epic E02 : Tydom natif, Context and inherited spine, Data schema and migrations, Open questions (+5 more)

### Community 20 - "Parameters"
Cohesion: 0.18
Nodes (11): Description, Type, Description, Type, Parameters, DemandeCertificat, EndpointIoT, RetoursConnexion (+3 more)

### Community 21 - "Mesure"
Cohesion: 0.15
Nodes (7): Machine, Sauvegarde, Supervision, Surveillance, instant(), Mesure, MesuresPi

### Community 22 - "Conception technique de l'epic E03 : scénarios, mode et présence"
Cohesion: 0.17
Nodes (12): Analyse critique et alternatives, Assumptions, Codebase grounding, Component and state flows, Conception technique de l'epic E03 : scénarios, mode et présence, Context and inherited spine, Data schema and migrations, Open questions (+4 more)

### Community 23 - "Registre"
Cohesion: 0.23
Nodes (10): Alerte, Cible, Registre, meme(), TestElagage(), TestLogs(), TestUneAlerteParCondition(), Surveiller() (+2 more)

### Community 24 - "Client"
Cohesion: 0.15
Nodes (11): code(), Nouveau(), TestAutorisationEtReleve(), TestCertificats(), ValiderURL(), Source, source, Acces (+3 more)

### Community 25 - "Adaptateur"
Cohesion: 0.13
Nodes (19): MemeValeur(), adresseLibre(), attendreQue(), demarrerBroker(), equipementReel(), TestAbonnementNonConfirme(), TestAccusePosterieurALEnvoi(), TestCoupureEtRetourDuBroker() (+11 more)

### Community 26 - "Adaptateur"
Cohesion: 0.14
Nodes (10): borner(), lireEtats(), lireNoms(), nombre(), Nouveau(), Adaptateur, durees, etatEndpoint (+2 more)

### Community 27 - "lancer"
Cohesion: 0.13
Nodes (26): Code Map, preparerDistant(), drapeaux(), emettreJeton(), env(), lancer(), preparerSauvegarde(), restaurerSauvegarde() (+18 more)

### Community 28 - "Le hub pilote les volets et le chauffage par la box Tydom"
Cohesion: 0.17
Nodes (11): Boundaries, Description, Done when, Invariants, Le hub pilote les volets et le chauffage par la box Tydom, Notes, OKRs, Outcome (+3 more)

### Community 29 - "Outputs"
Cohesion: 0.14
Nodes (14): Value, Description, Value, Value, Value, Value, Outputs, AdresseApi (+6 more)

### Community 30 - "Properties"
Cohesion: 0.11
Nodes (18): DeletionPolicy, Properties, Type, UpdateReplacePolicy, Properties, Type, Properties, Type (+10 more)

### Community 31 - "demarrerSurveillance"
Cohesion: 0.14
Nodes (26): Code Map, optionsSauvegarde(), demarrerSurveillance(), enregistrerEtats(), etatsConserves(), TestEtatsConserves(), TestPositionMemoriseeConservee(), Nouveau() (+18 more)

### Community 32 - "context.Context"
Cohesion: 0.15
Nodes (7): lireCorps(), Sante, boxTydom, faussePasserelle, Maillee, Passerelle, liaison

### Community 33 - "nouvelleMaison"
Cohesion: 0.13
Nodes (17): completer(), echapper(), interdit(), nouvelleMaison(), TestAnneeEntiere(), TestChangementDHeure(), TestDecalageSoiree(), TestEtePasDeRetourEnArriereScene2bLua() (+9 more)

### Community 34 - "Properties"
Cohesion: 0.12
Nodes (17): Properties, Authorizers, Cognito, IdentitySource, JwtConfiguration, Properties, Type, ThrottlingBurstLimit (+9 more)

### Community 35 - "environment"
Cohesion: 0.10
Nodes (25): CI, NESTOR_IA_BIN, NESTOR_IA_BROKER, NESTOR_IA_CHIFFREMENT_CLE, NESTOR_IA_CONFIG, NESTOR_IA_DECONZ_URL, NESTOR_IA_DISTANT_AUTORITE, NESTOR_IA_DISTANT_CERTIFICAT (+17 more)

### Community 36 - "nouveauBanc"
Cohesion: 0.28
Nodes (12): Nouveau(), nouveauBanc(), TestBouton(), TestCapteurInjoignableZigbeeHealthLua(), TestCapteurMuet(), TestDemandeDeReleve(), TestLumiereHorsReseau(), TestMaillageEtLienFaible() (+4 more)

### Community 37 - "Box"
Cohesion: 0.13
Nodes (12): ecrire(), Reglages, morceaux(), Nouvelle(), servirBox(), servirSur(), Appel, Box (+4 more)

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

### Community 44 - "Simulateur"
Cohesion: 0.25
Nodes (8): arrondi(), borne(), Demarrer(), etatInitial(), TestArretRepete(), appareil, Equipement, Simulateur

### Community 45 - "banc"
Cohesion: 0.19
Nodes (27): le(), nouveauBanc(), TestCommandeManuelleConservee(), TestDeclenchementManque(), TestDevicesLampesLuaDepartEtRetour(), TestDevicesLampesLuaExtinctionDuMatin(), TestDevicesLampesLuaUneHeureEtTroisHeures(), TestEquipementEnEchec() (+19 more)

### Community 46 - "attendreDispo"
Cohesion: 0.28
Nodes (19): Code Map, etatDe(), attendrePutDeconz(), controlerDeconz(), journalDeconz(), TestDeconzAjoutAChaud(), TestDeconzAllumerLumiere(), TestDeconzChangementExterne() (+11 more)

### Community 47 - "Statement"
Cohesion: 0.28
Nodes (9): Statement, PolicyDocument, Statement, Version, PolicyDocument, Action, Effect, Principal (+1 more)

### Community 48 - "Moteur"
Cohesion: 0.20
Nodes (5): instant(), Nouveau(), PhaseDuCycle, Moteur, Options

### Community 49 - "nouveauBanc"
Cohesion: 0.30
Nodes (6): nouveauBanc(), TestCertificatEtReglages(), TestRestauration(), TestSauvegardeEnEchec(), TestSauvegardeQuotidienne(), banc

### Community 50 - "Charger"
Cohesion: 0.23
Nodes (18): fichiersConfig(), Charger(), ligne(), lire(), nomsProtocoles(), TestConfigurationsDuDepot(), TestFichierAbsent(), verifierIdentite() (+10 more)

### Community 51 - "Releveur"
Cohesion: 0.22
Nodes (10): Nouveau(), pourcent(), ecrire(), releveur(), TestMesures(), TestSeuils(), Options, Releveur (+2 more)

### Community 52 - "API locale du hub"
Cohesion: 0.14
Nodes (14): API distante (AWS), API locale du hub, Configuration (écran technique), Entrée du journal, Erreurs, Groupes, Hors inventaire, Phase, mode et Été (+6 more)

### Community 53 - "Statut"
Cohesion: 0.14
Nodes (15): Boundaries & Constraints, Code Map, Design Notes, Implementation Notes, Intent, Plan Change Log, Review Triage Log, Tasks & Acceptance (+7 more)

### Community 54 - "story-piloter-des-groupes-natifs-plan.md"
Cohesion: 0.14
Nodes (14): Boundaries & Constraints, I/O & Edge-Case Matrix, Implementation Notes, Intent, Plan Change Log, Review Triage Log, Tasks & Acceptance, Verification (+6 more)

### Community 55 - "jobs"
Cohesion: 0.13
Nodes (16): defaults, name, runs-on, run, jobs, cloud, qualite, tests (+8 more)

### Community 56 - "demarrer"
Cohesion: 0.24
Nodes (11): chargerOuCreerCle(), demarrer(), envOu(), portLibre(), Charger(), Generer(), KIDDe(), poser() (+3 more)

### Community 57 - "Properties"
Cohesion: 0.14
Nodes (14): email, email_verified, username, Condition, Properties, Type, AttributeMapping, ProviderDetails (+6 more)

### Community 58 - "Faux"
Cohesion: 0.18
Nodes (9): ecrire(), erreur(), fusionner(), Reglages, init(), lireJournalDeconz(), requetesDeconzInterdites(), Faux (+1 more)

### Community 59 - "Instantane"
Cohesion: 0.18
Nodes (8): coupe, muetSur, ecarte(), position(), pilote, Instantane, envoi, maison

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

### Community 66 - "sync.Mutex"
Cohesion: 0.24
Nodes (4): proche(), pilote, attente, volet

### Community 67 - "Story 2 : piloter des groupes"
Cohesion: 0.14
Nodes (14): AD-18 — Une prise qui alimente une lumière est une `lumiere_switch` [ADOPTED], AD-19 — État calculé à la lecture, sur les équipements disponibles, AD-20 — Une commande par équipement final, toutes en même temps, AD-21 — Lumière coupée au mur : signalée, pas en échec [ADOPTED], AD-22 — `commandeId` rattache les membres au groupe, API, Commande d'un groupe, Constats dans l'existant (+6 more)

### Community 68 - "Décisions"
Cohesion: 0.15
Nodes (13): AD-32 — Une santé commune, lue par la passerelle, AD-33 — Pas d'alertes en cascade, AD-34 — Une route pour les deux cartes, le maillage en option, AD-35 — Raspberry Pi lu sans privilège, AD-36 — NAS suivi par la Freebox, AD-37 — Sauvegarde poussée par WebDAV [ADOPTED], AD-38 — Archive chiffrée, sans la clé des jetons, AD-39 — Statuts, mesures et alertes : une forme, plusieurs producteurs (+5 more)

### Community 69 - "story-commander-une-lumiere-a-distance-plan.md"
Cohesion: 0.18
Nodes (10): Boundaries & Constraints, Design Notes, I/O & Edge-Case Matrix, Implementation Notes, Intent, Plan Change Log, Review Triage Log, Tasks & Acceptance (+2 more)

### Community 70 - "Liaison"
Cohesion: 0.18
Nodes (3): SujetCommandes(), SujetReponses(), Liaison

### Community 71 - "soleil.go"
Cohesion: 0.37
Nodes (11): LirePosition(), coucher(), deg(), demiJour(), dureeDuJour(), leverSoleil(), partDeLEte(), rad() (+3 more)

### Community 72 - "Cle"
Cohesion: 0.15
Nodes (15): Code Map, lireCle(), Preparer(), TestPreparerGardeLaCle(), archiver(), extraire(), plusRecente(), Restaurer() (+7 more)

### Community 73 - "Inconnu"
Cohesion: 0.33
Nodes (5): Pilote, AD-1 — Une passerelle, un adaptateur, Story seam contracts, Inconnu, fausse

### Community 74 - "plan-1-5-corrections-revue.md"
Cohesion: 0.17
Nodes (11): Boundaries & Constraints, Code Map, Design Notes, I/O & Edge-Case Matrix, Implementation Notes, Intent, Plan Change Log, Review Triage Log (+3 more)

### Community 75 - "actions"
Cohesion: 0.06
Nodes (32): consigne, equipementId, groupeId, marche, niveau, position, sansRefermer, sansRouvrir (+24 more)

### Community 76 - "jetonAbonnement"
Cohesion: 0.20
Nodes (4): attendre(), attendreAbonnement(), clientAbonnement, jetonAbonnement

### Community 77 - "time.Time"
Cohesion: 0.11
Nodes (15): deRepos(), JoursFeries(), paques(), TestJoursFeriesJoursFeriesAPILua(), Nouveau(), echeance(), nomJour(), nomMois() (+7 more)

### Community 78 - "equipements"
Cohesion: 0.15
Nodes (12): endpoint, nom, uniqueid, equipements, adresse, alias, id, murale (+4 more)

### Community 79 - "NestorIA : cahier des besoins (PRD)"
Cohesion: 0.18
Nodes (11): Carte des epics, Décisions reportées et risques, Invariants, Matrice des capacités, NestorIA : cahier des besoins (PRD), Noms partagés et interfaces, OKR, Parcours (+3 more)

### Community 80 - "Les administrateurs pilotent la maison de l'extérieur, sans port ouvert"
Cohesion: 0.18
Nodes (11): Boundaries, Description, Done when, Invariants, Les administrateurs pilotent la maison de l'extérieur, sans port ouvert, Notes, OKRs, Outcome (+3 more)

### Community 81 - "Capacite"
Cohesion: 0.14
Nodes (12): vueEquipement, nouveauThermostat(), TestThermostatReprise(), piloteLent, piloteTemoin, Capacite, definition, Demande (+4 more)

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

### Community 93 - "emetteur"
Cohesion: 0.28
Nodes (11): emetteur(), revOK(), signer(), TestEmettreRefuse(), TestEmettreVerifier(), TestJetonsRefuses(), TestRevendicationsObligatoires(), TestToleranceHorloge() (+3 more)

### Community 94 - "story-piloter-les-vrais-equipements-zigbee-par-deconz-plan.md"
Cohesion: 0.15
Nodes (12): Boundaries & Constraints, Code Map, I/O & Edge-Case Matrix, Implementation Notes, Intent, Plan Change Log, Review Triage Log, Tasks & Acceptance (+4 more)

### Community 95 - "Invariants and decisions"
Cohesion: 0.13
Nodes (15): AD-10 — La couleur appartient au profil, dans la configuration du hub (demandé par VinZ & Caro le 23/12/2026), AD-11 — Le plan de l'appartement vient de la configuration du hub (validé par VinZ & Caro le 23/12/2026), AD-12 — Le hub donne la gravité de chaque alerte (filtre et classement validés par VinZ & Caro le 23/12/2026), AD-13 — Le hub donne sa version par l'API (validé par VinZ & Caro le 23/12/2026), AD-14 — L'icône suit le profil (validé par VinZ & Caro le 23/12/2026), AD-1 — Expo et React Native, pour Android et le web, AD-2 — Le contrat du hub est la seule source des types, AD-3 — Interroger le hub, pas de flux permanent (+7 more)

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

### Community 101 - "scenarios"
Cohesion: 0.09
Nodes (22): equipementId, marche, niveau, position, variantes, heure, phase, presence (+14 more)

### Community 102 - "amorce.yaml"
Cohesion: 0.22
Nodes (8): AWSTemplateFormatVersion, Conditions, CreerFournisseur, Description, Outputs, RoleDeDeploiement, Description, Value

### Community 103 - "deconz"
Cohesion: 0.22
Nodes (9): cap_drop, command, environment, image, networks, read_only, security_opt, NESTOR_IA_DECONZ_CLE (+1 more)

### Community 104 - "Commander une lumière à distance"
Cohesion: 0.25
Nodes (7): Commander une lumière à distance, Description, Invariants & Boundaries, Notes, References, Requirements, Verification

### Community 105 - "Invariants and decisions"
Cohesion: 0.12
Nodes (16): AD-10 — Supervision commune, dans les deux ordres de build, AD-11 — Box traitée comme non sûre, AD-12 — Essayer la consigne avant de la commander, AD-13 — Le hors gel est une consigne de 10 °C, AD-15 — Seules des valeurs plausibles et à jour, AD-16 — Thermostat supervisé comme un capteur climat, AD-1 — Adaptateur natif, essayé d'abord sur la vraie box, AD-2 — Chiffrement ancien enfermé dans un relais (+8 more)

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

### Community 112 - "demande"
Cohesion: 0.18
Nodes (13): demande, AD-14 — Demande visible jusqu'à la confirmation, API et modèle, Ce qui existe, Ce qui reste hors de cette story, Construction en deux lots, Déroulé d'une commande, Recette du chauffage (+5 more)

### Community 113 - "Adaptateur"
Cohesion: 0.25
Nodes (5): Adaptateur, attente, identiteLumiere, incertitude, preuveReprise

### Community 114 - "Properties"
Cohesion: 0.15
Nodes (13): Properties, Type, Properties, Type, Action, PolicyName, Principal, SourceArn (+5 more)

### Community 115 - "groupes"
Cohesion: 0.25
Nodes (7): groupes, alias, famille, id, membres, nom, pieceId

### Community 116 - "portier_test.go"
Cohesion: 0.24
Nodes (8): main(), identifiant(), masquer(), evenement(), TestIdentifiantEtMasque(), TestRefusNeJournaliseNiNomNiAdresse(), TestSeulUnAdministrateurCreeUnProfil(), Handler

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
Cohesion: 0.33
Nodes (5): ADR-0003 : Signal bidirectionnel via signal-cli sur AWS, Alternatives, Conséquences, Contexte, Décision

### Community 125 - "Piloter des groupes natifs"
Cohesion: 0.29
Nodes (6): Description, Invariants & Boundaries, Piloter des groupes natifs, References, Requirements, Verification

### Community 126 - "story-fiabiliser-le-pilotage-local-du-hub-plan.md"
Cohesion: 0.22
Nodes (8): Boundaries & Constraints, I/O & Edge-Case Matrix, Implementation Notes, Intent, Plan Change Log, Tasks & Acceptance, Verification, Vérification de conception

### Community 127 - "Artefacts"
Cohesion: 0.50
Nodes (4): DeletionPolicy, Type, UpdateReplacePolicy, Artefacts

### Community 128 - "Statement"
Cohesion: 0.36
Nodes (8): Statement, Statement, Action, Condition, Effect, Principal, Resource, Sid

### Community 129 - ".lire"
Cohesion: 0.36
Nodes (5): premiereErreur(), succesDeconz(), TestCleMasquee(), client, erreurDeconz

### Community 130 - "story-lire-les-logs-du-hub-a-l-oeil-plan.md"
Cohesion: 0.20
Nodes (9): Boundaries & Constraints, Code Map, I/O & Edge-Case Matrix, Implementation Notes, Intent, Plan Change Log, Review Triage Log, Tasks & Acceptance (+1 more)

### Community 131 - "tests"
Cohesion: 0.29
Nodes (7): tests, command, depends_on, image, networks, volumes, working_dir

### Community 132 - "connecter"
Cohesion: 0.13
Nodes (16): lireHoteTydom(), NormaliserIdentifiant(), aleatoire(), connecter(), repondreDefi(), lancerRelais(), joindre(), lancerRelais() (+8 more)

### Community 133 - "pieces"
Cohesion: 0.33
Nodes (5): pieces, alias, id, nom, ordre

### Community 134 - "Resources"
Cohesion: 0.22
Nodes (10): Properties, Type, Properties, Type, Bucket, ManagedPolicyName, PolicyDocument, Resources (+2 more)

### Community 135 - "ADR-0002 : Zigbee2MQTT, bascule en une fois sur la ConBee III"
Cohesion: 0.33
Nodes (6): ADR-0002 : Zigbee2MQTT, bascule en une fois sur la ConBee III, Alternatives, Conséquences, Contexte, Décision, Plan de migration

### Community 136 - "NAS"
Cohesion: 0.29
Nodes (6): empreinte(), fermer(), lireEmpreinte(), Nouveau(), Acces, NAS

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

### Community 141 - "placer"
Cohesion: 0.18
Nodes (16): API et journal, Mise en service de la story 4, Verification, attendreRetour(), attendreVolet(), controlerTydom(), placer(), TestTydomCommanderVolet() (+8 more)

### Community 142 - "Moniteur"
Cohesion: 0.23
Nodes (5): presenceDe(), alerte(), majeure(), phrasePresence(), Moniteur

### Community 143 - "Properties"
Cohesion: 0.40
Nodes (5): Properties, Type, CertificateSigningRequest, Status, CertificatHub

### Community 144 - "Resources"
Cohesion: 0.11
Nodes (20): Type, DependsOn, Type, Type, Properties, Type, Properties, Type (+12 more)

### Community 146 - "ADR-0001 : Go pour le hub et les services cloud"
Cohesion: 0.18
Nodes (10): ADR-0001 : Go pour le hub et les services cloud, Alternatives, Conséquences, Contexte, Décision, ADR-0007 : connexion native à la box Tydom, chiffrement ancien isolé dans un relais, Alternatives, Conséquences (+2 more)

### Community 147 - "Equipement"
Cohesion: 0.09
Nodes (29): Design Notes, lireAdresse(), protocole(), depuisDeconz(), TestConversions(), versDeconz(), versLuminosite(), versNiveau() (+21 more)

### Community 148 - "story-connaitre-la-presence-et-la-connexion-par-la-freebox-plan.md"
Cohesion: 0.20
Nodes (9): Boundaries & Constraints, Code Map, I/O & Edge-Case Matrix, Implementation Notes, Intent, Plan Change Log, Review Triage Log, Verification (+1 more)

### Community 149 - "tydom"
Cohesion: 0.15
Nodes (13): subnet, config, internal, ipam, ipv4_address, nestor-ia, tydom, cap_drop (+5 more)

### Community 150 - "mesures"
Cohesion: 0.40
Nodes (4): mesures, cle, nom, nomFreebox

### Community 151 - "Décisions"
Cohesion: 0.18
Nodes (11): AD-44 — Une ligne de texte façon Logback, plus de JSON, AD-45 — Onze rubriques, fixées dans le code, AD-46 — Alertes dans les logs, AD-47 — Commandes : une ligne par demande, AD-48 — Des noms, et du texte étranger échappé, Constats dans l'existant, Décisions, Exemple (+3 more)

### Community 152 - "Mouvement"
Cohesion: 0.15
Nodes (12): vueResultat, Codebase grounding, Boundaries & Constraints, Code Map, Implementation Notes, Intent, Tasks & Acceptance, Verification (+4 more)

### Community 154 - "log/slog.Logger"
Cohesion: 0.10
Nodes (30): configurerDistant(), demarrerDistant(), delaiArret(), demarrerPasserelles(), servir(), servirJusquALArret(), nomsDe(), configurerSauvegarde() (+22 more)

### Community 165 - "Superviseur"
Cohesion: 0.14
Nodes (15): meilleursLiens(), nomPasserelle(), NomsPasserelles(), prochain(), suivieDe(), maillage(), Lien, Maillage (+7 more)

### Community 166 - "nas"
Cohesion: 0.29
Nodes (7): cap_drop, command, image, networks, read_only, security_opt, nas

### Community 167 - "story-se-connecter-avec-son-compte-google-plan.md"
Cohesion: 0.17
Nodes (11): Boundaries & Constraints, Code Map, Design Notes, I/O & Edge-Case Matrix, Implementation Notes, Intent, Plan Change Log, Review Triage Log (+3 more)

### Community 168 - "Connaître la phase de la journée et le mode du domicile"
Cohesion: 0.25
Nodes (7): Connaître la phase de la journée et le mode du domicile, Description, Invariants & Boundaries, Notes, References, Requirements, Verification

### Community 169 - "Nouveau"
Cohesion: 0.09
Nodes (21): Boundaries & Constraints, Code Map, Implementation Notes, Intent, Relevé mémoire (AD-40), Tasks & Acceptance, Verification, Vérification de conception (+13 more)

### Community 170 - "faux"
Cohesion: 0.29
Nodes (9): Tasks & Acceptance, commander(), demarrer(), TestCommandeEtReponse(), TestHubAbsent(), TestHubMuet(), TestIoTInjoignable(), Arborescence (+1 more)

### Community 171 - "story-piloter-le-chauffage-par-tydom-plan.md"
Cohesion: 0.25
Nodes (7): Code Map, I/O & Edge-Case Matrix, Implementation Notes, Intent, Review Triage Log, Verification, Vérification de conception

### Community 172 - "lireAction"
Cohesion: 0.10
Nodes (27): lireHeure(), lirePhase(), lireSoiree(), lireAction(), lireBornes(), lireConditions(), lireDeclencheur(), lireVariante() (+19 more)

### Community 173 - "demarrerTydom"
Cohesion: 0.20
Nodes (13): attendreArret(), env(), fausseFreebox(), fauxDeconz(), fauxNas(), main(), simulateurZ2M(), fausseTydom() (+5 more)

### Community 174 - "Inventaire de parité Domoticz"
Cohesion: 0.22
Nodes (8): Groupes (5), Hors équipements, Inventaire de parité Domoticz, Paramètres actuels des scénarios, Règles et scénarios à reproduire (32 scripts dzVents), Trois catégories, Équipements (22), État et supervision

### Community 175 - "Conception technique de l'epic E06 : application v1"
Cohesion: 0.14
Nodes (14): Assumptions, Codebase grounding, Component and state flows, Conception technique de l'epic E06 : application v1, Context and inherited spine, Data schema and migrations, Déploiement, Questions tranchées par la validation du 23/12/2026 (+6 more)

### Community 176 - "Se connecter avec son compte Google"
Cohesion: 0.25
Nodes (7): Description, Invariants & Boundaries, Notes, References, Requirements, Se connecter avec son compte Google, Verification

### Community 177 - "Éclairer la maison selon la phase et la présence"
Cohesion: 0.25
Nodes (7): Description, Invariants & Boundaries, Notes, References, Requirements, Verification, Éclairer la maison selon la phase et la présence

### Community 178 - "nestor-ia-tydom-tls/main_test.go"
Cohesion: 0.43
Nodes (6): lireArguments(), goCmd(), suffixe(), TestArguments(), TestDependances(), TestReglageDesProgrammes()

### Community 179 - "probleme"
Cohesion: 0.35
Nodes (5): Vérification de conception, lireObjet(), methodeNonPrevue(), origine(), probleme()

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

### Community 188 - "Groupe"
Cohesion: 0.23
Nodes (10): vueGroupe, CalculerEtatGroupe(), etatBinaire(), etatEntier(), TestCalculerEtatGroupe(), TestCalculerEtatGroupeVolets(), EtatGroupe, EtatMarche (+2 more)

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

### Community 196 - "story-eclairer-la-maison-selon-la-phase-et-la-presence-plan.md"
Cohesion: 0.25
Nodes (7): Boundaries & Constraints, Design Notes, Implementation Notes, Intent, Review Triage Log, Tasks & Acceptance, Vérification de conception

### Community 197 - "Piloter le chauffage par Tydom"
Cohesion: 0.25
Nodes (7): Description, Invariants & Boundaries, Notes, Piloter le chauffage par Tydom, References, Requirements, Verification

### Community 198 - "Lire les logs du hub à l'œil"
Cohesion: 0.25
Nodes (7): Description, Invariants & Boundaries, Lire les logs du hub à l'œil, Notes, References, Requirements, Verification

### Community 199 - "net/http.ResponseWriter"
Cohesion: 0.28
Nodes (8): TestCommandesFreebox(), aleatoire(), Nouvelle(), refus(), repondre(), succes(), Etat, Freebox

### Community 200 - "freebox"
Cohesion: 0.29
Nodes (7): cap_drop, command, image, networks, read_only, security_opt, freebox

### Community 201 - "ADR-0011 : Scénarios déclarés dans la configuration, repris à Domoticz story par story"
Cohesion: 0.33
Nodes (6): ADR-0011 : Scénarios déclarés dans la configuration, repris à Domoticz story par story, Alternatives, Conséquences, Contexte, Décision, Références

### Community 202 - "NestorIA"
Cohesion: 0.50
Nodes (4): Arborescence, Documentation, NestorIA, Nommage

### Community 203 - "ADR-0006 : pilotage transitoire des équipements Zigbee par l'API REST de deCONZ"
Cohesion: 0.40
Nodes (5): ADR-0006 : pilotage transitoire des équipements Zigbee par l'API REST de deCONZ, Alternatives, Conséquences, Contexte, Décision

### Community 204 - "Ergonomie de l'epic E06 : application v1"
Cohesion: 0.15
Nodes (13): Accueil retenu, Ambiance retenue, Component and visual deltas, Context and inherited system, Ergonomie de l'epic E06 : application v1, Flows and journeys, Microcopy and accessibility, Mockups and visual references (+5 more)

### Community 205 - "La famille voit et pilote la maison depuis l'application NestorIA"
Cohesion: 0.18
Nodes (11): Boundaries, Description, Done when, Invariants, La famille voit et pilote la maison depuis l'application NestorIA, Notes, OKRs, Outcome (+3 more)

### Community 206 - "lireDemande"
Cohesion: 0.67
Nodes (3): demandeCommande, Code Map, lireDemande()

### Community 207 - ".Traiter"
Cohesion: 0.26
Nodes (8): Handler, refus, auteur(), Canal, lire(), millisecondes(), repondre(), conforme()

### Community 208 - "story-fiabiliser-la-confirmation-des-commandes-deconz-plan.md"
Cohesion: 0.10
Nodes (17): Boundaries & Constraints, Design Notes, I/O & Edge-Case Matrix, Implementation Notes, Intent, Plan Change Log, Review Triage Log, Tasks & Acceptance (+9 more)

### Community 209 - "NestorIA — Expérience"
Cohesion: 0.22
Nodes (9): Accessibility Floor, Component Patterns, Foundation, Information Architecture, Interaction Primitives, Key Flows, NestorIA — Expérience, State Patterns (+1 more)

### Community 210 - "EnregistrerProtocole"
Cohesion: 0.19
Nodes (13): enregistrerProtocoles(), main(), TestMain(), EnregistrerProtocole(), TestMain(), TestRegistreDesProtocoles(), TestScenariosVoletsEtChauffage(), TestInventaireReel() (+5 more)

### Community 211 - "Voir et piloter la maison depuis son téléphone, sur le Wi-Fi"
Cohesion: 0.29
Nodes (7): Description, Invariants & Boundaries, Notes, References, Requirements, Verification, Voir et piloter la maison depuis son téléphone, sur le Wi-Fi

### Community 212 - "NestorIA — Design"
Cohesion: 0.29
Nodes (7): Brand & Style, Colors, Components, Do's and Don'ts, Layout & Spacing, NestorIA — Design, Typography

### Community 213 - "ADR-0014 : Application Android et web avec Expo et React Native"
Cohesion: 0.29
Nodes (6): ADR-0014 : Application Android et web avec Expo et React Native, Alternatives, Conséquences, Contexte, Décision, Références

### Community 214 - "Calendrier"
Cohesion: 0.17
Nodes (11): TestPhasesDuDepot(), calendrierMaison(), h(), Calendrier, Declencheur, Heure, Horaire, Lever (+3 more)

### Community 216 - "Canal"
Cohesion: 0.19
Nodes (6): main(), Nouveau(), reste(), SujetCommandes(), SujetReponse(), Canal

### Community 217 - "Autorite"
Cohesion: 0.27
Nodes (7): fauxAWS(), preparerFauxAWS(), Demarrer(), ChargerAutorite(), modele(), NouvelleAutorite(), Autorite

### Community 218 - "Hub NestorIA"
Cohesion: 0.40
Nodes (5): Hors périmètre de la story 1.1, Hub NestorIA, Lancer en local, Règles de développement (toutes les stories), Tests

### Community 219 - "Story 2 : éclairage et moteur de scénarios"
Cohesion: 0.17
Nodes (12): API, Ce que la story 4 y ajoute, Constats dans l'existant, Déroulement, Journal, Mise en service, Modèle de données, Options pour le moteur (+4 more)

### Community 220 - "Story seam contracts"
Cohesion: 0.50
Nodes (4): Ce que l'application lit et envoie, QR code d'accès provisoire, Refus traduits à l'écran, Story seam contracts

### Community 222 - "api/api_test.go"
Cohesion: 0.30
Nodes (7): canal, requete(), TestCommandeConfirmee(), TestCorpsEnBase64(), TestEchecs(), TestRefusSansEnvoi(), traiter()

### Community 223 - "integration/groupes_test.go"
Cohesion: 0.47
Nodes (11): attendreGroupeDisponible(), commanderGroupe(), couper(), resultats(), TestCommandeDeGroupe(), TestEtatDeGroupe(), TestLumiereCoupeeAuMur(), TestMembreEnEchec() (+3 more)

### Community 224 - "Décisions de la story 2"
Cohesion: 0.18
Nodes (11): AD-10 — Un paquet `scenarios`, un seul chemin de commande, AD-11 — Un déclenchement part une fois, jamais en rattrapage, AD-12 — Un scénario agit, puis laisse la main, AD-13 — La vérification de 3 h se fie au dernier état connu, AD-14 — Un administrateur désactive un scénario sans mise à jour, AD-15 — L'exécution se mesure dans le journal, AD-16 — Sans heure sûre, seule la présence compte, AD-17 — Domoticz cède l'éclairage, et lui seul (+3 more)

### Community 225 - "nouveau"
Cohesion: 0.40
Nodes (7): nouveau(), TestAlertes(), TestPlayer(), TestPlayerDelai(), TestPresence(), TestRedemarrage(), banc

### Community 227 - "TestModeRefus"
Cohesion: 0.27
Nodes (9): commanderDeconzEnFond(), appelerBrut(), verifierContrat(), choisir(), remettre(), statut(), TestModeEtEte(), TestModeRefus() (+1 more)

### Community 228 - "Invariants and decisions"
Cohesion: 0.22
Nodes (9): AD-1 — La phase se calcule, AD-2 — Un cycle avance, il ne recule pas, AD-3 — Jours fériés calculés, sans internet, AD-4 — Coucher du soleil calculé dans le hub, AD-5 — Pas de phase sans horloge sûre, AD-6 — Le mode et l'Été sont deux valeurs indépendantes, changées par un administrateur, AD-7 — Un paquet `phases`, sans lien vers le pilotage, AD-8 — Statuts : une forme commune, compatible avec la story 1.4 (+1 more)

### Community 229 - "Story 4 : volets et chauffage"
Cohesion: 0.22
Nodes (9): Ce que fera la maison, Choix de VinZ & Caro, Constats dans Domoticz, Déroulement, Hors de la story 4, Modèle de données, Recette sur le Pi de la story 4, Story 4 : volets et chauffage (+1 more)

### Community 230 - ".session"
Cohesion: 0.31
Nodes (5): surveiller(), TestURLFlux(), urlFlux(), Compter(), relectures

### Community 231 - "Décisions de la story 4"
Cohesion: 0.25
Nodes (8): AD-19 — La même grammaire, étendue, AD-20 — Une borne écarte un volet, elle ne change pas sa valeur, AD-21 — Le rejeu n'envoie que ce qui change, AD-22 — Une phase manquée n'est pas rattrapée, AD-23 — Le hub ne relance pas un chauffage arrêté, AD-24 — « Succès » veut dire accepté par la box, AD-25 — Domoticz ne décide plus rien pour la maison, Décisions de la story 4

### Community 232 - "Piloter les volets par Tydom"
Cohesion: 0.25
Nodes (7): Description, Invariants & Boundaries, Notes, Piloter les volets par Tydom, References, Requirements, Verification

### Community 233 - "Piloter les volets et le chauffage selon la phase, le mode et la présence"
Cohesion: 0.29
Nodes (6): Description, Invariants & Boundaries, Notes, Piloter les volets et le chauffage selon la phase, le mode et la présence, References, Requirements

### Community 234 - "messages/messages.go"
Cohesion: 0.53
Nodes (5): succes(), Auteur, Commande, Equipement, Reponse

### Community 235 - "ADR-0009 : Commandes distantes par message direct IoT Core"
Cohesion: 0.33
Nodes (6): ADR-0009 : Commandes distantes par message direct IoT Core, Alternatives, Conséquences, Contexte, Décision, Références

### Community 236 - "ADR-0004 : Hub local + AWS comme plan de contrôle"
Cohesion: 0.40
Nodes (5): ADR-0004 : Hub local + AWS comme plan de contrôle, Alternatives, Conséquences, Contexte, Décision

### Community 237 - "Story seam contracts"
Cohesion: 0.67
Nodes (3): API, Horaires, Story seam contracts

### Community 238 - "Commander"
Cohesion: 0.67
Nodes (3): Chauffage, Commander, Volets

## Knowledge Gaps
- **2 isolated node(s):** `github.com/vzwingma/NestorIA/composants/cloud`, `github.com/vzwingma/NestorIA/composants/hub`
  These have ≤1 connection - possible missing edges or undocumented components. (Counts symbols only; 1348 node(s) total have ≤1 connection when file, concept and rationale nodes are included.)
- **16 thin communities (<3 nodes) omitted from report** — run `graphify query` to explore isolated nodes.

## Suggested Questions
_Questions this graph is uniquely positioned to answer:_

- **Why does `Conception technique de l'epic E01 : socle du hub` connect `Conception technique de l'epic E01 : socle du hub` to `Journal`, `Story 2 : piloter des groupes`, `Inconnu`, `Invariants and decisions`, `Story 3 : présence, Freebox et alertes`, `Story 4 : supervision, cartes Zigbee, Raspberry Pi et NAS`, `arch-epic-socle-du-hub.md`, `Décisions`?**
  _High betweenness centrality (0.037) - this node is a cross-community bridge._
- **What connects `github.com/vzwingma/NestorIA/composants/cloud`, `github.com/vzwingma/NestorIA/composants/hub` to the rest of the system?**
  _2 weakly-connected nodes found - possible documentation gaps or missing edges._
- **Should `go_pkg_time` be split into smaller, more focused modules?**
  _Cohesion score 0.07054562868516356 - nodes in this community are weakly interconnected._
- **Why does `services` connect `services` to `docker-compose.e2e.yml`, `deconz`, `aws`, `sim`, `tests`, `tydom`, `nas`, `freebox`?**
  _High betweenness centrality (0.034) - this node is a cross-community bridge._
- **Should `Serveur` be split into smaller, more focused modules?**
  _Cohesion score 0.13953488372093023 - nodes in this community are weakly interconnected._
- **Why does `Conception technique de l'epic E03 : scénarios, mode et présence` connect `Conception technique de l'epic E03 : scénarios, mode et présence` to `arch-epic-socle-du-hub.md`, `Story 2 : éclairage et moteur de scénarios`, `Invariants and decisions`, `Story 4 : volets et chauffage`, `Story seam contracts`?**
  _High betweenness centrality (0.033) - this node is a cross-community bridge._
- **Should `Journal` be split into smaller, more focused modules?**
  _Cohesion score 0.07142857142857142 - nodes in this community are weakly interconnected._