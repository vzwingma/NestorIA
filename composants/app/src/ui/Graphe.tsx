// Un graphe de l'historique sur react-native-svg (E06 AD-84, AD-85, AD-87).
import { useId } from 'react';
import { StyleSheet, Text, View } from 'react-native';
import Svg, { Circle, Defs, Line, Path, Pattern, Rect, Text as Texte } from 'react-native-svg';
import {
  echelle, jourEcrit, moment, pointA, pointsDe, quand, reperes, resumer, intervalles, trous, troncons, valeurEcrite, titreDe, jourDe,
  type Historique, type Point, type Serie, type Unite,
} from '../domaine/historique';
import { c } from '../theme';
import { s } from './base';
import { Carte } from './Carte';
import { Zone } from './Zone';

export interface Trace {
  serie: Serie;
  nom: string;
  couleur: string;
  /** Consigne : des marches en pointillés (E06-REQ-106). */
  marches?: boolean;
}

const HAUTEUR = 220;
const GAUCHE = 40;
const BAS = 20;
const HAUT = 8;
const DROITE = 14;
const POLICE = 'Roboto, system-ui, sans-serif';

/** Sur un jour, « 0 h » et « 24 h » restent dans le cadre. */
function ancre(periode: string, i: number, n: number) {
  if (periode !== 'jour') return 'middle';
  if (i === 0) return 'start';
  return i === n - 1 ? 'end' : 'middle';
}

/** Une échelle : du temps ou d'une valeur vers l'écran. */
type Vers = (v: number) => number;

const milieuDe = (x: Vers, p: Point) => x((p.de + p.a) / 2);

function trait(t: Point[], x: Vers, y: Vers, marches?: boolean): string {
  const pas = t.map((p, i) => {
    const debut = i ? 'L' : 'M';
    if (marches) return `${debut} ${x(p.de)} ${y(p.moy!)} L ${x(p.a)} ${y(p.moy!)}`;
    return `${debut} ${milieuDe(x, p)} ${y(p.moy!)}`;
  });
  return pas.join(' ');
}

/** Le maximum de gauche à droite, puis le minimum au retour. */
function aire(t: Point[], x: Vers, y: Vers): string {
  const haut = t.map((p, i) => `${i ? 'L' : 'M'} ${milieuDe(x, p)} ${y(p.max!)}`);
  const bas = [...t].reverse().map((p) => `L ${milieuDe(x, p)} ${y(p.min!)}`);
  return [...haut, ...bas, 'Z'].join(' ');
}

export function Graphe({
  titre, lieu, historique: h, principales, autres = [], entiere = false, curseur, pointer,
}: Readonly<{
  titre: string;
  /** La pièce, pour un lecteur d'écran. */
  lieu?: string;
  historique: Historique;
  /** La première donne le résumé, la bande et les trous. */
  principales: Trace[];
  /** Les autres pièces, chacune de sa couleur. */
  autres?: Trace[];
  /** Échelle de 0 à 100. */
  entiere?: boolean;
  curseur: number | null;
  pointer: (t: number | null) => void;
}>) {
  const motif = useId();
  const unite: Unite = principales[0].serie.unite;
  const periode = h.periode;
  const de = Date.parse(h.de);
  const a = Date.parse(h.a);
  const points = pointsDe(h, principales[0].serie);
  const resume = resumer(points);
  // Sur un mois, un trou plus court qu'un jour garde sa place exacte.
  const vides = trous(intervalles(h, principales[0].serie));
  const avec = periode === 'mois' || periode === 'annee';
  const traces = [...autres, ...principales].map((t) => ({ ...t, points: pointsDe(h, t.serie) }));
  const valeurs = traces.flatMap((t) => t.points.flatMap((p) => (p.moy === null ? [] : [p.moy])));
  if (avec && resume) valeurs.push(resume.min.valeur, resume.max.valeur);

  const premiere = principales[0].serie.premiere ? Date.parse(principales[0].serie.premiere) : null;
  const rien = premiere === null || premiere >= a ? 'Pas encore de mesure' : 'Pas de donnée';

  // Les autres courbes se lisent même si la pièce choisie n'a rien.
  if (!valeurs.length) {
    return (
      <View testID={`graphe-${titre}`} style={st.carte}>
        <Text style={s.intertitre}>{titre}</Text>
        <View style={st.vide}><Text style={s.doux}>{rien}</Text></View>
      </View>
    );
  }

  const axe = echelle(valeurs, unite, entiere);
  const vise = curseur === null ? undefined : pointA(points, curseur);
  const dit = (v: number) => valeurEcrite(v, unite);
  // Chaque courbe au curseur : la pièce choisie d'abord, puis les autres.
  const auCurseur = vise && curseur !== null
    ? [...principales, ...autres].map((t) => {
        const v = pointA(pointsDe(h, t.serie), curseur)?.moy;
        return { nom: t.nom, couleur: t.couleur, valeur: v === null || v === undefined ? 'pas de donnée' : dit(v), sans: v === null || v === undefined };
      })
    : [];
  const unique = auCurseur.length === 1;
  const connues = auCurseur.filter((l) => !l.sans).map((l) => (unique ? l.valeur : `${l.nom.toLowerCase()} ${l.valeur}`));
  const lu = vise ? `${moment(vise.de, periode)}, ${connues.join(', ') || 'pas de donnée'}` : '';

  const sans = vides.reduce((n, t) => n + t.a - t.de, 0);
  const lecture = [
    lieu ? `${titre}, ${lieu}` : titre,
    periode === 'jour' ? jourEcrit(de) : titreDe(periode, jourDe(de)),
    resume ? `minimum ${dit(resume.min.valeur)}, moyenne ${dit(resume.moy)}, maximum ${dit(resume.max.valeur)}` : rien,
    sans ? `${Math.round(sans / 3_600_000)} heures sans donnée` : '',
    lu,
  ].filter(Boolean).join(', ');

  /** Flèches du clavier : un point à la fois. */
  const avancer = (sens: -1 | 1) => {
    const bout = sens > 0 ? 0 : points.length - 1;
    const i = vise ? points.indexOf(vise) + sens : bout;
    const p = points[Math.min(points.length - 1, Math.max(0, i))];
    pointer(p.de);
  };
  const viser = (part: number | null) => pointer(part === null ? null : Math.min(de + part * (a - de), points.at(-1)!.a - 1));
  const bulle = vise && {
    part: ((vise.de + vise.a) / 2 - de) / (a - de),
    titre: moment(vise.de, periode),
    lignes: auCurseur.map((l) => (unique ? { valeur: l.valeur } : l)),
  };

  // La légende : chaque pièce avec sa moyenne sur la période (E06-REQ-120).
  const legende = autres.length > 0 && (
    <View testID="legende" style={st.legende}>
      {[...principales, ...autres].map((t) => {
        const r = resumer(pointsDe(h, t.serie));
        return (
          <View key={t.serie.serie} style={st.entree}>
            <View style={[st.point, { backgroundColor: t.couleur }]} />
            <Text style={s.doux}>{`${t.nom} : ${r ? dit(r.moy) : 'pas de donnée'}`}</Text>
          </View>
        );
      })}
    </View>
  );

  const renderDessin = (hauteur: number, largeur: number) => {
    const large = Math.max(0, largeur - GAUCHE - DROITE);
    const x = (t: number) => GAUCHE + ((t - de) / (a - de)) * large;
    const y = (v: number) => HAUT + (1 - (v - axe.min) / (axe.max - axe.min)) * (hauteur - HAUT - BAS);
    const milieu = (p: Point) => x((p.de + p.a) / 2);
    return (
          <Svg width={largeur} height={hauteur} pointerEvents="none">
            <Defs>
              <Pattern id={motif} width={8} height={8} patternUnits="userSpaceOnUse">
                <Rect width={8} height={8} fill={c.surface} />
                <Path d="M -2 2 L 2 -2 M 0 8 L 8 0 M 6 10 L 10 6" stroke={c.trait} strokeWidth={1.5} />
              </Pattern>
            </Defs>
            {axe.traits.map((v) => (
              <Line key={v} x1={GAUCHE} x2={GAUCHE + large} y1={y(v)} y2={y(v)} stroke={c.trait} strokeWidth={1} />
            ))}
            {axe.traits.map((v) => (
              <Texte key={v} x={GAUCHE - 6} y={y(v) + 4} fill={c.encreDouce} fontFamily={POLICE} fontSize={11} textAnchor="end">{valeurEcrite(v, unite)}</Texte>
            ))}
            {/* Derrière les courbes : les autres pièces et la consigne restent lisibles. */}
            {vides.map((t) => (
              <Rect key={t.de} testID="trou" x={x(t.de)} y={HAUT} width={Math.max(1, x(t.a) - x(t.de))} height={hauteur - HAUT - BAS} fill={`url(#${motif})`} />
            ))}
            {avec && troncons(points).map((t) => <Path key={t[0].de} d={aire(t, x, y)} fill={principales[0].couleur} opacity={0.2} />)}
            {traces.map((t) => (
              <Path
                key={t.serie.serie}
                testID={`courbe-${t.nom}`}
                d={troncons(t.points).map((tr) => trait(tr, x, y, t.marches)).join(' ')}
                stroke={t.couleur}
                strokeWidth={autres.some((o) => o.serie === t.serie) ? 1 : 2}
                strokeDasharray={t.marches ? '6 4' : undefined}
                fill="none"
              />
            ))}
            {vides.filter((t) => x(t.a) - x(t.de) > 90).map((t) => (
              <Texte key={t.de} x={(x(t.de) + x(t.a)) / 2} y={hauteur / 2} fill={c.encreDouce} fontFamily={POLICE} fontSize={12} textAnchor="middle">
                {premiere !== null && t.a <= premiere ? 'Pas encore de mesure' : 'Pas de donnée'}
              </Texte>
            ))}
            {/* Une valeur isolée entre deux trous est un point. */}
            {troncons(points).filter((t) => t.length === 1 && !principales[0].marches).map((t) => (
              <Circle key={t[0].de} cx={milieu(t[0])} cy={y(t[0].moy!)} r={2.5} fill={principales[0].couleur} />
            ))}
            {reperes(periode, de).map((r, i, tous) => (
              <Texte key={r.t} x={x(r.t)} y={hauteur - 4} fill={c.encreDouce} fontFamily={POLICE} fontSize={11} textAnchor={ancre(periode, i, tous.length)}>
                {r.texte}
              </Texte>
            ))}
            {vise && <Line x1={milieu(vise)} x2={milieu(vise)} y1={HAUT} y2={hauteur - BAS} stroke={c.encre} strokeWidth={1} />}
          </Svg>
    );
  };

  return (
    <Carte testID={`graphe-${titre}`} titre={titre} note={autres.length === 0 && avec && <Text style={s.doux}>moyenne, min et max par jour</Text>}>
      {(plein) => (
        <>
          {legende}
          <Zone hauteur={plein ?? HAUTEUR} gauche={GAUCHE} droite={DROITE} label={lecture} viser={viser} fleche={avancer} bulle={bulle}>
            {(largeur) => renderDessin(plein ?? HAUTEUR, largeur)}
          </Zone>
          {resume && (
            <View style={st.resume}>
              <Text style={s.doux}>{`Min ${dit(resume.min.valeur)} ${quand(resume.min.a, periode)}`}</Text>
              <Text style={s.doux}>{`Moy. ${dit(resume.moy)}`}</Text>
              <Text style={s.doux}>{`Max ${dit(resume.max.valeur)} ${quand(resume.max.a, periode)}`}</Text>
            </View>
          )}
        </>
      )}
    </Carte>
  );
}

const st = StyleSheet.create({
  carte: { flexGrow: 1, backgroundColor: c.surface, borderRadius: 16, padding: 14, gap: 6 },
  legende: { flexDirection: 'row', flexWrap: 'wrap', columnGap: 14, rowGap: 4 },
  entree: { flexDirection: 'row', alignItems: 'center', gap: 6 },
  point: { width: 10, height: 10, borderRadius: 5 },
  vide: { height: HAUTEUR, alignItems: 'center', justifyContent: 'center' },
  resume: { flexDirection: 'row', justifyContent: 'space-between', gap: 8, flexWrap: 'wrap' },
});
