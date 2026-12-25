// Onglet État, vue Maison : où est le problème et ce qui marche encore.
// Aucune commande de la maison ici (E06 AD-21).
import { useQuery } from '@tanstack/react-query';
import { useIsFocused } from 'expo-router';
import { useState } from 'react';
import { Pressable, RefreshControl, ScrollView, StyleSheet, Text, useWindowDimensions, View } from 'react-native';
import { useSafeAreaInsets } from 'react-native-safe-area-context';
import { heure, jourEtHeure } from '../src/domaine/affichage';
import { detailPasserelle, etatMaison, etatPiece, etatPlayer, lignesDePiece, texteBilan, type Constat, type Niveau } from '../src/domaine/etat';
import type { Equipement, Piece } from '../src/domaine/types';
import { useMaison } from '../src/donnees/maison';
import { c } from '../src/theme';
import { Icone, s, type NomIcone } from '../src/ui/base';
import { ecranLarge } from '../src/ui/ecran';
import { PanneauInjoignable, Voile } from '../src/ui/Injoignable';
import { Disposition } from '../src/ui/Plan';

const APPARENCE: Record<Niveau, { icone: NomIcone; marque: string; fond: string; encre: string; trait: string }> = {
  panne: { icone: 'alert-octagon-outline', marque: c.panneIcone, fond: c.panne, encre: c.panneEncre, trait: c.panneTrait },
  surveiller: { icone: 'alert-outline', marque: c.attention, fond: c.surface, encre: c.encre, trait: c.attention },
  sans: { icone: 'help', marque: c.encreDouce, fond: c.fond, encre: c.encreDouce, trait: c.absents },
  gris: { icone: 'minus', marque: c.absents, fond: c.surface, encre: c.encreDouce, trait: 'transparent' },
  ok: { icone: 'check', marque: c.presents, fond: c.surface, encre: c.encre, trait: 'transparent' },
};

const ICONES: Record<Equipement['type'], NomIcone> = {
  lumiere: 'lightbulb-outline',
  lumiere_switch: 'power-socket-fr',
  prise: 'power-socket-fr',
  capteur_climat: 'thermometer',
  capteur_ouverture: 'window-closed-variant',
  bouton: 'gesture-tap-button',
  volet: 'window-shutter',
  thermostat: 'radiator',
};

function Ligne({ constat, icone }: Readonly<{ constat: Constat; icone?: NomIcone }>) {
  const a = APPARENCE[constat.niveau];
  const panne = constat.niveau === 'panne';
  const encre = panne ? c.panneEncre : c.encre;
  let detail = c.encreDouce;
  if (panne) detail = c.panneEncre;
  else if (constat.niveau === 'surveiller') detail = c.attention;
  return (
    <View testID="constat" accessible style={[st.ligne, panne && { backgroundColor: c.panne }]}>
      <Icone name={icone ?? a.icone} size={22} color={a.marque} />
      <View style={{ flex: 1 }}>
        <Text style={[s.texte, { fontWeight: '700', color: encre }]}>{constat.nom}</Text>
        <Text style={[s.doux, { color: detail }]}>{constat.texte}</Text>
        {!!constat.depuis && <Text style={[s.doux, { color: detail }]}>{`Depuis le ${jourEtHeure(constat.depuis)}`}</Text>}
      </View>
    </View>
  );
}

export default function EcranEtat() {
  const m = useMaison();
  const marge = useSafeAreaInsets();
  const fenetre = useWindowDimensions();
  const [choisie, setChoisie] = useState('');
  // Les mesures ne sont demandées que quand l'onglet est à l'écran (AD-27). Une
  // seule clé pour les deux voies : maison injoignable, les dernières restent.
  const visible = useIsFocused();
  const mesures = useQuery({
    queryKey: ['mesures'], queryFn: m.lireMesures, enabled: m.actif && !m.injoignable && visible && !!m.maison,
    refetchInterval: () => Math.max(30_000, m.periode()), retry: false,
  });

  const maison = m.maison;
  if (!maison) {
    return (
      <View style={[s.ecran, { flex: 1, paddingTop: marge.top + 16 }]}>
        {m.injoignable ? <PanneauInjoignable /> : <Text style={s.doux}>Lecture de la maison…</Text>}
      </View>
    );
  }

  const etat = etatMaison(maison.equipements, maison.alertes, mesures.data ?? [], m.coupees);
  const player = etatPlayer(mesures.data);
  const piece = maison.pieces.find((p) => p.id === choisie);
  const large = ecranLarge(fenetre);

  const case_ = (p: Piece, place: object) => {
    const { niveau, texte } = etatPiece(p.id, maison.equipements, etat);
    const a = APPARENCE[niveau];
    const ici = p.id === choisie;
    return (
      <Pressable key={p.id} accessibilityRole="button" accessibilityState={{ selected: ici }}
        accessibilityLabel={[p.nom, texte, ici ? 'choisie' : ''].filter(Boolean).join(', ')}
        onPress={() => setChoisie(ici ? '' : p.id)} style={[st.case, place]}>
        <View style={[st.piece, { backgroundColor: a.fond, borderColor: ici ? c.blanc : a.trait, borderStyle: niveau === 'sans' ? 'dashed' : 'solid' }]}>
          <Text numberOfLines={2} style={[st.nom, { color: a.encre }]}>{p.nom}</Text>
          <View style={st.etat}>
            <Icone name={a.icone} size={15} color={a.marque} />
            <Text style={[st.texte, { color: a.encre }]}>{texte}</Text>
          </View>
        </View>
      </Pressable>
    );
  };

  const causes = etat.passerelles.map((p) => (
    <View key={p.id} testID="passerelle" accessible style={[s.carte, { backgroundColor: c.panne }]}>
      <Text style={[s.section, { color: c.panneEncre }]}>{`${p.nom} ne répond plus`}</Text>
      {p.texte !== `${p.nom} ne répond plus` && <Text style={[s.texte, { color: c.panneEncre }]}>{p.texte}</Text>}
      <Text style={[s.texte, { color: c.panneEncre }]}>{detailPasserelle(p.id, maison.equipements)}</Text>
      {!!p.depuis && <Text style={[s.doux, { color: c.panneEncre }]}>{`Depuis le ${jourEtHeure(p.depuis)}`}</Text>}
    </View>
  ));
  const autres = etat.soucis.filter((x) => !etat.passerelles.includes(x));
  const detail = piece ? (
    <View testID="piece-etat" style={st.cadre}>
      <Text style={[s.section, { paddingHorizontal: 8 }]}>{piece.nom}</Text>
      {lignesDePiece(piece.id, maison.equipements, etat).map(({ constat, type }) => (
        <Ligne key={`${constat.id}-${constat.texte}`} constat={constat} icone={ICONES[type]} />
      ))}
    </View>
  ) : (
    <View testID="soucis" style={{ gap: 10 }}>
      <Text style={s.section}>Ce qui ne va pas</Text>
      {autres.length === 0 ? (
        <Text style={s.doux}>{etat.passerelles.length ? 'Rien d’autre.' : 'Rien à signaler.'}</Text>
      ) : (
        <View style={st.cadre}>
          {autres.map((x) => {
            const type = maison.equipements.find((e) => e.id === x.id)?.type;
            return <Ligne key={`${x.id}-${x.texte}`} constat={x} icone={type && ICONES[type]} />;
          })}
        </View>
      )}
    </View>
  );
  const tele = player && (
    <View testID="television" style={{ gap: 10 }}>
      <Text style={s.section}>Télévision</Text>
      <View style={st.cadre}><Ligne constat={player} icone="television" /></View>
    </View>
  );
  const titre = <Text testID="bilan" accessibilityRole="header" style={s.titre}>{texteBilan(etat.bilan)}</Text>;
  const plan = <Disposition repere="plan-etat" pieces={maison.pieces} rendre={case_} contour={c.trait} hauteur={large ? Math.min(fenetre.height * 0.68, 600) : undefined} />;

  return (
    <View style={{ flex: 1, paddingTop: marge.top }}>
      {large ? (
        <View style={[s.ecran, { flex: 1 }]}>
          {titre}
          <View style={st.colonnes}>
            <ScrollView testID="gauche" style={{ flex: 2 }} contentContainerStyle={{ gap: 14 }}>
              {causes}
              {plan}
            </ScrollView>
            <ScrollView testID="panneau" style={{ flex: 1 }} contentContainerStyle={{ gap: 14 }}>
              {detail}
              {tele}
            </ScrollView>
          </View>
        </View>
      ) : (
        <ScrollView contentContainerStyle={s.ecran} refreshControl={<RefreshControl refreshing={false} onRefresh={m.relire} />}>
          {titre}
          {causes}
          {plan}
          {detail}
          {tele}
        </ScrollView>
      )}
      {m.injoignable && (
        <>
          <Voile />
          <PanneauInjoignable depuis={heure(maison.luLe)} />
        </>
      )}
    </View>
  );
}

const st = StyleSheet.create({
  colonnes: { flex: 1, flexDirection: 'row', gap: 16 },
  case: { padding: 2 },
  piece: { flex: 1, borderRadius: 4, padding: 6, gap: 4, borderWidth: 2, overflow: 'hidden' },
  nom: { fontSize: 14, lineHeight: 18, minHeight: 36, fontWeight: '700' },
  etat: { flexDirection: 'row', gap: 4, alignItems: 'flex-start' },
  texte: { fontSize: 13, flexShrink: 1 },
  cadre: { backgroundColor: c.bandeau, borderWidth: 1, borderColor: 'rgba(255,255,255,0.18)', borderRadius: 20, paddingVertical: 12, paddingHorizontal: 6, gap: 6 },
  ligne: { flexDirection: 'row', gap: 12, alignItems: 'center', borderRadius: 14, paddingHorizontal: 12, paddingVertical: 8 },
});
