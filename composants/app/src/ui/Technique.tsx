// Vue « Technique » : le schéma des composants à leurs places (E06 AD-24).
import FontAwesome5 from '@expo/vector-icons/FontAwesome5';
import { useState } from 'react';
import { Image, Pressable, ScrollView, StyleSheet, Text, View } from 'react-native';
import { jourEtHeure } from '../domaine/affichage';
import { texteBilan, type EtatMaison } from '../domaine/etat';
import { DROITE, envoisDe, equipementsDe, HAUT, PI, placeDeLaBase, type Composant, type EtatTechnique } from '../domaine/technique';
import type { Equipement } from '../domaine/types';
import { c } from '../theme';
import { LigneElectricite } from './Energie';
import { Bouton, Icone, relief, s, type NomIcone } from './base';
import { marqueDe, type Marque } from './composants';
import { APPARENCE, Ligne, st } from './Etat';

function plusDe(composant: Composant | undefined): string[] {
  const m = composant?.mesure;
  const out: string[] = [];
  if (m?.sauvegardeLe) out.push(`Dernière sauvegarde : ${jourEtHeure(m.sauvegardeLe)}`);
  if (m?.pi?.processeurPct !== undefined) out.push(`Processeur ${m.pi.processeurPct} %`);
  if (m?.pi?.disquePct !== undefined) out.push(`Disque ${m.pi.disquePct} %`);
  if (m?.pi?.memoireDisponibleMo !== undefined) out.push(`${m.pi.memoireDisponibleMo} Mo de mémoire disponible`);
  if (m) out.push(...envoisDe(m, jourEtHeure));
  return out;
}

/** La place prise dans MongoDB, sous le détail de l'historique (E06-REQ-127). */
function Place({ base, couleur }: Readonly<{ base: NonNullable<Composant['mesure']>['base']; couleur: string }>) {
  if (!base) return null;
  const p = placeDeLaBase(base);
  return (
    <View testID="place-base" style={{ gap: 10 }}>
      <Text style={s.rubrique}>Base de données</Text>
      <View style={[st.cadre, d.place]}>
        <Text style={s.doux}><Text style={s.titre}>{p.utilise}</Text>{` utilisés sur ${p.offerts}`}</Text>
        <View style={d.jauge}><View style={[d.rempli, { width: `${p.part * 100}%`, backgroundColor: couleur }]} /></View>
        <Text style={s.doux}>{`${p.pourcent} de l'offre gratuite, index compris`}</Text>
        <Text style={s.doux}>{`Relevé le ${jourEtHeure(base.releveLe)}`}</Text>
      </View>
    </View>
  );
}

function Pastille({ marque }: Readonly<{ marque: Marque }>) {
  if (marque.image) return <Image source={marque.image} style={d.image} accessible={false} />;
  if (marque.logo) return <FontAwesome5 name={marque.icone} brand size={24} color={marque.couleur} />;
  return <Icone name={marque.icone} size={24} color={marque.couleur} />;
}

export function Technique({
  etat, maison, equipements, icones, large, titre, configuration, lu, depart = '', historique, electricite,
}: Readonly<{
  etat: EtatTechnique;
  maison: EtatMaison;
  equipements: Equipement[];
  icones: Record<Equipement['type'], NomIcone>;
  large: boolean;
  titre: React.ReactNode;
  configuration: () => void;
  lu: boolean;
  /** La fiche ouverte au retour des graphes. */
  depart?: string;
  /** Graphes du Raspberry Pi (E06-REQ-107). */
  historique: () => void;
  /** Graphes de l'électricité, depuis la fiche du Linky ; absent sur téléphone. */
  electricite?: () => void;
}>) {
  const [choisi, setChoisi] = useState(depart);

  const boite = (cle: string, style?: object) => {
    const composant = etat.composants.get(cle) ?? etat.autres.find((x) => x.id === cle);
    if (!composant) return null;
    const a = APPARENCE[composant.niveau];
    const marque = marqueDe(cle);
    const ici = choisi === cle;
    let bord: string = a.trait === 'transparent' ? d.boite.borderColor : a.trait;
    if (ici) bord = c.blanc;
    return (
      <Pressable
        key={cle}
        testID={`composant-${cle}`}
        accessibilityRole="button"
        accessibilityState={{ selected: ici }}
        accessibilityLabel={[composant.nom, marque.technique, composant.resume, ici ? 'choisi' : ''].filter(Boolean).join(', ')}
        onPress={() => setChoisi(ici ? '' : cle)}
        style={[d.boite, relief, style, { backgroundColor: a.fond, borderColor: bord, borderStyle: composant.niveau === 'sans' ? 'dashed' : 'solid' }]}
      >
        <View style={[d.marque, !marque.image && { backgroundColor: `${marque.couleur}2E` }]}>
          <Pastille marque={marque} />
        </View>
        <View style={d.textes}>
          <Text style={[s.texte, { fontWeight: '700', color: a.encre }]}>{composant.nom}</Text>
          {!!marque.technique && <Text style={[s.doux, { color: marque.couleur }]}>{marque.technique}</Text>}
          <Text style={[s.doux, composant.niveau === 'panne' && { color: c.panneEncre }]}>{composant.resume}</Text>
        </View>
        <Icone name={a.icone} size={17} color={a.marque} />
      </Pressable>
    );
  };

  /** Trait entre deux places ; en pointillés quand ce qu'il mène ne répond pas. */
  const trait = (cles: string[]) => {
    const casse = cles.some((k) => etat.composants.get(k)?.niveau === 'panne');
    return <View style={[d.trait, { borderColor: casse ? c.panneIcone : c.presents, borderStyle: casse ? 'dashed' : 'solid' }]} />;
  };

  const presents = (cles: string[]) => cles.filter((k) => etat.composants.has(k));
  const schema = (
    <View testID="schema" style={{ gap: 0 }}>
      {presents(HAUT).length > 0 && (
        <>
          {/* Chaque service en ligne a son trait : le hub parle à chacun par la Freebox. */}
          <View style={[d.rangee, { alignItems: 'stretch' }]}>
            {presents(HAUT).map((k) => (
              <View key={k} style={{ flex: 1, maxWidth: 320 }}>
                {boite(k, { flexGrow: 1 })}
                {trait([k])}
              </View>
            ))}
          </View>
        </>
      )}
      {boite('freebox')}
      <View style={[d.rangee, { justifyContent: 'space-around', height: 40 }]}>
        {trait([])}
        {trait(['nas'])}
      </View>
      <View style={[d.rangee, { alignItems: 'flex-start', justifyContent: 'space-between' }]}>
        <View style={d.pi}>{presents(PI).map((k) => boite(k))}</View>
        <View style={{ flex: 1, gap: 14 }}>
          {presents(DROITE).map((k) => (
            <View key={k}>
              {/* La box Tydom et le Linky sont menés par le hub, pas seulement par le réseau. */}
              {(k === 'tydom' || k === 'linky') && <View style={[d.liaison, { borderColor: etat.composants.get(k)?.niveau === 'panne' ? c.panneIcone : c.presents }]} />}
              {boite(k)}
            </View>
          ))}
        </View>
      </View>
      {etat.autres.length > 0 && (
        <View testID="autres" style={{ gap: 10, marginTop: 14 }}>
          <Text style={s.rubrique}>Autres composants</Text>
          {etat.autres.map((x) => boite(x.id))}
        </View>
      )}
    </View>
  );

  const detail = choisi ? (etat.composants.get(choisi) ?? etat.autres.find((x) => x.id === choisi)) : undefined;
  const lignes = choisi ? etat.soucis.filter((x) => x.id === choisi) : etat.soucis;
  const menes = equipementsDe(choisi, equipements, maison);
  const panneau = (
    <>
      <View testID="soucis-techniques" style={{ gap: 10 }}>
        <Text style={s.rubrique}>{detail ? detail.nom : 'Ce qui ne va pas'}</Text>
        {!lu && <View style={st.cadre}><Text style={[s.doux, st.vide]}>Pas encore lu</Text></View>}
        {lu && lignes.length === 0 && (
          detail
            ? <View style={st.cadre}><Ligne constat={detail} plus={plusDe(detail)} /></View>
            : <View style={st.cadre}><Text style={[s.doux, st.vide]}>Rien à signaler.</Text></View>
        )}
        {lignes.length > 0 && (
          <View style={st.cadre}>
            {lignes.map((x) => (
              <Ligne key={`${x.id}-${x.texte}`} constat={x} plus={plusDe(etat.composants.get(x.id))} />
            ))}
          </View>
        )}
      </View>
      {choisi === 'historique' && <Place base={detail?.mesure?.base} couleur={marqueDe(choisi).couleur} />}
      {choisi === 'raspberry_pi' && <Bouton titre="Voir l'historique" onPress={historique} />}
      {choisi === 'linky' && electricite && <LigneElectricite ouvrir={electricite} />}
      {lu && menes.length > 0 && (
        <View testID="equipements-techniques" style={{ gap: 10 }}>
          <Text style={s.rubrique}>Équipements</Text>
          <View style={st.cadre}>
            {menes.map(({ constat, type }) => (
              <Ligne key={`${constat.id}-${constat.texte}`} constat={constat} icone={icones[type]} />
            ))}
          </View>
        </View>
      )}
      <Pressable accessibilityRole="button" onPress={configuration} style={[d.configuration, relief]}>
        <Icone name="file-document-outline" size={20} color={c.encre} />
        <Text style={[s.texte, { fontWeight: '700', flex: 1 }]}>Configuration du hub</Text>
        <Icone name="chevron-right" size={22} color={c.encre} />
      </Pressable>
    </>
  );

  const bilan = <Text testID="bilan-technique" accessibilityRole="header" style={s.titre}>{lu ? texteBilan(etat.bilan) : 'Lecture…'}</Text>;
  if (!large) {
    return (
      <ScrollView contentContainerStyle={s.ecran}>
        {titre}
        {bilan}
        {schema}
        {panneau}
      </ScrollView>
    );
  }
  return (
    <View style={[s.ecran, { flex: 1 }]}>
      {titre}
      {bilan}
      <View style={d.colonnes}>
        <ScrollView style={{ flex: 2 }}>{schema}</ScrollView>
        <ScrollView style={{ flex: 1 }} contentContainerStyle={{ gap: 14 }}>{panneau}</ScrollView>
      </View>
    </View>
  );
}

const d = StyleSheet.create({
  place: { paddingHorizontal: 18 },
  jauge: { height: 10, borderRadius: 5, backgroundColor: c.controle, overflow: 'hidden' },
  rempli: { height: '100%', minWidth: 4, borderRadius: 5 },
  colonnes: { flex: 1, flexDirection: 'row', gap: 16 },
  rangee: { flexDirection: 'row', gap: 14, justifyContent: 'center' },
  boite: { borderWidth: 1, borderColor: 'rgba(255,255,255,0.28)', borderRadius: 10, padding: 10, gap: 10, minHeight: 56, backgroundColor: c.surface, flexDirection: 'row', alignItems: 'flex-start' },
  marque: { width: 40, height: 40, borderRadius: 10, alignItems: 'center', justifyContent: 'center' },
  image: { width: 40, height: 40 },
  textes: { flex: 1, gap: 2 },
  trait: { width: 2, height: 28, alignSelf: 'center', borderLeftWidth: 2 },
  liaison: { position: 'absolute', right: '100%', top: '50%', width: 14, borderTopWidth: 2 },
  pi: { flex: 1, gap: 14, borderWidth: 1, borderColor: c.trait, backgroundColor: c.bandeau, borderRadius: 14, padding: 14 },
  configuration: { flexDirection: 'row', alignItems: 'center', gap: 12, backgroundColor: c.controle, borderRadius: 14, padding: 16 },
});
