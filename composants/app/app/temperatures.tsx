// Onglet Températures : le thermostat et les mesures des pièces (E06 AD-51, AD-57).
import { useState } from 'react';
import { Platform, RefreshControl, ScrollView, StyleSheet, Text, View } from 'react-native';
import { useSafeAreaInsets } from 'react-native-safe-area-context';
import { releve } from '../src/domaine/chauffage';
import { useMaison } from '../src/donnees/maison';
import { suffit } from '../src/domaine/role';
import { c } from '../src/theme';
import { Bouton, s } from '../src/ui/base';
import { Chauffage } from '../src/ui/Chauffage';
import { ecranLarge, telephone } from '../src/ui/ecran';
import { LigneElectricite } from '../src/ui/Energie';
import { useFenetre } from '../src/ui/fenetre';
import { Historique, type Sujet } from '../src/ui/Historique';
import { Mesure } from '../src/ui/Mesure';
import { Plan } from '../src/ui/Plan';
import { PanneauInjoignable } from '../src/ui/Injoignable';
import { Surcouches } from '../src/ui/Surcouches';

export default function EcranTemperatures() {
  const m = useMaison();
  const marge = useSafeAreaInsets();
  const fenetre = useFenetre();
  const [zone, setZone] = useState({ width: 0, height: 0 });
  const [historique, setHistorique] = useState<Sujet | null>(null);
  const maison = m.maison;
  if (!maison) {
    return (
      <View style={[s.ecran, { flex: 1, paddingTop: marge.top + 16 }]}>
        {m.injoignable ? <PanneauInjoignable /> : <Text style={s.doux}>Lecture de la maison…</Text>}
      </View>
    );
  }

  const thermostats = maison.equipements
    .filter((e) => e.type === 'thermostat')
    .map((e) => <Chauffage key={e.id} thermostat={e} />);
  // Mêmes proportions que l'accueil.
  const hauteurPlan = Math.max(280, Math.min(zone.width * 0.9, zone.height));

  // Web et tablette seulement, jamais pour un invité (E06 AD-81).
  const consultable = Platform.OS === 'web' && ecranLarge(fenetre) && !telephone() && suffit(m.role, 'utilisateur');
  const thermostat = maison.equipements.find((e) => e.type === 'thermostat');

  if (consultable && historique) {
    return (
      <View style={{ flex: 1, paddingTop: marge.top }}>
        <Historique depart={historique} fermer={() => setHistorique(null)} />
        <Surcouches />
      </View>
    );
  }

  return (
    <View style={{ flex: 1, paddingTop: marge.top }}>
      {ecranLarge(fenetre) ? (
        <View style={st.colonnes}>
          <View style={st.gauche} onLayout={(e) => setZone(e.nativeEvent.layout)}>
            <ScrollView>
              <Plan
                maison={maison}
                injoignable={m.injoignable}
                hauteur={hauteurPlan}
                mesures
                historique={consultable ? (id) => setHistorique({ genre: 'piece', id }) : undefined}
              />
            </ScrollView>
          </View>
          <ScrollView style={st.droite} contentContainerStyle={{ gap: 14 }}>
            {thermostats}
            {consultable && thermostat && (
              <Bouton titre="Voir l'historique" onPress={() => setHistorique({ genre: 'chauffage', id: thermostat.id })} />
            )}
            {consultable && <LigneElectricite ouvrir={() => setHistorique({ genre: 'electricite' })} />}
          </ScrollView>
        </View>
      ) : (
        <ScrollView refreshControl={<RefreshControl refreshing={false} onRefresh={m.relire} />}>
          <View style={s.ecran}>
            {thermostats}
            <View testID="mesures" style={st.tuiles}>
              {maison.pieces.map((p) => {
                const r = releve(p, maison);
                return r && (
                  <View key={p.id} accessible style={st.tuile}>
                    <Text numberOfLines={2} style={[s.texte, st.nom]}>{p.nom}</Text>
                    <Mesure releve={r} />
                  </View>
                );
              })}
            </View>
          </View>
        </ScrollView>
      )}
      <Surcouches />
    </View>
  );
}

const st = StyleSheet.create({
  colonnes: { flex: 1, flexDirection: 'row', gap: 16, padding: 16 },
  gauche: { flex: 2 },
  droite: { flex: 1 },
  tuiles: { flexDirection: 'row', flexWrap: 'wrap', gap: 8 },
  tuile: { width: '31.5%', backgroundColor: c.surface, borderRadius: 14, padding: 10, gap: 4 },
  nom: { fontWeight: '600', minHeight: 36, fontSize: 14, lineHeight: 18 },
});
