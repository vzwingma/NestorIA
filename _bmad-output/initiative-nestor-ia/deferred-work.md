- source_plan: `_bmad-output/initiative-nestor-ia/tickets/epic-socle-du-hub/tickets/story-piloter-en-local-un-equipement-simule-plan.md`
  summary: Une écriture du journal en échec après une commande exécutée ne remonte qu'aux logs du service, sans alerte ni signal au client.
  evidence: api.journaliser journalise l'erreur en slog ; à traiter avec les alertes (story 1.3) ou le journal de sécurité (E05).

- source_plan: `_bmad-output/initiative-nestor-ia/tickets/epic-socle-du-hub/tickets/story-fiabiliser-la-confirmation-des-commandes-deconz-plan.md`
  summary: Réduire la fenêtre entre le seuil d'accusé local et l'entrée du PUT dans le transport HTTP.
  evidence: `envoyer` horodatait déjà le seuil avant la construction HTTP sur la révision de base ; la revue de la story 1.5 a consigné cette limite. AD-13 ne fournit pas d'identifiant pour relier un événement au PUT.

- source_plan: `_bmad-output/initiative-nestor-ia/tickets/epic-acces-distant/tickets/story-commander-une-lumiere-a-distance-plan.md`
  summary: Les droits de la CI couvrent toute l'API Gateway, les comptes Cognito et les certificats IoT de la région, pas seulement `nestor-ia-*` (E05 AD-9).
  evidence: `deploy/aws/amorce.yaml`, blocs `ApiEtComptes`, `Comptes`, `CertificatDuHub` ; restreindre par étiquette, à éprouver après un premier déploiement réel.

- source_plan: `_bmad-output/initiative-nestor-ia/tickets/epic-application-v1/tickets/story-suivre-les-scenarios-et-les-activer-ou-desactiver-plan.md`
  summary: Après un changement de mode ou d'Été qui déplace une phase, un scénario de cette phase déjà passé peut perdre son « Fait » ou son échec à l'écran (AD-33).
  evidence: `Cycle()` recalcule les débuts avec le mode du moment, alors que `derniere.prevueLe` garde l'ancien ; AD-33 demande l'égalité.

- source_plan: `_bmad-output/initiative-nestor-ia/tickets/epic-acces-distant/tickets/story-conserver-l-historique-des-mesures-dans-le-cloud-plan.md`
  summary: Une commande Tydom annulée par le client peut être dite « équipement injoignable » au lieu d'« annulée », et sans doute couper la liaison avec la box ; `TestSansAccuseEtRemplacee` échoue alors parfois en CI.
  evidence: `Adaptateur.Commander` choisit au hasard entre `at.annule` et `ctx.Done()` quand les deux sont prêts ; hypothèse non reproduite (90 essais) : l'écriture WebSocket avec un contexte annulé ferme la liaison. Vu une fois, PR 173.

## Deferred from: code review of story-piloter-en-local-un-equipement-simule-plan (2027-01-02)

- Reprendre à la reprise de la bascule Zigbee2MQTT le choix de la confirmation conjointe de l'allumage et du niveau, dans une trame ou par plusieurs mesures fraîches (`composants/hub/internal/z2m/z2m.go:386`) ; le pilotage réel reste sur l'API REST de deCONZ.
- Mesurer, avec un client de test contrôlé, si la publication Paho bloquée excède le délai d'accusé dans `composants/hub/internal/z2m/z2m.go:450`. La revue de S6 a confirmé dans le code de Paho 1.5.2 le délai par défaut de 30 s pour l'entrée dans la file avant l'attente du token ; durée effective non mesurée. Faire cet essai avec le correctif S6, sans ouvrir une deuxième action.

## Deferred from: code review of story-piloter-en-local-un-equipement-simule-plan (2027-01-02, sous-lot API)

- Reprendre après la campagne le choix de la représentation de l'état confirmé (`composants/hub/internal/api/api.go:558`) ; poursuivre la revue avant de changer le contrat des pilotes.
- Réexaminer en E05 la rotation du journal, append-only dans `composants/hub/internal/journal/journal.go:177` ; l'epic du socle la reporte explicitement.
- Identifier un producteur d'entrées dépassant la limite de rejeu de 1 Mio dans `composants/hub/internal/journal/journal.go:186` malgré les bornes actuelles ; comportement non confirmé.
- Vérifier les permissions effectives d'un journal préexistant sur un volume de production ou restauré (`composants/hub/internal/journal/journal.go:107`) ; aucune exposition constatée.

## Deferred from: code review of story-piloter-en-local-un-equipement-simule-plan (2027-01-02, sous-lot déploiement)

- Avant de reprendre une comparaison avec Domoticz, vérifier la transition réelle lorsque l'essai précédent échoue et respecter le délai de chaque mesure (`outils/mesure_latence_domoticz.py:55` et `:59`) ; ces deux points sont préexistants à la story.
- Lors d'une nouvelle mesure comparative, utiliser le même rang de p95 pour Domoticz et le Hub (`outils/mesure_latence_domoticz.py:74`, `outils/mesure_latence_hub.py:42`).
- Consigner le p95 du hub en plus du p95 client lors d'une prochaine recette hors ligne sur le Pi (`outils/mesure_latence_hub.py:77`).
- Contrôler la topologie réseau et le pare-feu du Pi pour déterminer la portée du port HTTP publié par Docker (`deploy/pi/docker-compose.yml:81`) ; aucune exposition hors LAN constatée dans cette revue.

## Deferred from: code review of story-piloter-les-vrais-equipements-zigbee-par-deconz-plan (2027-01-02, sous-lot adaptateur)

- Un état deCONZ concordant peut venir de Domoticz ou d'une autre action : AD-13 ne fournit pas d'identifiant causal (`composants/hub/internal/deconz/deconz.go:506`). Revoir seulement si la passerelle fournit un moyen de corrélation ; ne pas confondre cette limite avec l'acceptation d'un état reçu avant l'envoi.
- REPLAN à préparer avec Sofia : ne plus publier une grandeur dont la ressource a disparu de l'inventaire relu, sans l'effacer sur une simple coupure (`composants/hub/internal/deconz/deconz.go:381`). Orientation retenue en revue ; validation de conception avant code.
- REPLAN à préparer avec Sofia : rendre `503 injoignable` lorsqu'un événement deCONZ `reachable: false` arrive pendant l'attente d'une commande (`composants/hub/internal/deconz/deconz.go:512`). Orientation retenue en revue ; validation de conception avant code.

## Deferred from: code review of story-piloter-les-vrais-equipements-zigbee-par-deconz-plan (2027-01-02, sous-lot livraison)

- Compléter l'essai ARM64 de l'image exacte (action de S1) par une topologie de production sans broker, avec un faux deCONZ et une commande confirmée. Le test de démarrage sans MQTT du processus Go ne couvre pas le conteneur publié.
- Dans l'essai de `outils/mesure_latence_hub.py` déjà consigné en S1, vérifier aussi que le défaut cible l'équipement de recette et que le résultat reprend `delaiMs`, au moyen d'un double local.
- En revue de S6, reprendre le filtre de `TestBrunoParRoute` sur l'assertion 405 : `contrat_test.go:51`, introduit par `45bd9309`, ne reconnaît pas la fin de ligne CRLF observée sous Windows.

## Deferred from: code review of story-fiabiliser-le-pilotage-local-du-hub-plan (2027-01-02, sous-lot arrêt et MQTT)

- REPLAN à préparer avec Sofia pour AD-11 : fermer l'admission des commandes au signal, annuler puis attendre les commandes déjà admises avant de fermer le journal, dans un budget compatible avec Docker (`composants/hub/cmd/nestor-ia-hub/main.go:405`). Orientation retenue par VinZ ; conception à valider par VinZ & Caro avant code.
- Renvoi S1 : vérifier l'ordre et l'horodatage des callbacks dans la même session MQTT, notamment un état reçu avant l'envoi mais consommé après (`composants/hub/internal/z2m/z2m.go:305`). La protection entre sessions est suivie séparément dans le plan S6.
- Renvoi S1/S5/S7 : le seuil posé avant l'envoi MQTT est déjà à corriger en S1 (`composants/hub/internal/z2m/z2m.go:441`). Pour deCONZ, garder le suivi existant de la fenêtre jusqu'au transport et de la limite causale AD-13, sans rouvrir le contrat.
- Renvoi S5/S1 : lors du suivi de la mesure deCONZ, relever le p95 du hub à partir de `delaiMs` en plus du p95 client. La série E2E de S6 utilise le simulateur MQTT ; elle ne mesure ni deCONZ ni le basculement physique.
