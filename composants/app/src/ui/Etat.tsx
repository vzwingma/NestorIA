// Ce que partagent les vues de l'onglet État.
import { StyleSheet, Text, View } from 'react-native';
import { jourEtHeure } from '../domaine/affichage';
import type { Constat, Niveau } from '../domaine/etat';
import { c } from '../theme';
import { Icone, s, type NomIcone } from './base';

export const APPARENCE: Record<Niveau, { icone: NomIcone; marque: string; fond: string; encre: string; trait: string }> = {
  panne: { icone: 'alert-octagon-outline', marque: c.panneIcone, fond: c.panne, encre: c.panneEncre, trait: c.panneTrait },
  surveiller: { icone: 'alert-outline', marque: c.attention, fond: c.surface, encre: c.encre, trait: c.attention },
  sans: { icone: 'help', marque: c.encreDouce, fond: c.fond, encre: c.encreDouce, trait: c.absents },
  gris: { icone: 'minus', marque: c.absents, fond: c.surface, encre: c.encreDouce, trait: 'transparent' },
  ok: { icone: 'check', marque: c.presents, fond: c.surface, encre: c.encre, trait: 'transparent' },
};

export function Ligne({ constat, icone, plus, liens }: Readonly<{ constat: Constat; icone?: NomIcone; plus?: string[]; liens?: string[] }>) {
  const a = APPARENCE[constat.niveau];
  const panne = constat.niveau === 'panne';
  const encre = panne ? c.panneEncre : c.encre;
  let detail = c.encreDouce;
  if (panne) detail = c.panneEncre;
  else if (constat.niveau === 'surveiller') detail = c.attention;
  return (
    <View testID="constat" accessible style={[st.ligne, !!liens?.length && { alignItems: 'flex-start' }, panne && { backgroundColor: c.panne }]}>
      <Icone name={icone ?? a.icone} size={22} color={a.marque} />
      <View style={{ flex: 1 }}>
        <Text style={[s.texte, { fontWeight: '700', color: encre }]}>{constat.nom}</Text>
        <Text style={[s.doux, { color: detail }]}>{constat.texte}</Text>
        {!!constat.depuis && <Text style={[s.doux, { color: detail }]}>{`Depuis le ${jourEtHeure(constat.depuis)}`}</Text>}
        {plus?.map((t) => (
          <Text key={t} style={[s.doux, { color: detail }]}>{t}</Text>
        ))}
        {!!liens?.length && (
          <View testID="liens" style={st.liens}>
            <Text style={[s.doux, { color: detail, fontWeight: '700' }]}>Lien vers</Text>
            {liens.map((t) => (
              <Text key={t} style={[s.doux, st.puce, { color: detail }]}>{`• ${t}`}</Text>
            ))}
          </View>
        )}
      </View>
    </View>
  );
}

export const st = StyleSheet.create({
  cadre: { backgroundColor: c.bandeau, borderWidth: 1, borderColor: 'rgba(255,255,255,0.18)', borderRadius: 20, paddingVertical: 12, paddingHorizontal: 6, gap: 6 },
  vide: { paddingHorizontal: 12, paddingVertical: 4 },
  liens: { marginTop: 6, paddingTop: 6, borderTopWidth: 1, borderTopColor: c.trait, gap: 2 },
  puce: { paddingLeft: 10 },
  ligne: { flexDirection: 'row', gap: 12, alignItems: 'center', borderRadius: 14, paddingHorizontal: 12, paddingVertical: 8 },
});
