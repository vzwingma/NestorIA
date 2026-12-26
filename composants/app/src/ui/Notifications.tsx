// La carte qui propose les notifications et leur ligne des Réglages (E06 AD-47).
import { Linking, StyleSheet, Text, View } from 'react-native';
import { CANAUX, etatDesNotifications } from '../domaine/notifications';
import { useNotifications } from '../donnees/notifications';
import * as telephone from '../donnees/telephone';
import { accents, c } from '../theme';
import { useMaison } from '../donnees/maison';
import { Bouton, s } from './base';

export function CarteNotifications() {
  const n = useNotifications();
  const accent = accents[useMaison().couleur];
  if (!n.carte) return null;
  return (
    <View testID="carte-notifications" style={s.carte}>
      <Text style={s.section}>Être prévenu des alertes</Text>
      <Text style={s.texte}>Une notification quand une panne dure ou qu’une ouverture est oubliée.</Text>
      <View style={s.ligne}>
        <Bouton large titre="Activer" fond={accent.fond} encre={accent.encre} onPress={() => void n.activer()} />
        <Bouton large titre="Plus tard" onPress={n.plusTard} />
      </View>
    </View>
  );
}

export function LigneNotifications() {
  const n = useNotifications();
  const injoignable = useMaison().injoignable;
  if (!n.offertes) return null;
  const actives = n.inscription?.choix === 'activees';
  const refusees = actives && n.permission !== 'accordee';
  return (
    <View testID="notifications" style={styles.sousBloc}>
      <Text style={s.section}>Notifications</Text>
      <Text style={s.texte}>{`État : ${etatDesNotifications(n.inscription, n.permission)}`}</Text>
      {refusees && <Bouton titre="Ouvrir les réglages Android" onPress={() => void Linking.openSettings()} />}
      <Bouton titre={actives ? 'Couper les notifications' : 'Activer les notifications'} danger={actives} desactive={injoignable}
        onPress={() => void (actives ? n.couper() : n.activer())} />
      {actives && !refusees && (
        <>
          <Bouton titre="Envoyer un essai" desactive={injoignable} onPress={() => void n.essayer()} />
          <Text style={[s.doux, { color: c.encreDouce }]}>Son et vibration, réglés par Android :</Text>
          <View style={s.ligne}>
            {CANAUX.map((k) => <Bouton large serre key={k.id} titre={k.nom} onPress={() => void telephone.reglerLeCanal(k.id)} />)}
          </View>
        </>
      )}
      {!!n.message && <Text style={s.texte}>{n.message}</Text>}
    </View>
  );
}

const styles = StyleSheet.create({
  sousBloc: { gap: 8, borderTopWidth: 1, borderTopColor: c.trait, paddingTop: 10, marginTop: 4 },
});
