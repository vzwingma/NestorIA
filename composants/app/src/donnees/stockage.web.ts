// Version web, pour les parcours de test (E06 AD-8) : rien n'y est chiffré.
const CLE = 'nestor-ia.jeton';

export const lireJeton = () => Promise.resolve(localStorage.getItem(CLE));
export const garderJeton = (j: string) => Promise.resolve(localStorage.setItem(CLE, j));
export const effacerJeton = () => Promise.resolve(localStorage.removeItem(CLE));

export function lire<T>(nom: string): Promise<T | null> {
  const v = localStorage.getItem(`nestor-ia.${nom}`);
  return Promise.resolve(v ? (JSON.parse(v) as T) : null);
}

export function garder(nom: string, valeur: unknown): void {
  localStorage.setItem(`nestor-ia.${nom}`, JSON.stringify(valeur));
}
