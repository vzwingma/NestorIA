// Ce qui passe par-dessus un onglet : maison injoignable, mise à jour en cours
// et phrase de refus.
import { ActivityIndicator, Text, View } from 'react-native';
import { heure, phraseMiseAJour } from '../domaine/affichage';
import { useMaison } from '../donnees/maison';
import { accents, c } from '../theme';
import { relief, s } from './base';
import { PanneauInjoignable, Voile } from './Injoignable';

/** L'état affiché date de la dernière ouverture : sa relecture est en cours
 *  (E06-REQ-117). Par-dessus l'écran, sans rien déplacer ni bloquer. */
export function MiseAJour() {
  const m = useMaison();
  if (!m.miseAJour || !m.maison) return null;
  return (
    <View pointerEvents="none" style={{ position: 'absolute', left: 16, right: 16, bottom: 16, alignItems: 'center' }}>
      <View testID="mise-a-jour" accessible accessibilityLiveRegion="polite"
        style={[s.ligne, relief, { flexWrap: 'nowrap', backgroundColor: c.controle, borderRadius: 20, paddingHorizontal: 16, paddingVertical: 10 }]}>
        <ActivityIndicator size="small" color={accents[m.couleur].fond} />
        <Text style={[s.texte, { flexShrink: 1 }]}>{phraseMiseAJour(m.maison.luLe)}</Text>
      </View>
    </View>
  );
}

/** Au bas de l'onglet : la phrase d'un refus, sinon la mise à jour en cours. */
export function Annonce() {
  const m = useMaison();
  if (!m.message) return <MiseAJour />;
  return (
    <View accessibilityLiveRegion="polite" style={[s.carte, { position: 'absolute', left: 16, right: 16, bottom: 16, backgroundColor: c.controle }]}>
      <Text testID="message" style={s.texte}>{m.message}</Text>
    </View>
  );
}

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
      <Annonce />
    </>
  );
}
