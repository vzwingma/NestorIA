// Température et humidité d'une pièce ; une mesure ancienne est estompée (E06-REQ-86).
import { StyleSheet, Text, View } from 'react-native';
import type { Releve } from '../domaine/chauffage';
import { s } from './base';

export function Mesure({ releve, grande = false }: Readonly<{ releve: Releve; grande?: boolean }>) {
  const petit = [s.doux, st.petit];
  return (
    <View>
      <Text style={[s.texte, grande ? st.grande : st.moyenne, releve.ancienne ? st.estompee : null]}>{releve.temperature}</Text>
      {!!releve.humidite && <Text style={[petit, releve.ancienne ? st.estompee : null]}>{releve.humidite}</Text>}
      {!!releve.ancienne && <Text style={petit}>{releve.ancienne}</Text>}
    </View>
  );
}

const st = StyleSheet.create({
  grande: { fontSize: 30, fontWeight: '700' },
  moyenne: { fontSize: 22, fontWeight: '700' },
  petit: { fontSize: 13 },
  estompee: { opacity: 0.45 },
});
