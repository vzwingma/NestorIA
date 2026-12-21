#!/usr/bin/env python3
"""Mesure la latence de commande du hub NestorIA (OKR-3, E01-REQ-09).

Alterne marche/arrêt sur un équipement par l'API locale et chronomètre, pour
chaque commande, le délai vu du client (aller-retour HTTP) et le délai
enregistré par le hub (réception → accusé de l'équipement, champ delaiMs).
Affiche médiane, 95e centile et maximum ; code de sortie 1 si le p95 client
dépasse la cible (160 ms par défaut, jamais plus lent que Domoticz).

Le jeton vient de l'environnement (NESTOR_IA_JETON), jamais des arguments.

Exemple, sur le Raspberry Pi, câble internet de la Freebox débranché :
    export NESTOR_IA_JETON="$(docker exec nestor-ia-hub /nestor-ia-hub \\
        jeton emettre --sujet vinz --appareil mesure)"
    python3 mesure_latence_hub.py --host http://127.0.0.1:8080 --runs 100 \\
        --equipement 01a29939-22a8-78e8-8f4b-94ecc5b99574  # Prise Veilleuse Bébé
"""
import argparse
import json
import os
import statistics
import sys
import time
import urllib.error
import urllib.request
import uuid

from reseau_local import hote_local


def commander(host, equipement, valeur, jeton, timeout):
    corps = json.dumps({"capacite": "marche", "valeur": valeur}).encode()
    req = urllib.request.Request(
        f"{host}/api/v1/equipements/{equipement}/commandes",
        data=corps,
        method="POST",
        headers={"Content-Type": "application/json", "Authorization": f"Bearer {jeton}"},
    )
    with urllib.request.urlopen(req, timeout=timeout) as r:
        return json.load(r)


def p95(valeurs):
    v = sorted(valeurs)
    return v[max(0, -(-95 * len(v) // 100) - 1)]


def main():
    ap = argparse.ArgumentParser(description=__doc__, formatter_class=argparse.RawDescriptionHelpFormatter)
    ap.add_argument("--host", default="http://127.0.0.1:8080")
    ap.add_argument(
        "--equipement",
        required=True,
        help="UUID de l'équipement commandé, pris dans la configuration chargée par le hub "
        "(config/equipements.yaml sur le Pi, tests/config/equipements.yaml dans la pile de tests)",
    )
    ap.add_argument("--runs", type=int, default=100)
    ap.add_argument("--timeout", type=float, default=5.0, help="secondes par commande")
    ap.add_argument("--cible", type=float, default=160.0, help="p95 maximal en ms")
    args = ap.parse_args()

    try:
        args.host = hote_local(args.host)
        args.equipement = str(uuid.UUID(args.equipement))
    except ValueError as e:
        sys.exit(f"argument invalide : {e}")

    jeton = os.environ.get("NESTOR_IA_JETON")
    if not jeton:
        sys.exit("NESTOR_IA_JETON absent (jeton d'appareil émis par « nestor-ia-hub jeton emettre »)")

    client, hub, echecs = [], [], 0
    for i in range(args.runs):
        t0 = time.perf_counter()
        try:
            r = commander(args.host, args.equipement, i % 2 == 0, jeton, args.timeout)
        except (urllib.error.URLError, TimeoutError) as e:
            echecs += 1
            print(f"commande {i + 1} en échec : {e}", file=sys.stderr)
            continue
        client.append((time.perf_counter() - t0) * 1000)
        hub.append(r["delaiMs"])

    if not client:
        sys.exit("aucune commande confirmée")
    for nom, v in (("client (aller-retour HTTP)", client), ("hub (réception → accusé)", hub)):
        print(f"{nom:28s} médiane {statistics.median(v):7.1f} ms   p95 {p95(v):7.1f} ms   max {max(v):7.1f} ms")
    print(f"{len(client)} confirmations, {echecs} échecs")
    ok = echecs == 0 and p95(client) <= args.cible
    print(("OK" if ok else "HORS CIBLE") + f" : p95 client {p95(client):.1f} ms, cible ≤ {args.cible:.0f} ms")
    sys.exit(0 if ok else 1)


if __name__ == "__main__":
    main()
