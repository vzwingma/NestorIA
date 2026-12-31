// Les fichiers chargés par le hub, en lecture seule (E06-REQ-22).
import { useState } from 'react';
import { Platform, Pressable, ScrollView, StyleSheet, Text, View } from 'react-native';
import type { Configuration as Lue } from '../domaine/types';
import { c } from '../theme';
import { Icone, relief, s } from './base';

const NOMS: Record<string, string> = {
  'pieces.yaml': 'Pièces',
  'equipements.yaml': 'Équipements',
  'groupes.yaml': 'Groupes',
  'scenarios.yaml': 'Scénarios',
  'phases.yaml': 'Phases de la journée',
  'supervision.yaml': 'Supervision et sauvegarde',
  'mesures.yaml': 'Appareils du réseau',
  'profils.yaml': 'Profils',
  'energie.yaml': 'Tarif de l’électricité',
};

export function Configuration({
  lue, large, origine, retour, accent,
}: Readonly<{ lue: Lue | undefined; large: boolean; origine: string; retour: () => void; accent: { fond: string; encre: string } }>) {
  const [choisi, setChoisi] = useState('');
  const fichier = lue?.fichiers.find((f) => f.nom === choisi);
  const liste = (
    <View style={{ gap: 10 }}>
      {lue?.fichiers.map((f) => {
        const ici = f.nom === choisi;
        const encre = ici ? accent.encre : c.encre;
        return (
          <Pressable
            key={f.nom}
            accessibilityRole="button"
            accessibilityState={{ selected: ici }}
            onPress={() => setChoisi(f.nom)}
            style={[g.fichier, relief, ici && { backgroundColor: accent.fond }]}
          >
            <View style={{ flex: 1 }}>
              <Text style={[s.texte, { fontWeight: '700', color: encre }]}>{NOMS[f.nom] ?? f.nom}</Text>
              <Text style={[s.doux, ici && { color: encre }]}>{f.nom}</Text>
            </View>
            <Icone name="chevron-right" size={22} color={encre} />
          </Pressable>
        );
      })}
    </View>
  );
  const texte = fichier && (
    <ScrollView horizontal style={g.cadre}>
      <Text testID="contenu" selectable style={g.texte}>{fichier.contenu}</Text>
    </ScrollView>
  );
  return (
    <ScrollView contentContainerStyle={s.ecran}>
      <Pressable accessibilityRole="button" onPress={retour} style={g.retour}>
        <Icone name="chevron-left" size={24} color={accent.fond} />
        <Text style={[s.texte, { color: accent.fond, fontWeight: '700' }]}>{origine}</Text>
      </Pressable>
      <Text accessibilityRole="header" style={s.titre}>Configuration du hub</Text>
      <Text style={s.doux}>{lue ? `Lecture seule. Empreinte ${lue.empreinte.slice(0, 8)}.` : 'Pas encore lu'}</Text>
      {large ? (
        <View style={g.colonnes}>
          <View style={{ flex: 1 }}>{liste}</View>
          <View style={{ flex: 2 }}>{texte}</View>
        </View>
      ) : (
        <>
          {liste}
          {texte}
        </>
      )}
    </ScrollView>
  );
}

const g = StyleSheet.create({
  retour: { flexDirection: 'row', alignItems: 'center', gap: 4, minHeight: 48 },
  colonnes: { flexDirection: 'row', gap: 16, alignItems: 'flex-start' },
  fichier: { flexDirection: 'row', alignItems: 'center', gap: 8, backgroundColor: c.surface, borderRadius: 14, paddingHorizontal: 14, paddingVertical: 10 },
  cadre: { backgroundColor: c.bandeau, borderRadius: 16, padding: 16 },
  texte: { color: c.encre, fontSize: 13, lineHeight: 21, fontFamily: Platform.OS === 'web' ? 'monospace' : undefined },
});
