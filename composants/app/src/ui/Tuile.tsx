import * as Haptics from 'expo-haptics';
import { type ComponentProps, useContext, useState } from 'react';
import { ActivityIndicator, Pressable, StyleSheet, Text, View } from 'react-native';
import { c } from '../theme';
import { Accent, Icone, relief, vise, type NomIcone } from './base';
import { IconeVolet } from './IconeVolet';

/** Écart entre deux hachures. */
const PAS = 22;

/** Hachures d'une tuile coupée au mur : rien à signaler, mais rien à commander.
 *  Leur nombre suit la taille de la tuile, bien plus large sur ordinateur. */
function Hachures() {
  const [{ width, height }, setTaille] = useState({ width: 0, height: 0 });
  // Penché à 45°, un trait déborde de la demi-hauteur de chaque côté.
  const nombre = width ? Math.ceil((width + height) / PAS) + 1 : 0;
  const longueur = height * 1.5 + 10;
  return (
    <View testID="hachures" pointerEvents="none" style={s.hachures} onLayout={(e) => setTaille(e.nativeEvent.layout)}>
      {Array.from({ length: nombre }, (_, i) => i * PAS - height / 2).map((x) => (
        <View key={x} style={[s.trait, { left: x, height: longueur, top: (height - longueur) / 2 }]} />
      ))}
    </View>
  );
}

export function Tuile({
  nom, etat, icone, fond = c.surface, encre = c.encre, attente, bloquee, coupee = false, volet, volets, onPress, onLongPress,
}: Readonly<{
  nom: string;
  etat: string;
  icone: NomIcone;
  fond?: string;
  encre?: string;
  attente: boolean;
  bloquee: boolean;
  coupee?: boolean;
  /** Un volet montre ses lattes à la place de l'icône. */
  volet?: Omit<ComponentProps<typeof IconeVolet>, 'couleur'>;
  /** Une tuile de groupe de volets montre chacun d'eux. */
  volets?: ({ id: string } & Omit<ComponentProps<typeof IconeVolet>, 'couleur'>)[];
  onPress: () => void;
  onLongPress?: () => void;
}>) {
  const accent = useContext(Accent);
  // Sur une tuile déjà à la couleur du profil, le contour visé est blanc.
  const contour = fond === accent.fond ? c.blanc : accent.fond;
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
      style={(e) => [
        s.tuile, coupee ? s.coupee : [relief, { backgroundColor: fond }],
        !bloquee && vise(e) && [s.visee, { borderColor: contour }],
      ]}
    >
      {coupee && <Hachures />}
      {attente && <ActivityIndicator color={encre} />}
      {!attente && volet && <IconeVolet couleur={encre} {...volet} />}
      {!attente && volets && <View style={s.volets}>{volets.map(({ id, ...v }) => <IconeVolet key={id} couleur={encre} petit={volets.length > 3} {...v} />)}</View>}
      {!attente && !volet && !volets && <Icone name={icone} size={24} color={encre} />}
      <Text numberOfLines={2} style={[s.nom, { color: encre }]}>{nom}</Text>
      <Text numberOfLines={2} style={[s.etat, { color: encre }]}>{etat}</Text>
    </Pressable>
  );
}

const s = StyleSheet.create({
  // Même largeur et même hauteur pour toutes (nom sur deux lignes au plus).
  // Au-delà de trois volets, de petites icônes tiennent sur une ligne, à la même hauteur.
  volets: { flexDirection: 'row', flexWrap: 'wrap', alignItems: 'center', minHeight: 24, gap: 6 },
  tuile: { width: '31.5%', minHeight: 136, borderRadius: 14, padding: 10, gap: 4 },
  visee: { borderWidth: 2, padding: 9, elevation: 8 },
  nom: { fontSize: 14, lineHeight: 18, fontWeight: '600', minHeight: 36 },
  etat: { fontSize: 13 },
  coupee: { backgroundColor: 'transparent', borderWidth: 1, borderStyle: 'dashed', borderColor: c.encreDouce, overflow: 'hidden' },
  hachures: { position: 'absolute', top: 0, right: 0, bottom: 0, left: 0 },
  trait: { position: 'absolute', width: 5, backgroundColor: 'rgba(255,255,255,0.07)', transform: [{ rotate: '45deg' }] },
});
