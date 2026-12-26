# Images du hub NestorIA (docs/exploitation/deploiement.md).
#
#   docker build -f composants/hub/Dockerfile --target hub -t nestor-ia-hub .
#   docker build -f composants/hub/Dockerfile --target hub-tests -t nestor-ia-hub-tests .
#   docker build -f composants/hub/Dockerfile --target sim -t nestor-ia-sim .
#
# Contexte = racine du dépôt (.dockerignore) : les configurations sont copiées
# dans l'image et signées avec le code (Portainer Community ne monte pas de
# chemin du dépôt). Modifier un YAML = une nouvelle image par la CI.
# AD-7 : une image par usage, aucune donnée de test dans l'image de production.
#   hub        image de production (publiée) : la maison seule, config/ en /config ;
#   hub-tests  image de test (jamais publiée) : la même image hub, plus la
#              maison simulée tests/config/ en /config-tests, choisie par défaut ;
#   sim        simulateurs des tests (Zigbee2MQTT et faux deCONZ, fausse Freebox, fausse box Tydom).
#
# Construction croisée : le compilateur tourne sur l'architecture de la machine
# de construction et produit un binaire statique pour la cible (arm64 pour le
# Raspberry Pi, amd64 pour la CI). Images finales distroless, sans shell,
# utilisateur non root (65532).

FROM --platform=$BUILDPLATFORM golang:1.27-alpine AS construction
ARG TARGETOS TARGETARCH
ARG VERSION=dev
WORKDIR /src
COPY composants/hub/go.mod composants/hub/go.sum ./
RUN go mod download
COPY composants/hub/cmd ./cmd
COPY composants/hub/internal ./internal
COPY config /sortie/config
COPY tests/config /sortie/config-tests
RUN CGO_ENABLED=0 GOOS=$TARGETOS GOARCH=$TARGETARCH \
    go build -trimpath -ldflags "-s -w -X main.version=$VERSION" -o /sortie/ ./cmd/... \
 && mkdir -p /sortie/donnees

FROM gcr.io/distroless/static-debian12:nonroot AS hub
LABEL org.opencontainers.image.title="nestor-ia-hub" \
      org.opencontainers.image.description="Hub local NestorIA : API locale et pilotage des équipements" \
      org.opencontainers.image.source="https://github.com/vzwingma/NestorIA"
COPY --from=construction /sortie/nestor-ia-hub /nestor-ia-hub
# Relais de chiffrement vers la box Tydom, lancé par le hub (ADR-0007) : seul
# programme de l'image à accepter la clé courte de la box.
COPY --from=construction /sortie/nestor-ia-tydom-tls /nestor-ia-tydom-tls
COPY --from=construction /sortie/config /config
# Volume de données (clé des jetons, journal), propriété de l'utilisateur non root.
COPY --from=construction --chown=65532:65532 /sortie/donnees /donnees
ENV NESTOR_IA_CONFIG=/config \
    NESTOR_IA_DONNEES=/donnees \
    NESTOR_IA_ECOUTE=:8080 \
    NESTOR_IA_BROKER=tcp://mosquitto:1883
VOLUME ["/donnees"]
EXPOSE 8080 8443
USER 65532:65532
ENTRYPOINT ["/nestor-ia-hub"]
CMD ["serve"]

# Image de test : couches de l'image hub inchangées (même binaire testé que
# celui publié), plus la maison simulée. Construite par la CI pour la pile e2e,
# jamais publiée sur Docker Hub.
FROM hub AS hub-tests
LABEL org.opencontainers.image.title="nestor-ia-hub-tests" \
      org.opencontainers.image.description="Hub NestorIA pour les tests de bout en bout : maison simulée (tests/config/), non publié"
COPY --from=construction /sortie/config-tests /config-tests
ENV NESTOR_IA_CONFIG=/config-tests

FROM gcr.io/distroless/static-debian12:nonroot AS sim
LABEL org.opencontainers.image.title="nestor-ia-sim" \
      org.opencontainers.image.description="Simulateurs de NestorIA pour les tests : Zigbee2MQTT (équipements sim_) et faux deCONZ" \
      org.opencontainers.image.source="https://github.com/vzwingma/NestorIA"
COPY --from=construction /sortie/nestor-ia-sim /nestor-ia-sim
COPY --from=construction /sortie/config-tests /config-tests
# « nestor-ia-sim freebox » : fausse Freebox ; « nestor-ia-sim » : équipements sim_ ; « nestor-ia-sim deconz » : faux
# deCONZ sur le port 9102 (REST et WebSocket).
ENV NESTOR_IA_CONFIG=/config-tests \
    NESTOR_IA_BROKER=tcp://mosquitto:1883
EXPOSE 9102
USER 65532:65532
ENTRYPOINT ["/nestor-ia-sim"]
