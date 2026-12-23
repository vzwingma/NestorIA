import Constants from 'expo-constants';
import { Image, ScrollView, Text, View } from 'react-native';
import { useSafeAreaInsets } from 'react-native-safe-area-context';
import { heure, statut, versionLisible } from '../src/domaine/affichage';
import { useMaison } from '../src/donnees/maison';
import { accents, c } from '../src/theme';
import { Bouton, s } from '../src/ui/base';
import { portraits } from '../src/ui/portraits';

export default function EcranReglages() {
  const m = useMaison();
  const marge = useSafeAreaInsets();
  const accent = accents[m.couleur];
  const statuts = m.maison?.statuts ?? [];
  const mode = statut(statuts, 'mode')?.valeur;
  const ete = statut(statuts, 'ete')?.valeur;
  const tries = [...m.delais].sort((a, b) => a - b);
  const p95 = tries[Math.ceil(tries.length * 0.95) - 1];

  const choix = (cle: 'mode' | 'ete', valeur: string, titre: string, actuelle: unknown) => (
    <Bouton titre={titre} desactive={m.injoignable || m.attente.has(cle)} onPress={() => void m.regler(cle, valeur)}
      fond={actuelle === valeur ? accent.fond : c.controle} encre={actuelle === valeur ? accent.encre : c.encre} />
  );

  let reponse = '';
  if (m.injoignable && m.maison) reponse = `Dernière réponse à ${heure(m.maison.luLe)}`;
  else if (m.dureeMs !== undefined) reponse = `Dernière réponse en ${m.dureeMs} ms`;

  return (
    <ScrollView contentContainerStyle={[s.ecran, { paddingTop: marge.top + 16 }]}>
      <Text style={s.titre}>Réglages</Text>
      <View testID="synthese" style={[s.carte, s.ligne, { flexWrap: 'nowrap' }]}>
        <Image accessibilityLabel={`NestorIA, gilet ${m.couleur}`} source={portraits[m.couleur]}
          style={{ width: 56, height: 56, borderRadius: 28, opacity: m.injoignable ? 0.4 : 1 }} />
        <View style={{ flex: 1, gap: 2 }}>
          <Text style={[s.section, { color: m.injoignable ? c.horsLigneEncre : c.enLigneEncre }]}>{m.injoignable ? 'Hors ligne' : 'En ligne'}</Text>
          {!!m.versionHub && <Text style={s.doux}>{versionLisible(m.versionHub)}</Text>}
          {!!reponse && <Text style={s.doux}>{reponse}</Text>}
        </View>
      </View>

      <Text style={s.section}>Maison</Text>
      <View style={[s.carte, { opacity: m.injoignable ? 0.5 : 1 }]}>
        <Text style={s.texte}>Mode</Text>
        <View style={s.ligne}>
          {choix('mode', 'normal', 'Normal', mode)}
          {choix('mode', 'vacances', 'Vacances', mode)}
        </View>
        <Text style={s.texte}>Été</Text>
        <View style={s.ligne}>
          {choix('ete', 'inactif', 'Non', ete)}
          {choix('ete', 'actif', 'Oui', ete)}
        </View>
        {!!m.message && <Text style={s.texte}>{m.message}</Text>}
      </View>

      <Text style={s.section}>Ce téléphone</Text>
      <View style={s.carte}>
        <Text style={s.texte}>Accès enregistré sur ce téléphone</Text>
        <Text style={s.doux}>{`Application ${Constants.expoConfig?.version ?? ''}`}</Text>
        {p95 !== undefined && <Text style={s.doux}>{`Délai ressenti : ${p95} ms (95 % des ${tries.length} dernières commandes)`}</Text>}
      </View>
    </ScrollView>
  );
}
