// Volet dessiné dans sa fenêtre : on le tire, et la commande part au doigt levé.
import { useRef, useState } from 'react';
import { PanResponder, StyleSheet, Text, View } from 'react-native';
import { tirer } from '../domaine/volet';
import { c } from '../theme';

const HAUTEUR = 240;
const BARRE = 12;
/** Hauteur d'une latte. */
const LATTE = 15;
const LATTES = Array.from({ length: Math.ceil(HAUTEUR / LATTE) }, (_, i) => i);

export function VoletATirer({ position, accent, choisir }: Readonly<{ position: number; accent: string; choisir: (position: number) => void }>) {
  const [geste, setGeste] = useState<number | null>(null);
  // Comme le curseur : un seul PanResponder, ce qui change passe par la référence.
  const vif = useRef({ position, depart: 0, choisir });
  vif.current.position = position;
  vif.current.choisir = choisir;
  const [main] = useState(() => {
    // Sans bouger, un appui ne change rien.
    const sous = (dy: number) => (Math.abs(dy) < 3 ? vif.current.depart : tirer(vif.current.depart, -dy / HAUTEUR));
    return PanResponder.create({
      onStartShouldSetPanResponder: () => true,
      onMoveShouldSetPanResponder: () => true,
      onPanResponderTerminationRequest: () => false,
      onPanResponderGrant: () => {
        vif.current.depart = vif.current.position;
        setGeste(vif.current.depart);
      },
      onPanResponderMove: (_, g) => setGeste(sous(g.dy)),
      onPanResponderRelease: (_, g) => {
        const cible = sous(g.dy);
        if (cible !== vif.current.depart) vif.current.choisir(cible);
        setGeste(null);
      },
      onPanResponderTerminate: () => setGeste(null),
    });
  });
  const affichee = geste ?? position;
  return (
    <View
      testID="volet-a-tirer"
      accessibilityRole="adjustable"
      accessibilityLabel="Position"
      accessibilityValue={{ min: 0, max: 100, now: affichee }}
      style={st.fenetre}
      {...main.panHandlers}
    >
      <View pointerEvents="none" style={st.vue}>
        <View style={st.ciel} />
        <View style={st.jardin} />
        <View style={[st.tablier, { height: BARRE + (HAUTEUR - BARRE) * (1 - affichee / 100) }]}>
          {LATTES.map((i) => <View key={i} style={st.latte} />)}
          <View style={[st.barre, { backgroundColor: accent }]}><View style={st.poignee} /></View>
        </View>
        <Text style={st.valeur}>{`${affichee} %`}</Text>
      </View>
    </View>
  );
}

const st = StyleSheet.create({
  // Le caisson en haut, le cadre autour ; touchAction : le web ne défile pas sous le doigt.
  fenetre: { borderWidth: 6, borderTopWidth: 18, borderColor: c.voletOuvert, borderRadius: 10, cursor: 'grab', touchAction: 'none', userSelect: 'none' } as object,
  vue: { height: HAUTEUR, overflow: 'hidden' },
  ciel: { flex: 62, backgroundColor: '#A9D8EF' },
  jardin: { flex: 38, backgroundColor: '#6F9A6E' },
  tablier: { position: 'absolute', top: 0, left: 0, right: 0, overflow: 'hidden', backgroundColor: c.neutre },
  latte: { height: LATTE, borderBottomWidth: 2, borderColor: '#8B95A8' },
  barre: { position: 'absolute', left: 0, right: 0, bottom: 0, height: BARRE, alignItems: 'center', justifyContent: 'center' },
  poignee: { width: 44, height: 4, borderRadius: 2, backgroundColor: c.fond },
  valeur: { position: 'absolute', right: 10, top: 10, backgroundColor: c.fond, color: c.encre, borderRadius: 10, overflow: 'hidden', paddingHorizontal: 12, paddingVertical: 4, fontSize: 20, fontWeight: '700' },
});
