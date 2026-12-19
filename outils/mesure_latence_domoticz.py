#!/usr/bin/env python3
"""Mesure la latence de commande de Domoticz sur une lampe (OQ-8, OKR-3).

Alterne On/Off sur un interrupteur, attend que Domoticz rapporte le nouvel état
et chronomètre l'écart. Affiche médiane, 95e centile et maximum en millisecondes.

Aucun secret dans le fichier : hôte, idx et identifiants viennent des arguments
ou de l'environnement (DOMOTICZ_USER, DOMOTICZ_PASSWORD).

Exemple :
    python mesure_latence_domoticz.py --host http://nas:8080 --idx 12 --runs 20
"""
import argparse
import base64
import json
import os
import statistics
import sys
import time
import urllib.parse
import urllib.request

from reseau_local import hote_local


def appel(host, params, auth):
    query = urllib.parse.urlencode(params)
    req = urllib.request.Request(f"{host}/json.htm?{query}")
    if auth:
        req.add_header("Authorization", "Basic " + auth)
    with urllib.request.urlopen(req, timeout=10) as r:
        return json.load(r)


def etat(host, idx, auth):
    data = appel(host, {"type": "command", "param": "getdevices", "rid": idx}, auth)
    return data["result"][0]["Status"]


def main():
    ap = argparse.ArgumentParser(description=__doc__)
    ap.add_argument("--host", required=True, help="ex. http://nas:8080")
    ap.add_argument("--idx", required=True, help="idx Domoticz de la lampe")
    ap.add_argument("--runs", type=int, default=20)
    ap.add_argument("--timeout", type=float, default=10.0, help="secondes par essai")
    args = ap.parse_args()

    try:
        args.host = hote_local(args.host)
    except ValueError as e:
        sys.exit(f"argument invalide : {e}")
    if not args.idx.isdigit():
        sys.exit("argument invalide : --idx doit être un entier")

    user, pwd = os.environ.get("DOMOTICZ_USER"), os.environ.get("DOMOTICZ_PASSWORD")
    auth = base64.b64encode(f"{user}:{pwd}".encode()).decode() if user and pwd else None

    depart = etat(args.host, args.idx, auth)
    cible = "Off" if depart.startswith("On") else "On"
    mesures, echecs = [], 0
    for _ in range(args.runs):
        t0 = time.perf_counter()
        appel(args.host, {"type": "command", "param": "switchlight", "idx": args.idx, "switchcmd": cible}, auth)
        while True:
            if etat(args.host, args.idx, auth).startswith(cible):
                mesures.append((time.perf_counter() - t0) * 1000)
                break
            if time.perf_counter() - t0 > args.timeout:
                echecs += 1
                break
            time.sleep(0.05)
        cible = "Off" if cible == "On" else "On"
        time.sleep(1)

    if not mesures:
        print("Aucune mesure valide.")
        return
    mesures.sort()
    p95 = mesures[min(len(mesures) - 1, int(0.95 * len(mesures)))]
    print(f"essais valides : {len(mesures)}/{args.runs} (échecs : {echecs})")
    print(f"médiane : {statistics.median(mesures):.0f} ms | p95 : {p95:.0f} ms | max : {mesures[-1]:.0f} ms")
    print("Remets la lampe dans son état d'origine :", depart)


if __name__ == "__main__":
    main()
