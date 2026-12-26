// Adresses de l'accès distant, posées à côté du site par sa publication
// (outils/preparer-web.mjs). Absentes des parcours de test en local.
import { lireDistant, type Distant } from '../domaine/acces';
import * as stockage from './stockage';

export async function chargerDistant(): Promise<Distant | null> {
  try {
    const d = lireDistant(await (await fetch('/acces.json')).json());
    if (d) stockage.garder('acces', d);
    return d;
  } catch {
    // Sans réseau : les adresses déjà connues.
    return lireDistant(await stockage.lire('acces'));
  }
}
