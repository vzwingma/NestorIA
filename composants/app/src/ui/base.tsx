import { MaterialCommunityIcons as Icone } from '@expo/vector-icons';
import type { ComponentProps, ReactNode } from 'react';
import { Modal, Pressable, StyleSheet, Text, View } from 'react-native';
import { c } from '../theme';

export type NomIcone = ComponentProps<typeof Icone>['name'];
export { MaterialCommunityIcons as Icone } from '@expo/vector-icons';

export function Bouton({
  titre,
  onPress,
  fond = c.controle,
  encre = c.encre,
  desactive = false,
}: Readonly<{ titre: string; onPress: () => void; fond?: string; encre?: string; desactive?: boolean }>) {
  return (
    <Pressable
      accessibilityRole="button"
      accessibilityState={{ disabled: desactive }}
      disabled={desactive}
      onPress={onPress}
      style={[s.bouton, { backgroundColor: fond, opacity: desactive ? 0.45 : 1 }]}
    >
      <Text style={[s.texteBouton, { color: encre }]}>{titre}</Text>
    </Pressable>
  );
}

/** Panneau au bas de l'écran ; le retour Android le ferme. */
export function Feuille({ titre, fermer, children }: Readonly<{ titre: string; fermer: () => void; children: ReactNode }>) {
  return (
    <Modal transparent animationType="slide" onRequestClose={fermer}>
      <Pressable accessibilityLabel="Fermer le panneau" style={s.voile} onPress={fermer} />
      <View style={s.feuille}>
        <Text style={s.titreFeuille}>{titre}</Text>
        {children}
      </View>
    </Modal>
  );
}

export const s = StyleSheet.create({
  bouton: { minHeight: 48, borderRadius: 14, paddingHorizontal: 16, alignItems: 'center', justifyContent: 'center' },
  texteBouton: { fontSize: 15, fontWeight: '700' },
  voile: { flex: 1, backgroundColor: 'rgba(0,0,0,0.55)' },
  feuille: { backgroundColor: c.bandeau, borderTopLeftRadius: 22, borderTopRightRadius: 22, padding: 24, gap: 14 },
  titreFeuille: { color: c.encre, fontSize: 22, fontWeight: '700' },
  texte: { color: c.encre, fontSize: 15 },
  doux: { color: c.encreDouce, fontSize: 14 },
  section: { color: c.encre, fontSize: 18, fontWeight: '700' },
  titre: { color: c.encre, fontSize: 27, fontWeight: '700' },
  carte: { backgroundColor: c.surface, borderRadius: 20, padding: 14, gap: 10 },
  ligne: { flexDirection: 'row', gap: 8, alignItems: 'center', flexWrap: 'wrap' },
  ecran: { padding: 16, gap: 14 },
});
