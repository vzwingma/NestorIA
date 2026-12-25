# Graph Report - nestoria  (2026-12-25)

## Corpus Check
- 453 files · ~403,867 words
- Verdict: corpus is large enough that graph structure adds value.
- Unclassified: 91 file(s) not represented in the graph (top: .bru 72, (none) 8, .toml 8)

## Summary
- 5283 nodes · 14693 edges · 313 communities (289 shown, 24 thin omitted)
- Extraction: 88% EXTRACTED · 12% INFERRED · 0% AMBIGUOUS · INFERRED: 1826 edges (avg confidence: 0.85)
- Token cost: 415,041 input · 0 output

## Graph Freshness
- Built from commit: `d73d5d13`
- Run `git rev-parse HEAD` and compare to check if the graph is stale.
- Run `graphify update .` after code changes (no API cost).

## Community Hubs (Navigation)
- go_pkg_time
- Serveur
- Box
- tydom/tydom_test.go
- deconz/deconz_test.go
- testing.T
- fusionner
- Autorite
- Moteur
- Entree
- Ouvrir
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
- Registre
- Conception technique de l'epic E03 : scénarios, mode et présence
- app/package.json
- Conception technique de l'epic E07 : accès invité par QR code
- Adaptateur
- Adaptateur
- io.Writer
- Le hub pilote les volets et le chauffage par la box Tydom
- Outputs
- relayer
- monter
- context.Context
- nouvelleMaison
- Properties
- environment
- maison.tsx
- index.tsx
- Budget
- Properties
- Properties
- Simulateur
- Modèle de données
- steps
- Invariants and decisions
- alertes.tsx
- freebox/faux/faux.go
- apk
- sync.Mutex
- nouveauBanc
- Charger
- context.Context
- API locale du hub
- types.ts
- Equipement
- jobs
- nouveauBanc
- Properties
- Restaurer
- story-fiabiliser-le-pilotage-local-du-hub-plan.md
- zigbee
- Properties
- Policies
- NestorIA : architecture cible
- env
- zigbee
- Liaison
- Story 2 : piloter des groupes
- Décisions
- Canal
- Liaison
- soleil.go
- Cle
- Mouvement
- plan-1-5-corrections-revue.md
- scenarios
- .lire
- Superviseur
- equipements
- NestorIA : cahier des besoins (PRD)
- Les administrateurs pilotent la maison de l'extérieur, sans port ouvert
- index.tsx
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
- ADR-0009 : Commandes distantes par message direct IoT Core
- connecter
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
- Calendrier
- Piloter en local un équipement simulé
- Piloter les vrais équipements Zigbee par deCONZ
- Un invité pilote la maison depuis son téléphone, sans rien installer
- optionsSauvegarde
- Mesure
- Properties
- groupes
- domaine.test.ts
- Properties
- Properties
- Fournisseur
- aws
- sim
- portier_test.go
- groupes
- Moniteur
- reseau-hub.js
- story-fiabiliser-la-confirmation-des-commandes-deconz-plan.md
- Artefacts
- Statement
- log/slog.Logger
- story-lire-les-logs-du-hub-a-l-oeil-plan.md
- tests
- attendre
- pieces
- Resources
- fausseTydom
- NAS
- context.Context
- perimetre
- pieces
- mesures
- Inconnu
- Moniteur
- .relayer
- Resources
- adr/README.md
- story-connaitre-la-phase-de-la-journee-et-le-mode-du-domicile-plan.md
- context.Context
- connexion.ts
- tydom
- mesures
- Décisions
- Invariants and decisions
- Erreur
- log/slog.Logger
- CLAUDE.md
- domaine.test.ts
- github.com/vzwingma/NestorIA/composants/cloud
- github.com/vzwingma/NestorIA/composants/hub
- Autorite
- nas
- story-se-connecter-avec-son-compte-google-plan.md
- Statement
- EnregistrerProtocole
- Instantane
- Canal
- story-voir-et-piloter-la-maison-sur-le-wifi-plan.md
- Story 3 : l'application hors de la maison et sur le web
- story-commander-une-lumiere-a-distance-plan.md
- Conception technique de l'epic E06 : application v1
- Se connecter avec son compte Google
- EnregistrerProtocole
- tydom/tydom_test.go
- Ouvrir
- Deploiement
- erreurMasquee
- .servirAPI
- arch-epic-scenarios-mode-presence.md
- PublicAccessBlockConfiguration
- tsconfig.json
- story-eclairer-la-maison-selon-la-phase-et-la-presence-plan.md
- Serveur
- .Traiter
- Properties
- profils
- profils
- distant.yaml
- app.json
- app/README.md
- schema.d.ts
- story-eclairer-la-maison-selon-la-phase-et-la-presence-plan.md
- Piloter le chauffage par Tydom
- Lire les logs du hub à l'œil
- Story 6 : fiabiliser le pilotage local
- freebox
- ADR-0011 : Scénarios déclarés dans la configuration, repris à Domoticz story par story
- NestorIA
- Connaître la phase de la journée et le mode du domicile
- Ergonomie de l'epic E06 : application v1
- La famille voit et pilote la maison depuis l'application NestorIA
- Type
- lireDeclencheur
- Alerte
- NestorIA — Expérience
- Conception technique de l'epic E04 : bascule Zigbee2MQTT
- Voir et piloter la maison depuis son téléphone, sur le Wi-Fi
- .listerMesuresTechniques
- story-piloter-les-vrais-equipements-zigbee-par-deconz-plan.md
- ADR-0005 : Jetons d'identité émis et vérifiés par le hub
- Conception technique de l'epic E04 : bascule Zigbee2MQTT
- Régler le chauffage et faire taire une ouverture oubliée
- eq
- story-piloter-en-local-un-equipement-simule-plan.md
- Le hub pilote les équipements Zigbee par Zigbee2MQTT
- messages/messages.go
- emisLe
- Variables
- portier_test.go
- NestorIA
- Être prévenu d'une alerte sur son téléphone
- domaine.test.ts
- Mesure
- HubId
- connecter
- AdresseHub
- Empreinte
- Google
- EcranAlertes
- arch-epic-application-v1.md
- nouveau
- .Traiter
- Mesure
- TestModeRefus
- nouveauBancPont
- Décisions
- Voir et piloter la maison depuis son téléphone, sur le Wi-Fi
- ecrire
- Serveur
- ADR-0015 : L'API locale du hub, relayée à distance
- Calendrier
- workflow_run
- Faux
- application-web.spec.ts
- NestorIA — Design
- ADR-0001 : Go pour le hub et les services cloud
- ADR-0003 : Signal bidirectionnel via signal-cli sur AWS
- Story 6 : fiabiliser le pilotage local
- ADR-0007 : connexion native à la box Tydom, chiffrement ancien isolé dans un relais
- story-piloter-le-chauffage-par-tydom-plan.md
- story-piloter-les-volets-par-tydom-plan.md
- RetoursConnexion
- Basculer les équipements Zigbee sur Zigbee2MQTT
- story-connaitre-la-presence-et-la-connexion-par-la-freebox-plan.md
- Fiabiliser le pilotage local du hub
- EndpointIoT
- story-piloter-les-volets-par-tydom-plan.md
- Resources
- ADR-0011 : Scénarios déclarés dans la configuration, repris à Domoticz story par story
- Décision
- ADR-0013 : Connexion Google par Cognito, comptes rattachés à l'avance
- jetonAbonnement
- bancBouton
- probleme
- service
- GoogleSecret
- Type
- journal/robustesse_test.go
- GoogleClient
- ADR-0006 : pilotage transitoire des équipements Zigbee par l'API REST de deCONZ
- Limite
- RetoursConnexion
- AdresseWeb
- Certificat
- EndpointIoT
- Google
- piloter-les-volets.spec.ts
- Basculer les équipements Zigbee sur Zigbee2MQTT
- Story seam contracts
- .Handle
- NestorIA
- EnregistrerProtocole
- AWS
- story-fiabiliser-le-pilotage-local-du-hub-plan.md
- Noms
- reponseDistante
- banc
- Inventaire de parité Domoticz
- Voir ce qui ne va pas dans la maison
- messages/messages.go
- ADR-0006 : pilotage transitoire des équipements Zigbee par l'API REST de deCONZ
- integration/scenarios_test.go
- Plan de bascule
- demarrerNotifications
- Décisions
- Story seam contracts
- Data schema and migrations
- ADR-0014 : Application Android et web avec Expo et React Native
- ADR-0022 : Pass invité signé par le hub, filtré par le cloud, décidé par le hub
- ADR-0004 : Hub local + AWS comme plan de contrôle
- Requete
- masquerFichiers
- Story seam contracts
- Data schema and migrations
- Options
- maison_test.go

## God Nodes (most connected - your core abstractions)
1. `Serveur` - 77 edges
2. `appeler()` - 58 edges
3. `Registre` - 55 edges
4. `Equipement` - 53 edges
5. `Adaptateur` - 49 edges
6. `Capacite` - 49 edges
7. `Charger()` - 46 edges
8. `Adaptateur` - 43 edges
9. `Revendications` - 40 edges
10. `Etat` - 39 edges

## Surprising Connections (you probably didn't know these)
- `Code Map` --references--> `onglet()`  [INFERRED]
  _bmad-output/initiative-nestor-ia/tickets/epic-application-v1/tickets/story-voir-ce-qui-ne-va-pas-dans-la-maison-plan.md → tests/playwright/tests/application-web.spec.ts
- `Constats` --references--> `ecranLarge()`  [INFERRED]
  _bmad-output/initiative-nestor-ia/tickets/epic-pass-invite/arch-epic-pass-invite/arch-epic-pass-invite.md → composants/app/src/ui/ecran.ts
- `Codebase grounding` --references--> `Instantane`  [INFERRED]
  _bmad-output/initiative-nestor-ia/tickets/epic-socle-du-hub/arch-epic-socle-du-hub/arch-epic-socle-du-hub.md → composants/hub/internal/modele/modele.go
- `Jeton d'appareil (administrateur, plus tard enfant)` --references--> `appareil`  [INFERRED]
  docs/architecture/adr/0005-jetons-identite-emis-par-le-hub.md → composants/hub/internal/simulateur/simulateur.go
- `Entrée du journal` --references--> `appareil`  [INFERRED]
  docs/hub/api.md → composants/hub/internal/simulateur/simulateur.go

## Import Cycles
- 2-file cycle: `composants/hub/internal/distant/distant_test.go -> composants/hub/internal/distant/messages_test.go -> composants/hub/internal/distant/distant_test.go`
- 2-file cycle: `composants/hub/internal/distant/distant_test.go -> composants/hub/internal/distant/requete_test.go -> composants/hub/internal/distant/distant_test.go`
- 2-file cycle: `composants/hub/internal/scenarios/bouton_test.go -> composants/hub/internal/scenarios/scenarios_test.go -> composants/hub/internal/scenarios/bouton_test.go`
- 2-file cycle: `composants/hub/internal/distant/messages_test.go -> composants/hub/internal/distant/requete_test.go -> composants/hub/internal/distant/messages_test.go`
- 3-file cycle: `composants/hub/internal/distant/distant_test.go -> composants/hub/internal/distant/messages_test.go -> composants/hub/internal/distant/requete_test.go -> composants/hub/internal/distant/distant_test.go`
- 3-file cycle: `composants/hub/internal/distant/distant_test.go -> composants/hub/internal/distant/requete_test.go -> composants/hub/internal/distant/messages_test.go -> composants/hub/internal/distant/distant_test.go`

## Communities (313 total, 24 thin omitted)

### Community 0 - "go_pkg_time"
Cohesion: 0.07
Nodes (21): cleDistante, cleRecu, demandeValeur, Ouverture, premiereErreur(), TestValiderAdresse(), ValiderAdresse(), estDeconz() (+13 more)

### Community 1 - "Serveur"
Cohesion: 0.15
Nodes (12): Route, ecrireJSON(), distanteDe(), TestRoutesOuvertesADistance(), TestRoleMinimalDuContrat(), Arborescence, Hub NestorIA, Lancer en local (+4 more)

### Community 2 - "Box"
Cohesion: 0.15
Nodes (9): surveiller(), ecrire(), morceaux(), Appel, Box, ReglagesThermostat, ReglagesVolet, thermostat (+1 more)

### Community 3 - "tydom/tydom_test.go"
Cohesion: 0.11
Nodes (18): DeletionPolicy, Properties, Type, UpdateReplacePolicy, Properties, Type, Properties, Type (+10 more)

### Community 4 - "deconz/deconz_test.go"
Cohesion: 0.06
Nodes (71): fauxDeconz(), lireOuvertures(), attendre(), commanderEnFond(), connecter(), demarrer(), demarrerSur(), evenementLumiere() (+63 more)

### Community 5 - "testing.T"
Cohesion: 0.05
Nodes (65): TestExemples(), executer(), adresseLibre(), attendreLampe(), configuration(), ecrireConfiguration(), phasesTest(), TestArretPendantUneCommande() (+57 more)

### Community 6 - "fusionner"
Cohesion: 0.06
Nodes (36): BRANCHE, GH_TOKEN, PR, SHA, concurrency, if, name, permissions (+28 more)

### Community 7 - "Autorite"
Cohesion: 0.06
Nodes (53): EcranEtat(), bouton(), case_(), ICONES, st, Vue, jourEtHeure(), accorder() (+45 more)

### Community 8 - "Moteur"
Cohesion: 0.12
Nodes (14): Motif(), connue(), declencheur(), Nouveau(), Scenario, Conditions, Execution, Scenario (+6 more)

### Community 9 - "Entree"
Cohesion: 0.22
Nodes (8): Groupe, Issue, Membre, Pilote, Refus, Service, Millisecondes(), resultatJournal()

### Community 10 - "Ouvrir"
Cohesion: 0.16
Nodes (19): Code Map, enregistrerEtats(), etatsConserves(), TestEtatsConserves(), TestPositionMemoriseeConservee(), normaliser(), Ouvrir(), TestFichierIllisible() (+11 more)

### Community 11 - "with"
Cohesion: 0.06
Nodes (32): with, args, aws-region, build-args, cache, cache-dependency-path, check-latest, context (+24 more)

### Community 12 - "docker-compose.e2e.yml"
Cohesion: 0.16
Nodes (7): Notifications, ecrireContenu(), TestSansCle(), Appareil, contenu, firebase, Service

### Community 13 - "Conception technique de l'epic E05 : accès distant"
Cohesion: 0.14
Nodes (14): Assumptions, Component and state flows, Conception technique de l'epic E05 : accès distant, Context and inherited spine, Coût, Data schema and migrations, Déploiement, Open questions (+6 more)

### Community 14 - "appeler"
Cohesion: 0.09
Nodes (22): AD-41 — Le hub envoie lui-même, par Firebase, AD-42 — Trois familles, trois façons de déranger, AD-43 — Une notification par alerte, même après une coupure, AD-44 — Les rappels d'ouverture viennent de la story 3.3, AD-45 — Un texte utile, et ce que Google voit, AD-46 — Chaque téléphone s'inscrit, à la maison ou dehors, AD-47 — Dans l'application : demander une fois, ouvrir au bon endroit, AD-48 — Internet coupé : l'essentiel, sans service permanent (+14 more)

### Community 16 - "environment"
Cohesion: 0.06
Nodes (34): NESTOR_IA_CHIFFREMENT_CLE, NESTOR_IA_DECONZ_CLE, NESTOR_IA_DECONZ_URL, NESTOR_IA_DISTANT_CERTIFICAT, NESTOR_IA_DISTANT_TECHNIQUE, NESTOR_IA_DISTANT_URL, NESTOR_IA_FREEBOX_URL, NESTOR_IA_HUB_ID (+26 more)

### Community 17 - "mesure_latence_domoticz.py"
Cohesion: 0.16
Nodes (8): appel(), etat(), main(), commander(), main(), p95(), hote_local(), _hote_local()

### Community 18 - "updates"
Cohesion: 0.07
Nodes (28): update-types, update-types, update-types, prefix, update-types, update-types, actions-mineures, app-mineures (+20 more)

### Community 19 - "Conception technique de l'epic E02 : Tydom natif"
Cohesion: 0.08
Nodes (24): ErrorCachingMinTTL, ErrorCode, ResponseCode, ResponsePagePath, CachePolicyId, Compress, ResponseHeadersPolicyId, TargetOriginId (+16 more)

### Community 20 - "Parameters"
Cohesion: 0.18
Nodes (11): Description, NoEcho, Type, Description, Type, Description, Type, Parameters (+3 more)

### Community 21 - "Registre"
Cohesion: 0.14
Nodes (10): Cible, Registre, meme(), TestElagage(), TestLogs(), TestUneAlerteParCondition(), enUTC(), Surveiller() (+2 more)

### Community 22 - "Conception technique de l'epic E03 : scénarios, mode et présence"
Cohesion: 0.13
Nodes (15): Analyse critique et alternatives, API, Assumptions, Codebase grounding, Component and state flows, Conception technique de l'epic E03 : scénarios, mode et présence, Context and inherited spine, Data schema and migrations (+7 more)

### Community 23 - "app/package.json"
Cohesion: 0.04
Nodes (69): dependencies, expo-alternate-app-icons@11.0.0, expo-auth-session@~58.0.21, expo-build-properties@~58.0.12, expo-camera@~58.0.15, expo-constants@~58.0.16, expo-crypto@~58.0.9, expo-file-system@~58.0.18 (+61 more)

### Community 24 - "Conception technique de l'epic E07 : accès invité par QR code"
Cohesion: 0.10
Nodes (20): AD-1 — L'invité passe par le site en ligne, avec ou sans le Wi-Fi de la maison, AD-2 — Un code court, puis un pass, tous deux signés par le hub, AD-3 — Deux contrôles : AWS vérifie la signature, le hub décide, AD-4 — La liste des invités vit sur le hub, AD-5 — Une durée choisie à la création, AD-6 — Un invité compte comme présent si on le dit, AD-7 — L'invité garde les écrans du téléphone, AD-8 — Google rend un pass, il ne crée pas de compte NestorIA (+12 more)

### Community 25 - "Adaptateur"
Cohesion: 0.08
Nodes (25): attendre(), connecterZ2M(), adresseLibre(), demarrerBroker(), equipementReel(), TestAbonnementNonConfirme(), TestAccusePosterieurALEnvoi(), TestCoupureEtRetourDuBroker() (+17 more)

### Community 26 - "Adaptateur"
Cohesion: 0.16
Nodes (21): TestAlerteADistance(), TestVoletsADistance(), TestCarteZigbee(), alerte(), attendre(), mesureVaut(), presenceVaut(), simulerFreebox() (+13 more)

### Community 27 - "io.Writer"
Cohesion: 0.16
Nodes (20): preparerDistant(), drapeaux(), emettreJeton(), env(), lancer(), afficherQR(), preparerSauvegarde(), restaurerSauvegarde() (+12 more)

### Community 28 - "Le hub pilote les volets et le chauffage par la box Tydom"
Cohesion: 0.10
Nodes (18): Boundaries, Description, Done when, Invariants, Le hub pilote les volets et le chauffage par la box Tydom, Notes, OKRs, Outcome (+10 more)

### Community 29 - "Outputs"
Cohesion: 0.12
Nodes (16): Value, Description, Value, Value, Value, Value, Outputs, AdresseApi (+8 more)

### Community 30 - "relayer"
Cohesion: 0.25
Nodes (7): Review Triage Log, finitSansSaut(), Ouvrir(), TestFichierEtRelecture(), Entree, Journal, Origine

### Community 31 - "monter"
Cohesion: 0.24
Nodes (15): attendre(), commande(), monter(), TestCertificatOuAutoriteInconnus(), TestCommandeDistanteConfirmeeEtJournalisee(), TestCommandeDistanteRefusee(), TestEchecDEquipement(), TestHubArreteNAttendRien() (+7 more)

### Community 32 - "context.Context"
Cohesion: 0.09
Nodes (24): vueEquipement, Vérification de conception, code(), Nouveau(), TestAutorisationEtReleve(), TestCertificats(), ValiderURL(), Diffuser() (+16 more)

### Community 33 - "nouvelleMaison"
Cohesion: 0.27
Nodes (13): nouvelleMaison(), TestAnneeEntiere(), TestChangementDHeure(), TestDecalageSoiree(), TestEtePasDeRetourEnArriereScene2bLua(), TestHorlogeNonSynchronisee(), TestJourneeAussitotScene2aLua(), TestJoursDeReposJoursFeriesAPILua() (+5 more)

### Community 34 - "Properties"
Cohesion: 0.16
Nodes (18): Authorizers, Cognito, IdentitySource, JwtConfiguration, Properties, Type, Commander, Lire (+10 more)

### Community 35 - "environment"
Cohesion: 0.08
Nodes (29): CI, NESTOR_IA_BIN, NESTOR_IA_BROKER, NESTOR_IA_CHIFFREMENT_CLE, NESTOR_IA_CONFIG, NESTOR_IA_DECONZ_URL, NESTOR_IA_DISTANT_AUTORITE, NESTOR_IA_DISTANT_CERTIFICAT (+21 more)

### Community 36 - "maison.tsx"
Cohesion: 0.07
Nodes (50): AD-45 — Onze rubriques, fixées dans le code, lire(), page(), appeler(), DELAI_COMMANDE, DELAI_COMMANDE_DISTANTE, DELAI_LECTURE, DELAI_LECTURE_DISTANTE (+42 more)

### Community 37 - "index.tsx"
Cohesion: 0.06
Nodes (86): Code Map, Code Map, Alertes(), apparence(), EcranAlertes(), FILTRES, EcranMaison(), allumage() (+78 more)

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
Cohesion: 0.23
Nodes (8): archive(), ieee(), arrondi(), borne(), Demarrer(), appareil, Equipement, Simulateur

### Community 42 - "Modèle de données"
Cohesion: 0.09
Nodes (22): Adresses, Disponibilité, Fichiers du volume de données, Groupes (`groupes.yaml`), Identifiants, Mesure de pièce, Mesures déclarées (`mesures.yaml`), Modèle de données (+14 more)

### Community 43 - "steps"
Cohesion: 0.19
Nodes (22): steps, steps, steps, if, name, needs, runs-on, steps (+14 more)

### Community 44 - "Invariants and decisions"
Cohesion: 0.15
Nodes (13): AD-10 — La sauvegarde contient le réseau Zigbee, AD-11 — deCONZ arrêté, pas supprimé, AD-12 — Domoticz reste allumé pour le Linky et l'ancien historique, AD-1 — Réseau Zigbee neuf, AD-2 — L'adresse est l'IEEE, jamais un nom, AD-3 — Une bascule = une PR, AD-4 — Le hub démarre sans broker, AD-5 — Un message retenu n'est pas une preuve de vie (+5 more)

### Community 45 - "alertes.tsx"
Cohesion: 0.09
Nodes (32): Racine(), alerteDe(), aRenouveler(), CANAUX, Choix, etatDesNotifications(), Inscription, Permission (+24 more)

### Community 46 - "freebox/faux/faux.go"
Cohesion: 0.34
Nodes (7): ecrire(), erreur(), aleatoire(), refus(), repondre(), succes(), Freebox

### Community 47 - "apk"
Cohesion: 0.06
Nodes (35): defaults, env, if, name, runs-on, steps, run, CLES (+27 more)

### Community 48 - "sync.Mutex"
Cohesion: 0.09
Nodes (23): ServerSideEncryptionConfiguration, Rules, LogFilePrefix, BucketEncryption, BucketName, LifecycleConfiguration, LoggingConfiguration, PublicAccessBlockConfiguration (+15 more)

### Community 49 - "nouveauBanc"
Cohesion: 0.07
Nodes (58): Carte(), EcranScenarios(), carte(), ESTOMPE, ICONES, Ligne(), st, Action (+50 more)

### Community 50 - "Charger"
Cohesion: 0.12
Nodes (36): Charger(), ligne(), lire(), lirePlan(), lirePoint(), nomsProtocoles(), ecrire(), ecrireGroupes() (+28 more)

### Community 51 - "context.Context"
Cohesion: 0.19
Nodes (5): ignoree(), ressource, Sante, boxTydom, faussePasserelle

### Community 52 - "API locale du hub"
Cohesion: 0.11
Nodes (18): API distante (AWS), API locale du hub, Chauffage, Commander, Configuration (écran technique), Entrée du journal, Erreurs, Groupes (+10 more)

### Community 53 - "types.ts"
Cohesion: 0.15
Nodes (14): AD-29 — Un seul interrupteur, tenu par le hub, Boundaries & Constraints, Design Notes, I/O & Edge-Case Matrix, Implementation Notes, Intent, Plan Change Log, Review Triage Log (+6 more)

### Community 54 - "Equipement"
Cohesion: 0.25
Nodes (19): bancBouton(), TestAppuiDouble(), TestAppuiScenarioInactif(), TestAppuiSimple(), le(), nouveauBanc(), TestCommandeManuelleConservee(), TestDeclenchementManque() (+11 more)

### Community 55 - "jobs"
Cohesion: 0.18
Nodes (11): defaults, name, runs-on, defaults, name, runs-on, run, application (+3 more)

### Community 56 - "nouveauBanc"
Cohesion: 0.18
Nodes (18): Nouveau(), bancZ2M(), maillage(), nouveauBanc(), TestBouton(), TestCapteurInjoignableZigbeeHealthLua(), TestCapteurMuet(), TestCarteSansReponse() (+10 more)

### Community 57 - "Properties"
Cohesion: 0.14
Nodes (14): email, email_verified, username, Condition, Properties, Type, AttributeMapping, ProviderDetails (+6 more)

### Community 58 - "Restaurer"
Cohesion: 0.14
Nodes (12): archives(), ouvrir(), Restaurer(), echeance(), nomJour(), nomMois(), TestSauvegardeSansReglages(), EcrireAtomique() (+4 more)

### Community 59 - "story-fiabiliser-le-pilotage-local-du-hub-plan.md"
Cohesion: 0.07
Nodes (21): config, expo@^58.1.5, fs, path, { withAndroidManifest, withDangerousMod }, expo, acces, auteurDe() (+13 more)

### Community 60 - "zigbee"
Cohesion: 0.09
Nodes (22): pieceId, plan, ouvertures, alerteSecondes, equipementId, rappelsSecondes, x, y (+14 more)

### Community 61 - "Properties"
Cohesion: 0.11
Nodes (18): AllowAdminCreateUserOnly, DeletionPolicy, Properties, Type, UpdateReplacePolicy, PreSignUp, AdminCreateUserConfig, AutoVerifiedAttributes (+10 more)

### Community 62 - "Policies"
Cohesion: 0.14
Nodes (17): Version, MinimumLength, RequireLowercase, RequireNumbers, RequireUppercase, PasswordPolicy, PolicyName, AssumeRolePolicyDocument (+9 more)

### Community 63 - "NestorIA : architecture cible"
Cohesion: 0.14
Nodes (14): 10. Feuille de route, 11. Thématiques à approfondir (entrées BMAD), 12. Questions ouvertes, 1. Résumé et recommandation, 2. Existant et problèmes, 3. Exigences et principes, 4. Solution cible, 5. Langages (+6 more)

### Community 64 - "env"
Cohesion: 0.12
Nodes (18): env, AWS_REGION, COURRIEL_ALERTES, DEMANDE_CERTIFICAT, EMPREINTE, FORCER, GOOGLE_CLIENT, GOOGLE_SECRET (+10 more)

### Community 65 - "zigbee"
Cohesion: 0.09
Nodes (22): pieceId, plan, ouvertures, alerteSecondes, equipementId, rappelsSecondes, x, y (+14 more)

### Community 66 - "Liaison"
Cohesion: 0.24
Nodes (9): demandeCommande, Codebase grounding, Code Map, lireDemande(), lireObjet(), origine(), repondreRefus(), commandeDe() (+1 more)

### Community 67 - "Story 2 : piloter des groupes"
Cohesion: 0.25
Nodes (8): API, Commande d'un groupe, Constats dans l'existant, Déploiement, Journal, Modèle de données, Story 2 : piloter des groupes, Vérification de conception

### Community 68 - "Décisions"
Cohesion: 0.15
Nodes (13): AD-32 — Une santé commune, lue par la passerelle, AD-33 — Pas d'alertes en cascade, AD-34 — Une route pour les deux cartes, le maillage en option, AD-35 — Raspberry Pi lu sans privilège, AD-36 — NAS suivi par la Freebox, AD-37 — Sauvegarde poussée par WebDAV [ADOPTED], AD-38 — Archive chiffrée, sans la clé des jetons, AD-39 — Statuts, mesures et alertes : une forme, plusieurs producteurs (+5 more)

### Community 69 - "Canal"
Cohesion: 0.10
Nodes (20): ContentSecurityPolicy, Override, Override, Properties, Type, FrameOption, Override, ResponseHeadersPolicyConfig (+12 more)

### Community 70 - "Liaison"
Cohesion: 0.18
Nodes (10): Boundaries & Constraints, Code Map, Design Notes, I/O & Edge-Case Matrix, Implementation Notes, Intent, Review Triage Log, Tasks & Acceptance (+2 more)

### Community 71 - "soleil.go"
Cohesion: 0.37
Nodes (11): LirePosition(), coucher(), deg(), demiJour(), dureeDuJour(), leverSoleil(), partDeLEte(), rad() (+3 more)

### Community 72 - "Cle"
Cohesion: 0.15
Nodes (15): reglerNAS(), fauxNas(), extraire(), Certificat(), Nouveau(), Creer(), nouveauBanc(), TestCertificatEtReglages() (+7 more)

### Community 73 - "Mouvement"
Cohesion: 0.12
Nodes (17): AD-19 — À distance, la même API qu'à la maison, AD-20 — Le hub garde la liste de ce qui est ouvert à distance, AD-21 — Des délais assez longs pour les volets, AD-22 — AWS d'abord, le hub ensuite, sans rien casser, AD-23 — L'état d'AWS vu par le hub, AD-24 — Une seule mise à jour du hub, qu'une PR suffit à annuler, Ce qui manque aujourd'hui, Coût (+9 more)

### Community 74 - "plan-1-5-corrections-revue.md"
Cohesion: 0.17
Nodes (11): Boundaries & Constraints, Code Map, Design Notes, I/O & Edge-Case Matrix, Implementation Notes, Intent, Plan Change Log, Review Triage Log (+3 more)

### Community 75 - "scenarios"
Cohesion: 0.09
Nodes (21): equipementId, groupeId, marche, niveau, seulementAllumees, ete, hiver, heure (+13 more)

### Community 76 - ".lire"
Cohesion: 0.29
Nodes (8): commanderLaLumiere(), JETONS, LARGE, lumiere(), onglet(), Profil, verifierLeProfil(), verifierLInvite()

### Community 77 - "Superviseur"
Cohesion: 0.10
Nodes (22): masquerMaillage(), TestTopologieReelleComplete(), meilleursLiens(), nomPasserelle(), NomsPasserelles(), prochain(), suivieDe(), Hors inventaire (+14 more)

### Community 78 - "equipements"
Cohesion: 0.12
Nodes (15): endpoint, nom, uniqueid, equipements, adresse, alias, id, murale (+7 more)

### Community 79 - "NestorIA : cahier des besoins (PRD)"
Cohesion: 0.18
Nodes (11): Carte des epics, Décisions reportées et risques, Invariants, Matrice des capacités, NestorIA : cahier des besoins (PRD), Noms partagés et interfaces, OKR, Parcours (+3 more)

### Community 80 - "Les administrateurs pilotent la maison de l'extérieur, sans port ouvert"
Cohesion: 0.18
Nodes (11): Boundaries, Description, Done when, Invariants, Les administrateurs pilotent la maison de l'extérieur, sans port ouvert, Notes, OKRs, Outcome (+3 more)

### Community 81 - "index.tsx"
Cohesion: 0.05
Nodes (47): concurrency, group, defaults, if, name, runs-on, steps, run (+39 more)

### Community 82 - "La maison suit la journée, le mode et la présence"
Cohesion: 0.07
Nodes (25): Boundaries, Description, Done when, Invariants, La maison suit la journée, le mode et la présence, Notes, OKRs, Outcome (+17 more)

### Community 83 - "Conception technique de l'epic E01 : socle du hub"
Cohesion: 0.18
Nodes (11): Assumptions, Codebase grounding, Component and state flows, Conception technique de l'epic E01 : socle du hub, Context and inherited spine, Data schema and migrations, Open questions, Spine impact and deferred (+3 more)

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
Cohesion: 0.18
Nodes (11): source, target, command, image, networks, configs, image, networks (+3 more)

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
Cohesion: 0.22
Nodes (9): API, Constats dans l'existant, Déploiement, Lecture de la Freebox, Passage en Absents, Recette sur le Pi, Sans décision à prendre, Story 3 : présence, Freebox et alertes (+1 more)

### Community 93 - "ADR-0009 : Commandes distantes par message direct IoT Core"
Cohesion: 0.14
Nodes (14): AD-51 — Un onglet « Températures », seul endroit du cadran, AD-52 — Un réglage terminé, une seule commande, AD-53 — Montrer la demande, puis la confirmation, AD-54 — Les limites viennent du hub, AD-55 — Le prochain réglage automatique est annoncé, AD-56 — « Laisser ouvert » là où l'on voit l'ouverture, AD-57 — Des mesures datées, et des onglets qui tiennent, Constats de la story 6 (+6 more)

### Community 94 - "connecter"
Cohesion: 0.12
Nodes (15): Description, Invariants & Boundaries, Notes, Approche, Journal des changements de plan, Notes d'implémentation, Plan de build, story 3.3, Relecture (+7 more)

### Community 95 - "Invariants and decisions"
Cohesion: 0.09
Nodes (21): adresseDe(), heureDeconz(), joignable(), rattachee(), satisfait(), TestRattachement(), copie(), numero() (+13 more)

### Community 96 - "CreerFournisseur"
Cohesion: 0.20
Nodes (10): AllowedValues, Default, Description, Type, Default, Description, Type, Parameters (+2 more)

### Community 97 - "publication"
Cohesion: 0.09
Nodes (24): environment, if, name, needs, permissions, runs-on, concurrency, cancel-in-progress (+16 more)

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
Cohesion: 0.05
Nodes (38): AD-10 — Supervision commune, dans les deux ordres de build, AD-11 — Box traitée comme non sûre, AD-12 — Essayer la consigne avant de la commander, AD-13 — Le hors gel est une consigne de 10 °C, AD-14 — Demande visible jusqu'à la confirmation, AD-15 — Seules des valeurs plausibles et à jour, AD-16 — Thermostat supervisé comme un capteur climat, AD-1 — Adaptateur natif, essayé d'abord sur la vraie box (+30 more)

### Community 106 - "Connaître la présence et la connexion par la Freebox"
Cohesion: 0.05
Nodes (32): Connaître la présence et la connexion par la Freebox, Description, Invariants & Boundaries, Notes, References, Requirements, Verification, Description (+24 more)

### Community 107 - "Fiabiliser la confirmation des commandes deCONZ"
Cohesion: 0.25
Nodes (7): Description, Fiabiliser la confirmation des commandes deCONZ, Invariants & Boundaries, Notes, References, Requirements, Verification

### Community 108 - "Calendrier"
Cohesion: 0.09
Nodes (37): EcranTemperatures(), st, Fait, borner(), Cadran, cadran(), COURSE, DEBUT (+29 more)

### Community 109 - "Piloter en local un équipement simulé"
Cohesion: 0.25
Nodes (7): Description, Invariants & Boundaries, Notes, Piloter en local un équipement simulé, References, Requirements, Verification

### Community 110 - "Piloter les vrais équipements Zigbee par deCONZ"
Cohesion: 0.25
Nodes (9): Tasks & Acceptance, Tasks & Acceptance, commander(), demarrer(), TestCommandeEtReponse(), TestHubAbsent(), TestHubMuet(), TestIoTInjoignable() (+1 more)

### Community 111 - "Un invité pilote la maison depuis son téléphone, sans rien installer"
Cohesion: 0.11
Nodes (16): Boundaries, Description, Done when, Notes, Outcome, References, Requirements, Story Coverage Matrix (+8 more)

### Community 112 - "optionsSauvegarde"
Cohesion: 0.10
Nodes (22): Review Triage Log, TestAide(), commanderDeconzEnFond(), TestGroupeClientParti(), TestGroupeJournalIndisponible(), appelerBrut(), verifierContrat(), choisir() (+14 more)

### Community 113 - "Mesure"
Cohesion: 0.10
Nodes (21): Properties, Type, Expression, Id, Label, MetricStat, ReturnData, Metric (+13 more)

### Community 114 - "Properties"
Cohesion: 0.15
Nodes (13): Properties, Type, Properties, Type, Action, PolicyName, Principal, SourceArn (+5 more)

### Community 115 - "groupes"
Cohesion: 0.25
Nodes (7): groupes, alias, famille, id, membres, nom, pieceId

### Community 116 - "domaine.test.ts"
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

### Community 122 - "portier_test.go"
Cohesion: 0.08
Nodes (23): Boundaries & Constraints, Design Notes, I/O & Edge-Case Matrix, Implementation Notes, Intent, Plan Change Log, Review Triage Log, Tasks & Acceptance (+15 more)

### Community 123 - "groupes"
Cohesion: 0.25
Nodes (7): groupes, alias, famille, id, membres, nom, pieceId

### Community 124 - "Moniteur"
Cohesion: 0.14
Nodes (12): Boundaries & Constraints, Code Map, I/O & Edge-Case Matrix, Implementation Notes, Intent, Plan Change Log, Review Triage Log, Tasks & Acceptance (+4 more)

### Community 125 - "reseau-hub.js"
Cohesion: 0.27
Nodes (7): Handler, refus, auteur(), entetes(), Canal, lire(), millisecondes()

### Community 126 - "story-fiabiliser-la-confirmation-des-commandes-deconz-plan.md"
Cohesion: 0.08
Nodes (37): components, $defs, operations, paths, webhooks, Alerte, CarteZigbee, Equipement (+29 more)

### Community 127 - "Artefacts"
Cohesion: 0.50
Nodes (4): DeletionPolicy, Type, UpdateReplacePolicy, Artefacts

### Community 128 - "Statement"
Cohesion: 0.36
Nodes (8): Statement, Statement, Action, Condition, Effect, Principal, Resource, Sid

### Community 129 - "log/slog.Logger"
Cohesion: 0.31
Nodes (7): aleatoire(), connecter(), repondreDefi(), lancerRelais(), joindre(), lancerRelais(), ouvrir()

### Community 130 - "story-lire-les-logs-du-hub-a-l-oeil-plan.md"
Cohesion: 0.18
Nodes (10): Boundaries & Constraints, Code Map, I/O & Edge-Case Matrix, Implementation Notes, Intent, Plan Change Log, Review Triage Log, Tasks & Acceptance (+2 more)

### Community 131 - "tests"
Cohesion: 0.29
Nodes (7): tests, command, depends_on, image, networks, volumes, working_dir

### Community 132 - "attendre"
Cohesion: 0.10
Nodes (55): Code Map, attendreMesureMQTT(), commander(), etatDe(), mesuresParPiece(), signer(), TestAllumerLumiere(), TestCapaciteAbsente() (+47 more)

### Community 133 - "pieces"
Cohesion: 0.18
Nodes (10): pieces, alias, id, nom, ordre, plan, hauteur, largeur (+2 more)

### Community 134 - "Resources"
Cohesion: 0.22
Nodes (10): Properties, Type, Properties, Type, Bucket, ManagedPolicyName, PolicyDocument, Resources (+2 more)

### Community 135 - "fausseTydom"
Cohesion: 0.12
Nodes (12): fausseTydom(), configuration(), lireArguments(), main(), relayer(), TestArguments(), TestMain(), Reglages (+4 more)

### Community 136 - "NAS"
Cohesion: 0.29
Nodes (6): empreinte(), fermer(), lireEmpreinte(), Nouveau(), Acces, NAS

### Community 137 - "context.Context"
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

### Community 141 - "Inconnu"
Cohesion: 0.26
Nodes (7): AD-1 — Une passerelle, un adaptateur, Story seam contracts, Pilote, TestAiguillageParProtocole(), TestProtocoleSansAdaptateur(), Inconnu, fausse

### Community 142 - "Moniteur"
Cohesion: 0.15
Nodes (13): AD-12 — Google passe par Cognito, AD-13 — Chaque compte Google est rattaché avant d'entrer, AD-14 — Un portier refuse tout compte inconnu, AD-15 — Google seul, sans mot de passe NestorIA, AD-16 — Le secret Google reste dans GitHub et Cognito, AD-17 — La CI ne touche qu'à l'annuaire de NestorIA, AD-18 — Contrat de connexion pour l'application (E06), Ce qui change, ce qui ne change pas (+5 more)

### Community 143 - ".relayer"
Cohesion: 0.29
Nodes (7): ANALYSER, qualite, env, if, name, needs, runs-on

### Community 144 - "Resources"
Cohesion: 0.18
Nodes (13): configurerDistant(), lireCle(), Preparer(), TestPreparerGardeLaCle(), archiver(), Generer(), Lire(), TestChiffrement() (+5 more)

### Community 145 - "adr/README.md"
Cohesion: 0.15
Nodes (3): deploy/pi/, Architecture Decision Records, parcours.sh script

### Community 146 - "story-connaitre-la-phase-de-la-journee-et-le-mode-du-domicile-plan.md"
Cohesion: 0.18
Nodes (10): Boundaries & Constraints, Design Notes, Implementation Notes, Intent, Plan Change Log, Review Triage Log, Tasks & Acceptance, Verification (+2 more)

### Community 147 - "context.Context"
Cohesion: 0.22
Nodes (8): Boundaries & Constraints, Design Notes, Implementation Notes, Intent, Recette sur le Pi (2026-12-23), Review Triage Log, Tasks & Acceptance, Vérification de conception

### Community 148 - "connexion.ts"
Cohesion: 0.10
Nodes (31): Acces, adresses(), connecter(), deconnecter(), garder(), jetonAcces(), lireCourriel(), oublierCompte() (+23 more)

### Community 149 - "tydom"
Cohesion: 0.11
Nodes (17): subnet, configs, mosquitto, config, content, internal, ipam, ipv4_address (+9 more)

### Community 150 - "mesures"
Cohesion: 0.40
Nodes (4): mesures, cle, nom, nomFreebox

### Community 151 - "Décisions"
Cohesion: 0.20
Nodes (10): AD-44 — Une ligne de texte façon Logback, plus de JSON, AD-46 — Alertes dans les logs, AD-47 — Commandes : une ligne par demande, AD-48 — Des noms, et du texte étranger échappé, Constats dans l'existant, Décisions, Exemple, Recette sur le Pi (+2 more)

### Community 152 - "Invariants and decisions"
Cohesion: 0.13
Nodes (15): AD-10 — La couleur appartient au profil, dans la configuration du hub (demandé par VinZ & Caro le 23/12/2026), AD-11 — Le plan de l'appartement vient de la configuration du hub (validé par VinZ & Caro le 23/12/2026), AD-12 — Le hub donne la gravité de chaque alerte (filtre et classement validés par VinZ & Caro le 23/12/2026), AD-13 — Le hub donne sa version par l'API (validé par VinZ & Caro le 23/12/2026), AD-14 — L'icône suit le profil (validé par VinZ & Caro le 23/12/2026), AD-1 — Expo et React Native, pour Android et le web, AD-2 — Le contrat du hub est la seule source des types, AD-3 — Interroger le hub, pas de flux permanent (+7 more)

### Community 154 - "log/slog.Logger"
Cohesion: 0.17
Nodes (22): adaptateurZ2M(), delaiArret(), demarrerPasserelles(), servir(), servirJusquALArret(), nomsDe(), demarrerNotifications(), configurerSauvegarde() (+14 more)

### Community 156 - "domaine.test.ts"
Cohesion: 0.19
Nodes (6): main(), Nouveau(), reste(), SujetCommandes(), SujetReponse(), Canal

### Community 165 - "Autorite"
Cohesion: 0.24
Nodes (7): fauxAWS(), preparerFauxAWS(), Demarrer(), ChargerAutorite(), modele(), NouvelleAutorite(), Autorite

### Community 166 - "nas"
Cohesion: 0.29
Nodes (7): cap_drop, command, image, networks, read_only, security_opt, nas

### Community 167 - "story-se-connecter-avec-son-compte-google-plan.md"
Cohesion: 0.17
Nodes (11): Boundaries & Constraints, Code Map, Design Notes, I/O & Edge-Case Matrix, Implementation Notes, Intent, Plan Change Log, Review Triage Log (+3 more)

### Community 168 - "Statement"
Cohesion: 0.15
Nodes (13): AD-21 — Un onglet « État », AD-22 — L'application n'invente aucun état, AD-23 — Une panne de passerelle, une seule cause, AD-24 — Un schéma technique aux places fixes, AD-25 — Une carte Zigbee, avec le meilleur lien de chacun, AD-26 — Les écrans techniques à distance, sur interrupteur, AD-27 — Lire seulement ce qui est à l'écran, AD-28 — Deux livraisons (+5 more)

### Community 169 - "EnregistrerProtocole"
Cohesion: 0.17
Nodes (12): API, Ce que la story 4 y ajoute, Constats dans l'existant, Déroulement, Journal, Mise en service, Modèle de données, Options pour le moteur (+4 more)

### Community 170 - "Instantane"
Cohesion: 0.09
Nodes (15): vueResultat, Codebase grounding, Code Map, coupe, muetSur, TestRestaurer(), Ordres(), TestOrdres() (+7 more)

### Community 171 - "Canal"
Cohesion: 0.18
Nodes (11): API, Ce que fera la maison, Constats dans l'existant, Décisions de VinZ & Caro, Déroulement, Hors de la story 3, Mise en service et recette sur le Pi de la story 3, Modèle de données (+3 more)

### Community 172 - "story-voir-et-piloter-la-maison-sur-le-wifi-plan.md"
Cohesion: 0.24
Nodes (11): chargerOuCreerCle(), demarrer(), envOu(), portLibre(), Charger(), Generer(), KIDDe(), poser() (+3 more)

### Community 173 - "Story 3 : l'application hors de la maison et sur le web"
Cohesion: 0.15
Nodes (13): AD-15 — Local d'abord, choisi sans rien demander, AD-16 — Un rythme plus lent à distance, AD-17 — Connexion Google dans le navigateur, une fois par mois, AD-18 — La version web est un site statique sur AWS, AD-19 — La tablette : à distance d'abord, en local au retour, AD-20 — Ce que l'écran dit de l'accès, Ce qu'exige la connexion depuis l'extérieur, Données gardées sur l'appareil (+5 more)

### Community 174 - "story-commander-une-lumiere-a-distance-plan.md"
Cohesion: 0.12
Nodes (17): Boundaries & Constraints, Code Map, Design Notes, I/O & Edge-Case Matrix, Implementation Notes, Intent, Plan Change Log, Review Triage Log (+9 more)

### Community 175 - "Conception technique de l'epic E06 : application v1"
Cohesion: 0.11
Nodes (18): Assumptions, Ce que l'application lit et envoie, Codebase grounding, Component and state flows, Conception technique de l'epic E06 : application v1, Context and inherited spine, Data schema and migrations, Déploiement (+10 more)

### Community 176 - "Se connecter avec son compte Google"
Cohesion: 0.25
Nodes (7): Description, Invariants & Boundaries, Notes, References, Requirements, Se connecter avec son compte Google, Verification

### Community 177 - "EnregistrerProtocole"
Cohesion: 0.17
Nodes (11): background_color, description, display, icons, id, lang, name, scope (+3 more)

### Community 178 - "tydom/tydom_test.go"
Cohesion: 0.21
Nodes (29): TestConsigneEnEchec(), TestConsigneNonConfirmee(), TestConsigneTydomHeatSetPointLua(), TestLectureTydomHeatGetTempLua(), TestThermostatSante(), TestThermostatValeursNonSures(), attendre(), dureesTest() (+21 more)

### Community 179 - "Ouvrir"
Cohesion: 0.14
Nodes (14): presenceDe(), instant(), majeure(), phrasePresence(), nouveau(), TestAlertes(), TestPlayer(), TestPlayerDelai() (+6 more)

### Community 180 - "Deploiement"
Cohesion: 0.33
Nodes (6): config, ignore_checks, Metadata, Type, cfn-lint, Deploiement

### Community 182 - ".servirAPI"
Cohesion: 0.17
Nodes (12): Properties, Type, AllowHeaders, AllowMethods, AllowOrigins, MaxAge, ThrottlingBurstLimit, ThrottlingRateLimit (+4 more)

### Community 183 - "arch-epic-scenarios-mode-presence.md"
Cohesion: 0.33
Nodes (6): ADR-0009 : Commandes distantes par message direct IoT Core, Alternatives, Conséquences, Contexte, Décision, Références

### Community 184 - "PublicAccessBlockConfiguration"
Cohesion: 0.40
Nodes (5): PublicAccessBlockConfiguration, BlockPublicAcls, BlockPublicPolicy, IgnorePublicAcls, RestrictPublicBuckets

### Community 185 - "tsconfig.json"
Cohesion: 0.25
Nodes (7): compilerOptions, allowImportingTsExtensions, noEmit, strict, extends, include, expo/tsconfig.base

### Community 186 - "story-eclairer-la-maison-selon-la-phase-et-la-presence-plan.md"
Cohesion: 0.24
Nodes (9): fauxFirebase(), attendreArret(), env(), fausseFreebox(), main(), simulateurZ2M(), Cle(), TestArretRepete() (+1 more)

### Community 187 - "Serveur"
Cohesion: 0.16
Nodes (7): Serveur, vueGroupe, vueMesure, vuePiece, Code Map, Piece, Plan

### Community 188 - ".Traiter"
Cohesion: 0.21
Nodes (11): Nouveau(), Nouveau(), pourcent(), ecrire(), releveur(), TestMesures(), TestSeuils(), Options (+3 more)

### Community 190 - "profils"
Cohesion: 0.29
Nodes (6): profils, alias, couleur, id, role, sujet

### Community 191 - "profils"
Cohesion: 0.29
Nodes (6): profils, alias, couleur, id, role, sujet

### Community 192 - "distant.yaml"
Cohesion: 0.19
Nodes (13): Properties, Statement, PolicyDocument, Statement, Version, Bucket, PolicyDocument, Action (+5 more)

### Community 195 - "schema.d.ts"
Cohesion: 0.18
Nodes (10): CalculerEtatGroupe(), etatBinaire(), etatEntier(), TestCalculerEtatGroupe(), TestCalculerEtatGroupeVolets(), EtatGroupe, EtatMarche, EtatNiveau (+2 more)

### Community 196 - "story-eclairer-la-maison-selon-la-phase-et-la-presence-plan.md"
Cohesion: 0.18
Nodes (11): AD-10 — Un paquet `scenarios`, un seul chemin de commande, AD-11 — Un déclenchement part une fois, jamais en rattrapage, AD-12 — Un scénario agit, puis laisse la main, AD-13 — La vérification de 3 h se fie au dernier état connu, AD-14 — Un administrateur désactive un scénario sans mise à jour, AD-15 — L'exécution se mesure dans le journal, AD-16 — Sans heure sûre, seule la présence compte, AD-17 — Domoticz cède l'éclairage, et lui seul (+3 more)

### Community 197 - "Piloter le chauffage par Tydom"
Cohesion: 0.25
Nodes (7): Description, Invariants & Boundaries, Notes, Piloter le chauffage par Tydom, References, Requirements, Verification

### Community 198 - "Lire les logs du hub à l'œil"
Cohesion: 0.25
Nodes (7): Description, Invariants & Boundaries, Lire les logs du hub à l'œil, Notes, References, Requirements, Verification

### Community 199 - "Story 6 : fiabiliser le pilotage local"
Cohesion: 0.20
Nodes (10): @usebruno/cli, description, devDependencies, @playwright/test@1.66.1, @usebruno/cli@4.4.0, name, private, scripts (+2 more)

### Community 200 - "freebox"
Cohesion: 0.29
Nodes (7): cap_drop, command, image, networks, read_only, security_opt, freebox

### Community 201 - "ADR-0011 : Scénarios déclarés dans la configuration, repris à Domoticz story par story"
Cohesion: 0.18
Nodes (11): API et journal, Ce que fera la maison, Choix de VinZ & Caro, Constats dans Domoticz, Déroulement, Hors de la story 4, Mise en service de la story 4, Modèle de données (+3 more)

### Community 202 - "NestorIA"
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

### Community 206 - "Type"
Cohesion: 0.25
Nodes (8): AD-19 — La même grammaire, étendue, AD-20 — Une borne écarte un volet, elle ne change pas sa valeur, AD-21 — Le rejeu n'envoie que ce qui change, AD-22 — Une phase manquée n'est pas rattrapée, AD-23 — Le hub ne relance pas un chauffage arrêté, AD-24 — « Succès » veut dire accepté par la box, AD-25 — Domoticz ne décide plus rien pour la maison, Décisions de la story 4

### Community 207 - "lireDeclencheur"
Cohesion: 0.16
Nodes (14): lireHeure(), lireAction(), lireConditions(), lireDeclencheur(), verifierPhase(), verifierPresence(), motifScenario(), actionYAML (+6 more)

### Community 208 - "Alerte"
Cohesion: 0.27
Nodes (10): Alerte, Rappels, vueAlerte, condition(), famille(), nombreRappels(), terminees(), envoi (+2 more)

### Community 209 - "NestorIA — Expérience"
Cohesion: 0.13
Nodes (15): Accessibility Floor, Ce que voit chaque profil (story 9), Component Patterns, Foundation, Information Architecture, Interaction Primitives, Key Flows, NestorIA — Expérience (+7 more)

### Community 210 - "Conception technique de l'epic E04 : bascule Zigbee2MQTT"
Cohesion: 0.15
Nodes (13): Assumptions, Ce qui change pour vous le jour J, Codebase grounding, Component and state flows, Conception technique de l'epic E04 : bascule Zigbee2MQTT, Constats sur Zigbee2MQTT et la ConBee III, Context and inherited spine, Open questions (+5 more)

### Community 211 - "Voir et piloter la maison depuis son téléphone, sur le Wi-Fi"
Cohesion: 0.24
Nodes (13): TestJetonHorlogeEnRetard(), roleConnu(), emetteur(), revOK(), signer(), TestEmettreRefuse(), TestEmettreVerifier(), TestJetonsRefuses() (+5 more)

### Community 212 - ".listerMesuresTechniques"
Cohesion: 0.17
Nodes (3): Sauvegarde, Supervision, Surveillance

### Community 213 - "story-piloter-les-vrais-equipements-zigbee-par-deconz-plan.md"
Cohesion: 0.15
Nodes (12): Boundaries & Constraints, Code Map, I/O & Edge-Case Matrix, Implementation Notes, Intent, Plan Change Log, Review Triage Log, Tasks & Acceptance (+4 more)

### Community 214 - "ADR-0005 : Jetons d'identité émis et vérifiés par le hub"
Cohesion: 0.12
Nodes (14): Boundaries & Constraints, Code Map, Design Notes, I/O & Edge-Case Matrix, Implementation Notes, Intent, Plan Change Log, Review Triage Log (+6 more)

### Community 215 - "Conception technique de l'epic E04 : bascule Zigbee2MQTT"
Cohesion: 0.25
Nodes (8): AD-11 — Arrêt dans l'ordre, commandes comprises, AD-12 — Connexion MQTT : même règle que deCONZ (AD-4), AD-13 — Accusé postérieur à l'envoi, AD-14 — Journal contrôlé avant la commande [ADOPTED], AD-15 — Journal borné et réparé à l'ouverture, AD-16 — Tolérance d'horloge sur l'émission seulement, AD-17 — Clé des jetons écrite puis mise en place, Décisions

### Community 216 - "Régler le chauffage et faire taire une ouverture oubliée"
Cohesion: 0.25
Nodes (7): Description, Invariants & Boundaries, Notes, References, Requirements, Régler le chauffage et faire taire une ouverture oubliée, Verification

### Community 217 - "eq"
Cohesion: 0.24
Nodes (13): Design Notes, TestConfigurationInvalide(), DepuisZ2M(), commande(), eq(), TestCapacitesHorsEquipementIgnorees(), TestCapteurClimatDevicesTempHumidityLua(), TestMarche() (+5 more)

### Community 219 - "story-piloter-en-local-un-equipement-simule-plan.md"
Cohesion: 0.20
Nodes (9): Boundaries & Constraints, Code Map, I/O & Edge-Case Matrix, Implementation Notes, Intent, Plan Change Log, Review Triage Log, Tasks & Acceptance (+1 more)

### Community 220 - "Le hub pilote les équipements Zigbee par Zigbee2MQTT"
Cohesion: 0.18
Nodes (11): Boundaries, Description, Done when, Invariants, Le hub pilote les équipements Zigbee par Zigbee2MQTT, Notes, OKRs, Outcome (+3 more)

### Community 222 - "messages/messages.go"
Cohesion: 0.25
Nodes (7): Consulter et piloter toute la maison à distance, Description, Invariants & Boundaries, Notes, References, Requirements, Verification

### Community 223 - "emisLe"
Cohesion: 0.15
Nodes (12): 2026-12-24 — Review pass, 2026-12-24 — Review pass (étape B), Boundaries & Constraints, Code Map, Implementation Notes, Intent, Plan Change Log, Recette à distance (2026-12-24) (+4 more)

### Community 224 - "Variables"
Cohesion: 0.25
Nodes (7): Description, Invariants & Boundaries, Notes, Piloter la maison de l'extérieur, sur téléphone et sur le web, References, Requirements, Verification

### Community 225 - "portier_test.go"
Cohesion: 0.20
Nodes (10): overrides, css-what, csv-parse, domutils, @faker-js/faker, glob, minimatch, parse5 (+2 more)

### Community 226 - "NestorIA"
Cohesion: 0.17
Nodes (12): AD-10 — Dépense bornée, AD-11 — Liaison suivie comme une mesure, AD-1 — Message direct, jamais mis en attente, AD-2 — La fonction attend la réponse elle-même, AD-3 — Une commande vit 4 secondes, AD-4 — Un seul chemin de commande dans le hub, AD-5 — Le hub décide de ce qui est permis à distance, AD-6 — Comptes Cognito, Google ensuite, même identité (+4 more)

### Community 227 - "Être prévenu d'une alerte sur son téléphone"
Cohesion: 0.25
Nodes (7): Description, Invariants & Boundaries, Notes, References, Requirements, Verification, Être prévenu d'une alerte sur son téléphone

### Community 228 - "domaine.test.ts"
Cohesion: 0.20
Nodes (9): Boundaries & Constraints, I/O & Edge-Case Matrix, Implementation Notes, Intent, Plan Change Log, Review Triage Log, Tasks & Acceptance, Verification (+1 more)

### Community 229 - "Mesure"
Cohesion: 0.09
Nodes (21): deRepos(), JoursFeries(), paques(), TestJoursFeriesJoursFeriesAPILua(), instant(), TestEmisLe(), emisLe(), ComptageEquipements (+13 more)

### Community 230 - "HubId"
Cohesion: 0.20
Nodes (9): Boundaries & Constraints, I/O & Edge-Case Matrix, Implementation Notes, Intent, Plan Change Log, Review Triage Log, Tasks & Acceptance, Verification (+1 more)

### Community 231 - "connecter"
Cohesion: 0.06
Nodes (21): Compter(), borner(), lireCorps(), lireEtats(), lireNoms(), nombre(), Verifier(), TestThermostatReprise() (+13 more)

### Community 232 - "AdresseHub"
Cohesion: 0.20
Nodes (9): Boundaries & Constraints, Code Map, Design Notes, I/O & Edge-Case Matrix, Implementation Notes, Intent, Plan Change Log, Tasks & Acceptance (+1 more)

### Community 233 - "Empreinte"
Cohesion: 0.20
Nodes (4): completer(), echapper(), interdit(), gestionnaire

### Community 234 - "Google"
Cohesion: 0.20
Nodes (10): AD-40 — Les ouvertures surveillées sont déclarées avec leurs délais, AD-41 — L'état est relu chaque seconde, sans minuteur par ouverture, AD-42 — Un rappel est un fait du registre des alertes, AD-43 — Un capteur muet ne prouve rien, AD-44 — Au redémarrage, on reprend sans rafale, AD-45 — « Laisser ouvert » vaut jusqu'à la fermeture, AD-46 — Domoticz prévient jusqu'à la livraison des notifications, Décisions de la story 3 (+2 more)

### Community 235 - "EcranAlertes"
Cohesion: 0.25
Nodes (8): Properties, Type, Name, OriginAccessControlOriginType, SigningBehavior, SigningProtocol, OriginAccessControlConfig, LecteurWeb

### Community 236 - "arch-epic-application-v1.md"
Cohesion: 0.08
Nodes (21): Description, Invariants & Boundaries, Notes, References, Requirements, Suivre les scénarios et les activer ou désactiver, Verification, Description (+13 more)

### Community 237 - "nouveau"
Cohesion: 0.25
Nodes (8): Properties, Type, DisplayName, Subscription, TopicName, MaisonMuette, Endpoint, Protocol

### Community 238 - ".Traiter"
Cohesion: 0.22
Nodes (8): Boundaries & Constraints, Code Map, Intent, Relevé mémoire (AD-40), Tasks & Acceptance, Verification, Vérification de conception, Étapes humaines

### Community 239 - "Mesure"
Cohesion: 0.26
Nodes (4): Machine, TestVersionAncienne(), Mesure, MesuresPi

### Community 240 - "TestModeRefus"
Cohesion: 0.17
Nodes (11): 2026-12-24 — Review pass, Boundaries & Constraints, Code Map, Implementation Notes, Intent, Plan Change Log, Recette à distance (2026-12-24), Review Triage Log (+3 more)

### Community 241 - "nouveauBancPont"
Cohesion: 0.27
Nodes (10): attendreQue(), nouveauBancPont(), TestAppairesEtHorsInventaire(), TestAppuis(), TestArchive(), TestCarteZigbeeMapLua(), TestDemandeSansReponse(), TestEtatRetenuDateDeSonEmission() (+2 more)

### Community 242 - "Décisions"
Cohesion: 0.50
Nodes (3): succesDeconz(), TestCleMasquee(), client

### Community 243 - "Voir et piloter la maison depuis son téléphone, sur le Wi-Fi"
Cohesion: 0.20
Nodes (9): Boundaries & Constraints, Code Map, I/O & Edge-Case Matrix, Implementation Notes, Intent, Plan Change Log, Review Triage Log, Verification (+1 more)

### Community 244 - "ecrire"
Cohesion: 0.33
Nodes (6): ADR-0002 : Zigbee2MQTT, bascule en une fois sur la ConBee III, Alternatives, Conséquences, Contexte, Décision, Plan de migration

### Community 245 - "Serveur"
Cohesion: 0.32
Nodes (3): jeton(), regler(), relier()

### Community 246 - "ADR-0015 : L'API locale du hub, relayée à distance"
Cohesion: 0.33
Nodes (6): ADR-0015 : L'API locale du hub, relayée à distance, Alternatives, Conséquences, Contexte, Décision, Références

### Community 247 - "Calendrier"
Cohesion: 0.24
Nodes (12): lirePhase(), lireSoiree(), TestPhasesDuDepot(), Nouveau(), calendrierMaison(), h(), fichierPhases, phaseYAML (+4 more)

### Community 248 - "workflow_run"
Cohesion: 0.40
Nodes (5): ADR-0007 : connexion native à la box Tydom, chiffrement ancien isolé dans un relais, Alternatives, Conséquences, Contexte, Décision

### Community 249 - "Faux"
Cohesion: 0.53
Nodes (5): Annoncer(), couper(), sujet(), texte(), Noms

### Community 250 - "application-web.spec.ts"
Cohesion: 0.20
Nodes (9): Boundaries & Constraints, I/O & Edge-Case Matrix, Implementation Notes, Intent, Plan Change Log, Review Triage Log, Tasks & Acceptance, Verification (+1 more)

### Community 251 - "NestorIA — Design"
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
Cohesion: 0.50
Nodes (4): API distante, Messages entre AWS et le hub, Refus et échecs, Story seam contracts

### Community 256 - "story-piloter-le-chauffage-par-tydom-plan.md"
Cohesion: 0.20
Nodes (9): Boundaries & Constraints, Code Map, I/O & Edge-Case Matrix, Implementation Notes, Intent, Plan Change Log, Review Triage Log, Verification (+1 more)

### Community 257 - "story-piloter-les-volets-par-tydom-plan.md"
Cohesion: 0.27
Nodes (8): main(), identifiant(), masquer(), evenement(), TestIdentifiantEtMasque(), TestRefusNeJournaliseNiNomNiAdresse(), TestSeulUnAdministrateurCreeUnProfil(), Handler

### Community 258 - "RetoursConnexion"
Cohesion: 0.29
Nodes (6): Boundaries & Constraints, Implementation Notes, Intent, Tasks & Acceptance, Verification, Vérification de conception

### Community 259 - "Basculer les équipements Zigbee sur Zigbee2MQTT"
Cohesion: 0.29
Nodes (7): API, Commande et arrêt, Constats dans le code livré, Déploiement, Modèle de données, Sans décision à prendre, Story 6 : fiabiliser le pilotage local

### Community 260 - "story-connaitre-la-presence-et-la-connexion-par-la-freebox-plan.md"
Cohesion: 0.31
Nodes (11): conforme(), canal, ordre(), relayer(), requete(), TestCommandeRelayee(), TestCorpsEnBase64(), TestEchecs() (+3 more)

### Community 261 - "Fiabiliser le pilotage local du hub"
Cohesion: 0.25
Nodes (7): Description, Fiabiliser le pilotage local du hub, Invariants & Boundaries, Notes, References, Requirements, Verification

### Community 263 - "story-piloter-les-volets-par-tydom-plan.md"
Cohesion: 0.33
Nodes (6): ADR-0019 : Notifications envoyées par le hub, par Firebase, Alternatives, Conséquences, Contexte, Décision, Références

### Community 264 - "Resources"
Cohesion: 0.08
Nodes (26): Type, Properties, Type, DependsOn, Type, Type, Properties, Type (+18 more)

### Community 265 - "ADR-0011 : Scénarios déclarés dans la configuration, repris à Domoticz story par story"
Cohesion: 0.33
Nodes (6): ADR-0011 : Scénarios déclarés dans la configuration, repris à Domoticz story par story, Alternatives, Conséquences, Contexte, Décision, Références

### Community 266 - "Décision"
Cohesion: 0.11
Nodes (18): ADR-0005 : Jetons d'identité émis et vérifiés par le hub, Alternatives, Appairage (une fois par téléphone), Articulation avec Cognito et AWS (ADR-0004), Clé du hub, Conséquences, Contexte, Décision (+10 more)

### Community 267 - "ADR-0013 : Connexion Google par Cognito, comptes rattachés à l'avance"
Cohesion: 0.33
Nodes (6): ADR-0013 : Connexion Google par Cognito, comptes rattachés à l'avance, Alternatives, Conséquences, Contexte, Décision, Références

### Community 268 - "jetonAbonnement"
Cohesion: 0.23
Nodes (14): lireContenu(), Nouveau(), cible(), nouveauBanc(), TestEchecRepriseEtAlerte(), TestInternetCoupe(), TestInviteNeRecoitRien(), TestOubliEtCoupure() (+6 more)

### Community 269 - "bancBouton"
Cohesion: 0.33
Nodes (5): AWSTemplateFormatVersion, Conditions, GoogleActif, Description, Transform

### Community 270 - "probleme"
Cohesion: 0.17
Nodes (7): Distante, Code Map, Vérification de conception, methodeNonPrevue(), probleme(), PlusBas(), Role

### Community 271 - "service"
Cohesion: 0.17
Nodes (14): Implementation Notes, enregistrerProtocoles(), main(), TestMain(), EnregistrerProtocole(), TestRegistreDesProtocoles(), TestInventaireReel(), passerelleDuReleve() (+6 more)

### Community 272 - "GoogleSecret"
Cohesion: 0.40
Nodes (5): Default, Description, NoEcho, Type, GoogleSecret

### Community 273 - "Type"
Cohesion: 0.20
Nodes (9): Boundaries & Constraints, Code Map, Implementation Notes, Intent, Plan Change Log, Review Triage Log, Tasks & Acceptance, Verification (+1 more)

### Community 274 - "journal/robustesse_test.go"
Cohesion: 0.45
Nodes (9): tronquer(), actions(), ouvrir(), TestEntreeEnEchecEcriteALaFermeture(), TestEntreeEnEchecReecrite(), TestLigneCoupeePuisEntree(), TestPlaceInsuffisante(), TestRelectureCompactee() (+1 more)

### Community 275 - "GoogleClient"
Cohesion: 0.50
Nodes (4): Default, Description, Type, GoogleClient

### Community 276 - "ADR-0006 : pilotage transitoire des équipements Zigbee par l'API REST de deCONZ"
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

### Community 283 - "piloter-les-volets.spec.ts"
Cohesion: 0.12
Nodes (8): SujetReponses(), decoder(), estID(), horsEcheance(), probleme(), Liaison, ReponseRequete, Auteur

### Community 284 - "Basculer les équipements Zigbee sur Zigbee2MQTT"
Cohesion: 0.20
Nodes (7): Basculer les équipements Zigbee sur Zigbee2MQTT, Description, Invariants & Boundaries, Notes, References, Requirements, Verification

### Community 285 - "Story seam contracts"
Cohesion: 0.70
Nodes (4): actifs(), entetes(), jeton(), relier()

### Community 286 - ".Handle"
Cohesion: 0.15
Nodes (13): AD-61 — Le rôle appartient au profil, dans la configuration du hub, AD-62 — Le rôle le plus bas l'emporte, AD-63 — Un rôle minimal par route, vérifié en un seul endroit, AD-64 — L'application suit le rôle donné par le hub, AD-65 — L'invité : les droits maintenant, le lien plus tard, AD-66 — Un écran partagé a le rôle du compte connecté, Ce que chaque profil peut faire, Constats de la story 9 (+5 more)

### Community 287 - "NestorIA"
Cohesion: 0.50
Nodes (4): Arborescence, Documentation, NestorIA, Nommage

### Community 288 - "EnregistrerProtocole"
Cohesion: 0.08
Nodes (31): lireAdresse(), protocole(), depuisDeconz(), TestConversions(), versDeconz(), versLuminosite(), versNiveau(), Nouveau() (+23 more)

### Community 290 - "story-fiabiliser-le-pilotage-local-du-hub-plan.md"
Cohesion: 0.29
Nodes (7): Description, Invariants & Boundaries, Notes, References, Requirements, Verification, Voir et piloter la maison depuis son téléphone, sur le Wi-Fi

### Community 291 - "Noms"
Cohesion: 0.40
Nodes (4): Auteur, Commande, Reponse, reponse

### Community 294 - "Inventaire de parité Domoticz"
Cohesion: 0.25
Nodes (8): Groupes (5), Hors équipements, Inventaire de parité Domoticz, Paramètres actuels des scénarios, Règles et scénarios à reproduire (32 scripts dzVents), Trois catégories, Équipements (22), État et supervision

### Community 295 - "Voir ce qui ne va pas dans la maison"
Cohesion: 0.25
Nodes (7): Description, Invariants & Boundaries, Notes, References, Requirements, Verification, Voir ce qui ne va pas dans la maison

### Community 296 - "messages/messages.go"
Cohesion: 0.40
Nodes (5): Application Android, AWS (accès distant), Déploiement : règles et tests, Règles à respecter, Tests de bout en bout

### Community 297 - "ADR-0006 : pilotage transitoire des équipements Zigbee par l'API REST de deCONZ"
Cohesion: 0.50
Nodes (4): depends_on, image, ports, hub

### Community 298 - "integration/scenarios_test.go"
Cohesion: 0.52
Nodes (5): choisirEtat(), scenario(), TestChoisirEtatDUnScenario(), TestChoisirEtatRefuse(), TestScenariosPublies()

### Community 299 - "Plan de bascule"
Cohesion: 0.33
Nodes (6): Fiches des équipements, Jour J, Lots, Plan de bascule, Retour arrière, Répétition, une semaine avant

### Community 300 - "demarrerNotifications"
Cohesion: 0.18
Nodes (10): vueProfil, configurerNotifications(), demarrerNotifications(), LireCompte(), TestCleInvalide(), Couleur, Profil, Profils (+2 more)

### Community 301 - "Décisions"
Cohesion: 0.33
Nodes (6): AD-18 — Une prise qui alimente une lumière est une `lumiere_switch` [ADOPTED], AD-19 — État calculé à la lecture, sur les équipements disponibles, AD-20 — Une commande par équipement final, toutes en même temps, AD-21 — Lumière coupée au mur : signalée, pas en échec [ADOPTED], AD-22 — `commandeId` rattache les membres au groupe, Décisions

### Community 303 - "Data schema and migrations"
Cohesion: 0.33
Nodes (6): ADR-0021 : Le rôle d'une personne est porté par son profil, dans la configuration du hub, Alternatives, Conséquences, Contexte, Décision, Références

### Community 304 - "ADR-0014 : Application Android et web avec Expo et React Native"
Cohesion: 0.33
Nodes (6): ADR-0014 : Application Android et web avec Expo et React Native, Alternatives, Conséquences, Contexte, Décision, Références

### Community 305 - "ADR-0022 : Pass invité signé par le hub, filtré par le cloud, décidé par le hub"
Cohesion: 0.33
Nodes (6): ADR-0022 : Pass invité signé par le hub, filtré par le cloud, décidé par le hub, Alternatives, Conséquences, Contexte, Décision, Références

### Community 306 - "ADR-0004 : Hub local + AWS comme plan de contrôle"
Cohesion: 0.40
Nodes (5): ADR-0004 : Hub local + AWS comme plan de contrôle, Alternatives, Conséquences, Contexte, Décision

### Community 307 - "Requete"
Cohesion: 0.50
Nodes (4): Auteur, Commande, Requete, servies

### Community 308 - "masquerFichiers"
Cohesion: 0.67
Nodes (3): masquerFichiers(), TestMasquerFichiers(), Fichier

### Community 309 - "Story seam contracts"
Cohesion: 0.50
Nodes (4): API du hub, Messages MQTT, Scénarios du bouton, Story seam contracts

### Community 310 - "Data schema and migrations"
Cohesion: 0.50
Nodes (4): Configuration, Data schema and migrations, Pile Docker, Sauvegarde

## Knowledge Gaps
- **3 isolated node(s):** `github.com/vzwingma/NestorIA/composants/cloud`, `github.com/vzwingma/NestorIA/composants/hub`, `expo/tsconfig.base`
  These have ≤1 connection - possible missing edges or undocumented components. (Counts symbols only; 2126 node(s) total have ≤1 connection when file, concept and rationale nodes are included.)
- **24 thin communities (<3 nodes) omitted from report** — run `graphify query` to explore isolated nodes.

## Suggested Questions
_Questions this graph is uniquely positioned to answer:_

- **Why does `Code Map` connect `attendre` to `Autorite`, `Invariants and decisions`, `portier_test.go`, `EnregistrerProtocole`?**
  _High betweenness centrality (0.078) - this node is a cross-community bridge._
- **What connects `github.com/vzwingma/NestorIA/composants/cloud`, `github.com/vzwingma/NestorIA/composants/hub`, `expo/tsconfig.base` to the rest of the system?**
  _3 weakly-connected nodes found - possible documentation gaps or missing edges._
- **Should `go_pkg_time` be split into smaller, more focused modules?**
  _Cohesion score 0.06654534425235062 - nodes in this community are weakly interconnected._
- **Why does `techniqueADistance()` connect `types.ts` to `go_pkg_time`, `log/slog.Logger`?**
  _High betweenness centrality (0.073) - this node is a cross-community bridge._
- **Should `Serveur` be split into smaller, more focused modules?**
  _Cohesion score 0.14919354838709678 - nodes in this community are weakly interconnected._
- **Why does `Niveau` connect `Autorite` to `story-fiabiliser-la-confirmation-des-commandes-deconz-plan.md`, `attendre`?**
  _High betweenness centrality (0.068) - this node is a cross-community bridge._
- **Should `tydom/tydom_test.go` be split into smaller, more focused modules?**
  _Cohesion score 0.1111111111111111 - nodes in this community are weakly interconnected._