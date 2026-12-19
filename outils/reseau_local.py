"""Validation des adresses passées aux outils de mesure.

Les outils ne parlent qu'aux machines de la maison (hub, NAS Domoticz) : l'hôte
donné en argument doit être une URL http(s) sans chemin ni identifiants, vers
une adresse privée ou de bouclage, ou un nom de machine local (sans point, ou
en .local / .lan / .home). L'URL est reconstruite à partir des seuls éléments
validés.
"""
import ipaddress
from urllib.parse import urlsplit, urlunsplit

SUFFIXES_LOCAUX = (".local", ".lan", ".home")


def _hote_local(nom):
    try:
        ip = ipaddress.ip_address(nom)
    except ValueError:
        return nom == "localhost" or "." not in nom or nom.endswith(SUFFIXES_LOCAUX)
    return ip.is_private or ip.is_loopback


def hote_local(url):
    """Renvoie l'URL de base validée, ou lève ValueError."""
    parties = urlsplit(url)
    if parties.scheme not in ("http", "https"):
        raise ValueError(f"schéma non autorisé : {url!r} (http ou https)")
    if parties.username or parties.password or parties.path not in ("", "/") or parties.query or parties.fragment:
        raise ValueError(f"hôte attendu sans chemin ni identifiants : {url!r}")
    nom = (parties.hostname or "").lower()
    if not nom or not _hote_local(nom):
        raise ValueError(f"hôte hors du réseau local : {url!r}")
    port = parties.port
    hote = f"[{nom}]" if ":" in nom else nom
    return urlunsplit((parties.scheme, f"{hote}:{port}" if port else hote, "", "", ""))
