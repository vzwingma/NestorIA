import { useState } from 'react';
import { Dimensions, Platform } from 'react-native';
import { vuesTechniques } from '../domaine/technique';
import { useMaison } from './maison';

/** Les vues techniques et le journal sont proposés ici (E06 AD-21, AD-29, AD-71).
 *  Page cachée ou bascule vers AWS : tant que le rôle, la voie ou le réglage ne
 *  sont pas lus, la réponse reste comme elle était. */
export function useTechnique(): boolean {
  const m = useMaison();
  const offertes = vuesTechniques(m.role, Platform.OS === 'web', Dimensions.get('screen'), m.voie, m.maison?.techniqueADistance);
  const connue = !!m.role && (m.voie === 'locale' || (m.voie === 'distante' && m.maison?.techniqueADistance !== undefined));
  const [technique, setTechnique] = useState(false);
  if (connue && technique !== offertes) setTechnique(offertes);
  return technique;
}
