- source_plan: `_bmad-output/initiative-nestor-ia/tickets/epic-socle-du-hub/tickets/story-piloter-en-local-un-equipement-simule-plan.md`
  summary: Une écriture du journal en échec après une commande exécutée ne remonte qu'aux logs du service, sans alerte ni signal au client.
  evidence: api.journaliser journalise l'erreur en slog ; à traiter avec les alertes (story 1.3) ou le journal de sécurité (E05).

- source_plan: `_bmad-output/initiative-nestor-ia/tickets/epic-socle-du-hub/tickets/story-fiabiliser-la-confirmation-des-commandes-deconz-plan.md`
  summary: Réduire la fenêtre entre le seuil d'accusé local et l'entrée du PUT dans le transport HTTP.
  evidence: `envoyer` horodatait déjà le seuil avant la construction HTTP sur la révision de base ; la revue de la story 1.5 a consigné cette limite. AD-13 ne fournit pas d'identifiant pour relier un événement au PUT.

- source_plan: `_bmad-output/initiative-nestor-ia/tickets/epic-acces-distant/tickets/story-commander-une-lumiere-a-distance-plan.md`
  summary: Les droits de la CI couvrent toute l'API Gateway, les comptes Cognito et les certificats IoT de la région, pas seulement `nestor-ia-*` (E05 AD-9).
  evidence: `deploy/aws/amorce.yaml`, blocs `ApiEtComptes`, `Comptes`, `CertificatDuHub` ; restreindre par étiquette, à éprouver après un premier déploiement réel.

- source_plan: `_bmad-output/initiative-nestor-ia/tickets/epic-application-v1/tickets/story-regler-le-chauffage-et-faire-taire-une-ouverture-oubliee-plan.md`
  summary: Bouton « Laisser ouvert » et rappels arrêtés dans l'application (story 6.6, E06-REQ-33 et 83, AD-56).
  evidence: attend la story 3.3 d'E03 (alerte d'ouverture oubliée et route des rappels), pas encore construite ; la conception permet de livrer le chauffage seul.
