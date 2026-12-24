# ADR-0019 : Notifications envoyées par le hub, par Firebase

- Statut : Accepté (validé par VinZ & Caro le 2026-12-25)
- Date : 2026-12-24

## Contexte

Le hub ouvre des alertes que personne ne voit sans ouvrir l'application. Android n'affiche une notification, application fermée, que par le service de Google (Firebase Cloud Messaging) ou par un service permanent sur le téléphone. L'architecture cible plaçait les notifications dans AWS.

Contraintes : aucun port ouvert ; quelques euros par mois pour tout le projet ; APK construit sans les services d'Expo ; un des deux administrateurs n'a pas encore d'accès distant.

## Décision

- Le hub trie les alertes et appelle Firebase lui-même, en HTTPS sortant. AWS n'est pas sur ce chemin.
- Les téléphones s'inscrivent auprès du hub, par l'accès local ou distant. Le hub garde leur adresse d'envoi.
- Le texte de l'alerte passe en clair par Google, sans nom de personne ni présence.
- AWS ne prévient que d'une chose que le hub ne peut pas dire : la maison ne répond plus. Il le fait par courriel.

## Alternatives

| Critère | **A. Hub vers Firebase** | B. Par AWS | C. Service d'Expo | D. ntfy |
|---|---|---|---|---|
| Pièces à entretenir | Un paquet du hub | Fonction, table et droits de plus | Compte Expo | Serveur et seconde application |
| AWS en panne | Sans effet | Rien ne part | Sans effet | Sans effet |
| Tiers qui lisent le texte | Google | AWS et Google | Expo et Google | Le serveur ntfy |
| Coût | 0 € | Centimes | 0 € | 0 € ou un serveur |

## Conséquences

- Positives : le tri reste dans le hub, avec les alertes ; Signal (E11) pourra s'abonner au même tri.
- Négatives : une clé Google de plus dans Portainer ; dépendance à Firebase pour prévenir un téléphone fermé.
- Sans internet, aucune notification n'arrive sur un téléphone fermé. Le courriel d'AWS signale la coupure.

## Références

- Conception : [arch-epic d'E06](../../../_bmad-output/initiative-nestor-ia/tickets/epic-application-v1/arch-epic-application-v1/arch-epic-application-v1.md), AD-41 à AD-50.
