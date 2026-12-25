import Constants from 'expo-constants';
import { Image, Platform, ScrollView, Text, View } from 'react-native';
import { useSafeAreaInsets } from 'react-native-safe-area-context';
import { heure, statut, versionLisible } from '../src/domaine/affichage';
import { NOMS_ROLES, suffit } from '../src/domaine/role';
import { useMaison } from '../src/donnees/maison';
import { accents, c } from '../src/theme';
import { Bouton, s } from '../src/ui/base';
import { LigneNotifications } from '../src/ui/Notifications';
import { portraits } from '../src/ui/portraits';

/** Un réglage écrit, pour qui ne le change pas (E06 AD-64). */
const lue = (v: unknown, noms: Record<string, string>) => noms[String(v)] ?? 'inconnu';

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
    <Bouton large titre={titre} desactive={m.injoignable || m.attente.has(cle)} onPress={() => void m.regler(cle, valeur)}
      fond={actuelle === valeur ? accent.fond : c.controle} encre={actuelle === valeur ? accent.encre : c.encre} />
  );

  let etat = m.voie === 'distante' ? 'En ligne, à distance' : 'En ligne';
  if (m.injoignable) etat = 'Hors ligne';

  let reponse = '';
  if (m.injoignable && m.maison) reponse = `Dernière réponse à ${heure(m.maison.luLe)}`;
  else if (m.dureeMs !== undefined) reponse = `Dernière réponse en ${m.dureeMs} ms`;

  return (
    <ScrollView style={{ marginTop: marge.top }} contentContainerStyle={s.ecran}>
      <Text style={s.titre}>Réglages</Text>
      <View testID="synthese" style={[s.carte, s.ligne, { flexWrap: 'nowrap' }]}>
        <Image accessibilityLabel={`NestorIA, gilet ${m.couleur}`} source={portraits[m.couleur]}
          style={{ width: 56, height: 56, borderRadius: 28, opacity: m.injoignable ? 0.4 : 1 }} />
        <View style={{ flex: 1, gap: 2 }}>
          <Text style={[s.section, { color: m.injoignable ? c.horsLigneEncre : c.enLigneEncre }]}>{etat}</Text>
          {m.role && <Text style={s.doux}>{NOMS_ROLES[m.role]}</Text>}
          {!!m.versionHub && <Text style={s.doux}>{versionLisible(m.versionHub)}</Text>}
          {!!reponse && <Text style={s.doux}>{reponse}</Text>}
        </View>
      </View>

      <Text style={s.section}>Maison</Text>
      <View testID="modes" style={[s.carte, { opacity: m.injoignable ? 0.5 : 1 }]}>
        {suffit(m.role, 'utilisateur') ? (
          <>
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
          </>
        ) : (
          <>
            <Text style={s.texte}>{`Mode : ${lue(mode, { normal: 'Normal', vacances: 'Vacances' })}`}</Text>
            <Text style={s.texte}>{`Été : ${lue(ete, { inactif: 'Non', actif: 'Oui' })}`}</Text>
          </>
        )}
        {!!m.message && <Text style={s.texte}>{m.message}</Text>}
      </View>

      <Text style={s.section}>Accès</Text>
      <View testID="acces" style={s.carte}>
        {(Platform.OS !== 'web' || m.accesMaison) && (
          <Text style={s.texte}>{`À la maison : ${m.accesMaison ? 'enregistré' : 'non enregistré'}`}</Text>
        )}
        {m.distantPossible && (
          <>
            <Text style={s.texte}>{`Compte Google : ${m.google ? 'connecté' : 'non connecté'}`}</Text>
            {!!m.erreurGoogle && <Text style={s.texte}>{m.erreurGoogle}</Text>}
            {m.google
              ? <Bouton titre="Se déconnecter" onPress={() => void m.deconnecterGoogle()} />
              : <Bouton titre="Se connecter avec Google" onPress={() => void m.connecterGoogle()} />}
          </>
        )}
      </View>

      <Text style={s.section}>{Platform.OS === 'web' ? 'Cet appareil' : 'Ce téléphone'}</Text>
      <View style={s.carte}>
        <LigneNotifications />
        <Text style={s.doux}>{`Application ${Constants.expoConfig?.version ?? ''}`}</Text>
        {p95 !== undefined && <Text style={s.doux}>{`Délai ressenti : ${p95} ms`}</Text>}
      </View>
    </ScrollView>
  );
}
