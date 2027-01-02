# composants/deconz

Image `vzwingmann/nestor-ia-deconz` du Raspberry Pi (ARM64) : deCONZ en version stable, paquets Debian à jour, et le plugin de [vzwingma/deCONZ-rest-plugin](https://github.com/vzwingma/deCONZ-rest-plugin), compilé et essayé dans ce dépôt, qui ajoute la carte Zigbee (`GET /topology`). Conception : [story 11](../../_bmad-output/initiative-nestor-ia/tickets/epic-socle-du-hub/arch-epic-socle-du-hub/story-11-image-deconz.md).

| Fichier | Rôle |
|---|---|
| `Dockerfile` | version de deCONZ et release du plugin, fixées par empreinte |
| `essai-image.sh` | démarre l'image sans clé Zigbee et vérifie version et `/topology` : `composants/deconz/essai-image.sh <image>` |

Workflow [`deconz.yml`](../../.github/workflows/deconz.yml) :

- **PR** : construction, analyse des vulnérabilités, essai.
- **Fusion** : image publiée et signée, puis PR qui change son empreinte dans `deploy/pi/docker-compose.yml`. Cette PR redémarre deCONZ (Zigbee coupé une à deux minutes) : elle attend l'accord de VinZ & Caro. Tant que la pile n'utilise pas cette image, aucune PR n'est ouverte.
- **Lundi** : PR si le fork a publié une release plus récente ; sinon, nouvelle image si des paquets Debian ont changé.
