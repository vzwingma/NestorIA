import * as Haptics from 'expo-haptics';
import { useEffect, useState } from 'react';
import { ActivityIndicator, Animated, Platform, Pressable, StyleSheet, Text, View } from 'react-native';
import { c } from '../theme';
import { Icone, relief, type NomIcone } from './base';

// Hachures d'une tuile coupée au mur : rien à signaler, mais rien à commander.
const HACHURES = Array.from({ length: 14 }, (_, i) => i * 22 - 110);

/** L'icône va et vient tant que le volet bouge. */
function Mouvement({ icone, couleur }: Readonly<{ icone: NomIcone; couleur: string }>) {
  const [pas] = useState(() => new Animated.Value(0));
  useEffect(() => {
    const aller = (toValue: number) => Animated.timing(pas, { toValue, duration: 500, useNativeDriver: Platform.OS !== 'web' });
    const boucle = Animated.loop(Animated.sequence([aller(1), aller(0)]));
    boucle.start();
    return () => boucle.stop();
  }, [pas]);
  return (
    <Animated.View testID="en-mouvement" style={[s.animee, { transform: [{ translateY: pas.interpolate({ inputRange: [0, 1], outputRange: [-3, 3] }) }] }]}>
      <Icone name={icone} size={24} color={couleur} />
    </Animated.View>
  );
}

export function Tuile({
  nom, etat, icone, fond = c.surface, encre = c.encre, attente, bloquee, coupee = false, enMouvement = false, onPress, onLongPress,
}: Readonly<{
  nom: string;
  etat: string;
  icone: NomIcone;
  fond?: string;
  encre?: string;
  attente: boolean;
  bloquee: boolean;
  coupee?: boolean;
  enMouvement?: boolean;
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
      style={[s.tuile, coupee ? s.coupee : [relief, { backgroundColor: fond }]]}
    >
      {coupee && (
        <View testID="hachures" pointerEvents="none" style={s.hachures}>
          {HACHURES.map((x) => (
            <View key={x} style={[s.trait, { left: x }]} />
          ))}
        </View>
      )}
      {attente && <ActivityIndicator color={encre} />}
      {!attente && enMouvement && <Mouvement icone={icone} couleur={encre} />}
      {!attente && !enMouvement && <Icone name={icone} size={24} color={encre} />}
      <Text numberOfLines={2} style={[s.nom, { color: encre }]}>{nom}</Text>
      <Text numberOfLines={2} style={[s.etat, { color: encre }]}>{etat}</Text>
    </Pressable>
  );
}

const s = StyleSheet.create({
  // Même largeur et même hauteur pour toutes (nom sur deux lignes au plus).
  tuile: { width: '31.5%', minHeight: 136, borderRadius: 14, padding: 10, gap: 4 },
  animee: { alignSelf: 'flex-start' },
  nom: { fontSize: 14, lineHeight: 18, fontWeight: '600', minHeight: 36 },
  etat: { fontSize: 13 },
  coupee: { backgroundColor: 'transparent', borderWidth: 1, borderStyle: 'dashed', borderColor: c.encreDouce, overflow: 'hidden' },
  hachures: { position: 'absolute', top: 0, right: 0, bottom: 0, left: 0 },
  trait: { position: 'absolute', top: -60, width: 5, height: 280, backgroundColor: 'rgba(255,255,255,0.07)', transform: [{ rotate: '45deg' }] },
});
