// La carte d'un graphe, avec son plein écran (E06 AD-97).
import { useState, type ReactNode } from 'react';
import { Modal, Pressable, ScrollView, StyleSheet, Text, View, type StyleProp, type ViewStyle } from 'react-native';
import { c } from '../theme';
import { Icone, s } from './base';
import { useFenetre } from './fenetre';

/** Ce que l'en-tête, les marges et le résumé prennent en plein écran. */
const AUTOUR = 190;

function Bouton({ nom, icone, onPress }: Readonly<{ nom: string; icone: 'arrow-expand' | 'arrow-collapse'; onPress: () => void }>) {
  return (
    <Pressable accessibilityRole="button" accessibilityLabel={nom} onPress={onPress} style={st.bouton}>
      <Icone name={icone} size={18} color={c.encreDouce} />
    </Pressable>
  );
}

export function Carte({
  testID, titre, note, style, children,
}: Readonly<{
  testID: string;
  titre: string;
  /** À droite du titre. */
  note?: ReactNode;
  style?: StyleProp<ViewStyle>;
  /** « plein » : la hauteur offerte au graphe en plein écran, sinon null. */
  children: (plein: number | null) => ReactNode;
}>) {
  const [grande, setGrande] = useState(false);
  const [hauteur, setHauteur] = useState(0);
  const fenetre = useFenetre();
  const carte = (plein: number | null) => (
    <View testID={testID} style={[st.carte, plein === null && style]} onLayout={plein === null ? (e) => setHauteur(e.nativeEvent.layout.height) : undefined}>
      <View style={st.entete}>
        <Text style={[s.intertitre, st.titre]}>{titre}</Text>
        {note}
        {plein === null
          ? <Bouton nom={`Agrandir ${titre}`} icone="arrow-expand" onPress={() => setGrande(true)} />
          : <Bouton nom="Réduire" icone="arrow-collapse" onPress={() => setGrande(false)} />}
      </View>
      {children(plein)}
    </View>
  );
  if (!grande) return carte(null);
  return (
    <>
      {/* La place reste prise : la page ne bouge pas derrière. */}
      <View style={[st.carte, style, { minHeight: hauteur }]} />
      <Modal transparent onRequestClose={() => setGrande(false)}>
        <ScrollView testID="plein-ecran" style={st.fond} contentContainerStyle={st.plein}>
          {carte(Math.max(240, fenetre.height - AUTOUR))}
        </ScrollView>
      </Modal>
    </>
  );
}

const st = StyleSheet.create({
  carte: { flexGrow: 1, backgroundColor: c.surface, borderRadius: 16, padding: 14, gap: 6 },
  entete: { flexDirection: 'row', alignItems: 'center', gap: 10, flexWrap: 'wrap' },
  titre: { flex: 1 },
  bouton: { width: 32, height: 32, borderRadius: 16, alignItems: 'center', justifyContent: 'center', backgroundColor: c.controle },
  fond: { flex: 1, backgroundColor: c.fond },
  plein: { flexGrow: 1, padding: 16 },
});
