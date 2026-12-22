# Graph Report - nestoria  (2026-12-22)

## Corpus Check
- 198 files · ~168,149 words
- Verdict: corpus is large enough that graph structure adds value.
- Unclassified: 54 file(s) not represented in the graph (top: .bru 39, (none) 7, .toml 5)
- WARNING: 54 of 252 files seen (21%) have no supported extractor and are missing from this graph entirely. It may look complete while representing only part of the codebase.

## Summary
- 1894 nodes · 5762 edges · 107 communities (96 shown, 11 thin omitted)
- Extraction: 84% EXTRACTED · 16% INFERRED · 0% AMBIGUOUS · INFERRED: 911 edges (avg confidence: 0.84)
- Token cost: 415,041 input · 0 output

## Graph Freshness
- Built from commit: `918a8691`
- Run `git rev-parse HEAD` and compare to check if the graph is stale.
- Run `graphify update .` after code changes (no API cost).

## Community Hubs (Navigation)
- harnais_test.go
- perimetre
- Serveur
- testing.T
- fusionner
- API locale du hub
- Journal
- Invariants and decisions
- e2e
- mesure_latence_domoticz.py
- with
- updates
- Adaptateur
- overrides
- log/slog.Logger
- eq
- Epic E01 : Le hub pilote en local des équipements simulés et la Freebox
- equipements
- Inventaire de parité Domoticz (OQ-7)
- steps
- Adaptateur
- Déploiement du hub sur le Raspberry Pi
- hub.yml
- deconz/deconz_test.go
- equipements
- E05 : Accès distant sécurisé
- time.Duration
- environment
- AGENTS.md : consignes du projet NestorIA
- commander
- publication
- Simulateur
- story-piloter-des-groupes-natifs-plan.md
- groupes
- groupes
- .Sante
- Epic E01 : Le hub pilote en local des équipements simulés et la Freebox
- servir
- tests
- pieces
- ecouterSet
- story-fiabiliser-la-confirmation-des-commandes-deconz-plan.md
- .lire
- forcer
- Registre
- story-fiabiliser-le-pilotage-local-du-hub-plan.md
- parcours.sh
- github.com/vzwingma/NestorIA/composants/hub
- moteur_test.go
- plan-1-5-corrections-revue.md
- TestCoupureEtRetourDuBroker
- Adaptateur
- story-superviser-les-equipements-la-carte-zigbee-et-le-raspberry-pi-plan.md
- story-connaitre-la-presence-et-la-connexion-par-la-freebox-plan.md
- Conception technique de l'epic E05 : accès distant
- appeler
- deconz
- sim
- services
- freebox
- tests
- Capacite
- simulateurZ2M
- mesures
- mesures
- hub
- Generer
- time.Time
- Fiabiliser la confirmation des commandes deCONZ
- Releveur
- modele.Inconnu
- Charger
- Erreur
- nouveauBanc
- Instantane
- zigbee
- zigbee
- Moniteur
- Client
- La maison suit la journée, le mode et la présence
- Le hub pilote les volets et le chauffage par la box Tydom
- story-fiabiliser-la-confirmation-des-commandes-deconz-plan.md
- phases
- phases
- arch-epic-tydom-natif.md
- Connaître la phase de la journée et le mode du domicile
- Piloter les volets par Tydom
- Epic E01 : Le hub pilote en local des équipements simulés et la Freebox
- demarrer
- demarrerSurveillance
- Les administrateurs pilotent la maison de l'extérieur, sans port ouvert
- executer
- Conception technique de l'epic E02 : Tydom natif
- nouveau
- Lire
- story-fiabiliser-le-pilotage-local-du-hub-plan.md
- EnregistrerProtocole
- Diffuser
- Commander une lumière à distance
- ADR-0009 : Commandes distantes par message direct IoT Core
- pieces
- Story seam contracts
- servirJusquALArret

## God Nodes (most connected - your core abstractions)
1. `Serveur` - 46 edges
2. `Adaptateur` - 44 edges
3. `appeler()` - 40 edges
4. `Capacite` - 35 edges
5. `Equipement` - 33 edges
6. `with` - 31 edges
7. `demarrerSurveillance()` - 30 edges
8. `Adaptateur` - 29 edges
9. `attendreDispo()` - 28 edges
10. `Etat` - 27 edges

## Surprising Connections (you probably didn't know these)
- `AD-8 — Statuts : une forme commune, compatible avec la story 1.4` --references--> `Statut`  [INFERRED]
  _bmad-output/initiative-nestor-ia/tickets/epic-scenarios-mode-presence/arch-epic-scenarios-mode-presence/arch-epic-scenarios-mode-presence.md → composants/hub/internal/modele/statut.go
- `Codebase grounding` --references--> `Statut`  [INFERRED]
  _bmad-output/initiative-nestor-ia/tickets/epic-scenarios-mode-presence/arch-epic-scenarios-mode-presence/arch-epic-scenarios-mode-presence.md → composants/hub/internal/modele/statut.go
- `Design Notes` --references--> `Valeur`  [INFERRED]
  _bmad-output/initiative-nestor-ia/tickets/epic-scenarios-mode-presence/tickets/story-connaitre-la-phase-de-la-journee-et-le-mode-du-domicile-plan.md → composants/hub/internal/etats/etats.go
- `Vérification de conception` --references--> `Diffuser()`  [INFERRED]
  _bmad-output/initiative-nestor-ia/tickets/epic-socle-du-hub/tickets/story-piloter-des-groupes-natifs-plan.md → composants/hub/internal/pilotage/groupe.go
- `Vérification de conception` --references--> `demarrerPasserelles()`  [INFERRED]
  _bmad-output/initiative-nestor-ia/plan-1-5-corrections-revue.md → composants/hub/cmd/nestor-ia-hub/main.go

## Import Cycles
- None detected.

## Hyperedges (group relationships)
- **Identité locale hors ligne du hub** — docs_architecture_adr_0005_jetons_identite_emis_par_le_hub_clé_ed25519_du_hub, docs_architecture_adr_0005_jetons_identite_emis_par_le_hub_appairage, docs_architecture_adr_0005_jetons_identite_emis_par_le_hub_jeton_d_appareil, docs_architecture_adr_0005_jetons_identite_emis_par_le_hub_registre_des_appareils, docs_architecture_adr_0005_jetons_identite_emis_par_le_hub_révocation, docs_architecture_adr_0005_jetons_identite_emis_par_le_hub_borne_basse_de_l_heure [EXTRACTED 1.00]
- **Pilotage deCONZ derrière une interface de passerelle** — bmad_output_initiative_nestor_ia_tickets_epic_socle_du_hub_arch_epic_socle_du_hub_arch_epic_socle_du_hub_ad_1, bmad_output_initiative_nestor_ia_tickets_epic_socle_du_hub_arch_epic_socle_du_hub_arch_epic_socle_du_hub_ad_3, bmad_output_initiative_nestor_ia_tickets_epic_socle_du_hub_arch_epic_socle_du_hub_arch_epic_socle_du_hub_ad_4, bmad_output_initiative_nestor_ia_tickets_epic_socle_du_hub_arch_epic_socle_du_hub_arch_epic_socle_du_hub_ad_10, api_pilote, pilotage_multi, deconz_adaptateur [EXTRACTED 1.00]
- **Transition Zigbee de deCONZ vers Zigbee2MQTT** — docs_architecture_adr_0006_deconz_transitoire_deconz, docs_architecture_adr_0006_deconz_transitoire_adaptateur_deconz, docs_architecture_adr_0002_zigbee2mqtt_bascule_unique_bascule_unique, docs_architecture_adr_0002_zigbee2mqtt_bascule_unique_zigbee2mqtt, docs_architecture_adr_0002_zigbee2mqtt_bascule_unique_retour_arrière_deconz, docs_architecture_adr_0002_zigbee2mqtt_bascule_unique_conbee_iii [EXTRACTED 1.00]
- **Transition Zigbee : deCONZ, bascule Zigbee2MQTT et repli** — bmad_output_initiative_nestor_ia_prd_nestor_ia_prd_nestor_ia_oq_9, bmad_output_initiative_nestor_ia_prd_nestor_ia_prd_nestor_ia_e04, bmad_output_initiative_nestor_ia_prd_nestor_ia_prd_nestor_ia_deconz, bmad_output_initiative_nestor_ia_prd_nestor_ia_prd_nestor_ia_zigbee2mqtt, bmad_output_initiative_nestor_ia_tickets_epic_socle_du_hub_tickets_story_piloter_les_vrais_equipements_zigbee_par_deconz [EXTRACTED 1.00]
- **Garde-fous de l'IA** — bmad_output_initiative_nestor_ia_prd_nestor_ia_prd_nestor_ia_inv_4, bmad_output_initiative_nestor_ia_prd_nestor_ia_prd_nestor_ia_inv_5, bmad_output_initiative_nestor_ia_prd_nestor_ia_prd_nestor_ia_inv_11, bmad_output_initiative_nestor_ia_prd_nestor_ia_prd_nestor_ia_e09, bmad_output_initiative_nestor_ia_prd_nestor_ia_prd_nestor_ia_e10 [INFERRED 0.85]

## Communities (107 total, 11 thin omitted)

### Community 0 - "harnais_test.go"
Cohesion: 0.07
Nodes (15): cleRecu, demandeValeur, premiereErreur(), TestValiderAdresse(), estDeconz(), TestIsolation(), ValiderAdresse(), fichierEquipements (+7 more)

### Community 1 - "perimetre"
Cohesion: 0.33
Nodes (6): perimetre, publier, if, name, outputs, runs-on

### Community 2 - "Serveur"
Cohesion: 0.06
Nodes (39): demandeCommande, Machine, Route, Serveur, Supervision, Surveillance, vueGroupe, vueMesure (+31 more)

### Community 3 - "testing.T"
Cohesion: 0.08
Nodes (43): Pilote, Implementation Notes, ecrire(), ecrireGroupes(), ecrireMesures(), TestConfigurationInvalide(), TestEmpreinte(), TestFichierAbsent() (+35 more)

### Community 4 - "fusionner"
Cohesion: 0.06
Nodes (36): BRANCHE, GH_TOKEN, PR, SHA, concurrency, if, name, permissions (+28 more)

### Community 5 - "API locale du hub"
Cohesion: 0.12
Nodes (18): AGENTS.md : consignes du projet NestorIA, Méthode BMAD, CLAUDE.md : règles Graphify, Graphify, Adaptateur Zigbee2MQTT, Faux deCONZ, Simulateur Zigbee2MQTT, Clé ConBee III (+10 more)

### Community 6 - "Journal"
Cohesion: 0.20
Nodes (16): finitSansSaut(), Ouvrir(), TestFichierEtRelecture(), tronquer(), actions(), ouvrir(), TestEntreeEnEchecEcriteALaFermeture(), TestEntreeEnEchecReecrite() (+8 more)

### Community 7 - "Invariants and decisions"
Cohesion: 0.17
Nodes (12): AD-10 — Supervision commune, dans les deux ordres de build, AD-11 — Box traitée comme non sûre, AD-1 — Adaptateur natif, essayé d'abord sur la vraie box, AD-2 — Chiffrement ancien enfermé dans un relais, AD-3 — Box en lecture et position seulement, AD-4 — Accès saisi une fois, chiffré, AD-5 — Réponse dès que la box accepte, AD-6 — Fin du mouvement (+4 more)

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

### Community 12 - "Adaptateur"
Cohesion: 0.12
Nodes (15): adresseDe(), heureDeconz(), rattachee(), satisfait(), TestRattachement(), copie(), numero(), MemeValeur() (+7 more)

### Community 13 - "overrides"
Cohesion: 0.07
Nodes (21): @playwright/test, @usebruno/cli, description, devDependencies, @playwright/test@1.66.1, @usebruno/cli@4.4.0, name, overrides (+13 more)

### Community 14 - "log/slog.Logger"
Cohesion: 0.18
Nodes (14): Vérification de conception, Vérification de conception, demarrerPasserelles(), Nouveau(), TestRestaurer(), demarrerDeconz(), demarrerSupervision(), Nouveau() (+6 more)

### Community 15 - "eq"
Cohesion: 0.16
Nodes (21): depuisDeconz(), joignable(), TestConversions(), versNiveau(), equipement(), CapacitesDe(), TestCapacitesParType(), TestCommandable() (+13 more)

### Community 16 - "Epic E01 : Le hub pilote en local des équipements simulés et la Freebox"
Cohesion: 0.11
Nodes (19): Go, signal-cli, AWS IoT Core, Cognito, Hub local, Plan de contrôle AWS, Appairage d'un téléphone, Clé Ed25519 du hub (+11 more)

### Community 17 - "equipements"
Cohesion: 0.16
Nodes (13): uniqueid, equipements, adresse, alias, id, murale, nom, pieceId (+5 more)

### Community 18 - "Inventaire de parité Domoticz (OQ-7)"
Cohesion: 0.11
Nodes (19): Inventaire de parité Domoticz (OQ-7), Script dzVents Zigbee_health, Script dzVents Zigbee_map, Alerte, CAP-5 : Supervision, Domoticz (existant), E12 : Exploitation et arrêt de Domoticz, Freebox OS (+11 more)

### Community 19 - "steps"
Cohesion: 0.21
Nodes (17): steps, FORCER, HUB, NESTOR_IA_BIN_TESTS, PILE, SONAR_TOKEN, steps, steps (+9 more)

### Community 20 - "Adaptateur"
Cohesion: 0.23
Nodes (5): Adaptateur, attente, identiteLumiere, incertitude, preuveReprise

### Community 21 - "Déploiement du hub sur le Raspberry Pi"
Cohesion: 0.08
Nodes (31): NESTOR_IA_CHIFFREMENT_CLE, NESTOR_IA_DECONZ_CLE, NESTOR_IA_DECONZ_URL, NESTOR_IA_FREEBOX_URL, NESTOR_IA_HUB_ID, NESTOR_IA_POS_LONG_LAT, NESTOR_IA_TELEPHONES, cap_drop (+23 more)

### Community 22 - "hub.yml"
Cohesion: 0.14
Nodes (13): concurrency, cancel-in-progress, group, env, CHEMINS_PUBLICATION, IMAGE_HUB, jobs, qualite (+5 more)

### Community 23 - "deconz/deconz_test.go"
Cohesion: 0.12
Nodes (47): attendre(), commanderEnFond(), connecter(), demarrer(), demarrerSur(), evenementLumiere(), non(), oui() (+39 more)

### Community 24 - "equipements"
Cohesion: 0.17
Nodes (11): nom, uniqueid, equipements, adresse, alias, id, murale, nom (+3 more)

### Community 25 - "E05 : Accès distant sécurisé"
Cohesion: 0.12
Nodes (25): CAP-10 : Messagerie Signal, CAP-11 : Exploitation, CAP-3 : Présence et mode, CAP-4 : Scénarios et règles, CAP-6 : Accès distant et identités, CAP-7 : Application, CAP-8 : Historique et énergie, CAP-9 : Assistant IA (+17 more)

### Community 26 - "time.Duration"
Cohesion: 0.16
Nodes (8): Pilote, attendreAbonnement(), Reglages, SeuilsZigbee, Options, clientAbonnement, jetonAbonnement, Options

### Community 27 - "environment"
Cohesion: 0.16
Nodes (16): CI, NESTOR_IA_BIN, NESTOR_IA_BROKER, NESTOR_IA_CHIFFREMENT_CLE, NESTOR_IA_CONFIG, NESTOR_IA_DECONZ_URL, NESTOR_IA_DONNEES, NESTOR_IA_FREEBOX_PERIODE (+8 more)

### Community 28 - "AGENTS.md : consignes du projet NestorIA"
Cohesion: 0.29
Nodes (6): configs, mosquitto, content, internal, networks, nestor-ia

### Community 29 - "commander"
Cohesion: 0.23
Nodes (21): Code Map, commander(), etatDe(), TestCommandeRemplacee(), TestNiveauMemorise(), attendrePutDeconz(), controlerDeconz(), journalDeconz() (+13 more)

### Community 30 - "publication"
Cohesion: 0.22
Nodes (9): publication, permissions, contents, id-token, if, name, needs, permissions (+1 more)

### Community 31 - "Simulateur"
Cohesion: 0.24
Nodes (9): arrondi(), borne(), Demarrer(), etatInitial(), capteur(), Type, appareil, Equipement (+1 more)

### Community 33 - "story-piloter-des-groupes-natifs-plan.md"
Cohesion: 0.20
Nodes (9): Boundaries & Constraints, I/O & Edge-Case Matrix, Implementation Notes, Intent, Plan Change Log, Review Triage Log, Tasks & Acceptance, Verification (+1 more)

### Community 34 - "groupes"
Cohesion: 0.25
Nodes (7): groupes, alias, famille, id, membres, nom, pieceId

### Community 35 - "groupes"
Cohesion: 0.25
Nodes (7): groupes, alias, famille, id, membres, nom, pieceId

### Community 36 - ".Sante"
Cohesion: 0.18
Nodes (10): ignoree(), surveiller(), maillage(), ressource, Lien, Maillage, Noeud, Sante (+2 more)

### Community 37 - "Epic E01 : Le hub pilote en local des équipements simulés et la Freebox"
Cohesion: 0.11
Nodes (23): Script dzVents global_data.lua, deCONZ, Mesure de pièce, OQ-9 : Retour arrière de la bascule Zigbee par deCONZ, Conception technique de l'epic E01 : socle du hub, Exigences : équipements Zigbee réels par deCONZ (E01-REQ-35, 36, 38, 39, 51, 52), Story 5 : Piloter les vrais équipements Zigbee par deCONZ, Plan de build de la story 5 : équipements Zigbee par deCONZ (+15 more)

### Community 38 - "servir"
Cohesion: 0.20
Nodes (16): Code Map, drapeaux(), emettreJeton(), env(), lancer(), servir(), autoriserFreebox(), configurerFreebox() (+8 more)

### Community 39 - "tests"
Cohesion: 0.33
Nodes (6): run, tests, working-directory, defaults, name, runs-on

### Community 40 - "pieces"
Cohesion: 0.33
Nodes (5): pieces, alias, id, nom, ordre

### Community 41 - "ecouterSet"
Cohesion: 0.17
Nodes (14): Review Triage Log, TestAide(), TestCapaciteAbsente(), commanderDeconzEnFond(), appelerBrut(), ecouterSet(), verifierContrat(), choisir() (+6 more)

### Community 42 - "story-fiabiliser-la-confirmation-des-commandes-deconz-plan.md"
Cohesion: 0.08
Nodes (24): AD-1 — La phase se calcule, AD-2 — Un cycle avance, il ne recule pas, AD-3 — Jours fériés calculés, sans internet, AD-4 — Coucher du soleil calculé dans le hub, AD-5 — Pas de phase sans horloge sûre, AD-6 — Le mode et l'Été sont deux valeurs indépendantes, changées par un administrateur, AD-7 — Un paquet `phases`, sans lien vers le pilotage, AD-8 — Statuts : une forme commune, compatible avec la story 1.4 (+16 more)

### Community 44 - "forcer"
Cohesion: 0.20
Nodes (10): default, description, type, forcer, on, pull_request, push, workflow_dispatch (+2 more)

### Community 45 - "Registre"
Cohesion: 0.29
Nodes (10): Alerte, Cible, Registre, meme(), Nouveau(), TestElagage(), TestUneAlerteParCondition(), Surveiller() (+2 more)

### Community 46 - "story-fiabiliser-le-pilotage-local-du-hub-plan.md"
Cohesion: 0.16
Nodes (10): TestJetonHorlogeEnRetard(), emetteur(), revOK(), signer(), TestEmettreRefuse(), TestEmettreVerifier(), TestJetonsRefuses(), TestRevendicationsObligatoires() (+2 more)

### Community 49 - "moteur_test.go"
Cohesion: 0.06
Nodes (54): Boundaries & Constraints, Code Map, Design Notes, Implementation Notes, Intent, Plan Change Log, Review Triage Log, Tasks & Acceptance (+46 more)

### Community 50 - "plan-1-5-corrections-revue.md"
Cohesion: 0.18
Nodes (10): Boundaries & Constraints, Code Map, Design Notes, I/O & Edge-Case Matrix, Implementation Notes, Intent, Plan Change Log, Review Triage Log (+2 more)

### Community 51 - "TestCoupureEtRetourDuBroker"
Cohesion: 0.39
Nodes (6): adresseLibre(), attendreQue(), demarrerBroker(), equipementReel(), TestCoupureEtRetourDuBroker(), TestEtatAnterieurSansAccuse()

### Community 52 - "Adaptateur"
Cohesion: 0.19
Nodes (10): TestAbonnementNonConfirme(), TestAccusePosterieurALEnvoi(), TestPerteSignaleeApresReconnexion(), TestRestaurer(), copie(), lireDispo(), Nouveau(), nouvelAdaptateur() (+2 more)

### Community 53 - "story-superviser-les-equipements-la-carte-zigbee-et-le-raspberry-pi-plan.md"
Cohesion: 0.29
Nodes (6): Boundaries & Constraints, Code Map, Intent, Tasks & Acceptance, Verification, Étapes humaines

### Community 54 - "story-connaitre-la-presence-et-la-connexion-par-la-freebox-plan.md"
Cohesion: 0.18
Nodes (10): Boundaries & Constraints, Code Map, I/O & Edge-Case Matrix, Implementation Notes, Intent, Plan Change Log, Review Triage Log, Tasks & Acceptance (+2 more)

### Community 55 - "Conception technique de l'epic E05 : accès distant"
Cohesion: 0.07
Nodes (29): AD-10 — Dépense bornée, AD-11 — Liaison suivie comme une mesure, AD-1 — Message direct, jamais mis en attente, AD-2 — La fonction attend la réponse elle-même, AD-3 — Une commande vit 4 secondes, AD-4 — Un seul chemin de commande dans le hub, AD-5 — Le hub décide de ce qui est permis à distance, AD-6 — Comptes Cognito, Google ensuite, même identité (+21 more)

### Community 56 - "appeler"
Cohesion: 0.18
Nodes (26): attendreMesureMQTT(), mesuresParPiece(), signer(), TestAllumerLumiere(), TestCapteurOuverture(), TestEquipementInjoignable(), TestJournalDesCommandes(), TestLireConfiguration() (+18 more)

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

### Community 62 - "Capacite"
Cohesion: 0.26
Nodes (9): vueEquipement, versDeconz(), versLuminosite(), piloteLent, piloteTemoin, Capacite, definition, Etat (+1 more)

### Community 63 - "simulateurZ2M"
Cohesion: 0.33
Nodes (7): attendreArret(), env(), fausseFreebox(), fauxDeconz(), main(), simulateurZ2M(), TestArretRepete()

### Community 64 - "mesures"
Cohesion: 0.40
Nodes (4): mesures, cle, nom, nomFreebox

### Community 65 - "mesures"
Cohesion: 0.40
Nodes (4): mesures, cle, nom, nomFreebox

### Community 66 - "hub"
Cohesion: 0.50
Nodes (4): depends_on, image, ports, hub

### Community 67 - "Generer"
Cohesion: 0.34
Nodes (13): attendreGroupeDisponible(), commanderGroupe(), couper(), resultats(), TestCommandeDeGroupe(), TestEtatDeGroupe(), TestLumiereCoupeeAuMur(), TestMembreEnEchec() (+5 more)

### Community 68 - "time.Time"
Cohesion: 0.14
Nodes (14): deRepos(), JoursFeries(), paques(), TestJoursFeriesJoursFeriesAPILua(), meilleursLiens(), prochain(), Valeur, cycle (+6 more)

### Community 69 - "Fiabiliser la confirmation des commandes deCONZ"
Cohesion: 0.25
Nodes (7): Description, Fiabiliser la confirmation des commandes deCONZ, Invariants & Boundaries, Notes, References, Requirements, Verification

### Community 70 - "Releveur"
Cohesion: 0.15
Nodes (14): Vérification de conception, Nouveau(), pourcent(), ecrire(), ouvertes(), releveur(), TestMesures(), TestSeuils() (+6 more)

### Community 72 - "Charger"
Cohesion: 0.19
Nodes (19): Charger(), ligne(), lire(), lireAdresse(), nomsProtocoles(), protocole(), TestConfigurationsDuDepot(), verifierIdentite() (+11 more)

### Community 74 - "nouveauBanc"
Cohesion: 0.28
Nodes (12): Nouveau(), nouveauBanc(), TestBouton(), TestCapteurInjoignableZigbeeHealthLua(), TestCapteurMuet(), TestDemandeDeReleve(), TestLumiereHorsReseau(), TestMaillageEtLienFaible() (+4 more)

### Community 76 - "zigbee"
Cohesion: 0.14
Nodes (13): raspberryPi, disquePct, memoirePct, processeurPct, temperatureC, sauvegarde, heureUtc, zigbee (+5 more)

### Community 77 - "zigbee"
Cohesion: 0.14
Nodes (13): raspberryPi, disquePct, memoirePct, processeurPct, temperatureC, sauvegarde, heureUtc, zigbee (+5 more)

### Community 78 - "Moniteur"
Cohesion: 0.17
Nodes (11): demarrerSurveillance(), Source, instant(), majeure(), Nouveau(), TestLogPresence(), Releve, Station (+3 more)

### Community 79 - "Client"
Cohesion: 0.15
Nodes (8): code(), Nouveau(), TestAutorisationEtReleve(), TestCertificats(), ValiderURL(), source, Acces, Client

### Community 80 - "La maison suit la journée, le mode et la présence"
Cohesion: 0.18
Nodes (11): Boundaries, Description, Done when, Invariants, La maison suit la journée, le mode et la présence, Notes, OKRs, Outcome (+3 more)

### Community 81 - "Le hub pilote les volets et le chauffage par la box Tydom"
Cohesion: 0.18
Nodes (11): Boundaries, Description, Done when, Invariants, Le hub pilote les volets et le chauffage par la box Tydom, Notes, OKRs, Outcome (+3 more)

### Community 82 - "story-fiabiliser-la-confirmation-des-commandes-deconz-plan.md"
Cohesion: 0.14
Nodes (13): Boundaries & Constraints, Design Notes, I/O & Edge-Case Matrix, Implementation Notes, Intent, Plan Change Log, Review Triage Log, Tasks & Acceptance (+5 more)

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

### Community 88 - "Epic E01 : Le hub pilote en local des équipements simulés et la Freebox"
Cohesion: 0.11
Nodes (34): Travaux reportés (deferred-work), Initiative : NestorIA remplace Domoticz sans regret, Mémoire de l'initiative NestorIA (.memlog), NestorIA : cahier des besoins (PRD), Box Tydom (Delta Dore), CAP-1 : Modèle d'équipement et groupes, CAP-2 : Intégrations locales, E02 : Tydom natif (+26 more)

### Community 91 - "demarrer"
Cohesion: 0.21
Nodes (12): chargerOuCreerCle(), demarrer(), envOu(), operationsNonCouvertes(), portLibre(), TestMain(), Charger(), Generer() (+4 more)

### Community 92 - "demarrerSurveillance"
Cohesion: 0.27
Nodes (12): demarrerSurveillance(), enregistrerEtats(), etatsConserves(), TestEtatsConserves(), normaliser(), Ouvrir(), TestFichierIllisible(), TestRelecture() (+4 more)

### Community 93 - "Les administrateurs pilotent la maison de l'extérieur, sans port ouvert"
Cohesion: 0.18
Nodes (11): Boundaries, Description, Done when, Invariants, Les administrateurs pilotent la maison de l'extérieur, sans port ouvert, Notes, OKRs, Outcome (+3 more)

### Community 94 - "executer"
Cohesion: 0.25
Nodes (11): executer(), adresseLibre(), configuration(), ecrireConfiguration(), phasesTest(), TestArretPendantUneCommande(), TestDelaiAccuseInvalide(), TestDemarrageDeconzSansMQTT() (+3 more)

### Community 95 - "Conception technique de l'epic E02 : Tydom natif"
Cohesion: 0.20
Nodes (10): Assumptions, Component and state flows, Conception technique de l'epic E02 : Tydom natif, Context and inherited spine, Data schema and migrations, Open questions, Recette, Spine impact and deferred (+2 more)

### Community 96 - "nouveau"
Cohesion: 0.44
Nodes (6): nouveau(), TestAlertes(), TestPlayer(), TestPresence(), TestRedemarrage(), banc

### Community 97 - "Lire"
Cohesion: 0.29
Nodes (6): EcrireAtomique(), Generer(), Lire(), TestChiffrement(), TestCleInvalide(), Cle

### Community 98 - "story-fiabiliser-le-pilotage-local-du-hub-plan.md"
Cohesion: 0.22
Nodes (8): Boundaries & Constraints, I/O & Edge-Case Matrix, Implementation Notes, Intent, Plan Change Log, Tasks & Acceptance, Verification, Vérification de conception

### Community 99 - "EnregistrerProtocole"
Cohesion: 0.25
Nodes (8): enregistrerProtocoles(), main(), TestMain(), EnregistrerProtocole(), TestMain(), TestRegistreDesProtocoles(), TestInventaireReel(), init()

### Community 100 - "Diffuser"
Cohesion: 0.32
Nodes (8): Vérification de conception, Codebase grounding, Diffuser(), Ordres(), TestOrdres(), Commandeur, Ordre, Resultat

### Community 101 - "Commander une lumière à distance"
Cohesion: 0.25
Nodes (7): Commander une lumière à distance, Description, Invariants & Boundaries, Notes, References, Requirements, Verification

### Community 102 - "ADR-0009 : Commandes distantes par message direct IoT Core"
Cohesion: 0.33
Nodes (6): ADR-0009 : Commandes distantes par message direct IoT Core, Alternatives, Conséquences, Contexte, Décision, Références

### Community 103 - "pieces"
Cohesion: 0.40
Nodes (5): pieces, alias, id, nom, ordre

### Community 104 - "Story seam contracts"
Cohesion: 0.50
Nodes (4): API locale, Commande en ligne, Story seam contracts, Échanges avec la box

## Knowledge Gaps
- **7 isolated node(s):** `github.com/vzwingma/NestorIA/composants/hub`, `OQ-10 : Identité hors ligne`, `Rust (alternative écartée)`, `CallMeBot (écarté)`, `Home Assistant + couche maison (écarté)` (+2 more)
  These have ≤1 connection - possible missing edges or undocumented components. (Counts symbols only; 519 node(s) total have ≤1 connection when file, concept and rationale nodes are included.)
- **11 thin communities (<3 nodes) omitted from report** — run `graphify query` to explore isolated nodes.

## Suggested Questions
_Questions this graph is uniquely positioned to answer:_

- **Why does `Conception technique de l'epic E01 : socle du hub` connect `Epic E01 : Le hub pilote en local des équipements simulés et la Freebox` to `harnais_test.go`, `Inventaire de parité Domoticz (OQ-7)`, `Déploiement du hub sur le Raspberry Pi`, `E05 : Accès distant sécurisé`, `simulateurZ2M`, `modele.Inconnu`, `arch-epic-tydom-natif.md`, `Epic E01 : Le hub pilote en local des équipements simulés et la Freebox`?**
  _High betweenness centrality (0.113) - this node is a cross-community bridge._
- **What connects `github.com/vzwingma/NestorIA/composants/hub`, `OQ-10 : Identité hors ligne`, `Rust (alternative écartée)` to the rest of the system?**
  _7 weakly-connected nodes found - possible documentation gaps or missing edges._
- **Should `harnais_test.go` be split into smaller, more focused modules?**
  _Cohesion score 0.07268456801879007 - nodes in this community are weakly interconnected._
- **Why does `Plan de build de la story 5 : équipements Zigbee par deCONZ` connect `Epic E01 : Le hub pilote en local des équipements simulés et la Freebox` to `harnais_test.go`, `eq`, `Déploiement du hub sur le Raspberry Pi`, `AGENTS.md : consignes du projet NestorIA`?**
  _High betweenness centrality (0.078) - this node is a cross-community bridge._
- **Should `Serveur` be split into smaller, more focused modules?**
  _Cohesion score 0.06415841584158416 - nodes in this community are weakly interconnected._
- **Why does `Déploiement du hub sur le Raspberry Pi` connect `Déploiement du hub sur le Raspberry Pi` to `harnais_test.go`, `API locale du hub`, `equipements`, `Epic E01 : Le hub pilote en local des équipements simulés et la Freebox`, `story-fiabiliser-la-confirmation-des-commandes-deconz-plan.md`, `Epic E01 : Le hub pilote en local des équipements simulés et la Freebox`?**
  _High betweenness centrality (0.050) - this node is a cross-community bridge._
- **Should `testing.T` be split into smaller, more focused modules?**
  _Cohesion score 0.08484848484848485 - nodes in this community are weakly interconnected._