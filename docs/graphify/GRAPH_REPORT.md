# Graph Report - nestoria  (2026-12-27)

## Corpus Check
- 534 files · ~493,801 words
- Verdict: corpus is large enough that graph structure adds value.
- Unclassified: 108 file(s) not represented in the graph (top: .bru 89, (none) 8, .toml 8)

## Summary
- 6262 nodes · 18161 edges · 333 communities (310 shown, 23 thin omitted)
- Extraction: 86% EXTRACTED · 14% INFERRED · 0% AMBIGUOUS · INFERRED: 2497 edges (avg confidence: 0.85)
- Token cost: 415,041 input · 0 output

## Graph Freshness
- Built from commit: `2e3a78c3`
- Run `git rev-parse HEAD` and compare to check if the graph is stale.
- Run `graphify update .` after code changes (no API cost).

## Community Hubs (Navigation)
- nestor-ia-hub/main.go
- .Routes
- nouveauBanc
- scenarios.tsx
- Nouveau
- testing.T
- fusionner
- Autorite
- Moteur
- Entree
- Moteur
- with
- docker-compose.e2e.yml
- Conception technique de l'epic E05 : accès distant
- attendreDispo
- @playwright/test
- environment
- mesure_latence_domoticz.py
- groups
- DistributionConfig
- Parameters
- Registre
- Conception technique de l'epic E03 : scénarios, mode et présence
- app/package.json
- Box
- Adaptateur
- Instantane
- io.Writer
- Le hub pilote les volets et le chauffage par la box Tydom
- Outputs
- nestor-ia-tydom-tls/main_test.go
- Autorite
- Capacite
- nouvelleMaison
- Properties
- environment
- maison.tsx
- etat.tsx
- Budget
- Properties
- Properties
- Simulateur
- Modèle de données
- steps
- Conception technique de l'epic E04 : bascule Zigbee2MQTT
- _layout.tsx
- net/http.ResponseWriter
- with
- Properties
- scenarios.tsx
- Charger
- Client
- API locale du hub
- time.Duration
- eq
- jobs
- nouveauBancPont
- Properties
- demarrerSurveillance
- relais.mjs
- zigbee
- Properties
- Policies
- NestorIA : architecture cible
- env
- zigbee
- Serveur
- Story 2 : piloter des groupes
- Décisions
- SecurityHeadersConfig
- story-basculer-les-equipements-zigbee-sur-zigbee2mqtt-plan.md
- soleil.go
- Cle
- Story 3 : consulter et piloter toute la maison à distance
- plan-1-5-corrections-revue.md
- scenarios
- context.Context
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
- envoyer
- Invariants and decisions
- Décisions
- Story 3 : présence, Freebox et alertes
- Story 5 : être prévenu d'une alerte sur son téléphone
- nouveauBanc
- Adaptateur
- CreerFournisseur
- aws
- hub.yml
- AGENTS.md
- monter
- scenarios
- amorce.yaml
- deconz
- Commander une lumière à distance
- Invariants and decisions
- Connaître la présence et la connexion par la Freebox
- Fiabiliser la confirmation des commandes deCONZ
- nouveauBanc
- Piloter en local un équipement simulé
- nouveauBancPont
- Superviser les équipements, la carte Zigbee et le Raspberry Pi
- deconz/deconz_test.go
- Mesure
- Properties
- groupes
- context.Context
- Properties
- Properties
- Fournisseur
- aws
- sim
- api/api_test.go
- groupes
- ecrire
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
- Charger
- NAS
- Adaptateur
- perimetre
- pieces
- mesures
- Nouveau
- Story 2 : se connecter avec son compte Google
- Liaison
- Properties
- adr/README.md
- story-connaitre-la-phase-de-la-journee-et-le-mode-du-domicile-plan.md
- Instantane
- demarrerTydom
- tydom
- mesures
- Décisions
- Invariants and decisions
- Erreur
- sync.Mutex
- CLAUDE.md
- index.tsx
- github.com/vzwingma/NestorIA/composants/cloud
- github.com/vzwingma/NestorIA/composants/hub
- nouveauBanc
- nas
- story-se-connecter-avec-son-compte-google-plan.md
- Statement
- Story 2 : éclairage et moteur de scénarios
- attendreDispo
- Canal
- story-voir-et-piloter-la-maison-sur-le-wifi-plan.md
- Story 3 : l'application hors de la maison et sur le web
- Inventaire de parité Domoticz
- Conception technique de l'epic E06 : application v1
- Se connecter avec son compte Google
- manifest.json
- tydom/tydom_test.go
- .commanderGroupe
- Deploiement
- erreurMasquee
- Properties
- Ouvrir
- PublicAccessBlockConfiguration
- tsconfig.json
- with
- sync.Mutex
- demarrer
- integration/scenarios_test.go
- profils
- profils
- gestionnaire
- app.json
- app/README.md
- Groupe
- Décisions de la story 2
- Piloter le chauffage par Tydom
- Lire les logs du hub à l'œil
- playwright/package.json
- freebox
- Story 4 : volets et chauffage
- Invariants and decisions
- Connaître la phase de la journée et le mode du domicile
- Ergonomie de l'epic E06 : application v1
- La famille voit et pilote la maison depuis l'application NestorIA
- Décisions de la story 4
- lireDeclencheur
- nouvelle
- NestorIA — Expérience
- monter
- emetteur
- Piloter les volets et le chauffage selon la phase, le mode et la présence
- nouveau
- Piece
- volet
- Régler le chauffage et faire taire une ouverture oubliée
- Piloter des groupes natifs
- nestor-ia-tydom-tls/main_test.go
- Le hub pilote les équipements Zigbee par Zigbee2MQTT
- Consulter et piloter toute la maison à distance
- story-consulter-et-piloter-toute-la-maison-a-distance-plan.md
- integration/groupes_test.go
- Inconnu
- Invariants and decisions
- api/api_test.go
- story-suivre-les-scenarios-et-les-activer-ou-desactiver-plan.md
- Statut
- story-suivre-les-scenarios-et-les-activer-ou-desactiver-plan.md
- github.com/eclipse/paho.mqtt.golang.Client
- Éclairer la maison selon la phase et la présence
- gestionnaire
- Google
- OriginAccessControlConfig
- Type
- Régler le chauffage et faire taire une ouverture oubliée
- Voir et piloter la maison depuis son téléphone, sur le Wi-Fi
- story-commander-une-lumiere-a-distance-plan.md
- story-piloter-la-maison-de-l-exterieur-sur-telephone-et-sur-le-web-plan.md
- bancBouton
- Invariants and decisions
- story-piloter-le-chauffage-par-tydom-plan.md
- messages/messages.go
- Statut
- ADR-0015 : L'API locale du hub, relayée à distance
- steps
- workflow_run
- Faux
- application-web.spec.ts
- NestorIA — Design
- ADR-0001 : Go pour le hub et les services cloud
- connecter
- Story 6 : fiabiliser le pilotage local
- LireReglages
- story-connaitre-la-presence-et-la-connexion-par-la-freebox-plan.md
- Décisions
- .authentifier
- integration/scenarios_test.go
- main
- Certificat
- EndpointIoT
- ADR-0019 : Notifications envoyées par le hub, par Firebase
- piloter-les-volets.spec.ts
- ADR-0011 : Scénarios déclarés dans la configuration, repris à Domoticz story par story
- Décision
- ADR-0013 : Connexion Google par Cognito, comptes rattachés à l'avance
- nouveauBanc
- main
- probleme
- ADR-0005 : Jetons d'identité émis et vérifiés par le hub
- ADR-0019 : Notifications envoyées par le hub, par Firebase
- arch-epic-application-v1.md
- NestorIA — Design
- Hub NestorIA
- ADR-0006 : pilotage transitoire des équipements Zigbee par l'API REST de deCONZ
- Déploiement : règles et tests
- Story seam contracts
- Story seam contracts
- story-connaitre-la-phase-de-la-journee-et-le-mode-du-domicile-plan.md
- EndpointIoT
- story-voir-et-faire-selon-son-profil-plan.md
- piloter-les-volets.spec.ts
- ADR-0002 : Zigbee2MQTT, bascule en une fois sur la ConBee III
- Story seam contracts
- .demander
- NestorIA
- Piloter les vrais équipements Zigbee par deCONZ
- ADR-0003 : Signal bidirectionnel via signal-cli sur AWS
- ADR-0004 : Hub local + AWS comme plan de contrôle
- Faux
- jetonAbonnement
- application-journal.spec.ts
- Suivre les scénarios et les activer ou désactiver
- Voir et faire selon son profil
- Calendrier
- hub
- lirePlan
- Hub NestorIA
- Plan de bascule
- JoursFeries
- Story seam contracts
- ADR-0021 : Le rôle d'une personne est porté par son profil, dans la configuration du hub
- Data schema and migrations
- Protocole
- ADR-0004 : Hub local + AWS comme plan de contrôle
- verifierIdentite
- masquerFichiers
- time.Time
- nestor-ia-tydom-tls/main_test.go
- maison_test.go
- mongodb
- Piloter les vrais équipements Zigbee par deCONZ
- maison
- Voir et piloter la maison depuis son téléphone, sur le Wi-Fi
- ADR-0023 : Appairage par un code du hub, comptes Google associés sur le hub
- ADR-0024 : Le hub refuse les sessions distantes révoquées
- ADR-0025 : Historique des mesures dans MongoDB Atlas, écrit et lu par le hub
- Régler le chauffage et faire taire une ouverture oubliée
- Superviser les équipements, la carte Zigbee et le Raspberry Pi
- demarrerSurveillance
- jetonAbonnement
- Story 6 : fiabiliser le pilotage local
- freebox
- parcours.sh
- Piloter des groupes natifs
- tydom
- masquerFichiers
- TestAutoriserTydom
- .lire
- .lireMaison

## God Nodes (most connected - your core abstractions)
1. `Serveur` - 107 edges
2. `appeler()` - 74 edges
3. `Revendications` - 62 edges
4. `Registre` - 61 edges
5. `Equipement` - 55 edges
6. `Capacite` - 55 edges
7. `useMaison()` - 53 edges
8. `Adaptateur` - 49 edges
9. `Charger()` - 46 edges
10. `Adaptateur` - 43 edges

## Surprising Connections (you probably didn't know these)
- `Verification` --references--> `valeurRetenue()`  [INFERRED]
  _bmad-output/initiative-nestor-ia/tickets/epic-scenarios-mode-presence/tickets/story-piloter-les-volets-et-le-chauffage-selon-la-phase-le-mode-et-la-presence.md → composants/hub/internal/integration/volets_scenarios_test.go
- `Constats dans l'existant` --references--> `Service`  [INFERRED]
  _bmad-output/initiative-nestor-ia/tickets/epic-scenarios-mode-presence/arch-epic-scenarios-mode-presence/arch-epic-scenarios-mode-presence.md → composants/hub/internal/commandes/commandes.go
- `Codebase grounding` --references--> `Instantane`  [INFERRED]
  _bmad-output/initiative-nestor-ia/tickets/epic-socle-du-hub/arch-epic-socle-du-hub/arch-epic-socle-du-hub.md → composants/hub/internal/modele/modele.go
- `AD-51 — Un jeton que le hub connaît, et rien d'autre` --references--> `appareil`  [INFERRED]
  _bmad-output/initiative-nestor-ia/tickets/epic-acces-distant/arch-epic-acces-distant/arch-epic-acces-distant.md → composants/hub/internal/simulateur/simulateur.go
- `Jeton d'appareil (administrateur, plus tard enfant)` --references--> `appareil`  [INFERRED]
  docs/architecture/adr/0005-jetons-identite-emis-par-le-hub.md → composants/hub/internal/simulateur/simulateur.go

## Import Cycles
- 2-file cycle: `composants/hub/internal/api/distant_test.go -> composants/hub/internal/api/roles_test.go -> composants/hub/internal/api/distant_test.go`
- 2-file cycle: `composants/hub/internal/distant/distant_test.go -> composants/hub/internal/distant/messages_test.go -> composants/hub/internal/distant/distant_test.go`
- 2-file cycle: `composants/hub/internal/distant/distant_test.go -> composants/hub/internal/distant/requete_test.go -> composants/hub/internal/distant/distant_test.go`
- 2-file cycle: `composants/hub/internal/scenarios/bouton_test.go -> composants/hub/internal/scenarios/scenarios_test.go -> composants/hub/internal/scenarios/bouton_test.go`
- 2-file cycle: `composants/cloud/internal/api/api_test.go -> composants/cloud/internal/api/association_test.go -> composants/cloud/internal/api/api_test.go`
- 2-file cycle: `composants/cloud/internal/api/api_test.go -> composants/cloud/internal/api/invite_test.go -> composants/cloud/internal/api/api_test.go`
- 2-file cycle: `composants/cloud/internal/api/association_test.go -> composants/cloud/internal/api/invite_test.go -> composants/cloud/internal/api/association_test.go`
- 2-file cycle: `composants/hub/internal/distant/messages_test.go -> composants/hub/internal/distant/requete_test.go -> composants/hub/internal/distant/messages_test.go`
- 3-file cycle: `composants/hub/internal/distant/distant_test.go -> composants/hub/internal/distant/messages_test.go -> composants/hub/internal/distant/requete_test.go -> composants/hub/internal/distant/distant_test.go`
- 3-file cycle: `composants/hub/internal/distant/distant_test.go -> composants/hub/internal/distant/requete_test.go -> composants/hub/internal/distant/messages_test.go -> composants/hub/internal/distant/distant_test.go`
- 3-file cycle: `composants/cloud/internal/api/api_test.go -> composants/cloud/internal/api/association_test.go -> composants/cloud/internal/api/invite_test.go -> composants/cloud/internal/api/api_test.go`
- 3-file cycle: `composants/cloud/internal/api/api_test.go -> composants/cloud/internal/api/invite_test.go -> composants/cloud/internal/api/association_test.go -> composants/cloud/internal/api/api_test.go`

## Communities (333 total, 23 thin omitted)

### Community 0 - "nestor-ia-hub/main.go"
Cohesion: 0.06
Nodes (21): cleDistante, cleRecu, demandeValeur, Ouverture, TestValiderAdresse(), ValiderAdresse(), estDeconz(), TestIsolation() (+13 more)

### Community 1 - ".Routes"
Cohesion: 0.05
Nodes (90): Alertes(), EcranAlertes(), EcranEtat(), ICONES, st, Vue, VuesDeLEtat(), bouton() (+82 more)

### Community 2 - "nouveauBanc"
Cohesion: 0.21
Nodes (13): roleConnu(), emetteur(), revOK(), signer(), TestEmettreRefuse(), TestEmettreVerifier(), TestJetonsRefuses(), TestTypesJamaisInterchangeables() (+5 more)

### Community 3 - "scenarios.tsx"
Cohesion: 0.11
Nodes (27): vueInvite, Boundaries & Constraints, Code Map, I/O & Edge-Case Matrix, Implementation Notes, Intent, Plan Change Log, Review Triage Log (+19 more)

### Community 4 - "Nouveau"
Cohesion: 0.10
Nodes (55): TestDemarrageDeconzSansMQTT(), fauxDeconz(), attendre(), commanderEnFond(), connecter(), demarrer(), demarrerSur(), evenementLumiere() (+47 more)

### Community 5 - "testing.T"
Cohesion: 0.05
Nodes (74): Verification, attendre(), commander(), demarrer(), TestCommandeEtReponse(), TestHubAbsent(), TestHubMuet(), TestIoTInjoignable() (+66 more)

### Community 6 - "fusionner"
Cohesion: 0.06
Nodes (36): BRANCHE, GH_TOKEN, PR, SHA, concurrency, if, name, permissions (+28 more)

### Community 7 - "Autorite"
Cohesion: 0.09
Nodes (42): Code Map, Code Map, EcranMaison(), allumage(), regler(), tuileEquipement(), tuileGroupe(), Etat() (+34 more)

### Community 8 - "Moteur"
Cohesion: 0.09
Nodes (22): Code Map, Motif(), changement(), declencheur(), ecarte(), execution(), motifScenario(), position() (+14 more)

### Community 9 - "Entree"
Cohesion: 0.09
Nodes (31): Vérification de conception, Boundaries & Constraints, I/O & Edge-Case Matrix, Implementation Notes, Intent, Plan Change Log, Review Triage Log, Tasks & Acceptance (+23 more)

### Community 10 - "Moteur"
Cohesion: 0.10
Nodes (20): AD-1 — L'invité passe par le site en ligne, avec ou sans le Wi-Fi de la maison, AD-2 — Un code court, puis un pass, tous deux signés par le hub, AD-3 — Deux contrôles : AWS vérifie la signature, le hub décide, AD-4 — La liste des invités vit sur le hub, AD-5 — Une durée choisie à la création, AD-6 — Un invité compte comme présent si on le dit, AD-7 — L'invité garde les écrans du téléphone, AD-8 — Google rend un pass, il ne crée pas de compte NestorIA (+12 more)

### Community 11 - "with"
Cohesion: 0.06
Nodes (32): with, args, aws-region, build-args, cache, cache-dependency-path, check-latest, context (+24 more)

### Community 12 - "docker-compose.e2e.yml"
Cohesion: 0.11
Nodes (16): Alerte, Rappels, Notifications, vueAlerte, ecrireContenu(), condition(), famille(), nombreRappels() (+8 more)

### Community 13 - "Conception technique de l'epic E05 : accès distant"
Cohesion: 0.11
Nodes (18): API distante, Assumptions, Component and state flows, Conception technique de l'epic E05 : accès distant, Context and inherited spine, Coût, Data schema and migrations, Déploiement (+10 more)

### Community 14 - "attendreDispo"
Cohesion: 0.09
Nodes (22): AD-41 — Le hub envoie lui-même, par Firebase, AD-42 — Trois familles, trois façons de déranger, AD-43 — Une notification par alerte, même après une coupure, AD-44 — Les rappels d'ouverture viennent de la story 3.3, AD-45 — Un texte utile, et ce que Google voit, AD-46 — Chaque téléphone s'inscrit, à la maison ou dehors, AD-47 — Dans l'application : demander une fois, ouvrir au bon endroit, AD-48 — Internet coupé : l'essentiel, sans service permanent (+14 more)

### Community 15 - "@playwright/test"
Cohesion: 0.10
Nodes (3): @playwright/test, Alerte, PHASES

### Community 16 - "environment"
Cohesion: 0.05
Nodes (36): NESTOR_IA_CHIFFREMENT_CLE, NESTOR_IA_DECONZ_CLE, NESTOR_IA_DECONZ_URL, NESTOR_IA_DISTANT_CERTIFICAT, NESTOR_IA_DISTANT_TECHNIQUE, NESTOR_IA_DISTANT_URL, NESTOR_IA_FREEBOX_URL, NESTOR_IA_HISTORIQUE_URL (+28 more)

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
Cohesion: 0.20
Nodes (10): Description, Type, Description, Type, Description, Type, Parameters, DemandeCertificat (+2 more)

### Community 21 - "Registre"
Cohesion: 0.14
Nodes (10): Cible, Registre, meme(), TestElagage(), TestLogs(), TestUneAlerteParCondition(), enUTC(), Surveiller() (+2 more)

### Community 22 - "Conception technique de l'epic E03 : scénarios, mode et présence"
Cohesion: 0.13
Nodes (15): Analyse critique et alternatives, API, Assumptions, Codebase grounding, Component and state flows, Conception technique de l'epic E03 : scénarios, mode et présence, Context and inherited spine, Data schema and migrations (+7 more)

### Community 23 - "app/package.json"
Cohesion: 0.04
Nodes (68): dependencies, expo-alternate-app-icons@11.0.0, expo-auth-session@~58.0.21, expo-build-properties@~58.0.12, expo-camera@~58.0.15, expo-constants@~58.0.16, expo-crypto@~58.0.9, expo-file-system@~58.0.18 (+60 more)

### Community 24 - "Box"
Cohesion: 0.07
Nodes (26): lireHoteTydom(), NormaliserIdentifiant(), aleatoire(), borner(), connecter(), lireCorps(), lireEtats(), lireNoms() (+18 more)

### Community 25 - "Adaptateur"
Cohesion: 0.11
Nodes (12): MemeValeur(), TestAbonnementNonConfirme(), TestAccusePosterieurALEnvoi(), TestPerteSignaleeApresReconnexion(), TestEmisLe(), copie(), emisLe(), lireDispo() (+4 more)

### Community 26 - "Instantane"
Cohesion: 0.18
Nodes (8): Codebase grounding, Ordres(), TestOrdres(), TestAiguillageParProtocole(), Pilote, pilote, Options, Instantane

### Community 27 - "io.Writer"
Cohesion: 0.15
Nodes (24): inviterAppareil(), preparerDistant(), drapeaux(), emettreJeton(), env(), lancer(), afficherQR(), preparerSauvegarde() (+16 more)

### Community 28 - "Le hub pilote les volets et le chauffage par la box Tydom"
Cohesion: 0.10
Nodes (18): Boundaries, Description, Done when, Invariants, Le hub pilote les volets et le chauffage par la box Tydom, Notes, OKRs, Outcome (+10 more)

### Community 29 - "Outputs"
Cohesion: 0.13
Nodes (15): Value, Value, Value, Value, Description, Outputs, AdresseApi, Client (+7 more)

### Community 30 - "nestor-ia-tydom-tls/main_test.go"
Cohesion: 0.23
Nodes (13): finitSansSaut(), Ouvrir(), TestFichierEtRelecture(), tronquer(), actions(), ouvrir(), TestEntreeEnEchecEcriteALaFermeture(), TestEntreeEnEchecReecrite() (+5 more)

### Community 31 - "Autorite"
Cohesion: 0.13
Nodes (33): TestConsigneEnEchec(), TestConsigneNonConfirmee(), TestConsigneTydomHeatSetPointLua(), TestLectureTydomHeatGetTempLua(), TestThermostatSante(), TestThermostatValeursNonSures(), attendre(), dureesTest() (+25 more)

### Community 32 - "Capacite"
Cohesion: 0.09
Nodes (31): Gravite(), TestGravite(), lireOuvertures(), Duree(), Nouvelle(), prochain(), nouvelle(), TestCapteurPerdu() (+23 more)

### Community 33 - "nouvelleMaison"
Cohesion: 0.27
Nodes (13): nouvelleMaison(), TestAnneeEntiere(), TestChangementDHeure(), TestDecalageSoiree(), TestEtePasDeRetourEnArriereScene2bLua(), TestHorlogeNonSynchronisee(), TestJourneeAussitotScene2aLua(), TestJoursDeReposJoursFeriesAPILua() (+5 more)

### Community 34 - "Properties"
Cohesion: 0.13
Nodes (24): Authorizers, Cognito, IdentitySource, JwtConfiguration, Properties, Type, Properties, Type (+16 more)

### Community 35 - "environment"
Cohesion: 0.12
Nodes (17): CI, NESTOR_IA_BIN, NESTOR_IA_DONNEES, NESTOR_IA_FREEBOX_URL, NESTOR_IA_HUB_ID, NESTOR_IA_MONGODB_URL, NESTOR_IA_SAUVEGARDE_MOT_DE_PASSE, NESTOR_IA_SAUVEGARDE_URL (+9 more)

### Community 36 - "maison.tsx"
Cohesion: 0.05
Nodes (86): Code Map, lire(), page(), appeler(), DELAI_COMMANDE, DELAI_COMMANDE_DISTANTE, DELAI_LECTURE, DELAI_LECTURE_DISTANTE (+78 more)

### Community 37 - "etat.tsx"
Cohesion: 0.27
Nodes (4): documentDe(), lignes(), TestPaquet(), file

### Community 38 - "Budget"
Cohesion: 0.11
Nodes (18): BudgetLimit, BudgetName, BudgetType, CostFilters, Properties, TimeUnit, Type, Amount (+10 more)

### Community 39 - "Properties"
Cohesion: 0.09
Nodes (23): Autres, Properties, AccessTokenValidity, AllowedOAuthFlows, AllowedOAuthFlowsUserPoolClient, AllowedOAuthScopes, CallbackURLs, ClientName (+15 more)

### Community 40 - "Properties"
Cohesion: 0.13
Nodes (22): Variables, Properties, LogGroup, Properties, Architectures, CodeUri, Environment, FunctionName (+14 more)

### Community 41 - "Simulateur"
Cohesion: 0.21
Nodes (7): archive(), ieee(), arrondi(), borne(), TestArretRepete(), appareil, Simulateur

### Community 42 - "Modèle de données"
Cohesion: 0.07
Nodes (28): Adresses, Appareils (`appareils.json`), Comptes associés (`comptes.json`), Disponibilité, Fichiers du volume de données, Groupes (`groupes.yaml`), Historique des mesures (E05 AD-70 à AD-78), Hors inventaire (+20 more)

### Community 43 - "steps"
Cohesion: 0.19
Nodes (22): steps, steps, steps, if, name, needs, runs-on, steps (+14 more)

### Community 44 - "Conception technique de l'epic E04 : bascule Zigbee2MQTT"
Cohesion: 0.22
Nodes (17): Review Triage Log, nouvelle(), TestAbandonSansReecriture(), TestAucunPilotage(), TestCoupureEtRedemarrage(), TestFichierAbime(), TestFichierImpossible(), TestHorlogeSureUneFois() (+9 more)

### Community 45 - "_layout.tsx"
Cohesion: 0.09
Nodes (37): afficheeALEcran(), alerteDe(), aRenouveler(), CANAUX, Choix, etatDesNotifications(), Inscription, Permission (+29 more)

### Community 46 - "net/http.ResponseWriter"
Cohesion: 0.36
Nodes (6): aleatoire(), refus(), repondre(), succes(), Etat, Freebox

### Community 47 - "with"
Cohesion: 0.05
Nodes (36): defaults, env, if, name, runs-on, steps, run, CLES (+28 more)

### Community 48 - "Properties"
Cohesion: 0.09
Nodes (23): ServerSideEncryptionConfiguration, Rules, LogFilePrefix, BucketEncryption, BucketName, LifecycleConfiguration, LoggingConfiguration, PublicAccessBlockConfiguration (+15 more)

### Community 49 - "scenarios.tsx"
Cohesion: 0.06
Nodes (69): Carte(), EcranScenarios(), carte(), lu(), ESTOMPE, ICONES, Ligne(), st (+61 more)

### Community 50 - "Charger"
Cohesion: 0.04
Nodes (72): case_(), components, $defs, operations, paths, webhooks, accorder(), Bilan (+64 more)

### Community 51 - "Client"
Cohesion: 0.06
Nodes (58): ActionsDuTelephone(), agir(), lu(), EcranReglages(), choix(), EtatLu(), lecture(), r (+50 more)

### Community 52 - "API locale du hub"
Cohesion: 0.17
Nodes (12): cleHub, cles, Handler, refus, auteur(), entetes(), Canal, lire() (+4 more)

### Community 53 - "time.Duration"
Cohesion: 0.15
Nodes (14): AD-29 — Un seul interrupteur, tenu par le hub, Boundaries & Constraints, Design Notes, I/O & Edge-Case Matrix, Implementation Notes, Intent, Plan Change Log, Review Triage Log (+6 more)

### Community 54 - "eq"
Cohesion: 0.11
Nodes (19): DeletionPolicy, Properties, Type, UpdateReplacePolicy, Properties, Type, Properties, Type (+11 more)

### Community 55 - "jobs"
Cohesion: 0.18
Nodes (11): defaults, name, runs-on, defaults, name, runs-on, run, application (+3 more)

### Community 56 - "nouveauBancPont"
Cohesion: 0.19
Nodes (17): adresseLibre(), attendreQue(), demarrerBroker(), equipementReel(), TestCoupureEtRetourDuBroker(), TestEtatAnterieurSansAccuse(), TestReconnexionApresBrokerMuet(), nouveauBancPont() (+9 more)

### Community 57 - "Properties"
Cohesion: 0.14
Nodes (14): email, email_verified, username, Condition, Properties, Type, AttributeMapping, ProviderDetails (+6 more)

### Community 58 - "demarrerSurveillance"
Cohesion: 0.11
Nodes (16): Boundaries, Description, Done when, Notes, Outcome, References, Requirements, Story Coverage Matrix (+8 more)

### Community 59 - "relais.mjs"
Cohesion: 0.07
Nodes (24): config, expo@^58.1.5, domaine(), fs, hoteDe(), path, { withAndroidManifest, withDangerousMod }, { X509Certificate } (+16 more)

### Community 60 - "zigbee"
Cohesion: 0.08
Nodes (23): pieceId, plan, ouvertures, alerteSecondes, attenteRetourSecondes, equipementId, rappelsSecondes, x (+15 more)

### Community 61 - "Properties"
Cohesion: 0.11
Nodes (18): AllowAdminCreateUserOnly, DeletionPolicy, Properties, Type, UpdateReplacePolicy, PreSignUp, AdminCreateUserConfig, AutoVerifiedAttributes (+10 more)

### Community 62 - "Policies"
Cohesion: 0.08
Nodes (30): Properties, Type, Statement, Version, MinimumLength, RequireLowercase, RequireNumbers, RequireUppercase (+22 more)

### Community 63 - "NestorIA : architecture cible"
Cohesion: 0.14
Nodes (14): 10. Feuille de route, 11. Thématiques à approfondir (entrées BMAD), 12. Questions ouvertes, 1. Résumé et recommandation, 2. Existant et problèmes, 3. Exigences et principes, 4. Solution cible, 5. Langages (+6 more)

### Community 64 - "env"
Cohesion: 0.12
Nodes (18): env, AWS_REGION, COURRIEL_ALERTES, DEMANDE_CERTIFICAT, EMPREINTE, FORCER, GOOGLE_CLIENT, GOOGLE_SECRET (+10 more)

### Community 65 - "zigbee"
Cohesion: 0.09
Nodes (22): pieceId, plan, ouvertures, alerteSecondes, equipementId, rappelsSecondes, x, y (+14 more)

### Community 66 - "Serveur"
Cohesion: 0.25
Nodes (16): le(), TestCommandeManuelleConservee(), TestOrdresEnvoyesEtPrevus(), maisonDeVolets(), TestDeviceModeDomicileLua(), TestDevicePresenceDomicileLuaEnJournee(), TestDevicePresenceDomicileLuaEnSoiree(), TestReglageManuelDesVoletsEtDeLaConsigne() (+8 more)

### Community 67 - "Story 2 : piloter des groupes"
Cohesion: 0.15
Nodes (25): aDistance(), TestAlerteADistance(), TestVoletsADistance(), TestCarteZigbee(), alerte(), attendre(), mesureVaut(), presenceVaut() (+17 more)

### Community 68 - "Décisions"
Cohesion: 0.15
Nodes (13): AD-32 — Une santé commune, lue par la passerelle, AD-33 — Pas d'alertes en cascade, AD-34 — Une route pour les deux cartes, le maillage en option, AD-35 — Raspberry Pi lu sans privilège, AD-36 — NAS suivi par la Freebox, AD-37 — Sauvegarde poussée par WebDAV [ADOPTED], AD-38 — Archive chiffrée, sans la clé des jetons, AD-39 — Statuts, mesures et alertes : une forme, plusieurs producteurs (+5 more)

### Community 69 - "SecurityHeadersConfig"
Cohesion: 0.10
Nodes (20): ContentSecurityPolicy, Override, Override, Properties, Type, FrameOption, Override, ResponseHeadersPolicyConfig (+12 more)

### Community 70 - "story-basculer-les-equipements-zigbee-sur-zigbee2mqtt-plan.md"
Cohesion: 0.18
Nodes (10): Boundaries & Constraints, Code Map, Design Notes, I/O & Edge-Case Matrix, Implementation Notes, Intent, Review Triage Log, Tasks & Acceptance (+2 more)

### Community 71 - "soleil.go"
Cohesion: 0.14
Nodes (5): pilote, Base, memoire, Point, baseMemoire

### Community 72 - "Cle"
Cohesion: 0.11
Nodes (18): ADR-0005 : Jetons d'identité émis et vérifiés par le hub, Alternatives, Appairage (une fois par téléphone), Articulation avec Cognito et AWS (ADR-0004), Clé du hub, Conséquences, Contexte, Décision (+10 more)

### Community 73 - "Story 3 : consulter et piloter toute la maison à distance"
Cohesion: 0.12
Nodes (16): AD-19 — À distance, la même API qu'à la maison, AD-21 — Des délais assez longs pour les volets, AD-22 — AWS d'abord, le hub ensuite, sans rien casser, AD-23 — L'état d'AWS vu par le hub, AD-24 — Une seule mise à jour du hub, qu'une PR suffit à annuler, Ce qui manque aujourd'hui, Coût, Droits et étapes humaines (+8 more)

### Community 74 - "plan-1-5-corrections-revue.md"
Cohesion: 0.10
Nodes (17): jourDe(), chiffree(), codes(), decoder(), ecritures(), enBase(), entre(), expliquer() (+9 more)

### Community 75 - "scenarios"
Cohesion: 0.06
Nodes (32): consigne, equipementId, groupeId, marche, niveau, position, sansRefermer, sansRouvrir (+24 more)

### Community 76 - "context.Context"
Cohesion: 0.29
Nodes (8): commanderLaLumiere(), JETONS, LARGE, lumiere(), onglet(), Profil, verifierLeProfil(), verifierLInvite()

### Community 77 - "time.Time"
Cohesion: 0.11
Nodes (19): masquerMaillage(), etatInitial(), capteur(), deLaBox(), meilleursLiens(), nomPasserelle(), prochain(), suivieDe() (+11 more)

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
Cohesion: 0.05
Nodes (47): concurrency, group, defaults, if, name, runs-on, steps, run (+39 more)

### Community 82 - "La maison suit la journée, le mode et la présence"
Cohesion: 0.19
Nodes (19): attendre(), commande(), monter(), TestCertificatOuAutoriteInconnus(), TestCommandeDistanteConfirmeeEtJournalisee(), TestCommandeDistanteRefusee(), TestEchecDEquipement(), TestHubArreteNAttendRien() (+11 more)

### Community 83 - "Conception technique de l'epic E01 : socle du hub"
Cohesion: 0.25
Nodes (7): Consulter et piloter toute la maison à distance, Description, Invariants & Boundaries, Notes, References, Requirements, Verification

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

### Community 89 - "envoyer"
Cohesion: 0.20
Nodes (10): Boundaries, Capabilities, Description, Done when, Invariants, NestorIA remplace Domoticz sans regret, Notes, OKRs (+2 more)

### Community 90 - "Invariants and decisions"
Cohesion: 0.25
Nodes (7): Description, Invariants & Boundaries, Notes, References, Requirements, Se connecter avec son compte Google, Verification

### Community 91 - "Décisions"
Cohesion: 0.20
Nodes (10): AD-23 — Présence lue sur les associations Wi-Fi, AD-24 — Deux relevés complets pour Absents, un seul pour Présents, AD-25 — Adresses des téléphones hors du dépôt, AD-26 — Jeton Freebox chiffré, clé dans Portainer, AD-27 — États conservés dans un fichier, jamais bloquant, AD-28 — Une alerte par condition, AD-29 — HTTPS local, certificat vérifié, AD-30 — Le Player seul, pas la TV [ADOPTED] (+2 more)

### Community 92 - "Story 3 : présence, Freebox et alertes"
Cohesion: 0.08
Nodes (28): Boundaries & Constraints, Code Map, Design Notes, I/O & Edge-Case Matrix, Implementation Notes, Intent, Plan Change Log, Review Triage Log (+20 more)

### Community 93 - "Story 5 : être prévenu d'une alerte sur son téléphone"
Cohesion: 0.13
Nodes (15): AD-51 — Un onglet « Températures », seul endroit du cadran, AD-52 — Un réglage terminé, une seule commande, AD-53 — Montrer la demande, puis la confirmation, AD-54 — Les limites viennent du hub, AD-55 — Le prochain réglage automatique est annoncé, AD-56 — « Laisser ouvert » là où l'on voit l'ouverture, AD-57 — Des mesures datées, et des onglets qui tiennent, AD-91 — Sur téléphone, les alertes dans l'onglet État (+7 more)

### Community 94 - "nouveauBanc"
Cohesion: 0.12
Nodes (15): Description, Invariants & Boundaries, Notes, Approche, Journal des changements de plan, Notes d'implémentation, Plan de build, story 3.3, Relecture (+7 more)

### Community 95 - "Adaptateur"
Cohesion: 0.09
Nodes (21): adresseDe(), heureDeconz(), rattachee(), satisfait(), TestRattachement(), copie(), numero(), TestRestaurer() (+13 more)

### Community 96 - "CreerFournisseur"
Cohesion: 0.20
Nodes (10): AllowedValues, Default, Description, Type, Default, Description, Type, Parameters (+2 more)

### Community 97 - "aws"
Cohesion: 0.09
Nodes (24): environment, if, name, needs, permissions, runs-on, concurrency, cancel-in-progress (+16 more)

### Community 98 - "hub.yml"
Cohesion: 0.20
Nodes (10): default, description, type, forcer, on, pull_request, push, workflow_dispatch (+2 more)

### Community 99 - "AGENTS.md"
Cohesion: 0.22
Nodes (8): Conventions that differ from defaults, Diagrammes et analyse de code, Known pitfalls, NestorIA, Policy, Running and verifying, Vérification de conception dans les stories, Where things are

### Community 100 - "monter"
Cohesion: 0.16
Nodes (19): distante(), pilote, monter(), TestCommandesDistantes(), TestCompteSansProfilADistance(), TestLeJetonResteExigeEnLocal(), TestReglageTechniqueADistance(), TestRouteFermeeADistance() (+11 more)

### Community 101 - "scenarios"
Cohesion: 0.07
Nodes (26): equipementId, groupeId, inverser, marche, niveau, position, variantes, appui (+18 more)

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
Nodes (9): banc, monter(), TestCodeDuPi(), TestCodeInvalide(), TestHorloge(), TestRegistre(), TestRenouvellement(), TestTicketDAssociation() (+1 more)

### Community 107 - "Fiabiliser la confirmation des commandes deCONZ"
Cohesion: 0.25
Nodes (7): Description, Fiabiliser la confirmation des commandes deCONZ, Invariants & Boundaries, Notes, References, Requirements, Verification

### Community 108 - "nouveauBanc"
Cohesion: 0.12
Nodes (25): borner(), Cadran, cadran(), COURSE, DEBUT, degres(), etatChauffage(), hhmm() (+17 more)

### Community 109 - "Piloter en local un équipement simulé"
Cohesion: 0.25
Nodes (7): Description, Invariants & Boundaries, Notes, Piloter en local un équipement simulé, References, Requirements, Verification

### Community 110 - "nouveauBancPont"
Cohesion: 0.36
Nodes (5): premiereErreur(), succesDeconz(), TestCleMasquee(), client, erreurDeconz

### Community 111 - "Superviser les équipements, la carte Zigbee et le Raspberry Pi"
Cohesion: 0.17
Nodes (11): Boundaries & Constraints, Code Map, Design Notes, I/O & Edge-Case Matrix, Implementation Notes, Intent, Plan Change Log, Review Triage Log (+3 more)

### Community 112 - "deconz/deconz_test.go"
Cohesion: 0.12
Nodes (15): Machine, demarrerHistorique(), Nouveau(), pourcent(), ecrire(), ouvertes(), releveur(), TestMesures() (+7 more)

### Community 113 - "Mesure"
Cohesion: 0.10
Nodes (21): Properties, Type, Expression, Id, Label, MetricStat, ReturnData, Metric (+13 more)

### Community 114 - "Properties"
Cohesion: 0.29
Nodes (6): AD-1 — Une passerelle, un adaptateur, Story seam contracts, Pilote, TestProtocoleSansAdaptateur(), Inconnu, fausse

### Community 115 - "groupes"
Cohesion: 0.25
Nodes (7): groupes, alias, famille, id, membres, nom, pieceId

### Community 116 - "context.Context"
Cohesion: 0.09
Nodes (15): ignoree(), code(), Source, source, ressource, Acces, Client, Releve (+7 more)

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

### Community 122 - "api/api_test.go"
Cohesion: 0.11
Nodes (19): AD-42 — Un rappel est un fait du registre des alertes, AD-47 — Un passage se juge à la présence du moment, AD-48 — La porte attend un retour, AD-49 — La notification dit le fait, pas l'absence, AD-50 — Domoticz cède les ouvertures, API de la story 5, Ce que recevront les téléphones, Choix de VinZ & Caro pour la story 5 (+11 more)

### Community 123 - "groupes"
Cohesion: 0.25
Nodes (7): groupes, alias, famille, id, membres, nom, pieceId

### Community 124 - "ecrire"
Cohesion: 0.12
Nodes (17): API locale du hub, Appareils, Chauffage, Commander, Configuration (écran technique), Entrée du journal, Erreurs, Groupes (+9 more)

### Community 125 - "preparer-web.mjs"
Cohesion: 0.12
Nodes (15): Description, Invariants & Boundaries, Notes, Approche, Journal des changements de plan, Notes d'implémentation, Plan de build, story 3.5, Relecture (+7 more)

### Community 126 - "story-fiabiliser-la-confirmation-des-commandes-deconz-plan.md"
Cohesion: 0.20
Nodes (16): conforme(), canal, ordre(), relayer(), requete(), TestCommandeRelayee(), TestCommandeSansCorps(), TestCorpsEnBase64() (+8 more)

### Community 127 - "Artefacts"
Cohesion: 0.50
Nodes (4): DeletionPolicy, Type, UpdateReplacePolicy, Artefacts

### Community 128 - "Statement"
Cohesion: 0.36
Nodes (8): Statement, Statement, Action, Condition, Effect, Principal, Resource, Sid

### Community 129 - "log/slog.Logger"
Cohesion: 0.33
Nodes (6): Application Android, AWS (accès distant), Déploiement : règles et tests, Historique des mesures, Règles à respecter, Tests de bout en bout

### Community 130 - "story-lire-les-logs-du-hub-a-l-oeil-plan.md"
Cohesion: 0.20
Nodes (9): Boundaries & Constraints, Code Map, I/O & Edge-Case Matrix, Implementation Notes, Intent, Plan Change Log, Review Triage Log, Tasks & Acceptance (+1 more)

### Community 131 - "tests"
Cohesion: 0.29
Nodes (7): tests, command, depends_on, image, networks, volumes, working_dir

### Community 132 - "placer"
Cohesion: 0.09
Nodes (61): Code Map, attendreMesureMQTT(), commander(), etatDe(), mesuresParPiece(), signer(), TestAllumerLumiere(), TestCapaciteAbsente() (+53 more)

### Community 133 - "pieces"
Cohesion: 0.18
Nodes (10): pieces, alias, id, nom, ordre, plan, hauteur, largeur (+2 more)

### Community 134 - "Resources"
Cohesion: 0.22
Nodes (10): Properties, Type, Properties, Type, Bucket, ManagedPolicyName, PolicyDocument, Resources (+2 more)

### Community 135 - "Charger"
Cohesion: 0.06
Nodes (60): Implementation Notes, enregistrerProtocoles(), main(), TestMain(), main(), Charger(), EnregistrerProtocole(), ligne() (+52 more)

### Community 136 - "NAS"
Cohesion: 0.30
Nodes (7): configurerSauvegarde(), empreinte(), fermer(), lireEmpreinte(), Nouveau(), Acces, NAS

### Community 137 - "Adaptateur"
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

### Community 141 - "Nouveau"
Cohesion: 0.18
Nodes (7): main(), main(), Nouveau(), reste(), SujetCommandes(), SujetReponse(), Canal

### Community 142 - "Story 2 : se connecter avec son compte Google"
Cohesion: 0.15
Nodes (13): AD-12 — Google passe par Cognito, AD-13 — Chaque compte Google est rattaché avant d'entrer, AD-14 — Un portier refuse tout compte inconnu, AD-15 — Google seul, sans mot de passe NestorIA, AD-16 — Le secret Google reste dans GitHub et Cognito, AD-17 — La CI ne touche qu'à l'annuaire de NestorIA, AD-18 — Contrat de connexion pour l'application (E06), Ce qui change, ce qui ne change pas (+5 more)

### Community 143 - "Liaison"
Cohesion: 0.29
Nodes (7): ANALYSER, qualite, env, if, name, needs, runs-on

### Community 144 - "Properties"
Cohesion: 0.14
Nodes (14): AD-18 — Une prise qui alimente une lumière est une `lumiere_switch` [ADOPTED], AD-19 — État calculé à la lecture, sur les équipements disponibles, AD-20 — Une commande par équipement final, toutes en même temps, AD-21 — Lumière coupée au mur : signalée, pas en échec [ADOPTED], AD-22 — `commandeId` rattache les membres au groupe, API, Commande d'un groupe, Constats dans l'existant (+6 more)

### Community 145 - "adr/README.md"
Cohesion: 0.09
Nodes (18): Description, Invariants & Boundaries, Notes, Piloter les volets et le chauffage selon la phase, le mode et la présence, References, Requirements, Verification, deploy/pi/ (+10 more)

### Community 146 - "story-connaitre-la-phase-de-la-journee-et-le-mode-du-domicile-plan.md"
Cohesion: 0.20
Nodes (9): Boundaries & Constraints, I/O & Edge-Case Matrix, Implementation Notes, Intent, Plan Change Log, Review Triage Log, Tasks & Acceptance, Verification (+1 more)

### Community 147 - "Instantane"
Cohesion: 0.18
Nodes (11): AD-44 — Une ligne de texte façon Logback, plus de JSON, AD-45 — Onze rubriques, fixées dans le code, AD-46 — Alertes dans les logs, AD-47 — Commandes : une ligne par demande, AD-48 — Des noms, et du texte étranger échappé, Constats dans l'existant, Décisions, Exemple (+3 more)

### Community 148 - "demarrerTydom"
Cohesion: 0.08
Nodes (30): Review Triage Log, TestAide(), commanderDeconzEnFond(), TestGroupeClientParti(), TestGroupeJournalIndisponible(), appelerBrut(), ecouterSet(), verifierContrat() (+22 more)

### Community 149 - "tydom"
Cohesion: 0.12
Nodes (16): subnet, configs, mosquitto, depends_on, image, networks, ports, config (+8 more)

### Community 150 - "mesures"
Cohesion: 0.40
Nodes (4): mesures, cle, nom, nomFreebox

### Community 151 - "Décisions"
Cohesion: 0.14
Nodes (14): demarrerScenarios(), presenceDe(), videDe(), majeure(), phrasePresence(), nouveau(), TestAlertes(), TestInvitePresent() (+6 more)

### Community 152 - "Invariants and decisions"
Cohesion: 0.13
Nodes (15): AD-10 — La couleur appartient au profil, dans la configuration du hub (demandé par VinZ & Caro le 23/12/2026), AD-11 — Le plan de l'appartement vient de la configuration du hub (validé par VinZ & Caro le 23/12/2026), AD-12 — Le hub donne la gravité de chaque alerte (filtre et classement validés par VinZ & Caro le 23/12/2026), AD-13 — Le hub donne sa version par l'API (validé par VinZ & Caro le 23/12/2026), AD-14 — L'icône suit le profil (validé par VinZ & Caro le 23/12/2026), AD-1 — Expo et React Native, pour Android et le web, AD-2 — Le contrat du hub est la seule source des types, AD-3 — Interroger le hub, pas de flux permanent (+7 more)

### Community 154 - "sync.Mutex"
Cohesion: 0.07
Nodes (53): Codebase grounding, ecouterHTTPS(), ouvrirAppareils(), configurerDistant(), configurerHistorique(), connecterZ2M(), delaiArret(), demarrerPasserelles() (+45 more)

### Community 156 - "index.tsx"
Cohesion: 0.33
Nodes (6): ADR-0011 : Scénarios déclarés dans la configuration, repris à Domoticz story par story, Alternatives, Conséquences, Contexte, Décision, Références

### Community 165 - "nouveauBanc"
Cohesion: 0.33
Nodes (12): nouveauBanc(), TestDeclenchementManque(), TestDevicesLampesLuaDepartEtRetour(), TestDevicesLampesLuaExtinctionDuMatin(), TestDevicesLampesLuaUneHeureEtTroisHeures(), TestEquipementEnEchec(), TestHeureInconnue(), TestReactivationSansHeureSure() (+4 more)

### Community 166 - "nas"
Cohesion: 0.29
Nodes (7): cap_drop, command, image, networks, read_only, security_opt, nas

### Community 167 - "story-se-connecter-avec-son-compte-google-plan.md"
Cohesion: 0.17
Nodes (11): Boundaries & Constraints, Code Map, Design Notes, I/O & Edge-Case Matrix, Implementation Notes, Intent, Plan Change Log, Review Triage Log (+3 more)

### Community 168 - "Statement"
Cohesion: 0.15
Nodes (13): AD-21 — Un onglet « État », AD-22 — L'application n'invente aucun état, AD-23 — Une panne de passerelle, une seule cause, AD-24 — Un schéma technique aux places fixes, AD-25 — Une carte Zigbee, avec le meilleur lien de chacun, AD-26 — Les écrans techniques à distance, sur interrupteur, AD-27 — Lire seulement ce qui est à l'écran, AD-28 — Deux livraisons (+5 more)

### Community 169 - "Story 2 : éclairage et moteur de scénarios"
Cohesion: 0.17
Nodes (12): API, Ce que la story 4 y ajoute, Constats dans l'existant, Déroulement, Journal, Mise en service, Modèle de données, Options pour le moteur (+4 more)

### Community 170 - "attendreDispo"
Cohesion: 0.27
Nodes (7): fauxAWS(), preparerFauxAWS(), Demarrer(), ChargerAutorite(), modele(), NouvelleAutorite(), Autorite

### Community 171 - "Canal"
Cohesion: 0.18
Nodes (11): API, Ce que fera la maison, Constats dans l'existant, Décisions de VinZ & Caro, Déroulement, Hors de la story 3, Mise en service et recette sur le Pi de la story 3, Modèle de données (+3 more)

### Community 172 - "story-voir-et-piloter-la-maison-sur-le-wifi-plan.md"
Cohesion: 0.16
Nodes (20): Boundaries & Constraints, Code Map, Design Notes, Implementation Notes, Intent, Recette sur le Pi (2026-12-23), Review Triage Log, Tasks & Acceptance (+12 more)

### Community 173 - "Story 3 : l'application hors de la maison et sur le web"
Cohesion: 0.15
Nodes (13): AD-15 — Local d'abord, choisi sans rien demander, AD-16 — Un rythme plus lent à distance, AD-17 — Connexion Google dans le navigateur, une fois par mois, AD-18 — La version web est un site statique sur AWS, AD-19 — La tablette : à distance d'abord, en local au retour, AD-20 — Ce que l'écran dit de l'accès, Ce qu'exige la connexion depuis l'extérieur, Données gardées sur l'appareil (+5 more)

### Community 174 - "Inventaire de parité Domoticz"
Cohesion: 0.13
Nodes (22): auteurDe(), CANAUX, Contexte, filtreDe(), FiltreJournal, INVITES, jourDe(), LigneJournal (+14 more)

### Community 175 - "Conception technique de l'epic E06 : application v1"
Cohesion: 0.11
Nodes (18): Assumptions, Ce que l'application lit et envoie, Codebase grounding, Component and state flows, Conception technique de l'epic E06 : application v1, Context and inherited spine, Data schema and migrations, Déploiement (+10 more)

### Community 176 - "Se connecter avec son compte Google"
Cohesion: 0.24
Nodes (5): administrer(), GRAND, invites(), retirer(), TELEPHONE

### Community 177 - "manifest.json"
Cohesion: 0.17
Nodes (11): background_color, description, display, icons, id, lang, name, scope (+3 more)

### Community 178 - "tydom/tydom_test.go"
Cohesion: 0.13
Nodes (13): surveiller(), ecrire(), Reglages, morceaux(), Nouvelle(), servirBox(), servirSur(), Appel (+5 more)

### Community 179 - ".commanderGroupe"
Cohesion: 0.10
Nodes (19): demandeCommande, vueEquipement, vueResultat, Codebase grounding, Code Map, Code Map, Boundaries & Constraints, Code Map (+11 more)

### Community 180 - "Deploiement"
Cohesion: 0.33
Nodes (6): config, ignore_checks, Metadata, Type, cfn-lint, Deploiement

### Community 182 - "Properties"
Cohesion: 0.11
Nodes (18): Properties, Type, AllowHeaders, AllowMethods, AllowOrigins, MaxAge, ThrottlingBurstLimit, ThrottlingRateLimit (+10 more)

### Community 183 - "Ouvrir"
Cohesion: 0.40
Nodes (5): ADR-0003 : Signal bidirectionnel via signal-cli sur AWS, Alternatives, Conséquences, Contexte, Décision

### Community 184 - "PublicAccessBlockConfiguration"
Cohesion: 0.40
Nodes (5): PublicAccessBlockConfiguration, BlockPublicAcls, BlockPublicPolicy, IgnorePublicAcls, RestrictPublicBuckets

### Community 185 - "tsconfig.json"
Cohesion: 0.25
Nodes (7): compilerOptions, allowImportingTsExtensions, noEmit, strict, extends, include, expo/tsconfig.base

### Community 186 - "with"
Cohesion: 0.22
Nodes (8): numeroDeSerie(), monter(), nomAccepte(), TestAutoriteIllisibleJamaisRemplacee(), TestAutoriteLimitee(), TestCertificatEtRenouvellement(), verifier(), Autorite

### Community 187 - "sync.Mutex"
Cohesion: 0.22
Nodes (8): Boundaries & Constraints, Code Map, Intent, Relevé mémoire (AD-40), Tasks & Acceptance, Verification, Vérification de conception, Étapes humaines

### Community 188 - "demarrer"
Cohesion: 0.18
Nodes (15): chargerOuCreerCle(), Nouvelle(), demarrerHTTPS(), joindreHTTPS(), demarrer(), envOu(), portLibre(), Charger() (+7 more)

### Community 189 - "integration/scenarios_test.go"
Cohesion: 0.21
Nodes (12): API et journal, Mise en service de la story 4, Story 6 : actions réelles sur les cartes des scénarios, choisirEtat(), scenario(), TestChoisirEtatDUnScenario(), TestChoisirEtatRefuse(), TestScenariosPublies() (+4 more)

### Community 190 - "profils"
Cohesion: 0.29
Nodes (6): profils, alias, couleur, id, role, sujet

### Community 191 - "profils"
Cohesion: 0.29
Nodes (6): profils, alias, couleur, id, role, sujet

### Community 192 - "gestionnaire"
Cohesion: 0.20
Nodes (4): completer(), echapper(), interdit(), gestionnaire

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

### Community 199 - "playwright/package.json"
Cohesion: 0.20
Nodes (10): @usebruno/cli, description, devDependencies, @playwright/test@1.66.1, @usebruno/cli@4.4.0, name, private, scripts (+2 more)

### Community 200 - "freebox"
Cohesion: 0.20
Nodes (9): Boundaries & Constraints, Code Map, I/O & Edge-Case Matrix, Implementation Notes, Intent, Plan Change Log, Review Triage Log, Verification (+1 more)

### Community 201 - "Story 4 : volets et chauffage"
Cohesion: 0.22
Nodes (9): Ce que fera la maison, Choix de VinZ & Caro, Constats dans Domoticz, Déroulement, Hors de la story 4, Modèle de données, Recette sur le Pi de la story 4, Story 4 : volets et chauffage (+1 more)

### Community 202 - "Invariants and decisions"
Cohesion: 0.22
Nodes (9): AD-1 — La phase se calcule, AD-2 — Un cycle avance, il ne recule pas, AD-3 — Jours fériés calculés, sans internet, AD-4 — Coucher du soleil calculé dans le hub, AD-5 — Pas de phase sans horloge sûre, AD-6 — Le mode et l'Été sont deux valeurs indépendantes, changées par un administrateur, AD-7 — Un paquet `phases`, sans lien vers le pilotage, AD-8 — Statuts : une forme commune, compatible avec la story 1.4 (+1 more)

### Community 203 - "Connaître la phase de la journée et le mode du domicile"
Cohesion: 0.12
Nodes (17): NESTOR_IA_BROKER, NESTOR_IA_CHIFFREMENT_CLE, NESTOR_IA_CONFIG, NESTOR_IA_DECONZ_URL, NESTOR_IA_DISTANT_AUTORITE, NESTOR_IA_DISTANT_CERTIFICAT, NESTOR_IA_DISTANT_TECHNIQUE, NESTOR_IA_DISTANT_URL (+9 more)

### Community 204 - "Ergonomie de l'epic E06 : application v1"
Cohesion: 0.15
Nodes (13): Accueil retenu, Ambiance retenue, Component and visual deltas, Context and inherited system, Ergonomie de l'epic E06 : application v1, Flows and journeys, Microcopy and accessibility, Mockups and visual references (+5 more)

### Community 205 - "La famille voit et pilote la maison depuis l'application NestorIA"
Cohesion: 0.06
Nodes (27): Consulter l'historique des mesures en graphes, Description, Invariants & Boundaries, Notes, References, Requirements, Verification, Description (+19 more)

### Community 206 - "Décisions de la story 4"
Cohesion: 0.25
Nodes (8): AD-19 — La même grammaire, étendue, AD-20 — Une borne écarte un volet, elle ne change pas sa valeur, AD-21 — Le rejeu n'envoie que ce qui change, AD-22 — Une phase manquée n'est pas rattrapée, AD-23 — Le hub ne relance pas un chauffage arrêté, AD-24 — « Succès » veut dire accepté par la box, AD-25 — Domoticz ne décide plus rien pour la maison, Décisions de la story 4

### Community 207 - "lireDeclencheur"
Cohesion: 0.13
Nodes (12): Tasks & Acceptance, Boundaries & Constraints, Code Map, I/O & Edge-Case Matrix, Implementation Notes, Intent, Plan Change Log, Review Triage Log (+4 more)

### Community 208 - "nouvelle"
Cohesion: 0.18
Nodes (10): Boundaries & Constraints, Code Map, Design Notes, I/O & Edge-Case Matrix, Implementation Notes, Intent, Plan Change Log, Tasks & Acceptance (+2 more)

### Community 209 - "NestorIA — Expérience"
Cohesion: 0.12
Nodes (16): Accessibility Floor, Ce que voit chaque profil (story 9), Component Patterns, Foundation, Historique en graphes (story 7), Information Architecture, Interaction Primitives, Key Flows (+8 more)

### Community 210 - "monter"
Cohesion: 0.08
Nodes (26): API du hub, Assumptions, Ce qui change pour vous le jour J, Component and state flows, Conception technique de l'epic E04 : bascule Zigbee2MQTT, Configuration, Constats sur Zigbee2MQTT et la ConBee III, Context and inherited spine (+18 more)

### Community 211 - "emetteur"
Cohesion: 0.21
Nodes (8): Appareil, Options, Registre, indice(), lire(), Ouvrir(), connu(), EcrireAtomique()

### Community 212 - "Piloter les volets et le chauffage selon la phase, le mode et la présence"
Cohesion: 0.18
Nodes (16): Code Map, Design Notes, TestConfigurationInvalide(), operationsNonCouvertes(), TestMain(), DepuisZ2M(), commande(), eq() (+8 more)

### Community 213 - "nouveau"
Cohesion: 0.12
Nodes (16): AD-81 — Ouvert depuis la pièce, sans nouvel onglet, AD-82 — Les mesures affichées, AD-83 — Quatre périodes, à l'heure de la maison, AD-84 — Un trou se voit, une valeur stable aussi, AD-85 — Dessiner avec ce que l'application a déjà, AD-86 — Lire à la demande, garder ce qui ne change plus, AD-87 — Comparer sans arc-en-ciel, AD-88 — Allumé, ouvert : des bandes, puis des heures (+8 more)

### Community 214 - "Piece"
Cohesion: 0.17
Nodes (11): Boundaries & Constraints, Code Map, Design Notes, I/O & Edge-Case Matrix, Implementation Notes, Intent, Plan Change Log, Review Triage Log (+3 more)

### Community 215 - "volet"
Cohesion: 0.25
Nodes (8): AD-11 — Arrêt dans l'ordre, commandes comprises, AD-12 — Connexion MQTT : même règle que deCONZ (AD-4), AD-13 — Accusé postérieur à l'envoi, AD-14 — Journal contrôlé avant la commande [ADOPTED], AD-15 — Journal borné et réparé à l'ouverture, AD-16 — Tolérance d'horloge sur l'émission seulement, AD-17 — Clé des jetons écrite puis mise en place, Décisions

### Community 216 - "Régler le chauffage et faire taire une ouverture oubliée"
Cohesion: 0.20
Nodes (10): AD-10 — Adaptateur deCONZ isolé, retirable d'un bloc [ADOPTED], AD-2 — Adresse deCONZ sans cluster, AD-3 — Accusé par le flux d'événements, AD-4 — Flux coupé, équipements injoignables, AD-5 — deCONZ en lecture et état seulement, AD-6 — Clé deCONZ jamais visible, AD-7 — Une image de production, une image de test [ADOPTED], AD-8 — Pile du Pi réduite au hub [ADOPTED] (+2 more)

### Community 217 - "Piloter des groupes natifs"
Cohesion: 0.40
Nodes (5): ADR-0007 : connexion native à la box Tydom, chiffrement ancien isolé dans un relais, Alternatives, Conséquences, Contexte, Décision

### Community 219 - "nestor-ia-tydom-tls/main_test.go"
Cohesion: 0.25
Nodes (7): Description, Invariants & Boundaries, Lire le journal à côté des alertes, Notes, References, Requirements, Verification

### Community 220 - "Le hub pilote les équipements Zigbee par Zigbee2MQTT"
Cohesion: 0.07
Nodes (24): Boundaries, Description, Done when, Invariants, Le hub pilote les équipements Zigbee par Zigbee2MQTT, Notes, OKRs, Outcome (+16 more)

### Community 222 - "Consulter et piloter toute la maison à distance"
Cohesion: 0.33
Nodes (6): ADR-0014 : Application Android et web avec Expo et React Native, Alternatives, Conséquences, Contexte, Décision, Références

### Community 223 - "story-consulter-et-piloter-toute-la-maison-a-distance-plan.md"
Cohesion: 0.15
Nodes (12): 2026-12-24 — Review pass, 2026-12-24 — Review pass (étape B), Boundaries & Constraints, Code Map, Implementation Notes, Intent, Plan Change Log, Recette à distance (2026-12-24) (+4 more)

### Community 224 - "integration/groupes_test.go"
Cohesion: 0.40
Nodes (12): TestGroupeADistance(), attendreGroupeDisponible(), commanderGroupe(), couper(), resultats(), TestCommandeDeGroupe(), TestEtatDeGroupe(), TestLumiereCoupeeAuMur() (+4 more)

### Community 225 - "Inconnu"
Cohesion: 0.20
Nodes (10): overrides, css-what, csv-parse, domutils, @faker-js/faker, glob, minimatch, parse5 (+2 more)

### Community 226 - "Invariants and decisions"
Cohesion: 0.17
Nodes (12): AD-10 — Dépense bornée, AD-11 — Liaison suivie comme une mesure, AD-1 — Message direct, jamais mis en attente, AD-2 — La fonction attend la réponse elle-même, AD-3 — Une commande vit 4 secondes, AD-4 — Un seul chemin de commande dans le hub, AD-5 — Le hub décide de ce qui est permis à distance, AD-6 — Comptes Cognito, Google ensuite, même identité (+4 more)

### Community 227 - "api/api_test.go"
Cohesion: 0.18
Nodes (11): Boundaries, Description, Done when, Invariants, La maison suit la journée, le mode et la présence, Notes, OKRs, Outcome (+3 more)

### Community 228 - "story-suivre-les-scenarios-et-les-activer-ou-desactiver-plan.md"
Cohesion: 0.25
Nodes (7): Description, Invariants & Boundaries, Notes, Piloter la maison de l'extérieur, sur téléphone et sur le web, References, Requirements, Verification

### Community 229 - "Statut"
Cohesion: 0.09
Nodes (16): TestPhasesDuDepot(), instant(), calendrierMaison(), ComptageEquipements, Declencheur, Heure, Horaire, Lever (+8 more)

### Community 230 - "story-suivre-les-scenarios-et-les-activer-ou-desactiver-plan.md"
Cohesion: 0.20
Nodes (9): Boundaries & Constraints, I/O & Edge-Case Matrix, Implementation Notes, Intent, Plan Change Log, Review Triage Log, Tasks & Acceptance, Verification (+1 more)

### Community 231 - "github.com/eclipse/paho.mqtt.golang.Client"
Cohesion: 0.25
Nodes (7): Description, Invariants & Boundaries, Notes, References, Requirements, Verification, Voir ce qui ne va pas dans la maison

### Community 232 - "Éclairer la maison selon la phase et la présence"
Cohesion: 0.18
Nodes (10): Boundaries & Constraints, Code Map, Design Notes, I/O & Edge-Case Matrix, Implementation Notes, Intent, Plan Change Log, Review Triage Log (+2 more)

### Community 233 - "gestionnaire"
Cohesion: 0.07
Nodes (26): muetSur, depuisDeconz(), joignable(), TestConversions(), versDeconz(), versLuminosite(), versNiveau(), equipement() (+18 more)

### Community 234 - "Google"
Cohesion: 0.29
Nodes (7): AD-40 — Les ouvertures surveillées sont déclarées avec leurs délais, AD-41 — L'état est relu chaque seconde, sans minuteur par ouverture, AD-43 — Un capteur muet ne prouve rien, AD-44 — Au redémarrage, on reprend sans rafale, AD-45 — « Laisser ouvert » vaut jusqu'à la fermeture, AD-46 — Domoticz prévient jusqu'à la livraison des notifications, Décisions de la story 3

### Community 235 - "OriginAccessControlConfig"
Cohesion: 0.25
Nodes (8): Properties, Type, Name, OriginAccessControlOriginType, SigningBehavior, SigningProtocol, OriginAccessControlConfig, LecteurWeb

### Community 236 - "Type"
Cohesion: 0.17
Nodes (10): Boundaries & Constraints, Code Map, I/O & Edge-Case Matrix, Implementation Notes, Intent, Plan Change Log, Tasks & Acceptance, Verification (+2 more)

### Community 237 - "Régler le chauffage et faire taire une ouverture oubliée"
Cohesion: 0.25
Nodes (8): Properties, Type, DisplayName, Subscription, TopicName, MaisonMuette, Endpoint, Protocol

### Community 238 - "Voir et piloter la maison depuis son téléphone, sur le Wi-Fi"
Cohesion: 0.12
Nodes (17): AD-50 — Un code pour entrer, toujours échangé à la maison, AD-51 — Un jeton que le hub connaît, et rien d'autre, AD-52 — Un renouvellement qui supporte une réponse perdue, AD-53 — HTTPS avec une autorité propre à la maison, AD-54 — Le HTTP s'éteint en dernier, AD-55 — Google s'associe depuis le téléphone, sans commande dans AWS, AD-56 — La tablette est un appareil à part entière, AD-57 — Ce que le journal garde (+9 more)

### Community 239 - "story-commander-une-lumiere-a-distance-plan.md"
Cohesion: 0.12
Nodes (17): AD-60 — Révoquer un téléphone coupe ses trois accès d'un coup, AD-61 — Le hub reconnaît chaque session distante et peut la refuser, AD-62 — Le téléphone se déclare, et une session inconnue se voit, AD-63 — Suspendre une personne, dans NestorIA, AD-64 — Ce que devient une révocation après une panne, AD-65 — Un ancien jeton rejoué révoque le téléphone et prévient, AD-66 — Maison hors ligne : le dire, ne rien garder dans AWS, AD-67 — Le hub d'abord, AWS ensuite (+9 more)

### Community 240 - "story-piloter-la-maison-de-l-exterieur-sur-telephone-et-sur-le-web-plan.md"
Cohesion: 0.17
Nodes (11): 2026-12-24 — Review pass, Boundaries & Constraints, Code Map, Implementation Notes, Intent, Plan Change Log, Recette à distance (2026-12-24), Review Triage Log (+3 more)

### Community 241 - "bancBouton"
Cohesion: 0.18
Nodes (12): bancPassages(), TestPassageBrefOuCoupure(), TestPassageNotifie(), TestPassageRefermeApresRetour(), TestTextePassage(), texte(), bancBouton(), TestAppuiDouble() (+4 more)

### Community 242 - "Invariants and decisions"
Cohesion: 0.15
Nodes (13): AD-10 — La sauvegarde contient le réseau Zigbee, AD-11 — deCONZ arrêté, pas supprimé, AD-12 — Domoticz reste allumé pour le Linky et l'ancien historique, AD-1 — Réseau Zigbee neuf, AD-2 — L'adresse est l'IEEE, jamais un nom, AD-3 — Une bascule = une PR, AD-4 — Le hub démarre sans broker, AD-5 — Un message retenu n'est pas une preuve de vie (+5 more)

### Community 243 - "story-piloter-le-chauffage-par-tydom-plan.md"
Cohesion: 0.33
Nodes (6): ADR-0009 : Commandes distantes par message direct IoT Core, Alternatives, Conséquences, Contexte, Décision, Références

### Community 244 - "messages/messages.go"
Cohesion: 0.22
Nodes (9): API, Constats dans l'existant, Déploiement, Lecture de la Freebox, Passage en Absents, Recette sur le Pi, Sans décision à prendre, Story 3 : présence, Freebox et alertes (+1 more)

### Community 245 - "Statut"
Cohesion: 0.32
Nodes (3): jeton(), regler(), relier()

### Community 246 - "ADR-0015 : L'API locale du hub, relayée à distance"
Cohesion: 0.33
Nodes (6): ADR-0015 : L'API locale du hub, relayée à distance, Alternatives, Conséquences, Contexte, Décision, Références

### Community 247 - "steps"
Cohesion: 0.20
Nodes (9): Boundaries & Constraints, I/O & Edge-Case Matrix, Implementation Notes, Intent, Plan Change Log, Review Triage Log, Tasks & Acceptance, Verification (+1 more)

### Community 248 - "workflow_run"
Cohesion: 0.18
Nodes (4): client, Groupe, Annuaire, annuaire

### Community 249 - "Faux"
Cohesion: 0.25
Nodes (7): Connaître la présence et la connexion par la Freebox, Description, Invariants & Boundaries, Notes, References, Requirements, Verification

### Community 250 - "application-web.spec.ts"
Cohesion: 0.20
Nodes (9): Boundaries & Constraints, I/O & Edge-Case Matrix, Implementation Notes, Intent, Plan Change Log, Review Triage Log, Tasks & Acceptance, Verification (+1 more)

### Community 251 - "NestorIA — Design"
Cohesion: 0.38
Nodes (3): connecter(), google(), plan()

### Community 252 - "ADR-0001 : Go pour le hub et les services cloud"
Cohesion: 0.18
Nodes (10): Boundaries & Constraints, Design Notes, I/O & Edge-Case Matrix, Implementation Notes, Intent, Plan Change Log, Review Triage Log, Tasks & Acceptance (+2 more)

### Community 253 - "connecter"
Cohesion: 0.11
Nodes (19): AD-70 — Le hub écrit et lit l'historique lui-même, AD-71 — Un cluster gratuit, un document par jour, AD-72 — Ce qui est gardé, AD-73 — Un trou se voit, une valeur stable aussi, AD-74 — Le hub garde chaque point jusqu'à la confirmation d'Atlas, AD-75 — Le hub résume, l'écran dessine, AD-76 — Cinq ans, puis effacement automatique, AD-77 — Facultatif, et fermé au reste du monde (+11 more)

### Community 254 - "Story 6 : fiabiliser le pilotage local"
Cohesion: 0.32
Nodes (3): commander(), jeton(), relier()

### Community 255 - "LireReglages"
Cohesion: 0.20
Nodes (9): Boundaries & Constraints, Code Map, Implementation Notes, Intent, Plan Change Log, Review Triage Log, Tasks & Acceptance, Verification (+1 more)

### Community 256 - "story-connaitre-la-presence-et-la-connexion-par-la-freebox-plan.md"
Cohesion: 0.19
Nodes (13): essai, hub, AD-20 — Le hub garde la liste de ce qui est ouvert à distance, Données, Livraison et étapes humaines, essayer(), nouveauHub(), requeteInvite() (+5 more)

### Community 257 - "Décisions"
Cohesion: 0.24
Nodes (9): TestPortierSelonLeHub(), identifiant(), masquer(), evenement(), TestIdentifiantEtMasque(), TestRefusNeJournaliseNiNomNiAdresse(), TestSeulUnAdministrateurCreeUnProfil(), Handler (+1 more)

### Community 258 - ".authentifier"
Cohesion: 0.31
Nodes (3): Vérification de conception, TypeDe(), h()

### Community 259 - "integration/scenarios_test.go"
Cohesion: 0.25
Nodes (8): AD-71 — Deux panneaux, pour l'administrateur, sur grand écran, AD-72 — Le journal suit l'interrupteur des écrans techniques, AD-73 — Ni adresse ni compte par AWS, AD-74 — Des phrases, pas des identifiants, Constats de la story 10, Livraison et tests de la story 10, Story 10 : le journal à côté des alertes, Vérification de conception de la story 10

### Community 261 - "Certificat"
Cohesion: 0.50
Nodes (4): Description, NoEcho, Type, CourrielAlertes

### Community 263 - "ADR-0019 : Notifications envoyées par le hub, par Firebase"
Cohesion: 0.33
Nodes (6): ADR-0022 : Pass invité signé par le hub, filtré par le cloud, décidé par le hub, Alternatives, Conséquences, Contexte, Décision, Références

### Community 264 - "piloter-les-volets.spec.ts"
Cohesion: 0.06
Nodes (39): Properties, Type, Properties, Type, Properties, Type, DependsOn, Type (+31 more)

### Community 265 - "ADR-0011 : Scénarios déclarés dans la configuration, repris à Domoticz story par story"
Cohesion: 0.46
Nodes (7): cle(), effacer(), effacerSecret(), garder(), garderSecret(), lire(), lireSecret()

### Community 266 - "Décision"
Cohesion: 0.18
Nodes (10): Boundaries & Constraints, Design Notes, I/O & Edge-Case Matrix, Implementation Notes, Intent, Plan Change Log, Review Triage Log, Tasks & Acceptance (+2 more)

### Community 267 - "ADR-0013 : Connexion Google par Cognito, comptes rattachés à l'avance"
Cohesion: 0.33
Nodes (6): ADR-0013 : Connexion Google par Cognito, comptes rattachés à l'avance, Alternatives, Conséquences, Contexte, Décision, Références

### Community 268 - "nouveauBanc"
Cohesion: 0.14
Nodes (21): configurerNotifications(), demarrerNotifications(), lireContenu(), Cle(), LireCompte(), Nouveau(), cible(), nouveauBanc() (+13 more)

### Community 269 - "main"
Cohesion: 0.33
Nodes (5): AWSTemplateFormatVersion, Conditions, GoogleActif, Description, Transform

### Community 270 - "probleme"
Cohesion: 0.15
Nodes (11): Serveur, ecrireJSON(), lireObjet(), methodeNonPrevue(), origine(), probleme(), distanceSeulement(), TestRoutesOuvertesADistance() (+3 more)

### Community 271 - "ADR-0005 : Jetons d'identité émis et vérifiés par le hub"
Cohesion: 0.18
Nodes (11): Assumptions, Codebase grounding, Component and state flows, Conception technique de l'epic E01 : socle du hub, Context and inherited spine, Data schema and migrations, Open questions, Spine impact and deferred (+3 more)

### Community 272 - "ADR-0019 : Notifications envoyées par le hub, par Firebase"
Cohesion: 0.40
Nodes (5): Default, Description, NoEcho, Type, GoogleSecret

### Community 273 - "arch-epic-application-v1.md"
Cohesion: 0.11
Nodes (16): Distante, Route, vueAuteur, vueEntree, vueProfil, vueProfilChoix, Code Map, Code Map (+8 more)

### Community 274 - "NestorIA — Design"
Cohesion: 0.09
Nodes (22): fauxNas(), extraire(), Certificat(), Nouveau(), archives(), ouvrir(), Restaurer(), Creer() (+14 more)

### Community 275 - "Hub NestorIA"
Cohesion: 0.50
Nodes (4): Default, Description, Type, GoogleClient

### Community 276 - "ADR-0006 : pilotage transitoire des équipements Zigbee par l'API REST de deCONZ"
Cohesion: 0.50
Nodes (4): AllowedPattern, Default, Type, HubId

### Community 277 - "Déploiement : règles et tests"
Cohesion: 0.50
Nodes (4): Default, Description, Type, Limite

### Community 278 - "Story seam contracts"
Cohesion: 0.50
Nodes (4): RetoursConnexion, Default, Description, Type

### Community 279 - "Story seam contracts"
Cohesion: 0.67
Nodes (3): Description, Value, AdresseWeb

### Community 280 - "story-connaitre-la-phase-de-la-journee-et-le-mode-du-domicile-plan.md"
Cohesion: 0.18
Nodes (10): Boundaries & Constraints, Design Notes, Implementation Notes, Intent, Plan Change Log, Review Triage Log, Tasks & Acceptance, Verification (+2 more)

### Community 281 - "EndpointIoT"
Cohesion: 0.67
Nodes (3): Description, Value, AdresseHub

### Community 282 - "story-voir-et-faire-selon-son-profil-plan.md"
Cohesion: 0.20
Nodes (9): Boundaries & Constraints, I/O & Edge-Case Matrix, Implementation Notes, Intent, Plan Change Log, Review Triage Log, Tasks & Acceptance, Verification (+1 more)

### Community 283 - "piloter-les-volets.spec.ts"
Cohesion: 0.12
Nodes (8): SujetReponses(), decoder(), estID(), horsEcheance(), probleme(), Liaison, ReponseRequete, Auteur

### Community 284 - "ADR-0002 : Zigbee2MQTT, bascule en une fois sur la ConBee III"
Cohesion: 0.40
Nodes (5): ADR-0001 : Go pour le hub et les services cloud, Alternatives, Conséquences, Contexte, Décision

### Community 285 - "Story seam contracts"
Cohesion: 0.70
Nodes (4): actifs(), entetes(), jeton(), relier()

### Community 286 - ".demander"
Cohesion: 0.15
Nodes (13): AD-61 — Le rôle appartient au profil, dans la configuration du hub, AD-62 — Le rôle le plus bas l'emporte, AD-63 — Un rôle minimal par route, vérifié en un seul endroit, AD-64 — L'application suit le rôle donné par le hub, AD-65 — L'invité : les droits maintenant, le lien plus tard, AD-66 — Un écran partagé a le rôle du compte connecté, Ce que chaque profil peut faire, Constats de la story 9 (+5 more)

### Community 287 - "NestorIA"
Cohesion: 0.20
Nodes (9): Boundaries & Constraints, Design Notes, I/O & Edge-Case Matrix, Implementation Notes, Intent, Plan Change Log, Review Triage Log, Tasks & Acceptance (+1 more)

### Community 288 - "Piloter les vrais équipements Zigbee par deCONZ"
Cohesion: 0.18
Nodes (11): Boundaries, Description, Done when, Invariants, La famille voit et pilote la maison depuis l'application NestorIA, Notes, OKRs, Outcome (+3 more)

### Community 289 - "ADR-0003 : Signal bidirectionnel via signal-cli sur AWS"
Cohesion: 0.40
Nodes (4): Code Map, Intent, Verification, Vérification de conception

### Community 290 - "ADR-0004 : Hub local + AWS comme plan de contrôle"
Cohesion: 0.22
Nodes (9): API, Constats dans l'existant, Contrôle Zigbee, Déploiement, Modèle de données, Recette sur le Pi, Règles d'alerte, Story 4 : supervision, cartes Zigbee, Raspberry Pi et NAS (+1 more)

### Community 292 - "jetonAbonnement"
Cohesion: 0.18
Nodes (8): Nouveau(), TestBoucles(), TestNonRegle(), motif(), TestLectureBornee(), champsPi(), Service, MesuresPi

### Community 295 - "Voir et faire selon son profil"
Cohesion: 0.25
Nodes (7): Description, Invariants & Boundaries, Notes, References, Requirements, Verification, Voir et faire selon son profil

### Community 296 - "Calendrier"
Cohesion: 0.10
Nodes (29): Code Map, lireHeure(), lirePhase(), lireSoiree(), chargerScenarios(), lireAction(), lireBornes(), lireConditions() (+21 more)

### Community 297 - "hub"
Cohesion: 0.25
Nodes (8): Groupes (5), Hors équipements, Inventaire de parité Domoticz, Paramètres actuels des scénarios, Règles et scénarios à reproduire (32 scripts dzVents), Trois catégories, Équipements (22), État et supervision

### Community 298 - "lirePlan"
Cohesion: 0.25
Nodes (7): Description, Invariants & Boundaries, Notes, References, Requirements, Suivre les scénarios et les activer ou désactiver, Verification

### Community 299 - "Hub NestorIA"
Cohesion: 0.33
Nodes (6): Arborescence, Hub NestorIA, Lancer en local, Pas encore fait, Règles de développement (toutes les stories), Tests

### Community 300 - "Plan de bascule"
Cohesion: 0.25
Nodes (7): Conserver l'historique des mesures dans le cloud, Description, Invariants & Boundaries, Notes, References, Requirements, Verification

### Community 301 - "JoursFeries"
Cohesion: 0.22
Nodes (8): Historique, normaliserSeries(), nouveauResume(), refus(), DemandeHistorique, Historique, RefusHistorique, SerieResume

### Community 302 - "Story seam contracts"
Cohesion: 0.25
Nodes (7): Boundaries & Constraints, Implementation Notes, Intent, Review Triage Log, Tasks & Acceptance, Verification, Vérification de conception

### Community 303 - "ADR-0021 : Le rôle d'une personne est porté par son profil, dans la configuration du hub"
Cohesion: 0.33
Nodes (6): ADR-0021 : Le rôle d'une personne est porté par son profil, dans la configuration du hub, Alternatives, Conséquences, Contexte, Décision, Références

### Community 304 - "Data schema and migrations"
Cohesion: 0.25
Nodes (7): Connaître la phase de la journée et le mode du domicile, Description, Invariants & Boundaries, Notes, References, Requirements, Verification

### Community 305 - "Protocole"
Cohesion: 0.25
Nodes (7): Description, Invariants & Boundaries, Notes, References, Requirements, Verification, Éclairer la maison selon la phase et la présence

### Community 306 - "ADR-0004 : Hub local + AWS comme plan de contrôle"
Cohesion: 0.40
Nodes (5): ADR-0004 : Hub local + AWS comme plan de contrôle, Alternatives, Conséquences, Contexte, Décision

### Community 307 - "verifierIdentite"
Cohesion: 0.29
Nodes (7): Appairer un téléphone au hub, en local et en HTTPS, Description, Invariants & Boundaries, Notes, References, Requirements, Verification

### Community 308 - "masquerFichiers"
Cohesion: 0.29
Nodes (7): Description, Invariants & Boundaries, Notes, References, Requirements, Révoquer un téléphone perdu, même à distance, Verification

### Community 309 - "time.Time"
Cohesion: 0.07
Nodes (25): Sauvegarde, vueAppareil, Compte, Etat, fichierHeure, ticket, siPosee(), nombre() (+17 more)

### Community 310 - "nestor-ia-tydom-tls/main_test.go"
Cohesion: 0.43
Nodes (6): lireArguments(), goCmd(), suffixe(), TestArguments(), TestDependances(), TestReglageDesProgrammes()

### Community 311 - "maison_test.go"
Cohesion: 0.25
Nodes (7): Description, Fiabiliser le pilotage local du hub, Invariants & Boundaries, Notes, References, Requirements, Verification

### Community 312 - "mongodb"
Cohesion: 0.29
Nodes (7): MONGO_INITDB_ROOT_PASSWORD, MONGO_INITDB_ROOT_USERNAME, environment, image, networks, tmpfs, mongodb

### Community 313 - "Piloter les vrais équipements Zigbee par deCONZ"
Cohesion: 0.25
Nodes (7): Description, Invariants & Boundaries, Notes, Piloter les vrais équipements Zigbee par deCONZ, References, Requirements, Verification

### Community 315 - "Voir et piloter la maison depuis son téléphone, sur le Wi-Fi"
Cohesion: 0.29
Nodes (7): Description, Invariants & Boundaries, Notes, References, Requirements, Verification, Voir et piloter la maison depuis son téléphone, sur le Wi-Fi

### Community 316 - "ADR-0023 : Appairage par un code du hub, comptes Google associés sur le hub"
Cohesion: 0.33
Nodes (6): ADR-0023 : Appairage par un code du hub, comptes Google associés sur le hub, Alternatives, Conséquences, Contexte, Décision, Références

### Community 317 - "ADR-0024 : Le hub refuse les sessions distantes révoquées"
Cohesion: 0.33
Nodes (6): ADR-0024 : Le hub refuse les sessions distantes révoquées, Alternatives, Conséquences, Contexte, Décision, Références

### Community 318 - "ADR-0025 : Historique des mesures dans MongoDB Atlas, écrit et lu par le hub"
Cohesion: 0.33
Nodes (6): ADR-0025 : Historique des mesures dans MongoDB Atlas, écrit et lu par le hub, Alternatives, Conséquences, Contexte, Décision, Références

### Community 319 - "Régler le chauffage et faire taire une ouverture oubliée"
Cohesion: 0.25
Nodes (7): Description, Invariants & Boundaries, Notes, References, Requirements, Régler le chauffage et faire taire une ouverture oubliée, Verification

### Community 320 - "Superviser les équipements, la carte Zigbee et le Raspberry Pi"
Cohesion: 0.25
Nodes (7): Description, Invariants & Boundaries, Notes, References, Requirements, Superviser les équipements, la carte Zigbee et le Raspberry Pi, Verification

### Community 321 - "demarrerSurveillance"
Cohesion: 0.13
Nodes (31): adaptateurZ2M(), demarrerSurveillance(), enregistrerEtats(), etatsConserves(), TestEtatsConserves(), TestPositionMemoriseeConservee(), Nouveau(), normaliser() (+23 more)

### Community 322 - "jetonAbonnement"
Cohesion: 0.20
Nodes (4): attendre(), attendreAbonnement(), clientAbonnement, jetonAbonnement

### Community 323 - "Story 6 : fiabiliser le pilotage local"
Cohesion: 0.29
Nodes (7): API, Commande et arrêt, Constats dans le code livré, Déploiement, Modèle de données, Sans décision à prendre, Story 6 : fiabiliser le pilotage local

### Community 324 - "freebox"
Cohesion: 0.29
Nodes (7): cap_drop, command, image, networks, read_only, security_opt, freebox

### Community 326 - "Piloter des groupes natifs"
Cohesion: 0.29
Nodes (6): Description, Invariants & Boundaries, Piloter des groupes natifs, References, Requirements, Verification

### Community 327 - "tydom"
Cohesion: 0.33
Nodes (6): tydom, cap_drop, command, image, read_only, security_opt

### Community 328 - "masquerFichiers"
Cohesion: 0.67
Nodes (3): masquerFichiers(), TestMasquerFichiers(), Fichier

### Community 329 - "TestAutoriserTydom"
Cohesion: 0.20
Nodes (7): repondre(), TestAutoriserTydom(), env(), fausseTydom(), configuration(), main(), relayer()

### Community 330 - ".lire"
Cohesion: 0.46
Nodes (6): egal(), heure(), TestPassages(), TestPeriodes(), TestResume(), TestTailleDeLaReponse()

### Community 332 - ".lireMaison"
Cohesion: 0.11
Nodes (5): Supervision, Surveillance, vueMesure, vuePiece, vuesAlertes()

## Knowledge Gaps
- **4 isolated node(s):** `github.com/vzwingma/NestorIA/composants/cloud`, `github.com/vzwingma/NestorIA/composants/hub`, `expo/tsconfig.base`, `NODE_EXTRA_CA_CERTS`
  These have ≤1 connection - possible missing edges or undocumented components. (Counts symbols only; 2418 node(s) total have ≤1 connection when file, concept and rationale nodes are included.)
- **23 thin communities (<3 nodes) omitted from report** — run `graphify query` to explore isolated nodes.

## Suggested Questions
_Questions this graph is uniquely positioned to answer:_

- **Why does `Code Map` connect `placer` to `Charger`, `Adaptateur`, `gestionnaire`, `NestorIA`?**
  _High betweenness centrality (0.097) - this node is a cross-community bridge._
- **What connects `github.com/vzwingma/NestorIA/composants/cloud`, `github.com/vzwingma/NestorIA/composants/hub`, `expo/tsconfig.base` to the rest of the system?**
  _4 weakly-connected nodes found - possible documentation gaps or missing edges._
- **Should `nestor-ia-hub/main.go` be split into smaller, more focused modules?**
  _Cohesion score 0.061121077644540965 - nodes in this community are weakly interconnected._
- **Why does `Niveau` connect `Charger` to `.Routes`, `placer`?**
  _High betweenness centrality (0.081) - this node is a cross-community bridge._
- **Should `.Routes` be split into smaller, more focused modules?**
  _Cohesion score 0.04985092426952892 - nodes in this community are weakly interconnected._
- **Why does `Code Map` connect `arch-epic-application-v1.md` to `.Routes`, `time.Duration`, `Charger`?**
  _High betweenness centrality (0.055) - this node is a cross-community bridge._
- **Should `scenarios.tsx` be split into smaller, more focused modules?**
  _Cohesion score 0.10549645390070922 - nodes in this community are weakly interconnected._