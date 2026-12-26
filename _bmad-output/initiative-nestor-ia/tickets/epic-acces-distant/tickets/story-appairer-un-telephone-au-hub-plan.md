---
title: 'Appairer un téléphone au hub, en local et en HTTPS (étape 1 : hub)'
type: feature
ticket: '4'
created: '2026-12-26'
status: built
baseline_revision: '163285d'
route: full
route_source: auto
risk: high
review: quick
review_source: pinned
lenses_ran: [quick, ecart-conception]
review_loop_iteration: 0
context:
  - _bmad-output/initiative-nestor-ia/tickets/epic-acces-distant/arch-epic-acces-distant/arch-epic-acces-distant.md
  - docs/architecture/adr/0023-appairage-par-code-et-comptes-associes-sur-le-hub.md
---

<frozen-after-approval reason="human-owned intent — do not modify unless human renegotiates">

## Intent

**Traces:** E05-REQ-26, E05-REQ-27, E05-REQ-28, E05-REQ-29, E05-REQ-30, E05-REQ-31, E05-REQ-41, E05-REQ-50, E05-REQ-51, E05-REQ-52, E05-REQ-54, INV-1, INV-3, INV-6

**Problem:** un téléphone n'a qu'un accès provisoire en HTTP, que le hub ne sait ni lister, ni renouveler.

**Approach:** étape 1 de la conception validée (AD-50 à AD-54, AD-56, AD-57) : HTTPS sur 8443 avec une autorité propre à la maison, registre des appareils, code d'appairage, échange et renouvellement.

## Boundaries & Constraints

**Always:** INV-1, INV-3, INV-6 ; une route = OpenAPI + Bruno + test d'intégration + Playwright ; aucun code, jeton ni clé au journal ou dans les logs (seul le certificat public de l'autorité y est écrit).

**Never:** association Google, `comptes.json`, `compte_sans_profil`, portier, AWS (étape 2) ; écrans et APK (E06 story 4) ; révocation et alerte de rejeu (story 5) ; retrait du port 8080 ou des jetons `appareil` (AD-54).

## I/O & Edge-Case Matrix

| ID | Scenario | Input / State | Expected Output / Behavior | Error Handling |
|----|----------|--------------|---------------------------|----------------|
| E05-REQ-26, 41 | Code pour soi puis échange | `POST /appareils` sans `profilId`, puis échange en HTTPS | jeton `telephone` du même profil ; liste `attendu` puis `relie` | — |
| E05-REQ-28 | Code rejoué, périmé, falsifié, d'un autre type | échange | aucun jeton | 401 `code_invalide` |
| E05-REQ-50 | Code pour autrui par un `utilisateur` | `profilId` d'un autre | refus | 403 `role_insuffisant` |
| E05-REQ-51 | Jeton `telephone` ou échange en HTTP | port 8080 | rien d'exécuté | 403 `https_obligatoire` |
| E05-REQ-31 | Horloge non synchronisée | code, échange, renouvellement | refus ; un jeton existant marche | 503 `horloge_non_synchronisee` |
| E05-REQ-30 | Renouvellement | 29 j restants / 31 j | nouveau jeton / 204 | — |
| E05-REQ-52 | Réponse perdue | ancien jeton réutilisé | accepté ; nouveau renouvellement possible | après 1er usage du nouveau + 1 min : 401, journal |
| E05-REQ-54 | Liste | chaque rôle | administrateur seul ; ni code ni jeton | 403 |
| E05-REQ-29 | TLS | avec l'autorité / sans ; certificat à 29 j | accepté / refusé ; renouvelé sans redémarrage | — |
| AD-50 | Échange ou renouvellement à distance | canal AWS | refus | 403 `hors_perimetre_distant` |
| AD-51 | `appareils.json` illisible | démarrage | mis de côté, jetons `telephone` refusés | log ERROR |
| AD-53 | Sans clé de chiffrement ou sans adresse | démarrage | pas de HTTPS, le reste marche | log WARN |
| — | 21e appareil | 20 en cours | refus | 409 `trop_d_appareils` |

</frozen-after-approval>

## Code Map

- `composants/hub/internal/jeton/jeton.go` -- types `appairage` et `telephone` ; réutiliser `signer` et `VerifierType` (heure sûre par copie de l'émetteur avec `Maintenant`).
- `composants/hub/internal/invites/invites.go` -- modèle du registre (mutex, `secrets.EcrireAtomique`, `horloge.Synchronisee`, fichier illisible mis de côté).
- `composants/hub/internal/api/{api.go,invites.go,distant.go,openapi.yaml}` -- table `Routes`, `authentifier`, `reserver`, `lireCorps`, `refus`, journal.
- `composants/hub/cmd/nestor-ia-hub/{main.go,qr.go}` -- `servir`, `jeton emettre`, `afficherQR` (préfixe `nestor-ia:2:`).
- `composants/hub/internal/secrets` -- `Cle.Ecrire`/`Dechiffrer` pour `autorite.cle`.
- `composants/hub/internal/sauvegarde/archive.go` -- `fichiersDonnees` : ajouter `autorite.cle`, jamais `appareils.json`.
- `composants/hub/internal/integration` -- harnais interne et externe ; `contrat_test.go` impose OpenAPI et Bruno.
- `deploy/pi/docker-compose.yml`, `docker-compose.e2e.yml` -- port 8443 ; le réseau e2e passe en `192.168.77.0/24` (l'autorité ne signe que `192.168.0.0/16`).
- `config/profils.yaml`, `tests/config/profils.yaml` -- profil `tablette` (AD-56).

## Tasks & Acceptance

**Execution:**
- [x] `internal/https/` -- autorité P-256 10 ans à noms contraints, certificat de service 1 an renouvelé à 30 j, `autorite.pem` public -- AD-53
- [x] `internal/jeton/jeton.go` -- émission et vérification des types `appairage` et `telephone` -- AD-50, AD-51
- [x] `internal/appareils/` -- registre, code, échange, contrôle de génération, renouvellement, `heure.json` -- AD-50 à AD-52
- [x] `internal/api/appareils.go`, `api.go`, `openapi.yaml` -- routes `profils`, `appareils`, `echange`, `moi/jeton`, HTTPS exigé, journal -- AD-57
- [x] `cmd/nestor-ia-hub/` -- écoute HTTPS, `NESTOR_IA_HTTPS_ADRESSE`/`_ECOUTE`, `appareil inviter --profil --qr`
- [x] `sauvegarde`, `deploy/pi`, `Dockerfile`, `config/profils.yaml` -- sauvegarde, port, variable, profil tablette
- [x] tests unitaires et d'intégration, `tests/bruno`, `tests/playwright` -- matrice ci-dessus
- [ ] `docs/hub/{api,modele-donnees}.md`, `docs/exploitation/deploiement.md`, `docs/architecture/architecture.md` §7, diagrammes `.archify`, wiki

**Acceptance Criteria:**
- E05-REQ-27: WHEN internet est coupé, the system shall délivrer un jeton en HTTPS contre un code du Pi et exécuter une commande de lumière.

## Implementation Notes

- 2026-12-26 : « Construit » (VinZ & Caro) sur une conception validée ; plan pris comme approuvé, sans nouveau point d'arrêt. Étape 1 seule dans cette PR.

## Plan Change Log

## Review Triage Log

Passe 1 (lentilles quick et ecart-conception) : 0 haut, 5 moyens, 3 bas, 1 faux. Correctifs appliqués, tests verts.

| Constat | Verdict | Suite |
| --- | --- | --- |
| Parcours Playwright sans profils, liste, création, renouvellement | bas | corrigé |
| Pas de WARN sans adresse HTTPS | bas | corrigé |
| Code du Pi non journalisé | moyen | ligne `appareil_code` écrite à l'échange ; un code jamais échangé n'en laisse pas (la commande n'écrit pas dans le journal du hub en service) |
| Refus d'un téléphone sans personne ni appareil | moyen | corrigé |
| `finLe` avancée avant réception du nouveau jeton | moyen | corrigé (`finEmise`) |
| Tests d'intégration E05-REQ-31 et 41 absents | moyen | ajoutés ; AD-50 à distance : faux, `TestRouteFermeeADistance` couvre toutes les routes fermées |
| Un serveur en échec ne laisse pas l'autre finir | moyen | corrigé |
| Fichiers Archify non suivis | faux | hors du diff, non versionnés |
| Révision du diagramme non mise à jour | bas | commit suivant |

## Design Notes

- Jeton `telephone` : plafond de rôle `admin`, le profil décide (ADR-0021).
- Certificat de service gardé en mémoire, refait à chaque démarrage : seule l'autorité est persistée (clé et certificat, chiffrés).
- Générations : admises = remise, courante, et précédente pendant 1 min après le premier usage de la suivante.
- « À vérifier » Android (autorité privée sur une IP) : l'APK d'essai suit le hub, faute de téléphone joignable avant lui ; repli prévu par la conception sans changement du hub.

## Vérification de conception

- `code-analysis check` contre `architecture-hub` : 0 erreur, 0 arête non déclarée ; 7 modules non cartographiés avant comme après.
- `appareils` et `https` déclarés au diagramme, et l'entité `appareil` à `erd-modele`, comme le prévoit la conception validée (« à déclarer après validation »).
- Pages HTML non régénérées : la mise en page du diagramme du hub échouait déjà avant cette story.

## Verification

**Commands:**
- `cd composants/hub && go test ./...` -- expected: vert
- `go run ./cmd/nestor-ia-hub config verifier --config ../../config` -- expected: configuration valide
- CI de la PR (pile sans internet et SonarQube) -- expected: verte
