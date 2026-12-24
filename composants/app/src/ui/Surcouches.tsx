// Ce qui passe par-dessus un onglet : maison injoignable et phrase de refus.
import { Linking, Text, View } from 'react-native';
import { heure } from '../domaine/affichage';
import { PHRASES_CAUSE } from '../domaine/refus';
import { useMaison } from '../donnees/maison';
import { c } from '../theme';
import { Bouton, s } from './base';

export function PanneauInjoignable({ depuis }: Readonly<{ depuis?: string }>) {
  const m = useMaison();
  let raison = 'Vérifiez le Wi-Fi de la maison.';
  if (m.cause) raison = PHRASES_CAUSE[m.cause];
  else if (m.reseauInterdit) raison = 'Autorisez l’accès au réseau local.';
  return (
    <View style={[s.carte, { backgroundColor: c.panne }, depuis ? { position: 'absolute', left: 16, right: 16, bottom: 16 } : null]}>
      <Text style={[s.section, { color: c.panneEncre }]}>La maison ne répond pas</Text>
      <Text style={[s.texte, { color: c.panneEncre }]}>
        {raison}
        {depuis ? ` Dernier état connu à ${depuis}.` : ''}
      </Text>
      {m.reseauInterdit && <Bouton titre="Ouvrir les réglages Android" onPress={() => void Linking.openSettings()} />}
      {m.cause === 'google_requis' && <Bouton titre="Se connecter avec Google" onPress={() => void m.connecterGoogle()} />}
      {m.cause === 'compte_inconnu' && <Bouton titre="Se déconnecter de Google" onPress={() => void m.deconnecterGoogle()} />}
      {!!m.erreurGoogle && <Text style={[s.texte, { color: c.panneEncre }]}>{m.erreurGoogle}</Text>}
      <Bouton titre="Réessayer maintenant" onPress={m.relire} />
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
          <View pointerEvents="none" style={{ position: 'absolute', top: 0, right: 0, bottom: 0, left: 0, backgroundColor: 'rgba(11,19,38,0.55)' }} />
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
