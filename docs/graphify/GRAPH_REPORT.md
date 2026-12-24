# Graph Report - nestoria  (2026-12-24)

## Corpus Check
- 353 files · ~297,614 words
- Verdict: corpus is large enough that graph structure adds value.
- Unclassified: 80 file(s) not represented in the graph (top: .bru 62, (none) 8, .toml 7)

## Summary
- 3999 nodes · 11599 edges · 247 communities (223 shown, 24 thin omitted)
- Extraction: 86% EXTRACTED · 14% INFERRED · 0% AMBIGUOUS · INFERRED: 1578 edges (avg confidence: 0.85)
- Token cost: 415,041 input · 0 output

## Graph Freshness
- Built from commit: `fb2aab68`
- Run `git rev-parse HEAD` and compare to check if the graph is stale.
- Run `graphify update .` after code changes (no API cost).

## Community Hubs (Navigation)
- nestor-ia-hub/main.go
- Serveur
- monter
- .Traiter
- deconz/deconz_test.go
- Charger
- fusionner
- envoyer
- Maillage
- testing.T
- Adaptateur
- with
- deploiement.md
- Conception technique de l'epic E05 : accès distant
- appeler
- overrides
- hub
- mesure_latence_domoticz.py
- updates
- Conception technique de l'epic E02 : Tydom natif
- Parameters
- Registre
- Conception technique de l'epic E03 : scénarios, mode et présence
- Journal
- demarrerSurveillance
- Adaptateur
- Adaptateur
- Equipement
- Le hub pilote les volets et le chauffage par la box Tydom
- Outputs
- Resources
- Registre
- context.Context
- nouvelleMaison
- Properties
- environment
- Simulateur
- Calendrier
- Budget
- Properties
- Properties
- API locale du hub
- Modèle de données
- steps
- Hub NestorIA
- Config
- time.Duration
- Statement
- Statut
- Canal
- Type
- integration/groupes_test.go
- journal/robustesse_test.go
- Nouveau
- Nouveau
- jobs
- demarrer
- AWS
- configurerFreebox
- Client
- zigbee
- Properties
- PasswordPolicy
- NestorIA : architecture cible
- env
- zigbee
- log/slog.Logger
- Story 2 : piloter des groupes
- Décisions
- eq
- Ouvrir
- soleil.go
- Cle
- Inconnu
- demarrerPasserelles
- story-piloter-les-vrais-equipements-zigbee-par-deconz-plan.md
- .lire
- Equipement
- equipements
- NestorIA : cahier des besoins (PRD)
- Les administrateurs pilotent la maison de l'extérieur, sans port ouvert
- Moteur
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
- story-fiabiliser-la-confirmation-des-commandes-deconz-plan.md
- lancer
- volet
- CreerFournisseur
- publication
- forcer
- AGENTS.md
- Story 4 : supervision, cartes Zigbee, Raspberry Pi et NAS
- TestCoupureEtRetourDuBroker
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
- Cle
- Canal
- groupes
- ecrire
- Properties
- Properties
- Fournisseur
- aws
- sim
- hub.yml
- groupes
- ADR-0003 : Signal bidirectionnel via signal-cli sur AWS
- Piloter les volets par Tydom
- ADR-0009 : Commandes distantes par message direct IoT Core
- Artefacts
- Statement
- docker-compose.e2e.yml
- freebox
- tests
- connecter
- pieces
- Resources
- ADR-0002 : Zigbee2MQTT, bascule en une fois sur la ConBee III
- log/slog.Logger
- aws
- perimetre
- pieces
- mesures
- Rules
- Moniteur
- Properties
- Properties
- arch-epic-socle-du-hub.md
- ADR-0007 : connexion native à la box Tydom, chiffrement ancien isolé dans un relais
- Capacite
- Generer
- tydom
- mesures
- Mouvement
- Diffuser
- Erreur
- Instantane
- CLAUDE.md
- github.com/vzwingma/NestorIA/composants/cloud
- github.com/vzwingma/NestorIA/composants/hub
- story-piloter-en-local-un-equipement-simule-plan.md
- ADR-0005 : Jetons d'identité émis et vérifiés par le hub
- story-se-connecter-avec-son-compte-google-plan.md
- Hub NestorIA
- TestTydomPannes
- nestor-ia-tydom-tls/main_test.go
- Couleur
- story-voir-et-piloter-la-maison-sur-le-wifi-plan.md
- freebox/faux/faux.go
- Inventaire de parité Domoticz
- Décisions
- messages/messages.go
- Story 6 : fiabiliser le pilotage local
- ADR-0006 : pilotage transitoire des équipements Zigbee par l'API REST de deCONZ
- NestorIA
- Deploiement
- erreurMasquee
- emetteur
- ADR-0009 : Commandes distantes par message direct IoT Core
- PublicAccessBlockConfiguration
- tsconfig.json
- Groupe
- faux
- story-piloter-le-chauffage-par-tydom-plan.md
- profils
- profils
- distant.yaml
- app.json
- app/README.md
- probleme
- Décisions de la story 2
- Piloter le chauffage par Tydom
- Lire les logs du hub à l'œil
- Mouvement
- freebox
- Story 4 : volets et chauffage
- Invariants and decisions
- Piloter les volets et le chauffage selon la phase, le mode et la présence
- Ergonomie de l'epic E06 : application v1
- La famille voit et pilote la maison depuis l'application NestorIA
- Décisions de la story 4
- lireDeclencheur
- nouveau
- NestorIA — Expérience
- nouveauBancPont
- Voir et piloter la maison depuis son téléphone, sur le Wi-Fi
- NestorIA — Design
- sync.Mutex
- .commanderGroupe
- story-eclairer-la-maison-selon-la-phase-et-la-presence-plan.md
- hub/README.md
- story-piloter-des-groupes-natifs-plan.md
- Story seam contracts
- Restaurer
- integration/scenarios_test.go
- Variables
- Story seam contracts
- NestorIA
- GoogleSecret
- CourrielAlertes
- GoogleClient
- HubId
- Limite
- AdresseHub
- Empreinte
- Google
- Story 6 : fiabiliser le pilotage local
- story-piloter-en-local-un-equipement-simule-plan.md
- AWS
- .Mesures
- .servirAPI
- verifierContrat
- JoursFeries
- NormaliserValeur
- Gravite
- Piece
- Equipement
- time.Duration

## God Nodes (most connected - your core abstractions)
1. `Serveur` - 55 edges
2. `appeler()` - 52 edges
3. `Equipement` - 51 edges
4. `Adaptateur` - 49 edges
5. `Capacite` - 47 edges
6. `Adaptateur` - 43 edges
7. `Charger()` - 43 edges
8. `demarrerSurveillance()` - 42 edges
9. `with` - 38 edges
10. `Adaptateur` - 37 edges

## Surprising Connections (you probably didn't know these)
- `Chauffage` --references--> `demande`  [INFERRED]
  docs/hub/api.md → composants/cloud/internal/api/api.go
- `Codebase grounding` --references--> `Instantane`  [INFERRED]
  _bmad-output/initiative-nestor-ia/tickets/epic-socle-du-hub/arch-epic-socle-du-hub/arch-epic-socle-du-hub.md → composants/hub/internal/modele/modele.go
- `Design Notes` --references--> `Valeur`  [INFERRED]
  _bmad-output/initiative-nestor-ia/tickets/epic-scenarios-mode-presence/tickets/story-connaitre-la-phase-de-la-journee-et-le-mode-du-domicile-plan.md → composants/hub/internal/etats/etats.go
- `Jeton d'appareil (administrateur, plus tard enfant)` --references--> `appareil`  [INFERRED]
  docs/architecture/adr/0005-jetons-identite-emis-par-le-hub.md → composants/hub/internal/simulateur/simulateur.go
- `Entrée du journal` --references--> `appareil`  [INFERRED]
  docs/hub/api.md → composants/hub/internal/simulateur/simulateur.go

## Import Cycles
- 2-file cycle: `composants/hub/internal/distant/distant_test.go -> composants/hub/internal/distant/messages_test.go -> composants/hub/internal/distant/distant_test.go`
- 2-file cycle: `composants/hub/internal/scenarios/bouton_test.go -> composants/hub/internal/scenarios/scenarios_test.go -> composants/hub/internal/scenarios/bouton_test.go`

## Communities (247 total, 24 thin omitted)

### Community 0 - "nestor-ia-hub/main.go"
Cohesion: 0.08
Nodes (9): cleRecu, demandeValeur, fichierEquipements, fichierGroupes, fichierMesures, fichierPieces, fichierProfils, refusCommandeDeconz (+1 more)

### Community 1 - "Serveur"
Cohesion: 0.26
Nodes (5): Route, Sauvegarde, Serveur, ecrireJSON(), Revendications

### Community 2 - "monter"
Cohesion: 0.23
Nodes (20): Nouveau(), bancBouton(), TestAppuiDouble(), TestAppuiScenarioInactif(), TestAppuiSimple(), le(), nouveauBanc(), TestCommandeManuelleConservee() (+12 more)

### Community 3 - ".Traiter"
Cohesion: 0.13
Nodes (31): TestConsigneEnEchec(), TestConsigneNonConfirmee(), TestConsigneTydomHeatSetPointLua(), TestLectureTydomHeatGetTempLua(), TestThermostatSante(), TestThermostatValeursNonSures(), attendre(), dureesTest() (+23 more)

### Community 4 - "deconz/deconz_test.go"
Cohesion: 0.09
Nodes (60): Implementation Notes, fauxDeconz(), Nouveau(), attendre(), commanderEnFond(), connecter(), demarrer(), demarrerSur() (+52 more)

### Community 5 - "Charger"
Cohesion: 0.06
Nodes (54): Verification, Review Triage Log, TestExemples(), executer(), adresseLibre(), attendreLampe(), configuration(), ecrireConfiguration() (+46 more)

### Community 6 - "fusionner"
Cohesion: 0.06
Nodes (36): BRANCHE, GH_TOKEN, PR, SHA, concurrency, if, name, permissions (+28 more)

### Community 7 - "envoyer"
Cohesion: 0.16
Nodes (22): fauxAWS(), preparerFauxAWS(), attendre(), commande(), monter(), TestCertificatOuAutoriteInconnus(), TestCommandeDistanteConfirmeeEtJournalisee(), TestCommandeDistanteRefusee() (+14 more)

### Community 8 - "Maillage"
Cohesion: 0.13
Nodes (16): demarrerScenarios(), Motif(), connue(), declencheur(), Nouveau(), Scénarios (`scenarios.yaml`), Scenario, Declenchement (+8 more)

### Community 9 - "testing.T"
Cohesion: 0.20
Nodes (12): Issue, Refus, Service, Annoncer(), couper(), sujet(), texte(), Millisecondes() (+4 more)

### Community 10 - "Adaptateur"
Cohesion: 0.09
Nodes (21): adresseDe(), heureDeconz(), joignable(), rattachee(), satisfait(), TestRattachement(), copie(), numero() (+13 more)

### Community 11 - "with"
Cohesion: 0.06
Nodes (31): with, aws-region, build-args, cache, cache-dependency-path, check-latest, context, exit-code (+23 more)

### Community 12 - "deploiement.md"
Cohesion: 0.40
Nodes (4): configs, mosquitto, content, networks

### Community 13 - "Conception technique de l'epic E05 : accès distant"
Cohesion: 0.05
Nodes (43): AD-10 — Dépense bornée, AD-11 — Liaison suivie comme une mesure, AD-12 — Google passe par Cognito, AD-13 — Chaque compte Google est rattaché avant d'entrer, AD-14 — Un portier refuse tout compte inconnu, AD-15 — Google seul, sans mot de passe NestorIA, AD-16 — Le secret Google reste dans GitHub et Cognito, AD-17 — La CI ne touche qu'à l'annuaire de NestorIA (+35 more)

### Community 14 - "appeler"
Cohesion: 0.10
Nodes (55): Code Map, attendreMesureMQTT(), commander(), etatDe(), mesuresParPiece(), signer(), TestAllumerLumiere(), TestCapaciteAbsente() (+47 more)

### Community 15 - "overrides"
Cohesion: 0.05
Nodes (25): @playwright/test, @usebruno/cli, description, devDependencies, @playwright/test@1.66.1, @usebruno/cli@4.4.0, name, overrides (+17 more)

### Community 16 - "hub"
Cohesion: 0.06
Nodes (32): NESTOR_IA_CHIFFREMENT_CLE, NESTOR_IA_DECONZ_CLE, NESTOR_IA_DECONZ_URL, NESTOR_IA_DISTANT_CERTIFICAT, NESTOR_IA_DISTANT_URL, NESTOR_IA_FREEBOX_URL, NESTOR_IA_HUB_ID, NESTOR_IA_POS_LONG_LAT (+24 more)

### Community 17 - "mesure_latence_domoticz.py"
Cohesion: 0.16
Nodes (8): appel(), etat(), main(), commander(), main(), p95(), hote_local(), _hote_local()

### Community 18 - "updates"
Cohesion: 0.07
Nodes (28): update-types, update-types, update-types, prefix, update-types, update-types, actions-mineures, app-mineures (+20 more)

### Community 19 - "Conception technique de l'epic E02 : Tydom natif"
Cohesion: 0.15
Nodes (13): API locale, Assumptions, Commande en ligne, Component and state flows, Conception technique de l'epic E02 : Tydom natif, Context and inherited spine, Data schema and migrations, Open questions (+5 more)

### Community 20 - "Parameters"
Cohesion: 0.18
Nodes (11): Description, Type, Description, Type, Parameters, DemandeCertificat, EndpointIoT, RetoursConnexion (+3 more)

### Community 21 - "Registre"
Cohesion: 0.23
Nodes (10): Alerte, Cible, Registre, vueAlerte, meme(), TestElagage(), TestLogs(), TestUneAlerteParCondition() (+2 more)

### Community 22 - "Conception technique de l'epic E03 : scénarios, mode et présence"
Cohesion: 0.17
Nodes (12): Analyse critique et alternatives, Assumptions, Codebase grounding, Component and state flows, Conception technique de l'epic E03 : scénarios, mode et présence, Context and inherited spine, Data schema and migrations, Open questions (+4 more)

### Community 23 - "Journal"
Cohesion: 0.04
Nodes (58): config, dependencies, expo@^58.1.5, expo-alternate-app-icons@11.0.0, expo-build-properties@~58.0.12, expo-camera@~58.0.15, expo-constants@~58.0.16, expo-file-system@~58.0.18 (+50 more)

### Community 24 - "demarrerSurveillance"
Cohesion: 0.12
Nodes (31): adaptateurZ2M(), demarrerSurveillance(), enregistrerEtats(), etatsConserves(), TestEtatsConserves(), TestPositionMemoriseeConservee(), Nouveau(), normaliser() (+23 more)

### Community 25 - "Adaptateur"
Cohesion: 0.09
Nodes (17): MemeValeur(), TestAbonnementNonConfirme(), TestAccusePosterieurALEnvoi(), TestPerteSignaleeApresReconnexion(), TestEmisLe(), TestRestaurer(), copie(), emisLe() (+9 more)

### Community 26 - "Adaptateur"
Cohesion: 0.10
Nodes (13): Compter(), borner(), lireCorps(), lireEtats(), lireNoms(), nombre(), Verifier(), ValiderAdresse() (+5 more)

### Community 27 - "Equipement"
Cohesion: 0.10
Nodes (30): preparerDistant(), drapeaux(), emettreJeton(), env(), lancer(), afficherQR(), fichiersConfig(), optionsSauvegarde() (+22 more)

### Community 28 - "Le hub pilote les volets et le chauffage par la box Tydom"
Cohesion: 0.10
Nodes (18): Boundaries, Description, Done when, Invariants, Le hub pilote les volets et le chauffage par la box Tydom, Notes, OKRs, Outcome (+10 more)

### Community 29 - "Outputs"
Cohesion: 0.14
Nodes (14): Value, Description, Value, Value, Value, Value, Outputs, AdresseApi (+6 more)

### Community 30 - "Resources"
Cohesion: 0.11
Nodes (18): DeletionPolicy, Properties, Type, UpdateReplacePolicy, Properties, Type, Properties, Type (+10 more)

### Community 31 - "Registre"
Cohesion: 0.18
Nodes (16): Review Triage Log, hubIsole(), TestCommandeAnnulee(), finitSansSaut(), Ouvrir(), TestFichierEtRelecture(), tronquer(), actions() (+8 more)

### Community 32 - "context.Context"
Cohesion: 0.10
Nodes (13): attendre(), reste(), ignoree(), TestTopologieReelleComplete(), attendreAbonnement(), ressource, Canal, Sante (+5 more)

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
Cohesion: 0.11
Nodes (25): appeler(), DELAI_COMMANDE, DELAI_LECTURE, Reponse, components, $defs, operations, paths (+17 more)

### Community 37 - "Calendrier"
Cohesion: 0.11
Nodes (41): EcranMaison(), allumage(), tuileEquipement(), tuileGroupe(), ouverture(), PanneauInjoignable(), EcranReglages(), choix() (+33 more)

### Community 38 - "Budget"
Cohesion: 0.11
Nodes (18): BudgetLimit, BudgetName, BudgetType, CostFilters, Properties, TimeUnit, Type, Amount (+10 more)

### Community 39 - "Properties"
Cohesion: 0.11
Nodes (18): Properties, AccessTokenValidity, AllowedOAuthFlows, AllowedOAuthFlowsUserPoolClient, AllowedOAuthScopes, CallbackURLs, ClientName, EnableTokenRevocation (+10 more)

### Community 40 - "Properties"
Cohesion: 0.24
Nodes (14): Properties, LogGroup, Properties, Architectures, CodeUri, FunctionName, Handler, LoggingConfig (+6 more)

### Community 41 - "API locale du hub"
Cohesion: 0.23
Nodes (8): archive(), ieee(), arrondi(), borne(), Demarrer(), appareil, Equipement, Simulateur

### Community 42 - "Modèle de données"
Cohesion: 0.10
Nodes (20): Adresses, Disponibilité, Fichiers du volume de données, Groupes (`groupes.yaml`), Hors inventaire, Identifiants, Mesure de pièce, Mesures déclarées (`mesures.yaml`) (+12 more)

### Community 43 - "steps"
Cohesion: 0.18
Nodes (22): steps, steps, steps, if, name, needs, runs-on, steps (+14 more)

### Community 44 - "Hub NestorIA"
Cohesion: 0.05
Nodes (39): AD-10 — La sauvegarde contient le réseau Zigbee, AD-11 — deCONZ arrêté, pas supprimé, AD-12 — Domoticz reste allumé pour le Linky et l'ancien historique, AD-1 — Réseau Zigbee neuf, AD-2 — L'adresse est l'IEEE, jamais un nom, AD-3 — Une bascule = une PR, AD-4 — Le hub démarre sans broker, AD-5 — Un message retenu n'est pas une preuve de vie (+31 more)

### Community 45 - "Config"
Cohesion: 0.14
Nodes (22): apparence(), EcranAlertes(), FILTRES, client, Ecrans(), ONGLETS, filtreDe(), filtrer() (+14 more)

### Community 46 - "time.Duration"
Cohesion: 0.37
Nodes (12): attendreGroupeDisponible(), commanderGroupe(), couper(), resultats(), TestCommandeDeGroupe(), TestEtatDeGroupe(), TestGroupeClientParti(), TestLumiereCoupeeAuMur() (+4 more)

### Community 47 - "Statement"
Cohesion: 0.06
Nodes (33): defaults, env, if, name, runs-on, steps, run, CLES (+25 more)

### Community 48 - "Statut"
Cohesion: 0.21
Nodes (15): ecrire(), ecrireGroupes(), ecrireMesures(), TestConfigurationInvalide(), TestEmpreinte(), groupe(), TestGroupesFichierObligatoire(), TestGroupesImbriques() (+7 more)

### Community 49 - "Canal"
Cohesion: 0.14
Nodes (13): extraire(), Nouveau(), nouveauBanc(), TestCertificatEtReglages(), TestRestauration(), TestSauvegardeEnEchec(), TestSauvegardeQuotidienne(), TestSauvegardeZigbee() (+5 more)

### Community 50 - "Type"
Cohesion: 0.25
Nodes (19): Charger(), ligne(), lire(), nomsProtocoles(), TestConfigurationsDuDepot(), TestFichierAbsent(), verifierIdentite(), chargerGroupes() (+11 more)

### Community 51 - "integration/groupes_test.go"
Cohesion: 0.25
Nodes (8): Pilote, AD-1 — Une passerelle, un adaptateur, Story seam contracts, Nouveau(), TestAiguillageParProtocole(), TestProtocoleSansAdaptateur(), Inconnu, fausse

### Community 52 - "journal/robustesse_test.go"
Cohesion: 0.11
Nodes (18): API distante (AWS), API locale du hub, Chauffage, Commander, Configuration (écran technique), Entrée du journal, Erreurs, Groupes (+10 more)

### Community 53 - "Nouveau"
Cohesion: 0.11
Nodes (18): ADR-0005 : Jetons d'identité émis et vérifiés par le hub, Alternatives, Appairage (une fois par téléphone), Articulation avec Cognito et AWS (ADR-0004), Clé du hub, Conséquences, Contexte, Décision (+10 more)

### Community 54 - "Nouveau"
Cohesion: 0.27
Nodes (12): Design Notes, DepuisZ2M(), commande(), eq(), TestCapacitesHorsEquipementIgnorees(), TestCapteurClimatDevicesTempHumidityLua(), TestMarche(), TestNiveauAllerRetour() (+4 more)

### Community 55 - "jobs"
Cohesion: 0.12
Nodes (17): defaults, name, runs-on, defaults, name, runs-on, run, jobs (+9 more)

### Community 56 - "demarrer"
Cohesion: 0.09
Nodes (25): Code Map, chargerOuCreerCle(), demarrer(), envOu(), operationsNonCouvertes(), portLibre(), TestMain(), Charger() (+17 more)

### Community 57 - "AWS"
Cohesion: 0.14
Nodes (14): email, email_verified, username, Condition, Properties, Type, AttributeMapping, ProviderDetails (+6 more)

### Community 58 - "configurerFreebox"
Cohesion: 0.14
Nodes (15): lirePhase(), lireSoiree(), TestPhasesDuDepot(), calendrierMaison(), h(), fichierPhases, phaseYAML, Calendrier (+7 more)

### Community 59 - "Client"
Cohesion: 0.15
Nodes (10): code(), Nouveau(), TestAutorisationEtReleve(), TestCertificats(), ValiderURL(), source, Acces, Client (+2 more)

### Community 60 - "zigbee"
Cohesion: 0.14
Nodes (13): raspberryPi, disquePct, memoirePct, processeurPct, temperatureC, sauvegarde, heureUtc, zigbee (+5 more)

### Community 61 - "Properties"
Cohesion: 0.11
Nodes (18): AllowAdminCreateUserOnly, DeletionPolicy, Properties, Type, UpdateReplacePolicy, PreSignUp, AdminCreateUserConfig, AutoVerifiedAttributes (+10 more)

### Community 62 - "PasswordPolicy"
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

### Community 66 - "log/slog.Logger"
Cohesion: 0.08
Nodes (28): Codebase grounding, configurerDistant(), demarrerDistant(), connecterZ2M(), delaiArret(), demarrerPasserelles(), servir(), servirJusquALArret() (+20 more)

### Community 67 - "Story 2 : piloter des groupes"
Cohesion: 0.14
Nodes (14): AD-18 — Une prise qui alimente une lumière est une `lumiere_switch` [ADOPTED], AD-19 — État calculé à la lecture, sur les équipements disponibles, AD-20 — Une commande par équipement final, toutes en même temps, AD-21 — Lumière coupée au mur : signalée, pas en échec [ADOPTED], AD-22 — `commandeId` rattache les membres au groupe, API, Commande d'un groupe, Constats dans l'existant (+6 more)

### Community 68 - "Décisions"
Cohesion: 0.15
Nodes (13): AD-32 — Une santé commune, lue par la passerelle, AD-33 — Pas d'alertes en cascade, AD-34 — Une route pour les deux cartes, le maillage en option, AD-35 — Raspberry Pi lu sans privilège, AD-36 — NAS suivi par la Freebox, AD-37 — Sauvegarde poussée par WebDAV [ADOPTED], AD-38 — Archive chiffrée, sans la clé des jetons, AD-39 — Statuts, mesures et alertes : une forme, plusieurs producteurs (+5 more)

### Community 69 - "eq"
Cohesion: 0.20
Nodes (8): lireAdresse(), protocole(), etatInitial(), capteur(), deLaBox(), Protocole, Famille, Type

### Community 70 - "Ouvrir"
Cohesion: 0.18
Nodes (10): Boundaries & Constraints, Code Map, Design Notes, I/O & Edge-Case Matrix, Implementation Notes, Intent, Review Triage Log, Tasks & Acceptance (+2 more)

### Community 71 - "soleil.go"
Cohesion: 0.34
Nodes (12): Code Map, LirePosition(), coucher(), deg(), demiJour(), dureeDuJour(), leverSoleil(), partDeLEte() (+4 more)

### Community 72 - "Cle"
Cohesion: 0.22
Nodes (9): lireCle(), Preparer(), TestPreparerGardeLaCle(), archiver(), Generer(), TestChiffrement(), LireAcces(), Cle (+1 more)

### Community 73 - "Inconnu"
Cohesion: 0.20
Nodes (9): Boundaries & Constraints, I/O & Edge-Case Matrix, Implementation Notes, Intent, Plan Change Log, Review Triage Log, Tasks & Acceptance, Verification (+1 more)

### Community 74 - "demarrerPasserelles"
Cohesion: 0.17
Nodes (11): Boundaries & Constraints, Code Map, Design Notes, I/O & Edge-Case Matrix, Implementation Notes, Intent, Plan Change Log, Review Triage Log (+3 more)

### Community 75 - "story-piloter-les-vrais-equipements-zigbee-par-deconz-plan.md"
Cohesion: 0.09
Nodes (21): equipementId, groupeId, marche, niveau, seulementAllumees, ete, hiver, heure (+13 more)

### Community 76 - ".lire"
Cohesion: 0.15
Nodes (8): lireCode(), PHRASE_PERDUE, phraseDeRefus(), PALIERS, placeDe(), positionDe(), essayer(), { xml }

### Community 77 - "Equipement"
Cohesion: 0.14
Nodes (15): meilleursLiens(), nomPasserelle(), prochain(), suivieDe(), Commande, Valeur, Lien, Maillage (+7 more)

### Community 78 - "equipements"
Cohesion: 0.15
Nodes (12): endpoint, nom, uniqueid, equipements, adresse, alias, id, murale (+4 more)

### Community 79 - "NestorIA : cahier des besoins (PRD)"
Cohesion: 0.18
Nodes (11): Carte des epics, Décisions reportées et risques, Invariants, Matrice des capacités, NestorIA : cahier des besoins (PRD), Noms partagés et interfaces, OKR, Parcours (+3 more)

### Community 80 - "Les administrateurs pilotent la maison de l'extérieur, sans port ouvert"
Cohesion: 0.18
Nodes (11): Boundaries, Description, Done when, Invariants, Les administrateurs pilotent la maison de l'extérieur, sans port ouvert, Notes, OKRs, Outcome (+3 more)

### Community 81 - "Moteur"
Cohesion: 0.18
Nodes (6): instant(), PhaseDuCycle, Prochaine, Statut, Telephones, Moteur

### Community 82 - "La maison suit la journée, le mode et la présence"
Cohesion: 0.18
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

### Community 93 - "story-fiabiliser-la-confirmation-des-commandes-deconz-plan.md"
Cohesion: 0.33
Nodes (6): ADR-0013 : Connexion Google par Cognito, comptes rattachés à l'avance, Alternatives, Conséquences, Contexte, Décision, Références

### Community 94 - "lancer"
Cohesion: 0.31
Nodes (7): aleatoire(), connecter(), repondreDefi(), lancerRelais(), joindre(), lancerRelais(), ouvrir()

### Community 95 - "volet"
Cohesion: 0.13
Nodes (15): AD-10 — La couleur appartient au profil, dans la configuration du hub (demandé par VinZ & Caro le 23/12/2026), AD-11 — Le plan de l'appartement vient de la configuration du hub (validé par VinZ & Caro le 23/12/2026), AD-12 — Le hub donne la gravité de chaque alerte (filtre et classement validés par VinZ & Caro le 23/12/2026), AD-13 — Le hub donne sa version par l'API (validé par VinZ & Caro le 23/12/2026), AD-14 — L'icône suit le profil (validé par VinZ & Caro le 23/12/2026), AD-1 — Expo et React Native, pour Android et le web, AD-2 — Le contrat du hub est la seule source des types, AD-3 — Interroger le hub, pas de flux permanent (+7 more)

### Community 96 - "CreerFournisseur"
Cohesion: 0.20
Nodes (10): AllowedValues, Default, Description, Type, Default, Description, Type, Parameters (+2 more)

### Community 97 - "publication"
Cohesion: 0.13
Nodes (16): environment, if, name, needs, permissions, runs-on, aws, publication (+8 more)

### Community 98 - "forcer"
Cohesion: 0.11
Nodes (17): concurrency, cancel-in-progress, group, env, CHEMINS_PUBLICATION, IMAGE_HUB, default, description (+9 more)

### Community 99 - "AGENTS.md"
Cohesion: 0.22
Nodes (8): Conventions that differ from defaults, Diagrammes et analyse de code, Known pitfalls, NestorIA, Policy, Running and verifying, Vérification de conception dans les stories, Where things are

### Community 100 - "Story 4 : supervision, cartes Zigbee, Raspberry Pi et NAS"
Cohesion: 0.22
Nodes (9): API, Constats dans l'existant, Contrôle Zigbee, Déploiement, Modèle de données, Recette sur le Pi, Règles d'alerte, Story 4 : supervision, cartes Zigbee, Raspberry Pi et NAS (+1 more)

### Community 101 - "TestCoupureEtRetourDuBroker"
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

### Community 105 - "time.Time"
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
Cohesion: 0.09
Nodes (18): Description, Invariants & Boundaries, Piloter des groupes natifs, References, Requirements, Verification, Description, Invariants & Boundaries (+10 more)

### Community 112 - "tydom/tydom_test.go"
Cohesion: 0.20
Nodes (12): demande, AD-14 — Demande visible jusqu'à la confirmation, API et modèle, Ce qui existe, Ce qui reste hors de cette story, Construction en deux lots, Déroulé d'une commande, Recette du chauffage (+4 more)

### Community 113 - "Cle"
Cohesion: 0.43
Nodes (6): lireArguments(), goCmd(), suffixe(), TestArguments(), TestDependances(), TestReglageDesProgrammes()

### Community 114 - "Canal"
Cohesion: 0.15
Nodes (13): Properties, Type, Properties, Type, Action, PolicyName, Principal, SourceArn (+5 more)

### Community 115 - "groupes"
Cohesion: 0.25
Nodes (7): groupes, alias, famille, id, membres, nom, pieceId

### Community 116 - "ecrire"
Cohesion: 0.08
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
Cohesion: 0.23
Nodes (13): maillage(), nouveauBanc(), TestCapteurInjoignableZigbeeHealthLua(), TestCapteurMuet(), TestCarteSansReponse(), TestDemandeDeReleve(), TestLogsDUnePasserelleMuette(), TestLumiereHorsReseau() (+5 more)

### Community 123 - "groupes"
Cohesion: 0.25
Nodes (7): groupes, alias, famille, id, membres, nom, pieceId

### Community 124 - "ADR-0003 : Signal bidirectionnel via signal-cli sur AWS"
Cohesion: 0.18
Nodes (10): Boundaries & Constraints, Code Map, I/O & Edge-Case Matrix, Implementation Notes, Intent, Plan Change Log, Tasks & Acceptance, Verification (+2 more)

### Community 125 - "Piloter les volets par Tydom"
Cohesion: 0.18
Nodes (6): fs, path, { withAndroidManifest, withDangerousMod }, hub, site, types

### Community 126 - "ADR-0009 : Commandes distantes par message direct IoT Core"
Cohesion: 0.10
Nodes (16): Boundaries & Constraints, Design Notes, I/O & Edge-Case Matrix, Implementation Notes, Intent, Plan Change Log, Review Triage Log, Tasks & Acceptance (+8 more)

### Community 127 - "Artefacts"
Cohesion: 0.50
Nodes (4): DeletionPolicy, Type, UpdateReplacePolicy, Artefacts

### Community 128 - "Statement"
Cohesion: 0.36
Nodes (8): Statement, Statement, Action, Condition, Effect, Principal, Resource, Sid

### Community 129 - "docker-compose.e2e.yml"
Cohesion: 0.36
Nodes (5): premiereErreur(), succesDeconz(), TestCleMasquee(), client, erreurDeconz

### Community 130 - "freebox"
Cohesion: 0.15
Nodes (13): Boundaries & Constraints, Code Map, I/O & Edge-Case Matrix, Implementation Notes, Intent, Plan Change Log, Review Triage Log, Tasks & Acceptance (+5 more)

### Community 131 - "tests"
Cohesion: 0.29
Nodes (7): tests, command, depends_on, image, networks, volumes, working_dir

### Community 132 - "connecter"
Cohesion: 0.17
Nodes (21): TestCapteurOuverture(), piloterSimulateur(), TestCarteZigbee(), attendre(), mesureVaut(), presenceVaut(), simulerFreebox(), TestPresenceMesuresEtAlertes() (+13 more)

### Community 133 - "pieces"
Cohesion: 0.18
Nodes (10): pieces, alias, id, nom, ordre, plan, hauteur, largeur (+2 more)

### Community 134 - "Resources"
Cohesion: 0.22
Nodes (10): Properties, Type, Properties, Type, Bucket, ManagedPolicyName, PolicyDocument, Resources (+2 more)

### Community 135 - "ADR-0002 : Zigbee2MQTT, bascule en une fois sur la ConBee III"
Cohesion: 0.27
Nodes (8): choisir(), regler(), Racine(), FournisseurMaison(), effacerJeton(), garder(), garderJeton(), lireJeton()

### Community 136 - "log/slog.Logger"
Cohesion: 0.29
Nodes (6): empreinte(), fermer(), lireEmpreinte(), Nouveau(), Acces, NAS

### Community 137 - "aws"
Cohesion: 0.40
Nodes (5): ADR-0004 : Hub local + AWS comme plan de contrôle, Alternatives, Conséquences, Contexte, Décision

### Community 138 - "perimetre"
Cohesion: 0.33
Nodes (6): perimetre, publier, if, name, outputs, runs-on

### Community 139 - "pieces"
Cohesion: 0.18
Nodes (10): pieces, alias, id, nom, ordre, plan, hauteur, largeur (+2 more)

### Community 140 - "mesures"
Cohesion: 0.40
Nodes (4): mesures, cle, nom, nomFreebox

### Community 141 - "Rules"
Cohesion: 0.25
Nodes (8): AD-11 — Arrêt dans l'ordre, commandes comprises, AD-12 — Connexion MQTT : même règle que deCONZ (AD-4), AD-13 — Accusé postérieur à l'envoi, AD-14 — Journal contrôlé avant la commande [ADOPTED], AD-15 — Journal borné et réparé à l'ouverture, AD-16 — Tolérance d'horloge sur l'émission seulement, AD-17 — Clé des jetons écrite puis mise en place, Décisions

### Community 142 - "Moniteur"
Cohesion: 0.18
Nodes (6): presenceDe(), alerte(), instant(), majeure(), phrasePresence(), Moniteur

### Community 143 - "Properties"
Cohesion: 0.40
Nodes (5): Properties, Type, CertificateSigningRequest, Status, CertificatHub

### Community 144 - "Properties"
Cohesion: 0.11
Nodes (20): Type, DependsOn, Type, Type, Properties, Type, Properties, Type (+12 more)

### Community 145 - "arch-epic-socle-du-hub.md"
Cohesion: 0.14
Nodes (12): ADR-0003 : Signal bidirectionnel via signal-cli sur AWS, Alternatives, Conséquences, Contexte, Décision, ADR-0014 : Application Android et web avec Expo et React Native, Alternatives, Conséquences (+4 more)

### Community 146 - "ADR-0007 : connexion native à la box Tydom, chiffrement ancien isolé dans un relais"
Cohesion: 0.17
Nodes (11): Boundaries & Constraints, Code Map, Design Notes, Implementation Notes, Intent, Plan Change Log, Review Triage Log, Tasks & Acceptance (+3 more)

### Community 147 - "Capacite"
Cohesion: 0.09
Nodes (25): vueEquipement, Pilote, depuisDeconz(), TestConversions(), versDeconz(), versLuminosite(), versNiveau(), equipement() (+17 more)

### Community 148 - "Generer"
Cohesion: 0.20
Nodes (9): Boundaries & Constraints, Code Map, I/O & Edge-Case Matrix, Implementation Notes, Intent, Plan Change Log, Review Triage Log, Verification (+1 more)

### Community 149 - "tydom"
Cohesion: 0.15
Nodes (13): subnet, config, internal, ipam, ipv4_address, nestor-ia, tydom, cap_drop (+5 more)

### Community 150 - "mesures"
Cohesion: 0.40
Nodes (4): mesures, cle, nom, nomFreebox

### Community 151 - "Mouvement"
Cohesion: 0.18
Nodes (11): AD-44 — Une ligne de texte façon Logback, plus de JSON, AD-45 — Onze rubriques, fixées dans le code, AD-46 — Alertes dans les logs, AD-47 — Commandes : une ligne par demande, AD-48 — Des noms, et du texte étranger échappé, Constats dans l'existant, Décisions, Exemple (+3 more)

### Community 152 - "Diffuser"
Cohesion: 0.50
Nodes (3): configuration(), main(), relayer()

### Community 154 - "Instantane"
Cohesion: 0.18
Nodes (7): Codebase grounding, muetSur, Ordres(), TestOrdres(), pilote, Instantane, maison

### Community 165 - "story-piloter-en-local-un-equipement-simule-plan.md"
Cohesion: 0.07
Nodes (23): Machine, Supervision, Boundaries & Constraints, Code Map, Design Notes, I/O & Edge-Case Matrix, Implementation Notes, Intent (+15 more)

### Community 166 - "ADR-0005 : Jetons d'identité émis et vérifiés par le hub"
Cohesion: 0.29
Nodes (7): cap_drop, command, image, networks, read_only, security_opt, nas

### Community 167 - "story-se-connecter-avec-son-compte-google-plan.md"
Cohesion: 0.17
Nodes (11): Boundaries & Constraints, Code Map, Design Notes, I/O & Edge-Case Matrix, Implementation Notes, Intent, Plan Change Log, Review Triage Log (+3 more)

### Community 168 - "Hub NestorIA"
Cohesion: 0.28
Nodes (9): Statement, PolicyDocument, Statement, Version, PolicyDocument, Action, Effect, Principal (+1 more)

### Community 169 - "TestTydomPannes"
Cohesion: 0.17
Nodes (12): API, Ce que la story 4 y ajoute, Constats dans l'existant, Déroulement, Journal, Mise en service, Modèle de données, Options pour le moteur (+4 more)

### Community 170 - "nestor-ia-tydom-tls/main_test.go"
Cohesion: 0.33
Nodes (6): Arborescence, Hub NestorIA, Lancer en local, Pas encore fait, Règles de développement (toutes les stories), Tests

### Community 171 - "Couleur"
Cohesion: 0.67
Nodes (3): vueProfil, Couleur, Profil

### Community 172 - "story-voir-et-piloter-la-maison-sur-le-wifi-plan.md"
Cohesion: 0.20
Nodes (9): Boundaries & Constraints, Code Map, Implementation Notes, Intent, Plan Change Log, Review Triage Log, Tasks & Acceptance, Verification (+1 more)

### Community 173 - "freebox/faux/faux.go"
Cohesion: 0.23
Nodes (10): TestCommandesFreebox(), fausseFreebox(), aleatoire(), Nouvelle(), refus(), repondre(), succes(), demarrerSurveillance() (+2 more)

### Community 174 - "Inventaire de parité Domoticz"
Cohesion: 0.07
Nodes (22): Groupes (5), Hors équipements, Inventaire de parité Domoticz, Paramètres actuels des scénarios, Règles et scénarios à reproduire (32 scripts dzVents), Trois catégories, Équipements (22), État et supervision (+14 more)

### Community 175 - "Décisions"
Cohesion: 0.14
Nodes (14): Assumptions, Codebase grounding, Component and state flows, Conception technique de l'epic E06 : application v1, Context and inherited spine, Data schema and migrations, Déploiement, Questions tranchées par la validation du 23/12/2026 (+6 more)

### Community 176 - "messages/messages.go"
Cohesion: 0.25
Nodes (7): Description, Invariants & Boundaries, Notes, References, Requirements, Se connecter avec son compte Google, Verification

### Community 177 - "Story 6 : fiabiliser le pilotage local"
Cohesion: 0.13
Nodes (19): enregistrerProtocoles(), main(), TestMain(), attendreArret(), env(), fauxNas(), main(), simulateurZ2M() (+11 more)

### Community 178 - "ADR-0006 : pilotage transitoire des équipements Zigbee par l'API REST de deCONZ"
Cohesion: 0.11
Nodes (16): repondre(), TestAutoriserTydom(), fausseTydom(), demarrerTydom(), ecrire(), Reglages, morceaux(), Nouvelle() (+8 more)

### Community 179 - "NestorIA"
Cohesion: 0.07
Nodes (24): Boundaries, Description, Done when, Invariants, Le hub pilote les équipements Zigbee par Zigbee2MQTT, Notes, OKRs, Outcome (+16 more)

### Community 180 - "Deploiement"
Cohesion: 0.33
Nodes (6): config, ignore_checks, Metadata, Type, cfn-lint, Deploiement

### Community 182 - "emetteur"
Cohesion: 0.25
Nodes (12): TestJetonHorlogeEnRetard(), emetteur(), revOK(), signer(), TestEmettreRefuse(), TestEmettreVerifier(), TestJetonsRefuses(), TestRevendicationsObligatoires() (+4 more)

### Community 183 - "ADR-0009 : Commandes distantes par message direct IoT Core"
Cohesion: 0.33
Nodes (6): ADR-0009 : Commandes distantes par message direct IoT Core, Alternatives, Conséquences, Contexte, Décision, Références

### Community 184 - "PublicAccessBlockConfiguration"
Cohesion: 0.40
Nodes (5): PublicAccessBlockConfiguration, BlockPublicAcls, BlockPublicPolicy, IgnorePublicAcls, RestrictPublicBuckets

### Community 185 - "tsconfig.json"
Cohesion: 0.25
Nodes (7): compilerOptions, allowImportingTsExtensions, noEmit, strict, extends, include, expo/tsconfig.base

### Community 186 - "Groupe"
Cohesion: 0.20
Nodes (10): vueGroupe, CalculerEtatGroupe(), etatBinaire(), etatEntier(), TestCalculerEtatGroupe(), TestCalculerEtatGroupeVolets(), EtatGroupe, EtatMarche (+2 more)

### Community 187 - "faux"
Cohesion: 0.20
Nodes (11): Tasks & Acceptance, Tasks & Acceptance, main(), Nouveau(), commander(), demarrer(), TestCommandeEtReponse(), TestHubAbsent() (+3 more)

### Community 188 - "story-piloter-le-chauffage-par-tydom-plan.md"
Cohesion: 0.25
Nodes (7): Code Map, I/O & Edge-Case Matrix, Implementation Notes, Intent, Review Triage Log, Verification, Vérification de conception

### Community 190 - "profils"
Cohesion: 0.33
Nodes (5): profils, alias, couleur, id, sujet

### Community 191 - "profils"
Cohesion: 0.33
Nodes (5): profils, alias, couleur, id, sujet

### Community 192 - "distant.yaml"
Cohesion: 0.33
Nodes (5): AWSTemplateFormatVersion, Conditions, GoogleActif, Description, Transform

### Community 195 - "probleme"
Cohesion: 0.35
Nodes (5): Vérification de conception, lireObjet(), methodeNonPrevue(), origine(), probleme()

### Community 196 - "Décisions de la story 2"
Cohesion: 0.18
Nodes (11): AD-10 — Un paquet `scenarios`, un seul chemin de commande, AD-11 — Un déclenchement part une fois, jamais en rattrapage, AD-12 — Un scénario agit, puis laisse la main, AD-13 — La vérification de 3 h se fie au dernier état connu, AD-14 — Un administrateur désactive un scénario sans mise à jour, AD-15 — L'exécution se mesure dans le journal, AD-16 — Sans heure sûre, seule la présence compte, AD-17 — Domoticz cède l'éclairage, et lui seul (+3 more)

### Community 197 - "Piloter le chauffage par Tydom"
Cohesion: 0.25
Nodes (7): Description, Invariants & Boundaries, Notes, Piloter le chauffage par Tydom, References, Requirements, Verification

### Community 198 - "Lire les logs du hub à l'œil"
Cohesion: 0.25
Nodes (7): Description, Invariants & Boundaries, Lire les logs du hub à l'œil, Notes, References, Requirements, Verification

### Community 199 - "Mouvement"
Cohesion: 0.17
Nodes (11): vueResultat, Boundaries & Constraints, Code Map, Implementation Notes, Intent, Tasks & Acceptance, Verification, Vérification de conception (+3 more)

### Community 200 - "freebox"
Cohesion: 0.29
Nodes (7): cap_drop, command, image, networks, read_only, security_opt, freebox

### Community 201 - "Story 4 : volets et chauffage"
Cohesion: 0.18
Nodes (11): API et journal, Ce que fera la maison, Choix de VinZ & Caro, Constats dans Domoticz, Déroulement, Hors de la story 4, Mise en service de la story 4, Modèle de données (+3 more)

### Community 202 - "Invariants and decisions"
Cohesion: 0.22
Nodes (9): AD-1 — La phase se calcule, AD-2 — Un cycle avance, il ne recule pas, AD-3 — Jours fériés calculés, sans internet, AD-4 — Coucher du soleil calculé dans le hub, AD-5 — Pas de phase sans horloge sûre, AD-6 — Le mode et l'Été sont deux valeurs indépendantes, changées par un administrateur, AD-7 — Un paquet `phases`, sans lien vers le pilotage, AD-8 — Statuts : une forme commune, compatible avec la story 1.4 (+1 more)

### Community 203 - "Piloter les volets et le chauffage selon la phase, le mode et la présence"
Cohesion: 0.25
Nodes (7): Description, Invariants & Boundaries, Notes, Piloter les volets et le chauffage selon la phase, le mode et la présence, References, Requirements, Verification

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
Cohesion: 0.15
Nodes (15): lireHeure(), lireAction(), lireConditions(), lireDeclencheur(), verifierPhase(), verifierPresence(), motifScenario(), actionYAML (+7 more)

### Community 208 - "nouveau"
Cohesion: 0.40
Nodes (7): nouveau(), TestAlertes(), TestPlayer(), TestPlayerDelai(), TestPresence(), TestRedemarrage(), banc

### Community 209 - "NestorIA — Expérience"
Cohesion: 0.22
Nodes (9): Accessibility Floor, Component Patterns, Foundation, Information Architecture, Interaction Primitives, Key Flows, NestorIA — Expérience, State Patterns (+1 more)

### Community 210 - "nouveauBancPont"
Cohesion: 0.18
Nodes (17): adresseLibre(), attendreQue(), demarrerBroker(), equipementReel(), TestCoupureEtRetourDuBroker(), TestEtatAnterieurSansAccuse(), TestReconnexionApresBrokerMuet(), nouveauBancPont() (+9 more)

### Community 211 - "Voir et piloter la maison depuis son téléphone, sur le Wi-Fi"
Cohesion: 0.29
Nodes (7): Description, Invariants & Boundaries, Notes, References, Requirements, Verification, Voir et piloter la maison depuis son téléphone, sur le Wi-Fi

### Community 212 - "NestorIA — Design"
Cohesion: 0.29
Nodes (7): Brand & Style, Colors, Components, Do's and Don'ts, Layout & Spacing, NestorIA — Design, Typography

### Community 213 - "sync.Mutex"
Cohesion: 0.11
Nodes (8): completer(), echapper(), interdit(), proche(), pilote, gestionnaire, attente, volet

### Community 214 - ".commanderGroupe"
Cohesion: 0.36
Nodes (5): demandeCommande, Codebase grounding, Code Map, lireDemande(), repondreRefus()

### Community 216 - "story-eclairer-la-maison-selon-la-phase-et-la-presence-plan.md"
Cohesion: 0.22
Nodes (8): Boundaries & Constraints, Design Notes, Implementation Notes, Intent, Recette sur le Pi (2026-12-23), Review Triage Log, Tasks & Acceptance, Vérification de conception

### Community 217 - "hub/README.md"
Cohesion: 0.10
Nodes (16): ADR-0001 : Go pour le hub et les services cloud, Alternatives, Conséquences, Contexte, Décision, ADR-0007 : connexion native à la box Tydom, chiffrement ancien isolé dans un relais, Alternatives, Conséquences (+8 more)

### Community 219 - "story-piloter-des-groupes-natifs-plan.md"
Cohesion: 0.20
Nodes (9): Boundaries & Constraints, I/O & Edge-Case Matrix, Implementation Notes, Intent, Plan Change Log, Review Triage Log, Tasks & Acceptance, Verification (+1 more)

### Community 220 - "Story seam contracts"
Cohesion: 0.50
Nodes (4): Ce que l'application lit et envoie, QR code d'accès provisoire, Refus traduits à l'écran, Story seam contracts

### Community 222 - "Restaurer"
Cohesion: 0.24
Nodes (8): archives(), ouvrir(), Restaurer(), nomJour(), nomMois(), EcrireAtomique(), archive, Bilan

### Community 223 - "integration/scenarios_test.go"
Cohesion: 0.52
Nodes (5): choisirEtat(), scenario(), TestChoisirEtatDUnScenario(), TestChoisirEtatRefuse(), TestScenariosPublies()

### Community 224 - "Variables"
Cohesion: 0.40
Nodes (5): Variables, Environment, GROUPE, HUB_ID, IOT_ENDPOINT

### Community 225 - "Story seam contracts"
Cohesion: 0.67
Nodes (3): API, Horaires, Story seam contracts

### Community 226 - "NestorIA"
Cohesion: 0.50
Nodes (4): Arborescence, Documentation, NestorIA, Nommage

### Community 227 - "GoogleSecret"
Cohesion: 0.40
Nodes (5): Default, Description, NoEcho, Type, GoogleSecret

### Community 228 - "CourrielAlertes"
Cohesion: 0.50
Nodes (4): Description, NoEcho, Type, CourrielAlertes

### Community 229 - "GoogleClient"
Cohesion: 0.50
Nodes (4): Default, Description, Type, GoogleClient

### Community 230 - "HubId"
Cohesion: 0.50
Nodes (4): AllowedPattern, Default, Type, HubId

### Community 231 - "Limite"
Cohesion: 0.50
Nodes (4): Default, Description, Type, Limite

### Community 232 - "AdresseHub"
Cohesion: 0.67
Nodes (3): Description, Value, AdresseHub

### Community 233 - "Empreinte"
Cohesion: 0.67
Nodes (3): Description, Type, Empreinte

### Community 234 - "Google"
Cohesion: 0.67
Nodes (3): Description, Value, Google

### Community 235 - "Story 6 : fiabiliser le pilotage local"
Cohesion: 0.29
Nodes (7): API, Commande et arrêt, Constats dans le code livré, Déploiement, Modèle de données, Sans décision à prendre, Story 6 : fiabiliser le pilotage local

### Community 236 - "story-piloter-en-local-un-equipement-simule-plan.md"
Cohesion: 0.20
Nodes (9): Boundaries & Constraints, Code Map, Design Notes, I/O & Edge-Case Matrix, Implementation Notes, Intent, Plan Change Log, Tasks & Acceptance (+1 more)

### Community 240 - "verifierContrat"
Cohesion: 0.50
Nodes (3): commanderDeconzEnFond(), appelerBrut(), verifierContrat()

### Community 241 - "JoursFeries"
Cohesion: 0.40
Nodes (5): deRepos(), JoursFeries(), paques(), TestJoursFeriesJoursFeriesAPILua(), JourFerie

### Community 244 - "Piece"
Cohesion: 0.33
Nodes (6): vueMesure, vuePiece, lirePlan(), TestPlan(), Piece, Plan

### Community 249 - "time.Duration"
Cohesion: 0.10
Nodes (13): Creer(), echeance(), Pilote, Options, Reglages, SeuilsZigbee, Options, Options (+5 more)

## Knowledge Gaps
- **3 isolated node(s):** `github.com/vzwingma/NestorIA/composants/cloud`, `github.com/vzwingma/NestorIA/composants/hub`, `expo/tsconfig.base`
  These have ≤1 connection - possible missing edges or undocumented components. (Counts symbols only; 1533 node(s) total have ≤1 connection when file, concept and rationale nodes are included.)
- **24 thin communities (<3 nodes) omitted from report** — run `graphify query` to explore isolated nodes.

## Suggested Questions
_Questions this graph is uniquely positioned to answer:_

- **Why does `services` connect `services` to `deploiement.md`, `deconz`, `aws`, `sim`, `tests`, `tydom`, `ADR-0005 : Jetons d'identité émis et vérifiés par le hub`, `freebox`?**
  _High betweenness centrality (0.044) - this node is a cross-community bridge._
- **What connects `github.com/vzwingma/NestorIA/composants/cloud`, `github.com/vzwingma/NestorIA/composants/hub`, `expo/tsconfig.base` to the rest of the system?**
  _3 weakly-connected nodes found - possible documentation gaps or missing edges._
- **Should `nestor-ia-hub/main.go` be split into smaller, more focused modules?**
  _Cohesion score 0.08392679812739395 - nodes in this community are weakly interconnected._
- **Why does `Conception technique de l'epic E01 : socle du hub` connect `Conception technique de l'epic E01 : socle du hub` to `integration/groupes_test.go`, `Story 2 : piloter des groupes`, `Invariants and decisions`, `Story 3 : présence, Freebox et alertes`, `Story 4 : supervision, cartes Zigbee, Raspberry Pi et NAS`, `Superviser les équipements, la carte Zigbee et le Raspberry Pi`, `Mouvement`, `Story 6 : fiabiliser le pilotage local`?**
  _High betweenness centrality (0.041) - this node is a cross-community bridge._
- **Should `.Traiter` be split into smaller, more focused modules?**
  _Cohesion score 0.12896405919661733 - nodes in this community are weakly interconnected._
- **Why does `Story 2 : éclairage et moteur de scénarios` connect `TestTydomPannes` to `Conception technique de l'epic E03 : scénarios, mode et présence`, `Décisions de la story 2`?**
  _High betweenness centrality (0.028) - this node is a cross-community bridge._
- **Should `deconz/deconz_test.go` be split into smaller, more focused modules?**
  _Cohesion score 0.08509911141490088 - nodes in this community are weakly interconnected._