# deploy/

Pile Docker du hub NestorIA, déployée sur le Raspberry Pi par Portainer depuis ce dépôt. Mise en place, exploitation et vérification des signatures : [docs/deploiement.md](../docs/deploiement.md).

| Fichier | Rôle |
|---|---|
| `docker-compose.yml` | pile du Pi : hub, Mosquitto, simulateur ; empreintes des images écrites par la CI |
| `docker-compose.e2e.yml` | surcharge pour les tests de bout en bout (images locales, réseau sans internet, conteneur de tests) |
| `mosquitto.conf` | broker MQTT, réseau interne de la pile seulement |
