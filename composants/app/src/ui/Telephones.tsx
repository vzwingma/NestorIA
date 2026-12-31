// Ajouter un téléphone par QR code et lister les téléphones (E06-REQ-36, 27).
// La révocation viendra avec E05 story 5 : la liste se lit seulement.
import { useQuery, useQueryClient } from '@tanstack/react-query';
import { useState } from 'react';
import { Text, View } from 'react-native';
import type { components, paths } from '../api/schema';
import { heure } from '../domaine/affichage';
import { contenuDuCode, nomDuProfil, sansTelephoneReconnu } from '../domaine/appairage';
import { dateDeFin, reste } from '../domaine/invites';
import { PHRASE_PERDUE, phraseDeRefus } from '../domaine/refus';
import { useMaison } from '../donnees/maison';
import { accents, c } from '../theme';
import { Bouton, Feuille, s } from './base';
import { useMaintenant } from './Invites';
import { QRCode } from './QRCode';

type Appareil = components['schemas']['Appareil'];
type Profil = paths['/api/v1/profils']['get']['responses'][200]['content']['application/json']['profils'][number];

interface Code {
  appareil: Appareil;
  code: string;
  codeFinLe: string;
}

/** Pendant l'affichage d'un QR code : savoir vite que le téléphone est relié. */
const PERIODE_CODE = 3000;
const PERIODE = 60_000;

function etatDe(a: Appareil): string {
  if (a.etat === 'attendu') return `Attendu, code valable jusqu'à ${heure(a.codeFinLe ?? a.creeLe)}`;
  return a.vuLe ? `Relié, vu le ${dateDeFin(a.vuLe)}` : 'Relié';
}

function AfficherCode({ donne, relie, nouveau, fermer }: Readonly<{
  donne: Code; relie: boolean; nouveau: () => void; fermer: () => void;
}>) {
  const accent = accents[useMaison().couleur];
  const temps = reste(donne.codeFinLe, useMaintenant());
  if (relie) {
    return (
      <Feuille titre="Téléphone ajouté" fermer={fermer}>
        <Bouton titre="Terminé" fond={accent.fond} encre={accent.encre} onPress={fermer} />
      </Feuille>
    );
  }
  return (
    <Feuille titre="Faites scanner ce code" fermer={fermer}>
      {temps ? (
        <>
          <QRCode libelle="QR code d'appairage" contenu={contenuDuCode(donne.code)} />
          <Text style={s.texte}>{`Avec l'application NestorIA du nouveau téléphone, sur le Wi-Fi de la maison. Il sert une seule fois, encore ${temps}.`}</Text>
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

export function Telephones() {
  const m = useMaison();
  const accent = accents[m.couleur];
  const client = useQueryClient();
  const [ouvert, setOuvert] = useState(false);
  const [profilId, setProfilId] = useState('');
  const [donne, setDonne] = useState<Code | null>(null);
  const [attente, setAttente] = useState(false);
  const [erreur, setErreur] = useState<string | null>(null);
  const lisible = m.actif && !m.injoignable;
  const lire = async <T,>(chemin: string): Promise<T> => {
    const r = await m.requete<T>(chemin);
    if (r?.statut !== 200) throw new Error(chemin);
    return r.corps;
  };
  const appareils = useQuery({
    queryKey: ['appareils'],
    queryFn: async () => (await lire<{ appareils: Appareil[] }>('/appareils')).appareils,
    enabled: lisible,
    refetchInterval: donne ? PERIODE_CODE : PERIODE,
  });
  const profils = useQuery({
    queryKey: ['profils'],
    queryFn: async () => (await lire<{ profils: Profil[] }>('/profils')).profils,
    enabled: lisible,
  });
  const montres = (appareils.data ?? []).filter((a) => a.etat !== 'expire');
  const relie = !!donne && montres.some((a) => a.id === donne.appareil.id && a.etat === 'relie');
  const bloque = attente || m.injoignable;
  // Rien tant que les deux listes ne sont pas lues.
  const manquants = appareils.data && profils.data ? sansTelephoneReconnu(profils.data, appareils.data) : [];

  const creer = async (pour: string) => {
    setAttente(true);
    setErreur(null);
    const r = await m.requete<Code>('/appareils', { methode: 'POST', corps: { profilId: pour } });
    setAttente(false);
    if (r?.statut === 201) {
      setOuvert(false);
      setDonne(r.corps);
    } else {
      setDonne(null);
      setOuvert(true);
      setErreur(r ? phraseDeRefus(r.statut, r.corps.motif) : PHRASE_PERDUE);
    }
    await client.invalidateQueries({ queryKey: ['appareils'] });
  };

  return (
    <>
      <Text style={s.rubrique}>Téléphones</Text>
      <View testID="telephones" style={s.carte}>
        {montres.length === 0 && <Text style={s.doux}>Un téléphone relié par QR code pilote la maison, même sans internet.</Text>}
        {montres.map((a) => (
          <View key={a.id} testID="telephone" style={{ gap: 2 }}>
            <Text style={s.texte}>{`${a.nom || 'Téléphone'} · ${nomDuProfil(profils.data?.find((p) => p.id === a.profilId))}`}</Text>
            <Text style={s.doux}>{etatDe(a)}</Text>
          </View>
        ))}
        {manquants.length > 0 && (
          <Text testID="presence-incomplete" style={s.doux}>
            {`La maison ne passe pas en « Absents » : aucun téléphone reconnu pour ${manquants.join(', ')}. Appairez-en un, puis ouvrez NestorIA sur le Wi-Fi.`}
          </Text>
        )}
        {!!erreur && !ouvert && <Text accessibilityLiveRegion="polite" style={[s.texte, { color: c.panneEncre }]}>{erreur}</Text>}
        <Bouton titre="Ajouter un téléphone" desactive={bloque} onPress={() => { setErreur(null); setProfilId(''); setOuvert(true); }} />
      </View>
      {ouvert && (
        <Feuille titre="Ajouter un téléphone" fermer={() => setOuvert(false)}>
          <Text style={s.texte}>Pour qui ?</Text>
          <View testID="profils" style={s.ligne}>
            {(profils.data ?? []).map((p) => (
              <Bouton key={p.id} titre={nomDuProfil(p)} fond={p.id === profilId ? accent.fond : c.controle}
                encre={p.id === profilId ? accent.encre : c.encre} onPress={() => setProfilId(p.id)} />
            ))}
          </View>
          {!!erreur && <Text accessibilityLiveRegion="polite" style={[s.texte, { color: c.panneEncre }]}>{erreur}</Text>}
          <Bouton titre="Afficher le QR code" desactive={bloque || !profilId} fond={accent.fond} encre={accent.encre}
            onPress={() => void creer(profilId)} />
        </Feuille>
      )}
      {donne && <AfficherCode donne={donne} relie={relie} nouveau={() => void creer(profilId)} fermer={() => setDonne(null)} />}
    </>
  );
}
