---
title: "Conception technique des epics E09 et E11 : assistant IA et Signal"
template: arch-epic
status: proposed
created: "2027-01-01"
updated: "2027-01-01"
sources:
  - _bmad-output/initiative-nestor-ia/tickets/epic-assistant-ia/epic-assistant-ia.md
  - _bmad-output/initiative-nestor-ia/tickets/epic-signal/epic-signal.md
  - docs/architecture/architecture.md
  - composants/hub/internal/commandes
  - composants/hub/internal/notifications
---

# Conception technique des epics E09 et E11 : assistant IA et Signal

> **En repli depuis le 01/01/2027.** VinZ & Caro essaient d'abord [Muse en lecture seule](../arch-epic-essai-muse/arch-epic-essai-muse.md). Aucun code écrit. Décisions AD-1 à AD-12, [ADR-0028](../../../../../docs/architecture/adr/0028-agent-ia-dans-le-hub.md) et [ADR-0029](../../../../../docs/architecture/adr/0029-signal-cli-sur-le-raspberry-pi.md).

**En bref.** Vous écrivez à la maison par Signal. Le hub transmet la demande à Claude, qui choisit parmi quelques outils du hub. Les lumières partent tout de suite ; les volets, le chauffage et les modes attendent votre « oui ». Chaque action va au journal, et l'autre adulte la reçoit. Tout tourne sur le Raspberry Pi. Le hub coupe l'assistant à 3,50 $ hors taxes par mois, soit moins de 4 €.

![Questionner, commander, informer l'autre adulte](mockups/conversation.png)

Valeurs inventées pour l'image.

## Constats

| Constat (01/01/2027) | Conséquence |
| --- | --- |
| signal-cli sur AWS coûterait environ 7,80 $ par mois hors taxes (prix de Paris) | Il tourne sur le Raspberry Pi (AD-1) |
| Il restait au moins 545 Mo de mémoire sur le Raspberry Pi le 23/12/2026. Aucun chiffre fiable trouvé pour signal-cli | Mesure dès la première story, sans IA (AD-1) |
| L'image officielle n'est publiée que pour une architecture ; le projet GitLab d'empaquetage publie une image ARM64 | Image GitLab, épinglée par empreinte (AD-1) |
| Une version de signal-cli de plus de 3 mois peut cesser de marcher | Dependabot chaque semaine, alerte en cas de panne (AD-5) |
| Claude Haiku 5.5 coûte 0,10 $ et 0,50 $ par million de tokens en entrée et en sortie, 20 fois moins que Sonnet 5.6 | Haiku 5.5, seul modèle dans le budget (AD-9) |
| `commandes` est déjà le chemin unique d'une commande, avec journal et refus | L'assistant passe par lui (AD-6) |
| Le journal prévoit déjà la nature `ia` et le canal `signal` | Peu de changements au modèle |

## Vue d'ensemble

```mermaid
flowchart LR
  T[Téléphones<br/>des deux adultes] <-->|messages chiffrés| S((Signal))
  subgraph Pi[Raspberry Pi]
    C[signal-cli<br/>compte de la maison]
    subgraph H[Hub]
      M[messagerie<br/>qui parle ?]
      A[assistant<br/>outils, budget, confirmation]
      K[commandes et journal]
    end
  end
  S <-->|connexion sortante| C
  C <-->|réseau Docker interne| M
  M --> A
  A --> K
  A <-->|HTTPS sortant| IA[API Claude]
  A -.->|si Signal échoue| F[Firebase]
```

```mermaid
sequenceDiagram
  participant P as Personne
  participant H as Hub
  participant I as Claude
  P->>H: « éteins tout et ferme les volets du salon »
  H->>H: expéditeur associé ? message récent ? budget ?
  H->>I: demande, outils, liste des équipements
  I-->>H: lumières : éteindre ; volets du salon : fermer
  H->>H: éteint les lumières, journal
  H->>P: ✓ lumières éteintes ; volets à confirmer
  P->>H: « oui »
  Note over H: sans l'IA
  H->>H: ferme les deux volets, journal
  H->>P: ✓ volets en mouvement
  H->>H: informe l'autre adulte
```

## Signal (E11)

### AD-1 — signal-cli dans la pile du Raspberry Pi
- **Binds:** E11-REQ-08, 09, INV-2, ADR-0029
- **Prevents:** un serveur AWS qui coûterait à lui seul deux fois le budget.
- **Rule:** Un conteneur `nestor-ia-signal`, image ARM64 native, épinglée par empreinte. Aucun port publié : seul le hub le joint, sur un réseau Docker réservé aux deux.
- **Rule:** Les clés du compte sont dans un volume à part. signal-cli reste démarré en permanence : le lancer à chaque lecture écrirait des centaines de mégaoctets par minute sur la carte SD.
- **Rule:** Il ne reçoit les messages que lorsque le hub est connecté. Sinon, ils attendent chez Signal.
- **Rule:** Mémoire bornée dans la pile, pour qu'un excès arrête Signal et jamais le hub. La borne est fixée après mesure.
- **Rule:** La story 1 se termine par 24 heures de mesure. Sous 150 Mo disponibles, Signal passe sur le NAS. À refaire après la bascule Zigbee2MQTT, qui prendra aussi de la mémoire.

### AD-2 — Associer un téléphone par un code
- **Binds:** E11-REQ-02, 04, 07, INV-3
- **Prevents:** un numéro de téléphone dans le dépôt public ou dans une variable.
- **Rule:** `nestor-ia-hub signal associer --profil <alias>` affiche un code valable 10 minutes, utilisable une fois. La personne l'envoie à la maison par Signal ; cinq mauvais codes l'annulent.
- **Rule:** Le hub retient l'identifiant Signal de la personne, pas son numéro, dans un fichier chiffré. Il peut le retirer par `signal dissocier`.
- **Rule:** Seuls les profils `administrateur` et `utilisateur` peuvent être associés.
- **Rule:** Si la clé de sécurité change (téléphone remplacé ou numéro repris), plus aucune demande n'est acceptée avant une nouvelle association.

### AD-3 — Ce que la maison écoute
- **Binds:** E11-REQ-01, 03, 05
- **Rule:** Seulement le texte des personnes associées, 1 000 caractères au plus. Groupes, photos, messages vocaux et liens ne sont pas lus. La dictée du clavier Android suffit pour parler.
- **Rule:** Un inconnu ne reçoit aucune réponse. Les logs en gardent le nombre, jamais le numéro.
- **Rule:** Un message de plus de 2 minutes n'est jamais exécuté : « ferme les volets », envoyé pendant une coupure, ne doit pas agir trois heures plus tard.
- **Rule:** Un même message reçu deux fois n'est traité qu'une fois.

### AD-4 — Une première story sans IA
- **Binds:** E11-REQ-01
- **Prevents:** de construire l'assistant sur un canal qui ne tiendrait pas sur le Raspberry Pi.
- **Rule:** « maison » renvoie le mode, la présence, les températures, les ouvertures et les alertes ; « aide » liste les mots compris. Ces deux mots restent gratuits, et marchent quand l'IA est coupée.

### AD-5 — Le canal se surveille
- **Binds:** E11-REQ-06, INV-9
- **Rule:** Une mesure technique `signal` et une alerte `signal_en_echec` après 1 heure de panne avec internet en marche, comme pour Firebase (E06 AD-50). L'alerte part par Firebase.

## Assistant IA (E09)

### AD-6 — Le hub donne des outils, et garde la main
- **Binds:** E09-REQ-01, 11, INV-4, ADR-0028
- **Prevents:** une action inventée par l'IA, ou un second chemin de commande.

| Outil | Effet | Confirmation |
| --- | --- | --- |
| `lire_maison` | États, températures, ouvertures, mode, phase, présence, pour les pièces demandées | Non |
| `lire_alertes` | Alertes en cours | Non |
| `lire_historique` | Une mesure sur une période | Non |
| `lire_energie` | kWh et euros d'une période | Non |
| `agir` sur une lumière ou un groupe de lumières | Allumer, éteindre, régler l'intensité | **Non** |
| `agir` sur un volet, le chauffage, le mode ou Été | Position, consigne, Normal ou Vacances, Été actif ou non | **Oui** |

- **Rule:** L'IA désigne les équipements par les identifiants que le hub lui donne. Un identifiant ou une valeur inconnus sont refusés par le hub.
- **Rule:** Une action passe par `commandes`, avec les droits de la personne, comme un appui dans l'application.
- **Rule:** C'est le hub qui écrit les lignes « ✓ … », d'après la réponse de l'équipement. L'IA n'écrit que les réponses aux questions : elle ne peut donc pas annoncer une action qui n'a pas eu lieu.

### AD-7 — La confirmation appartient au hub
- **Binds:** E09-REQ-02 à 04, INV-5
- **Prevents:** une IA qui prendrait « vas-y » dans une phrase pour un accord.
- **Rule:** Le type de l'équipement décide, jamais l'IA. Dans une demande mixte, les lumières partent et le reste attend.
- **Rule:** La proposition liste chaque équipement et chaque valeur, et elle est figée. « Oui » exécute exactement cette liste, sans rappeler l'IA.
- **Rule:** Seuls `oui` et `ok` confirment, sans tenir compte des majuscules ni de la ponctuation. `non` annule. Tout autre message annule la proposition et devient une nouvelle demande.
- **Rule:** Seule la personne qui a demandé confirme, dans la même conversation, sous 15 minutes (délai fixé par OQ-12). Un redémarrage du hub annule la proposition.
- **Change :** le PRD disait qu'une commande directe vaut confirmation, volets compris. Votre réponse du 01/01/2027 la remplace : INV-5, OQ-12 et UJ-7 seront corrigés à la validation.

### AD-8 — Tout est tracé, l'autre adulte est informé
- **Binds:** E09-REQ-05 à 07, INV-6

| Ce qui se passe | Journal | Demandeur | Autre adulte |
| --- | --- | --- | --- |
| Action faite, refusée ou en échec | Oui | Réponse Signal | Message Signal |
| Proposition, annulation, délai dépassé | Oui | Réponse Signal | — |
| Question | Nombre et coût | Réponse Signal | — |

- **Rule:** Si Signal refuse le message, ou si l'autre adulte n'est pas associé, l'information part par Firebase, dans la famille silencieuse « À surveiller ». Aucun nouvel APK n'est donc nécessaire.
- **Rule:** Le journal porte la nature `ia`, le canal `signal`, la personne et un `demandeId` qui relie la demande, la confirmation et les commandes.
- **Rule:** Le texte de chaque demande et de la réponse est gardé 90 jours dans MongoDB Atlas, collection `assistant`, pour mesurer OKR-6. Aucun écran ne le montre ; l'administrateur y a accès par son compte Atlas.

### AD-9 — Claude Haiku 5.5
- **Binds:** E09-REQ-08, OKR-6

| Critère | **Haiku 5.5 (proposé)** | Sonnet 5.6 | Opus 5.6 |
| --- | --- | --- | --- |
| Coût estimé d'une demande | 0,0016 $ | 0,03 $ | 0,06 $ |
| 20 demandes par jour, un mois | Environ 1 $ | Environ 18 $ | Environ 37 $ |
| Demandes par mois à 3,50 $ | Environ 2 100 | Environ 110 | Environ 55 |

- **Estimation :** 3 appels par demande, 5 000 tokens de consigne et d'inventaire, 400 tokens écrits par appel. À remplacer par la mesure de la story 1.
- **Rule:** Le modèle et ses prix sont dans `config/assistant.yaml`. Avant la mise en service, 40 phrases réelles de la famille servent d'essai : 85 % au moins doivent être comprises.
- **Rule:** Une demande fait au plus 6 appels. La conversation est oubliée après 15 minutes de silence.

### AD-10 — Deux barrières de dépense
- **Binds:** E09-REQ-08, 09
- **Prevents:** une boucle ou un téléphone volé qui viderait le compte.
- **Rule:** Le hub compte sur disque le coût de chaque appel. Avant d'appeler, il vérifie que le pire cas tient encore sous 3,50 $ hors taxes pour le mois. Ce plafond reste sous 4 € toutes taxes comprises tant que l'euro vaut plus de 1,05 $.
- **Rule:** 100 demandes par jour au plus, toutes personnes confondues. L'administrateur est prévenu à 80 % du plafond.
- **Rule:** Le compte Anthropic est prépayé, sans rechargement automatique : à zéro, l'API refuse.
- **Rule:** Au plafond, « maison » et « aide » répondent encore ; l'application et les scénarios ne changent pas.

### AD-11 — Ce qu'Anthropic voit
- **Binds:** E09-REQ-12, OQ-16
- **Rule:** L'IA reçoit le texte de la demande, les noms des pièces et des équipements, et les valeurs qu'elle demande. Ni nom de personne, ni numéro, ni compte, ni adresse, sauf si vous les écrivez vous-mêmes.
- **À savoir :** « la maison est vide » peut donc lui être transmis si vous posez la question. Anthropic annonce effacer ces échanges sous 30 jours, sauf obligation légale ou abus signalé.

### AD-12 — L'application ensuite
- **Binds:** E09-REQ-13
- **Rule:** Le paquet `assistant` ignore Signal : il reçoit une personne, un canal et un texte. L'application s'y branchera par une route du hub, sans refaire ni les outils, ni la confirmation, ni le budget.
- **Point déjà repéré :** l'accès distant attend 10 secondes au plus. L'application enverra donc sa demande, puis viendra lire la réponse.

## Configuration et données

| Objet | Contenu |
| --- | --- |
| `config/assistant.yaml` | Modèle, prix, plafond du mois, demandes par jour, délai de confirmation |
| `NESTOR_IA_ASSISTANT_CLE` | Clé de l'API Claude. **Secret**, Portainer seulement. Vide : pas d'assistant |
| `NESTOR_IA_SIGNAL_URL` | Adresse interne de signal-cli. Vide : pas de Signal |
| `/donnees/signal.associations`, chiffré | Identifiant Signal, clé de sécurité et profil de chaque personne |
| `/donnees/assistant.json` | Dépense du mois et demandes du jour |
| Volume `nestor-ia-signal` | Clés du compte de la maison. Non sauvegardé : s'il est perdu, le numéro se réinscrit par SMS |
| Journal | `demandeId` en plus ; entrées `assistant` pour proposition, annulation et délai |
| Mesures techniques | `signal`, `assistant` (état et part du budget utilisée) |
| Alertes | `signal_en_echec`, `assistant_budget`, `assistant_en_echec` |

Aucune route d'API n'est ajoutée avant la story de l'application.

## Livraison et étapes humaines

| Étape | Contenu | Il vous faudra |
| --- | --- | --- |
| **1. Signal** (E11, story 1) | Conteneur, association, « maison » et « aide », mesure de la mémoire | Inscrire le numéro : une commande, un captcha, un SMS ou un appel. Puis un code par adulte |
| **2. Questionner** (E09, story 1) | Lectures, budget, essai des 40 phrases | Créer un compte sur la console Claude, prépayer, mettre la clé dans Portainer |
| **3. Commander** (E09, story 2) | Lumières, confirmation, information de l'autre adulte | Essayer chacun une demande |
| **4. Application** (E09, story 3) | À concevoir après l'usage par Signal | — |

- **Attention au numéro :** l'inscrire ici déconnecte le compte Signal qui l'utiliserait déjà sur un téléphone.
- Un code PIN Signal est posé après l'inscription, pour que personne ne reprenne le numéro.
- Sans les variables, rien ne change : chaque PR peut être fusionnée avant ces étapes.
- L'inscription demande un accès au Raspberry Pi. Une session d'agent ne manipule ni la clé, ni le numéro.

## Coût

| Poste | Par mois |
| --- | --- |
| Claude Haiku 5.5, 20 demandes par jour | Environ 1 $ hors taxes ; 3,50 $ au plus |
| signal-cli sur le Raspberry Pi | 0 € |
| AWS, MongoDB Atlas, Firebase | Inchangé |

## Tests et recette

- **Faux signal-cli et fausse API Claude** dans la pile sans internet. Aucun test automatique n'appelle les vrais services.
- **Sécurité :** inconnu, code faux, clé changée, message ancien ou reçu deux fois, invité.
- **Confirmation :** demande mixte, « oui » de l'autre adulte, « oui » après 15 minutes, redémarrage, équipement inconnu proposé par l'IA.
- **Budget :** plafond atteint pendant une demande, redémarrage, changement de mois.
- **Recette :** chacun pose 5 questions et fait 5 demandes depuis l'extérieur ; les dépenses du hub sont comparées à la console Claude.

## Risques

| Risque | Parade |
| --- | --- |
| signal-cli n'est pas officiel : Signal peut le casser | Alerte par Firebase ; l'application reste la voie principale |
| Mémoire insuffisante après la bascule Zigbee2MQTT | Mesure deux fois ; repli sur le NAS |
| Téléphone déverrouillé dans de mauvaises mains | « Oui » exigé, autre adulte informé, `signal dissocier` ; jamais d'accès aux réglages |
| L'IA comprend mal une demande | Lumières seules sans confirmation ; liste exacte avant le reste |

## À vérifier au début du build

- Mémoire et démarrage de l'image ARM64 sur le Raspberry Pi 3. signal-cli copie une bibliothèque d'environ 190 Mo dans `/tmp` au démarrage : ce dossier doit être sur disque, pas en mémoire.
- Comportement exact de signal-cli quand la clé d'un contact change.
- Dependabot suit bien une image du registre GitLab.

## Vérification de conception

- Archify, à modifier après validation : `architecture-hub` (modules `messagerie` et `assistant`), `architecture-globale` (l'agent et Signal quittent AWS), `erd-modele` (association, échange, journal).
- À corriger aussi : `docs/architecture/architecture.md` (§4, §6, §7), le PRD (INV-5, OQ-1, OQ-12, UJ-7), l'initiative (INV-5) et le statut de l'ADR-0003.
- Contrôle d'écart non lancé : aucun code n'est modifié.

Sources lues le 01/01/2027 : [prix de l'API Claude](https://platform.claude.com/docs/en/about-claude/pricing), [crédits prépayés](https://support.claude.com/en/articles/8977456-how-do-i-pay-for-my-claude-api-usage), [durée de conservation](https://privacy.claude.com/en/articles/7996866-how-long-do-you-store-my-organization-s-data), [signal-cli](https://github.com/AsamK/signal-cli), [image ARM64](https://packaging.gitlab.io/signal-cli/installation/docker/), [inscription avec captcha](https://github.com/AsamK/signal-cli/wiki/Registration-with-captcha), [écritures sur disque](https://github.com/bbernhard/signal-cli-rest-api/issues/913). Prix d'EC2 lus dans l'API de tarifs d'AWS.
