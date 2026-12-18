# ADR-0001 : Go pour le hub et les services cloud

- Statut : Accepté
- Date : 2026-12-18

## Contexte

Le hub tourne sur un Raspberry Pi 3 (ARM64, 1 Go de RAM) et pilote ~20 équipements. Les exigences sont robustesse, sécurité, rapidité, avec un langage ouvert. Le code est produit par des agents IA : la boucle « écrire, tester, corriger » doit être rapide. Le Tydom Bridge existant est en Node.js et doit être porté.

## Décision

Go pour le hub local et les services cloud (agent IA, connecteur Linky, API). TypeScript (React Native / Expo) pour l'application mobile et web.

## Alternatives

| Critère | Go | Rust | TypeScript (Node.js) |
|---|---|---|---|
| Performance pour ~20 équipements | Largement suffisante | Maximale | Suffisante |
| Empreinte sur Raspberry (estimée) | Binaire unique, ~20 à 40 Mo | Binaire unique, < 20 Mo | Runtime Node, plus lourd |
| Sûreté mémoire et concurrence | Bonne (GC, goroutines, détecteur de courses) | Excellente, garantie à la compilation | Correcte, mono-thread |
| Vitesse de compilation, boucle de test | Très rapide | Lente | Rapide |
| Fiabilité du code généré par IA | Très bonne, langage simple et uniforme | Bonne, plus d'itérations | Bonne, typage plus lâche |
| Écosystème (MQTT, WebSocket, AWS SDK) | Mature | Mature | Très mature |
| Lambda AWS | Runtime personnalisé | Runtime personnalisé | Natif |

Rust reste crédible si la robustesse maximale primait sur la vitesse de construction.

## Conséquences

- La charge est faible : le gain de performance de Rust ne se verrait pas, alors que la compilation rapide et la simplicité de Go accélèrent la boucle des agents.
- Le protocole de la bibliothèque tydom-client est à réimplémenter en Go (rétroconception déjà documentée dans vzwingma/domotique).
- Lambda en Go via le runtime `provided.al2023` (ARM64).
- Deux langages dans le dépôt (Go et TypeScript), chacun avec sa chaîne de test.
