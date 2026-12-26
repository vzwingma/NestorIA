// « Relier ce téléphone » : QR code à la maison (E06-REQ-13, 14), compte Google
// ailleurs (E06-REQ-24). La version web en ligne n'a que Google.
import { CameraView, useCameraPermissions } from 'expo-camera';
import { useState } from 'react';
import { Image, Platform, ScrollView, Text, TextInput, View } from 'react-native';
import { lireCode } from '../domaine/acces';
import { useMaison } from '../donnees/maison';
import { accents, c } from '../theme';
import { Bouton, s } from './base';
import { portraits } from './portraits';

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

export function Connexion() {
  const m = useMaison();
  const [permission, demander] = useCameraPermissions();
  const [scan, setScan] = useState(false);
  const [saisie, setSaisie] = useState('');
  const [erreur, setErreur] = useState('');

  const essayer = async (contenu: string) => {
    setScan(false);
    const jeton = lireCode(contenu);
    if (!jeton) return setErreur('Ce code ne vient pas de NestorIA.');
    setErreur('');
    if (!(await m.relier(jeton))) setErreur("La maison n'a pas accepté cet accès. Vérifiez le Wi-Fi et réessayez.");
  };

  const scanner = async () => {
    const p = permission?.granted ? permission : await demander();
    if (p.granted) setScan(true);
    else setErreur("Autorisez l'appareil photo, ou collez le code à la main.");
  };

  if (scan) {
    return (
      <View style={{ flex: 1 }}>
        <CameraView style={{ flex: 1 }} barcodeScannerSettings={{ barcodeTypes: ['qr'] }} onBarcodeScanned={(r) => void essayer(r.data)} />
        <Bouton titre="Annuler" onPress={() => setScan(false)} />
      </View>
    );
  }

  if (m.invitation) return <Invitation />;

  const maisonPossible = Platform.OS !== 'web' || !m.distantPossible;

  return (
    <ScrollView contentContainerStyle={[s.ecran, { paddingTop: 72, width: '100%', maxWidth: 420, alignSelf: 'center' }]}>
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
          <Text style={s.texte}>Sur le hub, affichez le code d'accès avec « nestor-ia-hub jeton emettre --qr », puis scannez-le.</Text>
          {m.reseauInterdit && <Text style={s.texte}>Autorisez l'accès au réseau local dans les réglages Android.</Text>}
          {Platform.OS !== 'web' && <Bouton titre="Scanner le code" fond={accents.jaune.fond} encre={accents.jaune.encre} onPress={() => void scanner()} />}
          <TextInput accessibilityLabel="Code d'accès" placeholder="Coller le code à la main" placeholderTextColor={c.encreDouce}
            autoCapitalize="none" autoCorrect={false} secureTextEntry value={saisie} onChangeText={setSaisie}
            style={{ minHeight: 48, borderRadius: 14, paddingHorizontal: 14, backgroundColor: c.surface, color: c.encre }} />
          <Bouton titre="Relier avec ce code" desactive={!saisie} onPress={() => void essayer(saisie)} />
          {!!erreur && <Text accessibilityLiveRegion="polite" style={[s.texte, { color: c.panneEncre }]}>{erreur}</Text>}
        </>
      )}
    </ScrollView>
  );
}
