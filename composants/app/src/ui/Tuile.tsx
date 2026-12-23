import * as Haptics from 'expo-haptics';
import { ActivityIndicator, Pressable, StyleSheet, Text } from 'react-native';
import { c } from '../theme';
import { Icone, relief, type NomIcone } from './base';

export function Tuile({
  nom, etat, icone, fond = c.surface, encre = c.encre, attente, bloquee, onPress, onLongPress,
}: Readonly<{
  nom: string;
  etat: string;
  icone: NomIcone;
  fond?: string;
  encre?: string;
  attente: boolean;
  bloquee: boolean;
  onPress: () => void;
  onLongPress?: () => void;
}>) {
  return (
    <Pressable
      accessibilityRole="button"
      accessibilityLabel={`${nom}, ${etat}`}
      accessibilityState={{ disabled: bloquee, busy: attente }}
      accessibilityActions={onLongPress ? [{ name: 'longpress', label: 'Régler' }] : undefined}
      onAccessibilityAction={(e) => e.nativeEvent.actionName === 'longpress' && onLongPress?.()}
      disabled={bloquee}
      onPress={() => {
        if (attente) return;
        void Haptics.selectionAsync().catch(() => {});
        onPress();
      }}
      onLongPress={onLongPress}
      style={[s.tuile, relief, { backgroundColor: fond }]}
    >
      {attente ? <ActivityIndicator color={encre} /> : <Icone name={icone} size={24} color={encre} />}
      <Text numberOfLines={2} style={[s.nom, { color: encre }]}>{nom}</Text>
      <Text numberOfLines={2} style={[s.etat, { color: encre }]}>{etat}</Text>
    </Pressable>
  );
}

const s = StyleSheet.create({
  // Même largeur et même hauteur pour toutes (nom sur deux lignes au plus).
  tuile: { width: '31.5%', minHeight: 136, borderRadius: 14, padding: 10, gap: 4 },
  nom: { fontSize: 14, lineHeight: 18, fontWeight: '600', minHeight: 36 },
  etat: { fontSize: 13 },
});
