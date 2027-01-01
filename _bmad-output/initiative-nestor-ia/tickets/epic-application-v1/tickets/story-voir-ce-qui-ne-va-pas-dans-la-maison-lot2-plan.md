---
title: 'Onglet État, lot 2 : Technique, Zigbee et Configuration'
type: feature
ticket: '2'
created: '2026-12-25'
status: built
baseline_revision: '9cc8f4d4'
route: full
route_source: auto
risk: medium
review: quick
review_source: pinned
lenses_ran: [quick, ecart-conception]
review_loop_iteration: 0
context: [_bmad-output/initiative-nestor-ia/tickets/epic-application-v1/arch-epic-application-v1/arch-epic-application-v1.md, _bmad-output/initiative-nestor-ia/tickets/epic-application-v1/ux-epic-application-v1/EXPERIENCE.md, docs/hub/api.md, docs/hub/modele-donnees.md]
---

<frozen-after-approval reason="human-owned intent — do not modify unless human renegotiates">

## Intent

**Traces:** E06-REQ-20, E06-REQ-21, E06-REQ-22, E06-REQ-49, E06-REQ-50, E06-REQ-51, E06-REQ-52 ; INV-3 ; OKR-5. Conception validée par la fusion de la PR 139.

**Problem:** les composants techniques, les liens Zigbee et la configuration ne se voient nulle part.

**Approach:** trois vues sur tablette et ordinateur (version web), en local et à distance ; à distance sur un interrupteur du hub, sans adresse matérielle ni identifiant de compte.

## Boundaries & Constraints

**Always:** E06 AD-21 à AD-30. Le hub refuse lui-même les trois routes quand l'interrupteur est coupé. Aucune route fermée appelée. Aucune commande de la maison. Réponses locales inchangées par le masquage.

**Never:** contrôle de rôle ou de profil (story 9, qui viendra après) ; ouvrir `journal` ou `hors-inventaire` ; changer la vue Maison, l'accueil ou les alertes ; seuil recopié dans l'application ; nouvelle dépendance.

## I/O & Edge-Case Matrix

| ID | Scenario | Input / State | Expected Output / Behavior | Error Handling |
|----|----------|--------------|---------------------------|----------------|
| E06-REQ-51 | Interrupteur | `NESTOR_IA_DISTANT_TECHNIQUE` = `oui`, `non`, absente, `1` | Ouvert pour `oui` seul ; `techniqueADistance` de `/maison` suit | 403 `hors_perimetre_distant`, journal |
| E06-REQ-52 | Masquage | Carte et configuration à distance | Ni adresse matérielle ni `sujet` ; local intact | |
| E06-REQ-50 | Vues proposées | Téléphone ; web large en local, à distance ouvert, à distance coupé ; hub ancien | Maison ; 4 vues ; 4 vues ; Maison ; Maison | Vue ouverte retirée : retour à Maison |
| E06-REQ-20 | Schéma | NAS injoignable ; clé inconnue ; mesure absente | NAS en panne, heure et dernière sauvegarde ; « Autres composants » ; non dessiné | |
| E06-REQ-21 | Carte | Équipement sans lien, sans place ; maillage absent | « Aucun lien relevé » ; placé dans un espace libre ; carte sans trait et phrase | |
| E06-REQ-49 | Relevé | 202 ; 409 ; 503 | Relu toutes les 5 s, 3 min au plus ; phrase du refus | |
| E06-REQ-22 | Configuration | `/configuration` | Texte identique, aucun champ modifiable | « Pas encore lu » |

</frozen-after-approval>

## Code Map

- `composants/hub/internal/api/api.go` -- table des routes (`Distante`), `lireConfiguration` ; `distant.go` -- `handlerDistant`, `distanteDe` ; `supervision.go` -- `lireCarte` ; `maison.go`.
- `composants/hub/internal/supervision/supervision.go:505` -- `Carte` (le `Maillage` est partagé : copier avant de masquer).
- `composants/hub/internal/config/config.go`, `supervision.go` -- lecture des YAML ; `modele.Plan` existe pour les pièces.
- `composants/hub/internal/api/distant_test.go:71` -- contrat `x-distante` et liste des routes fermées.
- `composants/app/app/etat.tsx` -- vue Maison ; `src/donnees/maison.tsx` -- `requete`, `voie`, `lireMesures` ; `src/ui/Plan.tsx` -- `Disposition` ; `src/ui/ecran.ts`.
- `deploy/pi/docker-compose.yml` -- variables du hub.

## Tasks & Acceptance

**Execution:**
- [x] `composants/hub/internal/api/` -- ouverture « selon le réglage », champ `techniqueADistance`, masquage, `openapi.yaml`, tests.
- [x] `composants/hub/cmd/nestor-ia-hub/main.go`, `deploy/pi/docker-compose.yml` -- variable.
- [x] `composants/hub/internal/{modele,config,supervision}`, `config/equipements.yaml`, `config/supervision.yaml` -- `plan` des équipements et `zigbee.coordinateur`.
- [x] `composants/app/src/domaine/technique.ts`, `zigbee.ts` et tests -- règles des vues.
- [x] `composants/app/src/donnees/maison.tsx`, `app/etat.tsx`, `src/ui/{Technique,Zigbee,Configuration}.tsx` -- vues.
- [x] `tests/playwright/tests/application-web.spec.ts` -- parcours.
- [x] `docs/hub/`, `docs/exploitation/deploiement.md`, `docs/.archify/erd-modele/candidate.json`, README de l'application, graphe.

**Acceptance Criteria:**
- E06-REQ-20: WHEN le NAS est éteint, the vue Technique shall le montrer en panne avec le message de l'alerte.

## Implementation Notes

## Plan Change Log

- 2026-12-25, retours après essai (demandés directement) : liens Zigbee en liste séparée ; cadre et titres en couleur ; Réglages en blocs, adresse du compte Google (scope `email` ajouté au client Cognito), accès à la configuration du hub avec les mêmes droits que la vue Technique ; boutons avec survol, rouge pour se déconnecter, désactiver et couper.

## Review Triage Log

| Constat | Verdict | Preuve et suite |
|---|---|---|
| Vue technique perdue quand la page est cachée | medium | `voie` repasse à `null` : corrigé, l'état des vues est gardé tant que la voie n'est pas lue |
| Vue perdue à la bascule vers AWS | medium | maison en cache sans `techniqueADistance` : même correctif |
| Adresses Zigbee2MQTT (`0x…`) non masquées | medium | forme non couverte : ajoutée au masquage et à son test |
| Meilleur lien différent de celui du hub | medium | liens vers un inconnu écartés : l'application lit `meilleurLien` |
| Pièce sans position absente de la carte | low | `EXPERIENCE.md` : listée sous le plan ; corrigé |
| Configuration non relue à la réouverture | medium | `staleTime` infini retiré (AD-27) |
| `docs/hub/api.md` contredit le masquage | low | corrigé |
| Type `Configuration` écrit à la main | low | tiré du contrat |
| Ternaires imbriqués | low | corrigés (S3358) |
| Variable du réglage sans test | low | `technique_test.go` |
| Parcours de test incomplets | low | ajoutés : NAS éteint, texte identique, relevé accepté, téléphone sans vues ; parcours à distance non ajouté (couvert par les tests d'intégration du hub) |

## Vérification de conception

Graphe reconstruit. Archify : 0 erreur, 7 écarts hors diagramme, identiques avant (`9cc8f4d4`) et après : aucun écart de conception nouveau.
Modèle de données : `plan` des équipements et `zigbee.coordinateur` reportés dans `erd-modele/candidate.json` et `docs/hub/modele-donnees.md`, comme prévu par la conception.

## Design Notes

`x-distante: reglage` marque les trois routes. À distance, un nœud prend pour identifiant l'`equipementId`, `coordinateur` ou `inconnu-N`. La tablette est une version web dont le plus petit côté de l'écran fait au moins 600 px.

## Verification

**Commands:**
- `cd composants/hub && go test ./...` -- tout passe
- `cd composants/hub && go run ./cmd/nestor-ia-hub config verifier --config ../../config` -- valide
- `cd composants/app && npm run api && npm run types && npm test && npm run web` -- sans erreur

## REPLAN du 01/01/2027 : un point par ouverture (E06-REQ-128, AD-105)

- [x] `src/domaine/alertes.ts` : réunir « maison vide » et « restée ouverte » à la lecture de la maison ; `etat.ts` donne l'heure de l'ouverture ; `Alertes.tsx` retrouve l'alerte d'une notification réunie.
- [x] Tests : `tests/alertes.test.ts`, parcours dans `application-web.spec.ts`.
- Vérification de conception : hub non modifié, aucun écart possible au diagramme ni au modèle de données ; graphe du code reconstruit.
