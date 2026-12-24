---
title: 'Piloter les volets par Tydom'
type: feature
ticket: '1'
created: '2026-12-22'
status: done
baseline_revision: '3e4f9dae37bd9d8c8c0bde2523ca3cab15c7e1ef'
route: full
route_source: auto
risk: high
review: quick
review_source: auto
lenses_ran: [ecart-conception]
review_loop_iteration: 0
context:
  - _bmad-output/initiative-nestor-ia/tickets/epic-tydom-natif/tickets/story-piloter-les-volets-par-tydom.md
  - _bmad-output/initiative-nestor-ia/tickets/epic-tydom-natif/arch-epic-tydom-natif/arch-epic-tydom-natif.md
---

<frozen-after-approval reason="human-owned intent — do not modify unless human renegotiates">

## Intent

**Traces:** E02-REQ-01 à 21, 26 ; INV-1, INV-2, INV-3, INV-6, INV-7 ; OKR-1

**Problem:** les volets ne se pilotent que par Domoticz et le bridge Node.js.

**Approach:** construire la conception validée par VinZ & Caro le 22/12/2026 (arch-epic E02, AD-1 à AD-11, et ADR-0007 : relais de chiffrement dans le conteneur du hub). Lancement approuvé (« lance le 2.1 »).

## Boundaries & Constraints

**Always:** box en lecture et position seulement (AD-3) ; le réglage `rsa1024min=0` reste dans `nestor-ia-tydom-tls`, sans secret (AD-2) ; mot de passe, identifiant et empreinte absents du dépôt, de l'API et des logs ; chaque route changée a son OpenAPI, sa requête Bruno, ses tests d'intégration et son parcours Playwright ; les tests de parité citent le script dzVents.

**Never:** thermostat et consigne (story 2.2) ; automatisation des volets (E03) ; volets à distance (E05) ; changer le comportement des lumières.

</frozen-after-approval>

## Code Map

- `composants/hub/cmd/nestor-ia-tydom-tls/` (nouveau) : relais TLS 1.2, empreinte du certificat vérifiée, adresse privée seulement, canal privé hérité du hub.
- `internal/tydom/` (nouveau) : `acces.go` (accès chiffré), `relais*.go` (lancement), `liaison.go` (Digest, WebSocket, messages), `session.go` (connexion, ping, relecture), `tydom.go` (volets, commandes, mouvement, mémoire) ; `faux/` : fausse box.
- `internal/modele`, `internal/config` : type `volet`, famille `volets`, `Mouvement`, `PositionMemorisee`, types admis par protocole.
- `internal/commandes`, `internal/api` : 202, `mouvement`, résultat de groupe.
- `internal/supervision`, `internal/alertes`, `internal/etats` : mesure `tydom`, `tydom_non_autorisee`, volet injoignable, position mémorisée conservée.
- `cmd/nestor-ia-hub/tydom.go` : `NESTOR_IA_TYDOM_HOTE`, `tydom autoriser`. `cmd/nestor-ia-sim/tydom.go` : fausse box.
- `config/`, `tests/config/` : 4 volets et 3 groupes ; volets simulés.
- `Dockerfile`, `deploy/pi/`, `.github/workflows/hub.yml`, `tests/`.

## Tasks & Acceptance

- [x] Essai sur la vraie box (AD-1).
- [x] Relais, adaptateur, fausse box.
- [x] Modèle, groupes, API, supervision.
- [x] Commande `tydom autoriser`, configuration, pile e2e.
- [x] Tests, Bruno, Playwright, documentation, diagrammes.
- [x] Recette sur le Pi (arch-epic, « Recette »), par VinZ & Caro.

**Acceptance Criteria:** matrice « Verification » de la fiche de la story.

## Implementation Notes

- Vraie box, lue le 22/12/2026 depuis le PC, sans identifiants : TLS 1.2 `ECDHE-RSA-AES128-GCM-SHA256`, clé RSA de 512 bits, certificat autosigné, pas de TLS 1.3 ; deux connexions simultanées acceptées ; négociation de 4 à 8 s. D'où un délai de connexion de 45 s et de 20 s dans le relais.
- Le défi Digest se demande en ouvrant un WebSocket : d'après `tydom-client` 0.16.3 (utilisé par le bridge), les micrologiciels de fin 2026 ne répondent plus à un simple `GET`.
- Demander la position où le volet est déjà la mémorise, comme une cible atteinte (AD-7).
- La mesure `tydom` passe à `injoignable` après 5 min, comme `deconz` ; les volets le sont dès la coupure.
- Les volets ne sont pas sur la carte Zigbee, mais comptent dans `equipements_connectes`.
- `tydom.acces` est dans l'archive de sauvegarde sur le NAS (story 1.4, lot 3, fusionnée pendant ce build ; AD-10).
- `golang.org/x/term` v0.49.0 ajouté pour la saisie masquée.

Recette sur le Pi, du 22 au 24/12/2026, jugée concluante par VinZ & Caro :

- `tydom autoriser` accepté par la vraie box ; les adresses des 4 volets sont celles de `config/equipements.yaml`.
- Volets et groupes pilotés, « Tous Volets » compris, internet coupé et bridge arrêté ; course de moins de 90 s ; arrêt à la télécommande suivi par le hub.
- Box débranchée puis rebranchée : volets injoignables, puis retour. L'alerte `passerelle_muette`, ouverte après 5 min, n'a pas été confirmée sur le Pi (couverte par les tests).
- Bridge et hub connectés ensemble sans déconnexion : 3 h 25 dans les logs du 23/12, puis environ 11 h 30 jusqu'au 24/12 au matin. Le hub a redémarré entre les deux ; ce n'est donc pas une journée d'un seul tenant.

## Vérification de conception

- Graphify (`graphify update .`) : `internal/tydom` n'est importé que par `cmd/nestor-ia-hub`, `cmd/nestor-ia-sim` et `internal/integration/tydom_test.go` (vérifié aussi par `TestIsolation`). `commandes.Executer` est appelé par `api` et `distant` ; ce dernier refuse les volets par son périmètre, sans changement.
- Archify, comparé à `3e4f9da` : 0 erreur ; 12 arêtes non déclarées avant et après, les mêmes. Un seul module non cartographié de plus, `internal/tydom/faux`, comme les autres faux.
- Diagrammes mis à jour selon le delta validé avec la conception : module `tydom`, programme `nestor-ia-tydom-tls`, box, liens ; valeurs des volets dans l'ERD.

## Verification

- `go vet ./...`, `go test -race ./...` (hub).
- `config verifier` sur `config/` (21 équipements, 6 groupes) et `tests/config/`.
- Pile Docker sans internet : intégration, Bruno 34/34, Playwright 22/22, avec l'accès saisi par la vraie commande et le relais de l'image. Images assemblées en local depuis des binaires compilés hors Docker ; la CI construit le `Dockerfile` complet.
