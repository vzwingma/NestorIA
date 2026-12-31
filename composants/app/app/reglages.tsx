import Constants from 'expo-constants';
import { router } from 'expo-router';
import { useState } from 'react';
import { Dimensions, Image, Modal, Platform, ScrollView, StyleSheet, Text, View } from 'react-native';
import { useSafeAreaInsets } from 'react-native-safe-area-context';
import { heure, statut, versionLisible } from '../src/domaine/affichage';
import { lireCode } from '../src/domaine/appairage';
import { dateDeFin } from '../src/domaine/invites';
import { NOMS_ROLES, suffit } from '../src/domaine/role';
import { vuesTechniques } from '../src/domaine/technique';
import { useMaison } from '../src/donnees/maison';
import { accents, c } from '../src/theme';
import { Bouton, Icone, type NomIcone, s } from '../src/ui/base';
import { ecranLarge } from '../src/ui/ecran';
import { useFenetre } from '../src/ui/fenetre';
import { Invites } from '../src/ui/Invites';
import { LigneNotifications } from '../src/ui/Notifications';
import { portraits } from '../src/ui/portraits';
import { Scanner, useScanner } from '../src/ui/Scanner';
import { Telephones } from '../src/ui/Telephones';

/** Un réglage écrit, pour qui ne le change pas (E06 AD-64). */
const lecture = (v: unknown, noms: Record<string, [string, NomIcone]>) => {
  const [valeur, icone] = noms[String(v)] ?? ['Inconnu', 'help' as NomIcone];
  return { valeur, icone };
};

function EtatLu({ nom, valeur, icone, accent }: Readonly<{ nom: string; valeur: string; icone: NomIcone; accent: string }>) {
  return (
    <View accessible accessibilityLabel={`${nom} : ${valeur}`} style={r.etatLu}>
      <Icone name={icone} size={26} color={accent} />
      <Text style={[s.texte, r.nomLu]}>{nom}</Text>
      <Text style={[s.texte, r.valeurLue]}>{valeur}</Text>
    </View>
  );
}

/** Un téléphone encore à l'accès provisoire s'appaire d'ici ; un téléphone
 *  appairé y associe un compte Google (E06-REQ-26, 37). */
function ActionsDuTelephone() {
  const m = useMaison();
  const [enCours, setEnCours] = useState(false);
  const [erreur, setErreur] = useState('');
  const { scan, scanner, fermer } = useScanner(() => setErreur("Autorisez l'appareil photo."));
  const agir = async (action: () => Promise<string | null>) => {
    setEnCours(true);
    setErreur('');
    setErreur((await action()) ?? '');
    setEnCours(false);
  };
  const lu = (contenu: string) => {
    fermer();
    const code = lireCode(contenu);
    if (code?.genre !== 'appairage') return setErreur("Ce n'est pas un code d'appairage de NestorIA.");
    void agir(() => m.appairer(code.valeur));
  };
  return (
    <>
      {m.appairable && !m.appaire && <Bouton titre="Appairer ce téléphone" desactive={enCours} onPress={() => { setErreur(''); void scanner(); }} />}
      {m.appaire && m.distantPossible && !m.google && (
        <Bouton titre="Associer un compte Google" desactive={enCours} onPress={() => void agir(m.associerGoogle)} />
      )}
      {!!erreur && <Text accessibilityLiveRegion="polite" style={[s.texte, { color: c.panneEncre }]}>{erreur}</Text>}
      {scan && (
        <Modal onRequestClose={fermer}>
          <View style={{ flex: 1, backgroundColor: c.fond }}>
            <Scanner lu={lu} annuler={fermer} />
          </View>
        </Modal>
      )}
    </>
  );
}

export default function EcranReglages() {
  const m = useMaison();
  const marge = useSafeAreaInsets();
  const large = ecranLarge(useFenetre());
  // Mêmes droits que la vue Technique : administrateur, tablette ou ordinateur.
  const configuration = vuesTechniques(m.role, Platform.OS === 'web', Dimensions.get('screen'), m.voie, m.maison?.techniqueADistance);
  const accent = accents[m.couleur];
  const statuts = m.maison?.statuts ?? [];
  const mode = statut(statuts, 'mode')?.valeur;
  const ete = statut(statuts, 'ete')?.valeur;

  const choix = (cle: 'mode' | 'ete', valeur: string, titre: string, actuelle: unknown) => (
    <Bouton large titre={titre} desactive={m.injoignable || m.attente.has(cle)} onPress={() => void m.regler(cle, valeur)}
      fond={actuelle === valeur ? accent.fond : c.controle} encre={actuelle === valeur ? accent.encre : c.encre} />
  );

  let etatAcces = m.accesMaison ? 'enregistré' : 'non enregistré';
  if (m.appaire) etatAcces = 'appairé';

  // Ce que cet appareil a enregistré pour entrer : dans « Ce téléphone », ou en
  // colonne sur un grand écran.
  const acces = (
    <>
      {(Platform.OS !== 'web' || m.accesMaison) && (
        <Text style={s.texte}>{`À la maison : ${etatAcces}`}</Text>
      )}
      {Platform.OS !== 'web' && !m.finInvite && <ActionsDuTelephone />}
      {!!m.finInvite && (
        <>
          <Text style={s.texte}>{`Accès invité jusqu'au ${dateDeFin(m.finInvite)}`}</Text>
          <Bouton danger titre="Oublier mon accès" onPress={() => void m.quitterInvite()} />
        </>
      )}
      {m.distantPossible && !m.finInvite && (
        <>
          <Text style={s.texte}>
            Compte Google : <Text style={[r.etatCompte, { color: m.google ? c.presents : c.attention }]}>{m.google ? 'connecté' : 'non connecté'}</Text>
          </Text>
          {m.google && !!m.courriel && <Text style={s.doux}>{m.courriel}</Text>}
          {!!m.erreurGoogle && <Text style={s.texte}>{m.erreurGoogle}</Text>}
          <View style={s.enBas}>
            {m.google
              ? <Bouton danger titre="Se déconnecter" onPress={() => void m.deconnecterGoogle()} />
              : <Bouton titre="Se connecter avec Google" onPress={() => void m.connecterGoogle()} />}
          </View>
        </>
      )}
    </>
  );

  const titreAppareil = Platform.OS === 'web' ? 'Cet appareil' : 'Ce téléphone';
  const appareil = (
    <>
      <Text style={s.doux}>{`Application ${Constants.expoConfig?.version ?? ''}`}</Text>
      <LigneNotifications />
    </>
  );

  const inviter = Platform.OS === 'web' && m.distantPossible && suffit(m.role, 'admin');

  let etat = m.voie === 'distante' ? 'En ligne, à distance' : 'En ligne';
  if (m.miseAJour) etat = 'Mise à jour…';
  if (m.injoignable) etat = 'Hors ligne';

  let reponse = '';
  if (m.injoignable && m.maison) reponse = `Dernière réponse à ${heure(m.maison.luLe)}`;
  else if (m.dureeMs !== undefined) reponse = `Dernière réponse en ${m.dureeMs} ms`;

  return (
    <ScrollView style={{ marginTop: marge.top }} contentContainerStyle={s.ecran}>
      <View style={[s.ligne, r.entete]}>
        <Text style={s.titre}>Réglages</Text>
        {configuration && (
          <Bouton titre="Configuration du hub" onPress={() => router.navigate({ pathname: '/etat', params: { vue: 'configuration' } })} />
        )}
      </View>
      <View style={[s.carte, large && r.cote]}>
        <View testID="synthese" style={[s.ligne, r.colonne, large && r.moitie, { flexWrap: 'nowrap' }]}>
          <Image accessibilityLabel={`NestorIA, gilet ${m.couleur}`} source={portraits[m.couleur]}
            style={{ width: 56, height: 56, borderRadius: 28, opacity: m.injoignable ? 0.4 : 1 }} />
          <View style={{ flex: 1, gap: 2 }}>
            <Text style={[s.section, { color: m.injoignable ? c.horsLigneEncre : c.enLigneEncre }]}>{etat}</Text>
            {m.role && <Text style={s.doux}>{NOMS_ROLES[m.role]}</Text>}
            {!!m.versionHub && <Text style={s.doux}>{versionLisible(m.versionHub, Platform.OS === 'web' && suffit(m.role, 'admin'))}</Text>}
            {!!reponse && <Text style={s.doux}>{reponse}</Text>}
          </View>
        </View>
        {large && (
          <View testID="appareil" style={[r.colonne, r.moitie, r.separeGauche, { gap: 8 }]}>
            <Text style={s.rubrique}>{titreAppareil}</Text>
            {appareil}
          </View>
        )}
      </View>

      <View style={large ? r.rangee : r.bloc}>
        <View style={large ? r.jumeaux : r.bloc}>
          <View style={[r.bloc, large && r.moitie]}>
            <Text style={s.rubrique}>Maison</Text>
            <View testID="modes" style={[s.carte, s.remplit, { opacity: m.injoignable ? 0.5 : 1 }]}>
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
                  <EtatLu nom="Mode" accent={accent.fond} {...lecture(mode, { normal: ['Normal', 'home-outline'], vacances: ['Vacances', 'bag-suitcase-outline'] })} />
                  <EtatLu nom="Été" accent={accent.fond} {...lecture(ete, { inactif: ['Non', 'weather-sunny-off'], actif: ['Oui', 'white-balance-sunny'] })} />
                </>
              )}
              {!!m.message && <Text style={s.texte}>{m.message}</Text>}
            </View>
          </View>

          {large && (
            <View style={[r.bloc, r.moitie]}>
              <Text style={s.rubrique}>Accès</Text>
              <View testID="acces" style={[s.carte, s.remplit]}>{acces}</View>
            </View>
          )}
        </View>
        {inviter && (
          <View style={[r.bloc, large && r.moitie]}>
            <Invites />
          </View>
        )}
      </View>

      {/* Web et tablette, administrateur (E06-REQ-36). */}
      {Platform.OS === 'web' && suffit(m.role, 'admin') && (
        <View style={r.bloc}>
          <Telephones />
        </View>
      )}

      {!large && (
        <View style={r.bloc}>
          <Text style={s.rubrique}>{titreAppareil}</Text>
          <View testID="appareil" style={s.carte}>
            {appareil}
            <View testID="acces" style={r.sousBloc}>
              <Text style={s.section}>Accès</Text>
              {acces}
            </View>
          </View>
        </View>
      )}
    </ScrollView>
  );
}

const r = StyleSheet.create({
  cote: { flexDirection: 'row', alignItems: 'flex-start', gap: 16 },
  entete: { justifyContent: 'space-between' },
  colonne: { minWidth: 0 },
  moitie: { flex: 1 },
  bloc: { gap: 14 },
  // Trois colonnes égales. « Maison » et « Accès » ont la même hauteur ;
  // « Invités » a au moins la leur, et grandit seul avec sa liste.
  rangee: { flexDirection: 'row', gap: 16 },
  jumeaux: { flexDirection: 'row', gap: 16, alignSelf: 'flex-start', flexGrow: 2, flexShrink: 1, flexBasis: 16 },
  separeGauche: { borderLeftWidth: 1, borderLeftColor: c.trait, paddingLeft: 16 },
  sousBloc: { gap: 8, borderTopWidth: 1, borderTopColor: c.trait, paddingTop: 10, marginTop: 4 },
  etatLu: { flexDirection: 'row', alignItems: 'center', gap: 12, minHeight: 56, borderRadius: 14, paddingHorizontal: 14, backgroundColor: c.controle },
  nomLu: { flex: 1 },
  valeurLue: { fontWeight: '700', fontSize: 16 },
  etatCompte: { fontWeight: '700', fontSize: 16 },
});
