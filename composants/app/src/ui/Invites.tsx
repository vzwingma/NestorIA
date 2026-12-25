// Inviter quelqu'un par QR code, suivre et retirer les invités (E07 AD-7).
import { useQuery, useQueryClient } from '@tanstack/react-query';
import { useIsFocused } from 'expo-router';
import qrcode from 'qrcode-generator';
import { useEffect, useMemo, useState } from 'react';
import { StyleSheet, Switch, Text, TextInput, View } from 'react-native';
import Svg, { Path } from 'react-native-svg';
import {
  aMontrer, DUREES, enCours, etatInvite, lienInvitation, nomInvite, presentParDefaut, REPERE_MAX, reste, type Invite, type InviteEtCode, type Jours,
} from '../domaine/invites';
import { PHRASE_PERDUE, phraseDeRefus } from '../domaine/refus';
import { useMaison } from '../donnees/maison';
import { SITE } from '../donnees/navigateur';
import { accents, c } from '../theme';
import { Bouton, Feuille, s } from './base';

/** Pendant l'affichage d'un QR code : savoir vite que l'invité est entré. */
const PERIODE_CODE = 3000;
const PERIODE = 60_000;
const COTE = 288;

function QRCode({ contenu }: Readonly<{ contenu: string }>) {
  const { cote, trace } = useMemo(() => {
    const qr = qrcode(0, 'L');
    qr.addData(contenu);
    qr.make();
    const n = qr.getModuleCount();
    let d = '';
    for (let y = 0; y < n; y++) for (let x = 0; x < n; x++) if (qr.isDark(y, x)) d += `M${x} ${y}h1v1h-1z`;
    return { cote: n, trace: d };
  }, [contenu]);
  return (
    <View testID="qr-code" accessibilityRole="image" accessibilityLabel="QR code de l'invité" style={st.qr}>
      {/* Marge blanche de quatre modules, exigée par les appareils photo. */}
      <Svg width={COTE} height={COTE} viewBox={`-4 -4 ${cote + 8} ${cote + 8}`}>
        <Path d={trace} fill="#000000" />
      </Svg>
    </View>
  );
}

function useMaintenant(): number {
  const [t, setT] = useState(Date.now());
  useEffect(() => {
    const m = setInterval(() => setT(Date.now()), 1000);
    return () => clearInterval(m);
  }, []);
  return t;
}

function AfficherCode({ donne, relie, nouveau, fermer }: Readonly<{
  donne: InviteEtCode; relie: boolean; nouveau: () => void; fermer: () => void;
}>) {
  const accent = accents[useMaison().couleur];
  const temps = reste(donne.codeFinLe, useMaintenant());
  if (relie) {
    return (
      <Feuille titre="Relié" fermer={fermer}>
        <Text style={s.texte}>{`${nomInvite(donne.invite)} peut piloter la maison.`}</Text>
        <Bouton titre="Terminé" fond={accent.fond} encre={accent.encre} onPress={fermer} />
      </Feuille>
    );
  }
  return (
    <Feuille titre="Faites scanner ce code" fermer={fermer}>
      {temps ? (
        <>
          <QRCode contenu={lienInvitation(SITE, donne.code)} />
          <Text style={s.texte}>{`Avec l'appareil photo du téléphone de l'invité. Il sert une seule fois, encore ${temps}.`}</Text>
        </>
      ) : (
        <>
          <Text style={s.texte}>Ce code n'est plus valable.</Text>
          <Bouton titre="Nouveau code" fond={accent.fond} encre={accent.encre} onPress={nouveau} />
        </>
      )}
      <Bouton titre="Fermer" onPress={fermer} />
    </Feuille>
  );
}

function Inviter({ creer, attente, erreur, fermer }: Readonly<{
  creer: (corps: { jours: Jours; present: boolean; repere?: string }) => void; attente: boolean; erreur: string | null; fermer: () => void;
}>) {
  const accent = accents[useMaison().couleur];
  const [repere, setRepere] = useState('');
  const [jours, setJours] = useState<Jours>(1);
  const [present, setPresent] = useState(true);
  return (
    <Feuille titre="Inviter" fermer={fermer}>
      <TextInput accessibilityLabel="Repère" placeholder="Repère facultatif, sans nom de personne" placeholderTextColor={c.encreDouce}
        maxLength={REPERE_MAX} value={repere} onChangeText={setRepere} style={st.saisie} />
      <Text style={s.texte}>Durée de l'accès</Text>
      <View testID="durees" style={s.ligne}>
        {DUREES.map((d) => (
          <Bouton key={d.jours} titre={d.nom} fond={d.jours === jours ? accent.fond : c.controle} encre={d.jours === jours ? accent.encre : c.encre}
            onPress={() => { setJours(d.jours); setPresent(presentParDefaut(d.jours)); }} />
        ))}
      </View>
      <View style={[s.ligne, { flexWrap: 'nowrap' }]}>
        <Switch accessibilityLabel="Reste à la maison" value={present} onValueChange={setPresent} />
        <View style={{ flex: 1 }}>
          <Text style={s.texte}>Reste à la maison</Text>
          <Text style={s.doux}>Tant que l'accès dure, la maison ne passe pas en Absents.</Text>
        </View>
      </View>
      {!!erreur && <Text accessibilityLiveRegion="polite" style={[s.texte, { color: c.panneEncre }]}>{erreur}</Text>}
      <Bouton titre="Afficher le QR code" desactive={attente} fond={accent.fond} encre={accent.encre}
        onPress={() => creer({ jours, present, ...(repere.trim() && { repere: repere.trim() }) })} />
    </Feuille>
  );
}

export function Invites() {
  const m = useMaison();
  const client = useQueryClient();
  const [ouvert, setOuvert] = useState(false);
  const [donne, setDonne] = useState<InviteEtCode | null>(null);
  const [aRetirer, setARetirer] = useState<Invite | null>(null);
  const [retires, setRetires] = useState<ReadonlySet<string>>(new Set());
  const [attente, setAttente] = useState(false);
  const [erreur, setErreur] = useState<string | null>(null);
  const visible = useIsFocused();
  useEffect(() => {
    if (!visible) setRetires(new Set());
  }, [visible]);
  const lecture = useQuery({
    queryKey: ['invites'],
    queryFn: async () => {
      const r = await m.requete<{ invites: Invite[] }>('/invites');
      if (r?.statut !== 200) throw new Error('/invites');
      return r.corps.invites;
    },
    enabled: m.actif && !m.injoignable,
    refetchInterval: donne ? PERIODE_CODE : PERIODE,
  });
  const invites = lecture.data ?? [];
  // Le hub efface le code dès qu'il a servi.
  const suivi = donne && invites.find((i) => i.id === donne.invite.id);
  const relie = suivi?.etat === 'actif' && !suivi.codeFinLe;

  const ecrire = async <T,>(chemin: string, methode: 'POST' | 'PUT', corps: unknown): Promise<T | null> => {
    setAttente(true);
    setErreur(null);
    const r = await m.requete<T>(chemin, { methode, corps });
    setAttente(false);
    if (!r) setErreur(PHRASE_PERDUE);
    else if (r.statut === 0 || r.statut >= 300) setErreur(phraseDeRefus(r.statut, r.corps.motif));
    // Relu avant de montrer un code : une liste plus ancienne le dirait déjà utilisé.
    await client.cancelQueries({ queryKey: ['invites'] });
    await client.refetchQueries({ queryKey: ['invites'] });
    return r && r.statut > 0 && r.statut < 300 ? r.corps : null;
  };
  const montrer = async (chemin: string, corps: unknown) => {
    const d = await ecrire<InviteEtCode>(chemin, 'POST', corps);
    if (!d) return;
    setOuvert(false);
    setDonne(d);
  };
  const nouveauCode = (i: Invite) => void montrer(`/invites/${i.id}/code`, {});
  const retirer = async (i: Invite) => {
    setARetirer(null);
    setRetires((deja) => new Set(deja).add(i.id));
    await ecrire(`/invites/${i.id}/etat`, 'PUT', { etat: 'retire' });
  };
  const montres = aMontrer(invites, retires);
  const bloque = attente || m.injoignable;

  return (
    <>
      <Text style={s.rubrique}>Invités</Text>
      <View testID="invites" style={[s.carte, s.remplit]}>
        {montres.length === 0 && <Text style={s.doux}>Un invité scanne un QR code et pilote la maison depuis son téléphone, sans compte.</Text>}
        {montres.map((i) => (
          <View key={i.id} testID="invite" style={{ gap: 6 }}>
            <Text style={enCours(i) ? s.texte : s.doux}>{nomInvite(i)}</Text>
            <Text style={s.doux}>{etatInvite(i)}</Text>
            {enCours(i) && (
              <View style={s.ligne}>
                <Bouton large titre="Nouveau code" desactive={bloque} onPress={() => nouveauCode(i)} />
                <Bouton large danger titre="Retirer" desactive={bloque} onPress={() => setARetirer(i)} />
              </View>
            )}
          </View>
        ))}
        {!!erreur && !ouvert && <Text accessibilityLiveRegion="polite" style={[s.texte, { color: c.panneEncre }]}>{erreur}</Text>}
        <View style={s.enBas}>
          <Bouton titre="Inviter" desactive={bloque} onPress={() => { setErreur(null); setOuvert(true); }} />
        </View>
      </View>
      {ouvert && (
        <Inviter attente={bloque} erreur={erreur} fermer={() => setOuvert(false)} creer={(corps) => void montrer('/invites', corps)} />
      )}
      {donne && <AfficherCode donne={donne} relie={relie} nouveau={() => nouveauCode(donne.invite)} fermer={() => setDonne(null)} />}
      {aRetirer && (
        <Feuille titre={`Retirer ${nomInvite(aRetirer)} ?`} fermer={() => setARetirer(null)}>
          <Text style={s.texte}>Son téléphone ne pourra plus rien voir ni commander. Pour lui rendre l'accès, il faudra l'inviter à nouveau.</Text>
          <Bouton danger titre="Retirer l'accès" onPress={() => void retirer(aRetirer)} />
          <Bouton titre="Annuler" onPress={() => setARetirer(null)} />
        </Feuille>
      )}
    </>
  );
}

const st = StyleSheet.create({
  qr: { backgroundColor: c.blanc, borderRadius: 14, alignSelf: 'center' },
  saisie: { minHeight: 48, borderRadius: 14, paddingHorizontal: 14, backgroundColor: c.surface, color: c.encre },
});
