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
