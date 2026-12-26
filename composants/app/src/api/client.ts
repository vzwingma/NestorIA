// Appels au hub. Une réponse, quel que soit son statut, ou « null » si le hub
// ne répond pas dans le délai (arch-epic E06, « Story seam contracts »).

export const DELAI_LECTURE = 3000;
export const DELAI_COMMANDE = 8000;
// À distance : au-delà des 10 s d'attente de l'API distante (E05 AD-21).
export const DELAI_LECTURE_DISTANTE = 8000;
export const DELAI_COMMANDE_DISTANTE = 14_000;

export interface Reponse<T = unknown> {
  statut: number;
  corps: T & { motif?: string };
}

export interface Options {
  methode?: 'GET' | 'POST' | 'PUT';
  corps?: unknown;
  delai?: number;
  /** Appelée sans réponse : délai dépassé, ou requête jamais partie. */
  surEchec?: (delaiDepasse: boolean) => void;
}

export async function appeler<T>(
  base: string,
  jeton: string,
  chemin: string,
  options: Options = {},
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
    options.surEchec?.(abandon.signal.aborted);
    return null;
  } finally {
    clearTimeout(minuterie);
  }
}
