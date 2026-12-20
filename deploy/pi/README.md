# deploy/

Pile Docker du hub NestorIA, déployée sur le Raspberry Pi par Portainer depuis ce dépôt. Mise en place, exploitation et vérification des signatures : [docs/exploitation/deploiement.md](../../docs/exploitation/deploiement.md).

| Fichier | Rôle |
|---|---|
| `docker-compose.yml` | pile du Pi : hub, Mosquitto, simulateur ; empreintes des images écrites par la CI sur la branche `deploy`, que suit Portainer |
| `docker-compose.e2e.yml` | surcharge pour les tests de bout en bout (images locales, réseau sans internet, conteneur de tests) |
