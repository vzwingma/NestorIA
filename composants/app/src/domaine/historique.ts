// Ce que les graphes de l'historique calculent, sans écran (E06 AD-83 à AD-85) :
// périodes à l'heure de la maison, trous, regroupement, résumé et échelle.
import type { components } from '../api/schema';

export type Historique = components['schemas']['Historique'];
export type Serie = components['schemas']['SerieHistorique'];
export type Periode = Historique['periode'];
export type Unite = Serie['unite'];

export const PERIODES: [Periode, string][] = [['jour', 'Jour'], ['semaine', 'Semaine'], ['mois', 'Mois'], ['annee', 'Année']];

const FUSEAU = 'Europe/Paris';
const MINUTE = 60_000;
const HEURE = 60 * MINUTE;

const format = (options: Intl.DateTimeFormatOptions) => new Intl.DateTimeFormat('fr-FR', { timeZone: FUSEAU, ...options });
const F_HEURE = format({ hour: 'numeric', minute: '2-digit' });
const F_PARTIES = format({ year: 'numeric', month: '2-digit', day: '2-digit', hour: '2-digit', minute: '2-digit', hourCycle: 'h23' });
const F_JOUR_COURT = format({ weekday: 'short' });
const F_JOUR_MOIS = format({ day: 'numeric', month: 'short' });
const F_DATE = format({ weekday: 'long', day: 'numeric', month: 'long' });

function parties(t: number) {
  const v: Record<string, number> = {};
  for (const p of F_PARTIES.formatToParts(t)) if (p.type !== 'literal') v[p.type] = Number(p.value);
  return v;
}

/** Jour de la maison à cet instant, « AAAA-MM-JJ ». */
export function jourDe(t: number): string {
  const p = parties(t);
  return `${p.year}-${String(p.month).padStart(2, '0')}-${String(p.day).padStart(2, '0')}`;
}

/** Instant où la maison affiche cette heure-là (minuit par défaut). */
export function instantDe(jour: string, heure = 0): number {
  const vise = Date.parse(`${jour}T00:00:00Z`) + heure * HEURE;
  const decalage = (t: number) => {
    const p = parties(t);
    return Date.UTC(p.year, p.month - 1, p.day, p.hour, p.minute) - t;
  };
  // Deux passes : le décalage change la nuit du changement d'heure.
  return vise - decalage(vise - decalage(vise));
}

const enDate = (jour: string) => new Date(`${jour}T12:00:00Z`);
const iso = (d: Date) => d.toISOString().slice(0, 10);

/** Premier jour de la période qui contient « jour » ; la semaine commence le lundi. */
export function debutDe(periode: Periode, jour: string): string {
  const d = enDate(jour);
  if (periode === 'semaine') d.setUTCDate(d.getUTCDate() - ((d.getUTCDay() + 6) % 7));
  if (periode === 'mois') d.setUTCDate(1);
  if (periode === 'annee') d.setUTCMonth(0, 1);
  return iso(d);
}

/** Premier jour de la période d'avant (-1) ou d'après (+1). */
export function voisine(periode: Periode, jour: string, sens: -1 | 1): string {
  const d = enDate(debutDe(periode, jour));
  if (periode === 'jour') d.setUTCDate(d.getUTCDate() + sens);
  if (periode === 'semaine') d.setUTCDate(d.getUTCDate() + 7 * sens);
  if (periode === 'mois') d.setUTCMonth(d.getUTCMonth() + sens);
  if (periode === 'annee') d.setUTCFullYear(d.getUTCFullYear() + sens);
  return iso(d);
}

export const enCours = (periode: Periode, jour: string, maintenant = Date.now()) =>
  debutDe(periode, jour) === debutDe(periode, jourDe(maintenant));

/** « précédent » s'arrête à la période de la première mesure (E06-REQ-102). */
export function aUnAvant(periode: Periode, jour: string, series: Serie[]): boolean {
  const premieres = series.flatMap((s) => (s.premiere ? [Date.parse(s.premiere)] : []));
  return premieres.length > 0 && instantDe(debutDe(periode, jour)) > Math.min(...premieres);
}

const majuscule = (t: string) => t.charAt(0).toUpperCase() + t.slice(1);

/** La période en toutes lettres. */
export function titreDe(periode: Periode, jour: string): string {
  const d = enDate(debutDe(periode, jour));
  const dit = (o: Intl.DateTimeFormatOptions) => d.toLocaleDateString('fr-FR', { timeZone: 'UTC', ...o });
  if (periode === 'annee') return dit({ year: 'numeric' });
  if (periode === 'mois') return majuscule(dit({ month: 'long', year: 'numeric' }));
  if (periode === 'jour') return majuscule(dit({ weekday: 'long', day: 'numeric', month: 'long', year: 'numeric' }));
  const fin = new Date(d);
  fin.setUTCDate(fin.getUTCDate() + 6);
  return `Semaine du ${dit({ day: 'numeric', month: 'long' })} au ${fin.toLocaleDateString('fr-FR', { timeZone: 'UTC', day: 'numeric', month: 'long', year: 'numeric' })}`;
}

export function cheminHistorique(series: string[], periode: Periode, jour: string, fin = false): string {
  // Sur une semaine, les bandes demandent un pas de 10 minutes.
  return `/historique?series=${series.join(',')}&periode=${periode}&date=${jour}${fin ? '&pas=PT10M' : ''}`;
}

/** Un point d'un graphe : ce qui est connu de [de, a[. */
export interface Point {
  de: number;
  a: number;
  moy: number | null;
  min: number | null;
  max: number | null;
  /** Durée connue, quand elle n'est pas tout l'intervalle. */
  duree?: number;
}

/** Les intervalles d'une série, tels que le hub les donne. */
export function intervalles(h: Historique, s: Serie): Point[] {
  const fin = Date.parse(h.a);
  const pas = { PT10M: 10 * MINUTE, PT1H: HEURE, PT3H: 3 * HEURE, P1D: 24 * HEURE }[h.pas];
  return h.debuts.map((d, i) => {
    const de = Date.parse(d);
    // Un jour de changement d'heure a 23 ou 25 heures : la fin est le début suivant.
    const a = i + 1 < h.debuts.length ? Date.parse(h.debuts[i + 1]) : Math.min(de + pas, fin);
    const moy = s.moy[i] ?? null;
    return { de, a, moy, min: s.min?.[i] ?? moy, max: s.max?.[i] ?? moy };
  });
}

/** Sur un mois, un point par jour (AD-83). */
export function parJour(points: Point[]): Point[] {
  const jours = new Map<string, Point[]>();
  for (const p of points) {
    const jour = jourDe(p.de);
    jours.set(jour, [...(jours.get(jour) ?? []), p]);
  }
  return [...jours.values()].map((duJour) => {
    const r = resumer(duJour);
    const duree = duJour.reduce((n, p) => n + (p.moy === null ? 0 : p.a - p.de), 0);
    return { de: duJour[0].de, a: duJour.at(-1)!.a, moy: r?.moy ?? null, min: r?.min.valeur ?? null, max: r?.max.valeur ?? null, duree };
  });
}

export const pointsDe = (h: Historique, s: Serie) => (h.periode === 'mois' ? parJour(intervalles(h, s)) : intervalles(h, s));

/** Les zones sans donnée, voisines réunies. */
export function trous(points: Point[]): { de: number; a: number }[] {
  const out: { de: number; a: number }[] = [];
  for (const p of points) {
    if (p.moy !== null) continue;
    const dernier = out.at(-1);
    if (dernier?.a === p.de) dernier.a = p.a;
    else out.push({ de: p.de, a: p.a });
  }
  return out;
}

/** Les points à relier : un trou coupe la courbe (AD-84). */
export function troncons(points: Point[]): Point[][] {
  const out: Point[][] = [];
  let courant: Point[] = [];
  for (const p of points) {
    if (p.moy !== null) courant.push(p);
    else if (courant.length) {
      out.push(courant);
      courant = [];
    }
  }
  if (courant.length) out.push(courant);
  return out;
}

export interface Resume {
  min: { valeur: number; a: number };
  moy: number;
  max: { valeur: number; a: number };
}

/** Minimum, moyenne pondérée par la durée et maximum, trous exclus (E06-REQ-104). */
export function resumer(points: Point[]): Resume | null {
  let min: Resume['min'] | undefined;
  let max: Resume['max'] | undefined;
  let somme = 0;
  let duree = 0;
  for (const p of points) {
    if (p.moy === null) continue;
    const bas = p.min ?? p.moy;
    const haut = p.max ?? p.moy;
    if (!min || bas < min.valeur) min = { valeur: bas, a: p.de };
    if (!max || haut > max.valeur) max = { valeur: haut, a: p.de };
    const connue = p.duree ?? p.a - p.de;
    somme += p.moy * connue;
    duree += connue;
  }
  return min && max ? { min, moy: somme / duree, max } : null;
}

export function valeurEcrite(v: number, unite: Unite): string {
  const n = v.toLocaleString('fr-FR', { maximumFractionDigits: unite === 'celsius' ? 1 : 0 });
  return unite === 'celsius' ? `${n}°` : `${n} %`;
}

/** L'heure d'un point, à la finesse de la période. */
export function quand(t: number, periode: Periode): string {
  if (periode === 'jour') return `à ${F_HEURE.format(t)}`;
  if (periode === 'semaine') return `${F_JOUR_COURT.format(t)} à ${F_HEURE.format(t)}`;
  return `le ${F_JOUR_MOIS.format(t)}`;
}

/** Le point pointé : « 12:30 », « lun. 14:00 », « 23 nov. ». */
export function moment(t: number, periode: Periode): string {
  if (periode === 'jour') return F_HEURE.format(t);
  if (periode === 'semaine') return `${F_JOUR_COURT.format(t)} ${F_HEURE.format(t)}`;
  return F_JOUR_MOIS.format(t);
}

export const jourEcrit = (t: number) => F_DATE.format(t);

/** Échelle verticale : ajustée aux valeurs, sans grossir un petit écart (AD-84). */
export function echelle(valeurs: number[], unite: Unite, entiere = false): { min: number; max: number; traits: number[] } {
  let bas = 0;
  let haut = 100;
  if (!entiere) {
    bas = Math.min(...valeurs);
    haut = Math.max(...valeurs);
    const moins = unite === 'celsius' ? 4 : 20;
    if (haut - bas < moins) {
      const milieu = (haut + bas) / 2;
      bas = milieu - moins / 2;
      haut = milieu + moins / 2;
    }
  }
  const pas = [1, 2, 5, 10, 20, 25, 50].find((p) => (haut - bas) / p <= 5) ?? 100;
  const min = Math.floor(bas / pas) * pas;
  const max = Math.ceil(haut / pas) * pas;
  return { min, max, traits: Array.from({ length: Math.round((max - min) / pas) + 1 }, (_, i) => min + i * pas) };
}

/** Les repères de l'axe du temps. */
export function reperes(periode: Periode, de: number): { t: number; texte: string }[] {
  const premier = jourDe(de);
  const jour = (n: number) => {
    const d = enDate(premier);
    d.setUTCDate(d.getUTCDate() + n);
    return iso(d);
  };
  if (periode === 'jour') {
    return [0, 6, 12, 18, 24].map((h) => ({ t: h === 24 ? instantDe(jour(1)) : instantDe(premier, h), texte: `${h} h` }));
  }
  if (periode === 'semaine') {
    return Array.from({ length: 7 }, (_, i) => {
      const t = instantDe(jour(i), 12);
      return { t, texte: `${F_JOUR_COURT.format(t)} ${enDate(jour(i)).getUTCDate()}` };
    });
  }
  if (periode === 'mois') {
    const mois = premier.slice(0, 7);
    return [0, 7, 14, 21, 28].filter((n) => jour(n).startsWith(mois)).map((n) => ({ t: instantDe(jour(n), 12), texte: String(n + 1) }));
  }
  return Array.from({ length: 12 }, (_, i) => {
    const d = enDate(premier);
    d.setUTCMonth(i, 15);
    return { t: instantDe(iso(d), 12), texte: d.toLocaleDateString('fr-FR', { timeZone: 'UTC', month: 'short' }) };
  });
}

/** L'intervalle sous le curseur. */
export function pointA(points: Point[], t: number): Point | undefined {
  return points.find((p) => t >= p.de && t < p.a);
}
