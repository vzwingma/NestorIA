// Intensité d'une lumière : une ampoule qui se remplit. On la tire ou on la
// touche à la hauteur voulue, et la commande part au doigt levé.
import { useRef, useState } from 'react';
import { PanResponder, StyleSheet, Text, View } from 'react-native';
import Svg, { ClipPath, Defs, G, Path, Rect } from 'react-native-svg';
import { c } from '../theme';

const LARGEUR = 200;
const HAUTEUR = 280;
/** Haut et bas du verre : la course, de 100 % à 0 %. */
const HAUT = 6;
const BAS = 212;
const VERRE = 'M100 6C48 6 12 44 12 94c0 32 18 52 32 70 12 16 18 28 18 48h76c0-20 6-32 18-48 14-18 32-38 32-70C188 44 152 6 100 6Z';

export function AmpouleARegler({
  valeur, mixte = false, allumee, accent, choisir,
}: Readonly<{ mixte?: boolean; valeur: number; allumee: boolean; accent: string; choisir: (v: number) => void }>) {
  const [geste, setGeste] = useState<number | null>(null);
  // Un seul PanResponder : recréé à chaque rendu, il perd le geste en cours.
  const vif = useRef({ haut: 0, choisir });
  vif.current.choisir = choisir;
  const [main] = useState(() => {
    const sous = (pageY: number) => Math.round(Math.min(1, Math.max(0, (BAS - (pageY - vif.current.haut)) / (BAS - HAUT))) * 100);
    return PanResponder.create({
      onStartShouldSetPanResponder: () => true,
      onMoveShouldSetPanResponder: () => true,
      onPanResponderTerminationRequest: () => false,
      onPanResponderGrant: (e) => {
        vif.current.haut = e.nativeEvent.pageY - e.nativeEvent.locationY;
        setGeste(sous(e.nativeEvent.pageY));
      },
      onPanResponderMove: (e) => setGeste(sous(e.nativeEvent.pageY)),
      onPanResponderRelease: (e) => {
        vif.current.choisir(sous(e.nativeEvent.pageY));
        setGeste(null);
      },
      onPanResponderTerminate: () => setGeste(null),
    });
  });
  const affichee = geste ?? valeur;
  const niveau = BAS - (BAS - HAUT) * (affichee / 100);
  // Éteinte, l'ampoule garde en gris le niveau qu'elle retrouvera.
  const lumiere = allumee || geste !== null ? accent : c.trait;
  return (
    <View
      testID="ampoule"
      accessibilityRole="adjustable"
      accessibilityLabel="Intensité"
      accessibilityValue={{ min: 0, max: 100, now: affichee }}
      style={st.ampoule}
      {...main.panHandlers}
    >
      {/* Le doigt vise la zone entière, pas les formes du dessin. */}
      <View pointerEvents="none">
        <Svg width={LARGEUR} height={HAUTEUR}>
          <Defs>
            <ClipPath id="verre"><Path d={VERRE} /></ClipPath>
          </Defs>
          <Path d={VERRE} fill={c.controle} />
          <G clipPath="url(#verre)">
            <Rect x={0} y={niveau} width={LARGEUR} height={BAS - niveau} fill={lumiere} />
          </G>
          <Path d={VERRE} fill="none" stroke={allumee ? accent : c.encreDouce} strokeWidth={4} />
          {[220, 238, 256].map((y) => <Rect key={y} x={64} y={y} width={72} height={12} rx={6} fill={c.encreDouce} />)}
          <Path d="M82 272h36c-4 5-10 7-18 7s-14-2-18-7Z" fill={c.encreDouce} />
        </Svg>
        <View style={st.centre}>
          <Text style={st.valeur}>{mixte && geste === null ? 'Mixte' : `${affichee} %`}</Text>
        </View>
      </View>
    </View>
  );
}

const st = StyleSheet.create({
  // touchAction : le web ne défile pas sous le doigt.
  ampoule: { alignSelf: 'center', width: LARGEUR, height: HAUTEUR, cursor: 'grab', touchAction: 'none', userSelect: 'none' } as object,
  centre: { position: 'absolute', left: 0, right: 0, top: 72, alignItems: 'center' },
  valeur: { backgroundColor: c.fond, color: c.encre, borderRadius: 14, overflow: 'hidden', paddingHorizontal: 14, paddingVertical: 4, fontSize: 28, fontWeight: '700' },
});
