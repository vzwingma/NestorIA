// Icône d'état d'un volet : trois lattes, comme dans Domoticz Mobile. Fermé,
// elles sont toutes pleines ; ouvert, toutes vides ; en mouvement, elles
// descendent ou remontent une à une.
import { useEffect, useState } from 'react';
import { StyleSheet, View } from 'react-native';
import { lattesPleines, type SensVolet } from '../domaine/volet';

const LATTES = ['haute', 'milieu', 'basse'];

export function IconeVolet({
  couleur, position, mixte = false, sens, petit = false,
}: Readonly<{ couleur: string; position?: number; mixte?: boolean; sens?: SensVolet; petit?: boolean }>) {
  const [pas, setPas] = useState(0);
  useEffect(() => {
    if (!sens) return undefined;
    const minuterie = setInterval(() => setPas((p) => (p + 1) % 4), 400);
    return () => clearInterval(minuterie);
  }, [sens]);
  const pleines = lattesPleines(position, mixte, sens && { sens, pas });
  return (
    <View testID={sens ? 'volet-en-mouvement' : `volet-lattes-${pleines.filter(Boolean).length}`} style={[s.cadre, petit && s.petit, { borderColor: couleur }]}>
      {LATTES.map((latte, i) => (
        <View key={latte} style={[s.latte, petit && s.lattePetite, { backgroundColor: couleur, opacity: pleines[i] ? 1 : 0.2 }]} />
      ))}
    </View>
  );
}

const s = StyleSheet.create({
  cadre: {
    width: 22, height: 24, alignSelf: 'flex-start', borderWidth: 2, borderTopWidth: 4, borderRadius: 4,
    paddingHorizontal: 2, justifyContent: 'space-evenly',
  },
  latte: { height: 3, borderRadius: 1 },
  // Sur le plan, à la taille du texte.
  petit: { width: 14, height: 15, alignSelf: 'auto', borderWidth: 1, borderTopWidth: 2, borderRadius: 2, paddingHorizontal: 1 },
  lattePetite: { height: 2, borderRadius: 0 },
});
