// Version web, pour les parcours de test (E06 AD-8) : rien n'y est chiffré.
const CLE = 'nestor-ia.jeton';

export const lireJeton = async () => localStorage.getItem(CLE);
export const garderJeton = async (j: string) => localStorage.setItem(CLE, j);
export const effacerJeton = async () => localStorage.removeItem(CLE);

export async function lire<T>(nom: string): Promise<T | null> {
  const v = localStorage.getItem(`nestor-ia.${nom}`);
  return v ? (JSON.parse(v) as T) : null;
}

export function garder(nom: string, valeur: unknown): void {
  localStorage.setItem(`nestor-ia.${nom}`, JSON.stringify(valeur));
}
