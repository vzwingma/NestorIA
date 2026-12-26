import { Redirect, useIsFocused, useLocalSearchParams } from 'expo-router';
import { ScrollView, Text, View } from 'react-native';
import { useSafeAreaInsets } from 'react-native-safe-area-context';
import { pluriel } from '../src/domaine/affichage';
import { suffit } from '../src/domaine/role';
import { useMaison } from '../src/donnees/maison';
import { useTechnique } from '../src/donnees/technique';
import { ListeAlertes } from '../src/ui/Alertes';
import { s } from '../src/ui/base';
import { ecranLarge, telephone } from '../src/ui/ecran';
import { useFenetre } from '../src/ui/fenetre';
import { Journal } from '../src/ui/Journal';
import { Annonce } from '../src/ui/Surcouches';

/** Un invité n'a pas d'alertes : l'écran ramène à la maison (E06 AD-64). Sur
 *  téléphone, l'adresse d'une notification mène à l'onglet État (AD-91). */
export default function EcranAlertes() {
  const { role } = useMaison();
  const { alerte, texte } = useLocalSearchParams<{ alerte?: string; texte?: string }>();
  if (role === 'invite') return <Redirect href="/" />;
  if (!suffit(role, 'utilisateur')) return null;
  return telephone() ? <Redirect href={{ pathname: '/etat', params: { alerte, texte } }} /> : <Alertes appelee={alerte} texte={texte} />;
}

function Alertes({ appelee, texte }: Readonly<{ appelee?: string; texte?: string }>) {
  const m = useMaison();
  const marge = useSafeAreaInsets();
  const visible = useIsFocused();
  const enCours = m.maison?.alertes.length ?? 0;
  // Le journal à droite, pour l'administrateur sur grand écran (E06 AD-71).
  const large = ecranLarge(useFenetre());
  const journal = useTechnique() && large;

  return (
    <View style={{ flex: 1 }}>
    <View style={{ flex: 1, flexDirection: 'row', marginTop: marge.top }}>
    <ScrollView testID="alertes" style={{ flex: 1 }} contentContainerStyle={s.ecran}>
      <Text style={s.titre}>{enCours === 0 ? 'Aucune alerte en cours' : `${pluriel(enCours, 'alerte')} en cours`}</Text>
      <ListeAlertes appelee={appelee} texte={texte} />
    </ScrollView>
    {journal && <View style={{ flex: 1, padding: 16 }}><Journal visible={visible} /></View>}
    </View>
    <Annonce />
    </View>
  );
}
