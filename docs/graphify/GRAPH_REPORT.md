# Graph Report - nestoria  (2026-12-22)

## Corpus Check
- 252 files · ~209,440 words
- Verdict: corpus is large enough that graph structure adds value.
- Unclassified: 68 file(s) not represented in the graph (top: .bru 53, (none) 7, .toml 5)
- WARNING: 68 of 320 files seen (21%) have no supported extractor and are missing from this graph entirely. It may look complete while representing only part of the codebase.

## Summary
- 2904 nodes · 8482 edges · 178 communities (163 shown, 15 thin omitted)
- Extraction: 86% EXTRACTED · 14% INFERRED · 0% AMBIGUOUS · INFERRED: 1195 edges (avg confidence: 0.84)
- Token cost: 415,041 input · 0 output

## Graph Freshness
- Built from commit: `a689b308`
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
- context.Context
- Conception technique de l'epic E03 : scénarios, mode et présence
- Journal
- Client
- Adaptateur
- Adaptateur
- Equipement
- Le hub pilote les volets et le chauffage par la box Tydom
- Outputs
- Resources
- Registre
- Liaison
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
- Inventaire de parité Domoticz
- AWS
- configurerFreebox
- Superviseur
- zigbee
- Properties
- PasswordPolicy
- NestorIA : architecture cible
- env
- zigbee
- Instantane
- Story 2 : piloter des groupes
- Décisions
- eq
- Ouvrir
- soleil.go
- Sante
- Inconnu
- demarrerPasserelles
- story-piloter-les-vrais-equipements-zigbee-par-deconz-plan.md
- .lire
- Equipement
- equipements
- NestorIA : cahier des besoins (PRD)
- Les administrateurs pilotent la maison de l'extérieur, sans port ouvert
- story-commander-une-lumiere-a-distance-plan.md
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
- ADR-0004 : Hub local + AWS comme plan de contrôle
- Properties
- Properties
- arch-epic-socle-du-hub.md
- ADR-0007 : connexion native à la box Tydom, chiffrement ancien isolé dans un relais
- api/api_test.go
- Generer
- tydom
- mesures
- Mouvement
- Diffuser
- Erreur
- Sauvegarde
- CLAUDE.md
- github.com/vzwingma/NestorIA/composants/cloud
- github.com/vzwingma/NestorIA/composants/hub
- story-piloter-en-local-un-equipement-simule-plan.md
- ADR-0005 : Jetons d'identité émis et vérifiés par le hub
- Hub NestorIA
- TestTydomPannes
- nestor-ia-tydom-tls/main_test.go
- ADR-0001 : Go pour le hub et les services cloud
- Inventaire de parité Domoticz
- Décisions
- messages/messages.go
- Story 6 : fiabiliser le pilotage local
- ADR-0006 : pilotage transitoire des équipements Zigbee par l'API REST de deCONZ
- NestorIA
- erreurMasquee

## God Nodes (most connected - your core abstractions)
1. `Serveur` - 48 edges
2. `Equipement` - 45 edges
3. `Adaptateur` - 44 edges
4. `Capacite` - 44 edges
5. `appeler()` - 43 edges
6. `Charger()` - 39 edges
7. `with` - 37 edges
8. `Registre` - 32 edges
9. `Etat` - 32 edges
10. `attendreDispo()` - 32 edges

## Surprising Connections (you probably didn't know these)
- `AD-8 — Statuts : une forme commune, compatible avec la story 1.4` --references--> `Statut`  [INFERRED]
  _bmad-output/initiative-nestor-ia/tickets/epic-scenarios-mode-presence/arch-epic-scenarios-mode-presence/arch-epic-scenarios-mode-presence.md → composants/hub/internal/modele/statut.go
- `Codebase grounding` --references--> `Statut`  [INFERRED]
  _bmad-output/initiative-nestor-ia/tickets/epic-scenarios-mode-presence/arch-epic-scenarios-mode-presence/arch-epic-scenarios-mode-presence.md → composants/hub/internal/modele/statut.go
- `Codebase grounding` --references--> `Instantane`  [INFERRED]
  _bmad-output/initiative-nestor-ia/tickets/epic-socle-du-hub/arch-epic-socle-du-hub/arch-epic-socle-du-hub.md → composants/hub/internal/modele/modele.go
- `Jeton d'appareil (administrateur, plus tard enfant)` --references--> `appareil`  [INFERRED]
  docs/architecture/adr/0005-jetons-identite-emis-par-le-hub.md → composants/hub/internal/simulateur/simulateur.go
- `Entrée du journal` --references--> `appareil`  [INFERRED]
  docs/hub/api.md → composants/hub/internal/simulateur/simulateur.go

## Import Cycles
- 2-file cycle: `composants/hub/internal/distant/distant_test.go -> composants/hub/internal/distant/messages_test.go -> composants/hub/internal/distant/distant_test.go`

## Communities (178 total, 15 thin omitted)

### Community 0 - "nestor-ia-hub/main.go"
Cohesion: 0.08
Nodes (8): cleRecu, demandeValeur, fichierEquipements, fichierGroupes, fichierMesures, fichierPieces, refusCommandeDeconz, Erreur

### Community 1 - "Serveur"
Cohesion: 0.06
Nodes (41): demandeCommande, Route, Serveur, vueGroupe, Codebase grounding, Vérification de conception, Code Map, ecrireJSON() (+33 more)

### Community 2 - "monter"
Cohesion: 0.14
Nodes (22): attendre(), commande(), monter(), TestCertificatOuAutoriteInconnus(), TestCommandeDistanteConfirmeeEtJournalisee(), TestCommandeDistanteRefusee(), TestEchecDEquipement(), TestHubArreteNAttendRien() (+14 more)

### Community 3 - ".Traiter"
Cohesion: 0.27
Nodes (8): demande, Handler, refus, auteur(), Canal, lire(), millisecondes(), repondre()

### Community 4 - "deconz/deconz_test.go"
Cohesion: 0.09
Nodes (59): enregistrerProtocoles(), main(), TestMain(), EnregistrerProtocole(), TestMain(), Nouveau(), attendre(), commanderEnFond() (+51 more)

### Community 5 - "Charger"
Cohesion: 0.08
Nodes (44): TestExemples(), executer(), adresseLibre(), configuration(), ecrireConfiguration(), phasesTest(), TestArretPendantUneCommande(), TestDelaiAccuseInvalide() (+36 more)

### Community 6 - "fusionner"
Cohesion: 0.06
Nodes (36): BRANCHE, GH_TOKEN, PR, SHA, concurrency, if, name, permissions (+28 more)

### Community 7 - "envoyer"
Cohesion: 0.14
Nodes (19): Review Triage Log, TestAide(), commanderDeconzEnFond(), TestGroupeJournalIndisponible(), appelerBrut(), ecouterSet(), verifierContrat(), choisir() (+11 more)

### Community 8 - "Maillage"
Cohesion: 0.16
Nodes (10): ignoree(), maillage(), ressource, Lien, Maillage, Noeud, Sante, boxTydom (+2 more)

### Community 9 - "testing.T"
Cohesion: 0.08
Nodes (22): Boundaries & Constraints, Design Notes, I/O & Edge-Case Matrix, Implementation Notes, Intent, Plan Change Log, Review Triage Log, Tasks & Acceptance (+14 more)

### Community 10 - "Adaptateur"
Cohesion: 0.08
Nodes (28): adresseDe(), depuisDeconz(), heureDeconz(), joignable(), rattachee(), satisfait(), TestConversions(), TestRattachement() (+20 more)

### Community 11 - "with"
Cohesion: 0.06
Nodes (31): with, aws-region, build-args, cache, cache-dependency-path, check-latest, context, exit-code (+23 more)

### Community 12 - "deploiement.md"
Cohesion: 0.22
Nodes (6): deploy/, AWS (accès distant), Déploiement : règles et tests, Règles à respecter, Tests de bout en bout, parcours.sh script

### Community 13 - "Conception technique de l'epic E05 : accès distant"
Cohesion: 0.07
Nodes (29): AD-10 — Dépense bornée, AD-11 — Liaison suivie comme une mesure, AD-1 — Message direct, jamais mis en attente, AD-2 — La fonction attend la réponse elle-même, AD-3 — Une commande vit 4 secondes, AD-4 — Un seul chemin de commande dans le hub, AD-5 — Le hub décide de ce qui est permis à distance, AD-6 — Comptes Cognito, Google ensuite, même identité (+21 more)

### Community 14 - "appeler"
Cohesion: 0.14
Nodes (45): Code Map, attendreMesureMQTT(), commander(), etatDe(), mesuresParPiece(), signer(), TestAllumerLumiere(), TestCapaciteAbsente() (+37 more)

### Community 15 - "overrides"
Cohesion: 0.06
Nodes (22): @playwright/test, @usebruno/cli, description, devDependencies, @playwright/test@1.66.1, @usebruno/cli@4.4.0, name, overrides (+14 more)

### Community 16 - "hub"
Cohesion: 0.06
Nodes (32): NESTOR_IA_CHIFFREMENT_CLE, NESTOR_IA_DECONZ_CLE, NESTOR_IA_DECONZ_URL, NESTOR_IA_DISTANT_CERTIFICAT, NESTOR_IA_DISTANT_URL, NESTOR_IA_FREEBOX_URL, NESTOR_IA_HUB_ID, NESTOR_IA_POS_LONG_LAT (+24 more)

### Community 17 - "mesure_latence_domoticz.py"
Cohesion: 0.16
Nodes (8): appel(), etat(), main(), commander(), main(), p95(), hote_local(), _hote_local()

### Community 18 - "updates"
Cohesion: 0.07
Nodes (26): update-types, update-types, prefix, update-types, update-types, actions-mineures, cloud-mineures, docker-mineures (+18 more)

### Community 19 - "Conception technique de l'epic E02 : Tydom natif"
Cohesion: 0.08
Nodes (26): AD-10 — Supervision commune, dans les deux ordres de build, AD-11 — Box traitée comme non sûre, AD-1 — Adaptateur natif, essayé d'abord sur la vraie box, AD-2 — Chiffrement ancien enfermé dans un relais, AD-3 — Box en lecture et position seulement, AD-4 — Accès saisi une fois, chiffré, AD-5 — Réponse dès que la box accepte, AD-6 — Fin du mouvement (+18 more)

### Community 20 - "Parameters"
Cohesion: 0.08
Nodes (26): Description, NoEcho, Type, Description, Type, Description, Type, Description (+18 more)

### Community 21 - "context.Context"
Cohesion: 0.19
Nodes (9): vueEquipement, Commande, pilote, piloteLent, piloteTemoin, Capacite, definition, Etat (+1 more)

### Community 22 - "Conception technique de l'epic E03 : scénarios, mode et présence"
Cohesion: 0.08
Nodes (24): AD-1 — La phase se calcule, AD-2 — Un cycle avance, il ne recule pas, AD-3 — Jours fériés calculés, sans internet, AD-4 — Coucher du soleil calculé dans le hub, AD-5 — Pas de phase sans horloge sûre, AD-6 — Le mode et l'Été sont deux valeurs indépendantes, changées par un administrateur, AD-7 — Un paquet `phases`, sans lien vers le pilotage, AD-8 — Statuts : une forme commune, compatible avec la story 1.4 (+16 more)

### Community 23 - "Journal"
Cohesion: 0.16
Nodes (14): Groupe, Issue, Membre, Refus, Service, Millisecondes(), resultatJournal(), TestNormaliserValeur() (+6 more)

### Community 24 - "Client"
Cohesion: 0.14
Nodes (10): code(), Nouveau(), TestAutorisationEtReleve(), TestCertificats(), ValiderURL(), Source, source, Generer() (+2 more)

### Community 25 - "Adaptateur"
Cohesion: 0.17
Nodes (11): TestAbonnementNonConfirme(), TestAccusePosterieurALEnvoi(), TestPerteSignaleeApresReconnexion(), TestRestaurer(), copie(), lireDispo(), Nouveau(), nouvelAdaptateur() (+3 more)

### Community 26 - "Adaptateur"
Cohesion: 0.13
Nodes (11): borner(), lireCorps(), lireNoms(), Verifier(), Nouveau(), Adaptateur, durees, Endpoint (+3 more)

### Community 27 - "Equipement"
Cohesion: 0.14
Nodes (26): Code Map, configurerDistant(), demarrerDistant(), preparerDistant(), delaiArret(), drapeaux(), emettreJeton(), env() (+18 more)

### Community 28 - "Le hub pilote les volets et le chauffage par la box Tydom"
Cohesion: 0.18
Nodes (11): Boundaries, Description, Done when, Invariants, Le hub pilote les volets et le chauffage par la box Tydom, Notes, OKRs, Outcome (+3 more)

### Community 29 - "Outputs"
Cohesion: 0.10
Nodes (20): Value, Description, Value, AWSTemplateFormatVersion, Description, Value, Value, Value (+12 more)

### Community 30 - "Resources"
Cohesion: 0.10
Nodes (21): Properties, Type, DependsOn, Type, Properties, Type, Properties, Type (+13 more)

### Community 31 - "Registre"
Cohesion: 0.24
Nodes (12): Alerte, Cible, Registre, meme(), Nouveau(), TestElagage(), TestUneAlerteParCondition(), Surveiller() (+4 more)

### Community 32 - "Liaison"
Cohesion: 0.16
Nodes (5): Nouvelle(), SujetCommandes(), SujetReponses(), Liaison, Options

### Community 33 - "nouvelleMaison"
Cohesion: 0.29
Nodes (13): nouvelleMaison(), TestAnneeEntiere(), TestChangementDHeure(), TestDecalageSoiree(), TestEtePasDeRetourEnArriereScene2bLua(), TestHorlogeNonSynchronisee(), TestJourneeAussitotScene2aLua(), TestJoursDeReposJoursFeriesAPILua() (+5 more)

### Community 34 - "Properties"
Cohesion: 0.10
Nodes (20): Properties, Type, Authorizers, Cognito, IdentitySource, JwtConfiguration, Properties, Type (+12 more)

### Community 35 - "environment"
Cohesion: 0.10
Nodes (25): CI, NESTOR_IA_BIN, NESTOR_IA_BROKER, NESTOR_IA_CHIFFREMENT_CLE, NESTOR_IA_CONFIG, NESTOR_IA_DECONZ_URL, NESTOR_IA_DISTANT_AUTORITE, NESTOR_IA_DISTANT_CERTIFICAT (+17 more)

### Community 36 - "Simulateur"
Cohesion: 0.28
Nodes (7): arrondi(), borne(), Demarrer(), TestArretRepete(), appareil, Equipement, Simulateur

### Community 37 - "Calendrier"
Cohesion: 0.27
Nodes (10): lireHeure(), lirePhase(), lireSoiree(), TestPhasesDuDepot(), calendrierMaison(), fichierPhases, phaseYAML, Calendrier (+2 more)

### Community 38 - "Budget"
Cohesion: 0.11
Nodes (18): BudgetLimit, BudgetName, BudgetType, CostFilters, Properties, TimeUnit, Type, Amount (+10 more)

### Community 39 - "Properties"
Cohesion: 0.11
Nodes (18): Properties, AccessTokenValidity, AllowedOAuthFlows, AllowedOAuthFlowsUserPoolClient, AllowedOAuthScopes, CallbackURLs, ClientName, EnableTokenRevocation (+10 more)

### Community 40 - "Properties"
Cohesion: 0.11
Nodes (18): Variables, Properties, Type, LogGroup, Architectures, CodeUri, Environment, FunctionName (+10 more)

### Community 41 - "API locale du hub"
Cohesion: 0.11
Nodes (18): ADR-0005 : Jetons d'identité émis et vérifiés par le hub, Alternatives, Appairage (une fois par téléphone), Articulation avec Cognito et AWS (ADR-0004), Clé du hub, Conséquences, Contexte, Décision (+10 more)

### Community 42 - "Modèle de données"
Cohesion: 0.11
Nodes (19): Adresses, Disponibilité, Fichiers du volume de données, Groupes (`groupes.yaml`), Hors inventaire, Identifiants, Mesure de pièce, Mesures déclarées (`mesures.yaml`) (+11 more)

### Community 43 - "steps"
Cohesion: 0.23
Nodes (18): steps, steps, if, name, needs, runs-on, steps, e2e (+10 more)

### Community 44 - "Hub NestorIA"
Cohesion: 0.33
Nodes (6): Arborescence, Hors périmètre de la story 1.1, Hub NestorIA, Lancer en local, Règles de développement (toutes les stories), Tests

### Community 45 - "Config"
Cohesion: 0.19
Nodes (19): Charger(), ligne(), lire(), nomsProtocoles(), TestConfigurationsDuDepot(), TestFichierAbsent(), verifierIdentite(), chargerGroupes() (+11 more)

### Community 46 - "time.Duration"
Cohesion: 0.13
Nodes (10): attendre(), lirePeriodeFreebox(), attendreAbonnement(), Options, Reglages, SeuilsRaspberryPi, SeuilsZigbee, clientAbonnement (+2 more)

### Community 47 - "Statement"
Cohesion: 0.13
Nodes (17): Statement, Properties, Type, PolicyDocument, Statement, Version, PolicyDocument, PolicyName (+9 more)

### Community 48 - "Statut"
Cohesion: 0.12
Nodes (17): Boundaries & Constraints, Code Map, Design Notes, Implementation Notes, Intent, Plan Change Log, Review Triage Log, Tasks & Acceptance (+9 more)

### Community 49 - "Canal"
Cohesion: 0.30
Nodes (6): nouveauBanc(), TestCertificatEtReglages(), TestRestauration(), TestSauvegardeEnEchec(), TestSauvegardeQuotidienne(), banc

### Community 50 - "Type"
Cohesion: 0.16
Nodes (10): lireAdresse(), protocole(), equipement(), CapacitesDe(), TestCapacitesParType(), etatInitial(), capteur(), Protocole (+2 more)

### Community 51 - "integration/groupes_test.go"
Cohesion: 0.37
Nodes (12): attendreGroupeDisponible(), commanderGroupe(), couper(), resultats(), TestCommandeDeGroupe(), TestEtatDeGroupe(), TestLumiereCoupeeAuMur(), TestMembreEnEchec() (+4 more)

### Community 52 - "journal/robustesse_test.go"
Cohesion: 0.23
Nodes (14): Review Triage Log, finitSansSaut(), Ouvrir(), TestFichierEtRelecture(), tronquer(), actions(), ouvrir(), TestEntreeEnEchecEcriteALaFermeture() (+6 more)

### Community 53 - "Nouveau"
Cohesion: 0.24
Nodes (9): Nouveau(), pourcent(), ecrire(), releveur(), TestMesures(), TestSeuils(), Options, Releveur (+1 more)

### Community 54 - "Nouveau"
Cohesion: 0.16
Nodes (14): alerte(), majeure(), Nouveau(), nouveau(), TestAlertes(), TestLogPresence(), TestPlayer(), TestPresence() (+6 more)

### Community 55 - "jobs"
Cohesion: 0.13
Nodes (16): defaults, name, runs-on, run, jobs, cloud, qualite, tests (+8 more)

### Community 56 - "Inventaire de parité Domoticz"
Cohesion: 0.25
Nodes (12): TestJetonHorlogeEnRetard(), emetteur(), revOK(), signer(), TestEmettreRefuse(), TestEmettreVerifier(), TestJetonsRefuses(), TestRevendicationsObligatoires() (+4 more)

### Community 58 - "configurerFreebox"
Cohesion: 0.12
Nodes (16): API distante (AWS), API locale du hub, Commander, Configuration (écran technique), Entrée du journal, Erreurs, Groupes, Hors inventaire (+8 more)

### Community 59 - "Superviseur"
Cohesion: 0.10
Nodes (17): Supervision, vueMesure, vuePiece, demarrerSupervision(), meilleursLiens(), Nouveau(), prochain(), suivieDe() (+9 more)

### Community 60 - "zigbee"
Cohesion: 0.14
Nodes (13): raspberryPi, disquePct, memoirePct, processeurPct, temperatureC, sauvegarde, heureUtc, zigbee (+5 more)

### Community 61 - "Properties"
Cohesion: 0.14
Nodes (14): AllowAdminCreateUserOnly, DeletionPolicy, Properties, Type, AdminCreateUserConfig, AutoVerifiedAttributes, EnabledMfas, MfaConfiguration (+6 more)

### Community 62 - "PasswordPolicy"
Cohesion: 0.14
Nodes (14): Version, MinimumLength, RequireLowercase, RequireNumbers, RequireUppercase, PasswordPolicy, PolicyName, AssumeRolePolicyDocument (+6 more)

### Community 63 - "NestorIA : architecture cible"
Cohesion: 0.14
Nodes (14): 10. Feuille de route, 11. Thématiques à approfondir (entrées BMAD), 12. Questions ouvertes, 1. Résumé et recommandation, 2. Existant et problèmes, 3. Exigences et principes, 4. Solution cible, 5. Langages (+6 more)

### Community 64 - "env"
Cohesion: 0.15
Nodes (14): env, AWS_REGION, COURRIEL_ALERTES, DEMANDE_CERTIFICAT, EMPREINTE, FORCER, HUB, HUB_ID (+6 more)

### Community 65 - "zigbee"
Cohesion: 0.14
Nodes (13): raspberryPi, disquePct, memoirePct, processeurPct, temperatureC, sauvegarde, heureUtc, zigbee (+5 more)

### Community 66 - "Instantane"
Cohesion: 0.39
Nodes (3): Pilote, pilote, Instantane

### Community 67 - "Story 2 : piloter des groupes"
Cohesion: 0.14
Nodes (14): AD-18 — Une prise qui alimente une lumière est une `lumiere_switch` [ADOPTED], AD-19 — État calculé à la lecture, sur les équipements disponibles, AD-20 — Une commande par équipement final, toutes en même temps, AD-21 — Lumière coupée au mur : signalée, pas en échec [ADOPTED], AD-22 — `commandeId` rattache les membres au groupe, API, Commande d'un groupe, Constats dans l'existant (+6 more)

### Community 68 - "Décisions"
Cohesion: 0.15
Nodes (13): AD-32 — Une santé commune, lue par la passerelle, AD-33 — Pas d'alertes en cascade, AD-34 — Une route pour les deux cartes, le maillage en option, AD-35 — Raspberry Pi lu sans privilège, AD-36 — NAS suivi par la Freebox, AD-37 — Sauvegarde poussée par WebDAV [ADOPTED], AD-38 — Archive chiffrée, sans la clé des jetons, AD-39 — Statuts, mesures et alertes : une forme, plusieurs producteurs (+5 more)

### Community 69 - "eq"
Cohesion: 0.18
Nodes (10): Boundaries & Constraints, Design Notes, I/O & Edge-Case Matrix, Implementation Notes, Intent, Plan Change Log, Review Triage Log, Tasks & Acceptance (+2 more)

### Community 70 - "Ouvrir"
Cohesion: 0.14
Nodes (23): fichiersConfig(), optionsSauvegarde(), demarrerSurveillance(), enregistrerEtats(), etatsConserves(), TestEtatsConserves(), TestPositionMemoriseeConservee(), normaliser() (+15 more)

### Community 71 - "soleil.go"
Cohesion: 0.30
Nodes (12): lirePosition(), LirePosition(), coucher(), deg(), demiJour(), dureeDuJour(), partDeLEte(), rad() (+4 more)

### Community 72 - "Sante"
Cohesion: 0.15
Nodes (15): lireCle(), Preparer(), TestPreparerGardeLaCle(), archiver(), extraire(), plusRecente(), Restaurer(), EcrireAtomique() (+7 more)

### Community 73 - "Inconnu"
Cohesion: 0.21
Nodes (11): Pilote, AD-1 — Une passerelle, un adaptateur, Story seam contracts, Nouveau(), TestAiguillageParProtocole(), TestProtocoleSansAdaptateur(), passerelleTransitoire, Inconnu (+3 more)

### Community 74 - "demarrerPasserelles"
Cohesion: 0.13
Nodes (14): Boundaries & Constraints, Code Map, Design Notes, I/O & Edge-Case Matrix, Implementation Notes, Intent, Plan Change Log, Review Triage Log (+6 more)

### Community 75 - "story-piloter-les-vrais-equipements-zigbee-par-deconz-plan.md"
Cohesion: 0.13
Nodes (14): Boundaries & Constraints, Code Map, I/O & Edge-Case Matrix, Implementation Notes, Intent, Plan Change Log, Review Triage Log, Tasks & Acceptance (+6 more)

### Community 76 - ".lire"
Cohesion: 0.36
Nodes (5): premiereErreur(), succesDeconz(), TestCleMasquee(), client, erreurDeconz

### Community 77 - "Equipement"
Cohesion: 0.21
Nodes (15): Design Notes, deconzSeuls(), TestCommandable(), DepuisZ2M(), commande(), eq(), TestCapacitesHorsEquipementIgnorees(), TestCapteurClimatDevicesTempHumidityLua() (+7 more)

### Community 78 - "equipements"
Cohesion: 0.15
Nodes (12): endpoint, nom, uniqueid, equipements, adresse, alias, id, murale (+4 more)

### Community 79 - "NestorIA : cahier des besoins (PRD)"
Cohesion: 0.18
Nodes (11): Carte des epics, Décisions reportées et risques, Invariants, Matrice des capacités, NestorIA : cahier des besoins (PRD), Noms partagés et interfaces, OKR, Parcours (+3 more)

### Community 80 - "Les administrateurs pilotent la maison de l'extérieur, sans port ouvert"
Cohesion: 0.18
Nodes (11): Boundaries, Description, Done when, Invariants, Les administrateurs pilotent la maison de l'extérieur, sans port ouvert, Notes, OKRs, Outcome (+3 more)

### Community 81 - "story-commander-une-lumiere-a-distance-plan.md"
Cohesion: 0.10
Nodes (13): Machine, Surveillance, Boundaries & Constraints, Code Map, Implementation Notes, Intent, Tasks & Acceptance, Verification (+5 more)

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

### Community 93 - "story-fiabiliser-la-confirmation-des-commandes-deconz-plan.md"
Cohesion: 0.29
Nodes (6): configurerSauvegarde(), fermer(), lireEmpreinte(), Nouveau(), Acces, NAS

### Community 94 - "lancer"
Cohesion: 0.36
Nodes (7): chargerOuCreerCle(), Charger(), Generer(), KIDDe(), poser(), TestCleAtomique(), Cle

### Community 95 - "volet"
Cohesion: 0.36
Nodes (3): proche(), attente, volet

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

### Community 101 - "TestCoupureEtRetourDuBroker"
Cohesion: 0.48
Nodes (6): adresseLibre(), attendreQue(), demarrerBroker(), equipementReel(), TestCoupureEtRetourDuBroker(), TestEtatAnterieurSansAccuse()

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
Cohesion: 0.17
Nodes (11): deRepos(), JoursFeries(), paques(), TestJoursFeriesJoursFeriesAPILua(), Nouveau(), fichier, NAS, calendrier (+3 more)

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
Cohesion: 0.06
Nodes (45): servirJusquALArret(), enOctets(), repondre(), TestAutoriserTydom(), configuration(), lireArguments(), main(), relayer() (+37 more)

### Community 113 - "Cle"
Cohesion: 0.20
Nodes (9): Boundaries & Constraints, Code Map, I/O & Edge-Case Matrix, Implementation Notes, Intent, Plan Change Log, Review Triage Log, Verification (+1 more)

### Community 115 - "groupes"
Cohesion: 0.25
Nodes (7): groupes, alias, famille, id, membres, nom, pieceId

### Community 116 - "ecrire"
Cohesion: 0.19
Nodes (15): ecrire(), ecrireGroupes(), ecrireMesures(), TestConfigurationInvalide(), TestEmpreinte(), TestRegistreDesProtocoles(), groupe(), TestGroupesFichierObligatoire() (+7 more)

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

### Community 124 - "ADR-0003 : Signal bidirectionnel via signal-cli sur AWS"
Cohesion: 0.33
Nodes (5): ADR-0003 : Signal bidirectionnel via signal-cli sur AWS, Alternatives, Conséquences, Contexte, Décision

### Community 125 - "Piloter les volets par Tydom"
Cohesion: 0.13
Nodes (13): Description, Invariants & Boundaries, Piloter des groupes natifs, References, Requirements, Verification, Description, Invariants & Boundaries (+5 more)

### Community 126 - "ADR-0009 : Commandes distantes par message direct IoT Core"
Cohesion: 0.33
Nodes (6): ADR-0009 : Commandes distantes par message direct IoT Core, Alternatives, Conséquences, Contexte, Décision, Références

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
Cohesion: 0.15
Nodes (16): lireHoteTydom(), NormaliserIdentifiant(), aleatoire(), connecter(), lireEtats(), repondreDefi(), lancerRelais(), joindre() (+8 more)

### Community 133 - "pieces"
Cohesion: 0.33
Nodes (5): pieces, alias, id, nom, ordre

### Community 134 - "Resources"
Cohesion: 0.18
Nodes (12): Properties, Type, Type, Properties, Type, Bucket, ManagedPolicyName, PolicyDocument (+4 more)

### Community 135 - "ADR-0002 : Zigbee2MQTT, bascule en une fois sur la ConBee III"
Cohesion: 0.33
Nodes (6): ADR-0002 : Zigbee2MQTT, bascule en une fois sur la ConBee III, Alternatives, Conséquences, Contexte, Décision, Plan de migration

### Community 136 - "log/slog.Logger"
Cohesion: 0.45
Nodes (10): fauxAWS(), preparerFauxAWS(), attendreArret(), env(), fausseFreebox(), fauxDeconz(), fauxNas(), main() (+2 more)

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

### Community 142 - "ADR-0004 : Hub local + AWS comme plan de contrôle"
Cohesion: 0.40
Nodes (5): ADR-0004 : Hub local + AWS comme plan de contrôle, Alternatives, Conséquences, Contexte, Décision

### Community 143 - "Properties"
Cohesion: 0.40
Nodes (5): Properties, Type, CertificateSigningRequest, Status, CertificatHub

### Community 144 - "Properties"
Cohesion: 0.40
Nodes (5): Properties, Type, LogGroupName, RetentionInDays, Journaux

### Community 146 - "ADR-0007 : connexion native à la box Tydom, chiffrement ancien isolé dans un relais"
Cohesion: 0.40
Nodes (5): ADR-0007 : connexion native à la box Tydom, chiffrement ancien isolé dans un relais, Alternatives, Conséquences, Contexte, Décision

### Community 147 - "api/api_test.go"
Cohesion: 0.28
Nodes (8): conforme(), canal, requete(), TestCommandeConfirmee(), TestCorpsEnBase64(), TestEchecs(), TestRefusSansEnvoi(), traiter()

### Community 148 - "Generer"
Cohesion: 0.20
Nodes (10): Tasks & Acceptance, main(), Nouveau(), commander(), demarrer(), TestCommandeEtReponse(), TestHubAbsent(), TestHubMuet() (+2 more)

### Community 149 - "tydom"
Cohesion: 0.15
Nodes (13): subnet, config, internal, ipam, ipv4_address, nestor-ia, tydom, cap_drop (+5 more)

### Community 150 - "mesures"
Cohesion: 0.40
Nodes (4): mesures, cle, nom, nomFreebox

### Community 151 - "Mouvement"
Cohesion: 0.20
Nodes (9): vueResultat, Boundaries & Constraints, Code Map, Implementation Notes, Intent, Tasks & Acceptance, Verification, Vérification de conception (+1 more)

### Community 152 - "Diffuser"
Cohesion: 0.12
Nodes (18): Vérification de conception, Boundaries & Constraints, I/O & Edge-Case Matrix, Implementation Notes, Intent, Plan Change Log, Review Triage Log, Tasks & Acceptance (+10 more)

### Community 154 - "Sauvegarde"
Cohesion: 0.23
Nodes (5): Sauvegarde, echeance(), nomJour(), nomMois(), Sauvegarde

### Community 165 - "story-piloter-en-local-un-equipement-simule-plan.md"
Cohesion: 0.20
Nodes (9): Boundaries & Constraints, Code Map, Design Notes, I/O & Edge-Case Matrix, Implementation Notes, Intent, Plan Change Log, Tasks & Acceptance (+1 more)

### Community 166 - "ADR-0005 : Jetons d'identité émis et vérifiés par le hub"
Cohesion: 0.29
Nodes (7): cap_drop, command, image, networks, read_only, security_opt, nas

### Community 168 - "Hub NestorIA"
Cohesion: 0.25
Nodes (7): Connaître la phase de la journée et le mode du domicile, Description, Invariants & Boundaries, Notes, References, Requirements, Verification

### Community 169 - "TestTydomPannes"
Cohesion: 0.24
Nodes (14): TestCarteZigbee(), attendre(), mesureVaut(), presenceVaut(), simulerFreebox(), TestPresenceMesuresEtAlertes(), attendreRetour(), attendreVolet() (+6 more)

### Community 170 - "nestor-ia-tydom-tls/main_test.go"
Cohesion: 0.70
Nodes (4): goCmd(), suffixe(), TestDependances(), TestReglageDesProgrammes()

### Community 173 - "ADR-0001 : Go pour le hub et les services cloud"
Cohesion: 0.40
Nodes (5): ADR-0001 : Go pour le hub et les services cloud, Alternatives, Conséquences, Contexte, Décision

### Community 174 - "Inventaire de parité Domoticz"
Cohesion: 0.22
Nodes (8): Groupes (5), Hors équipements, Inventaire de parité Domoticz, Paramètres actuels des scénarios, Règles et scénarios à reproduire (32 scripts dzVents), Trois catégories, Équipements (22), État et supervision

### Community 175 - "Décisions"
Cohesion: 0.25
Nodes (8): AD-11 — Arrêt dans l'ordre, commandes comprises, AD-12 — Connexion MQTT : même règle que deCONZ (AD-4), AD-13 — Accusé postérieur à l'envoi, AD-14 — Journal contrôlé avant la commande [ADOPTED], AD-15 — Journal borné et réparé à l'ouverture, AD-16 — Tolérance d'horloge sur l'émission seulement, AD-17 — Clé des jetons écrite puis mise en place, Décisions

### Community 176 - "messages/messages.go"
Cohesion: 0.36
Nodes (7): succes(), SujetCommandes(), SujetReponse(), Auteur, Commande, Equipement, Reponse

### Community 177 - "Story 6 : fiabiliser le pilotage local"
Cohesion: 0.29
Nodes (7): API, Commande et arrêt, Constats dans le code livré, Déploiement, Modèle de données, Sans décision à prendre, Story 6 : fiabiliser le pilotage local

### Community 178 - "ADR-0006 : pilotage transitoire des équipements Zigbee par l'API REST de deCONZ"
Cohesion: 0.40
Nodes (5): ADR-0006 : pilotage transitoire des équipements Zigbee par l'API REST de deCONZ, Alternatives, Conséquences, Contexte, Décision

### Community 179 - "NestorIA"
Cohesion: 0.50
Nodes (4): Arborescence, Documentation, NestorIA, Nommage

## Knowledge Gaps
- **2 isolated node(s):** `github.com/vzwingma/NestorIA/composants/cloud`, `github.com/vzwingma/NestorIA/composants/hub`
  These have ≤1 connection - possible missing edges or undocumented components. (Counts symbols only; 1053 node(s) total have ≤1 connection when file, concept and rationale nodes are included.)
- **15 thin communities (<3 nodes) omitted from report** — run `graphify query` to explore isolated nodes.

## Suggested Questions
_Questions this graph is uniquely positioned to answer:_

- **Why does `Conception technique de l'epic E01 : socle du hub` connect `Conception technique de l'epic E01 : socle du hub` to `Story 2 : piloter des groupes`, `Inconnu`, `Invariants and decisions`, `Story 3 : présence, Freebox et alertes`, `Story 4 : supervision, cartes Zigbee, Raspberry Pi et NAS`, `arch-epic-socle-du-hub.md`, `Story 6 : fiabiliser le pilotage local`?**
  _High betweenness centrality (0.059) - this node is a cross-community bridge._
- **What connects `github.com/vzwingma/NestorIA/composants/cloud`, `github.com/vzwingma/NestorIA/composants/hub` to the rest of the system?**
  _2 weakly-connected nodes found - possible documentation gaps or missing edges._
- **Should `nestor-ia-hub/main.go` be split into smaller, more focused modules?**
  _Cohesion score 0.07829884184545281 - nodes in this community are weakly interconnected._
- **Why does `Conception technique de l'epic E05 : accès distant` connect `Conception technique de l'epic E05 : accès distant` to `Serveur`, `arch-epic-socle-du-hub.md`, `Diffuser`?**
  _High betweenness centrality (0.037) - this node is a cross-community bridge._
- **Should `Serveur` be split into smaller, more focused modules?**
  _Cohesion score 0.0638536221060493 - nodes in this community are weakly interconnected._
- **Why does `Story seam contracts` connect `Inconnu` to `Conception technique de l'epic E01 : socle du hub`?**
  _High betweenness centrality (0.032) - this node is a cross-community bridge._
- **Should `monter` be split into smaller, more focused modules?**
  _Cohesion score 0.13763440860215054 - nodes in this community are weakly interconnected._