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
