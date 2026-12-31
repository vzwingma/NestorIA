# ADR-0026 : Relevé Linky fait par le hub, par Conso API

- Statut : Accepté (validé par VinZ & Caro le 2026-12-31)
- Date : 2026-12-31

## Contexte

L'[ADR-0004](0004-hub-local-et-plan-de-controle-aws.md) plaçait le connecteur Linky dans AWS, à côté de l'historique. Depuis l'[ADR-0025](0025-historique-mongodb-atlas-tenu-par-le-hub.md), c'est le hub qui écrit et lit l'historique dans MongoDB Atlas, et Atlas n'admet que l'adresse de la maison.

Un particulier ne peut pas appeler Enedis directement. Conso API, service gratuit, sert d'intermédiaire. Il demande 2 à 3 requêtes par jour au plus et bloque sans recours une adresse internet qui abuse, y compris une adresse partagée.

## Décision

- Le hub relève la consommation une fois par jour par Conso API, et la range dans Atlas.
- Il compte ses requêtes sur disque : 3 par jour au plus, reprises et redémarrages compris.
- Le jeton et le numéro de compteur restent dans Portainer.

Cela remplace le connecteur Linky d'AWS dans l'ADR-0004. Le reste ne change pas.

## Alternatives

| Critère | **A. Le hub** | B. Une fonction AWS | C. Garder Domoticz et le lire |
|---|---|---|---|
| Pièces à ajouter | Un paquet du hub | Fonction, planification, secret, et un chemin vers la base | Un lien vers Domoticz |
| Adresse vue par Conso API | Celle de la maison, comme aujourd'hui | Partagée avec d'autres clients d'AWS : blocage possible sans faute de notre part | Celle de la maison |
| Accès à Atlas | Déjà en place | À ouvrir à tout internet | Déjà en place |
| Domoticz peut s'arrêter | Oui | Oui | Non |
| Maison sans internet | Relevé rattrapé au retour | Relevé fait | Rattrapé au retour |

## Conséquences

- Positives : rien dans AWS, aucun coût, une seule base.
- Négatives : dépendance à un service gratuit tenu par une personne ; un jeton à renouveler tous les 3 ans.
- Le plugin de Domoticz doit être coupé avant la mise en service : le plafond de requêtes vaut pour les deux réunis.

## Références

- Conception : [arch-epic d'E08](../../../_bmad-output/initiative-nestor-ia/tickets/epic-energie-linky/arch-epic-energie-linky/arch-epic-energie-linky.md).
- [Règles d'usage de Conso API](https://conso.boris.sh/blocage-ip), lues le 31/12/2026.
