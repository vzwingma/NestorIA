---
title: 'Superviser les équipements, la carte Zigbee et le Raspberry Pi'
type: feature
ticket: '4'
created: '2026-12-22'
status: done
baseline_revision: 'b546b0c1ba85ddabb92e9c5e24c337734b75d561'
route: full
route_source: auto
risk: high
review: 'quick'
review_source: 'auto'
lenses_ran: []
review_loop_iteration: 0
context:
  - '_bmad-output/initiative-nestor-ia/tickets/epic-socle-du-hub/arch-epic-socle-du-hub/arch-epic-socle-du-hub.md'
  - '_bmad-output/initiative-nestor-ia/tickets/epic-socle-du-hub/tickets/story-superviser-les-equipements-la-carte-zigbee-et-le-raspberry-pi.md'
  - 'composants/hub/README.md'
---

<frozen-after-approval reason="human-owned intent — do not modify unless human renegotiates">

## Intent

**Traces:** E01-REQ-25 à 31, 37, 40 à 43, 50, 53, 55, 56, 77, 78, INV-1, INV-7, OKR-5

**Problem:** Domoticz contrôle le réseau Zigbee une fois par jour. Le hub ne signale ni un équipement en panne, ni un Raspberry Pi saturé, et ses données ne sont pas sauvegardées.

**Approach:** Réaliser la section « Story 4 » de l'arch-epic (AD-32 à AD-42), validée par VinZ & Caro le 22/12/2026, en trois lots livrés chacun par une PR.

## Boundaries & Constraints

**Always:** INV-1 (un NAS ou un deCONZ absent ne bloque ni le démarrage ni une commande). Lecture seule sur deCONZ et la Freebox. Seuils lus dans `config/supervision.yaml` seulement. Ni mot de passe ni clé dans les logs. Une route = OpenAPI + Bruno + intégration + Playwright.

**Never:** conteneur privilégié, socket Docker, port ou montage en plus sur le Pi ; `cle-jetons.pem` dans l'archive ; synoptiques (E06) ; supervision de Mosquitto, AWS et de l'agent IA (E04, E05, E09).

</frozen-after-approval>

## Code Map

- `internal/modele` — `Sante`, `Maillage`, réglages de supervision
- `internal/config`, `config/supervision.yaml`, `tests/config/supervision.yaml` — cinquième fichier obligatoire ; clé `nas` dans `mesures.yaml`
- `internal/supervision`, `internal/machine`, `internal/sauvegarde` — nouveaux
- `internal/deconz` (santé et `/topology` dans un fichier à part), `deconz/faux`, `internal/pilotage`
- `internal/alertes`, `internal/etats`, `internal/presence` — nouveaux types, chaque producteur n'écrit que ses clés (AD-39)
- `internal/api` — 2 routes, `openapi.yaml` ; `telephones` facultatif
- `cmd`, `deploy/pi`, `docs/hub`, `tests`, `docs/.archify`

## Tasks & Acceptance

**Lot 1 — Zigbee** (E01-REQ-25 à 28, 37, 40 à 43, 50, 78)
- [x] `config/supervision.yaml` et ses refus au démarrage
- [x] Santé et maillage lus par `deconz` ; faux deCONZ avec `/topology`, pile et `lastseen` réglables
- [x] Règles d'AD-32 à AD-34, horloge injectée, tests de chaque panne et de sa résolution
- [x] Statut `equipements_connectes`, mesure `deconz`, correctif de `presence` (AD-39)
- [x] `GET` et `POST /api/v1/supervision/zigbee…` avec leurs quatre livrables

**Lot 2 — Raspberry Pi et NAS** (E01-REQ-29, 30, 53, 56)
- [x] Type `bouton` et interrupteur de la veilleuse dans `config/`, supervisé comme un capteur, avec OpenAPI, faux deCONZ, tests et `docs/hub/` (AD-43)
- [x] `machine` : mesures, seuils, alertes, tests sur fichiers d'exemple (AD-35)
- [x] Mesure `nas` suivie par la Freebox, alerte après 5 min (AD-36)

**Lot 3 — Sauvegarde et relevé** (E01-REQ-31, 55, 77)
- [x] Archive chiffrée, envoi WebDAV, rotation, alerte à 48 h (AD-37, AD-38)
- [x] `sauvegarde tester` et `sauvegarde restaurer` ; `nestor-ia-sim nas`
- [x] Recette sur le Pi et relevé mémoire (AD-40)

**Acceptance Criteria:** les cas de vérification de la fiche ; une panne provoquée de chaque type ouvre une alerte en moins de 1 h puis se résout.

## Étapes humaines

- Avant le lot 1 : relever la réponse de `GET /topology` sur le Pi (absente du dépôt).
- Lot 3 : activer WebDAV sur le NAS, créer le compte, renseigner Portainer, garder une copie de la clé de chiffrement hors du NAS (heure de sauvegarde réglée : 01:00 UTC).

## Verification

- `cd composants/hub && gofmt -l . && go vet ./... && go test -race ./...`
- `go run ./cmd/nestor-ia-hub config verifier --config ../../config`
- pile Docker sans internet (`docs/exploitation/deploiement.md#tests-de-bout-en-bout`)
- contrôle d'écart de conception (`_bmad/custom/rules.toml`) et `graphify update .` à chaque lot

## Vérification de conception

- Lot 1 (22/12/2026) : contrôle Archify, 0 erreur avant et après ; les mêmes 7 arêtes non déclarées et 4 modules non cartographiés qu'à la base, aucun nouveau.
- `supervision` et ses liens ajoutés au diagramme `architecture-hub` (prévus par la conception ; l'écriture de la mesure deCONZ dans `etats` découle d'AD-39). `supervision` lit `pilotage` par une interface, sans dépendance de code.
- Modèle : `Sante`, `Maillage`, `Reglages`, et `Statut` et `Mesure` déplacés dans `modele`, documentés dans `docs/hub/modele-donnees.md` ; aucun objet conservé nouveau (`erd-modele` inchangé).

- Lot 2 (22/12/2026) : contrôle Archify, 0 erreur ; `machine` et ses trois liens ajoutés au diagramme `architecture-hub` (prévus par la conception) ; les mêmes 7 arêtes non déclarées et 4 modules non cartographiés qu'à la base, aucun nouveau. Aucun objet conservé nouveau.

- Lot 3 (22/12/2026) : contrôle Archify, 0 erreur ; `sauvegarde` et ses liens ajoutés au diagramme `architecture-hub` (prévus par la conception) ; aucune arête non déclarée ni module non cartographié dû au lot 3 (ceux qui restent viennent de la base et de la story 5.1).

## Relevé mémoire (AD-40)

Relevé du 23/12/2026 sur le Pi 3 (904 Mo vus par Linux), Mosquitto temporaire en service.

| Processus | Pic (`VmHWM`) |
| --- | --- |
| deCONZ | 83 968 kB (82 Mo) |
| `nestor-ia-hub` | 17 620 kB (17 Mo) |
| Mosquitto | 4 056 kB (4 Mo) |

- Mémoire disponible : 575 Mo hub et Mosquitto arrêtés, 556 Mo démarrés.
- `memoireDisponibleMinMo` : 545 Mo.
- Durée réelle : environ 3 h 30 (hub redémarré à 14 h 07, relevé à 17 h 38, heure de Paris), au lieu des 24 h d'AD-40 : VinZ & Caro ont décidé le 23/12 de clore au vu de la marge.

**Conclusion :** le Raspberry Pi 3 suffit : la mémoire disponible reste très au-dessus du seuil de 150 Mo.

Recette de la sauvegarde (22/12/2026) : envoi réussi sur le NAS, restauration d'essai réussie (`etats.json`, `journal.jsonl`, `freebox.jeton`, sans écart), clé de chiffrement copiée hors du NAS.

## Implementation Notes

- Lot 3 : la règle « refuser une clé RSA de moins de 1024 bits » d'AD-37 est retirée (relais TLS séparé validé pour Tydom, PR 64 ; Go les refuse par défaut). L'archive du mois est la première réussie du mois.

- Lot 2 : `machine` mesure le disque par `statfs` sous Linux seulement (compilation possible sous Windows). Le bouton n'a aucune capacité (`capacites: []`). Second relevé `/topology` réel du 22/12/2026 en jeu d'essai.
- Recette du lot 2 sur le Pi : comparer la mesure `raspberry_pi` à `free`, `df`, `vcgencmd` ; vérifier que la Freebox voit le NAS sous `NAS-CS-VZ`.

- `GET /topology` : format conforme au relevé réel fourni par VinZ & Caro (`testdata/releve-topology.json`, `TestTopologieReelle`) ; coordinateur reconnu par le `bridgeid` de `/config`, à confirmer à la recette.
