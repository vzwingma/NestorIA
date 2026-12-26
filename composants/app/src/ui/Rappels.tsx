// « Laisser ouvert », là où l'on voit l'ouverture (E06 AD-56).
import { Text } from 'react-native';
import { suiteRappels } from '../domaine/affichage';
import { suffit } from '../domaine/role';
import type { Alerte } from '../domaine/types';
import { useMaison } from '../donnees/maison';
import { Bouton, s } from './base';

export function Rappels({ alerte }: Readonly<{ alerte: Alerte }>) {
  const m = useMaison();
  const suite = suiteRappels(alerte);
  if (!suite || !suffit(m.role, 'utilisateur')) return null;
  if ('texte' in suite) return <Text style={s.doux}>{suite.texte}</Text>;
  return <Bouton titre="Laisser ouvert" desactive={m.injoignable || m.attente.has(alerte.id)} onPress={() => void m.laisserOuvert(alerte)} />;
}
