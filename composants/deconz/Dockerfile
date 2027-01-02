# Image deCONZ du Raspberry Pi : image de la communauté, paquets Debian à jour,
# et le plugin du fork vzwingma/deCONZ-rest-plugin, qui ajoute GET /topology.
# Ces quatre valeurs sont changées ensemble par le workflow deconz.yml.
ARG DECONZ_VERSION=2.33.2
ARG DECONZ_EMPREINTE=sha256:3defae1287ecc1a73b68279e12579a5a5e997a83f4ff785fe4bc30f21faf8015
FROM docker.io/deconzcommunity/deconz:${DECONZ_VERSION}@${DECONZ_EMPREINTE}

ARG PLUGIN_RELEASE=v2.33.2-nestor-ia.1
ARG PLUGIN_SHA256=03308d0083916065d6c8b1e40255b3fb6eaf2995fbc2888fa32c92c80c9f452e

RUN apt-get update \
    && apt-get upgrade -y --no-install-recommends \
    && apt-get clean

ADD --chmod=644 --checksum=sha256:${PLUGIN_SHA256} \
    https://github.com/vzwingma/deCONZ-rest-plugin/releases/download/${PLUGIN_RELEASE}/libde_rest_plugin.so \
    /usr/share/deCONZ/plugins/libde_rest_plugin.so
