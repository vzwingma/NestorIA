// Volet dessiné à tirer : le dessin est à l'échelle, mais sous 25 % le volet
// avance deux fois moins vite que le doigt, pour régler au pour cent près.
// Au-dessus, il s'arrête tous les 5 %.

const FIN = 25;
const RALENTI = 2;

/** Position (0 à 100) quand le doigt, parti de « depart », est monté de « hausse » (part de la hauteur de la fenêtre). */
export function tirer(depart: number, hausse: number): number {
  const course = (depart <= FIN ? depart * RALENTI : FIN * RALENTI + depart - FIN) + hausse * 100;
  const position = course <= FIN * RALENTI ? Math.round(course / RALENTI) : FIN + Math.round((course - FIN * RALENTI) / 5) * 5;
  return Math.min(100, Math.max(0, position));
}

export type SensVolet = 'ouvre' | 'ferme';

export const sensDe = (cible: number, position: number | undefined): SensVolet =>
  cible > (position ?? 49) ? 'ouvre' : 'ferme';

/** Lattes pleines, de haut en bas ; position : 0 fermé, 100 ouvert. */
export function lattesPleines(position: number | undefined, mixte: boolean, mouvement?: { sens: SensVolet; pas: number }): boolean[] {
  let nombre = 3;
  if (mouvement) nombre = mouvement.sens === 'ferme' ? mouvement.pas : 3 - mouvement.pas;
  else if (mixte) return [true, false, true];
  else if (position === 100) nombre = 0;
  else if (position !== undefined && position > 0) nombre = position < 50 ? 2 : 1;
  return [0, 1, 2].map((i) => i < nombre);
}
