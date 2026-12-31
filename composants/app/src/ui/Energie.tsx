// L'électricité du Linky dans l'écran « Historique » (E08 AD-8) : des barres en
// kWh, les chiffres à côté, et la même période de l'an dernier.
import { keepPreviousData, useQueries, useQuery } from '@tanstack/react-query';
import { useEffect, useId, useState } from 'react';
import { StyleSheet, Switch, Text, View } from 'react-native';
import Svg, { Defs, Line, Path, Pattern, Rect, Text as Texte } from 'react-native-svg';
import {
  barres, cheminEnergie, comparer, euros, hier, kwh, parJour,
  type Barre, type Comparaison, type Energie,
} from '../domaine/energie';
import { debutDe, jourDe, moment, titreDe, voisine, type Periode } from '../domaine/historique';
import { c } from '../theme';
import { Bouton, relief, s } from './base';
import { useLire } from './lecture';

const HAUTEUR = 240;
const GAUCHE = 40;
const BAS = 20;
const HAUT = 8;
const POLICE = 'Roboto, system-ui, sans-serif';

function useEnergie() {
  const lire = useLire();
  // Définitif quand la période est finie et que rien n'y manque.
  return (periode: Periode, jour: string) =>
    lire<Energie>(['energie', periode, jour], cheminEnergie(periode, jour), (e, quand) =>
      Date.parse(e.a) <= quand && e.total.joursConnus === e.total.jours);
}

const date = (o: Intl.DateTimeFormatOptions) => new Intl.DateTimeFormat('fr-FR', { timeZone: 'Europe/Paris', ...o });
const F_JOUR = date({ weekday: 'short', day: 'numeric', month: 'short' });
const F_MOIS = date({ month: 'long' });
const F_COURT = date({ month: 'short' });
const F_SEMAINE = date({ weekday: 'short', day: 'numeric' });

function nommer(b: Barre, periode: Periode): string {
  if (periode === 'jour') return moment(b.de, 'jour');
  return periode === 'annee' ? F_MOIS.format(b.de) : F_JOUR.format(b.de);
}

/** Les repères de l'axe du temps : une barre sur quelques-unes. */
function repere(b: Barre, i: number, periode: Periode): string {
  if (periode === 'jour') return i % 6 === 0 ? moment(b.de, 'jour').replace(/:00$/, ' h') : '';
  if (periode === 'semaine') return F_SEMAINE.format(b.de);
  if (periode === 'mois') return i % 7 === 0 ? String(i + 1) : '';
  return F_COURT.format(b.de);
}

/** Des traits ronds, de zéro au-dessus de la plus haute barre. */
function axe(max: number): number[] {
  const pas = [100, 200, 500, 1000, 2000, 5000, 10_000, 20_000, 50_000, 100_000, 200_000, 500_000].find((p) => max / p <= 5) ?? 1_000_000;
  return Array.from({ length: Math.max(1, Math.ceil(max / pas)) + 1 }, (_, i) => i * pas);
}

/** Les jours finis de la période qui n'ont pas de total (E08-REQ-12). */
const sansDonnee = (e: Energie) => (e.periode === 'jour' ? 0 : e.total.jours - e.total.joursConnus);

/** Ce qu'un lecteur d'écran entend du graphe (E06 AD-84). */
function resume(e: Energie): string[] {
  const sans = sansDonnee(e);
  return [e.total.wh === null ? '' : `total ${kwh(e.total.wh)}`, sans ? `jours sans donnée : ${sans}` : ''];
}

function Barres({
  liste, avant, periode, accent, titre,
}: Readonly<{ liste: Barre[]; avant?: (number | null)[]; periode: Periode; accent: string; titre: string[] }>) {
  const [largeur, setLargeur] = useState(0);
  const [vise, setVise] = useState<number | null>(null);
  const motif = useId();
  const traits = axe(Math.max(0, ...liste.map((b) => b.wh ?? 0), ...(avant ?? []).map((v) => v ?? 0)));
  const sommet = traits.at(-1)!;
  const large = Math.max(0, largeur - GAUCHE);
  const pas = large / liste.length;
  const epais = Math.max(1, pas * (avant ? 0.38 : 0.7));
  const x = (i: number) => GAUCHE + i * pas + (pas - epais * (avant ? 2 : 1)) / 2;
  const y = (v: number) => HAUT + (1 - v / sommet) * (HAUTEUR - HAUT - BAS);

  const choisie = vise === null ? undefined : liste[vise];
  let lu = '';
  if (choisie) {
    const dernier = avant?.[vise!];
    lu = `${nommer(choisie, periode)}, ${choisie.wh === null ? 'pas de donnée' : kwh(choisie.wh)}`;
    if (dernier !== null && dernier !== undefined) lu += `, l'an dernier ${kwh(dernier)}`;
  }

  const borner = (i: number) => Math.min(liste.length - 1, Math.max(0, i));
  // Version web seulement : la souris, le doigt ou les flèches du clavier.
  const viser = (e: { currentTarget: unknown; nativeEvent: unknown }) => {
    const boite = (e.currentTarget as Element).getBoundingClientRect();
    const dans = (e.nativeEvent as PointerEvent).clientX - boite.left - GAUCHE;
    setVise(dans < 0 || dans > large ? null : borner(Math.floor(dans / pas)));
  };
  const touches = {
    tabIndex: 0,
    onPointerDown: viser,
    onPointerMove: viser,
    onKeyDown: (e: { key: string; preventDefault: () => void }) => {
      if (e.key !== 'ArrowLeft' && e.key !== 'ArrowRight') return;
      e.preventDefault();
      const sens = e.key === 'ArrowLeft' ? -1 : 1;
      const bout = sens > 0 ? 0 : liste.length - 1;
      setVise(borner(vise === null ? bout : vise + sens));
    },
  } as object;

  return (
    <>
      <Text testID="lecture" style={[s.texte, st.lu]}>{lu || ' '}</Text>
      <View
        {...touches}
        accessible
        accessibilityRole="image"
        accessibilityLabel={[...titre, lu].filter(Boolean).join(', ')}
        style={st.zone}
        onLayout={(e) => setLargeur(e.nativeEvent.layout.width)}
      >
        {large > 0 && (
          <Svg width={largeur} height={HAUTEUR} pointerEvents="none">
            <Defs>
              <Pattern id={motif} width={8} height={8} patternUnits="userSpaceOnUse">
                <Rect width={8} height={8} fill={c.surface} />
                <Path d="M -2 2 L 2 -2 M 0 8 L 8 0 M 6 10 L 10 6" stroke={c.trait} strokeWidth={1.5} />
              </Pattern>
            </Defs>
            {traits.map((v) => (
              <Line key={v} x1={GAUCHE} x2={GAUCHE + large} y1={y(v)} y2={y(v)} stroke={c.trait} strokeWidth={1} />
            ))}
            {traits.map((v) => (
              <Texte key={v} x={GAUCHE - 6} y={y(v) + 4} fill={c.encreDouce} fontFamily={POLICE} fontSize={11} textAnchor="end">
                {(v / 1000).toLocaleString('fr-FR')}
              </Texte>
            ))}
            {liste.map((b, i) => b.manque && (
              <Rect key={b.de} testID="trou" x={GAUCHE + i * pas} y={HAUT} width={pas} height={HAUTEUR - HAUT - BAS} fill={`url(#${motif})`} />
            ))}
            {liste.map((b, i) => {
              const v = avant?.[i];
              return v !== null && v !== undefined && (
                <Rect key={b.de} testID="barre-avant" x={x(i)} y={y(v)} width={epais} height={y(0) - y(v)} fill={c.autre} />
              );
            })}
            {liste.map((b, i) => b.wh !== null && (
              <Rect key={b.de} testID="barre" x={x(i) + (avant ? epais : 0)} y={y(b.wh)} width={epais} height={y(0) - y(b.wh)} fill={accent} opacity={vise === null || vise === i ? 1 : 0.6} />
            ))}
            {liste.map((b, i) => (
              <Texte key={b.de} x={GAUCHE + (i + 0.5) * pas} y={HAUTEUR - 4} fill={c.encreDouce} fontFamily={POLICE} fontSize={11} textAnchor="middle">
                {repere(b, i, periode)}
              </Texte>
            ))}
          </Svg>
        )}
      </View>
    </>
  );
}

/** Les mois d'une année comparée, jusqu'au dernier jour fini. */
function moisDe(jour: string, jusqua: string): string[] {
  const mois: string[] = [];
  const annee = jour.slice(0, 4);
  for (let j = `${annee}-01-01`; j.startsWith(annee) && j <= jusqua; j = voisine('mois', j, 1)) mois.push(j);
  return mois;
}

/** La même période un an plus tôt ; une année se compare jour par jour, lus mois par mois. */
function useComparaison(active: boolean, periode: Periode, jour: string, lue: Energie | undefined, liste: Barre[]) {
  const demande = useEnergie();
  const dernier = hier();
  const comparable = active && (periode === 'mois' || periode === 'annee');
  let cette: string[] = [];
  if (comparable) cette = periode === 'mois' ? [debutDe('mois', jour)] : moisDe(jour, dernier);
  // Le premier du même mois, un an plus tôt.
  const avant = cette.map((j) => `${Number(j.slice(0, 4)) - 1}${j.slice(4)}`);
  const lectures = useQueries({ queries: [...cette, ...avant].map((j) => demande('mois', j)) });
  if (!comparable || !lue) return { attente: false, rate: false, relire: () => undefined, resultat: undefined };
  const lues = lectures.flatMap((q) => (q.data ? [q.data] : []));
  const complet = lues.length === lectures.length;
  const resultat: Comparaison | undefined = complet
    ? comparer(liste, periode as 'mois' | 'annee', parJour(lues.slice(0, cette.length)), parJour(lues.slice(cette.length)), dernier)
    : undefined;
  return {
    attente: !complet,
    rate: lectures.some((q) => q.isError && !q.data),
    relire: () => lectures.forEach((q) => q.isError && void q.refetch()),
    resultat,
  };
}

function Chiffre({ nom, valeur, fort = false }: Readonly<{ nom: string; valeur: string; fort?: boolean }>) {
  return (
    <View accessible style={st.chiffre}>
      <Text style={s.doux}>{nom}</Text>
      <Text style={fort ? s.section : s.texte}>{valeur}</Text>
    </View>
  );
}

function Chiffres({ e }: Readonly<{ e: Energie }>) {
  const { total } = e;
  const long = e.periode === 'mois' || e.periode === 'annee';
  const sans = sansDonnee(e);
  return (
    <>
      {total.wh !== null && (
        <>
          <Chiffre nom="Consommation" valeur={kwh(total.wh)} fort />
          <Chiffre nom="Coût" valeur={total.eur === null ? 'tarif inconnu' : euros(total.eur)} />
          {long && total.abonnementEur !== null && <Chiffre nom="Abonnement" valeur={euros(total.abonnementEur)} />}
          {long && total.eur !== null && total.abonnementEur !== null && <Chiffre nom="Total" valeur={euros(total.eur + total.abonnementEur)} fort />}
        </>
      )}
      {sans > 0 && <Text style={s.doux}>{`Jours sans donnée : ${sans}`}</Text>}
    </>
  );
}

const signe = (v: number) => `${v > 0 ? '+' : ''}${v.toLocaleString('fr-FR')} %`;

export function Electricite({
  periode, jour, accent, reculer,
}: Readonly<{ periode: Periode; jour: string; accent: string; reculer: (avant: boolean) => void }>) {
  const demande = useEnergie();
  const [compare, setCompare] = useState(false);
  // L'ancien graphe reste, estompé, pendant la lecture du nouveau (E06 AD-86).
  const q = useQuery({ ...demande(periode, jour), placeholderData: keepPreviousData });
  const e = q.data;
  // Une réponse d'un autre choix ne borne pas les flèches.
  const premiere = q.isPlaceholderData ? undefined : e?.premiere;
  useEffect(() => {
    if (premiere !== undefined) reculer(premiere !== null && debutDe(periode, jour) > premiere);
  }, [premiere, periode, jour, reculer]);
  const liste = e ? barres(e) : [];
  const comparaison = useComparaison(compare, periode, jour, q.isPlaceholderData ? undefined : e, liste);

  if (q.isError && (!e || q.isPlaceholderData)) {
    const ancien = q.error.message === '404';
    return (
      <View testID="historique-panne" style={st.panne}>
        <Text style={s.texte}>{ancien ? "Mettez à jour le hub pour voir l'électricité." : "L'historique ne répond pas."}</Text>
        {!ancien && <Bouton titre="Réessayer" onPress={() => void q.refetch()} />}
      </View>
    );
  }
  if (!e) return <View style={st.panne}><Text style={s.doux}>Lecture…</Text></View>;

  const detail = liste.some((b) => b.wh !== null);
  let vide = '';
  if (e.premiere === null) vide = 'Pas encore de relevé';
  else if (!detail && e.total.wh !== null) vide = 'Pas de détail par heure';
  // Des jours finis sans mesure se montrent hachurés.
  else if (!detail && !liste.some((b) => b.manque)) vide = 'Pas de donnée';
  const r = comparaison.resultat;
  const titre = [`Consommation, ${titreDe(e.periode, jourDe(Date.parse(e.de)))}`, ...resume(e)];
  return (
    <View style={[st.ligne, q.isPlaceholderData && st.estompe]}>
      <View testID="graphe-Électricité" style={st.carte}>
        <View style={st.entete}>
          <Text style={s.intertitre}>Électricité, en kWh</Text>
          {r && <Text style={s.doux}>l'an dernier en gris</Text>}
        </View>
        {vide
          ? <View style={st.vide}><Text style={s.doux}>{vide}</Text></View>
          : <Barres key={`${e.periode} ${e.de}`} liste={liste} avant={r?.avant} periode={e.periode} accent={accent} titre={titre} />}
      </View>
      <View testID="chiffres" style={st.chiffres}>
        <Chiffres e={e} />
        {(periode === 'mois' || periode === 'annee') && (
          <View style={[st.comparer, relief]}>
            <Text style={[s.texte, st.libelle]}>Comparer à l'an dernier</Text>
            <Switch
              accessibilityLabel="Comparer à l'an dernier"
              value={compare}
              onValueChange={setCompare}
              trackColor={{ true: accent, false: c.controle }}
              thumbColor={c.encre}
              // Version web : sans elle, le bouton allumé prend un vert étranger au thème.
              {...({ activeThumbColor: c.blanc } as object)}
            />
          </View>
        )}
        {comparaison.rate && (
          <>
            <Text style={s.texte}>L'historique ne répond pas.</Text>
            <Bouton titre="Réessayer" onPress={comparaison.relire} />
          </>
        )}
        {comparaison.attente && !comparaison.rate && <Text style={s.doux}>Lecture de l'an dernier…</Text>}
        {r?.totalAvant === null && <Text style={s.doux}>Aucun jour à comparer</Text>}
        {typeof r?.totalAvant === 'number' && <Chiffre nom="L'an dernier, mêmes jours" valeur={kwh(r.totalAvant)} />}
        {typeof r?.ecartPct === 'number' && <Chiffre nom="Écart" valeur={signe(r.ecartPct)} fort />}
      </View>
    </View>
  );
}

/** La ligne de l'onglet « Températures » ; rien tant qu'aucun relevé n'existe. */
export function LigneElectricite({ ouvrir }: Readonly<{ ouvrir: () => void }>) {
  const demande = useEnergie();
  const { data } = useQuery(demande('jour', hier()));
  if (!data?.derniere) return null;
  const { wh } = data.total;
  return <Bouton titre={`Électricité, hier : ${wh === null ? 'pas encore publiée' : kwh(wh)}`} onPress={ouvrir} />;
}

const st = StyleSheet.create({
  ligne: { flexDirection: 'row', flexWrap: 'wrap', gap: 14, flexGrow: 1, flexBasis: '100%', alignItems: 'flex-start' },
  carte: { flexGrow: 3, flexBasis: 520, backgroundColor: c.surface, borderRadius: 16, padding: 14, gap: 6 },
  entete: { flexDirection: 'row', justifyContent: 'space-between', gap: 8, flexWrap: 'wrap' },
  lu: { textAlign: 'right', fontWeight: '700' },
  zone: { height: HAUTEUR, touchAction: 'pan-y' } as object,
  vide: { height: HAUTEUR, alignItems: 'center', justifyContent: 'center' },
  chiffres: { flexGrow: 1, flexBasis: 220, backgroundColor: c.surface, borderRadius: 16, padding: 14, gap: 12 },
  chiffre: { gap: 2 },
  comparer: { flexDirection: 'row', alignItems: 'center', justifyContent: 'space-between', gap: 12, borderRadius: 14, padding: 12, backgroundColor: c.controle },
  libelle: { flexShrink: 1 },
  estompe: { opacity: 0.45 },
  panne: { flexGrow: 1, flexBasis: 420, minHeight: 300, borderRadius: 16, backgroundColor: c.surface, alignItems: 'center', justifyContent: 'center', gap: 12 },
});
