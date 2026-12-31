# ADR-0027 : Présence par les téléphones appairés

**Statut :** Accepté, 28/12/2026.

## Contexte

La présence lit la liste des adresses MAC de `NESTOR_IA_TELEPHONES`, saisie à la main dans Portainer. Chaque téléphone est désormais appairé au hub.

## Décision

Le hub relève lui-même l'adresse MAC d'un téléphone appairé auprès de la Freebox, à partir de son adresse IP, et n'en garde qu'une empreinte à clé. La variable est retirée. La maison n'est « Absents » que si chaque profil adulte a un téléphone reconnu. Détail : arch-epic d'E05, AD-80 à AD-84.

## Conséquences

- Plus de saisie ; une adresse qui change se corrige seule.
- Des empreintes d'adresses entrent dans le volume, alors qu'aucune adresse n'était écrite. Le registre reste hors de la sauvegarde (AD-51).
- La Freebox reste nécessaire.

## Alternatives écartées

- Garder la variable en secours : écartée par VinZ & Caro.
- Détecter la présence par les requêtes de l'application : un téléphone en veille n'en envoie pas.
