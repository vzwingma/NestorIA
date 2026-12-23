# deploy/pi/

Pile Docker du hub NestorIA, déployée sur le Raspberry Pi par Portainer depuis ce dépôt. Les modèles AWS de l'accès distant sont dans [`deploy/aws/`](../aws). Mise en place et vérification des signatures : [wiki, Déploiement](https://github.com/vzwingma/NestorIA/wiki/Deploiement) ; règles et tests : [docs/exploitation/deploiement.md](../../docs/exploitation/deploiement.md).

| Fichier | Rôle |
|---|---|
| `docker-compose.yml` | pile du Pi : le hub seul jusqu'à la bascule Zigbee2MQTT (AD-8), qui pilote les équipements réels par le deCONZ du Pi ; empreinte de l'image écrite par la CI sur la branche `deploy`, que suit Portainer |
| `docker-compose.e2e.yml` | surcharge pour les tests de bout en bout : images locales (`nestor-ia-hub-tests`, maison simulée en `/config-tests`), Mosquitto, simulateur Zigbee, faux deCONZ, fausse Freebox, fausse box Tydom, faux AWS, faux NAS, réseau sans internet, conteneur de tests |
