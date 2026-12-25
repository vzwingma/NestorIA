// Icône d'état d'un volet : trois lattes, comme dans Domoticz Mobile. Fermé,
// elles sont toutes pleines ; ouvert, toutes vides ; en mouvement, elles
// descendent ou remontent une à une.
import { useEffect, useState } from 'react';
import { StyleSheet, View } from 'react-native';
import { lattesPleines, type SensVolet } from '../domaine/volet';

export function IconeVolet({
  couleur, position, mixte = false, sens,
}: Readonly<{ couleur: string; position?: number; mixte?: boolean; sens?: SensVolet }>) {
  const [pas, setPas] = useState(0);
  useEffect(() => {
    if (!sens) return undefined;
    const minuterie = setInterval(() => setPas((p) => (p + 1) % 4), 400);
    return () => clearInterval(minuterie);
  }, [sens]);
  const pleines = lattesPleines(position, mixte, sens && { sens, pas });
  return (
    <View testID={sens ? 'volet-en-mouvement' : `volet-lattes-${pleines.filter(Boolean).length}`} style={[s.cadre, { borderColor: couleur }]}>
      {pleines.map((pleine, i) => (
        // Trois lattes fixes : leur rang les identifie.
        <View key={`latte-${i}`} style={[s.latte, { backgroundColor: couleur, opacity: pleine ? 1 : 0.2 }]} />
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
});
