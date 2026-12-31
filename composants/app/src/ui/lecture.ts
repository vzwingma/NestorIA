// Lecture à la demande de l'historique et de la consommation (E06 AD-86).
import { useRef } from 'react';
import { useMaison, type Valeur } from '../donnees/maison';

/** Une année comparée entre pièces prend quelques secondes. */
const DELAI = 12_000;

// Le hub ne lit qu'un historique à la fois : les demandes se suivent.
let file: Promise<unknown> = Promise.resolve();

async function lire<T>(requete: { current: Valeur['requete'] }, chemin: string, signal: AbortSignal): Promise<T> {
  // Au moment de partir : un choix abandonné n'est pas demandé, et la demande
  // suit le chemin et l'accès du moment (E06-REQ-14, AD-15).
  const suivante = file.then(() => {
    signal.throwIfAborted();
    return requete.current<T>(chemin, { delai: DELAI });
  });
  file = suivante.catch(() => undefined);
  const r = await suivante;
  if (r?.statut !== 200) throw new Error(String(r?.statut ?? 0));
  return r.corps;
}

/** Lu à la demande ; ce qui est définitif reste en mémoire, le reste 5 min. */
export function useLire() {
  const m = useMaison();
  const requete = useRef(m.requete);
  requete.current = m.requete;
  return <T,>(queryKey: unknown[], chemin: string, definitif: (lu: T, quand: number) => boolean) => ({
    queryKey,
    queryFn: ({ signal }: { signal: AbortSignal }) => lire<T>(requete, chemin, signal),
    enabled: m.actif && (m.voie === 'locale' || m.voie === 'distante'),
    staleTime: (q: { state: { data?: T; dataUpdatedAt: number } }) =>
      (q.state.data && definitif(q.state.data, q.state.dataUpdatedAt) ? Infinity : 5 * 60_000),
    gcTime: Infinity,
    retry: false,
    refetchOnWindowFocus: false,
    refetchOnReconnect: false,
  });
}
