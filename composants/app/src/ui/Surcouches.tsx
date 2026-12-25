// Ce qui passe par-dessus un onglet : maison injoignable et phrase de refus.
import { Text, View } from 'react-native';
import { heure } from '../domaine/affichage';
import { useMaison } from '../donnees/maison';
import { c } from '../theme';
import { s } from './base';
import { PanneauInjoignable, Voile } from './Injoignable';

export function Surcouches() {
  const m = useMaison();
  return (
    <>
      {/* Maison injoignable : dernier état connu, grisé et sans commande. */}
      {m.injoignable && (
        <>
          <Voile />
          <PanneauInjoignable depuis={heure(m.maison?.luLe ?? '')} />
        </>
      )}
      {!!m.message && (
        <View accessibilityLiveRegion="polite" style={[s.carte, { position: 'absolute', left: 16, right: 16, bottom: 16, backgroundColor: c.controle }]}>
          <Text testID="message" style={s.texte}>{m.message}</Text>
        </View>
      )}
    </>
  );
}
