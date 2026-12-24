// Appels au hub. Une réponse, quel que soit son statut, ou « null » si le hub
// ne répond pas dans le délai (arch-epic E06, « Story seam contracts »).

export const DELAI_LECTURE = 3000;
export const DELAI_COMMANDE = 8000;

export interface Reponse<T = unknown> {
  statut: number;
  corps: T & { motif?: string };
}

export async function appeler<T>(
  base: string,
  jeton: string,
  chemin: string,
  options: { methode?: 'GET' | 'POST' | 'PUT'; corps?: unknown; delai?: number } = {},
): Promise<Reponse<T> | null> {
  const abandon = new AbortController();
  const minuterie = setTimeout(() => abandon.abort(), options.delai ?? DELAI_LECTURE);
  try {
    const r = await fetch(`${base}/api/v1${chemin}`, {
      method: options.methode ?? 'GET',
      headers: {
        Authorization: `Bearer ${jeton}`,
        ...(options.corps === undefined ? {} : { 'Content-Type': 'application/json' }),
      },
      body: options.corps === undefined ? undefined : JSON.stringify(options.corps),
      signal: abandon.signal,
    });
    return { statut: r.status, corps: await r.json().catch(() => ({})) };
  } catch {
    return null;
  } finally {
    clearTimeout(minuterie);
  }
}
