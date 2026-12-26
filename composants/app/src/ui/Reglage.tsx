// Réglage d'une lumière ou d'un volet (appui long).
import { useRef, useState } from 'react';
import { PanResponder, StyleSheet, Text, View } from 'react-native';
import { c } from '../theme';
import { Bouton, Feuille, s } from './base';
import { VoletATirer } from './VoletATirer';

/** La commande part quand le doigt se lève, pas pendant le geste. */
function Curseur({
  nom, valeur, accent, choisir,
}: Readonly<{
  nom: string;
  valeur: number;
  accent: string;
  choisir: (v: number) => void;
}>) {
  const [geste, setGeste] = useState<number | null>(null);
  // Le PanResponder est créé une seule fois : recréé à chaque rendu, il perd le
  // geste en cours. Ce qui change passe par cette référence.
  const vif = useRef({ largeur: 1, gauche: 0, choisir });
  vif.current.choisir = choisir;
  const [main] = useState(() => {
    const sous = (pageX: number) => {
      const { largeur, gauche } = vif.current;
      return Math.round(Math.min(1, Math.max(0, (pageX - gauche) / largeur)) * 100);
    };
    return PanResponder.create({
      onStartShouldSetPanResponder: () => true,
      onMoveShouldSetPanResponder: () => true,
      onPanResponderTerminationRequest: () => false,
      onPanResponderGrant: (e) => {
        vif.current.gauche = e.nativeEvent.pageX - e.nativeEvent.locationX;
        setGeste(sous(e.nativeEvent.pageX));
      },
      onPanResponderMove: (e) => setGeste(sous(e.nativeEvent.pageX)),
      onPanResponderRelease: (e) => {
        vif.current.choisir(sous(e.nativeEvent.pageX));
        setGeste(null);
      },
      onPanResponderTerminate: () => setGeste(null),
    });
  });
  const affichee = geste ?? valeur;
  return (
    <View
      testID="curseur"
      accessibilityRole="adjustable"
      accessibilityLabel={nom}
      accessibilityValue={{ min: 0, max: 100, now: affichee }}
      onLayout={(e) => {
        vif.current.largeur = e.nativeEvent.layout.width || 1;
      }}
      style={st.piste}
      {...main.panHandlers}
    >
      <View pointerEvents="none" style={[st.plein, { width: `${affichee}%`, backgroundColor: accent }]} />
      <Text pointerEvents="none" style={st.valeur}>{`${affichee} %`}</Text>
    </View>
  );
}

export function ReglageLumiere({
  nom, etat, allumee, niveau, variable, accent, fermer, commander,
}: Readonly<{
  nom: string;
  etat: string;
  allumee: boolean;
  niveau?: number;
  variable: boolean;
  accent: string;
  fermer: () => void;
  commander: (capacite: 'marche' | 'niveau', valeur: boolean | number) => void;
}>) {
  return (
    <Feuille titre={nom} fermer={fermer}>
      <Text testID="etat-reglage" style={s.texte}>{etat}</Text>
      {variable && (
        <Curseur nom="Intensité" valeur={niveau ?? 0} accent={accent} choisir={(v) => commander('niveau', v)} />
      )}
      <Bouton titre={allumee ? 'Éteindre' : 'Allumer'} onPress={() => commander('marche', !allumee)} />
    </Feuille>
  );
}

export function ReglageVolet({
  nom, etat, position, accent, fermer, commander,
}: Readonly<{
  nom: string;
  etat: string;
  position?: number;
  accent: string;
  fermer: () => void;
  commander: (position: number) => void;
}>) {
  return (
    <Feuille titre={nom} fermer={fermer}>
      <Text testID="etat-reglage" style={s.texte}>{etat}</Text>
      <VoletATirer position={position ?? 0} accent={accent} choisir={commander} />
      <View style={s.ligne}>
        <Bouton large serre titre="Fermer" onPress={() => commander(0)} />
        <Bouton large serre titre="Entrouvrir" onPress={() => commander(10)} />
        <Bouton large serre titre="Ouvrir" onPress={() => commander(100)} />
      </View>
    </Feuille>
  );
}

const st = StyleSheet.create({
  piste: { height: 56, borderRadius: 14, backgroundColor: c.controle, overflow: 'hidden', justifyContent: 'center' },
  plein: { position: 'absolute', left: 0, top: 0, bottom: 0 },
  valeur: { alignSelf: 'center', color: c.encre, fontSize: 18, fontWeight: '700', textShadowColor: c.fond, textShadowRadius: 4 },
});
