// Les bandes et les barres de l'historique : allumé, ouvert (E06 AD-88).
import { useId, useState, type ReactNode } from 'react';
import { StyleSheet, Text, View } from 'react-native';
import Svg, { Defs, Line, Path, Pattern, Rect, Text as Texte } from 'react-native-svg';
import { bandes, dureeEcrite, etatA, type Barre, type Genre } from '../domaine/bandes';
import { jourDe, moment, reperes, trous, type Periode, type Point } from '../domaine/historique';
import { c } from '../theme';
import { s } from './base';
import { Zone } from './Zone';

const HAUTEUR = 18;
const POLICE = 'Roboto, system-ui, sans-serif';

/** Des zones sans donnée, comme sur les courbes. */
function Hachures({ id, fond }: Readonly<{ id: string; fond: string }>) {
  return (
    <Defs>
      <Pattern id={id} width={8} height={8} patternUnits="userSpaceOnUse">
        <Rect width={8} height={8} fill={fond} />
        <Path d="M -2 2 L 2 -2 M 0 8 L 8 0 M 6 10 L 10 6" stroke={c.trait} strokeWidth={1.5} />
      </Pattern>
    </Defs>
  );
}

function Mesuree({ hauteur, children }: Readonly<{ hauteur: number; children: (largeur: number) => ReactNode }>) {
  const [largeur, setLargeur] = useState(0);
  return (
    <View style={{ flex: 1, height: hauteur }} onLayout={(e) => setLargeur(e.nativeEvent.layout.width)}>
      {largeur > 0 && <Svg width={largeur} height={hauteur}>{children(largeur)}</Svg>}
    </View>
  );
}

export interface LigneDeBande {
  cle: string;
  nom: string;
  genre: Genre;
  couleur: string;
  /** La période de la ligne. */
  de: number;
  a: number;
  etat?: Point[];
  hauteur?: Point[];
  /** À droite : « Allumée 5 h 40 », « Lecture… », « Pas lu ». */
  texte: string;
}

/** Une ligne : le nom, la bande sur sa période, puis le texte. */
export function Bande({ ligne: l, hauteur = HAUTEUR }: Readonly<{ ligne: LigneDeBande; hauteur?: number }>) {
  const motif = useId();
  const [vise, setVise] = useState<number | null>(null);
  const t = vise === null ? null : l.de + vise * (l.a - l.de);
  const dit = t === null ? null : etatA(l.genre, t, l.etat ?? [], l.hauteur);
  const bulle = t !== null && dit ? { part: vise!, titre: `${moment(t, 'jour')} · ${dit}` } : undefined;
  // Les flèches du clavier : dix minutes à la fois.
  const fleche = (sens: -1 | 1) => {
    const pas = 600_000 / (l.a - l.de);
    const bout = sens > 0 ? 0 : 1 - pas;
    setVise(vise === null ? bout : Math.min(1 - pas, Math.max(0, vise + sens * pas)));
  };
  const suite = bulle ? `, ${bulle.titre}` : '';
  const dessin = (largeur: number) => {
    const x = (instant: number) => ((instant - l.de) / (l.a - l.de)) * largeur;
    return (
      <Svg width={largeur} height={hauteur} pointerEvents="none">
        <Hachures id={motif} fond={c.bandeau} />
        <Rect width={largeur} height={hauteur} fill={c.controle} rx={3} />
        {reperes('jour', l.de).slice(1, 4).map((r) => <Line key={r.t} x1={x(r.t)} x2={x(r.t)} y1={0} y2={hauteur} stroke={c.trait} />)}
        {trous(l.etat ?? []).map((v) => <Rect key={v.de} testID="trou-bande" x={x(v.de)} width={Math.max(1, x(v.a) - x(v.de))} height={hauteur} fill={`url(#${motif})`} />)}
        {bandes(l.etat ?? [], l.hauteur, l.genre).map((b) => {
          // Une ouverture courte garde un trait visible.
          const large = Math.max(2, x(b.a) - x(b.de));
          const haut = Math.max(2, b.haut * hauteur);
          return <Rect key={b.de} testID="allume" x={x(b.de)} y={hauteur - haut} width={large} height={haut} fill={l.couleur} rx={1} />;
        })}
        {vise !== null && <Line x1={vise * largeur} x2={vise * largeur} y1={0} y2={hauteur} stroke={c.encre} />}
      </Svg>
    );
  };
  return (
    <View testID={`bande-${l.nom}`} style={[st.ligne, bulle && st.devant]}>
      <Text numberOfLines={1} style={[s.texte, st.nom]}>{l.nom}</Text>
      <View style={[st.trace, bulle && st.devant]}>
        <Zone hauteur={hauteur} label={`${l.nom}, ${l.texte}${suite}`} viser={setVise} fleche={fleche} bulle={bulle}>
          {dessin}
        </Zone>
      </View>
      <Text testID="texte-bande" numberOfLines={1} style={[s.doux, st.texte]}>{l.texte}</Text>
    </View>
  );
}

/** Les heures sous les bandes d'un jour ou d'une semaine. */
export function AxeDuJour({ de }: Readonly<{ de: number }>) {
  const axe = reperes('jour', de);
  // Comme les bandes, à l'échelle du temps : un jour de changement d'heure en a 23 ou 25.
  const place = (t: number, largeur: number) => ((t - axe[0].t) / (axe[4].t - axe[0].t)) * largeur;
  const ancres = ['start', 'middle', 'middle', 'middle', 'end'] as const;
  return (
    <View style={st.ligne}>
      <View style={st.nom} />
      <Mesuree hauteur={14}>
        {(largeur) =>
          axe.map((r, i) => (
            <Texte key={r.t} x={place(r.t, largeur)} y={11} fill={c.encreDouce} fontFamily={POLICE} fontSize={11} textAnchor={ancres[i]}>
              {r.texte}
            </Texte>
          ))
        }
      </Mesuree>
      <View style={st.texte} />
    </View>
  );
}

const HAUT_BARRES = 120;
const GAUCHE = 34;

const F_JOUR = new Intl.DateTimeFormat('fr-FR', { timeZone: 'Europe/Paris', day: 'numeric', month: 'short' });
const F_MOIS = new Intl.DateTimeFormat('fr-FR', { timeZone: 'Europe/Paris', month: 'long' });

/** Des heures par jour, de 0 à 24. */
export function Barres({ barres, periode, couleur, titre, plein }: Readonly<{ barres: Barre[]; periode: Periode; couleur: string; titre: string; plein: number | null }>) {
  const motif = useId();
  const [vise, setVise] = useState<number | null>(null);
  const bas = plein ?? HAUT_BARRES;
  // Un mois a ses 28 à 31 jours, une année ses 12 mois, même à venir.
  const premier = new Date(`${jourDe(barres[0]?.de ?? 0)}T12:00:00Z`);
  const n = periode === 'annee' ? 12 : new Date(Date.UTC(premier.getUTCFullYear(), premier.getUTCMonth() + 1, 0)).getUTCDate();
  const rang = (b: Barre) => Number(jourDe(b.de).slice(periode === 'annee' ? 5 : 8, periode === 'annee' ? 7 : 10)) - 1;
  const visee = vise === null ? undefined : barres.find((b) => rang(b) === Math.min(n - 1, Math.floor(vise * n)));
  let valeur = 'pas de donnée';
  if (visee && visee.heures !== null) valeur = visee.heures > 0 ? dureeEcrite(visee.heures * 3_600_000) : '0 h';
  const bulle = visee && {
    part: (rang(visee) + 0.5) / n,
    titre: (periode === 'annee' ? F_MOIS : F_JOUR).format(visee.de),
    lignes: [{ valeur }],
  };
  const y = (h: number) => bas - (h / 24) * (bas - 8);
  const fleche = (sens: -1 | 1) => {
    const bout = sens > 0 ? 0 : n - 1;
    const i = vise === null ? bout : Math.floor(vise * n) + sens;
    setVise((Math.min(n - 1, Math.max(0, i)) + 0.5) / n);
  };
  return (
    <Zone hauteur={bas + 16} gauche={GAUCHE} label={[titre, bulle && `${bulle.titre} ${valeur}`].filter(Boolean).join(', ')} viser={setVise} fleche={fleche} bulle={bulle}>
      {(largeur) => {
          const pas = (largeur - GAUCHE) / n;
          return (
            <Svg width={largeur} height={bas + 16} pointerEvents="none">
              <Hachures id={motif} fond={c.surface} />
              {[0, 6, 12, 18, 24].map((h) => (
                <Line key={h} x1={GAUCHE} x2={largeur} y1={y(h)} y2={y(h)} stroke={c.trait} />
              ))}
              {[0, 12, 24].map((h) => (
                <Texte key={h} x={GAUCHE - 6} y={y(h) + 4} fill={c.encreDouce} fontFamily={POLICE} fontSize={11} textAnchor="end">{`${h} h`}</Texte>
              ))}
              {barres.map((b) => {
                const x = GAUCHE + rang(b) * pas + 1;
                if (b.heures === null) return <Rect key={b.de} testID="trou-bande" x={x} y={y(24)} width={Math.max(1, pas - 2)} height={y(0) - y(24)} fill={`url(#${motif})`} />;
                return <Rect key={b.de} testID="barre" x={x} y={y(b.heures)} width={Math.max(1, pas - 2)} height={y(0) - y(b.heures)} fill={couleur} rx={2} />;
              })}
              {Array.from({ length: n }, (_, i) => i).filter((i) => periode === 'annee' || i % 7 === 0).map((i) => (
                <Texte key={i} x={GAUCHE + (i + 0.5) * pas} y={bas + 13} fill={c.encreDouce} fontFamily={POLICE} fontSize={11} textAnchor="middle">
                  {periode === 'annee' ? 'JFMAMJJASOND'[i] : String(i + 1)}
                </Texte>
              ))}
            </Svg>
          );
      }}
    </Zone>
  );
}

const st = StyleSheet.create({
  ligne: { flexDirection: 'row', alignItems: 'center', gap: 10 },
  nom: { width: 170 },
  trace: { flex: 1 },
  devant: { zIndex: 10 },
  texte: { width: 190 },
});
