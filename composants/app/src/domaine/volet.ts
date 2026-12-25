// Curseur de volet : paliers 0, 10, 50 et 100 %, à distance égale, comme dans
// l'application actuelle.

const PALIERS = [0, 10, 50, 100];
const PAS = 1 / (PALIERS.length - 1);

/** Position (0 à 100) pour une place du doigt le long du curseur (0 à 1). */
export function positionDe(place: number): number {
  const p = Math.min(1, Math.max(0, place));
  const i = Math.min(PALIERS.length - 2, Math.floor(p / PAS));
  const part = (p - i * PAS) / PAS;
  return Math.round(PALIERS[i] + part * (PALIERS[i + 1] - PALIERS[i]));
}

/** Place du curseur (0 à 1) d'une position. */
export function placeDe(position: number): number {
  const v = Math.min(100, Math.max(0, position));
  const i = Math.max(0, PALIERS.findIndex((p) => p >= v) - 1);
  return (i + (v - PALIERS[i]) / (PALIERS[i + 1] - PALIERS[i])) * PAS;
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
