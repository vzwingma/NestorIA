# Vue publiée du hub, tirée de candidate.json, qui reste complet pour le
# contrôle d'écart. Au-delà de 64 liens, Archify ne sait plus placer le schéma :
# on ne dessine ni les liens vers le Modèle, ni la maison simulée.
.components |= map(select(.id != "sim"))
| .connections |= map(select(.to != "modele" and .from != "sim"))
| .cards += [{
    dot: "violet",
    title: "Non dessiné",
    items: [
      "Presque tous les paquets utilisent le Modèle : ces liens ne sont pas tracés.",
      "La maison simulée (nestor-ia-sim), qui sert aux tests, n'est pas montrée."
    ]
  }]
