# Images du hub NestorIA (docs/deploiement.md).
#
#   docker build -f hub/Dockerfile --target hub -t nestoria-hub .
#   docker build -f hub/Dockerfile --target sim -t nestoria-sim .
#
# Contexte = racine du dépôt (.dockerignore) : la configuration config/ est
# copiée dans l'image et signée avec le code (Portainer Community ne monte pas
# de chemin du dépôt). Modifier un YAML = une nouvelle image par la CI.
#
# Construction croisée : le compilateur tourne sur l'architecture de la machine
# de construction et produit un binaire statique pour la cible (arm64 pour le
# Raspberry Pi, amd64 pour la CI). Images finales distroless, sans shell,
# utilisateur non root (65532).

FROM --platform=$BUILDPLATFORM golang:1.26-alpine AS construction
ARG TARGETOS TARGETARCH
ARG VERSION=dev
WORKDIR /src
COPY hub/go.mod hub/go.sum ./
RUN go mod download
COPY hub/cmd ./cmd
COPY hub/internal ./internal
COPY config /sortie/config
RUN CGO_ENABLED=0 GOOS=$TARGETOS GOARCH=$TARGETARCH \
    go build -trimpath -ldflags "-s -w -X main.version=$VERSION" -o /sortie/ ./cmd/... \
 && mkdir -p /sortie/donnees

FROM gcr.io/distroless/static-debian12:nonroot AS hub
LABEL org.opencontainers.image.title="nestoria-hub" \
      org.opencontainers.image.description="Hub local NestorIA : API locale et pilotage des équipements" \
      org.opencontainers.image.source="https://github.com/vzwingma/NestorIA"
COPY --from=construction /sortie/nestoria-hub /nestoria-hub
COPY --from=construction /sortie/config /config
# Volume de données (clé des jetons, journal), propriété de l'utilisateur non root.
COPY --from=construction --chown=65532:65532 /sortie/donnees /donnees
ENV NESTORIA_CONFIG=/config \
    NESTORIA_DONNEES=/donnees \
    NESTORIA_ECOUTE=:8080 \
    NESTORIA_BROKER=tcp://mosquitto:1883
VOLUME ["/donnees"]
EXPOSE 8080
USER 65532:65532
ENTRYPOINT ["/nestoria-hub"]
CMD ["serve"]

FROM gcr.io/distroless/static-debian12:nonroot AS sim
LABEL org.opencontainers.image.title="nestoria-sim" \
      org.opencontainers.image.description="Simulateur Zigbee2MQTT des équipements sim_ de NestorIA (tests)" \
      org.opencontainers.image.source="https://github.com/vzwingma/NestorIA"
COPY --from=construction /sortie/nestoria-sim /nestoria-sim
COPY --from=construction /sortie/config /config
ENV NESTORIA_CONFIG=/config \
    NESTORIA_BROKER=tcp://mosquitto:1883
USER 65532:65532
ENTRYPOINT ["/nestoria-sim"]
