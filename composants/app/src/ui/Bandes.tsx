// Les bandes et les barres de l'historique : allumé, ouvert (E06 AD-88).
import { useId, useState, type ReactNode } from 'react';
import { StyleSheet, Text, View } from 'react-native';
import Svg, { Defs, Line, Path, Pattern, Rect, Text as Texte } from 'react-native-svg';
import { bandes, type Barre, type Genre } from '../domaine/bandes';
import { jourDe, reperes, trous, type Periode, type Point } from '../domaine/historique';
import { c } from '../theme';
import { s } from './base';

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
export function Bande({ ligne: l }: Readonly<{ ligne: LigneDeBande }>) {
  const motif = useId();
  return (
    <View testID={`bande-${l.nom}`} accessible accessibilityLabel={`${l.nom}, ${l.texte}`} style={st.ligne}>
      <Text numberOfLines={1} style={[s.texte, st.nom]}>{l.nom}</Text>
      <Mesuree hauteur={HAUTEUR}>
        {(largeur) => {
          const x = (t: number) => ((t - l.de) / (l.a - l.de)) * largeur;
          return (
            <>
              <Hachures id={motif} fond={c.bandeau} />
              <Rect width={largeur} height={HAUTEUR} fill={c.controle} rx={3} />
              {reperes('jour', l.de).slice(1, 4).map((r) => <Line key={r.t} x1={x(r.t)} x2={x(r.t)} y1={0} y2={HAUTEUR} stroke={c.trait} />)}
              {trous(l.etat ?? []).map((t) => <Rect key={t.de} testID="trou-bande" x={x(t.de)} width={Math.max(1, x(t.a) - x(t.de))} height={HAUTEUR} fill={`url(#${motif})`} />)}
              {bandes(l.etat ?? [], l.hauteur, l.genre).map((b) => {
                // Une ouverture courte garde un trait visible.
                const large = Math.max(2, x(b.a) - x(b.de));
                const haut = Math.max(2, b.haut * HAUTEUR);
                return <Rect key={b.de} testID="allume" x={x(b.de)} y={HAUTEUR - haut} width={large} height={haut} fill={l.couleur} rx={1} />;
              })}
            </>
          );
        }}
      </Mesuree>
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

/** Des heures par jour, de 0 à 24. */
export function Barres({ barres, periode, couleur }: Readonly<{ barres: Barre[]; periode: Periode; couleur: string }>) {
  const motif = useId();
  return (
    <View style={{ height: HAUT_BARRES + 16 }}>
      <Mesuree hauteur={HAUT_BARRES + 16}>
        {(largeur) => {
          const gauche = 34;
          // Un mois a ses 28 à 31 jours, une année ses 12 mois, même à venir.
          const premier = new Date(`${jourDe(barres[0]?.de ?? 0)}T12:00:00Z`);
          const n = periode === 'annee' ? 12 : new Date(Date.UTC(premier.getUTCFullYear(), premier.getUTCMonth() + 1, 0)).getUTCDate();
          const pas = (largeur - gauche) / n;
          const rang = (b: Barre) => Number(jourDe(b.de).slice(periode === 'annee' ? 5 : 8, periode === 'annee' ? 7 : 10)) - 1;
          const y = (h: number) => HAUT_BARRES - (h / 24) * (HAUT_BARRES - 8);
          return (
            <>
              <Hachures id={motif} fond={c.surface} />
              {[0, 6, 12, 18, 24].map((h) => (
                <Line key={h} x1={gauche} x2={largeur} y1={y(h)} y2={y(h)} stroke={c.trait} />
              ))}
              {[0, 12, 24].map((h) => (
                <Texte key={h} x={gauche - 6} y={y(h) + 4} fill={c.encreDouce} fontFamily={POLICE} fontSize={11} textAnchor="end">{`${h} h`}</Texte>
              ))}
              {barres.map((b) => {
                const x = gauche + rang(b) * pas + 1;
                if (b.heures === null) return <Rect key={b.de} testID="trou-bande" x={x} y={y(24)} width={Math.max(1, pas - 2)} height={y(0) - y(24)} fill={`url(#${motif})`} />;
                return <Rect key={b.de} testID="barre" x={x} y={y(b.heures)} width={Math.max(1, pas - 2)} height={y(0) - y(b.heures)} fill={couleur} rx={2} />;
              })}
              {Array.from({ length: n }, (_, i) => i).filter((i) => periode === 'annee' || i % 7 === 0).map((i) => (
                <Texte key={i} x={gauche + (i + 0.5) * pas} y={HAUT_BARRES + 13} fill={c.encreDouce} fontFamily={POLICE} fontSize={11} textAnchor="middle">
                  {periode === 'annee' ? 'JFMAMJJASOND'[i] : String(i + 1)}
                </Texte>
              ))}
            </>
          );
        }}
      </Mesuree>
    </View>
  );
}

const st = StyleSheet.create({
  ligne: { flexDirection: 'row', alignItems: 'center', gap: 10 },
  nom: { width: 170 },
  texte: { width: 190 },
});
