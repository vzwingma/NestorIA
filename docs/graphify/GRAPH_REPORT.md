# Graph Report - nestoria  (2026-12-25)

## Corpus Check
- 424 files · ~379,824 words
- Verdict: corpus is large enough that graph structure adds value.
- Unclassified: 87 file(s) not represented in the graph (top: .bru 69, (none) 8, .toml 7)

## Summary
- 4981 nodes · 13565 edges · 304 communities (277 shown, 27 thin omitted)
- Extraction: 88% EXTRACTED · 12% INFERRED · 0% AMBIGUOUS · INFERRED: 1669 edges (avg confidence: 0.85)
- Token cost: 415,041 input · 0 output

## Graph Freshness
- Built from commit: `9cc8f4d4`
- Run `git rev-parse HEAD` and compare to check if the graph is stale.
- Run `graphify update .` after code changes (no API cost).

## Community Hubs (Navigation)
- nestor-ia-hub/main.go
- net/http.ResponseWriter
- Journal
- Resources
- deconz/deconz_test.go
- testing.T
- fusionner
- etat.tsx
- Moteur
- Service
- Sauvegarde
- with
- index.tsx
- Conception technique de l'epic E05 : accès distant
- attendreDispo
- @playwright/test
- environment
- mesure_latence_domoticz.py
- groups
- DistributionConfig
- Parameters
- demarrerSurveillance
- Conception technique de l'epic E03 : scénarios, mode et présence
- app/package.json
- Inconnu
- Adaptateur
- Adaptateur
- io.Writer
- Le hub pilote les volets et le chauffage par la box Tydom
- Outputs
- Box
- Entree
- Capacite
- nouvelleMaison
- Properties
- environment
- maison.tsx
- affichage.ts
- Budget
- Properties
- Properties
- Simulateur
- Modèle de données
- steps
- Conception technique de l'epic E04 : bascule Zigbee2MQTT
- index.tsx
- freebox/faux/faux.go
- with
- Properties
- nouveauBanc
- Config
- context.Context
- API locale du hub
- TestAutoriserTydom
- configurerFreebox
- jobs
- .lire
- Properties
- Moteur
- relais.mjs
- zigbee
- Properties
- Statement
- NestorIA : architecture cible
- env
- zigbee
- Liaison
- Story 2 : piloter des groupes
- Décisions
- SecurityHeadersConfig
- story-basculer-les-equipements-zigbee-sur-zigbee2mqtt-plan.md
- soleil.go
- Cle
- Story 3 : consulter et piloter toute la maison à distance
- plan-1-5-corrections-revue.md
- scenarios
- EnregistrerProtocole
- time.Time
- equipements
- NestorIA : cahier des besoins (PRD)
- Les administrateurs pilotent la maison de l'extérieur, sans port ouvert
- publication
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
- Story 6 : régler le chauffage et faire taire une ouverture oubliée
- Type
- Adaptateur
- CreerFournisseur
- aws
- hub.yml
- AGENTS.md
- Story 4 : supervision, cartes Zigbee, Raspberry Pi et NAS
- scenarios
- amorce.yaml
- deconz
- Commander une lumière à distance
- Invariants and decisions
- Connaître la présence et la connexion par la Freebox
- Fiabiliser la confirmation des commandes deCONZ
- integration/groupes_test.go
- Piloter en local un équipement simulé
- Piloter les vrais équipements Zigbee par deCONZ
- Superviser les équipements, la carte Zigbee et le Raspberry Pi
- Story 2 : se connecter avec son compte Google
- Mesure
- Properties
- groupes
- portier_test.go
- Properties
- Properties
- Fournisseur
- aws
- sim
- Box
- groupes
- story-fiabiliser-le-pilotage-local-du-hub-plan.md
- preparer-web.mjs
- story-fiabiliser-la-confirmation-des-commandes-deconz-plan.md
- Artefacts
- Statement
- log/slog.Logger
- story-lire-les-logs-du-hub-a-l-oeil-plan.md
- tests
- placer
- pieces
- Resources
- stockage.web.ts
- NAS
- connecter
- perimetre
- pieces
- mesures
- .Traiter
- Moniteur
- Properties
- story-piloter-les-vrais-equipements-zigbee-par-deconz-plan.md
- adr/README.md
- story-connaitre-la-phase-de-la-journee-et-le-mode-du-domicile-plan.md
- Instantane
- faux
- tydom
- mesures
- Décisions
- Invariants and decisions
- Erreur
- main
- CLAUDE.md
- .relayer
- github.com/vzwingma/NestorIA/composants/cloud
- github.com/vzwingma/NestorIA/composants/hub
- eq
- nas
- story-se-connecter-avec-son-compte-google-plan.md
- Story 2 : voir ce qui ne va pas
- Story 2 : éclairage et moteur de scénarios
- appeler
- attendre
- story-voir-et-piloter-la-maison-sur-le-wifi-plan.md
- Story 3 : l'application hors de la maison et sur le web
- Inventaire de parité Domoticz
- Conception technique de l'epic E06 : application v1
- Se connecter avec son compte Google
- manifest.json
- tydom/tydom_test.go
- Moniteur
- Deploiement
- erreurMasquee
- Properties
- ADR-0009 : Commandes distantes par message direct IoT Core
- PublicAccessBlockConfiguration
- tsconfig.json
- with
- story-piloter-le-chauffage-par-tydom-plan.md
- Releveur
- api/api_test.go
- profils
- profils
- Statement
- app.json
- app/README.md
- Groupe
- Décisions de la story 2
- Piloter le chauffage par Tydom
- Lire les logs du hub à l'œil
- journal/robustesse_test.go
- freebox
- Story 4 : volets et chauffage
- Invariants and decisions
- Connaître la phase de la journée et le mode du domicile
- Ergonomie de l'epic E06 : application v1
- La famille voit et pilote la maison depuis l'application NestorIA
- Décisions de la story 4
- lireDeclencheur
- Charger
- NestorIA — Expérience
- nouveauBancPont
- emetteur
- Piloter les volets et le chauffage selon la phase, le mode et la présence
- Déploiement : règles et tests
- .vuesPieces
- demarrerSurveillance
- Régler le chauffage et faire taire une ouverture oubliée
- Piloter des groupes natifs
- Mesure
- Le hub pilote les équipements Zigbee par Zigbee2MQTT
- Consulter et piloter toute la maison à distance
- story-consulter-et-piloter-toute-la-maison-a-distance-plan.md
- Piloter la maison de l'extérieur, sur téléphone et sur le web
- Story seam contracts
- NestorIA
- arch-epic-application-v1.md
- domaine.test.ts
- story-superviser-les-equipements-la-carte-zigbee-et-le-raspberry-pi-plan.md
- nestor-ia-tydom-tls/main_test.go
- story-voir-ce-qui-ne-va-pas-dans-la-maison-lot2-plan.md
- Éclairer la maison selon la phase et la présence
- gestionnaire
- Annoncer
- OriginAccessControlConfig
- .publierPont
- Hub NestorIA
- .lire
- net/http.ResponseWriter
- story-piloter-la-maison-de-l-exterieur-sur-telephone-et-sur-le-web-plan.md
- construction
- Décisions
- story-piloter-les-vrais-equipements-zigbee-par-deconz-plan.md
- jetonAbonnement
- ADR-0014 : Application Android et web avec Expo et React Native
- ADR-0015 : L'API locale du hub, relayée à distance
- steps
- workflow_run
- Story seam contracts
- story-voir-ce-qui-ne-va-pas-dans-la-maison-plan.md
- story-eclairer-la-maison-selon-la-phase-et-la-presence-plan.md
- ADR-0001 : Go pour le hub et les services cloud
- ADR-0003 : Signal bidirectionnel via signal-cli sur AWS
- Story 6 : fiabiliser le pilotage local
- ADR-0007 : connexion native à la box Tydom, chiffrement ancien isolé dans un relais
- story-connaitre-la-presence-et-la-connexion-par-la-freebox-plan.md
- story-piloter-les-volets-par-tydom-plan.md
- Type
- AWS
- nouveau
- Fiabiliser le pilotage local du hub
- Piloter les volets par Tydom
- derniereEntree
- Properties
- ADR-0011 : Scénarios déclarés dans la configuration, repris à Domoticz story par story
- Décision
- ADR-0013 : Connexion Google par Cognito, comptes rattachés à l'avance
- distant.yaml
- probleme
- ADR-0002 : Zigbee2MQTT, bascule en une fois sur la ConBee III
- GoogleSecret
- ADR-0006 : pilotage transitoire des équipements Zigbee par l'API REST de deCONZ
- ADR-0004 : Hub local + AWS comme plan de contrôle
- GoogleClient
- HubId
- Limite
- RetoursConnexion
- AdresseWeb
- Certificat
- EndpointIoT
- Google
- ADR-0014 : Application Android et web avec Expo et React Native
- Story seam contracts
- .Traiter
- NestorIA
- story-fiabiliser-le-pilotage-local-du-hub-plan.md
- messages/messages.go
- reponseDistante
- .commanderGroupe
- Sauvegarde
- Statut
- Piece
- ADR-0005 : Jetons d'identité émis et vérifiés par le hub
- relayer
- .publierPont
- Hub NestorIA
- hub
- masquerFichiers
- ADR-0002 : Zigbee2MQTT, bascule en une fois sur la ConBee III
- ADR-0006 : pilotage transitoire des équipements Zigbee par l'API REST de deCONZ
- pilote

## God Nodes (most connected - your core abstractions)
1. `Serveur` - 70 edges
2. `appeler()` - 57 edges
3. `Equipement` - 53 edges
4. `Registre` - 51 edges
5. `Adaptateur` - 49 edges
6. `Capacite` - 49 edges
7. `Charger()` - 47 edges
8. `Adaptateur` - 43 edges
9. `Etat` - 39 edges
10. `with` - 38 edges

## Surprising Connections (you probably didn't know these)
- `Code Map` --references--> `onglet()`  [INFERRED]
  _bmad-output/initiative-nestor-ia/tickets/epic-application-v1/tickets/story-voir-ce-qui-ne-va-pas-dans-la-maison-plan.md → tests/playwright/tests/application-web.spec.ts
- `Supervision Zigbee` --references--> `meilleurLien()`  [INFERRED]
  docs/hub/api.md → composants/app/src/domaine/zigbee.ts
- `Entrée du journal` --references--> `appareil`  [INFERRED]
  docs/hub/api.md → composants/hub/internal/simulateur/simulateur.go
- `Vérification de conception` --references--> `Mesure`  [INFERRED]
  _bmad-output/initiative-nestor-ia/tickets/epic-socle-du-hub/tickets/story-superviser-les-equipements-la-carte-zigbee-et-le-raspberry-pi-plan.md → composants/hub/internal/modele/statut.go
- `Codebase grounding` --references--> `Instantane`  [INFERRED]
  _bmad-output/initiative-nestor-ia/tickets/epic-socle-du-hub/arch-epic-socle-du-hub/arch-epic-socle-du-hub.md → composants/hub/internal/modele/modele.go

## Import Cycles
- 2-file cycle: `composants/hub/internal/distant/distant_test.go -> composants/hub/internal/distant/messages_test.go -> composants/hub/internal/distant/distant_test.go`
- 2-file cycle: `composants/hub/internal/scenarios/bouton_test.go -> composants/hub/internal/scenarios/scenarios_test.go -> composants/hub/internal/scenarios/bouton_test.go`

## Communities (304 total, 27 thin omitted)

### Community 0 - "nestor-ia-hub/main.go"
Cohesion: 0.07
Nodes (17): cleDistante, cleRecu, demandeValeur, Ouverture, TestValiderAdresse(), ValiderAdresse(), estDeconz(), TestIsolation() (+9 more)

### Community 1 - "net/http.ResponseWriter"
Cohesion: 0.20
Nodes (6): Route, Sauvegarde, Serveur, ecrireJSON(), TestRoutesOuvertesADistance(), Revendications

### Community 2 - "Journal"
Cohesion: 0.09
Nodes (42): Boundaries & Constraints, Code Map, Design Notes, I/O & Edge-Case Matrix, Implementation Notes, Intent, Plan Change Log, Review Triage Log (+34 more)

### Community 3 - "Resources"
Cohesion: 0.11
Nodes (18): DeletionPolicy, Properties, Type, UpdateReplacePolicy, Properties, Type, Properties, Type (+10 more)

### Community 4 - "deconz/deconz_test.go"
Cohesion: 0.12
Nodes (48): attendre(), commanderEnFond(), connecter(), demarrer(), demarrerSur(), evenementLumiere(), non(), oui() (+40 more)

### Community 5 - "testing.T"
Cohesion: 0.05
Nodes (68): Verification, commander(), demarrer(), TestCommandeEtReponse(), TestHubAbsent(), TestHubMuet(), TestIoTInjoignable(), TestExemples() (+60 more)

### Community 6 - "fusionner"
Cohesion: 0.06
Nodes (36): BRANCHE, GH_TOKEN, PR, SHA, concurrency, if, name, permissions (+28 more)

### Community 7 - "etat.tsx"
Cohesion: 0.05
Nodes (78): EcranEtat(), case_(), ICONES, st, Vue, jourEtHeure(), accorder(), Bilan (+70 more)

### Community 8 - "Moteur"
Cohesion: 0.14
Nodes (14): demarrerScenarios(), Motif(), connue(), declencheur(), Nouveau(), Scenario, Conditions, Execution (+6 more)

### Community 9 - "Service"
Cohesion: 0.08
Nodes (36): vueResultat, Vérification de conception, Codebase grounding, Boundaries & Constraints, Code Map, Implementation Notes, Intent, Tasks & Acceptance (+28 more)

### Community 10 - "Sauvegarde"
Cohesion: 0.17
Nodes (5): instant(), PhaseDuCycle, calendrier, Moteur, reglages

### Community 11 - "with"
Cohesion: 0.06
Nodes (31): with, aws-region, build-args, cache, cache-dependency-path, check-latest, context, exit-code (+23 more)

### Community 12 - "index.tsx"
Cohesion: 0.08
Nodes (51): Code Map, Code Map, EcranMaison(), allumage(), regler(), tuileEquipement(), tuileGroupe(), Etat() (+43 more)

### Community 13 - "Conception technique de l'epic E05 : accès distant"
Cohesion: 0.14
Nodes (14): Assumptions, Component and state flows, Conception technique de l'epic E05 : accès distant, Context and inherited spine, Coût, Data schema and migrations, Déploiement, Open questions (+6 more)

### Community 14 - "attendreDispo"
Cohesion: 0.09
Nodes (22): AD-41 — Le hub envoie lui-même, par Firebase, AD-42 — Trois familles, trois façons de déranger, AD-43 — Une notification par alerte, même après une coupure, AD-44 — Les rappels d'ouverture viennent de la story 3.3, AD-45 — Un texte utile, et ce que Google voit, AD-46 — Chaque téléphone s'inscrit, à la maison ou dehors, AD-47 — Dans l'application : demander une fois, ouvrir au bon endroit, AD-48 — Internet coupé : l'essentiel, sans service permanent (+14 more)

### Community 16 - "environment"
Cohesion: 0.06
Nodes (33): NESTOR_IA_CHIFFREMENT_CLE, NESTOR_IA_DECONZ_CLE, NESTOR_IA_DECONZ_URL, NESTOR_IA_DISTANT_CERTIFICAT, NESTOR_IA_DISTANT_TECHNIQUE, NESTOR_IA_DISTANT_URL, NESTOR_IA_FREEBOX_URL, NESTOR_IA_HUB_ID (+25 more)

### Community 17 - "mesure_latence_domoticz.py"
Cohesion: 0.16
Nodes (8): appel(), etat(), main(), commander(), main(), p95(), hote_local(), _hote_local()

### Community 18 - "groups"
Cohesion: 0.07
Nodes (28): update-types, update-types, update-types, prefix, update-types, update-types, actions-mineures, app-mineures (+20 more)

### Community 19 - "DistributionConfig"
Cohesion: 0.08
Nodes (24): ErrorCachingMinTTL, ErrorCode, ResponseCode, ResponsePagePath, CachePolicyId, Compress, ResponseHeadersPolicyId, TargetOriginId (+16 more)

### Community 20 - "Parameters"
Cohesion: 0.18
Nodes (11): Description, NoEcho, Type, Description, Type, Description, Type, Parameters (+3 more)

### Community 21 - "demarrerSurveillance"
Cohesion: 0.15
Nodes (14): Alerte, Cible, Rappels, Registre, meme(), Nouveau(), TestElagage(), TestLogs() (+6 more)

### Community 22 - "Conception technique de l'epic E03 : scénarios, mode et présence"
Cohesion: 0.13
Nodes (15): Analyse critique et alternatives, API, Assumptions, Codebase grounding, Component and state flows, Conception technique de l'epic E03 : scénarios, mode et présence, Context and inherited spine, Data schema and migrations (+7 more)

### Community 23 - "app/package.json"
Cohesion: 0.04
Nodes (68): config, dependencies, expo@^58.1.5, expo-auth-session@~58.0.21, expo-build-properties@~58.0.12, expo-camera@~58.0.15, expo-constants@~58.0.16, expo-crypto@~58.0.9 (+60 more)

### Community 24 - "Inconnu"
Cohesion: 0.35
Nodes (4): TestAiguillageParProtocole(), TestProtocoleSansAdaptateur(), Inconnu, fausse

### Community 25 - "Adaptateur"
Cohesion: 0.10
Nodes (16): TestAbonnementNonConfirme(), TestAccusePosterieurALEnvoi(), TestPerteSignaleeApresReconnexion(), TestEmisLe(), TestRestaurer(), copie(), emisLe(), lireDispo() (+8 more)

### Community 26 - "Adaptateur"
Cohesion: 0.06
Nodes (28): lireHoteTydom(), Compter(), NormaliserIdentifiant(), aleatoire(), borner(), connecter(), lireCorps(), lireEtats() (+20 more)

### Community 27 - "io.Writer"
Cohesion: 0.15
Nodes (21): Code Map, coupe, preparerDistant(), drapeaux(), emettreJeton(), env(), lancer(), afficherQR() (+13 more)

### Community 28 - "Le hub pilote les volets et le chauffage par la box Tydom"
Cohesion: 0.10
Nodes (18): Boundaries, Description, Done when, Invariants, Le hub pilote les volets et le chauffage par la box Tydom, Notes, OKRs, Outcome (+10 more)

### Community 29 - "Outputs"
Cohesion: 0.12
Nodes (16): Value, Description, Value, Value, Value, Value, Outputs, AdresseApi (+8 more)

### Community 30 - "Box"
Cohesion: 0.70
Nodes (4): goCmd(), suffixe(), TestDependances(), TestReglageDesProgrammes()

### Community 31 - "Entree"
Cohesion: 0.24
Nodes (15): attendre(), commande(), monter(), TestCertificatOuAutoriteInconnus(), TestCommandeDistanteConfirmeeEtJournalisee(), TestCommandeDistanteRefusee(), TestEchecDEquipement(), TestHubArreteNAttendRien() (+7 more)

### Community 32 - "Capacite"
Cohesion: 0.09
Nodes (20): vueEquipement, depuisDeconz(), TestConversions(), versDeconz(), versLuminosite(), versNiveau(), TestCommandable(), proche() (+12 more)

### Community 33 - "nouvelleMaison"
Cohesion: 0.27
Nodes (13): nouvelleMaison(), TestAnneeEntiere(), TestChangementDHeure(), TestDecalageSoiree(), TestEtePasDeRetourEnArriereScene2bLua(), TestHorlogeNonSynchronisee(), TestJourneeAussitotScene2aLua(), TestJoursDeReposJoursFeriesAPILua() (+5 more)

### Community 34 - "Properties"
Cohesion: 0.16
Nodes (18): Authorizers, Cognito, IdentitySource, JwtConfiguration, Properties, Type, Commander, Lire (+10 more)

### Community 35 - "environment"
Cohesion: 0.09
Nodes (26): CI, NESTOR_IA_BIN, NESTOR_IA_BROKER, NESTOR_IA_CHIFFREMENT_CLE, NESTOR_IA_CONFIG, NESTOR_IA_DECONZ_URL, NESTOR_IA_DISTANT_AUTORITE, NESTOR_IA_DISTANT_CERTIFICAT (+18 more)

### Community 36 - "maison.tsx"
Cohesion: 0.05
Nodes (73): expo-alternate-app-icons@11.0.0, appeler(), DELAI_COMMANDE, DELAI_COMMANDE_DISTANTE, DELAI_LECTURE, DELAI_LECTURE_DISTANTE, Options, Reponse (+65 more)

### Community 37 - "affichage.ts"
Cohesion: 0.10
Nodes (40): apparence(), EcranAlertes(), FILTRES, abreges, Cadre(), client, Ecrans(), ONGLETS (+32 more)

### Community 38 - "Budget"
Cohesion: 0.11
Nodes (18): BudgetLimit, BudgetName, BudgetType, CostFilters, Properties, TimeUnit, Type, Amount (+10 more)

### Community 39 - "Properties"
Cohesion: 0.09
Nodes (23): Autres, Properties, AccessTokenValidity, AllowedOAuthFlows, AllowedOAuthFlowsUserPoolClient, AllowedOAuthScopes, CallbackURLs, ClientName (+15 more)

### Community 40 - "Properties"
Cohesion: 0.14
Nodes (21): Variables, Properties, LogGroup, Properties, Architectures, CodeUri, Environment, FunctionName (+13 more)

### Community 41 - "Simulateur"
Cohesion: 0.30
Nodes (5): arrondi(), borne(), TestArretRepete(), appareil, Simulateur

### Community 42 - "Modèle de données"
Cohesion: 0.10
Nodes (21): Adresses, Disponibilité, Fichiers du volume de données, Groupes (`groupes.yaml`), Hors inventaire, Identifiants, Mesure de pièce, Mesures déclarées (`mesures.yaml`) (+13 more)

### Community 43 - "steps"
Cohesion: 0.18
Nodes (22): steps, steps, steps, if, name, needs, runs-on, steps (+14 more)

### Community 44 - "Conception technique de l'epic E04 : bascule Zigbee2MQTT"
Cohesion: 0.05
Nodes (40): AD-10 — La sauvegarde contient le réseau Zigbee, AD-11 — deCONZ arrêté, pas supprimé, AD-12 — Domoticz reste allumé pour le Linky et l'ancien historique, AD-1 — Réseau Zigbee neuf, AD-2 — L'adresse est l'IEEE, jamais un nom, AD-3 — Une bascule = une PR, AD-4 — Le hub démarre sans broker, AD-5 — Un message retenu n'est pas une preuve de vie (+32 more)

### Community 45 - "index.tsx"
Cohesion: 0.12
Nodes (25): borner(), Cadran, cadran(), COURSE, DEBUT, degres(), etatChauffage(), hhmm() (+17 more)

### Community 46 - "freebox/faux/faux.go"
Cohesion: 0.20
Nodes (9): ecrire(), erreur(), aleatoire(), Nouvelle(), refus(), repondre(), succes(), Etat (+1 more)

### Community 47 - "with"
Cohesion: 0.06
Nodes (34): defaults, env, if, name, runs-on, steps, run, CLES (+26 more)

### Community 48 - "Properties"
Cohesion: 0.09
Nodes (23): ServerSideEncryptionConfiguration, Rules, LogFilePrefix, BucketEncryption, BucketName, LifecycleConfiguration, LoggingConfiguration, PublicAccessBlockConfiguration (+15 more)

### Community 49 - "nouveauBanc"
Cohesion: 0.07
Nodes (57): Carte(), carte(), ESTOMPE, ICONES, Ligne(), st, Action, actionCourte() (+49 more)

### Community 50 - "Config"
Cohesion: 0.15
Nodes (27): vueProfil, fichiersConfig(), Charger(), ligne(), lire(), lirePoint(), nomsProtocoles(), TestConfigurationsDuDepot() (+19 more)

### Community 51 - "context.Context"
Cohesion: 0.08
Nodes (21): masquerMaillage(), code(), Nouveau(), TestAutorisationEtReleve(), TestCertificats(), ValiderURL(), Source, source (+13 more)

### Community 52 - "API locale du hub"
Cohesion: 0.12
Nodes (17): API distante (AWS), API locale du hub, Chauffage, Commander, Configuration (écran technique), Entrée du journal, Erreurs, Groupes (+9 more)

### Community 53 - "TestAutoriserTydom"
Cohesion: 0.12
Nodes (22): lireOuvertures(), Duree(), Nouvelle(), prochain(), nouvelle(), TestCapteurPerdu(), TestDelaisParOuverture(), TestDevicesOuvertures() (+14 more)

### Community 54 - "configurerFreebox"
Cohesion: 0.12
Nodes (17): Boundaries & Constraints, Code Map, Design Notes, I/O & Edge-Case Matrix, Implementation Notes, Intent, Plan Change Log, Review Triage Log (+9 more)

### Community 55 - "jobs"
Cohesion: 0.12
Nodes (17): defaults, name, runs-on, defaults, name, runs-on, run, jobs (+9 more)

### Community 56 - ".lire"
Cohesion: 0.36
Nodes (5): premiereErreur(), succesDeconz(), TestCleMasquee(), client, erreurDeconz

### Community 57 - "Properties"
Cohesion: 0.14
Nodes (14): email, email_verified, username, Condition, Properties, Type, AttributeMapping, ProviderDetails (+6 more)

### Community 58 - "Moteur"
Cohesion: 0.16
Nodes (13): lirePhase(), lireSoiree(), TestPhasesDuDepot(), calendrierMaison(), h(), fichierPhases, phaseYAML, Calendrier (+5 more)

### Community 59 - "relais.mjs"
Cohesion: 0.11
Nodes (15): acces, auteur, codes, cognito(), distant, hub, json(), modele (+7 more)

### Community 60 - "zigbee"
Cohesion: 0.09
Nodes (22): pieceId, plan, ouvertures, alerteSecondes, equipementId, rappelsSecondes, x, y (+14 more)

### Community 61 - "Properties"
Cohesion: 0.11
Nodes (18): AllowAdminCreateUserOnly, DeletionPolicy, Properties, Type, UpdateReplacePolicy, PreSignUp, AdminCreateUserConfig, AutoVerifiedAttributes (+10 more)

### Community 62 - "Statement"
Cohesion: 0.14
Nodes (17): Version, MinimumLength, RequireLowercase, RequireNumbers, RequireUppercase, PasswordPolicy, PolicyName, AssumeRolePolicyDocument (+9 more)

### Community 63 - "NestorIA : architecture cible"
Cohesion: 0.14
Nodes (14): 10. Feuille de route, 11. Thématiques à approfondir (entrées BMAD), 12. Questions ouvertes, 1. Résumé et recommandation, 2. Existant et problèmes, 3. Exigences et principes, 4. Solution cible, 5. Langages (+6 more)

### Community 64 - "env"
Cohesion: 0.13
Nodes (16): env, AWS_REGION, COURRIEL_ALERTES, DEMANDE_CERTIFICAT, EMPREINTE, FORCER, GOOGLE_CLIENT, GOOGLE_SECRET (+8 more)

### Community 65 - "zigbee"
Cohesion: 0.09
Nodes (22): pieceId, plan, ouvertures, alerteSecondes, equipementId, rappelsSecondes, x, y (+14 more)

### Community 67 - "Story 2 : piloter des groupes"
Cohesion: 0.14
Nodes (14): AD-18 — Une prise qui alimente une lumière est une `lumiere_switch` [ADOPTED], AD-19 — État calculé à la lecture, sur les équipements disponibles, AD-20 — Une commande par équipement final, toutes en même temps, AD-21 — Lumière coupée au mur : signalée, pas en échec [ADOPTED], AD-22 — `commandeId` rattache les membres au groupe, API, Commande d'un groupe, Constats dans l'existant (+6 more)

### Community 68 - "Décisions"
Cohesion: 0.15
Nodes (13): AD-32 — Une santé commune, lue par la passerelle, AD-33 — Pas d'alertes en cascade, AD-34 — Une route pour les deux cartes, le maillage en option, AD-35 — Raspberry Pi lu sans privilège, AD-36 — NAS suivi par la Freebox, AD-37 — Sauvegarde poussée par WebDAV [ADOPTED], AD-38 — Archive chiffrée, sans la clé des jetons, AD-39 — Statuts, mesures et alertes : une forme, plusieurs producteurs (+5 more)

### Community 69 - "SecurityHeadersConfig"
Cohesion: 0.10
Nodes (20): ContentSecurityPolicy, Override, Override, Properties, Type, FrameOption, Override, ResponseHeadersPolicyConfig (+12 more)

### Community 70 - "story-basculer-les-equipements-zigbee-sur-zigbee2mqtt-plan.md"
Cohesion: 0.15
Nodes (12): Boundaries & Constraints, Code Map, Design Notes, I/O & Edge-Case Matrix, Implementation Notes, Intent, Review Triage Log, Tasks & Acceptance (+4 more)

### Community 71 - "soleil.go"
Cohesion: 0.31
Nodes (12): Code Map, LirePosition(), coucher(), deg(), demiJour(), dureeDuJour(), leverSoleil(), partDeLEte() (+4 more)

### Community 72 - "Cle"
Cohesion: 0.14
Nodes (16): lireCle(), Preparer(), TestPreparerGardeLaCle(), archiver(), extraire(), archives(), ouvrir(), Restaurer() (+8 more)

### Community 73 - "Story 3 : consulter et piloter toute la maison à distance"
Cohesion: 0.12
Nodes (17): AD-19 — À distance, la même API qu'à la maison, AD-20 — Le hub garde la liste de ce qui est ouvert à distance, AD-21 — Des délais assez longs pour les volets, AD-22 — AWS d'abord, le hub ensuite, sans rien casser, AD-23 — L'état d'AWS vu par le hub, AD-24 — Une seule mise à jour du hub, qu'une PR suffit à annuler, Ce qui manque aujourd'hui, Coût (+9 more)

### Community 74 - "plan-1-5-corrections-revue.md"
Cohesion: 0.17
Nodes (11): Boundaries & Constraints, Code Map, Design Notes, I/O & Edge-Case Matrix, Implementation Notes, Intent, Plan Change Log, Review Triage Log (+3 more)

### Community 75 - "scenarios"
Cohesion: 0.09
Nodes (21): equipementId, groupeId, marche, niveau, seulementAllumees, ete, hiver, heure (+13 more)

### Community 76 - "EnregistrerProtocole"
Cohesion: 0.14
Nodes (17): enregistrerProtocoles(), main(), TestMain(), EnregistrerProtocole(), TestMain(), TestRegistreDesProtocoles(), TestInventaireReel(), deconzSeuls() (+9 more)

### Community 77 - "time.Time"
Cohesion: 0.10
Nodes (23): deRepos(), JoursFeries(), paques(), TestJoursFeriesJoursFeriesAPILua(), meilleursLiens(), nomPasserelle(), prochain(), suivieDe() (+15 more)

### Community 78 - "equipements"
Cohesion: 0.12
Nodes (15): endpoint, nom, uniqueid, equipements, adresse, alias, id, murale (+7 more)

### Community 79 - "NestorIA : cahier des besoins (PRD)"
Cohesion: 0.18
Nodes (11): Carte des epics, Décisions reportées et risques, Invariants, Matrice des capacités, NestorIA : cahier des besoins (PRD), Noms partagés et interfaces, OKR, Parcours (+3 more)

### Community 80 - "Les administrateurs pilotent la maison de l'extérieur, sans port ouvert"
Cohesion: 0.18
Nodes (11): Boundaries, Description, Done when, Invariants, Les administrateurs pilotent la maison de l'extérieur, sans port ouvert, Notes, OKRs, Outcome (+3 more)

### Community 81 - "publication"
Cohesion: 0.13
Nodes (15): concurrency, group, ROLE, jobs, publication, name, permissions, contents (+7 more)

### Community 82 - "La maison suit la journée, le mode et la présence"
Cohesion: 0.18
Nodes (11): Boundaries, Description, Done when, Invariants, La maison suit la journée, le mode et la présence, Notes, OKRs, Outcome (+3 more)

### Community 83 - "Conception technique de l'epic E01 : socle du hub"
Cohesion: 0.17
Nodes (12): Assumptions, Codebase grounding, Component and state flows, Conception technique de l'epic E01 : socle du hub, Context and inherited spine, Data schema and migrations, Open questions, Spine impact and deferred (+4 more)

### Community 84 - "Le hub pilote en local des équipements simulés et la Freebox"
Cohesion: 0.18
Nodes (11): Boundaries, Description, Done when, Invariants, Le hub pilote en local des équipements simulés et la Freebox, Notes, OKRs, Outcome (+3 more)

### Community 85 - "equipements"
Cohesion: 0.13
Nodes (14): endpoint, uniqueid, equipements, adresse, alias, id, murale, nom (+6 more)

### Community 86 - "phases"
Cohesion: 0.18
Nodes (10): ete, hiver, fuseau, phases, cle, coucher, ete, ouvre (+2 more)

### Community 87 - "services"
Cohesion: 0.17
Nodes (11): configs, mosquitto, source, target, configs, content, image, networks (+3 more)

### Community 88 - "phases"
Cohesion: 0.18
Nodes (10): ete, hiver, fuseau, phases, cle, coucher, ete, ouvre (+2 more)

### Community 89 - "NestorIA remplace Domoticz sans regret"
Cohesion: 0.20
Nodes (10): Boundaries, Capabilities, Description, Done when, Invariants, NestorIA remplace Domoticz sans regret, Notes, OKRs (+2 more)

### Community 90 - "Invariants and decisions"
Cohesion: 0.18
Nodes (11): AD-10 — Adaptateur deCONZ isolé, retirable d'un bloc [ADOPTED], AD-1 — Une passerelle, un adaptateur, AD-2 — Adresse deCONZ sans cluster, AD-3 — Accusé par le flux d'événements, AD-4 — Flux coupé, équipements injoignables, AD-5 — deCONZ en lecture et état seulement, AD-6 — Clé deCONZ jamais visible, AD-7 — Une image de production, une image de test [ADOPTED] (+3 more)

### Community 91 - "Décisions"
Cohesion: 0.20
Nodes (10): AD-23 — Présence lue sur les associations Wi-Fi, AD-24 — Deux relevés complets pour Absents, un seul pour Présents, AD-25 — Adresses des téléphones hors du dépôt, AD-26 — Jeton Freebox chiffré, clé dans Portainer, AD-27 — États conservés dans un fichier, jamais bloquant, AD-28 — Une alerte par condition, AD-29 — HTTPS local, certificat vérifié, AD-30 — Le Player seul, pas la TV [ADOPTED] (+2 more)

### Community 92 - "Story 3 : présence, Freebox et alertes"
Cohesion: 0.20
Nodes (10): API, Constats dans l'existant, Déploiement, Lecture de la Freebox, Modèle de données, Passage en Absents, Recette sur le Pi, Sans décision à prendre (+2 more)

### Community 93 - "Story 6 : régler le chauffage et faire taire une ouverture oubliée"
Cohesion: 0.14
Nodes (14): AD-51 — Un onglet « Températures », seul endroit du cadran, AD-52 — Un réglage terminé, une seule commande, AD-53 — Montrer la demande, puis la confirmation, AD-54 — Les limites viennent du hub, AD-55 — Le prochain réglage automatique est annoncé, AD-56 — « Laisser ouvert » là où l'on voit l'ouverture, AD-57 — Des mesures datées, et des onglets qui tiennent, Constats de la story 6 (+6 more)

### Community 94 - "Type"
Cohesion: 0.12
Nodes (15): Description, Invariants & Boundaries, Notes, Approche, Journal des changements de plan, Notes d'implémentation, Plan de build, story 3.3, Relecture (+7 more)

### Community 95 - "Adaptateur"
Cohesion: 0.07
Nodes (30): adresseDe(), heureDeconz(), ignoree(), joignable(), rattachee(), satisfait(), TestRattachement(), copie() (+22 more)

### Community 96 - "CreerFournisseur"
Cohesion: 0.20
Nodes (10): AllowedValues, Default, Description, Type, Default, Description, Type, Parameters (+2 more)

### Community 97 - "aws"
Cohesion: 0.13
Nodes (16): environment, if, name, needs, permissions, runs-on, aws, publication (+8 more)

### Community 98 - "hub.yml"
Cohesion: 0.11
Nodes (17): concurrency, cancel-in-progress, group, env, CHEMINS_PUBLICATION, IMAGE_HUB, default, description (+9 more)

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
Cohesion: 0.05
Nodes (38): AD-10 — Supervision commune, dans les deux ordres de build, AD-11 — Box traitée comme non sûre, AD-12 — Essayer la consigne avant de la commander, AD-13 — Le hors gel est une consigne de 10 °C, AD-14 — Demande visible jusqu'à la confirmation, AD-15 — Seules des valeurs plausibles et à jour, AD-16 — Thermostat supervisé comme un capteur climat, AD-1 — Adaptateur natif, essayé d'abord sur la vraie box (+30 more)

### Community 106 - "Connaître la présence et la connexion par la Freebox"
Cohesion: 0.25
Nodes (7): Connaître la présence et la connexion par la Freebox, Description, Invariants & Boundaries, Notes, References, Requirements, Verification

### Community 107 - "Fiabiliser la confirmation des commandes deCONZ"
Cohesion: 0.25
Nodes (7): Description, Fiabiliser la confirmation des commandes deCONZ, Invariants & Boundaries, Notes, References, Requirements, Verification

### Community 108 - "integration/groupes_test.go"
Cohesion: 0.14
Nodes (21): Nouveau(), bancTydom(), bancZ2M(), nouveauBanc(), TestBouton(), TestBoxTydomMuette(), TestBoxTydomNonAutorisee(), TestCapteurInjoignableZigbeeHealthLua() (+13 more)

### Community 109 - "Piloter en local un équipement simulé"
Cohesion: 0.25
Nodes (7): Description, Invariants & Boundaries, Notes, Piloter en local un équipement simulé, References, Requirements, Verification

### Community 110 - "Piloter les vrais équipements Zigbee par deCONZ"
Cohesion: 0.25
Nodes (7): Description, Invariants & Boundaries, Notes, Piloter les vrais équipements Zigbee par deCONZ, References, Requirements, Verification

### Community 111 - "Superviser les équipements, la carte Zigbee et le Raspberry Pi"
Cohesion: 0.25
Nodes (7): Description, Invariants & Boundaries, Notes, References, Requirements, Superviser les équipements, la carte Zigbee et le Raspberry Pi, Verification

### Community 112 - "Story 2 : se connecter avec son compte Google"
Cohesion: 0.17
Nodes (10): Nouveau(), nouveauBanc(), TestCertificatEtReglages(), TestRestauration(), TestSauvegardeEnEchec(), TestSauvegardeQuotidienne(), TestSauvegardeZigbee(), fichier (+2 more)

### Community 113 - "Mesure"
Cohesion: 0.10
Nodes (21): Properties, Type, Expression, Id, Label, MetricStat, ReturnData, Metric (+13 more)

### Community 114 - "Properties"
Cohesion: 0.15
Nodes (13): Properties, Type, Properties, Type, Action, PolicyName, Principal, SourceArn (+5 more)

### Community 115 - "groupes"
Cohesion: 0.25
Nodes (7): groupes, alias, famille, id, membres, nom, pieceId

### Community 116 - "portier_test.go"
Cohesion: 0.40
Nodes (12): TestGroupeADistance(), attendreGroupeDisponible(), commanderGroupe(), couper(), resultats(), TestCommandeDeGroupe(), TestEtatDeGroupe(), TestLumiereCoupeeAuMur() (+4 more)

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

### Community 122 - "Box"
Cohesion: 0.12
Nodes (12): ecrire(), Reglages, morceaux(), Nouvelle(), servirBox(), servirSur(), Appel, Box (+4 more)

### Community 123 - "groupes"
Cohesion: 0.25
Nodes (7): groupes, alias, famille, id, membres, nom, pieceId

### Community 124 - "story-fiabiliser-le-pilotage-local-du-hub-plan.md"
Cohesion: 0.14
Nodes (12): Boundaries & Constraints, Code Map, I/O & Edge-Case Matrix, Implementation Notes, Intent, Plan Change Log, Review Triage Log, Tasks & Acceptance (+4 more)

### Community 125 - "preparer-web.mjs"
Cohesion: 0.22
Nodes (5): lire(), page(), fs, path, { withAndroidManifest, withDangerousMod }

### Community 126 - "story-fiabiliser-la-confirmation-des-commandes-deconz-plan.md"
Cohesion: 0.20
Nodes (9): Boundaries & Constraints, Design Notes, I/O & Edge-Case Matrix, Implementation Notes, Intent, Plan Change Log, Review Triage Log, Tasks & Acceptance (+1 more)

### Community 127 - "Artefacts"
Cohesion: 0.50
Nodes (4): DeletionPolicy, Type, UpdateReplacePolicy, Artefacts

### Community 128 - "Statement"
Cohesion: 0.36
Nodes (8): Statement, Statement, Action, Condition, Effect, Principal, Resource, Sid

### Community 129 - "log/slog.Logger"
Cohesion: 0.10
Nodes (30): configurerDistant(), demarrerDistant(), adaptateurZ2M(), connecterZ2M(), delaiArret(), demarrerPasserelles(), servir(), servirJusquALArret() (+22 more)

### Community 130 - "story-lire-les-logs-du-hub-a-l-oeil-plan.md"
Cohesion: 0.20
Nodes (9): Boundaries & Constraints, Code Map, I/O & Edge-Case Matrix, Implementation Notes, Intent, Plan Change Log, Review Triage Log, Tasks & Acceptance (+1 more)

### Community 131 - "tests"
Cohesion: 0.29
Nodes (7): tests, command, depends_on, image, networks, volumes, working_dir

### Community 132 - "placer"
Cohesion: 0.15
Nodes (22): TestAlerteADistance(), TestVoletsADistance(), TestCarteZigbee(), alerte(), attendre(), mesureVaut(), presenceVaut(), simulerFreebox() (+14 more)

### Community 133 - "pieces"
Cohesion: 0.18
Nodes (10): pieces, alias, id, nom, ordre, plan, hauteur, largeur (+2 more)

### Community 134 - "Resources"
Cohesion: 0.22
Nodes (10): Properties, Type, Properties, Type, Bucket, ManagedPolicyName, PolicyDocument, Resources (+2 more)

### Community 135 - "stockage.web.ts"
Cohesion: 0.39
Nodes (8): Secret, cle(), effacer(), effacerSecret(), garder(), garderSecret(), lire(), lireSecret()

### Community 136 - "NAS"
Cohesion: 0.25
Nodes (7): configurerSauvegarde(), empreinte(), fermer(), lireEmpreinte(), Nouveau(), Acces, NAS

### Community 137 - "connecter"
Cohesion: 0.15
Nodes (13): AD-31 — Les routes du hub, sans les toucher, AD-32 — Un scénario, une place : sa phase, AD-33 — « Fait », « prévu » : lu, jamais deviné, AD-34 — Lire peu, et seulement à l'écran, AD-35 — Désactiver en deux gestes, sans confirmation, API et données, Constats, Déploiement (+5 more)

### Community 138 - "perimetre"
Cohesion: 0.33
Nodes (6): perimetre, publier, if, name, outputs, runs-on

### Community 139 - "pieces"
Cohesion: 0.18
Nodes (10): pieces, alias, id, nom, ordre, plan, hauteur, largeur (+2 more)

### Community 140 - "mesures"
Cohesion: 0.40
Nodes (4): mesures, cle, nom, nomFreebox

### Community 141 - ".Traiter"
Cohesion: 0.25
Nodes (8): Handler, refus, auteur(), entetes(), Canal, lire(), millisecondes(), conforme()

### Community 142 - "Moniteur"
Cohesion: 0.15
Nodes (13): AD-12 — Google passe par Cognito, AD-13 — Chaque compte Google est rattaché avant d'entrer, AD-14 — Un portier refuse tout compte inconnu, AD-15 — Google seul, sans mot de passe NestorIA, AD-16 — Le secret Google reste dans GitHub et Cognito, AD-17 — La CI ne touche qu'à l'annuaire de NestorIA, AD-18 — Contrat de connexion pour l'application (E06), Ce qui change, ce qui ne change pas (+5 more)

### Community 143 - "Properties"
Cohesion: 0.26
Nodes (7): fauxAWS(), preparerFauxAWS(), Demarrer(), ChargerAutorite(), modele(), NouvelleAutorite(), Autorite

### Community 144 - "story-piloter-les-vrais-equipements-zigbee-par-deconz-plan.md"
Cohesion: 0.23
Nodes (11): chargerOuCreerCle(), demarrer(), envOu(), portLibre(), Charger(), Generer(), KIDDe(), poser() (+3 more)

### Community 145 - "adr/README.md"
Cohesion: 0.16
Nodes (3): deploy/pi/, Architecture Decision Records, parcours.sh script

### Community 146 - "story-connaitre-la-phase-de-la-journee-et-le-mode-du-domicile-plan.md"
Cohesion: 0.08
Nodes (22): demandeCommande, Boundaries & Constraints, Code Map, Design Notes, Implementation Notes, Intent, Plan Change Log, Review Triage Log (+14 more)

### Community 147 - "Instantane"
Cohesion: 0.13
Nodes (13): muetSur, Pilote, pilote, adresseLibre(), demarrerBroker(), equipementReel(), TestCoupureEtRetourDuBroker(), TestEtatAnterieurSansAccuse() (+5 more)

### Community 148 - "faux"
Cohesion: 0.19
Nodes (6): main(), Nouveau(), reste(), SujetCommandes(), SujetReponse(), Canal

### Community 149 - "tydom"
Cohesion: 0.15
Nodes (13): subnet, config, internal, ipam, ipv4_address, nestor-ia, tydom, cap_drop (+5 more)

### Community 150 - "mesures"
Cohesion: 0.40
Nodes (4): mesures, cle, nom, nomFreebox

### Community 151 - "Décisions"
Cohesion: 0.18
Nodes (11): AD-44 — Une ligne de texte façon Logback, plus de JSON, AD-45 — Onze rubriques, fixées dans le code, AD-46 — Alertes dans les logs, AD-47 — Commandes : une ligne par demande, AD-48 — Des noms, et du texte étranger échappé, Constats dans l'existant, Décisions, Exemple (+3 more)

### Community 152 - "Invariants and decisions"
Cohesion: 0.13
Nodes (15): AD-10 — La couleur appartient au profil, dans la configuration du hub (demandé par VinZ & Caro le 23/12/2026), AD-11 — Le plan de l'appartement vient de la configuration du hub (validé par VinZ & Caro le 23/12/2026), AD-12 — Le hub donne la gravité de chaque alerte (filtre et classement validés par VinZ & Caro le 23/12/2026), AD-13 — Le hub donne sa version par l'API (validé par VinZ & Caro le 23/12/2026), AD-14 — L'icône suit le profil (validé par VinZ & Caro le 23/12/2026), AD-1 — Expo et React Native, pour Android et le web, AD-2 — Le contrat du hub est la seule source des types, AD-3 — Interroger le hub, pas de flux permanent (+7 more)

### Community 154 - "main"
Cohesion: 0.33
Nodes (9): attendreArret(), env(), fausseFreebox(), fauxDeconz(), fauxNas(), main(), simulateurZ2M(), fausseTydom() (+1 more)

### Community 156 - ".relayer"
Cohesion: 0.23
Nodes (5): decoder(), estID(), horsEcheance(), probleme(), ReponseRequete

### Community 165 - "eq"
Cohesion: 0.24
Nodes (13): Design Notes, TestConfigurationInvalide(), DepuisZ2M(), commande(), eq(), TestCapacitesHorsEquipementIgnorees(), TestCapteurClimatDevicesTempHumidityLua(), TestMarche() (+5 more)

### Community 166 - "nas"
Cohesion: 0.29
Nodes (7): cap_drop, command, image, networks, read_only, security_opt, nas

### Community 167 - "story-se-connecter-avec-son-compte-google-plan.md"
Cohesion: 0.17
Nodes (11): Boundaries & Constraints, Code Map, Design Notes, I/O & Edge-Case Matrix, Implementation Notes, Intent, Plan Change Log, Review Triage Log (+3 more)

### Community 168 - "Story 2 : voir ce qui ne va pas"
Cohesion: 0.15
Nodes (13): AD-21 — Un onglet « État », AD-22 — L'application n'invente aucun état, AD-23 — Une panne de passerelle, une seule cause, AD-24 — Un schéma technique aux places fixes, AD-25 — Une carte Zigbee, avec le meilleur lien de chacun, AD-26 — Les écrans techniques à distance, sur interrupteur, AD-27 — Lire seulement ce qui est à l'écran, AD-28 — Deux livraisons (+5 more)

### Community 169 - "Story 2 : éclairage et moteur de scénarios"
Cohesion: 0.17
Nodes (12): API, Ce que la story 4 y ajoute, Constats dans l'existant, Déroulement, Journal, Mise en service, Modèle de données, Options pour le moteur (+4 more)

### Community 170 - "appeler"
Cohesion: 0.10
Nodes (46): attendreMesureMQTT(), commander(), mesuresParPiece(), signer(), TestAllumerLumiere(), TestCapaciteAbsente(), TestCapteurOuverture(), TestCommandeRemplacee() (+38 more)

### Community 171 - "attendre"
Cohesion: 0.18
Nodes (11): API, Ce que fera la maison, Constats dans l'existant, Décisions de VinZ & Caro, Déroulement, Hors de la story 3, Mise en service et recette sur le Pi de la story 3, Modèle de données (+3 more)

### Community 172 - "story-voir-et-piloter-la-maison-sur-le-wifi-plan.md"
Cohesion: 0.20
Nodes (9): Boundaries & Constraints, Code Map, Implementation Notes, Intent, Plan Change Log, Review Triage Log, Tasks & Acceptance, Verification (+1 more)

### Community 173 - "Story 3 : l'application hors de la maison et sur le web"
Cohesion: 0.15
Nodes (13): AD-15 — Local d'abord, choisi sans rien demander, AD-16 — Un rythme plus lent à distance, AD-17 — Connexion Google dans le navigateur, une fois par mois, AD-18 — La version web est un site statique sur AWS, AD-19 — La tablette : à distance d'abord, en local au retour, AD-20 — Ce que l'écran dit de l'accès, Ce qu'exige la connexion depuis l'extérieur, Données gardées sur l'appareil (+5 more)

### Community 174 - "Inventaire de parité Domoticz"
Cohesion: 0.25
Nodes (8): Groupes (5), Hors équipements, Inventaire de parité Domoticz, Paramètres actuels des scénarios, Règles et scénarios à reproduire (32 scripts dzVents), Trois catégories, Équipements (22), État et supervision

### Community 175 - "Conception technique de l'epic E06 : application v1"
Cohesion: 0.11
Nodes (18): Assumptions, Ce que l'application lit et envoie, Codebase grounding, Component and state flows, Conception technique de l'epic E06 : application v1, Context and inherited spine, Data schema and migrations, Déploiement (+10 more)

### Community 176 - "Se connecter avec son compte Google"
Cohesion: 0.25
Nodes (7): Description, Invariants & Boundaries, Notes, References, Requirements, Se connecter avec son compte Google, Verification

### Community 177 - "manifest.json"
Cohesion: 0.17
Nodes (11): background_color, description, display, icons, id, lang, name, scope (+3 more)

### Community 178 - "tydom/tydom_test.go"
Cohesion: 0.15
Nodes (30): TestConsigneEnEchec(), TestConsigneNonConfirmee(), TestConsigneTydomHeatSetPointLua(), TestLectureTydomHeatGetTempLua(), TestThermostatSante(), TestThermostatValeursNonSures(), attendre(), dureesTest() (+22 more)

### Community 179 - "Moniteur"
Cohesion: 0.19
Nodes (7): presenceDe(), instant(), majeure(), phrasePresence(), Releve, Station, Moniteur

### Community 180 - "Deploiement"
Cohesion: 0.33
Nodes (6): config, ignore_checks, Metadata, Type, cfn-lint, Deploiement

### Community 182 - "Properties"
Cohesion: 0.17
Nodes (12): Properties, Type, AllowHeaders, AllowMethods, AllowOrigins, MaxAge, ThrottlingBurstLimit, ThrottlingRateLimit (+4 more)

### Community 183 - "ADR-0009 : Commandes distantes par message direct IoT Core"
Cohesion: 0.33
Nodes (6): ADR-0009 : Commandes distantes par message direct IoT Core, Alternatives, Conséquences, Contexte, Décision, Références

### Community 184 - "PublicAccessBlockConfiguration"
Cohesion: 0.40
Nodes (5): PublicAccessBlockConfiguration, BlockPublicAcls, BlockPublicPolicy, IgnorePublicAcls, RestrictPublicBuckets

### Community 185 - "tsconfig.json"
Cohesion: 0.25
Nodes (7): compilerOptions, allowImportingTsExtensions, noEmit, strict, extends, include, expo/tsconfig.base

### Community 186 - "with"
Cohesion: 0.15
Nodes (13): with, aws-region, cache, cache-dependency-path, if-no-files-found, mask-aws-account-id, name, node-version (+5 more)

### Community 187 - "story-piloter-le-chauffage-par-tydom-plan.md"
Cohesion: 0.13
Nodes (12): Tasks & Acceptance, Boundaries & Constraints, Code Map, I/O & Edge-Case Matrix, Implementation Notes, Intent, Plan Change Log, Review Triage Log (+4 more)

### Community 188 - "Releveur"
Cohesion: 0.20
Nodes (11): Nouveau(), pourcent(), ecrire(), ouvertes(), releveur(), TestMesures(), TestSeuils(), Options (+3 more)

### Community 189 - "api/api_test.go"
Cohesion: 0.42
Nodes (9): ordre(), relayer(), requete(), TestCommandeRelayee(), TestCorpsEnBase64(), TestEchecs(), TestLectureRelayee(), TestRefusSansEnvoi() (+1 more)

### Community 190 - "profils"
Cohesion: 0.33
Nodes (5): profils, alias, couleur, id, sujet

### Community 191 - "profils"
Cohesion: 0.33
Nodes (5): profils, alias, couleur, id, sujet

### Community 192 - "Statement"
Cohesion: 0.19
Nodes (13): Properties, Statement, PolicyDocument, Statement, Version, Bucket, PolicyDocument, Action (+5 more)

### Community 195 - "Groupe"
Cohesion: 0.16
Nodes (11): vueGroupe, CalculerEtatGroupe(), etatBinaire(), etatEntier(), TestCalculerEtatGroupe(), TestCalculerEtatGroupeVolets(), EtatGroupe, EtatMarche (+3 more)

### Community 196 - "Décisions de la story 2"
Cohesion: 0.18
Nodes (11): AD-10 — Un paquet `scenarios`, un seul chemin de commande, AD-11 — Un déclenchement part une fois, jamais en rattrapage, AD-12 — Un scénario agit, puis laisse la main, AD-13 — La vérification de 3 h se fie au dernier état connu, AD-14 — Un administrateur désactive un scénario sans mise à jour, AD-15 — L'exécution se mesure dans le journal, AD-16 — Sans heure sûre, seule la présence compte, AD-17 — Domoticz cède l'éclairage, et lui seul (+3 more)

### Community 197 - "Piloter le chauffage par Tydom"
Cohesion: 0.25
Nodes (7): Description, Invariants & Boundaries, Notes, Piloter le chauffage par Tydom, References, Requirements, Verification

### Community 198 - "Lire les logs du hub à l'œil"
Cohesion: 0.25
Nodes (7): Description, Invariants & Boundaries, Lire les logs du hub à l'œil, Notes, References, Requirements, Verification

### Community 199 - "journal/robustesse_test.go"
Cohesion: 0.20
Nodes (10): @usebruno/cli, description, devDependencies, @playwright/test@1.66.1, @usebruno/cli@4.4.0, name, private, scripts (+2 more)

### Community 200 - "freebox"
Cohesion: 0.29
Nodes (7): cap_drop, command, image, networks, read_only, security_opt, freebox

### Community 201 - "Story 4 : volets et chauffage"
Cohesion: 0.18
Nodes (11): API et journal, Ce que fera la maison, Choix de VinZ & Caro, Constats dans Domoticz, Déroulement, Hors de la story 4, Mise en service de la story 4, Modèle de données (+3 more)

### Community 202 - "Invariants and decisions"
Cohesion: 0.22
Nodes (9): AD-1 — La phase se calcule, AD-2 — Un cycle avance, il ne recule pas, AD-3 — Jours fériés calculés, sans internet, AD-4 — Coucher du soleil calculé dans le hub, AD-5 — Pas de phase sans horloge sûre, AD-6 — Le mode et l'Été sont deux valeurs indépendantes, changées par un administrateur, AD-7 — Un paquet `phases`, sans lien vers le pilotage, AD-8 — Statuts : une forme commune, compatible avec la story 1.4 (+1 more)

### Community 203 - "Connaître la phase de la journée et le mode du domicile"
Cohesion: 0.25
Nodes (7): Connaître la phase de la journée et le mode du domicile, Description, Invariants & Boundaries, Notes, References, Requirements, Verification

### Community 204 - "Ergonomie de l'epic E06 : application v1"
Cohesion: 0.15
Nodes (13): Accueil retenu, Ambiance retenue, Component and visual deltas, Context and inherited system, Ergonomie de l'epic E06 : application v1, Flows and journeys, Microcopy and accessibility, Mockups and visual references (+5 more)

### Community 205 - "La famille voit et pilote la maison depuis l'application NestorIA"
Cohesion: 0.18
Nodes (11): Boundaries, Description, Done when, Invariants, La famille voit et pilote la maison depuis l'application NestorIA, Notes, OKRs, Outcome (+3 more)

### Community 206 - "Décisions de la story 4"
Cohesion: 0.25
Nodes (8): AD-19 — La même grammaire, étendue, AD-20 — Une borne écarte un volet, elle ne change pas sa valeur, AD-21 — Le rejeu n'envoie que ce qui change, AD-22 — Une phase manquée n'est pas rattrapée, AD-23 — Le hub ne relance pas un chauffage arrêté, AD-24 — « Succès » veut dire accepté par la box, AD-25 — Domoticz ne décide plus rien pour la maison, Décisions de la story 4

### Community 207 - "lireDeclencheur"
Cohesion: 0.16
Nodes (14): lireHeure(), lireAction(), lireConditions(), lireDeclencheur(), verifierPhase(), verifierPresence(), motifScenario(), actionYAML (+6 more)

### Community 208 - "Charger"
Cohesion: 0.21
Nodes (16): ecrire(), ecrireGroupes(), ecrireMesures(), TestEmpreinte(), groupe(), TestGroupesFichierObligatoire(), TestGroupesImbriques(), TestGroupesInvalides() (+8 more)

### Community 209 - "NestorIA — Expérience"
Cohesion: 0.14
Nodes (14): Accessibility Floor, Component Patterns, Foundation, Information Architecture, Interaction Primitives, Key Flows, NestorIA — Expérience, Onglet État (story 2, proposé le 24/12/2026, à valider) (+6 more)

### Community 210 - "nouveauBancPont"
Cohesion: 0.31
Nodes (10): attendreQue(), nouveauBancPont(), TestAppairesEtHorsInventaire(), TestAppuis(), TestArchive(), TestCarteZigbeeMapLua(), TestDemandeSansReponse(), TestEtatRetenuDateDeSonEmission() (+2 more)

### Community 211 - "emetteur"
Cohesion: 0.25
Nodes (12): TestJetonHorlogeEnRetard(), emetteur(), revOK(), signer(), TestEmettreRefuse(), TestEmettreVerifier(), TestJetonsRefuses(), TestRevendicationsObligatoires() (+4 more)

### Community 212 - "Piloter les volets et le chauffage selon la phase, le mode et la présence"
Cohesion: 0.25
Nodes (7): Description, Invariants & Boundaries, Notes, Piloter les volets et le chauffage selon la phase, le mode et la présence, References, Requirements, Verification

### Community 213 - "Déploiement : règles et tests"
Cohesion: 0.40
Nodes (5): Application Android, AWS (accès distant), Déploiement : règles et tests, Règles à respecter, Tests de bout en bout

### Community 214 - ".vuesPieces"
Cohesion: 0.20
Nodes (9): Boundaries & Constraints, Design Notes, I/O & Edge-Case Matrix, Implementation Notes, Intent, Plan Change Log, Review Triage Log, Tasks & Acceptance (+1 more)

### Community 215 - "demarrerSurveillance"
Cohesion: 0.15
Nodes (22): optionsSauvegarde(), demarrerSurveillance(), enregistrerEtats(), etatsConserves(), TestEtatsConserves(), TestPositionMemoriseeConservee(), normaliser(), Ouvrir() (+14 more)

### Community 216 - "Régler le chauffage et faire taire une ouverture oubliée"
Cohesion: 0.25
Nodes (7): Description, Invariants & Boundaries, Notes, References, Requirements, Régler le chauffage et faire taire une ouverture oubliée, Verification

### Community 217 - "Piloter des groupes natifs"
Cohesion: 0.29
Nodes (6): Description, Invariants & Boundaries, Piloter des groupes natifs, References, Requirements, Verification

### Community 219 - "Mesure"
Cohesion: 0.15
Nodes (5): Machine, Supervision, Surveillance, Mesure, MesuresPi

### Community 220 - "Le hub pilote les équipements Zigbee par Zigbee2MQTT"
Cohesion: 0.10
Nodes (18): Boundaries, Description, Done when, Invariants, Le hub pilote les équipements Zigbee par Zigbee2MQTT, Notes, OKRs, Outcome (+10 more)

### Community 222 - "Consulter et piloter toute la maison à distance"
Cohesion: 0.25
Nodes (7): Consulter et piloter toute la maison à distance, Description, Invariants & Boundaries, Notes, References, Requirements, Verification

### Community 223 - "story-consulter-et-piloter-toute-la-maison-a-distance-plan.md"
Cohesion: 0.15
Nodes (12): 2026-12-24 — Review pass, 2026-12-24 — Review pass (étape B), Boundaries & Constraints, Code Map, Implementation Notes, Intent, Plan Change Log, Recette à distance (2026-12-24) (+4 more)

### Community 224 - "Piloter la maison de l'extérieur, sur téléphone et sur le web"
Cohesion: 0.25
Nodes (7): Description, Invariants & Boundaries, Notes, Piloter la maison de l'extérieur, sur téléphone et sur le web, References, Requirements, Verification

### Community 225 - "Story seam contracts"
Cohesion: 0.20
Nodes (10): overrides, css-what, csv-parse, domutils, @faker-js/faker, glob, minimatch, parse5 (+2 more)

### Community 226 - "NestorIA"
Cohesion: 0.17
Nodes (12): AD-10 — Dépense bornée, AD-11 — Liaison suivie comme une mesure, AD-1 — Message direct, jamais mis en attente, AD-2 — La fonction attend la réponse elle-même, AD-3 — Une commande vit 4 secondes, AD-4 — Un seul chemin de commande dans le hub, AD-5 — Le hub décide de ce qui est permis à distance, AD-6 — Comptes Cognito, Google ensuite, même identité (+4 more)

### Community 227 - "arch-epic-application-v1.md"
Cohesion: 0.25
Nodes (7): Description, Invariants & Boundaries, Notes, References, Requirements, Verification, Voir ce qui ne va pas dans la maison

### Community 228 - "domaine.test.ts"
Cohesion: 0.25
Nodes (7): Description, Invariants & Boundaries, Notes, References, Requirements, Verification, Être prévenu d'une alerte sur son téléphone

### Community 229 - "story-superviser-les-equipements-la-carte-zigbee-et-le-raspberry-pi-plan.md"
Cohesion: 0.18
Nodes (10): Boundaries & Constraints, Code Map, Implementation Notes, Intent, Relevé mémoire (AD-40), Tasks & Acceptance, Verification, Vérification de conception (+2 more)

### Community 230 - "nestor-ia-tydom-tls/main_test.go"
Cohesion: 0.20
Nodes (9): Boundaries & Constraints, I/O & Edge-Case Matrix, Implementation Notes, Intent, Plan Change Log, Review Triage Log, Tasks & Acceptance, Verification (+1 more)

### Community 231 - "story-voir-ce-qui-ne-va-pas-dans-la-maison-lot2-plan.md"
Cohesion: 0.15
Nodes (14): AD-29 — Un seul interrupteur, tenu par le hub, Boundaries & Constraints, Design Notes, I/O & Edge-Case Matrix, Implementation Notes, Intent, Plan Change Log, Review Triage Log (+6 more)

### Community 232 - "Éclairer la maison selon la phase et la présence"
Cohesion: 0.25
Nodes (7): Description, Invariants & Boundaries, Notes, References, Requirements, Verification, Éclairer la maison selon la phase et la présence

### Community 233 - "gestionnaire"
Cohesion: 0.18
Nodes (4): completer(), echapper(), interdit(), gestionnaire

### Community 234 - "Annoncer"
Cohesion: 0.25
Nodes (8): AD-40 — Les ouvertures surveillées sont déclarées avec leurs délais, AD-41 — L'état est relu chaque seconde, sans minuteur par ouverture, AD-42 — Un rappel est un fait du registre des alertes, AD-43 — Un capteur muet ne prouve rien, AD-44 — Au redémarrage, on reprend sans rafale, AD-45 — « Laisser ouvert » vaut jusqu'à la fermeture, AD-46 — Domoticz prévient jusqu'à la livraison des notifications, Décisions de la story 3

### Community 235 - "OriginAccessControlConfig"
Cohesion: 0.25
Nodes (8): Properties, Type, Name, OriginAccessControlOriginType, SigningBehavior, SigningProtocol, OriginAccessControlConfig, LecteurWeb

### Community 236 - ".publierPont"
Cohesion: 0.25
Nodes (7): Description, Invariants & Boundaries, Notes, References, Requirements, Suivre les scénarios et les activer ou désactiver, Verification

### Community 237 - "Hub NestorIA"
Cohesion: 0.25
Nodes (8): Properties, Type, DisplayName, Subscription, TopicName, MaisonMuette, Endpoint, Protocol

### Community 239 - "net/http.ResponseWriter"
Cohesion: 0.22
Nodes (8): Boundaries & Constraints, Design Notes, Implementation Notes, Intent, Recette sur le Pi (2026-12-23), Review Triage Log, Tasks & Acceptance, Vérification de conception

### Community 240 - "story-piloter-la-maison-de-l-exterieur-sur-telephone-et-sur-le-web-plan.md"
Cohesion: 0.17
Nodes (11): 2026-12-24 — Review pass, Boundaries & Constraints, Code Map, Implementation Notes, Intent, Plan Change Log, Recette à distance (2026-12-24), Review Triage Log (+3 more)

### Community 241 - "construction"
Cohesion: 0.29
Nodes (7): defaults, if, name, runs-on, run, construction, working-directory

### Community 242 - "Décisions"
Cohesion: 0.29
Nodes (7): Brand & Style, Colors, Components, Do's and Don'ts, Layout & Spacing, NestorIA — Design, Typography

### Community 243 - "story-piloter-les-vrais-equipements-zigbee-par-deconz-plan.md"
Cohesion: 0.15
Nodes (12): Boundaries & Constraints, Code Map, I/O & Edge-Case Matrix, Implementation Notes, Intent, Plan Change Log, Review Triage Log, Tasks & Acceptance (+4 more)

### Community 244 - "jetonAbonnement"
Cohesion: 0.20
Nodes (4): attendre(), attendreAbonnement(), clientAbonnement, jetonAbonnement

### Community 245 - "ADR-0014 : Application Android et web avec Expo et React Native"
Cohesion: 0.32
Nodes (3): jeton(), regler(), relier()

### Community 246 - "ADR-0015 : L'API locale du hub, relayée à distance"
Cohesion: 0.33
Nodes (6): ADR-0015 : L'API locale du hub, relayée à distance, Alternatives, Conséquences, Contexte, Décision, Références

### Community 247 - "steps"
Cohesion: 0.40
Nodes (6): steps, steps, if, name, run, uses

### Community 248 - "workflow_run"
Cohesion: 0.33
Nodes (6): on, workflow_dispatch, workflow_run, branches, types, workflows

### Community 249 - "Story seam contracts"
Cohesion: 0.29
Nodes (6): ADR-0019 : Notifications envoyées par le hub, par Firebase, Alternatives, Conséquences, Contexte, Décision, Références

### Community 250 - "story-voir-ce-qui-ne-va-pas-dans-la-maison-plan.md"
Cohesion: 0.20
Nodes (9): Boundaries & Constraints, I/O & Edge-Case Matrix, Implementation Notes, Intent, Plan Change Log, Review Triage Log, Tasks & Acceptance, Verification (+1 more)

### Community 251 - "story-eclairer-la-maison-selon-la-phase-et-la-presence-plan.md"
Cohesion: 0.38
Nodes (3): connecter(), google(), plan()

### Community 252 - "ADR-0001 : Go pour le hub et les services cloud"
Cohesion: 0.40
Nodes (5): ADR-0001 : Go pour le hub et les services cloud, Alternatives, Conséquences, Contexte, Décision

### Community 253 - "ADR-0003 : Signal bidirectionnel via signal-cli sur AWS"
Cohesion: 0.40
Nodes (5): ADR-0003 : Signal bidirectionnel via signal-cli sur AWS, Alternatives, Conséquences, Contexte, Décision

### Community 254 - "Story 6 : fiabiliser le pilotage local"
Cohesion: 0.32
Nodes (4): commander(), jeton(), onglet(), relier()

### Community 255 - "ADR-0007 : connexion native à la box Tydom, chiffrement ancien isolé dans un relais"
Cohesion: 0.40
Nodes (5): ADR-0007 : connexion native à la box Tydom, chiffrement ancien isolé dans un relais, Alternatives, Conséquences, Contexte, Décision

### Community 256 - "story-connaitre-la-presence-et-la-connexion-par-la-freebox-plan.md"
Cohesion: 0.20
Nodes (9): Boundaries & Constraints, Code Map, I/O & Edge-Case Matrix, Implementation Notes, Intent, Plan Change Log, Review Triage Log, Verification (+1 more)

### Community 257 - "story-piloter-les-volets-par-tydom-plan.md"
Cohesion: 0.25
Nodes (8): AD-11 — Arrêt dans l'ordre, commandes comprises, AD-12 — Connexion MQTT : même règle que deCONZ (AD-4), AD-13 — Accusé postérieur à l'envoi, AD-14 — Journal contrôlé avant la commande [ADOPTED], AD-15 — Journal borné et réparé à l'ouverture, AD-16 — Tolérance d'horloge sur l'émission seulement, AD-17 — Clé des jetons écrite puis mise en place, Décisions

### Community 258 - "Type"
Cohesion: 0.15
Nodes (13): lireAdresse(), protocole(), equipement(), CapacitesDe(), TestCapacitesParType(), LimitesDe(), etatInitial(), capteur() (+5 more)

### Community 259 - "AWS"
Cohesion: 0.29
Nodes (7): Description, Invariants & Boundaries, Notes, References, Requirements, Verification, Voir et piloter la maison depuis son téléphone, sur le Wi-Fi

### Community 260 - "nouveau"
Cohesion: 0.40
Nodes (7): nouveau(), TestAlertes(), TestPlayer(), TestPlayerDelai(), TestPresence(), TestRedemarrage(), banc

### Community 261 - "Fiabiliser le pilotage local du hub"
Cohesion: 0.25
Nodes (7): Description, Fiabiliser le pilotage local du hub, Invariants & Boundaries, Notes, References, Requirements, Verification

### Community 263 - "derniereEntree"
Cohesion: 0.12
Nodes (27): Code Map, Review Triage Log, TestAide(), etatDe(), attendrePutDeconz(), commanderDeconzEnFond(), controlerDeconz(), journalDeconz() (+19 more)

### Community 264 - "Properties"
Cohesion: 0.08
Nodes (26): Type, Properties, Type, DependsOn, Type, Type, Properties, Type (+18 more)

### Community 265 - "ADR-0011 : Scénarios déclarés dans la configuration, repris à Domoticz story par story"
Cohesion: 0.33
Nodes (6): ADR-0011 : Scénarios déclarés dans la configuration, repris à Domoticz story par story, Alternatives, Conséquences, Contexte, Décision, Références

### Community 266 - "Décision"
Cohesion: 0.20
Nodes (10): Appairage (une fois par téléphone), Articulation avec Cognito et AWS (ADR-0004), Clé du hub, Décision, Heure (OQ-15, pas de RTC), Jeton d'appareil (administrateur, plus tard enfant), Journal (INV-6), Pass invité (E07) (+2 more)

### Community 267 - "ADR-0013 : Connexion Google par Cognito, comptes rattachés à l'avance"
Cohesion: 0.33
Nodes (6): ADR-0013 : Connexion Google par Cognito, comptes rattachés à l'avance, Alternatives, Conséquences, Contexte, Décision, Références

### Community 269 - "distant.yaml"
Cohesion: 0.33
Nodes (5): AWSTemplateFormatVersion, Conditions, GoogleActif, Description, Transform

### Community 270 - "probleme"
Cohesion: 0.20
Nodes (12): vueAlerte, Code Map, Vérification de conception, Gravite(), TestGravite(), lireObjet(), methodeNonPrevue(), origine() (+4 more)

### Community 272 - "GoogleSecret"
Cohesion: 0.40
Nodes (5): Default, Description, NoEcho, Type, GoogleSecret

### Community 273 - "ADR-0006 : pilotage transitoire des équipements Zigbee par l'API REST de deCONZ"
Cohesion: 0.29
Nodes (7): API, Commande et arrêt, Constats dans le code livré, Déploiement, Modèle de données, Sans décision à prendre, Story 6 : fiabiliser le pilotage local

### Community 274 - "ADR-0004 : Hub local + AWS comme plan de contrôle"
Cohesion: 0.40
Nodes (5): ADR-0004 : Hub local + AWS comme plan de contrôle, Alternatives, Conséquences, Contexte, Décision

### Community 275 - "GoogleClient"
Cohesion: 0.50
Nodes (4): Default, Description, Type, GoogleClient

### Community 276 - "HubId"
Cohesion: 0.50
Nodes (4): AllowedPattern, Default, Type, HubId

### Community 277 - "Limite"
Cohesion: 0.50
Nodes (4): Default, Description, Type, Limite

### Community 278 - "RetoursConnexion"
Cohesion: 0.50
Nodes (4): RetoursConnexion, Default, Description, Type

### Community 279 - "AdresseWeb"
Cohesion: 0.67
Nodes (3): Description, Value, AdresseWeb

### Community 280 - "Certificat"
Cohesion: 0.67
Nodes (3): Description, Value, Certificat

### Community 281 - "EndpointIoT"
Cohesion: 0.67
Nodes (3): Description, Type, EndpointIoT

### Community 282 - "Google"
Cohesion: 0.67
Nodes (3): Description, Value, Google

### Community 284 - "ADR-0014 : Application Android et web avec Expo et React Native"
Cohesion: 0.33
Nodes (6): ADR-0014 : Application Android et web avec Expo et React Native, Alternatives, Conséquences, Contexte, Décision, Références

### Community 285 - "Story seam contracts"
Cohesion: 0.50
Nodes (4): API distante, Messages entre AWS et le hub, Refus et échecs, Story seam contracts

### Community 286 - ".Traiter"
Cohesion: 0.27
Nodes (8): main(), identifiant(), masquer(), evenement(), TestIdentifiantEtMasque(), TestRefusNeJournaliseNiNomNiAdresse(), TestSeulUnAdministrateurCreeUnProfil(), Handler

### Community 287 - "NestorIA"
Cohesion: 0.50
Nodes (4): Arborescence, Documentation, NestorIA, Nommage

### Community 288 - "story-fiabiliser-le-pilotage-local-du-hub-plan.md"
Cohesion: 0.22
Nodes (8): Boundaries & Constraints, I/O & Edge-Case Matrix, Implementation Notes, Intent, Plan Change Log, Tasks & Acceptance, Verification, Vérification de conception

### Community 289 - "messages/messages.go"
Cohesion: 0.36
Nodes (5): canal, Auteur, Commande, Reponse, reponse

### Community 293 - "Statut"
Cohesion: 0.40
Nodes (4): ComptageEquipements, Prochaine, Statut, Telephones

### Community 294 - "Piece"
Cohesion: 0.20
Nodes (9): Distante, vueMesure, vuePiece, Code Map, distanteDe(), lirePlan(), TestPlan(), Piece (+1 more)

### Community 295 - "ADR-0005 : Jetons d'identité émis et vérifiés par le hub"
Cohesion: 0.25
Nodes (8): ADR-0005 : Jetons d'identité émis et vérifiés par le hub, Alternatives, Conséquences, Contexte, Faiblesses connues et parades, Mise en œuvre, Reste à décider, Références

### Community 296 - "relayer"
Cohesion: 0.33
Nodes (5): configuration(), lireArguments(), main(), relayer(), TestArguments()

### Community 298 - "Hub NestorIA"
Cohesion: 0.33
Nodes (6): Arborescence, Hub NestorIA, Lancer en local, Pas encore fait, Règles de développement (toutes les stories), Tests

### Community 299 - "hub"
Cohesion: 0.50
Nodes (4): depends_on, image, ports, hub

### Community 300 - "masquerFichiers"
Cohesion: 0.67
Nodes (3): masquerFichiers(), TestMasquerFichiers(), Fichier

### Community 301 - "ADR-0002 : Zigbee2MQTT, bascule en une fois sur la ConBee III"
Cohesion: 0.33
Nodes (6): ADR-0002 : Zigbee2MQTT, bascule en une fois sur la ConBee III, Alternatives, Conséquences, Contexte, Décision, Plan de migration

### Community 302 - "ADR-0006 : pilotage transitoire des équipements Zigbee par l'API REST de deCONZ"
Cohesion: 0.40
Nodes (5): ADR-0006 : pilotage transitoire des équipements Zigbee par l'API REST de deCONZ, Alternatives, Conséquences, Contexte, Décision

## Knowledge Gaps
- **3 isolated node(s):** `github.com/vzwingma/NestorIA/composants/cloud`, `github.com/vzwingma/NestorIA/composants/hub`, `expo/tsconfig.base`
  These have ≤1 connection - possible missing edges or undocumented components. (Counts symbols only; 2018 node(s) total have ≤1 connection when file, concept and rationale nodes are included.)
- **27 thin communities (<3 nodes) omitted from report** — run `graphify query` to explore isolated nodes.

## Suggested Questions
_Questions this graph is uniquely positioned to answer:_

- **Why does `Code Map` connect `Piece` to `etat.tsx`, `story-voir-ce-qui-ne-va-pas-dans-la-maison-lot2-plan.md`?**
  _High betweenness centrality (0.081) - this node is a cross-community bridge._
- **What connects `github.com/vzwingma/NestorIA/composants/cloud`, `github.com/vzwingma/NestorIA/composants/hub`, `expo/tsconfig.base` to the rest of the system?**
  _3 weakly-connected nodes found - possible documentation gaps or missing edges._
- **Should `nestor-ia-hub/main.go` be split into smaller, more focused modules?**
  _Cohesion score 0.0681886313847573 - nodes in this community are weakly interconnected._
- **Why does `Disposition()` connect `etat.tsx` to `index.tsx`, `affichage.ts`, `Piece`?**
  _High betweenness centrality (0.081) - this node is a cross-community bridge._
- **Should `Journal` be split into smaller, more focused modules?**
  _Cohesion score 0.08743169398907104 - nodes in this community are weakly interconnected._
- **Why does `meilleurLien()` connect `etat.tsx` to `API locale du hub`, `story-voir-ce-qui-ne-va-pas-dans-la-maison-lot2-plan.md`?**
  _High betweenness centrality (0.065) - this node is a cross-community bridge._
- **Should `Resources` be split into smaller, more focused modules?**
  _Cohesion score 0.1111111111111111 - nodes in this community are weakly interconnected._