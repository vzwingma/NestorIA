// Panneau de droite de l'écran Alertes : le journal du hub (E06 AD-71 à AD-74).
import { keepPreviousData, useQuery } from '@tanstack/react-query';
import { useState } from 'react';
import { Pressable, ScrollView, StyleSheet, Text, View } from 'react-native';
import { lignesDuJournal, type FiltreJournal, type LigneJournal } from '../domaine/journal';
import { useMaison } from '../donnees/maison';
import { accents, c } from '../theme';
import { relief, s, vise } from './base';
import { st as cadre } from './Etat';

const FILTRES: [FiltreJournal, string][] = [['commandes', 'Commandes'], ['scenarios', 'Scénarios'], ['refus', 'Refus']];

function Ligne({ ligne, point }: Readonly<{ ligne: LigneJournal; point: string }>) {
  const douce = ligne.echec ? c.panneEncre : c.encreDouce;
  return (
    <View testID="ligne-journal" accessible style={[st.ligne, ligne.echec && { backgroundColor: c.panne }]}>
      <Text style={[s.doux, st.heure, { color: douce }]}>{ligne.heure}</Text>
      <View style={[st.point, { backgroundColor: point }]} />
      <View style={{ flex: 1 }}>
        <Text style={[s.texte, { fontWeight: '700', color: ligne.echec ? c.panneEncre : c.encre }]}>{ligne.titre}</Text>
        <Text style={[s.doux, { color: douce }]}>{ligne.detail}</Text>
      </View>
    </View>
  );
}

export function Journal({ visible }: Readonly<{ visible: boolean }>) {
  const m = useMaison();
  const [coches, setCoches] = useState<FiltreJournal[]>(['commandes', 'scenarios']);
  const enabled = visible && m.actif && !m.injoignable && !!m.voie && m.voie !== 'aucune';
  const lecture = useQuery({
    queryKey: ['journal', m.voie], queryFn: m.lireJournal, enabled,
    refetchInterval: m.periodeScenarios, placeholderData: keepPreviousData, retry: false,
  });
  const scenarios = useQuery({
    queryKey: ['scenarios', m.voie], queryFn: m.lireScenarios, enabled,
    refetchInterval: m.periodeScenarios, placeholderData: keepPreviousData, retry: false,
  });
  const accent = accents[m.couleur];
  const points = { vous: accent.fond, autre: c.neutre, scenario: c.aVenir };
  const lignes = lignesDuJournal(lecture.data ?? [], {
    equipements: m.maison?.equipements ?? [],
    groupes: m.maison?.groupes ?? [],
    scenarios: new Map((scenarios.data?.scenarios ?? []).map((x) => [x.id, x.nom])),
    alias: m.alias,
    maintenant: new Date(),
  }).filter((l) => coches.includes(l.filtre));
  const jours = [...new Set(lignes.map((l) => l.jour))];

  return (
    <View testID="journal" style={{ flex: 1, gap: 14 }}>
      <View style={st.tete}>
        <Text accessibilityRole="header" style={s.titre}>Journal</Text>
        <View style={{ flexDirection: 'row', gap: 6 }}>
          {FILTRES.map(([cle, nom]) => {
            const coche = coches.includes(cle);
            return (
              <Pressable key={cle} accessibilityRole="button" accessibilityState={{ selected: coche }} aria-pressed={coche}
                onPress={() => setCoches((avant) => (coche ? avant.filter((x) => x !== cle) : [...avant, cle]))}
                style={(e) => [st.filtre, relief, coche && { backgroundColor: accent.fond }, vise(e) && [s.survol, { borderColor: coche ? c.blanc : accent.fond }]]}>
                <Text style={[s.texte, { fontWeight: '700', color: coche ? accent.encre : c.encre }]}>{nom}</Text>
              </Pressable>
            );
          })}
        </View>
      </View>
      <ScrollView contentContainerStyle={{ gap: 14 }}>
        {lecture.isError && <Text style={s.doux}>Le journal n’a pas pu être lu.</Text>}
        {!lecture.data && !lecture.isError && <Text style={s.doux}>{m.injoignable ? 'La maison ne répond pas.' : 'Lecture du journal…'}</Text>}
        {!!lecture.data && !lignes.length && <Text style={s.doux}>Rien à montrer.</Text>}
        {jours.map((jour) => (
          <View key={jour} style={{ gap: 10 }}>
            <Text style={s.rubrique}>{jour}</Text>
            <View style={cadre.cadre}>
              {lignes.filter((l) => l.jour === jour).map((l) => <Ligne key={l.cle} ligne={l} point={points[l.auteur]} />)}
            </View>
          </View>
        ))}
      </ScrollView>
    </View>
  );
}

const st = StyleSheet.create({
  tete: { flexDirection: 'row', justifyContent: 'space-between', alignItems: 'center', flexWrap: 'wrap', gap: 8 },
  filtre: { minHeight: 48, justifyContent: 'center', borderRadius: 14, paddingHorizontal: 14, backgroundColor: c.controle },
  ligne: { flexDirection: 'row', gap: 12, borderRadius: 14, paddingHorizontal: 12, paddingVertical: 8 },
  heure: { width: 42, lineHeight: 20 },
  point: { width: 10, height: 10, borderRadius: 5, marginTop: 5 },
});
