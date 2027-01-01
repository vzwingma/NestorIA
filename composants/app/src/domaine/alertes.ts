// Une ouverture, un seul point à surveiller (E06 AD-105).
import type { Alerte, Equipement } from './types';

/** Alerte à l'écran ; `reunie` : identifiant de celle qu'elle contient, qu'une notification peut viser. */
export type AlerteAffichee = Alerte & { reunie?: string };

/** Réunit « restée ouverte » et « maison vide » quand elles sont en cours pour la
 *  même ouverture : la fermeture résout les deux, c'est donc la même. */
export function reunirOuvertures(alertes: Alerte[], equipements: Equipement[]): AlerteAffichee[] {
  const passages = new Map(
    alertes.filter((a) => a.type === 'ouverture_maison_vide' && a.etat === 'ouverte' && a.cible).map((a) => [a.cible!.id, a]),
  );
  const reunies = new Set<string>();
  const liste = alertes.map((a): AlerteAffichee => {
    const passage = a.type === 'ouverture_oubliee' && a.etat === 'ouverte' && a.cible ? passages.get(a.cible.id) : undefined;
    if (!passage) return a;
    reunies.add(passage.id);
    const nom = equipements.find((e) => e.id === a.cible!.id)?.nom ?? 'Équipement inconnu';
    return { ...a, message: `${nom} : ouverte maison vide, restée ouverte.`, depuis: premiere(a.depuis, passage.depuis), reunie: passage.id };
  });
  return liste.filter((a) => !reunies.has(a.id));
}

/** La plus ancienne des deux heures : après un redémarrage, le hub peut dater l'oubli plus tard. */
function premiere(a?: string, b?: string): string | undefined {
  if (!a || !b) return a ?? b;
  return Date.parse(b) < Date.parse(a) ? b : a;
}
