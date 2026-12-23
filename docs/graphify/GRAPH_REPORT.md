# Graph Report - nestoria  (2026-12-23)

## Corpus Check
- 290 files · ~253,679 words
- Verdict: corpus is large enough that graph structure adds value.
- Unclassified: 76 file(s) not represented in the graph (top: .bru 60, (none) 7, .toml 6)
- WARNING: 76 of 366 files seen (21%) have no supported extractor and are missing from this graph entirely. It may look complete while representing only part of the codebase.

## Summary
- 3440 nodes · 9901 edges · 216 communities (200 shown, 16 thin omitted)
- Extraction: 85% EXTRACTED · 15% INFERRED · 0% AMBIGUOUS · INFERRED: 1459 edges (avg confidence: 0.85)
- Token cost: 415,041 input · 0 output

## Graph Freshness
- Built from commit: `8128ef99`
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
- Moteur
- Adaptateur
- with
- Déploiement : règles et tests
- Conception technique de l'epic E05 : accès distant
- appeler
- @playwright/test
- environment
- mesure_latence_domoticz.py
- updates
- Conception technique de l'epic E02 : Tydom natif
- Parameters
- Calendrier
- Conception technique de l'epic E03 : scénarios, mode et présence
- attendreDispo
- context.Context
- Capacite
- Adaptateur
- lancer
- Le hub pilote les volets et le chauffage par la box Tydom
- Outputs
- Properties
- Moniteur
- Liaison
- nouvelleMaison
- Properties
- environment
- Simulateur
- net/http.ResponseWriter
- Budget
- Properties
- Properties
- Décision
- Sante
- steps
- supervision/supervision_test.go
- Adaptateur
- Entree
- Statement
- Invariants and decisions
- Lire
- Charger
- integration/groupes_test.go
- API locale du hub
- Statut
- nouveauBancPont
- jobs
- emetteur
- Properties
- Conception technique de l'epic E04 : bascule Zigbee2MQTT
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
- connecter
- Equipement
- soleil.go
- Cle
- story-piloter-en-local-un-equipement-simule-plan.md
- plan-1-5-corrections-revue.md
- scenarios
- Registre
- nestor-ia-hub/main_test.go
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
- NAS
- Releveur
- demarrer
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
- piloterSimulateur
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
- Basculer les équipements Zigbee sur Zigbee2MQTT
- Artefacts
- Statement
- docker-compose.e2e.yml
- freebox
- tests
- story-piloter-le-chauffage-par-tydom-plan.md
- pieces
- Resources
- Le hub pilote les équipements Zigbee par Zigbee2MQTT
- nouveau
- aws
- perimetre
- pieces
- mesures
- AWS
- probleme
- Properties
- Resources
- arch-epic-socle-du-hub.md
- ADR-0007 : connexion native à la box Tydom, chiffrement ancien isolé dans un relais
- Inconnu
- story-connaitre-la-presence-et-la-connexion-par-la-freebox-plan.md
- tydom
- mesures
- envoyer
- ADR-0009 : Commandes distantes par message direct IoT Core
- Erreur
- demarrerSurveillance
- CLAUDE.md
- github.com/vzwingma/NestorIA/composants/cloud
- github.com/vzwingma/NestorIA/composants/hub
- story-fiabiliser-la-confirmation-des-commandes-deconz-plan.md
- nas
- story-se-connecter-avec-son-compte-google-plan.md
- Connaître la phase de la journée et le mode du domicile
- story-superviser-les-equipements-la-carte-zigbee-et-le-raspberry-pi-plan.md
- net/http.ResponseWriter
- Groupe
- ADR-0004 : Hub local + AWS comme plan de contrôle
- ADR-0001 : Go pour le hub et les services cloud
- Inventaire de parité Domoticz
- Décisions
- Se connecter avec son compte Google
- Story 6 : fiabiliser le pilotage local
- Éclairer la maison selon la phase et la présence
- lireDeclencheur
- Deploiement
- erreurMasquee
- distant.yaml
- ADR-0013 : Connexion Google par Cognito, comptes rattachés à l'avance
- PublicAccessBlockConfiguration
- Variables
- GoogleSecret
- e2e
- story-piloter-les-volets-par-tydom-plan.md
- CourrielAlertes
- GoogleClient
- HubId
- Limite
- AdresseHub
- Empreinte
- Google
- story-eclairer-la-maison-selon-la-phase-et-la-presence-plan.md
- Piloter le chauffage par Tydom
- nestor-ia-tydom-tls/main_test.go
- portier.go
- NestorIA
- ADR-0011 : Scénarios déclarés dans la configuration, repris à Domoticz story par story
- faux
- ADR-0006 : pilotage transitoire des équipements Zigbee par l'API REST de deCONZ
- Autorite
- JoursFeries
- .commanderGroupe
- story-piloter-des-groupes-natifs-plan.md
- Piece
- Commander
- net/netip.AddrPort
- Plan de bascule
- ADR-0002 : Zigbee2MQTT, bascule en une fois sur la ConBee III
- Story seam contracts
- Data schema and migrations

## God Nodes (most connected - your core abstractions)
1. `Equipement` - 51 edges
2. `Serveur` - 51 edges
3. `appeler()` - 50 edges
4. `Adaptateur` - 50 edges
5. `Capacite` - 50 edges
6. `Adaptateur` - 44 edges
7. `Adaptateur` - 37 edges
8. `with` - 37 edges
9. `Etat` - 35 edges
10. `Charger()` - 35 edges

## Surprising Connections (you probably didn't know these)
- `Chauffage` --references--> `demande`  [INFERRED]
  docs/hub/api.md → composants/cloud/internal/api/api.go
- `Entrée du journal` --references--> `appareil`  [INFERRED]
  docs/hub/api.md → composants/hub/internal/simulateur/simulateur.go
- `Vérification de conception` --references--> `demarrerPasserelles()`  [INFERRED]
  _bmad-output/initiative-nestor-ia/plan-1-5-corrections-revue.md → composants/hub/cmd/nestor-ia-hub/main.go
- `Vérification de conception` --references--> `demarrerPasserelles()`  [INFERRED]
  _bmad-output/initiative-nestor-ia/tickets/epic-socle-du-hub/tickets/story-fiabiliser-la-confirmation-des-commandes-deconz-plan.md → composants/hub/cmd/nestor-ia-hub/main.go
- `AD-8 — Statuts : une forme commune, compatible avec la story 1.4` --references--> `Statut`  [INFERRED]
  _bmad-output/initiative-nestor-ia/tickets/epic-scenarios-mode-presence/arch-epic-scenarios-mode-presence/arch-epic-scenarios-mode-presence.md → composants/hub/internal/modele/statut.go

## Import Cycles
- 2-file cycle: `composants/hub/internal/distant/distant_test.go -> composants/hub/internal/distant/messages_test.go -> composants/hub/internal/distant/distant_test.go`

## Communities (216 total, 16 thin omitted)

### Community 0 - "go_pkg_time"
Cohesion: 0.07
Nodes (16): cleRecu, demandeValeur, premiereErreur(), TestValiderAdresse(), ValiderAdresse(), estDeconz(), TestIsolation(), estTydom() (+8 more)

### Community 1 - "Serveur"
Cohesion: 0.30
Nodes (4): Route, Serveur, ecrireJSON(), Revendications

### Community 2 - "Journal"
Cohesion: 0.23
Nodes (13): finitSansSaut(), Ouvrir(), TestFichierEtRelecture(), tronquer(), actions(), ouvrir(), TestEntreeEnEchecEcriteALaFermeture(), TestEntreeEnEchecReecrite() (+5 more)

### Community 3 - "tydom/tydom_test.go"
Cohesion: 0.06
Nodes (49): repondre(), TestAutoriserTydom(), fausseTydom(), configuration(), main(), relayer(), ecrire(), Reglages (+41 more)

### Community 4 - "deconz/deconz_test.go"
Cohesion: 0.11
Nodes (52): fauxDeconz(), attendre(), commanderEnFond(), connecter(), demarrer(), demarrerSur(), evenementLumiere(), non() (+44 more)

### Community 5 - "testing.T"
Cohesion: 0.07
Nodes (46): Implementation Notes, TestExemples(), TestDelaiArret(), ecrire(), ecrireGroupes(), ecrireMesures(), TestConfigurationInvalide(), TestConfigurationsDuDepot() (+38 more)

### Community 6 - "fusionner"
Cohesion: 0.06
Nodes (36): BRANCHE, GH_TOKEN, PR, SHA, concurrency, if, name, permissions (+28 more)

### Community 7 - "monter"
Cohesion: 0.23
Nodes (17): attendre(), commande(), monter(), TestCertificatOuAutoriteInconnus(), TestCommandeDistanteConfirmeeEtJournalisee(), TestCommandeDistanteRefusee(), TestEchecDEquipement(), TestHubArreteNAttendRien() (+9 more)

### Community 8 - "Moteur"
Cohesion: 0.05
Nodes (59): Boundaries & Constraints, Code Map, Design Notes, I/O & Edge-Case Matrix, Implementation Notes, Intent, Review Triage Log, Tasks & Acceptance (+51 more)

### Community 9 - "Moteur"
Cohesion: 0.17
Nodes (6): instant(), Declencheur, Lever, PhaseDuCycle, Moteur, Calendrier

### Community 10 - "Adaptateur"
Cohesion: 0.10
Nodes (21): Constats dans l'existant, adresseDe(), heureDeconz(), rattachee(), satisfait(), TestRattachement(), copie(), numero() (+13 more)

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
Cohesion: 0.13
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

### Community 21 - "Calendrier"
Cohesion: 0.19
Nodes (12): lirePhase(), lireSoiree(), TestPhasesDuDepot(), calendrierMaison(), h(), fichierPhases, phaseYAML, Calendrier (+4 more)

### Community 22 - "Conception technique de l'epic E03 : scénarios, mode et présence"
Cohesion: 0.04
Nodes (47): AD-10 — Un paquet `scenarios`, un seul chemin de commande, AD-11 — Un déclenchement part une fois, jamais en rattrapage, AD-12 — Un scénario agit, puis laisse la main, AD-13 — La vérification de 3 h se fie au dernier état connu, AD-14 — Un administrateur désactive un scénario sans mise à jour, AD-15 — L'exécution se mesure dans le journal, AD-16 — Sans heure sûre, seule la présence compte, AD-17 — Domoticz cède l'éclairage, et lui seul (+39 more)

### Community 23 - "attendreDispo"
Cohesion: 0.31
Nodes (15): Code Map, etatDe(), attendrePutDeconz(), controlerDeconz(), journalDeconz(), TestDeconzAllumerLumiere(), TestDeconzChangementExterne(), TestDeconzCommandeRemplacee() (+7 more)

### Community 24 - "context.Context"
Cohesion: 0.10
Nodes (12): code(), Nouveau(), TestAutorisationEtReleve(), TestCertificats(), ValiderURL(), Source, source, Acces (+4 more)

### Community 25 - "Capacite"
Cohesion: 0.07
Nodes (33): vueEquipement, vueResultat, Codebase grounding, Code Map, Pilote, depuisDeconz(), joignable(), TestConversions() (+25 more)

### Community 26 - "Adaptateur"
Cohesion: 0.10
Nodes (13): borner(), lireCorps(), lireEtats(), lireNoms(), nombre(), Verifier(), ValiderAdresse(), pilote (+5 more)

### Community 27 - "lancer"
Cohesion: 0.17
Nodes (21): preparerDistant(), drapeaux(), emettreJeton(), env(), lancer(), preparerSauvegarde(), restaurerSauvegarde(), testerSauvegarde() (+13 more)

### Community 28 - "Le hub pilote les volets et le chauffage par la box Tydom"
Cohesion: 0.10
Nodes (18): Boundaries, Description, Done when, Invariants, Le hub pilote les volets et le chauffage par la box Tydom, Notes, OKRs, Outcome (+10 more)

### Community 29 - "Outputs"
Cohesion: 0.14
Nodes (14): Value, Description, Value, Value, Value, Value, Outputs, AdresseApi (+6 more)

### Community 30 - "Properties"
Cohesion: 0.11
Nodes (18): DeletionPolicy, Properties, Type, UpdateReplacePolicy, Properties, Type, Properties, Type (+10 more)

### Community 31 - "Moniteur"
Cohesion: 0.21
Nodes (8): presenceDe(), alerte(), instant(), majeure(), Valeur, Releve, Station, Moniteur

### Community 32 - "Liaison"
Cohesion: 0.18
Nodes (3): SujetCommandes(), SujetReponses(), Liaison

### Community 33 - "nouvelleMaison"
Cohesion: 0.27
Nodes (13): nouvelleMaison(), TestAnneeEntiere(), TestChangementDHeure(), TestDecalageSoiree(), TestEtePasDeRetourEnArriereScene2bLua(), TestHorlogeNonSynchronisee(), TestJourneeAussitotScene2aLua(), TestJoursDeReposJoursFeriesAPILua() (+5 more)

### Community 34 - "Properties"
Cohesion: 0.12
Nodes (17): Properties, Authorizers, Cognito, IdentitySource, JwtConfiguration, Properties, Type, ThrottlingBurstLimit (+9 more)

### Community 35 - "environment"
Cohesion: 0.10
Nodes (25): CI, NESTOR_IA_BIN, NESTOR_IA_BROKER, NESTOR_IA_CHIFFREMENT_CLE, NESTOR_IA_CONFIG, NESTOR_IA_DECONZ_URL, NESTOR_IA_DISTANT_AUTORITE, NESTOR_IA_DISTANT_CERTIFICAT (+17 more)

### Community 36 - "Simulateur"
Cohesion: 0.21
Nodes (7): archive(), ieee(), arrondi(), borne(), TestArretRepete(), appareil, Simulateur

### Community 37 - "net/http.ResponseWriter"
Cohesion: 0.25
Nodes (9): TestCommandesFreebox(), fausseFreebox(), aleatoire(), Nouvelle(), refus(), repondre(), succes(), Etat (+1 more)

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

### Community 42 - "Sante"
Cohesion: 0.19
Nodes (6): succesDeconz(), ignoree(), client, ressource, Sante, faussePasserelle

### Community 43 - "steps"
Cohesion: 0.38
Nodes (13): steps, steps, steps, steps, steps, steps, id, if (+5 more)

### Community 44 - "supervision/supervision_test.go"
Cohesion: 0.15
Nodes (31): Nouveau(), Ouvrir(), demarrerSurveillance(), Nouveau(), TestLogPresence(), TestNas(), TestVersionAncienne(), TestSauvegardeSansReglages() (+23 more)

### Community 45 - "Adaptateur"
Cohesion: 0.11
Nodes (14): MemeValeur(), TestAbonnementNonConfirme(), TestAccusePosterieurALEnvoi(), TestPerteSignaleeApresReconnexion(), TestEmisLe(), copie(), emisLe(), lireDispo() (+6 more)

### Community 46 - "Entree"
Cohesion: 0.18
Nodes (12): Groupe, Issue, Membre, Refus, Service, Millisecondes(), resultatJournal(), TestNormaliserValeur() (+4 more)

### Community 47 - "Statement"
Cohesion: 0.28
Nodes (9): Statement, PolicyDocument, Statement, Version, PolicyDocument, Action, Effect, Principal (+1 more)

### Community 48 - "Invariants and decisions"
Cohesion: 0.15
Nodes (13): AD-10 — La sauvegarde contient le réseau Zigbee, AD-11 — deCONZ arrêté, pas supprimé, AD-12 — Domoticz garde les volets pendant l'observation, AD-1 — Réseau Zigbee neuf, AD-2 — L'adresse est l'IEEE, jamais un nom, AD-3 — Une bascule = une PR, AD-4 — Le hub démarre sans broker, AD-5 — Un message retenu n'est pas une preuve de vie (+5 more)

### Community 49 - "Lire"
Cohesion: 0.21
Nodes (10): extraire(), Creer(), nouveauBanc(), TestCertificatEtReglages(), TestRestauration(), TestSauvegardeEnEchec(), TestSauvegardeQuotidienne(), TestSauvegardeZigbee() (+2 more)

### Community 50 - "Charger"
Cohesion: 0.11
Nodes (30): fichiersConfig(), simulateurZ2M(), Charger(), ligne(), lire(), lireAdresse(), nomsProtocoles(), protocole() (+22 more)

### Community 51 - "integration/groupes_test.go"
Cohesion: 0.42
Nodes (11): attendreGroupeDisponible(), commanderGroupe(), couper(), resultats(), TestCommandeDeGroupe(), TestEtatDeGroupe(), TestLumiereCoupeeAuMur(), TestMembreEnEchec() (+3 more)

### Community 52 - "API locale du hub"
Cohesion: 0.13
Nodes (15): API distante (AWS), API locale du hub, Configuration (écran technique), Entrée du journal, Erreurs, Groupes, Hors inventaire, Phase, mode et Été (+7 more)

### Community 53 - "Statut"
Cohesion: 0.15
Nodes (14): Boundaries & Constraints, Code Map, Design Notes, Implementation Notes, Intent, Plan Change Log, Review Triage Log, Tasks & Acceptance (+6 more)

### Community 54 - "nouveauBancPont"
Cohesion: 0.20
Nodes (17): adresseLibre(), attendreQue(), demarrerBroker(), equipementReel(), TestCoupureEtRetourDuBroker(), TestEtatAnterieurSansAccuse(), TestReconnexionApresBrokerMuet(), nouveauBancPont() (+9 more)

### Community 55 - "jobs"
Cohesion: 0.13
Nodes (16): defaults, name, runs-on, run, jobs, cloud, qualite, tests (+8 more)

### Community 56 - "emetteur"
Cohesion: 0.25
Nodes (12): TestJetonHorlogeEnRetard(), emetteur(), revOK(), signer(), TestEmettreRefuse(), TestEmettreVerifier(), TestJetonsRefuses(), TestRevendicationsObligatoires() (+4 more)

### Community 57 - "Properties"
Cohesion: 0.14
Nodes (14): email, email_verified, username, Condition, Properties, Type, AttributeMapping, ProviderDetails (+6 more)

### Community 58 - "Conception technique de l'epic E04 : bascule Zigbee2MQTT"
Cohesion: 0.17
Nodes (12): Assumptions, Ce qui change pour vous le jour J, Component and state flows, Conception technique de l'epic E04 : bascule Zigbee2MQTT, Constats sur Zigbee2MQTT et la ConBee III, Context and inherited spine, Open questions, Recette (+4 more)

### Community 59 - "time.Time"
Cohesion: 0.07
Nodes (27): Sauvegarde, archives(), ouvrir(), Restaurer(), echeance(), nomJour(), nomMois(), meilleursLiens() (+19 more)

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
Cohesion: 0.21
Nodes (6): TestRestaurer(), Pilote, pilote, TestRestaurer(), Instantane, maison

### Community 67 - "Story 2 : piloter des groupes"
Cohesion: 0.15
Nodes (13): AD-18 — Une prise qui alimente une lumière est une `lumiere_switch` [ADOPTED], AD-19 — État calculé à la lecture, sur les équipements disponibles, AD-20 — Une commande par équipement final, toutes en même temps, AD-21 — Lumière coupée au mur : signalée, pas en échec [ADOPTED], AD-22 — `commandeId` rattache les membres au groupe, API, Commande d'un groupe, Décisions (+5 more)

### Community 68 - "Décisions"
Cohesion: 0.15
Nodes (13): AD-32 — Une santé commune, lue par la passerelle, AD-33 — Pas d'alertes en cascade, AD-34 — Une route pour les deux cartes, le maillage en option, AD-35 — Raspberry Pi lu sans privilège, AD-36 — NAS suivi par la Freebox, AD-37 — Sauvegarde poussée par WebDAV [ADOPTED], AD-38 — Archive chiffrée, sans la clé des jetons, AD-39 — Statuts, mesures et alertes : une forme, plusieurs producteurs (+5 more)

### Community 69 - "connecter"
Cohesion: 0.21
Nodes (9): aleatoire(), connecter(), repondreDefi(), lancerRelais(), joindre(), lancerRelais(), LireEmpreinte(), ouvrir() (+1 more)

### Community 70 - "Equipement"
Cohesion: 0.10
Nodes (38): Codebase grounding, configurerDistant(), demarrerDistant(), adaptateurZ2M(), connecterZ2M(), delaiArret(), demarrerPasserelles(), servir() (+30 more)

### Community 71 - "soleil.go"
Cohesion: 0.31
Nodes (12): Code Map, LirePosition(), coucher(), deg(), demiJour(), dureeDuJour(), leverSoleil(), partDeLEte() (+4 more)

### Community 72 - "Cle"
Cohesion: 0.20
Nodes (9): lireCle(), Preparer(), TestPreparerGardeLaCle(), archiver(), EcrireAtomique(), TestChiffrement(), LireAcces(), Cle (+1 more)

### Community 73 - "story-piloter-en-local-un-equipement-simule-plan.md"
Cohesion: 0.18
Nodes (10): Boundaries & Constraints, Code Map, Design Notes, I/O & Edge-Case Matrix, Implementation Notes, Intent, Plan Change Log, Review Triage Log (+2 more)

### Community 74 - "plan-1-5-corrections-revue.md"
Cohesion: 0.17
Nodes (11): Boundaries & Constraints, Code Map, Design Notes, I/O & Edge-Case Matrix, Implementation Notes, Intent, Plan Change Log, Review Triage Log (+3 more)

### Community 75 - "scenarios"
Cohesion: 0.09
Nodes (21): equipementId, groupeId, marche, niveau, seulementAllumees, ete, hiver, heure (+13 more)

### Community 76 - "Registre"
Cohesion: 0.29
Nodes (8): Alerte, Cible, Registre, meme(), TestElagage(), TestUneAlerteParCondition(), Surveiller(), TestHorlogeNonSynchronisee()

### Community 77 - "nestor-ia-hub/main_test.go"
Cohesion: 0.12
Nodes (27): enregistrerProtocoles(), executer(), main(), adresseLibre(), attendreLampe(), configuration(), ecrireConfiguration(), phasesTest() (+19 more)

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
Cohesion: 0.07
Nodes (16): Machine, Supervision, Surveillance, Boundaries & Constraints, Code Map, Design Notes, I/O & Edge-Case Matrix, Implementation Notes (+8 more)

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
Cohesion: 0.15
Nodes (13): Pilote, AD-10 — Adaptateur deCONZ isolé, retirable d'un bloc [ADOPTED], AD-1 — Une passerelle, un adaptateur, AD-2 — Adresse deCONZ sans cluster, AD-3 — Accusé par le flux d'événements, AD-4 — Flux coupé, équipements injoignables, AD-5 — deCONZ en lecture et état seulement, AD-6 — Clé deCONZ jamais visible (+5 more)

### Community 91 - "Décisions"
Cohesion: 0.20
Nodes (10): AD-23 — Présence lue sur les associations Wi-Fi, AD-24 — Deux relevés complets pour Absents, un seul pour Présents, AD-25 — Adresses des téléphones hors du dépôt, AD-26 — Jeton Freebox chiffré, clé dans Portainer, AD-27 — États conservés dans un fichier, jamais bloquant, AD-28 — Une alerte par condition, AD-29 — HTTPS local, certificat vérifié, AD-30 — Le Player seul, pas la TV [ADOPTED] (+2 more)

### Community 92 - "Story 3 : présence, Freebox et alertes"
Cohesion: 0.20
Nodes (10): API, Constats dans l'existant, Déploiement, Lecture de la Freebox, Modèle de données, Passage en Absents, Recette sur le Pi, Sans décision à prendre (+2 more)

### Community 94 - "Releveur"
Cohesion: 0.20
Nodes (11): Nouveau(), pourcent(), ecrire(), ouvertes(), releveur(), TestMesures(), TestSeuils(), Options (+3 more)

### Community 95 - "demarrer"
Cohesion: 0.26
Nodes (10): chargerOuCreerCle(), demarrer(), envOu(), portLibre(), Charger(), Generer(), KIDDe(), poser() (+2 more)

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
Cohesion: 0.10
Nodes (20): equipementId, groupeId, inverser, marche, niveau, appui, bouton, heure (+12 more)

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

### Community 113 - "piloterSimulateur"
Cohesion: 0.15
Nodes (18): TestCarteZigbee(), mesureVaut(), presenceVaut(), simulerFreebox(), TestPresenceMesuresEtAlertes(), attendreRetour(), attendreVolet(), controlerTydom() (+10 more)

### Community 114 - "Properties"
Cohesion: 0.15
Nodes (13): Properties, Type, Properties, Type, Action, PolicyName, Principal, SourceArn (+5 more)

### Community 115 - "groupes"
Cohesion: 0.25
Nodes (7): groupes, alias, famille, id, membres, nom, pieceId

### Community 116 - "api/api_test.go"
Cohesion: 0.06
Nodes (30): Handler, refus, main(), auteur(), Canal, lire(), millisecondes(), repondre() (+22 more)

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

### Community 126 - "Basculer les équipements Zigbee sur Zigbee2MQTT"
Cohesion: 0.20
Nodes (7): Basculer les équipements Zigbee sur Zigbee2MQTT, Description, Invariants & Boundaries, Notes, References, Requirements, Verification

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

### Community 132 - "story-piloter-le-chauffage-par-tydom-plan.md"
Cohesion: 0.25
Nodes (7): Code Map, I/O & Edge-Case Matrix, Implementation Notes, Intent, Review Triage Log, Verification, Vérification de conception

### Community 133 - "pieces"
Cohesion: 0.33
Nodes (5): pieces, alias, id, nom, ordre

### Community 134 - "Resources"
Cohesion: 0.22
Nodes (10): Properties, Type, Properties, Type, Bucket, ManagedPolicyName, PolicyDocument, Resources (+2 more)

### Community 135 - "Le hub pilote les équipements Zigbee par Zigbee2MQTT"
Cohesion: 0.18
Nodes (11): Boundaries, Description, Done when, Invariants, Le hub pilote les équipements Zigbee par Zigbee2MQTT, Notes, OKRs, Outcome (+3 more)

### Community 136 - "nouveau"
Cohesion: 0.44
Nodes (6): nouveau(), TestAlertes(), TestPlayer(), TestPresence(), TestRedemarrage(), banc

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

### Community 142 - "probleme"
Cohesion: 0.35
Nodes (5): Vérification de conception, lireObjet(), methodeNonPrevue(), origine(), probleme()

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

### Community 147 - "Inconnu"
Cohesion: 0.07
Nodes (34): Boundaries & Constraints, Code Map, Design Notes, I/O & Edge-Case Matrix, Implementation Notes, Intent, Plan Change Log, Review Triage Log (+26 more)

### Community 148 - "story-connaitre-la-presence-et-la-connexion-par-la-freebox-plan.md"
Cohesion: 0.18
Nodes (10): Boundaries & Constraints, Code Map, I/O & Edge-Case Matrix, Implementation Notes, Intent, Plan Change Log, Review Triage Log, Tasks & Acceptance (+2 more)

### Community 149 - "tydom"
Cohesion: 0.15
Nodes (13): subnet, config, internal, ipam, ipv4_address, nestor-ia, tydom, cap_drop (+5 more)

### Community 150 - "mesures"
Cohesion: 0.40
Nodes (4): mesures, cle, nom, nomFreebox

### Community 151 - "envoyer"
Cohesion: 0.16
Nodes (17): Review Triage Log, commanderDeconzEnFond(), appelerBrut(), ecouterSet(), verifierContrat(), choisir(), hubPhases(), remettre() (+9 more)

### Community 152 - "ADR-0009 : Commandes distantes par message direct IoT Core"
Cohesion: 0.33
Nodes (6): ADR-0009 : Commandes distantes par message direct IoT Core, Alternatives, Conséquences, Contexte, Décision, Références

### Community 154 - "demarrerSurveillance"
Cohesion: 0.21
Nodes (14): optionsSauvegarde(), demarrerSurveillance(), enregistrerEtats(), etatsConserves(), TestEtatsConserves(), TestPositionMemoriseeConservee(), normaliser(), TestRelecture() (+6 more)

### Community 165 - "story-fiabiliser-la-confirmation-des-commandes-deconz-plan.md"
Cohesion: 0.08
Nodes (23): Boundaries & Constraints, Design Notes, I/O & Edge-Case Matrix, Implementation Notes, Intent, Plan Change Log, Review Triage Log, Tasks & Acceptance (+15 more)

### Community 166 - "nas"
Cohesion: 0.29
Nodes (7): cap_drop, command, image, networks, read_only, security_opt, nas

### Community 167 - "story-se-connecter-avec-son-compte-google-plan.md"
Cohesion: 0.17
Nodes (11): Boundaries & Constraints, Code Map, Design Notes, I/O & Edge-Case Matrix, Implementation Notes, Intent, Plan Change Log, Review Triage Log (+3 more)

### Community 168 - "Connaître la phase de la journée et le mode du domicile"
Cohesion: 0.25
Nodes (7): Connaître la phase de la journée et le mode du domicile, Description, Invariants & Boundaries, Notes, References, Requirements, Verification

### Community 169 - "story-superviser-les-equipements-la-carte-zigbee-et-le-raspberry-pi-plan.md"
Cohesion: 0.22
Nodes (8): Boundaries & Constraints, Code Map, Intent, Relevé mémoire (AD-40), Tasks & Acceptance, Verification, Vérification de conception, Étapes humaines

### Community 171 - "Groupe"
Cohesion: 0.23
Nodes (10): vueGroupe, CalculerEtatGroupe(), etatBinaire(), etatEntier(), TestCalculerEtatGroupe(), TestCalculerEtatGroupeVolets(), EtatGroupe, EtatMarche (+2 more)

### Community 172 - "ADR-0004 : Hub local + AWS comme plan de contrôle"
Cohesion: 0.40
Nodes (5): ADR-0004 : Hub local + AWS comme plan de contrôle, Alternatives, Conséquences, Contexte, Décision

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

### Community 178 - "Éclairer la maison selon la phase et la présence"
Cohesion: 0.25
Nodes (7): Description, Invariants & Boundaries, Notes, References, Requirements, Verification, Éclairer la maison selon la phase et la présence

### Community 179 - "lireDeclencheur"
Cohesion: 0.24
Nodes (11): lireHeure(), lireConditions(), lireDeclencheur(), verifierPhase(), verifierPresence(), actionYAML, cible, conditionsYAML (+3 more)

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

### Community 188 - "story-piloter-les-volets-par-tydom-plan.md"
Cohesion: 0.29
Nodes (6): Boundaries & Constraints, Implementation Notes, Intent, Tasks & Acceptance, Verification, Vérification de conception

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

### Community 198 - "nestor-ia-tydom-tls/main_test.go"
Cohesion: 0.43
Nodes (6): lireArguments(), goCmd(), suffixe(), TestArguments(), TestDependances(), TestReglageDesProgrammes()

### Community 199 - "portier.go"
Cohesion: 0.27
Nodes (8): main(), identifiant(), masquer(), evenement(), TestIdentifiantEtMasque(), TestRefusNeJournaliseNiNomNiAdresse(), TestSeulUnAdministrateurCreeUnProfil(), Handler

### Community 200 - "NestorIA"
Cohesion: 0.50
Nodes (4): Arborescence, Documentation, NestorIA, Nommage

### Community 201 - "ADR-0011 : Scénarios déclarés dans la configuration, repris à Domoticz story par story"
Cohesion: 0.33
Nodes (6): ADR-0011 : Scénarios déclarés dans la configuration, repris à Domoticz story par story, Alternatives, Conséquences, Contexte, Décision, Références

### Community 202 - "faux"
Cohesion: 0.36
Nodes (7): commander(), demarrer(), TestCommandeEtReponse(), TestHubAbsent(), TestHubMuet(), TestIoTInjoignable(), faux

### Community 203 - "ADR-0006 : pilotage transitoire des équipements Zigbee par l'API REST de deCONZ"
Cohesion: 0.40
Nodes (5): ADR-0006 : pilotage transitoire des équipements Zigbee par l'API REST de deCONZ, Alternatives, Conséquences, Contexte, Décision

### Community 204 - "Autorite"
Cohesion: 0.14
Nodes (15): fauxAWS(), preparerFauxAWS(), attendreArret(), env(), fauxNas(), Demarrer(), ChargerAutorite(), modele() (+7 more)

### Community 205 - "JoursFeries"
Cohesion: 0.40
Nodes (5): deRepos(), JoursFeries(), paques(), TestJoursFeriesJoursFeriesAPILua(), JourFerie

### Community 206 - ".commanderGroupe"
Cohesion: 0.36
Nodes (5): demandeCommande, Codebase grounding, Code Map, lireDemande(), repondreRefus()

### Community 207 - "story-piloter-des-groupes-natifs-plan.md"
Cohesion: 0.20
Nodes (9): Boundaries & Constraints, I/O & Edge-Case Matrix, Implementation Notes, Intent, Plan Change Log, Review Triage Log, Tasks & Acceptance, Verification (+1 more)

### Community 208 - "Piece"
Cohesion: 0.50
Nodes (3): vueMesure, vuePiece, Piece

### Community 209 - "Commander"
Cohesion: 0.67
Nodes (3): Chauffage, Commander, Volets

### Community 211 - "net/netip.AddrPort"
Cohesion: 0.33
Nodes (6): lireHoteTydom(), NormaliserIdentifiant(), LireHote(), TestEntrees(), durees, Options

### Community 212 - "Plan de bascule"
Cohesion: 0.33
Nodes (6): Fiches des équipements, Jour J, Lots, Plan de bascule, Retour arrière, Répétition, une semaine avant

### Community 213 - "ADR-0002 : Zigbee2MQTT, bascule en une fois sur la ConBee III"
Cohesion: 0.33
Nodes (6): ADR-0002 : Zigbee2MQTT, bascule en une fois sur la ConBee III, Alternatives, Conséquences, Contexte, Décision, Plan de migration

### Community 214 - "Story seam contracts"
Cohesion: 0.50
Nodes (4): API du hub, Messages MQTT, Scénarios du bouton, Story seam contracts

### Community 215 - "Data schema and migrations"
Cohesion: 0.50
Nodes (4): Configuration, Data schema and migrations, Pile Docker, Sauvegarde

## Knowledge Gaps
- **2 isolated node(s):** `github.com/vzwingma/NestorIA/composants/cloud`, `github.com/vzwingma/NestorIA/composants/hub`
  These have ≤1 connection - possible missing edges or undocumented components. (Counts symbols only; 1276 node(s) total have ≤1 connection when file, concept and rationale nodes are included.)
- **16 thin communities (<3 nodes) omitted from report** — run `graphify query` to explore isolated nodes.

## Suggested Questions
_Questions this graph is uniquely positioned to answer:_

- **Why does `Conception technique de l'epic E01 : socle du hub` connect `Conception technique de l'epic E01 : socle du hub` to `Story 2 : piloter des groupes`, `Invariants and decisions`, `Story 3 : présence, Freebox et alertes`, `Story 4 : supervision, cartes Zigbee, Raspberry Pi et NAS`, `arch-epic-socle-du-hub.md`, `Story 6 : fiabiliser le pilotage local`?**
  _High betweenness centrality (0.042) - this node is a cross-community bridge._
- **What connects `github.com/vzwingma/NestorIA/composants/cloud`, `github.com/vzwingma/NestorIA/composants/hub` to the rest of the system?**
  _2 weakly-connected nodes found - possible documentation gaps or missing edges._
- **Should `go_pkg_time` be split into smaller, more focused modules?**
  _Cohesion score 0.06824099847355661 - nodes in this community are weakly interconnected._
- **Why does `Story seam contracts` connect `Invariants and decisions` to `Equipement`, `Conception technique de l'epic E01 : socle du hub`, `Inconnu`?**
  _High betweenness centrality (0.023) - this node is a cross-community bridge._
- **Should `tydom/tydom_test.go` be split into smaller, more focused modules?**
  _Cohesion score 0.056429463171036205 - nodes in this community are weakly interconnected._
- **Why does `Instantane` connect `Instantane` to `go_pkg_time`, `Capacite`, `Adaptateur`, `time.Time`, `Equipement`, `Conception technique de l'epic E01 : socle du hub`, `demarrerSurveillance`, `Groupe`, `net/netip.AddrPort`?**
  _High betweenness centrality (0.021) - this node is a cross-community bridge._
- **Should `deconz/deconz_test.go` be split into smaller, more focused modules?**
  _Cohesion score 0.10528846153846154 - nodes in this community are weakly interconnected._