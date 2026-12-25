// Place offerte aux écrans : un invité garde ceux du téléphone, même sur un
// grand écran (E07 AD-7).
import { useWindowDimensions } from 'react-native';
import { useMaison } from '../donnees/maison';

export const LARGEUR_INVITE = 480;

export function useFenetre(): { width: number; height: number; fontScale: number } {
  const { width, height, fontScale } = useWindowDimensions();
  const invite = useMaison().role === 'invite';
  return { width: invite ? Math.min(width, LARGEUR_INVITE) : width, height, fontScale };
}
