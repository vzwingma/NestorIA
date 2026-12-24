// Version web : le stockage du site, qui n'est pas chiffré (E06 AD-17).
import type { Secret } from './stockage';

const cle = (nom: string) => `nestor-ia.${nom}`;

export const lireSecret = (s: Secret) => Promise.resolve(localStorage.getItem(cle(s)));
export const garderSecret = (s: Secret, v: string) => Promise.resolve(localStorage.setItem(cle(s), v));
export const effacerSecret = (s: Secret) => Promise.resolve(localStorage.removeItem(cle(s)));

export function lire<T>(nom: string): Promise<T | null> {
  const v = localStorage.getItem(cle(nom));
  return Promise.resolve(v ? (JSON.parse(v) as T) : null);
}

export function garder(nom: string, valeur: unknown): void {
  localStorage.setItem(cle(nom), JSON.stringify(valeur));
}

export function effacer(nom: string): void {
  localStorage.removeItem(cle(nom));
}
