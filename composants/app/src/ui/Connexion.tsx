// « Relier ce téléphone » : QR code à la maison (E06-REQ-13, 14), compte Google
// ailleurs (E06-REQ-24). La version web en ligne n'a que Google.
import { useState } from 'react';
import { Image, Platform, ScrollView, Text, TextInput, View } from 'react-native';
import { lireCode } from '../domaine/appairage';
import { useMaison } from '../donnees/maison';
import { accents, c } from '../theme';
import { Bouton, s } from './base';
import { portraits } from './portraits';
import { Scanner, useScanner } from './Scanner';

/** Après le scan du QR code d'un invité (E07 AD-2). */
function Invitation() {
  const m = useMaison();
  const [enCours, setEnCours] = useState(false);
  const accepter = async () => {
    setEnCours(true);
    await m.accepterInvitation();
    setEnCours(false);
  };
  const demande = m.invitation?.remplace || !!m.erreurInvite;
  return (
    <ScrollView testID="invitation" contentContainerStyle={[s.ecran, { paddingTop: 72, width: '100%', maxWidth: 420, alignSelf: 'center' }]}>
      <Image accessibilityLabel="NestorIA" source={portraits.jaune} style={{ width: 96, height: 96, borderRadius: 48, alignSelf: 'center' }} />
      <Text style={s.titre}>Bienvenue à la maison</Text>
      {!demande && <Text style={s.texte}>Ouverture de votre accès invité…</Text>}
      {!!m.erreurInvite && <Text accessibilityLiveRegion="polite" style={[s.texte, { color: c.panneEncre }]}>{m.erreurInvite}</Text>}
      {m.invitation?.remplace && !m.erreurInvite && (
        <Text style={s.texte}>Ce navigateur a déjà un accès à NestorIA. Devenir invité ici le remplace.</Text>
      )}
      {demande && (
        <>
          <Bouton titre={m.erreurInvite ? 'Réessayer' : 'Devenir invité'} desactive={enCours} fond={accents.jaune.fond} encre={accents.jaune.encre} onPress={() => void accepter()} />
          <Bouton titre={m.invitation?.remplace ? 'Garder mon accès' : 'Annuler'} desactive={enCours} onPress={m.refuserInvitation} />
        </>
      )}
    </ScrollView>
  );
}

const PAGE = [s.ecran, { paddingTop: 72, width: '100%', maxWidth: 420, alignSelf: 'center' }] as const;

/** Juste après l'appairage (E06-REQ-37) : facultatif, et refaisable depuis
 *  Réglages. */
function ProposerGoogle() {
  const m = useMaison();
  const [enCours, setEnCours] = useState(false);
  const [erreur, setErreur] = useState('');
  const associer = async () => {
    setEnCours(true);
    setErreur('');
    setErreur((await m.associerGoogle()) ?? '');
    setEnCours(false);
  };
  return (
    <ScrollView testID="proposer-google" contentContainerStyle={[...PAGE]}>
      <Image accessibilityLabel="NestorIA" source={portraits.jaune} style={{ width: 96, height: 96, borderRadius: 48, alignSelf: 'center' }} />
      <Text style={s.titre}>Téléphone ajouté</Text>
      <Text style={s.texte}>Associer un compte Google pour l'utiliser hors de la maison. Restez sur le Wi-Fi de la maison.</Text>
      {!!erreur && <Text accessibilityLiveRegion="polite" style={[s.texte, { color: c.panneEncre }]}>{erreur}</Text>}
      <Bouton titre="Associer un compte Google" desactive={enCours} fond={accents.jaune.fond} encre={accents.jaune.encre} onPress={() => void associer()} />
      <Bouton titre="Plus tard" desactive={enCours} onPress={m.plusTard} />
    </ScrollView>
  );
}

export function Connexion() {
  const m = useMaison();
  const [saisie, setSaisie] = useState('');
  const [erreur, setErreur] = useState('');
  const [enCours, setEnCours] = useState(false);
  const { scan, scanner, fermer } = useScanner(() => setErreur("Autorisez l'appareil photo, ou collez le code à la main."));

  const essayer = async (contenu: string) => {
    fermer();
    const code = lireCode(contenu);
    if (!code) return setErreur('Ce code ne vient pas de NestorIA.');
    setErreur('');
    setEnCours(true);
    if (code.genre === 'appairage') setErreur((await m.appairer(code.valeur)) ?? '');
    else if (!(await m.relier(code.valeur))) setErreur("La maison n'a pas accepté cet accès. Vérifiez le Wi-Fi et réessayez.");
    setEnCours(false);
  };

  if (scan) return <Scanner lu={(contenu) => void essayer(contenu)} annuler={fermer} />;

  if (m.proposerGoogle) return <ProposerGoogle />;

  if (m.invitation) return <Invitation />;

  const maisonPossible = Platform.OS !== 'web' || !m.distantPossible;

  return (
    <ScrollView contentContainerStyle={[...PAGE]}>
      <Image accessibilityLabel="NestorIA" source={portraits.jaune} style={{ width: 96, height: 96, borderRadius: 48, alignSelf: 'center' }} />
      <Text style={s.titre}>{maisonPossible ? 'Relier ce téléphone' : 'Votre maison, à distance'}</Text>
      {m.acces === 'refuse' && <Text style={[s.texte, { color: c.panneEncre }]}>L'accès de ce téléphone a été refusé ou a expiré.</Text>}
      {!!m.erreurInvite && <Text accessibilityLiveRegion="polite" style={[s.texte, { color: c.panneEncre }]}>{m.erreurInvite}</Text>}
      {m.distantPossible && (
        <>
          <Bouton titre="Se connecter avec Google" fond={accents.jaune.fond} encre={accents.jaune.encre} onPress={() => void m.connecterGoogle()} />
          {!!m.erreurGoogle && <Text accessibilityLiveRegion="polite" style={[s.texte, { color: c.panneEncre }]}>{m.erreurGoogle}</Text>}
        </>
      )}
      {maisonPossible && (
        <>
          {m.distantPossible && <Text style={s.section}>Je suis à la maison</Text>}
          <Text style={s.texte}>
            {m.appairable
              ? 'Sur la tablette ou le site, un administrateur ouvre Réglages puis « Ajouter un téléphone ». Scannez le code affiché.'
              : "Sur le hub, affichez le code d'accès avec « nestor-ia-hub jeton emettre --qr », puis scannez-le."}
          </Text>
          {m.reseauInterdit && <Text style={s.texte}>Autorisez l'accès au réseau local dans les réglages Android.</Text>}
          {Platform.OS !== 'web' && <Bouton titre="Scanner le code" desactive={enCours} fond={accents.jaune.fond} encre={accents.jaune.encre} onPress={() => void scanner()} />}
          <TextInput accessibilityLabel="Code d'accès" placeholder="Coller le code à la main" placeholderTextColor={c.encreDouce}
            autoCapitalize="none" autoCorrect={false} secureTextEntry value={saisie} onChangeText={setSaisie}
            style={{ minHeight: 48, borderRadius: 14, paddingHorizontal: 14, backgroundColor: c.surface, color: c.encre }} />
          <Bouton titre="Relier avec ce code" desactive={!saisie || enCours} onPress={() => void essayer(saisie)} />
          {enCours && <Text style={s.doux}>Connexion à la maison…</Text>}
          {!!erreur && <Text accessibilityLiveRegion="polite" style={[s.texte, { color: c.panneEncre }]}>{erreur}</Text>}
        </>
      )}
    </ScrollView>
  );
}
