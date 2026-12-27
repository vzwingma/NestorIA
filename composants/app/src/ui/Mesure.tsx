// Température et humidité d'une pièce ; une mesure peu fiable est estompée (E06-REQ-86).
import type { ReactNode } from 'react';
import { StyleSheet, Text, View } from 'react-native';
import type { Releve } from '../domaine/chauffage';
import { c } from '../theme';
import { Icone, s } from './base';

/** Une valeur, estompée et suivie d'une petite icône si elle n'est pas fiable. */
export function Douteuse({ si, couleur = c.attention, children }: Readonly<{ si: boolean; couleur?: string; children: ReactNode }>) {
  if (!si) return children;
  return (
    <View testID="douteuse" style={st.ligne}>
      <View style={st.estompee}>{children}</View>
      <Icone name="clock-alert-outline" size={14} color={couleur} accessibilityLabel="Mesure peu fiable" />
    </View>
  );
}

export function Mesure({ releve, grande = false }: Readonly<{ releve: Releve; grande?: boolean }>) {
  return (
    <View>
      <Douteuse si={releve.douteuse}>
        <Text style={[s.texte, grande ? st.grande : st.moyenne]}>{releve.temperature ?? 'Inconnu'}</Text>
      </Douteuse>
      {!!releve.humidite && <Text style={[s.doux, st.petit, releve.douteuse && st.estompee]}>{releve.humidite}</Text>}
    </View>
  );
}

const st = StyleSheet.create({
  grande: { fontSize: 30, fontWeight: '700' },
  moyenne: { fontSize: 22, fontWeight: '700' },
  petit: { fontSize: 13 },
  ligne: { flexDirection: 'row', alignItems: 'center', gap: 4 },
  estompee: { opacity: 0.45 },
});
